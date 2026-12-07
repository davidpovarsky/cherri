import Foundation
import UIKit

/// One immutable SwiftUI render joins the original CodeEditor's post-selection
/// callback to its own reveal anchor. A callback from a previous render cannot
/// authenticate a replacement anchor, document or request.
@MainActor
final class CherriSourceSelectionDelivery {
    struct Ticket: Equatable {
        let deliveryID: UUID
        let revision: UInt64
    }

    private let id = UUID()
    private let navigation: CherriSourceNavigation?
    private let source: String
    private let selection: NSRange?
    private let owner: CherriSourceNavigation.Owner?
    private weak var anchor: CherriSourceNavigationReveal.Anchor?
    private weak var editor: UITextView?
    private weak var observedWindow: UIWindow?
    private var hasBoundEditor = false
    private var hasBoundWindow = false
    private var dismantled = false
    private var ready = false
    private var revision: UInt64 = 0

    init(navigation: CherriSourceNavigation?, source: String, selection: NSRange?,
         owner: CherriSourceNavigation.Owner?) {
        self.navigation = navigation
        self.source = source
        self.selection = selection
        self.owner = owner
#if DEBUG
        trace(.deliveryCreated)
#endif
    }

#if DEBUG
    var traceID: UUID { id }
    var traceNavigationID: UUID? { navigation?.id }

    func traceLocatorHierarchy(at anchor: CherriSourceNavigationReveal.Anchor) {
        CherriNativeEditorLocator.traceHierarchy(anchor, observedEditor: editor, source: source,
            navigationID: navigation?.id, deliveryID: id, owner: owner)
    }

    private func trace(_ event: CherriSourceSelectionTrace.Event, view: UITextView? = nil,
                       flags: [String: Bool] = [:]) {
        guard navigation != nil else { return }
        CherriSourceSelectionTrace.record(event, navigationID: navigation?.id, deliveryID: id,
            revision: revision, view: view ?? editor, anchor: anchor, owner: owner,
            selection: view?.selectedRange ?? selection, target: navigation?.selection, flags: flags)
    }
#endif

    private var requestIsCurrent: Bool {
        guard let navigation, let owner, navigation.owner == owner,
              navigation.matches(CherriCompletionRequest(source: source, selection: selection)),
              navigation.authorizesReveal?() == true else {
#if DEBUG
            trace(.observationRejected, flags: [
                "requestGate": true, "ownerPresent": owner != nil,
                "ownerMatches": navigation?.owner == owner,
                "sourceMatches": navigation?.source.utf16.elementsEqual(source.utf16) == true,
                "selectionMatches": navigation?.selection == selection
            ])
#endif
            return false
        }
        return true
    }

    /// This existing observer runs after CodeEditor.Position has been applied.
    /// It never sets native selection or replaces the editor's delegate.
    func observe(_ view: UITextView, attached: Bool) {
#if DEBUG
        trace(attached ? .nativeObserved : .nativeDetached, view: view, flags: [
            "dismantled": dismantled, "selectable": view.isSelectable,
            "hasWindow": view.window != nil,
            "sourceMatches": (view.text ?? "").utf16.elementsEqual(source.utf16),
            "selectionMatches": view.selectedRange == navigation?.selection
        ])
#endif
        guard !dismantled else { return }
        if !attached {
            guard editor === view else { return }
            dismantled = true
            ready = false
            revision &+= 1
            return
        }
        if hasBoundEditor, editor !== view {
            dismantled = true
            ready = false
            revision &+= 1
            return
        }
        hasBoundEditor = true
        editor = view
        ready = false
        revision &+= 1
        guard requestIsCurrent, let navigation, let window = view.window,
              view.isSelectable,
              (view.text ?? "").utf16.elementsEqual(source.utf16),
              view.selectedRange == navigation.selection else {
#if DEBUG
            trace(.observationRejected, view: view, flags: ["nativeObservationGate": true])
#endif
            return
        }
        if hasBoundWindow, observedWindow !== window {
            dismantled = true
            return
        }
        hasBoundWindow = true
        observedWindow = window
        ready = true
#if DEBUG
        trace(.nativeReady, view: view, flags: ["hasAnchor": anchor != nil])
#endif
        anchor?.selectionWasDelivered(self)
    }

    func attach(to anchor: CherriSourceNavigationReveal.Anchor) {
        if let previous = self.anchor, previous !== anchor, previous.window != nil { return }
        self.anchor = anchor
#if DEBUG
        trace(.anchorAttached, flags: ["ready": ready, "hasTicket": ticket != nil])
#endif
        anchor.selectionWasDelivered(self)
    }

    func detach(from anchor: CherriSourceNavigationReveal.Anchor) {
#if DEBUG
        trace(.anchorDetached, flags: ["sameAnchor": self.anchor === anchor])
#endif
        if self.anchor === anchor { self.anchor = nil }
    }

    var ticket: Ticket? {
        guard ready, !dismantled, editor != nil, observedWindow != nil else { return nil }
        return Ticket(deliveryID: id, revision: revision)
    }

    func nativeEditor(for ticket: Ticket, navigation: CherriSourceNavigation,
                      source: String, owner: CherriSourceNavigation.Owner?,
                      anchor: CherriSourceNavigationReveal.Anchor) -> UITextView? {
        guard self.ticket == ticket, self.anchor === anchor,
              self.navigation?.id == navigation.id, self.owner == owner,
              navigation.owner == owner, requestIsCurrent,
              self.source.utf16.elementsEqual(source.utf16),
              let editor, let window = observedWindow,
              anchor.window === window, editor.window === window,
              editor.isSelectable,
              (editor.text ?? "").utf16.elementsEqual(navigation.source.utf16),
              editor.selectedRange == navigation.selection else {
#if DEBUG
            trace(.observationRejected, flags: [
                "nativeEditorGate": true, "ticketMatches": self.ticket == ticket,
                "sameAnchor": self.anchor === anchor, "navigationMatches": self.navigation?.id == navigation.id,
                "ownerMatches": self.owner == owner, "hasEditor": editor != nil,
                "hasObservedWindow": observedWindow != nil
            ])
#endif
            return nil
        }
        return editor
    }
}
