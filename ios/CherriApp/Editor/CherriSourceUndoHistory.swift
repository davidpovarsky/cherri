import Foundation

/// Registers already-validated source edits in the editor's existing undo manager.
/// Source snapshots are original document text, never reconstructed native output.
@MainActor
final class CherriSourceUndoHistory {
    struct Snapshot: Sendable {
        let documentID: UUID
        let source: String

        func matches(_ other: Snapshot) -> Bool {
            documentID == other.documentID && source.utf8.elementsEqual(other.source.utf8)
        }
    }

    enum Failure: Error, Equatable {
        case documentUnavailable
        case differentDocument
        case staleSource
        case undoRegistrationDisabled
        case reentrantEdit
        case restorationRejected
        case historyInvalidated
    }

    @MainActor
    private final class Entry {
        var expected: Snapshot
        let replacement: Snapshot
        let actionName: String
        let current: @MainActor () -> Snapshot?
        let restore: @MainActor (Snapshot) -> Void
        var restoreExpected: @MainActor (Snapshot) -> Void
        let rejected: @MainActor (Failure) -> Void

        init(expected: Snapshot, replacement: Snapshot, actionName: String,
             current: @escaping @MainActor () -> Snapshot?,
             restore: @escaping @MainActor (Snapshot) -> Void,
             rejected: @escaping @MainActor (Failure) -> Void) {
            self.expected = expected
            self.replacement = replacement
            self.actionName = actionName
            self.current = current
            self.restore = restore
            self.restoreExpected = restore
            self.rejected = rejected
        }

        var reversed: Entry {
            let reversed = Entry(expected: replacement, replacement: expected, actionName: actionName,
                                 current: current, restore: restoreExpected, rejected: rejected)
            reversed.restoreExpected = restore
            return reversed
        }
    }

    private weak var manager: UndoManager?
    private var documentID: UUID?
    private var isRestoring = false
    // One explicitly owned parameter presentation can advance its existing
    // native Undo target. UIKit still owns the stack and all Undo/Redo ordering.
    private var coalescing: (id: UUID, entry: Entry)?

    /// Call inside the synchronous publication block, immediately before writing
    /// `after.source`. The full-source compiler validation belongs to the caller.
    /// The supplied manager must be the one used by the original native editor.
    /// `restore` must finish synchronously and leave any native undo-registration
    /// disable/enable calls balanced. It must not replace the editor or manager.
    @discardableResult
    func registerChange(
        from before: Snapshot,
        to after: Snapshot,
        using undoManager: UndoManager,
        actionName: String,
        coalescingID: UUID? = nil,
        current: @escaping @MainActor () -> Snapshot?,
        restore: @escaping @MainActor (Snapshot) -> Void,
        rejected: @escaping @MainActor (Failure) -> Void
    ) throws -> Bool {
        guard !isRestoring, !undoManager.isUndoing, !undoManager.isRedoing else {
            throw Failure.reentrantEdit
        }
        guard before.documentID == after.documentID else { throw Failure.differentDocument }
        try requireCurrent(before, read: current)
        guard !before.matches(after) else { return false }
        guard undoManager.isUndoRegistrationEnabled else { throw Failure.undoRegistrationDisabled }

        if manager !== undoManager || documentID != before.documentID {
            invalidate()
            manager = undoManager
            documentID = before.documentID
        }

        if let id = coalescingID, let active = coalescing,
           active.id == id, active.entry.actionName == actionName,
           active.entry.expected.matches(before), undoManager.canUndo,
           undoManager.undoActionName == actionName {
            active.entry.expected = after
            // Undo restores the first native position; Redo restores the
            // last accepted publication's position, including UTF-16 deltas.
            active.entry.restoreExpected = restore
            return true
        }
        coalescing = nil
        let entry = Entry(expected: after, replacement: before, actionName: actionName,
                          current: current, restore: restore, rejected: rejected)
        // Respect a group owned by UIKit. When invoked without one, create only
        // the group needed for this one source transaction.
        let ownsGroup = undoManager.groupingLevel == 0
        if ownsGroup { undoManager.beginUndoGrouping() }
        register(entry, using: undoManager)
        if ownsGroup { undoManager.endUndoGrouping() }
        if let id = coalescingID { coalescing = (id, entry) }
        return true
    }

    /// Remove only this adapter's entries when the document/manager departs.
    /// Other UIKit edits and other documents' targets are never cleared.
    func invalidate() {
        coalescing = nil
        manager?.removeAllActions(withTarget: self)
        manager = nil
        documentID = nil
    }

    private func requireCurrent(_ expected: Snapshot, read: () -> Snapshot?) throws {
        guard let actual = read() else { throw Failure.documentUnavailable }
        guard actual.documentID == expected.documentID else { throw Failure.differentDocument }
        guard actual.source.utf8.elementsEqual(expected.source.utf8) else { throw Failure.staleSource }
    }

    private func register(_ entry: Entry, using undoManager: UndoManager) {
        undoManager.registerUndo(withTarget: self) { target in
            // UIKit invokes editing actions on its main thread. Do not schedule
            // asynchronously: redo registration must occur within this undo event.
            MainActor.assumeIsolated { target.replay(entry) }
        }
        undoManager.setActionName(entry.actionName)
    }

    private func replay(_ entry: Entry) {
        coalescing = nil
        guard let undoManager = manager, documentID == entry.expected.documentID else {
            entry.rejected(.differentDocument)
            return
        }
        do {
            guard !isRestoring else { throw Failure.reentrantEdit }
            isRestoring = true
            defer { isRestoring = false }
            try requireCurrent(entry.expected, read: entry.current)
            guard manager === undoManager, documentID == entry.expected.documentID else {
                throw Failure.historyInvalidated
            }
            guard undoManager.isUndoRegistrationEnabled else { throw Failure.undoRegistrationDisabled }
            entry.restore(entry.replacement)
            guard let actual = entry.current(), actual.matches(entry.replacement) else {
                throw Failure.restorationRejected
            }
            // Document callbacks may synchronously detach the editor or disable
            // its native history. Never resurrect redo after that invalidation.
            guard manager === undoManager, documentID == entry.expected.documentID else {
                throw Failure.historyInvalidated
            }
            guard undoManager.isUndoRegistrationEnabled else { throw Failure.undoRegistrationDisabled }
            // UndoManager supplies redo ordering; no second history is maintained.
            register(entry.reversed, using: undoManager)
        } catch let failure as Failure {
            invalidate()
            entry.rejected(failure)
        } catch {
            invalidate()
            entry.rejected(.restorationRejected)
        }
    }
}
