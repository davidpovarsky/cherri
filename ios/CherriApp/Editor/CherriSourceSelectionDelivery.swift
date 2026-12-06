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
    }

    private var requestIsCurrent: Bool {
        guard let navigation, let owner, navigation.owner == owner,
              navigation.matches(CherriCompletionRequest(source: source, selection: selection)),
              navigation.authorizesReveal?() == true else { return false }
        return true
    }

    /// This existing observer runs after CodeEditor.Position has been applied.
    /// It never sets native selection or replaces the editor's delegate.
    func observe(_ view: UITextView, attached: Bool) {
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
              view.selectedRange == navigation.selection else { return }
        if hasBoundWindow, observedWindow !== window {
            dismantled = true
            return
        }
        hasBoundWindow = true
        observedWindow = window
        ready = true
        anchor?.selectionWasDelivered(self)
    }

    func attach(to anchor: CherriSourceNavigationReveal.Anchor) {
        if let previous = self.anchor, previous !== anchor, previous.window != nil { return }
        self.anchor = anchor
        anchor.selectionWasDelivered(self)
    }

    func detach(from anchor: CherriSourceNavigationReveal.Anchor) {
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
              editor.selectedRange == navigation.selection else { return nil }
        return editor
    }
}
