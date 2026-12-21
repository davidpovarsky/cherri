import Foundation
import SwiftUI
import UIKit

/// Bridges complete source publications to the existing CodeEditor UITextView.
/// Ordinary keyboard edits continue to use UIKit's own undo registrations.
@MainActor
final class CherriSourceEditorSession: ObservableObject {
    enum Failure: LocalizedError {
        case editorUnavailable, sourceChanged, composingText, publicationRejected

        var errorDescription: String? {
            switch self {
            case .editorUnavailable: return "The document editor is not available. Source was not replaced."
            case .sourceChanged: return "The source changed before this edit could be applied. Try the edit again."
            case .composingText: return "Finish the current text composition before applying this edit."
            case .publicationRejected: return "The editor could not retain the exact source replacement."
            }
        }
    }

    /// The smallest changed span with endpoints shared by both strings' extended
    /// grapheme boundaries. The native storage range may include one unchanged
    /// neighboring grapheme so CodeStorage never treats a source transaction as
    /// a one-character keyboard insertion or paired-bracket deletion.
    struct SourceReplacement {
        let range: NSRange
        let text: String
        private let changedRange: NSRange
        private let changedReplacementLength: Int
        private let oldLength: Int
        private let newLength: Int

        init(from before: String, to after: String) {
            let old = Array(before.utf16), new = Array(after.utf16)
            let oldString = before as NSString, newString = after as NSString
            oldLength = old.count
            newLength = new.count
            var prefix = 0
            while prefix < min(old.count, new.count), old[prefix] == new[prefix] { prefix += 1 }
            var suffix = 0
            while suffix < min(old.count, new.count) - prefix,
                  old[old.count - suffix - 1] == new[new.count - suffix - 1] { suffix += 1 }

            // Foundation splits CRLF into two composed sequences, while Swift
            // and the source editor treat it as one Character. Never leave a
            // publication endpoint between the two UTF-16 code units.
            func boundaryBefore(_ string: NSString, _ offset: Int) -> Int {
                guard offset > 0, offset < string.length else { return offset }
                let boundary = string.rangeOfComposedCharacterSequence(at: offset).location
                if boundary > 0, string.character(at: boundary - 1) == 13,
                   string.character(at: boundary) == 10 { return boundary - 1 }
                return boundary
            }
            func boundaryAfter(_ string: NSString, _ offset: Int) -> Int {
                guard offset > 0, offset < string.length else { return offset }
                let boundary = NSMaxRange(string.rangeOfComposedCharacterSequence(at: offset - 1))
                if boundary < string.length, string.character(at: boundary - 1) == 13,
                   string.character(at: boundary) == 10 { return boundary + 1 }
                return boundary
            }
            func commonPrefixBoundary(_ proposed: Int) -> Int {
                var boundary = proposed
                while boundary > 0 {
                    let previous = min(boundaryBefore(oldString, boundary), boundaryBefore(newString, boundary))
                    guard previous < boundary else { break }
                    boundary = previous
                }
                return boundary
            }
            func commonSuffixBoundary(_ proposed: Int) -> Int {
                var boundary = proposed
                while boundary > 0 {
                    let previous = min(old.count - boundaryAfter(oldString, old.count - boundary),
                                       new.count - boundaryAfter(newString, new.count - boundary))
                    guard previous < boundary else { break }
                    boundary = previous
                }
                return boundary
            }

            prefix = commonPrefixBoundary(prefix)
            suffix = commonSuffixBoundary(suffix)
            changedRange = NSRange(location: prefix, length: old.count - prefix - suffix)
            changedReplacementLength = new.count - prefix - suffix

            // The upstream editor intentionally completes keyboard input and
            // deletes adjacent bracket pairs. Including one existing grapheme
            // prevents either keyboard heuristic without replacing its delegate.
            let singleInsertion = changedRange.length == 0 && changedReplacementLength == 1
            let singleDeletion = changedRange.length == 1 && changedReplacementLength == 0
            if singleInsertion || singleDeletion {
                if prefix > 0 {
                    prefix = commonPrefixBoundary(prefix - 1)
                } else if suffix > 0 {
                    suffix = commonSuffixBoundary(suffix - 1)
                }
            }
            range = NSRange(location: prefix, length: old.count - prefix - suffix)
            text = newString.substring(with: NSRange(location: prefix, length: new.count - prefix - suffix))
        }

        func adjusting(_ selection: NSRange) -> NSRange {
            func adjusted(_ offset: Int) -> Int {
                if offset <= changedRange.location { return offset }
                if offset >= NSMaxRange(changedRange) {
                    return offset + changedReplacementLength - changedRange.length
                }
                return changedRange.location + changedReplacementLength
            }
            let beforeStart = min(max(0, selection.location), oldLength)
            let beforeLength = min(max(0, selection.length), oldLength - beforeStart)
            let start = min(newLength, adjusted(beforeStart))
            let end = min(newLength, adjusted(beforeStart + beforeLength))
            return NSRange(location: start, length: max(0, end - start))
        }
    }

    @MainActor
    private struct Position {
        let selection: NSRange
        let offset: CGPoint

        init(_ view: UITextView) {
            selection = view.selectedRange
            offset = view.contentOffset
        }

        private init(selection: NSRange, offset: CGPoint) {
            self.selection = selection
            self.offset = offset
        }

        func replacing(_ before: String, with after: String) -> Position {
            Position(selection: SourceReplacement(from: before, to: after).adjusting(selection), offset: offset)
        }

        func clamped(to source: String) -> NSRange {
            let count = source.utf16.count
            let location = min(max(0, selection.location), count)
            return NSRange(location: location, length: min(max(0, selection.length), count - location))
        }
    }

    @MainActor
    private final class Positions {
        let before: Position
        var after: Position
        init(_ view: UITextView) { before = Position(view); after = before }
    }

    @Published private(set) var canUndo = false
    @Published private(set) var canRedo = false
    @Published private(set) var canFind = false
    @Published private(set) var notice: String?
    private weak var editor: UITextView?
    private weak var manager: UndoManager?
    private var documentID: UUID?
    private let history = CherriSourceUndoHistory()
    private var readSource: (() -> CherriSourceUndoHistory.Snapshot?)?
    private var writeSource: ((String) -> Void)?
    private var didRestore: (() -> Void)?
    private var observers: [NSObjectProtocol] = []
    private var publishing = false

    deinit {
        for observer in observers { NotificationCenter.default.removeObserver(observer) }
    }

    /// Called by the pinned CodeEditor representable with the exact view it owns.
    /// Detachment identifies that same view, so a departing view cannot detach
    /// another document that has already attached to this session.
    func bind(_ view: UITextView, attached: Bool,
              current: @escaping () -> CherriSourceUndoHistory.Snapshot?,
              write: @escaping (String) -> Void,
              restored: @escaping () -> Void) {
        guard attached else {
            if editor === view { detach() }
            return
        }
        guard let snapshot = current() else { return }
        let nativeManager = view.undoManager
        if editor !== view || manager !== nativeManager || documentID != snapshot.documentID {
            detach()
            editor = view
            manager = nativeManager
            documentID = snapshot.documentID
            if let nativeManager {
                for name in [Notification.Name.NSUndoManagerDidUndoChange, Notification.Name.NSUndoManagerDidRedoChange,
                             Notification.Name.NSUndoManagerDidOpenUndoGroup, Notification.Name.NSUndoManagerDidCloseUndoGroup] {
                    observers.append(NotificationCenter.default.addObserver(
                        forName: name, object: nativeManager, queue: .main
                    ) { [weak self, weak nativeManager] _ in
                        Task { @MainActor in
                            guard let self, let nativeManager, self.manager === nativeManager else { return }
                            self.refreshAvailability()
                        }
                    })
                }
            }
        }
        view.isFindInteractionEnabled = true
        readSource = current
        writeSource = write
        didRestore = restored
        transactionDiagnostic("bind", in: view, using: nativeManager)
        // A representable callback may occur inside a SwiftUI update. Only
        // availability publication is deferred; editor identity is bound now.
        Task { @MainActor [weak self, weak view] in
            guard let self, let view, self.editor === view else { return }
            self.refreshAvailability()
        }
    }

    func detach() {
        editor?.findInteraction?.dismissFindNavigator()
        history.invalidate()
        for observer in observers { NotificationCenter.default.removeObserver(observer) }
        observers.removeAll()
        editor = nil
        manager = nil
        documentID = nil
        readSource = nil
        writeSource = nil
        didRestore = nil
        Task { @MainActor [weak self] in self?.refreshAvailability() }
    }

    /// Register immediately before the one synchronous publication. No second
    /// history is kept and neither the editor nor its native manager is replaced.
    @discardableResult
    func publish(_ source: String, actionName: String, coalescingID: UUID? = nil,
                 historyRestored: @escaping @MainActor (CherriSourceUndoHistory.Snapshot) -> Void = { _ in }) throws -> Bool {
        guard !publishing, let view = editor, view.window != nil,
              let manager, view.undoManager === manager,
              let before = currentSnapshot() else { throw Failure.editorUnavailable }
        guard view.markedTextRange == nil else { throw Failure.composingText }
        let after = CherriSourceUndoHistory.Snapshot(documentID: before.documentID, source: source)
        guard !before.matches(after) else { return false }
        let positions = Positions(view)
        publishing = true
        defer { publishing = false; refreshAvailability() }
        transactionDiagnostic("history-register-before", in: view, using: manager)
        try history.registerChange(
            from: before, to: after, using: manager, actionName: actionName,
            coalescingID: coalescingID, current: { [weak self, weak view, weak manager] in
                guard let self, let view, let manager, self.editor === view,
                      self.manager === manager else { return nil }
                return self.currentSnapshot()
            },
            restore: { [weak self, weak view, weak manager] snapshot in
                guard let self, let view, let manager, self.editor === view,
                      self.manager === manager, self.documentID == snapshot.documentID else { return }
                self.publishing = true
                defer { self.publishing = false; self.refreshAvailability() }
                do {
                    let position = snapshot.matches(before) ? positions.before : positions.after
                    try self.replace(snapshot, in: view, using: manager, position: position)
                    // This callback belongs to the exact native Undo entry and
                    // runs only after source, document and native storage agree.
                    historyRestored(snapshot)
                    self.didRestore?()
                } catch {
                    self.notice = error.localizedDescription
                }
            },
            rejected: { [weak self] _ in
                self?.notice = "This undo entry no longer matches the current document editor."
                self?.refreshAvailability()
            }
        )
        transactionDiagnostic("history-register-after", in: view, using: manager)
        do {
            try replace(after, in: view, using: manager,
                        position: positions.before.replacing(before.source, with: after.source))
            positions.after = Position(view)
            notice = nil
            return true
        } catch {
            history.invalidate()
            if readSource?()?.documentID == before.documentID {
                notice = error.localizedDescription
            }
            throw error
        }
    }

    /// Present UIKit's own panel only for the exact still-bound document. The
    /// caller first reveals Code; a delayed request cannot target a replacement
    /// document that happens to reuse the same native view.
    @discardableResult
    func showFind(replacing: Bool, documentID expected: UUID) -> Bool {
        guard !publishing, documentID == expected, let view = editor,
              view.window != nil, view.isSelectable, view.markedTextRange == nil,
              currentSnapshot()?.documentID == expected,
              !replacing || view.isEditable else { return false }
        view.isFindInteractionEnabled = true
        guard let find = view.findInteraction else { return false }
        view.window?.layoutIfNeeded()
        if find.isFindNavigatorVisible { find.dismissFindNavigator() }
        findTraitsDiagnostic("before-present", in: view)
        find.presentFindNavigator(showingReplace: replacing)
        findTraitsDiagnostic("after-present", in: view)
        return true
    }

    func dismissFind() { editor?.findInteraction?.dismissFindNavigator() }

    func undo() { performHistory(redo: false) }
    func redo() { performHistory(redo: true) }

    private func performHistory(redo: Bool) {
        guard !publishing, let view = editor, view.window != nil, view.markedTextRange == nil,
              let manager, view.undoManager === manager,
              !manager.isUndoing, !manager.isRedoing, manager.groupingLevel <= 1 else { return }
        if redo {
            guard manager.canRedo else { return }
            manager.redo()
        } else {
            guard manager.canUndo else { return }
            manager.undo()
        }
        refreshAvailability()
    }

    private func currentSnapshot() -> CherriSourceUndoHistory.Snapshot? {
        guard let view = editor, let manager, view.undoManager === manager,
              let snapshot = readSource?(), snapshot.documentID == documentID,
              (view.text ?? "").utf8.elementsEqual(snapshot.source.utf8) else { return nil }
        return snapshot
    }

    private func replace(_ snapshot: CherriSourceUndoHistory.Snapshot, in view: UITextView,
                         using manager: UndoManager, position: Position) throws {
        guard editor === view, self.manager === manager, view.undoManager === manager,
              let current = readSource?(), current.documentID == snapshot.documentID,
              documentID == snapshot.documentID, let writeSource else { throw Failure.sourceChanged }
        guard view.markedTextRange == nil else { throw Failure.composingText }
        func rejectedPublication(at stage: String) -> Failure {
            #if DEBUG
            // Keep source contents private while distinguishing the original
            // transaction guards in actual native failure evidence.
            let document = readSource?()
            let native = view.text ?? ""
            print("[CHERRI_SOURCE_PUBLICATION_REJECTED] stage=\(stage) sameEditor=\(editor === view) sameSessionManager=\(self.manager === manager) sameNativeManager=\(view.undoManager === manager) sameDocument=\(document?.documentID == snapshot.documentID && documentID == snapshot.documentID) documentRequested=\(document?.matches(snapshot) == true) documentPrevious=\(document?.matches(current) == true) nativeRequested=\(native.utf8.elementsEqual(snapshot.source.utf8)) nativePrevious=\(native.utf8.elementsEqual(current.source.utf8)) registrationEnabled=\(manager.isUndoRegistrationEnabled) groupingLevel=\(manager.groupingLevel) firstResponder=\(view.isFirstResponder) marked=\(view.markedTextRange != nil)")
            #endif
            return .publicationRejected
        }
        guard manager.isUndoRegistrationEnabled else { throw rejectedPublication(at: "registration") }
        let previousPosition = Position(view)
        guard (view.text ?? "").utf8.elementsEqual(current.source.utf8) else { throw Failure.sourceChanged }
        do {
            // Verify the actual document write before changing native storage.
            // A failed writer must not leave the editor showing an uncommitted edit.
            transactionDiagnostic("writer-before", in: view, using: manager)
            writeSource(snapshot.source)
            transactionDiagnostic("writer-after", in: view, using: manager)
            guard let retained = readSource?(), retained.matches(snapshot),
                  editor === view, self.manager === manager, view.undoManager === manager,
                  documentID == snapshot.documentID else { throw rejectedPublication(at: "document-write") }
            let native = view.text ?? ""
            guard native.utf8.elementsEqual(current.source.utf8)
                    || native.utf8.elementsEqual(snapshot.source.utf8) else { throw Failure.sourceChanged }
            // Keep UIKit's native editing and history bookkeeping in the path.
            // The pinned editor applies literal code traits to shared text views.
            transactionDiagnostic("native-storage-before", in: view, using: manager)
            if !native.utf8.elementsEqual(snapshot.source.utf8) {
                guard replaceNativeSource(snapshot.source, in: view, using: manager) else { throw rejectedPublication(at: "native-range") }
            }
            transactionDiagnostic("native-storage-after", in: view, using: manager)
            guard let observed = currentSnapshot(), observed.matches(snapshot) else { throw rejectedPublication(at: "native-replacement") }
            // Only now, against the new storage, restore a valid UTF-16 selection.
            // The real delegate propagates it back to CodeEditor.Position.
            transactionDiagnostic("selection-before", in: view, using: manager)
            view.selectedRange = position.clamped(to: snapshot.source)
            transactionDiagnostic("selection-after", in: view, using: manager)
            // CodeEditor uses TextKit 2. Source storage equality alone does not
            // establish that its unfocused viewport has painted the new text.
            transactionDiagnostic("layout-before", in: view, using: manager)
            view.setNeedsLayout()
            if !view.isHidden, !view.bounds.isEmpty {
                view.layoutIfNeeded()
                transactionDiagnostic("layout-after", in: view, using: manager)
                view.textLayoutManager?.textViewportLayoutController.layoutViewport()
                transactionDiagnostic("viewport-after", in: view, using: manager)
            }
            transactionDiagnostic("offset-before", in: view, using: manager)
            view.setContentOffset(position.offset, animated: false)
            transactionDiagnostic("offset-after", in: view, using: manager)
            guard let final = currentSnapshot(), final.matches(snapshot) else { throw rejectedPublication(at: "viewport-layout") }
        } catch {
            // Synchronous callbacks can switch documents. Never restore an old
            // snapshot into that new document, even when the same view survives.
            if editor === view, self.manager === manager, view.undoManager === manager,
               documentID == current.documentID, readSource?()?.documentID == current.documentID {
                transactionDiagnostic("rollback-writer-before", in: view, using: manager)
                writeSource(current.source)
                transactionDiagnostic("rollback-writer-after", in: view, using: manager)
                if let restored = readSource?(), restored.matches(current),
                   editor === view, self.manager === manager, view.undoManager === manager {
                    if replaceNativeSource(current.source, in: view, using: manager, diagnosticPhase: "rollback"),
                       let verified = currentSnapshot(), verified.matches(current) {
                        view.selectedRange = previousPosition.clamped(to: current.source)
                        view.setContentOffset(previousPosition.offset, animated: false)
                    }
                }
            }
            throw error
        }
    }

    private func replaceNativeSource(_ source: String, in view: UITextView, using manager: UndoManager,
                                     diagnosticPhase: String = "publication") -> Bool {
        guard view.undoManager === manager, manager.isUndoRegistrationEnabled else { return false }
        let before = view.text ?? ""
        let change = SourceReplacement(from: before, to: source)
        guard change.range.length > 0 || !change.text.isEmpty else { return true }
        let beginning = view.beginningOfDocument
        guard let start = view.position(from: beginning, offset: change.range.location),
              let end = view.position(from: beginning, offset: NSMaxRange(change.range)),
              view.offset(from: beginning, to: start) == change.range.location,
              view.offset(from: beginning, to: end) == NSMaxRange(change.range),
              let range = view.textRange(from: start, to: end) else { return false }
        guard let content = view.textLayoutManager?.textContentManager as? NSTextContentStorage,
              let storage = content.textStorage,
              storage.string.utf8.elementsEqual(before.utf8),
              change.range.location >= 0, change.range.length >= 0,
              change.range.location <= storage.length,
              change.range.length <= storage.length - change.range.location else { return false }
        #if DEBUG
        let diagnostics = ProcessInfo.processInfo.environment["CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS"] == "1"
        let diagnosticObserver: NSObjectProtocol?
        if diagnostics {
            print("[CHERRI_SOURCE_NATIVE_BEFORE] phase=\(diagnosticPhase) undoing=\(view.undoManager?.isUndoing == true) redoing=\(view.undoManager?.isRedoing == true) smartQuotes=\(view.smartQuotesType.rawValue) smartDashes=\(view.smartDashesType.rawValue) smartInsertDelete=\(view.smartInsertDeleteType.rawValue) autocorrection=\(view.autocorrectionType.rawValue) \(Self.replacementDiagnostic(before, expected: source))")
            let old = before as NSString
            let validRange = change.range.location >= 0 && change.range.length >= 0
                && change.range.location <= old.length && change.range.length <= old.length - change.range.location
            let fragment = validRange ? old.substring(with: change.range) : nil
            let nativeFragment = view.text(in: range)
            print("[CHERRI_SOURCE_NATIVE_RANGE] phase=\(diagnosticPhase) range=\(change.range) replacementUTF16=\(change.text.utf16.count) oldRangeValid=\(validRange) oldFragmentAvailable=\(fragment != nil) \(Self.replacementDiagnostic(nativeFragment, expected: fragment))")
            if let storage = (view.textLayoutManager?.textContentManager as? NSTextContentStorage)?.textStorage {
                diagnosticObserver = NotificationCenter.default.addObserver(
                    forName: NSTextStorage.didProcessEditingNotification, object: storage, queue: nil
                ) { notification in
                    MainActor.assumeIsolated {
                        guard let storage = notification.object as? NSTextStorage,
                              storage.editedMask.contains(.editedCharacters) else { return }
                        print("[CHERRI_SOURCE_NATIVE_EDIT] phase=\(diagnosticPhase) range=\(storage.editedRange) delta=\(storage.changeInLength) \(Self.replacementDiagnostic(storage.string, expected: source))")
                    }
                }
            } else {
                diagnosticObserver = nil
                print("[CHERRI_SOURCE_NATIVE_EDIT] phase=\(diagnosticPhase) storageAvailable=false")
            }
        } else {
            diagnosticObserver = nil
        }
        defer {
            if let diagnosticObserver { NotificationCenter.default.removeObserver(diagnosticObserver) }
        }
        #endif
        // Direct storage mutation can reset UIKit's manager while registration
        // is disabled, discarding history and unbalancing the enclosing enable.
        // Use its native input transaction; both editor and shared minimap have
        // the same literal code traits in the pinned dependency patch.
        // Disable automatic registration only around the native replacement.
        // Document writers and rollback callbacks may themselves edit storage;
        // they must not run inside an outstanding disable/enable pair.
        do {
            transactionDiagnostic("disable-before", in: view, using: manager)
            manager.disableUndoRegistration()
            transactionDiagnostic("disable-after", in: view, using: manager)
            defer {
                transactionDiagnostic("enable-before", in: view, using: manager)
                manager.enableUndoRegistration()
                transactionDiagnostic("enable-after", in: view, using: manager)
            }
            transactionDiagnostic("native-input-before", in: view, using: manager)
            view.replace(range, withText: change.text)
            transactionDiagnostic("native-input-after", in: view, using: manager)
        }
        NotificationCenter.default.post(name: UITextView.textDidChangeNotification, object: view)
        transactionDiagnostic("notification-after", in: view)
        #if DEBUG
        if diagnostics {
            let nativeAfter = view.text
            let documentAfter = readSource?()?.source
            let documentNativeExact = nativeAfter.flatMap { native in
                documentAfter.map { $0.utf8.elementsEqual(native.utf8) }
            }
            print("[CHERRI_SOURCE_NATIVE_RESULT] phase=\(diagnosticPhase) documentAvailable=\(documentAfter != nil) documentNativeExact=\(documentNativeExact.map(String.init) ?? "unavailable") \(Self.replacementDiagnostic(nativeAfter, expected: source))")
        }
        #endif
        return true
    }

    #if DEBUG
    /// Opt-in metadata for the real replacement call; never log a complete source.
    private static func replacementDiagnostic(_ actual: String?, expected: String?) -> String {
        guard let actual, let expected else {
            return "actualAvailable=\(actual != nil) expectedAvailable=\(expected != nil)"
        }
        let actualUnits = Array(actual.utf16), expectedUnits = Array(expected.utf16)
        var first = 0
        while first < min(actualUnits.count, expectedUnits.count), actualUnits[first] == expectedUnits[first] {
            first += 1
        }
        let differs = first < max(actualUnits.count, expectedUnits.count)
        let actualUnit = differs && first < actualUnits.count ? String(actualUnits[first]) : "unavailable"
        let expectedUnit = differs && first < expectedUnits.count ? String(expectedUnits[first]) : "unavailable"
        return "exactUTF8=\(actual.utf8.elementsEqual(expected.utf8)) canonicalEqual=\(actual == expected) actualUTF8=\(actual.utf8.count) expectedUTF8=\(expected.utf8.count) actualUTF16=\(actualUnits.count) expectedUTF16=\(expectedUnits.count) firstUTF16=\(differs ? String(first) : "none") actualUnit=\(actualUnit) expectedUnit=\(expectedUnit) actualCR=\(actualUnits.filter { $0 == 13 }.count) expectedCR=\(expectedUnits.filter { $0 == 13 }.count) actualLF=\(actualUnits.filter { $0 == 10 }.count) expectedLF=\(expectedUnits.filter { $0 == 10 }.count)"
    }
    #endif


    /// Passive tracing for the two original Native24 failures. No tracing reads
    /// or observer/input/history changes occur without DEBUG and the opt-in flag.
    private func transactionDiagnostic(_ stage: String, in view: UITextView,
                                       using requestedManager: UndoManager? = nil) {
        #if DEBUG
        guard ProcessInfo.processInfo.environment["CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS"] == "1" else { return }
        let observed = requestedManager ?? view.undoManager
        let registration = observed.map { String($0.isUndoRegistrationEnabled) } ?? "unavailable"
        let grouping = observed.map { String($0.groupingLevel) } ?? "unavailable"
        let automatic = observed.map { String($0.groupsByEvent) } ?? "unavailable"
        let native = view.text ?? ""
        let snapshot = readSource?()
        let exact = snapshot.map { String($0.source.utf8.elementsEqual(native.utf8)) } ?? "unavailable"
        print("[CHERRI_SOURCE_TRANSACTION_STAGE] stage=\(stage) managerAvailable=\(observed != nil) sameSessionManager=\(observed.map { self.manager === $0 } == true) sameNativeManager=\(observed.map { view.undoManager === $0 } == true) sameEditor=\(editor === view) sameDocument=\(snapshot?.documentID == documentID) registrationEnabled=\(registration) groupingLevel=\(grouping) groupsByEvent=\(automatic) undoing=\(observed?.isUndoing == true) redoing=\(observed?.isRedoing == true) publishing=\(publishing) firstResponder=\(view.isFirstResponder) marked=\(view.markedTextRange != nil) nativeUTF8=\(native.utf8.count) documentNativeExact=\(exact) smartQuotes=\(view.smartQuotesType.rawValue) smartDashes=\(view.smartDashesType.rawValue) smartInsertDelete=\(view.smartInsertDeleteType.rawValue) autocorrection=\(view.autocorrectionType.rawValue)")
        #endif
    }

    private func findTraitsDiagnostic(_ stage: String, in view: UITextView) {
        #if DEBUG
        guard ProcessInfo.processInfo.environment["CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS"] == "1" else { return }
        transactionDiagnostic("find-" + stage, in: view)
        let content = view.textLayoutManager?.textContentManager
        var pending = view.subviews
        var inspected = 0
        var textViews = 0
        while inspected < 64, let child = pending.popLast() {
            inspected += 1
            pending.append(contentsOf: child.subviews)
            guard let text = child as? UITextView else { continue }
            textViews += 1
            print("[CHERRI_SOURCE_FIND_TEXT_VIEW] stage=\(stage) ordinal=\(textViews) type=\(String(reflecting: type(of: text))) sameContent=\(content != nil && text.textLayoutManager?.textContentManager === content) editable=\(text.isEditable) selectable=\(text.isSelectable) hidden=\(text.isHidden) smartQuotes=\(text.smartQuotesType.rawValue) smartDashes=\(text.smartDashesType.rawValue) smartInsertDelete=\(text.smartInsertDeleteType.rawValue) autocorrection=\(text.autocorrectionType.rawValue)")
        }
        print("[CHERRI_SOURCE_FIND_TEXT_VIEWS] stage=\(stage) inspected=\(inspected) nestedTextViews=\(textViews) remainingViews=\(pending.count)")
        #endif
    }

    private func refreshAvailability() {
        let valid = editor != nil && editor?.undoManager === manager && documentID != nil
        let undo = valid && manager?.canUndo == true
        let redo = valid && manager?.canRedo == true
        if canUndo != undo { canUndo = undo }
        if canRedo != redo { canRedo = redo }
        let find = valid && editor?.isSelectable == true
        if canFind != find { canFind = find }
    }
}
