import Foundation
import XCTest
@testable import Cherri

@MainActor
final class CherriSourceUndoHistoryTests: XCTestCase {
    private final class Document {
        var id = UUID()
        var source: String
        var available = true
        var restorations = 0
        var failures: [CherriSourceUndoHistory.Failure] = []
        init(_ source: String) { self.source = source }
        var snapshot: CherriSourceUndoHistory.Snapshot? {
            available ? .init(documentID: id, source: source) : nil
        }
    }

    private func manager() -> UndoManager {
        let result = UndoManager()
        result.groupsByEvent = false
        return result
    }

    @discardableResult
    private func edit(_ document: Document, to source: String,
                      history: CherriSourceUndoHistory, manager: UndoManager) throws -> Bool {
        let before = try XCTUnwrap(document.snapshot)
        let result = try history.registerChange(
            from: before, to: .init(documentID: document.id, source: source), using: manager,
            actionName: "Edit action", current: { document.snapshot },
            restore: { snapshot in
                document.source = snapshot.source
                document.restorations += 1
            }, rejected: { document.failures.append($0) }
        )
        document.source = source
        return result
    }

    func testNativeUndoRedoPreservesExactSourceCommentsAndIdentities() throws {
        let original = "// שָׁלוֹם 😀\r\nconst x = \"e\u{301}\"\r\n// UUID: 1234\r\n"
        let changed = original + "show(x)\r\n"
        let document = Document(original), history = CherriSourceUndoHistory(), undo = manager()
        XCTAssertTrue(try edit(document, to: changed, history: history, manager: undo))
        XCTAssertTrue(undo.canUndo)
        XCTAssertEqual(undo.undoActionName, "Edit action")
        undo.undo()
        XCTAssertEqual(Array(document.source.utf8), Array(original.utf8))
        XCTAssertTrue(undo.canRedo)
        undo.redo()
        XCTAssertEqual(Array(document.source.utf8), Array(changed.utf8))
        XCTAssertEqual(document.restorations, 2)
        XCTAssertTrue(document.failures.isEmpty)
    }

    func testConsecutiveEditsUseTheNativeUndoRedoOrder() throws {
        let document = Document("first"), history = CherriSourceUndoHistory(), undo = manager()
        try edit(document, to: "second", history: history, manager: undo)
        try edit(document, to: "third", history: history, manager: undo)
        undo.undo(); XCTAssertEqual(document.source, "second")
        undo.undo(); XCTAssertEqual(document.source, "first")
        undo.redo(); XCTAssertEqual(document.source, "second")
        undo.redo(); XCTAssertEqual(document.source, "third")
        XCTAssertTrue(document.failures.isEmpty)
    }

    func testStaleSourceIsNeverOverwrittenByUndo() throws {
        let document = Document("first"), history = CherriSourceUndoHistory(), undo = manager()
        try edit(document, to: "second", history: history, manager: undo)
        document.source = "unrecorded external edit"
        undo.undo()
        XCTAssertEqual(document.source, "unrecorded external edit")
        XCTAssertEqual(document.restorations, 0)
        XCTAssertEqual(document.failures, [.staleSource])
        XCTAssertFalse(undo.canRedo)
    }

    func testCanonicalUnicodeEquivalenceCannotHideStaleBytes() throws {
        let document = Document("old"), history = CherriSourceUndoHistory(), undo = manager()
        try edit(document, to: "e\u{301}", history: history, manager: undo)
        document.source = "é"
        XCTAssertEqual(document.source, "e\u{301}")
        undo.undo()
        XCTAssertEqual(Array(document.source.utf8), Array("é".utf8))
        XCTAssertEqual(document.failures, [.staleSource])
    }

    func testDifferentDocumentCannotReceiveOldUndo() throws {
        let document = Document("first"), history = CherriSourceUndoHistory(), undo = manager()
        try edit(document, to: "second", history: history, manager: undo)
        document.id = UUID()
        undo.undo()
        XCTAssertEqual(document.source, "second")
        XCTAssertEqual(document.restorations, 0)
        XCTAssertEqual(document.failures, [.differentDocument])
    }

    func testUnavailableDocumentCannotReceiveOldUndo() throws {
        let document = Document("first"), history = CherriSourceUndoHistory(), undo = manager()
        try edit(document, to: "second", history: history, manager: undo)
        document.available = false
        undo.undo()
        XCTAssertEqual(document.source, "second")
        XCTAssertEqual(document.failures, [.documentUnavailable])
    }

    func testRegistrationRejectsStaleOriginalWithoutChangingNativeHistory() throws {
        let document = Document("current"), history = CherriSourceUndoHistory(), undo = manager()
        XCTAssertThrowsError(try history.registerChange(
            from: .init(documentID: document.id, source: "stale"),
            to: .init(documentID: document.id, source: "next"), using: undo,
            actionName: "Edit", current: { document.snapshot }, restore: { _ in XCTFail() },
            rejected: { _ in XCTFail() }
        )) { XCTAssertEqual($0 as? CherriSourceUndoHistory.Failure, .staleSource) }
        XCTAssertEqual(document.source, "current")
        XCTAssertFalse(undo.canUndo)
    }

    func testNoOpAndDisabledRegistrationDoNotInventUndoEntries() throws {
        let document = Document("same"), history = CherriSourceUndoHistory(), undo = manager()
        XCTAssertFalse(try edit(document, to: "same", history: history, manager: undo))
        XCTAssertFalse(undo.canUndo)
        undo.disableUndoRegistration()
        XCTAssertThrowsError(try edit(document, to: "changed", history: history, manager: undo)) {
            XCTAssertEqual($0 as? CherriSourceUndoHistory.Failure, .undoRegistrationDisabled)
        }
        undo.enableUndoRegistration()
        XCTAssertEqual(document.source, "same")
        XCTAssertFalse(undo.canUndo)
    }

    func testInvalidationRemovesOnlyOwnedEntries() throws {
        let document = Document("first"), unrelated = Document("before")
        let history = CherriSourceUndoHistory(), undo = manager()
        undo.beginUndoGrouping()
        undo.registerUndo(withTarget: unrelated) { target in target.source = "unrelated undo" }
        undo.endUndoGrouping()
        try edit(document, to: "second", history: history, manager: undo)
        history.invalidate()
        XCTAssertTrue(undo.canUndo)
        undo.undo()
        XCTAssertEqual(unrelated.source, "unrelated undo")
        XCTAssertEqual(document.source, "second")
    }

    func testMovingToAnotherManagerDoesNotLeaveOldDocumentActions() throws {
        let document = Document("first"), history = CherriSourceUndoHistory()
        let first = manager(), second = manager()
        try edit(document, to: "second", history: history, manager: first)
        try edit(document, to: "third", history: history, manager: second)
        XCTAssertFalse(first.canUndo)
        second.undo()
        XCTAssertEqual(document.source, "second")
    }

    func testRestoreThatDoesNotApplySourceCannotCreateFalseRedo() throws {
        let document = Document("before"), history = CherriSourceUndoHistory(), undo = manager()
        try history.registerChange(
            from: try XCTUnwrap(document.snapshot), to: .init(documentID: document.id, source: "after"),
            using: undo, actionName: "Edit", current: { document.snapshot }, restore: { _ in },
            rejected: { document.failures.append($0) }
        )
        document.source = "after"
        undo.undo()
        XCTAssertEqual(document.source, "after")
        XCTAssertEqual(document.failures, [.restorationRejected])
        XCTAssertFalse(undo.canRedo)
    }

    func testExistingNativeGroupRemainsOwnedByCaller() throws {
        let document = Document("first"), history = CherriSourceUndoHistory(), undo = manager()
        undo.beginUndoGrouping()
        let level = undo.groupingLevel
        try edit(document, to: "second", history: history, manager: undo)
        XCTAssertEqual(undo.groupingLevel, level)
        undo.endUndoGrouping()
        undo.undo()
        XCTAssertEqual(document.source, "first")
    }

    func testInvalidationInsideRestoreDoesNotResurrectRedo() throws {
        let document = Document("before"), history = CherriSourceUndoHistory(), undo = manager()
        try history.registerChange(
            from: try XCTUnwrap(document.snapshot), to: .init(documentID: document.id, source: "after"),
            using: undo, actionName: "Edit", current: { document.snapshot }, restore: { snapshot in
                document.source = snapshot.source
                history.invalidate()
            }, rejected: { document.failures.append($0) }
        )
        document.source = "after"
        undo.undo()
        XCTAssertEqual(document.source, "before")
        XCTAssertEqual(document.failures, [.historyInvalidated])
        XCTAssertFalse(undo.canRedo)
        XCTAssertFalse(undo.canUndo)
    }

    func testUnbalancedRegistrationDuringRestoreIsRejectedAndKeepsForeignUndo() throws {
        let document = Document("before"), history = CherriSourceUndoHistory(), undo = manager()
        let unrelated = Document("unrelated")
        undo.beginUndoGrouping()
        undo.registerUndo(withTarget: unrelated) { $0.source = "unrelated undo" }
        undo.endUndoGrouping()
        try history.registerChange(
            from: try XCTUnwrap(document.snapshot), to: .init(documentID: document.id, source: "after"),
            using: undo, actionName: "Edit", current: { document.snapshot }, restore: { snapshot in
                document.source = snapshot.source
                document.restorations += 1
                undo.disableUndoRegistration()
            }, rejected: { document.failures.append($0) }
        )
        document.source = "after"
        undo.undo()
        undo.enableUndoRegistration()
        XCTAssertEqual(document.source, "before")
        XCTAssertEqual(document.failures, [.undoRegistrationDisabled])
        // The callback violated the balanced-registration contract. Foundation
        // may leave an unusable empty redo group; the adapter must report the
        // violation and must not clear unrelated history to hide that state.
        XCTAssertEqual(document.restorations, 1)
        XCTAssertTrue(undo.canUndo)
        undo.undo()
        XCTAssertEqual(unrelated.source, "unrelated undo")
        XCTAssertEqual(document.source, "before")
    }

    func testInvalidationWhileReadingCurrentSourcePreventsRestoration() throws {
        let document = Document("before"), history = CherriSourceUndoHistory(), undo = manager()
        var invalidateOnRead = false
        try history.registerChange(
            from: try XCTUnwrap(document.snapshot), to: .init(documentID: document.id, source: "after"),
            using: undo, actionName: "Edit", current: {
                if invalidateOnRead { history.invalidate() }
                return document.snapshot
            }, restore: { snapshot in
                document.source = snapshot.source
                document.restorations += 1
            }, rejected: { document.failures.append($0) }
        )
        document.source = "after"
        invalidateOnRead = true
        undo.undo()
        XCTAssertEqual(document.source, "after")
        XCTAssertEqual(document.restorations, 0)
        XCTAssertEqual(document.failures, [.historyInvalidated])
        XCTAssertFalse(undo.canRedo)
    }
}
