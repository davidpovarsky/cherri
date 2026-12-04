import Combine
import Foundation
import UIKit

/// A non-owning connection to the existing CodeEditorView's UIKit editor.
/// The containing document supplies identity; text alone never identifies it.
@MainActor
final class CherriNativeEditorSession: ObservableObject {
    let sourceHistory = CherriSourceUndoHistory()

    @Published private(set) var canUndo = false
    @Published private(set) var canRedo = false
    @Published private(set) var canFind = false

    private weak var editor: UITextView?
    private weak var observedManager: UndoManager?
    private var documentID: UUID?
    private var editorObservations = Set<AnyCancellable>()
    private var managerObservations = Set<AnyCancellable>()

    /// Discovery is owned by the original editor's local native anchor.
    @discardableResult
    func attach(_ view: UITextView, documentID: UUID, source: String) -> Bool {
        guard view.window != nil, view.isSelectable,
              (view.text ?? "").utf8.elementsEqual(source.utf8) else { return false }
        if editor !== view || self.documentID != documentID {
            detach()
            editor = view
            self.documentID = documentID
            for name in [UITextView.textDidBeginEditingNotification,
                         UITextView.textDidChangeNotification,
                         UITextView.textDidEndEditingNotification] {
                NotificationCenter.default.publisher(for: name, object: view)
                    .receive(on: DispatchQueue.main)
                    .sink { [weak self] _ in
                        MainActor.assumeIsolated { self?.refreshAvailability() }
                    }
                    .store(in: &editorObservations)
            }
        }
        refreshAvailability()
        return true
    }

    /// A delayed departure notification for one document cannot detach another.
    func detach(documentID expected: UUID? = nil) {
        if let expected, expected != documentID { return }
        sourceHistory.invalidate()
        editor?.findInteraction?.dismissFindNavigator()
        editorObservations.removeAll()
        managerObservations.removeAll()
        editor = nil
        observedManager = nil
        documentID = nil
        setAvailability(undo: false, redo: false, find: false)
    }

    func undoManager(for documentID: UUID, source: String) -> UndoManager? {
        guard checkedEditor(documentID: documentID, source: source) != nil else { return nil }
        refreshAvailability()
        return observedManager
    }

    /// Apply already validated source through the original UIKit property before
    /// updating the SwiftUI Binding. This also preserves NFC/NFD byte changes
    /// that the dependency's canonically equivalent String comparison can miss.
    /// Restore callers invoke it synchronously inside the native undo event.
    @discardableResult
    func replaceNativeSource(from expected: String, to replacement: String, documentID: UUID) -> Bool {
        guard let editor = checkedEditor(documentID: documentID, source: expected) else { return false }
        if !expected.utf8.elementsEqual(replacement.utf8) { editor.text = replacement }
        return (editor.text ?? "").utf8.elementsEqual(replacement.utf8)
    }

    @discardableResult
    func undo(documentID: UUID, source: String) -> Bool {
        guard let manager = undoManager(for: documentID, source: source),
              manager.isUndoRegistrationEnabled, !manager.isUndoing, !manager.isRedoing,
              manager.canUndo else { return false }
        manager.undo()
        refreshAvailability()
        return true
    }

    @discardableResult
    func redo(documentID: UUID, source: String) -> Bool {
        guard let manager = undoManager(for: documentID, source: source),
              manager.isUndoRegistrationEnabled, !manager.isUndoing, !manager.isRedoing,
              manager.canRedo else { return false }
        manager.redo()
        refreshAvailability()
        return true
    }

    @discardableResult
    func showFind(replacing: Bool, documentID: UUID, source: String) -> Bool {
        guard let editor = checkedEditor(documentID: documentID, source: source),
              !replacing || editor.isEditable else { return false }
        editor.isFindInteractionEnabled = true
        guard let find = editor.findInteraction else { return false }
        find.presentFindNavigator(showingReplace: replacing)
        return true
    }

    func dismissFind() { editor?.findInteraction?.dismissFindNavigator() }

    func refreshAvailability() {
        guard let editor, editor.window != nil, documentID != nil else {
            setAvailability(undo: false, redo: false, find: false)
            return
        }
        let manager = editor.undoManager
        if observedManager !== manager {
            sourceHistory.invalidate()
            managerObservations.removeAll()
            observedManager = manager
            if let manager {
                // Do not observe checkpoint: querying canRedo itself posts one.
                for name in [Notification.Name.NSUndoManagerDidUndoChange,
                             Notification.Name.NSUndoManagerDidRedoChange,
                             Notification.Name.NSUndoManagerDidCloseUndoGroup] {
                    NotificationCenter.default.publisher(for: name, object: manager)
                        .receive(on: DispatchQueue.main)
                        .sink { [weak self] _ in
                            MainActor.assumeIsolated { self?.refreshAvailability() }
                        }
                        .store(in: &managerObservations)
                }
            }
        }
        let ready = manager?.isUndoRegistrationEnabled == true
            && manager?.isUndoing == false && manager?.isRedoing == false
        setAvailability(undo: ready && manager?.canUndo == true,
                        redo: ready && manager?.canRedo == true, find: editor.isSelectable)
    }

    private func checkedEditor(documentID: UUID, source: String) -> UITextView? {
        guard self.documentID == documentID, let editor, editor.window != nil,
              (editor.text ?? "").utf8.elementsEqual(source.utf8) else { return nil }
        return editor
    }

    private func setAvailability(undo: Bool, redo: Bool, find: Bool) {
        if canUndo != undo { canUndo = undo }
        if canRedo != redo { canRedo = redo }
        if canFind != find { canFind = find }
    }
}
