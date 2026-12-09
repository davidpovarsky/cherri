import Foundation
import XCTest
@testable import Cherri

/// Real Core results plus Foundation's original UndoManager exercise the same
/// per-entry metadata used by Workspace. Full selected-payload UI cases remain
/// separate and must run on the actual app before product acceptance.
@MainActor
final class CherriActionIdentityHistoryTests: XCTestCase {
    @MainActor
    private final class State {
        var document: CherriDocument
        var compiled: CompiledShortcut
        var identities: [Int: UUID]
        var selectedActionIDs = Set<String>()
        let manager = UndoManager()
        let history = CherriSourceUndoHistory()
        var pending: CherriActionIdentityRevision?
        var failures: [CherriSourceUndoHistory.Failure] = []
        init(document: CherriDocument, compiled: CompiledShortcut, identities: [Int: UUID]) {
            self.document = document; self.compiled = compiled; self.identities = identities
            manager.groupsByEvent = false
        }
        var request: CherriEditorBuildRequest {
            .init(source: document.text, mode: "v2", name: "IdentityHistory",
                  document: document.compileContext(fileURL: nil, assetRevision: 0))
        }
    }

    private func state(_ source: String) async throws -> State {
        let document = CherriDocument(text: source)
        let compiled = try await CherriCompiler.compile(request: .init(source: source, mode: "v2", name: "IdentityHistory",
            document: document.compileContext(fileURL: nil, assetRevision: 0)))
        let identities = Dictionary(uniqueKeysWithValues: try NativeShortcutAction.decode(compiled.plist).map { ($0.id, UUID()) })
        return State(document: document, compiled: compiled, identities: identities)
    }

    @discardableResult
    private func publish(_ operation: NativeStructureOperation, in state: State) throws -> CherriActionIdentityChange {
        let plan = try NativeShortcutStructureEditor(compiled: state.compiled).plan(operation)
        let source = try XCTUnwrap(plan.source)
        let before = state.document.sourceUndoSnapshot
        let change = try CherriActionIdentityChange(documentID: before.documentID,
            original: state.compiled, identities: state.identities, selectedActionIDs: state.selectedActionIDs,
            updatedRequest: state.request.replacingSource(source),
            identityOrder: { _ in plan.identityOrder }, verify: plan.verify)
        try state.history.registerChange(from: before,
            to: .init(documentID: before.documentID, source: source), using: state.manager,
            actionName: "Edit Actions", current: { state.document.sourceUndoSnapshot },
            restore: { snapshot in
                state.document.text = snapshot.source
                state.pending = change.revision(restoring: snapshot)?.restoringVerifiedHistory(state.request,
                    documentID: state.document.sourceUndoSnapshot.documentID)
            }, rejected: { state.failures.append($0) })
        state.document.text = source
        state.pending = change.after
        return change
    }

    private func compilePending(_ state: State) async throws {
        let revision = try XCTUnwrap(state.pending)
        let rebuilt = try await CherriCompiler.compile(request: state.request)
        let identities = try revision.identities(for: rebuilt, documentID: state.document.sourceUndoSnapshot.documentID)
        state.compiled = rebuilt; state.identities = identities
        state.selectedActionIDs = revision.selection(for: identities); state.pending = nil
    }

    func testRepeatedIdentifierMoveRestoresLogicalIDsAcrossUndoRedo() async throws {
        let s = try await state("wait(1)\nwait(2)\nwait(3)")
        let before = s.identities
        let selected = Set([try XCTUnwrap(before[0]).uuidString, try XCTUnwrap(before[1]).uuidString])
        s.selectedActionIDs = selected
        try publish(.moveSelection([0, 1], boundary: .after(2)), in: s)
        try await compilePending(s)
        let after = s.identities
        XCTAssertEqual(after[0], before[2]); XCTAssertEqual(after[1], before[0]); XCTAssertEqual(after[2], before[1])
        XCTAssertEqual(s.selectedActionIDs, selected)
        s.manager.undo(); try await compilePending(s)
        XCTAssertEqual(s.identities, before)
        XCTAssertEqual(s.selectedActionIDs, selected)
        XCTAssertEqual(s.document.text, "wait(1)\nwait(2)\nwait(3)")
        s.manager.redo(); try await compilePending(s)
        XCTAssertEqual(s.identities, after)
        XCTAssertEqual(s.selectedActionIDs, selected)
        XCTAssertTrue(s.failures.isEmpty)
    }

    func testDeleteRestoresTheRemovedOriginalIDsInsteadOfAllocatingNeighbors() async throws {
        let s = try await state("wait(1)\nwait(2)\nwait(3)")
        let before = s.identities
        let selected = Set([try XCTUnwrap(before[0]).uuidString, try XCTUnwrap(before[1]).uuidString])
        s.selectedActionIDs = selected
        try publish(.removeSelection([0, 1]), in: s)
        try await compilePending(s)
        let after = s.identities
        XCTAssertEqual(after[0], before[2])
        XCTAssertTrue(s.selectedActionIDs.isEmpty, "Current selection cannot retain deleted IDs")
        s.manager.undo(); try await compilePending(s)
        XCTAssertEqual(s.identities, before)
        XCTAssertEqual(s.selectedActionIDs, selected, "The exact Undo entry restores the removed selection")
        s.manager.redo(); try await compilePending(s)
        XCTAssertEqual(s.identities, after)
        XCTAssertTrue(s.selectedActionIDs.isEmpty)
    }

    func testDuplicateReusesExactlyTheSameFreshCopyIDsOnRedo() async throws {
        let s = try await state("wait(1)\nwait(2)\nwait(3)")
        let before = s.identities
        try publish(.duplicateSelection([0, 1]), in: s)
        try await compilePending(s)
        let after = s.identities
        XCTAssertEqual(after[0], before[0]); XCTAssertEqual(after[1], before[1])
        XCTAssertFalse(Set(before.values).contains(try XCTUnwrap(after[2])))
        XCTAssertFalse(Set(before.values).contains(try XCTUnwrap(after[3])))
        s.manager.undo(); try await compilePending(s); XCTAssertEqual(s.identities, before)
        s.manager.redo(); try await compilePending(s); XCTAssertEqual(s.identities, after)
    }

    func testWholeRepeatedGroupsRetainTheirHeaderBodyAndGeneratedIDs() async throws {
        let source = "if true {\n wait(1)\n}\nif true {\n wait(2)\n}\nwait(3)"
        let s = try await state(source)
        let before = s.identities
        let openers = try NativeShortcutAction.decode(s.compiled.plist).filter { $0.controlMode == 0 }.map(\.id)
        XCTAssertEqual(openers.count, 2)
        let first = try XCTUnwrap(openers.first)
        let second = try XCTUnwrap(openers.dropFirst().first)
        try publish(.moveSelection([first, first + 1], boundary: .after(second)), in: s)
        try await compilePending(s)
        let after = s.identities
        XCTAssertNotEqual(after, before)
        s.manager.undo(); try await compilePending(s); XCTAssertEqual(s.identities, before)
        s.manager.redo(); try await compilePending(s); XCTAssertEqual(s.identities, after)
    }

    func testDuplicatedGroupCopiesKeepTheirAllocatedIDsThroughHistory() async throws {
        let s = try await state("if true {\n wait(1)\n}\nwait(3)")
        let before = s.identities
        let opener = try XCTUnwrap(NativeShortcutAction.decode(s.compiled.plist).first { $0.controlMode == 0 }).id
        try publish(.duplicateSelection([opener]), in: s)
        try await compilePending(s)
        let after = s.identities
        XCTAssertGreaterThan(after.count, before.count)
        s.manager.undo(); try await compilePending(s); XCTAssertEqual(s.identities, before)
        s.manager.redo(); try await compilePending(s); XCTAssertEqual(s.identities, after)
    }

    func testSuccessiveEntriesResolveFromTheirOwnCapturedBeforeMaps() async throws {
        let s = try await state("wait(1)\nwait(2)\nwait(3)")
        let original = s.identities
        try publish(.moveTo(0, boundary: .after(2)), in: s); try await compilePending(s)
        let first = s.identities
        try publish(.moveTo(0, boundary: .after(1)), in: s); try await compilePending(s)
        let second = s.identities
        s.manager.undo(); try await compilePending(s); XCTAssertEqual(s.identities, first)
        s.manager.undo(); try await compilePending(s); XCTAssertEqual(s.identities, original)
        s.manager.redo(); try await compilePending(s); XCTAssertEqual(s.identities, first)
        s.manager.redo(); try await compilePending(s); XCTAssertEqual(s.identities, second)
    }

    func testUndoRedoBeforeCompilationRejectsObsoleteRevisionAndAllocatesOnce() async throws {
        let s = try await state("wait(1)\nwait(2)\nwait(3)")
        let before = s.identities
        try publish(.duplicateSelection([0, 1]), in: s)
        let oldRequest = s.request
        let lateCompilation = Task { try await CherriCompiler.compile(request: oldRequest) }
        // Restore twice before adopting any derived after-map.
        s.manager.undo(); XCTAssertEqual(s.document.text, "wait(1)\nwait(2)\nwait(3)")
        s.manager.redo()
        let currentRevision = try XCTUnwrap(s.pending)
        let obsolete = try await lateCompilation.value
        XCTAssertThrowsError(try currentRevision.identities(for: obsolete,
            documentID: s.document.sourceUndoSnapshot.documentID))
        XCTAssertEqual(s.identities, before, "A stale compiler result must not install identities")
        try await compilePending(s)
        let allocated = s.identities
        s.manager.undo(); try await compilePending(s)
        s.manager.redo(); try await compilePending(s)
        XCTAssertEqual(s.identities, allocated)
    }

    func testRestoredSourceCannotRebindDifferentAssetsURIOrMode() async throws {
        let s = try await state("wait(1)\nwait(2)")
        let change = try publish(.moveTo(0, boundary: .after(1)), in: s)
        s.manager.undo()
        let request = s.request
        let context = try XCTUnwrap(request.document)
        let wrongContexts = [
            CherriDocumentCompileContext(uri: context.uri, documentID: UUID(), revision: context.revision, assetRevision: context.assetRevision),
            CherriDocumentCompileContext(uri: "file:///other.cherri", documentID: context.documentID, revision: context.revision, assetRevision: context.assetRevision),
            CherriDocumentCompileContext(uri: context.uri, documentID: context.documentID, revision: context.revision, assetRevision: context.assetRevision + 1)
        ]
        for context in wrongContexts {
            let altered = CherriEditorBuildRequest(source: request.source, mode: request.mode,
                name: request.name, document: context)
            XCTAssertNil(change.before.restoringVerifiedHistory(altered, documentID: s.document.sourceUndoSnapshot.documentID))
        }
        let otherMode = CherriEditorBuildRequest(source: request.source, mode: "legacy", name: request.name, document: context)
        XCTAssertNil(change.before.restoringVerifiedHistory(otherMode, documentID: context.documentID))
        XCTAssertEqual(s.document.text, "wait(1)\nwait(2)", "Context refusal must never overwrite a successful source Undo")
    }

    func testHistoricalEntryDoesNotMatchCanonicalEquivalentUnicodeBytes() async throws {
        let s = try await state("show(\"e\u{301}\")\nwait(2)")
        let change = try publish(.moveTo(0, boundary: .after(1)), in: s)
        let other = CherriSourceUndoHistory.Snapshot(documentID: s.document.sourceUndoSnapshot.documentID,
            source: "show(\"é\")\nwait(2)")
        XCTAssertEqual(other.source, change.before.snapshot.source)
        XCTAssertNil(change.revision(restoring: other))
        XCTAssertNil(change.revision(restoring: .init(documentID: UUID(), source: change.before.snapshot.source)))
    }


    func testSelectionMetadataDepartsWhenNativeHistoryEvictsItsEntry() async throws {
        let s = try await state("wait(1)\nwait(2)\nwait(3)")
        s.manager.levelsOfUndo = 1
        s.selectedActionIDs = [try XCTUnwrap(s.identities[0]).uuidString]
        weak var firstEntry: CherriActionIdentityChange?
        do { firstEntry = try publish(.moveTo(0, boundary: .after(2)), in: s) }
        try await compilePending(s)
        XCTAssertNotNil(firstEntry)
        try publish(.duplicateSelection([0]), in: s)
        try await compilePending(s)
        XCTAssertNil(firstEntry, "No parallel registry may retain evicted action graphs or selection")
        XCTAssertTrue(s.selectedActionIDs.isSubset(of: Set(s.identities.values.map(\.uuidString))))
    }

    func testDocumentHistoryInvalidationReleasesCapturedGraphsAndSelection() async throws {
        let s = try await state("wait(1)\nwait(2)")
        weak var entry: CherriActionIdentityChange?
        do { entry = try publish(.moveTo(0, boundary: .after(1)), in: s) }
        try await compilePending(s)
        XCTAssertNotNil(entry)
        s.history.invalidate()
        XCTAssertNil(entry, "Closing the existing history releases its identity metadata")
    }
}
