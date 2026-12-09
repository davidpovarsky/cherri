import Foundation

/// Metadata owned by one existing source Undo entry. It neither stores an Undo
/// stack nor matches actions by identifier/value or source text from other entries.
@MainActor
final class CherriActionIdentityRevision {
    let snapshot: CherriSourceUndoHistory.Snapshot
    let request: CherriEditorBuildRequest
    let actualMode: String
    private let verify: (Data) throws -> Void
    private let prepare: @MainActor () async throws -> Void
    private let resolveOrder: (Data) throws -> [Int?]
    private let originalIdentities: [Int: UUID]
    private let selectedActionIDs: Set<String>
    private final class Allocation {
        var identities: [Int: UUID]?
        init(_ identities: [Int: UUID]? = nil) { self.identities = identities }
    }
    private let allocation: Allocation

    init(documentID: UUID, request: CherriEditorBuildRequest, actualMode: String,
         originalIdentities: [Int: UUID], selectedActionIDs: Set<String> = [],
         prepareVerification: @escaping @MainActor () async throws -> Void = {},
         identityOrder: @escaping (Data) throws -> [Int?],
         verify: @escaping (Data) throws -> Void, acceptedIdentities: [Int: UUID]? = nil) {
        snapshot = .init(documentID: documentID, source: request.source)
        self.request = request
        self.actualMode = actualMode
        self.originalIdentities = originalIdentities
        self.selectedActionIDs = selectedActionIDs.intersection(originalIdentities.values.map(\.uuidString))
        resolveOrder = identityOrder
        self.verify = verify
        prepare = prepareVerification
        allocation = Allocation(acceptedIdentities)
    }

    private init(rebinding revision: CherriActionIdentityRevision, to request: CherriEditorBuildRequest) {
        snapshot = revision.snapshot
        self.request = request
        actualMode = revision.actualMode
        originalIdentities = revision.originalIdentities
        selectedActionIDs = revision.selectedActionIDs
        resolveOrder = revision.resolveOrder
        verify = revision.verify
        prepare = revision.prepare
        allocation = revision.allocation
    }

    /// Called only by the exact successful source-history restoration callback.
    /// Undo advances the document revision; it never revives an old build request.
    func restoringVerifiedHistory(_ restored: CherriEditorBuildRequest,
                                  documentID: UUID) -> CherriActionIdentityRevision? {
        guard documentID == snapshot.documentID,
              request.source.utf8.elementsEqual(restored.source.utf8),
              request.mode == restored.mode,
              request.name.utf8.elementsEqual(restored.name.utf8),
              request.buildProfile == restored.buildProfile else { return nil }
        switch (request.document, restored.document) {
        case let (before?, after?):
            guard before.documentID == documentID, after.documentID == documentID,
                  before.uri.utf8.elementsEqual(after.uri.utf8),
                  before.assetRevision == after.assetRevision,
                  after.revision > before.revision else { return nil }
        case (nil, nil): break
        default: return nil
        }
        return CherriActionIdentityRevision(rebinding: self, to: restored)
    }

    func prepareVerification() async throws { try await prepare() }

    /// Only the selected identities visible in this exact revision enter UI
    /// state. Removed selections live only in their existing native Undo entry.
    func selection(for identities: [Int: UUID]) -> Set<String> {
        selectedActionIDs.intersection(identities.values.map(\.uuidString))
    }

    func identities(for result: CompiledShortcut, documentID: UUID) throws -> [Int: UUID] {
        guard documentID == snapshot.documentID, result.sourceRequest == request,
              result.actualMode == actualMode else { throw NativeStructureError.stale }
        try verify(result.plist)
        let actions = try NativeShortcutAction.decode(result.plist)
        let order = try resolveOrder(result.plist)
        guard order.count == actions.count else { throw NativeStructureError.changedGraph }
        let retained = order.compactMap { $0 }
        guard Set(retained).count == retained.count,
              retained.allSatisfy({ originalIdentities[$0] != nil }) else {
            throw NativeStructureError.changedGraph
        }
        if let identities = allocation.identities {
            guard Set(identities.keys) == Set(actions.map(\.id)),
                  Set(identities.values).count == actions.count,
                  actions.allSatisfy({ action in
                      guard let old = order[action.id] else { return true }
                      return identities[action.id] == originalIdentities[old]
                  }) else { throw NativeStructureError.changedGraph }
            return identities
        }
        var identities: [Int: UUID] = [:]
        for action in actions {
            if let old = order[action.id] { identities[action.id] = originalIdentities[old] }
            else { identities[action.id] = UUID() }
        }
        // Allocate only once for this exact entry/revision. Redo reuses copied,
        // inserted and wrapper identities even if native wire UUIDs are fresh.
        allocation.identities = identities
        return identities
    }
}

@MainActor
final class CherriActionIdentityChange {
    let before: CherriActionIdentityRevision
    let after: CherriActionIdentityRevision

    init(documentID: UUID, original: CompiledShortcut, identities: [Int: UUID],
         selectedActionIDs: Set<String> = [],
         updatedRequest: CherriEditorBuildRequest,
         prepareVerification: @escaping @MainActor () async throws -> Void = {},
         identityOrder: @escaping (Data) throws -> [Int?], verify: @escaping (Data) throws -> Void) throws {
        let actions = try NativeShortcutAction.decode(original.plist)
        guard original.sourceRequest.document == nil || original.sourceRequest.document?.documentID == documentID,
              updatedRequest == original.sourceRequest.replacingSource(updatedRequest.source),
              Set(identities.keys) == Set(actions.map(\.id)),
              Set(identities.values).count == actions.count else { throw NativeStructureError.stale }
        let originalOrder = actions.map { Optional($0.id) }
        let originalVerifier = try NativeShortcutStructureEditor(compiled: original).originalGraphVerifier()
        before = CherriActionIdentityRevision(documentID: documentID, request: original.sourceRequest,
            actualMode: original.actualMode, originalIdentities: identities, selectedActionIDs: selectedActionIDs,
            identityOrder: { _ in originalOrder }, verify: originalVerifier, acceptedIdentities: identities)
        after = CherriActionIdentityRevision(documentID: documentID, request: updatedRequest,
            actualMode: original.actualMode, originalIdentities: identities, selectedActionIDs: selectedActionIDs,
            prepareVerification: prepareVerification, identityOrder: identityOrder, verify: verify)
    }

    func revision(restoring snapshot: CherriSourceUndoHistory.Snapshot) -> CherriActionIdentityRevision? {
        if before.snapshot.matches(snapshot) { return before }
        if after.snapshot.matches(snapshot) { return after }
        return nil
    }
}
