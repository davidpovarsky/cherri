import Foundation
import SwiftUI
import UIKit

enum CherriEditorNavigationText {
    static func localized(_ key: String, _ fallback: String, bundle: Bundle = .main) -> String {
        bundle.localizedString(forKey: key, value: fallback, table: "EditorNavigation")
    }

    static var action: String { localized("definition.action", "Go to Definition") }
    static var hint: String { localized("definition.hint", "Selects and reveals the symbol's definition in this document") }
    static var dismiss: String { localized("definition.dismiss", "Dismiss") }
    static var lookupFailed: String { localized("definition.lookupFailed", "Definition lookup failed. Try again.") }
    static var revealFailed: String { localized("definition.revealFailed", "The definition could not be shown in this editor.") }

    static func location(line: Int, column: Int, bundle: Bundle = .main) -> String {
        String.localizedStringWithFormat(localized("definition.location", "Definition at %1$ld:%2$ld", bundle: bundle),
                                         line + 1, column + 1)
    }
}

/// A selection in the exact source snapshot used by the existing mobile bridge.
/// This translates source coordinates only; it never edits or reconstructs text.
struct CherriSourceNavigation {
    let id = UUID()
    let source: String
    let selection: NSRange
    let line: Int
    let column: Int

    let messageOverride: String?
    let owner: Owner?
    private(set) var authorizesReveal: (@MainActor () -> Bool)?

    struct Owner: Equatable {
        let documentID: UUID
        let languageOwnerID: UUID
    }

    init(source: String, selection: NSRange, line: Int, column: Int,
         messageOverride: String? = nil, owner: Owner? = nil,
         authorizesReveal: (@MainActor () -> Bool)? = nil) {
        self.source = source
        self.selection = selection
        self.line = line
        self.column = column
        self.messageOverride = messageOverride
        self.owner = owner
        self.authorizesReveal = authorizesReveal
    }

    func owned(by owner: Owner, authorizesReveal: @escaping @MainActor () -> Bool) -> Self {
        Self(source: source, selection: selection, line: line, column: column,
             messageOverride: messageOverride, owner: owner, authorizesReveal: authorizesReveal)
    }

    /// Rebind the render-local validator without replacing this navigation's identity.
    func authorizing(_ check: @escaping @MainActor () -> Bool) -> Self {
        var copy = self
        copy.authorizesReveal = check
        return copy
    }

    enum Failure: Error, Equatable {
        case stale, invalidSelection, notFound, unsupportedTarget, invalidRange

        var message: String {
            switch self {
            case .stale: return CherriEditorNavigationText.localized("definition.stale", "The document or cursor changed. Try Go to Definition again.")
            case .invalidSelection: return CherriEditorNavigationText.localized("definition.invalidSelection", "Place the cursor on a symbol to go to its definition.")
            case .notFound: return CherriEditorNavigationText.localized("definition.notFound", "No definition found")
            case .unsupportedTarget: return CherriEditorNavigationText.localized("definition.unsupportedTarget", "This definition is outside the current document.")
            case .invalidRange: return CherriEditorNavigationText.localized("definition.invalidRange", "The definition location is not valid for this document.")
            }
        }
    }

    var message: String { messageOverride ?? CherriEditorNavigationText.location(line: line, column: column) }

    func matches(_ current: CherriCompletionRequest) -> Bool {
        current.selection == selection && source.utf16.elementsEqual(current.source.utf16)
    }

    static func resolve(_ response: CherriDefinitionResponse,
                        requested: CherriCompletionRequest,
                        current: CherriCompletionRequest) -> Result<Self, Failure> {
        guard requested == current else { return .failure(.stale) }
        let units = Array(requested.source.utf16)
        guard let caret = requested.selection, valid(caret, in: units) else {
            return .failure(.invalidSelection)
        }
        guard response.ok else { return .failure(.notFound) }
        // definitionForMobile opens exactly this source-only URI. Do not apply
        // a file, include, URL or missing-origin range to the current document.
        guard response.uri == "file:///mobile.cherri" else { return .failure(.unsupportedTarget) }
        guard let range = response.range else { return .failure(.invalidRange) }
        guard let selection = selection(for: range, in: requested.source) else {
            return .failure(.invalidRange)
        }
        return .success(Self(source: requested.source, selection: selection,
                             line: range.start.line, column: range.start.character))
    }

    /// Translate a range only within its authenticated source snapshot.
    /// Both definition and reference navigation use these original UTF-16 rules.
    static func selection(for range: CherriWireRange, in source: String, allowEmpty: Bool = false) -> NSRange? {
        let units = Array(source.utf16)
        let starts = [0] + units.indices.filter { units[$0] == 10 }.map { $0 + 1 }

        func offset(_ position: CherriWirePosition) -> Int? {
            guard position.line >= 0, position.line < starts.count, position.character >= 0 else { return nil }
            let start = starts[position.line]
            var end = position.line + 1 < starts.count ? starts[position.line + 1] - 1 : units.count
            if end > start && units[end - 1] == 13 { end -= 1 }
            guard position.character <= end - start else { return nil }
            let result = start + position.character
            return boundary(result, in: units) ? result : nil
        }

        guard let start = offset(range.start), let end = offset(range.end),
              start <= end, allowEmpty || start < end else { return nil }
        return NSRange(location: start, length: end - start)
    }

    private static func valid(_ range: NSRange, in units: [UInt16]) -> Bool {
        guard range.location != NSNotFound, range.location >= 0, range.length >= 0,
              range.location <= units.count, range.length <= units.count - range.location else { return false }
        return boundary(range.location, in: units) && boundary(range.location + range.length, in: units)
    }

    private static func boundary(_ offset: Int, in units: [UInt16]) -> Bool {
        !(offset > 0 && offset < units.count && (0xD800...0xDBFF).contains(units[offset - 1])
          && (0xDC00...0xDFFF).contains(units[offset]))
    }

    @MainActor
    static func announce(_ message: String) {
        UIAccessibility.post(notification: .announcement, argument: message)
    }
}

/// CodeEditor.Position owns selection. Its pinned UIKit implementation does not
/// reveal that selection, so this anchor asks the same UITextView to reveal its
/// actual native range after SwiftUI has delivered the position binding.
/// No estimated line heights, delegate replacement or source mutation is used.
@MainActor
struct CherriSourceNavigationReveal: UIViewRepresentable {
    let navigation: CherriSourceNavigation?
    let source: String
    var nativeEditorDocumentID: UUID? = nil
    var onNativeEditorResolved: ((UITextView) -> Void)? = nil
    var selectionDelivery: CherriSourceSelectionDelivery? = nil
    var nativeEditorOwner: CherriSourceNavigation.Owner? = nil
    let completed: (UUID, Bool) -> Void

    func makeUIView(context: Context) -> Anchor {
        let view = Anchor()
        view.isUserInteractionEnabled = false
        view.isAccessibilityElement = false
        return view
    }

    func updateUIView(_ view: Anchor, context: Context) {
        view.navigation = navigation
        view.source = source
        view.documentID = nativeEditorDocumentID
        view.resolved = onNativeEditorResolved
        view.completed = completed
        view.nativeEditorOwner = nativeEditorOwner
        view.selectionDelivery = selectionDelivery
        if onNativeEditorResolved == nil { view.resetResolution() }
        view.scheduleResolution()
        view.scheduleReveal()
    }

    final class Anchor: UIView {
        var navigation: CherriSourceNavigation?
        var source = ""
        var documentID: UUID?
        var resolved: ((UITextView) -> Void)?
        var completed: ((UUID, Bool) -> Void)?
        var nativeEditorOwner: CherriSourceNavigation.Owner?
        var selectionDelivery: CherriSourceSelectionDelivery? {
            didSet {
                if oldValue !== selectionDelivery {
#if DEBUG
                    if navigation != nil || oldValue?.traceNavigationID != nil {
                        CherriSourceSelectionTrace.record(.anchorDeliveryChanged,
                            navigationID: navigation?.id ?? oldValue?.traceNavigationID,
                            deliveryID: selectionDelivery?.traceID, previousDeliveryID: oldValue?.traceID,
                            anchor: self, owner: nativeEditorOwner, target: navigation?.selection,
                            flags: ["hasPendingPublication": scheduledDelivery != nil,
                                    "alreadyCompleted": navigation?.id == completedID])
                    }
#endif
                    oldValue?.detach(from: self)
                    scheduledDelivery = nil
                }
            }
        }
        private var scheduledDelivery: CherriSourceSelectionDelivery.Ticket?
        private var scheduledID: UUID?
        private var completedID: UUID?
        private var resolutionScheduled = false
        private weak var lastResolvedEditor: UITextView?
        private weak var lastResolvedManager: UndoManager?
        private var lastResolvedDocumentID: UUID?
        private var lastResolvedSource: String?

        override func didMoveToWindow() {
            super.didMoveToWindow()
#if DEBUG
            if navigation != nil {
                CherriSourceSelectionTrace.record(.anchorWindowChanged,
                    navigationID: navigation?.id, deliveryID: selectionDelivery?.traceID,
                    anchor: self, owner: nativeEditorOwner, target: navigation?.selection,
                    flags: ["hasWindow": window != nil])
            }
#endif
            if window == nil {
                resetResolution()
                selectionDelivery?.detach(from: self)
            }
            scheduleResolution()
            scheduleReveal()
        }

        func resetResolution() {
            lastResolvedEditor = nil
            lastResolvedManager = nil
            lastResolvedDocumentID = nil
            lastResolvedSource = nil
        }

        func scheduleResolution() {
            guard window != nil, resolved != nil, !resolutionScheduled else { return }
            resolutionScheduled = true
            DispatchQueue.main.async { [weak self] in
                guard let self else { return }
                self.resolutionScheduled = false
                guard self.window != nil, let resolved = self.resolved,
                      let editor = CherriNativeEditorLocator.enclosing(self, source: self.source),
                      (editor.text ?? "").utf16.elementsEqual(self.source.utf16) else { return }
                let manager = editor.undoManager
                let sameSource = self.lastResolvedSource?.utf16.elementsEqual(self.source.utf16) == true
                guard editor !== self.lastResolvedEditor || manager !== self.lastResolvedManager
                        || self.documentID != self.lastResolvedDocumentID || !sameSource else { return }
                self.lastResolvedEditor = editor
                self.lastResolvedManager = manager
                self.lastResolvedDocumentID = self.documentID
                self.lastResolvedSource = self.source
                resolved(editor)
            }
        }

        func selectionWasDelivered(_ delivery: CherriSourceSelectionDelivery) {
            guard selectionDelivery === delivery, let navigation,
                  navigation.id != completedID, let ticket = delivery.ticket,
                  scheduledDelivery != ticket,
                  documentID == nativeEditorOwner?.documentID,
                  let editor = delivery.nativeEditor(for: ticket, navigation: navigation,
                      source: source, owner: nativeEditorOwner, anchor: self),
                  CherriNativeEditorLocator.enclosing(self, source: self.source) === editor else {
#if DEBUG
                if navigation != nil {
                    CherriSourceSelectionTrace.record(.deliveryAdmissionRejected,
                        navigationID: navigation?.id, deliveryID: delivery.traceID,
                        anchor: self, owner: nativeEditorOwner, target: navigation?.selection,
                        flags: ["sameDelivery": selectionDelivery === delivery,
                                "alreadyCompleted": navigation?.id == completedID,
                                "hasTicket": delivery.ticket != nil,
                                "ticketAlreadyScheduled": scheduledDelivery == delivery.ticket,
                                "documentMatches": documentID == nativeEditorOwner?.documentID,
                                "hasWindow": window != nil])
                    delivery.traceLocatorHierarchy(at: self)
                }
#endif
                return
            }
            scheduledDelivery = ticket
#if DEBUG
            CherriSourceSelectionTrace.record(.publicationQueued, navigationID: navigation.id,
                deliveryID: delivery.traceID, revision: ticket.revision, view: editor,
                anchor: self, owner: nativeEditorOwner, selection: editor.selectedRange,
                target: navigation.selection)
#endif
            // Defer SwiftUI publication, not selection delivery. Revalidate the
            // same receipt and current native editor when this block executes.
            DispatchQueue.main.async { [weak self, weak delivery, weak editor] in
                guard let self, let delivery, let editor,
                      self.selectionDelivery === delivery, self.scheduledDelivery == ticket else {
#if DEBUG
                    CherriSourceSelectionTrace.record(.queueSuperseded, navigationID: navigation.id,
                        deliveryID: ticket.deliveryID, revision: ticket.revision,
                        view: editor, anchor: self, target: navigation.selection,
                        flags: ["anchorAlive": self != nil, "deliveryAlive": delivery != nil,
                                "editorAlive": editor != nil,
                                "sameDelivery": self?.selectionDelivery === delivery,
                                "sameScheduledTicket": self?.scheduledDelivery == ticket])
#endif
                    return
                }
                self.scheduledDelivery = nil
                guard self.navigation?.id == navigation.id,
                      navigation.id != self.completedID,
                      self.documentID == self.nativeEditorOwner?.documentID,
                      delivery.nativeEditor(for: ticket, navigation: navigation,
                          source: self.source, owner: self.nativeEditorOwner, anchor: self) === editor,
                      CherriNativeEditorLocator.enclosing(self, source: self.source) === editor else {
#if DEBUG
                    CherriSourceSelectionTrace.record(.queueAdmissionRejected,
                        navigationID: navigation.id, deliveryID: delivery.traceID,
                        revision: ticket.revision, view: editor, anchor: self,
                        owner: self.nativeEditorOwner, selection: editor.selectedRange,
                        target: navigation.selection,
                        flags: ["navigationMatches": self.navigation?.id == navigation.id,
                                "alreadyCompleted": navigation.id == self.completedID,
                                "documentMatches": self.documentID == self.nativeEditorOwner?.documentID])
#endif
                    return
                }
                editor.layoutIfNeeded()
                guard delivery.nativeEditor(for: ticket, navigation: navigation,
                          source: self.source, owner: self.nativeEditorOwner, anchor: self) === editor,
                      CherriNativeEditorLocator.enclosing(self, source: self.source) === editor else {
#if DEBUG
                    CherriSourceSelectionTrace.record(.layoutAdmissionRejected,
                        navigationID: navigation.id, deliveryID: delivery.traceID,
                        revision: ticket.revision, view: editor, anchor: self,
                        owner: self.nativeEditorOwner, selection: editor.selectedRange,
                        target: navigation.selection)
#endif
                    return
                }
                editor.scrollRangeToVisible(navigation.selection)
#if DEBUG
                CherriSourceSelectionTrace.record(.nativeRevealed, navigationID: navigation.id,
                    deliveryID: delivery.traceID, revision: ticket.revision, view: editor,
                    anchor: self, owner: self.nativeEditorOwner, selection: editor.selectedRange,
                    target: navigation.selection)
#endif
                self.completedID = navigation.id
                self.completed?(navigation.id, true)
            }
        }

        func scheduleReveal() {
            if let selectionDelivery {
                guard window != nil, navigation != nil else { return }
                selectionDelivery.attach(to: self)
                return
            }
            guard window != nil, let navigation, navigation.id != scheduledID,
                  navigation.id != completedID else { return }
            scheduledID = navigation.id
            DispatchQueue.main.async { [weak self] in
                guard let self, self.window != nil, self.navigation?.id == navigation.id else { return }
                self.scheduledID = nil
                self.completedID = navigation.id
                guard let editor = CherriNativeEditorLocator.enclosing(self, source: navigation.source),
                      (editor.text ?? "").utf16.elementsEqual(navigation.source.utf16),
                      editor.selectedRange == navigation.selection else {
                    self.completed?(navigation.id, false)
                    return
                }
                // Use the original UIKit editor's layout and scroll machinery,
                // including wrapping, bidirectional text and keyboard insets.
                editor.layoutIfNeeded()
                editor.scrollRangeToVisible(navigation.selection)
                self.completed?(navigation.id, true)
            }
        }

    }
}

/// Resolve the nearest unambiguous native editor in the requested source snapshot.
/// Other SwiftUI text inputs can share the hosting root. Filter by the existing
/// exact UTF-16 source contract before testing uniqueness; identity, owner, window
/// and selection still require the caller\'s independent validation.
@MainActor
enum CherriNativeEditorLocator {
    static func enclosing(_ anchor: UIView, source: String? = nil) -> UITextView? {
        guard anchor.window != nil else { return nil }
        var ancestor = anchor.superview
        for _ in 0..<12 {
            guard let root = ancestor else { return nil }
            var pending = [root]
            var matches: [UITextView] = []
            var visited = 0
            while let view = pending.popLast() {
                visited += 1
                guard visited <= 512 else { return nil }
                // SwiftUI's accessibilityIdentifier is exposed through AX but
                // is not necessarily assigned to the underlying UIView.
                if let editor = view as? UITextView {
                    if editor.isSelectable, editor.window === anchor.window,
                       source.map({ (editor.text ?? "").utf16.elementsEqual($0.utf16) }) ?? true {
                        matches.append(editor)
                    }
                    // The original CodeView contains its own non-selectable
                    // UITextView minimap, even when the minimap is hidden.
                    // It is an implementation detail of this editor, not a
                    // second independent source editor.
                    continue
                }
                pending.append(contentsOf: view.subviews)
            }
            if !matches.isEmpty { return matches.count == 1 ? matches[0] : nil }
            ancestor = root.superview
        }
        return nil
    }
#if DEBUG
    /// Observe the unchanged locator after a rejected admission. This never
    /// supplies an editor, authorization, retries or completion to the product.
    static func traceHierarchy(_ anchor: UIView, observedEditor: UITextView?, source: String?,
                               navigationID: UUID?, deliveryID: UUID,
                               owner: CherriSourceNavigation.Owner?) {
        guard CherriSourceSelectionTrace.canRecord else { return }
        var levels: [[String: Any]] = []
        var reason = "ancestorLimit"
        var ancestor = anchor.superview
        if anchor.window == nil { reason = "anchorWithoutWindow" }
        else {
            for depth in 1...12 {
                guard let root = ancestor else { reason = "ancestorExhausted"; break }
                var pending = [root]
                var matches: [UITextView] = []
                var visited = 0
                while let view = pending.popLast() {
                    visited += 1
                    if visited > 512 { reason = "viewLimit"; break }
                    if let editor = view as? UITextView {
                        if editor.isSelectable, editor.window === anchor.window,
                       source.map({ (editor.text ?? "").utf16.elementsEqual($0.utf16) }) ?? true {
                        matches.append(editor)
                    }
                        continue
                    }
                    pending.append(contentsOf: view.subviews)
                }
                let candidates: [[String: Any]] = matches.prefix(4).map { editor in
                    ["viewID": String(describing: ObjectIdentifier(editor)),
                     "class": String(describing: type(of: editor)),
                     "isObservedEditor": editor === observedEditor,
                     "hidden": editor.isHidden, "alpha": Double(editor.alpha),
                     "editable": editor.isEditable, "selectable": editor.isSelectable,
                     "emptyBounds": editor.bounds.isEmpty,
                     "superviewClass": editor.superview.map { String(describing: type(of: $0)) } ?? "none"]
                }
                levels.append(["depth": depth, "visited": visited,
                    "rootClass": String(describing: type(of: root)),
                    "rootHidden": root.isHidden, "rootAlpha": Double(root.alpha),
                    "containsObservedEditor": observedEditor?.isDescendant(of: root) == true,
                    "candidateCount": matches.count, "candidates": candidates])
                if visited > 512 { break }
                if !matches.isEmpty {
                    reason = matches.count == 1
                        ? (matches[0] === observedEditor ? "sameEditor" : "differentEditor") : "ambiguousEditors"
                    break
                }
                ancestor = root.superview
            }
        }
        CherriSourceSelectionTrace.record(.locatorHierarchy, navigationID: navigationID,
            deliveryID: deliveryID, view: observedEditor, anchor: anchor, owner: owner,
            flags: ["afterAdmissionRejection": true,
                    "observedWindowMatches": observedEditor?.window === anchor.window],
            locator: ["reason": reason, "ancestorLimit": 12, "viewLimit": 512,
                      "candidateDetailLimit": 4, "levels": levels])
    }
#endif

}
