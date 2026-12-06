import CherriCore
import Combine
import Foundation

/// A real open FileDocument, including its exact source and original identity.
/// Untitled documents receive no file URL and grant no filesystem authority.
struct CherriLanguageDocumentRegistration: Equatable, Sendable {
    let context: CherriDocumentCompileContext
    let source: String

    var uri: String {
        context.uri.isEmpty ? "untitled:cherri/\(context.documentID.uuidString)" : context.uri
    }

    static func == (lhs: Self, rhs: Self) -> Bool {
        lhs.context == rhs.context && lhs.source.utf8.elementsEqual(rhs.source.utf8)
    }
}

struct CherriLanguageDocumentState: Sendable {
    let generation: UInt64
    let owners: [UUID: CherriLanguageDocumentRegistration]

    func documents() -> (consistent: [String: CherriLanguageDocumentRegistration], conflicts: Set<String>) {
        var consistent: [String: CherriLanguageDocumentRegistration] = [:]
        var conflicts: Set<String> = []
        for registration in owners.values {
            if let previous = consistent[registration.uri],
               !previous.source.utf8.elementsEqual(registration.source.utf8) {
                conflicts.insert(registration.uri)
            } else {
                consistent[registration.uri] = registration
            }
        }
        for uri in conflicts { consistent.removeValue(forKey: uri) }
        return (consistent, conflicts)
    }

    static func isInScope(_ uri: String, entry: String) -> Bool {
        if uri.utf8.elementsEqual(entry.utf8) { return true }
        guard let entryURL = URL(string: entry), entryURL.isFileURL,
              let targetURL = URL(string: uri), targetURL.isFileURL else { return false }
        let root = entryURL.standardizedFileURL.deletingLastPathComponent().pathComponents
        let target = targetURL.standardizedFileURL.pathComponents
        return target.count > root.count && Array(target.prefix(root.count)) == root
    }
}

/// One owner per WorkspaceView. Updates are synchronous on the main actor, so
/// a late response can never navigate a different revision or window. The
/// original Go service remains the sole parser, resolver and symbol index.
@MainActor
final class CherriNativeLanguageDocuments: ObservableObject {
    static let shared = CherriNativeLanguageDocuments()
    private var owners: [UUID: CherriLanguageDocumentRegistration] = [:]
    @Published private var generation: UInt64 = 0
    var revision: UInt64 { generation }
    private let executor = CherriNativeReferenceExecutor()

    func update(owner: UUID, registration: CherriLanguageDocumentRegistration) {
        guard owners[owner] != registration else { return }
        owners[owner] = registration
        publishState()
    }

    func close(owner: UUID) {
        guard owners.removeValue(forKey: owner) != nil else { return }
        publishState()
    }

    private func publishState() {
        generation &+= 1
        let state = CherriLanguageDocumentState(generation: generation, owners: owners)
        Task { await executor.synchronize(state) }
    }

    func isCurrent(_ search: CherriReferenceSearch) -> Bool {
        generation == search.generation && owners[search.owner] == search.registration
    }


    func isCurrent(_ lookup: CherriNativeEditorLookup) -> Bool {
        generation == lookup.generation && owners[lookup.owner] == lookup.registration
    }

    func query(owner: UUID, sourcePosition: CherriCompletionRequest,
               method: CherriEditorMethod,
               position requestedPosition: (line: Int, column: Int)? = nil,
               newName: String? = nil) async throws -> CherriNativeEditorLookup {
        guard let registration = owners[owner],
              registration.source.utf8.elementsEqual(sourcePosition.source.utf8),
              let position = requestedPosition ?? sourcePosition.position,
              generation > 0, generation < UInt64(Int32.max) else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.unavailable)
        }
        let point = CherriWirePosition(line: position.line - 1, character: position.column - 1)
        guard CherriSourceNavigation.selection(
            for: .init(start: point, end: point), in: registration.source, allowEmpty: true) != nil,
              method.isRename == (newName != nil) else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
        }
        let state = CherriLanguageDocumentState(generation: generation, owners: owners)
        let request = CherriNativeEditorRequest(method: method,
            textDocument: .init(uri: registration.uri, version: Int(state.generation),
                                sha256: CherriNativeEditorValidation.sha256(registration.source)),
            position: .init(line: point.line, character: point.character), newName: newName)
        let response = try await executor.request(state: state, request: request)
        try Task.checkCancellation()
        guard generation == state.generation, owners[owner] == registration else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.stale)
        }
        let overlays = state.documents().consistent
            .filter { CherriLanguageDocumentState.isInScope($0.key, entry: registration.uri) }
            .mapValues(\.source)
        try CherriNativeEditorValidation.validate(response, requested: request,
                                                   sourcePosition: sourcePosition, overlays: overlays)
        return CherriNativeEditorLookup(owner: owner, generation: state.generation,
            registration: registration, sourcePosition: sourcePosition, request: request, response: response)
    }

    func rename(_ capability: CherriNativeEditorLookup, newName: String) async throws -> CherriNativeEditorLookup {
        guard isCurrent(capability), capability.request.method == .renameCapability,
              let rawMethod = capability.response.symbol?.renameMethod,
              let method = CherriEditorMethod(rawValue: rawMethod), method.isRename else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.renameUnavailable)
        }
        return try await query(owner: capability.owner, sourcePosition: capability.sourcePosition,
            method: method, position: (capability.request.position.line + 1,
                                      capability.request.position.character + 1), newName: newName)
    }

    func analyze(owner: UUID, source: String) async throws -> CherriAnalyzeResponse {
        guard let registration = owners[owner], registration.source.utf8.elementsEqual(source.utf8),
              generation > 0, generation < UInt64(Int32.max) else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.unavailable)
        }
        let state = CherriLanguageDocumentState(generation: generation, owners: owners)
        let result = try await executor.analyze(state: state, uri: registration.uri)
        try Task.checkCancellation()
        guard generation == state.generation, owners[owner] == registration else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.stale)
        }
        return result
    }

    func find(owner: UUID, sourcePosition: CherriCompletionRequest) async throws -> CherriReferenceSearch {
        guard let registration = owners[owner],
              registration.source.utf8.elementsEqual(sourcePosition.source.utf8),
              let position = sourcePosition.position,
              generation > 0, generation < UInt64(Int32.max) else {
            throw CherriReferenceFailure(message: CherriReferenceText.unavailable)
        }
        let state = CherriLanguageDocumentState(generation: generation, owners: owners)
        let request = CherriReferenceRequest(
            textDocument: .init(uri: registration.uri, version: Int(state.generation)),
            position: .init(line: position.line - 1, character: position.column - 1))
        let response = try await executor.find(state: state, request: request)
        guard generation == state.generation, owners[owner] == registration else {
            throw CherriReferenceFailure(message: CherriReferenceText.stale)
        }
        let overlays = state.documents().consistent
            .filter { CherriLanguageDocumentState.isInScope($0.key, entry: registration.uri) }
            .mapValues(\.source)
        let targets = try CherriReferenceValidation.targets(
            response, requested: request, source: registration.source, overlays: overlays)
        return CherriReferenceSearch(owner: owner, generation: state.generation,
            registration: registration, sourcePosition: sourcePosition,
            targets: targets, documents: response.documents ?? [])
    }

    /// Reauthorize the import closure and re-read disk dependencies before
    /// navigation. Never apply an old imported range to the current document.
    func refreshed(_ target: CherriReferenceTarget,
                   in search: CherriReferenceSearch) async throws -> CherriReferenceTarget {
        guard isCurrent(search) else { throw CherriReferenceFailure(message: CherriReferenceText.stale) }
        let current = try await find(owner: search.owner, sourcePosition: search.sourcePosition)
        guard let verified = current.targets.first(where: {
            $0.id == target.id && $0.document.sha256 == target.document.sha256
                && $0.location.name.utf8.elementsEqual(target.location.name.utf8)
        }) else { throw CherriReferenceFailure(message: CherriReferenceText.stale) }
        return verified
    }
}

/// Serializes updates, reads and per-URI cleanup in the existing shared C ABI.
/// No Task suspension occurs between versioned analysis and reference lookup.
actor CherriNativeReferenceExecutor {
    private var generation: UInt64 = 0
    private var installed: Set<String> = []

    func synchronize(_ state: CherriLanguageDocumentState) {
        guard state.generation >= generation else { return }
        generation = state.generation
        let live = Set(state.documents().consistent.keys)
        for uri in installed.subtracting(live) {
            uri.withCString { CherriCloseEditorDocument(UnsafeMutablePointer(mutating: $0)) }
            installed.remove(uri)
        }
    }

    func find(state: CherriLanguageDocumentState,
              request: CherriReferenceRequest) throws -> CherriReferenceResponse {
        _ = try install(state: state, uri: request.textDocument.uri, referenceCommand: true)
        let encoded = try JSONEncoder().encode(request)
        guard let json = String(data: encoded, encoding: .utf8) else {
            throw CherriReferenceFailure(message: CherriReferenceText.invalid)
        }
        let pointer = json.withCString { CherriFindReferences(UnsafeMutablePointer(mutating: $0)) }
        return try JSONDecoder().decode(CherriReferenceResponse.self, from: responseData(pointer))
    }


    func request(state: CherriLanguageDocumentState,
                 request: CherriNativeEditorRequest) throws -> CherriNativeEditorResponse {
        try Task.checkCancellation()
        let url = state.documents().consistent[request.textDocument.uri]?.context.fileURL
        let accessed = url?.startAccessingSecurityScopedResource() ?? false
        defer { if accessed { url?.stopAccessingSecurityScopedResource() } }
        _ = try install(state: state, uri: request.textDocument.uri)
        let encoded = try JSONEncoder().encode(request)
        guard let json = String(data: encoded, encoding: .utf8) else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
        }
        let pointer = json.withCString { CherriEditorRequest(UnsafeMutablePointer(mutating: $0)) }
        return try JSONDecoder().decode(CherriNativeEditorResponse.self, from: responseData(pointer))
    }

    func analyze(state: CherriLanguageDocumentState, uri: String) throws -> CherriAnalyzeResponse {
        try Task.checkCancellation()
        let url = state.documents().consistent[uri]?.context.fileURL
        let accessed = url?.startAccessingSecurityScopedResource() ?? false
        defer { if accessed { url?.stopAccessingSecurityScopedResource() } }
        guard let result = try install(state: state, uri: uri)[uri] else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.unavailable)
        }
        return result
    }

    private func install(state: CherriLanguageDocumentState, uri: String,
                         referenceCommand: Bool = false) throws -> [String: CherriAnalyzeResponse] {
        guard state.generation > 0, state.generation < UInt64(Int32.max) else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
        }
        synchronize(state)
        guard state.generation == generation else {
            throw CherriReferenceFailure(message: CherriReferenceText.stale)
        }
        let all = state.documents()
        guard !all.conflicts.contains(where: {
            CherriLanguageDocumentState.isInScope($0, entry: uri)
        }) else {
            throw CherriReferenceFailure(message: referenceCommand
                ? CherriReferenceText.value("conflictingWindows", "Two windows contain different versions of this source. Save or close one before finding references.")
                : CherriEditorServiceText.value("conflictingWindows", "Two windows contain different versions of this source. Save or close one before using language commands."))
        }
        let documents = all.consistent.filter {
            CherriLanguageDocumentState.isInScope($0.key, entry: uri)
        }
        guard documents[uri] != nil else {
            throw CherriReferenceFailure(message: CherriReferenceText.unavailable)
        }
        var analyses: [String: CherriAnalyzeResponse] = [:]
        for (uri, registration) in documents.sorted(by: { $0.key < $1.key }) {
            guard !uri.utf8.contains(0), !registration.source.utf8.contains(0),
                  registration.context.uri.isEmpty || registration.context.fileURL != nil else {
                throw CherriReferenceFailure(message: CherriReferenceText.invalid)
            }
            let pointer = uri.withCString { uriPointer in
                registration.source.withCString { sourcePointer in
                    CherriAnalyzeVersioned(UnsafeMutablePointer(mutating: uriPointer),
                        Int32(Int(state.generation)), UnsafeMutablePointer(mutating: sourcePointer))
                }
            }
            let data = try responseData(pointer)
            let analyzed = try JSONDecoder().decode(CherriAnalyzeResponse.self, from: data)
            guard analyzed.uri.utf8.elementsEqual(uri.utf8),
                  analyzed.version == Int(state.generation) else {
                throw CherriReferenceFailure(message: CherriReferenceText.stale)
            }
            installed.insert(uri)
            analyses[uri] = analyzed
        }
        return analyses
    }

    private func responseData(_ pointer: UnsafeMutablePointer<CChar>?) throws -> Data {
        guard let pointer else { throw CherriReferenceFailure(message: CherriReferenceText.unavailable) }
        defer { CherriFree(pointer) }
        return Data(String(cString: pointer).utf8)
    }
}
