import CodeEditorView
import CryptoKit
import Foundation
import LanguageSupport
import SwiftUI
import UIKit
import XCTest
@testable import Cherri

@MainActor
private final class RecordingSelectionTextView: UITextView {
    var revealedRanges: [NSRange] = []

    override func scrollRangeToVisible(_ range: NSRange) {
        revealedRanges.append(range)
        super.scrollRangeToVisible(range)
    }
}

@MainActor
private final class SelectionDeliveryWindow {
    let window: UIWindow
    let container = UIView()
    let editor = RecordingSelectionTextView()
    let anchor = CherriSourceNavigationReveal.Anchor()
    let source: String
    let owner = CherriSourceNavigation.Owner(documentID: UUID(), languageOwnerID: UUID())
    private weak var previousKeyWindow: UIWindow?

    init(source: String = "let target = \"שלום 🙂\"\n"
         + String(repeating: "// original source\n", count: 70) + "show(target)\n") throws {
        self.source = source
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        previousKeyWindow = scene.windows.first { $0.isKeyWindow }
        window = UIWindow(windowScene: scene)
        let controller = UIViewController()
        window.rootViewController = controller
        container.frame = CGRect(x: 0, y: 0, width: 320, height: 180)
        controller.view.addSubview(container)
        editor.frame = container.bounds
        editor.font = .monospacedSystemFont(ofSize: 14, weight: .regular)
        editor.text = source
        editor.isSelectable = true
        container.addSubview(editor)
        anchor.frame = CGRect(x: 0, y: 0, width: 1, height: 1)
        container.addSubview(anchor)
        window.makeKeyAndVisible()
        controller.view.layoutIfNeeded()
        editor.selectedRange = NSRange(location: source.utf16.count, length: 0)
        editor.scrollRangeToVisible(editor.selectedRange)
        editor.revealedRanges.removeAll()
    }

    func close() {
        window.isHidden = true
        window.rootViewController = nil
        previousKeyWindow?.makeKeyAndVisible()
    }

    func navigation(authorized: @escaping @MainActor () -> Bool = { true }) -> CherriSourceNavigation {
        CherriSourceNavigation(source: source, selection: (source as NSString).range(of: "target"),
            line: 0, column: 4, owner: owner, authorizesReveal: authorized)
    }

    func delivery(for navigation: CherriSourceNavigation) -> CherriSourceSelectionDelivery {
        CherriSourceSelectionDelivery(navigation: navigation, source: source,
                                      selection: navigation.selection, owner: owner)
    }

    func configure(_ navigation: CherriSourceNavigation, delivery: CherriSourceSelectionDelivery,
                   completed: @escaping (UUID, Bool) -> Void) {
        anchor.navigation = navigation
        anchor.source = source
        anchor.documentID = owner.documentID
        anchor.nativeEditorOwner = owner
        anchor.completed = completed
        anchor.selectionDelivery = delivery
        anchor.scheduleReveal()
    }
}

@MainActor
private final class DeliveredCodeEditorState: ObservableObject {
    @Published var source: String
    @Published var position = CodeEditor.Position()
    @Published var messages: Set<TextLocated<Message>> = []
    @Published var navigation: CherriSourceNavigation?
    @Published var banner: String?
    let owner = CherriSourceNavigation.Owner(documentID: UUID(), languageOwnerID: UUID())
    weak var editor: UITextView?
    var deliveredNavigationIDs: Set<UUID> = []
    var completed: ((UUID, Bool) -> Void)?
    var authorized = true

    init(source: String) { self.source = source }
}

private struct DeliveredCodeEditorFixture: View {
    @ObservedObject var state: DeliveredCodeEditorState
    var includesParameterField = false
    @State private var parameterDraft = "Unrelated native parameter"

    var body: some View {
        let delivery = CherriSourceSelectionDelivery(navigation: state.navigation,
            source: state.source, selection: state.position.selections.first, owner: state.owner)
        VStack(spacing: 0) {
            if let banner = state.banner {
                Text(banner).accessibilityIdentifier("deliveredDefinitionBanner")
            }
            CodeEditor(text: $state.source, position: $state.position, messages: $state.messages,
                       language: .cherri(), layout: .init(showMinimap: false, wrapText: true))
                .environment(\.codeEditorNativeViewObserver, { view, attached in
                    if attached {
                        state.editor = view
                        if let navigation = state.navigation,
                           (view.text ?? "").utf16.elementsEqual(navigation.source.utf16),
                           view.selectedRange == navigation.selection {
                            state.deliveredNavigationIDs.insert(navigation.id)
                        }
                    } else if state.editor === view {
                        state.editor = nil
                    }
                    delivery.observe(view, attached: attached)
                })
                .background {
                    CherriSourceNavigationReveal(navigation: state.navigation, source: state.source,
                        nativeEditorDocumentID: state.owner.documentID,
                        selectionDelivery: delivery, nativeEditorOwner: state.owner) { id, success in
                        guard let navigation = state.navigation, navigation.id == id,
                              navigation.owner == state.owner,
                              navigation.authorizesReveal?() == true,
                              navigation.matches(CherriCompletionRequest(
                                source: state.source, selection: state.position.selections.first)) else { return }
                        if success { state.banner = navigation.message }
                        state.completed?(id, success)
                    }.frame(width: 0, height: 0)
                }
            if includesParameterField {
                TextField("Parameter", text: $parameterDraft, axis: .vertical)
                    .frame(height: 44)
                    .accessibilityIdentifier("selectionDeliveryUnrelatedParameter")
            }
        }.frame(width: 320, height: 240)
    }
}

@MainActor
final class CherriSourceSelectionDeliveryTests: XCTestCase {
    private func drainQueuedPublication() async {
        let drained = expectation(description: "Previously queued main-thread publication drained")
        DispatchQueue.main.async { drained.fulfill() }
        await fulfillment(of: [drained], timeout: 5)
    }


    func testRenderAuthorizationKeepsNativeNavigationIdentity() async throws {
        let fixture = try SelectionDeliveryWindow()
        defer { fixture.close() }
        let retained = fixture.navigation(authorized: { false })
        let rendered = retained.authorizing { true }
        XCTAssertEqual(rendered.id, retained.id)
        XCTAssertEqual(rendered.owner, retained.owner)
        XCTAssertEqual(rendered.selection, retained.selection)
        XCTAssertTrue(rendered.source.utf16.elementsEqual(retained.source.utf16))
        XCTAssertFalse(retained.authorizesReveal?() == true)

        let delivery = fixture.delivery(for: rendered)
        let acknowledged = expectation(description: "Current render authorizes the retained native selection")
        fixture.configure(rendered, delivery: delivery) { id, success in
            XCTAssertEqual(id, retained.id)
            XCTAssertTrue(success)
            acknowledged.fulfill()
        }
        fixture.editor.selectedRange = rendered.selection
        delivery.observe(fixture.editor, attached: true)
        await fulfillment(of: [acknowledged], timeout: 5)
        XCTAssertEqual(fixture.editor.revealedRanges, [retained.selection])
    }

    func testRenderAuthorizationRejectsActionSupersededBeforePublication() async throws {
        let fixture = try SelectionDeliveryWindow()
        defer { fixture.close() }
        var document = CherriDocument(text: fixture.source)
        let request = document.beginEditorAction()
        let retained = fixture.navigation(authorized: { false })
        let rendered = retained.authorizing { document.acceptsEditorAction(request) }
        let delivery = fixture.delivery(for: rendered)
        var completions = 0
        fixture.configure(rendered, delivery: delivery) { _, _ in completions += 1 }
        fixture.editor.selectedRange = rendered.selection
        delivery.observe(fixture.editor, attached: true)
        _ = document.beginEditorAction()
        await drainQueuedPublication()
        XCTAssertFalse(rendered.authorizesReveal?() == true)
        XCTAssertEqual(completions, 0)
        XCTAssertTrue(fixture.editor.revealedRanges.isEmpty)
    }

    func testAnchorBeforeNativeSelectionDoesNotConsumeTheNavigation() async throws {
        let fixture = try SelectionDeliveryWindow()
        defer { fixture.close() }
        let navigation = fixture.navigation()
        let delivery = fixture.delivery(for: navigation)
        var outcomes: [(UUID, Bool)] = []
        fixture.configure(navigation, delivery: delivery) { outcomes.append(($0, $1)) }
        await drainQueuedPublication()
        XCTAssertTrue(outcomes.isEmpty)
        delivery.observe(fixture.editor, attached: true)
        await drainQueuedPublication()
        XCTAssertTrue(outcomes.isEmpty, "The old caret is not selection delivery")
        XCTAssertTrue(fixture.editor.revealedRanges.isEmpty)

        let acknowledged = expectation(description: "Later original selection delivery remains eligible")
        fixture.anchor.completed = { id, success in
            outcomes.append((id, success))
            acknowledged.fulfill()
        }
        fixture.editor.selectedRange = navigation.selection
        delivery.observe(fixture.editor, attached: true)
        await fulfillment(of: [acknowledged], timeout: 5)
        XCTAssertEqual(outcomes.count, 1)
        XCTAssertEqual(outcomes.first?.0, navigation.id)
        XCTAssertEqual(outcomes.first?.1, true)
        XCTAssertEqual(fixture.editor.revealedRanges, [navigation.selection])
        XCTAssertTrue(fixture.editor.text.utf16.elementsEqual(fixture.source.utf16))
    }

    func testNativeSelectionBeforeAnchorRegistrationRevealsExactlyOnce() async throws {
        let fixture = try SelectionDeliveryWindow()
        defer { fixture.close() }
        let navigation = fixture.navigation()
        let delivery = fixture.delivery(for: navigation)
        fixture.editor.selectedRange = navigation.selection
        delivery.observe(fixture.editor, attached: true)
        let acknowledged = expectation(description: "Already delivered selection reaches its own anchor")
        var count = 0
        fixture.configure(navigation, delivery: delivery) { id, success in
            XCTAssertEqual(id, navigation.id)
            XCTAssertTrue(success)
            XCTAssertEqual(fixture.editor.revealedRanges.last, navigation.selection)
            count += 1
            acknowledged.fulfill()
        }
        await fulfillment(of: [acknowledged], timeout: 5)
        delivery.observe(fixture.editor, attached: true)
        fixture.anchor.scheduleReveal()
        await drainQueuedPublication()
        XCTAssertEqual(count, 1)
        XCTAssertEqual(fixture.editor.revealedRanges, [navigation.selection])
    }

    func testOldRenderCannotAcknowledgeAReplacementNavigation() async throws {
        let fixture = try SelectionDeliveryWindow()
        defer { fixture.close() }
        let old = fixture.navigation()
        let oldDelivery = fixture.delivery(for: old)
        var outcomes: [UUID] = []
        fixture.configure(old, delivery: oldDelivery) { id, _ in outcomes.append(id) }
        fixture.editor.selectedRange = old.selection
        oldDelivery.observe(fixture.editor, attached: true)

        let next = CherriSourceNavigation(source: fixture.source,
            selection: (fixture.source as NSString).range(of: "show"), line: 71, column: 0,
            owner: fixture.owner, authorizesReveal: { true })
        let nextDelivery = fixture.delivery(for: next)
        fixture.configure(next, delivery: nextDelivery) { id, _ in outcomes.append(id) }
        oldDelivery.observe(fixture.editor, attached: true)
        await drainQueuedPublication()
        XCTAssertTrue(outcomes.isEmpty)
        XCTAssertTrue(fixture.editor.revealedRanges.isEmpty)

        let acknowledged = expectation(description: "Only the replacement render is acknowledged")
        fixture.anchor.completed = { id, success in
            XCTAssertTrue(success)
            outcomes.append(id)
            acknowledged.fulfill()
        }
        fixture.editor.selectedRange = next.selection
        nextDelivery.observe(fixture.editor, attached: true)
        await fulfillment(of: [acknowledged], timeout: 5)
        XCTAssertEqual(outcomes, [next.id])
    }

    func testChangedDocumentOwnerSourceOrCaretRejectsQueuedPublication() async throws {
        for change in ["document", "language-owner", "source", "caret"] {
            let fixture = try SelectionDeliveryWindow()
            defer { fixture.close() }
            let navigation = fixture.navigation()
            let delivery = fixture.delivery(for: navigation)
            var outcomes = 0
            fixture.configure(navigation, delivery: delivery) { _, _ in outcomes += 1 }
            fixture.editor.selectedRange = navigation.selection
            delivery.observe(fixture.editor, attached: true)
            switch change {
            case "document":
                let replacement = CherriSourceNavigation.Owner(documentID: UUID(),
                    languageOwnerID: fixture.owner.languageOwnerID)
                fixture.anchor.documentID = replacement.documentID
                fixture.anchor.nativeEditorOwner = replacement
            case "language-owner":
                fixture.anchor.nativeEditorOwner = .init(documentID: fixture.owner.documentID,
                                                         languageOwnerID: UUID())
            case "source":
                fixture.anchor.source = fixture.source + "// changed\n"
                fixture.editor.text = fixture.anchor.source
            default:
                fixture.editor.selectedRange = NSRange(location: fixture.source.utf16.count, length: 0)
            }
            await drainQueuedPublication()
            XCTAssertEqual(outcomes, 0, change)
            XCTAssertTrue(fixture.editor.revealedRanges.isEmpty, change)
        }
    }

    func testChangedActionRevisionCancelsAnAuthenticatedDelivery() async throws {
        let fixture = try SelectionDeliveryWindow()
        defer { fixture.close() }
        var authorized = true
        let navigation = fixture.navigation { authorized }
        let delivery = fixture.delivery(for: navigation)
        var outcomes = 0
        fixture.configure(navigation, delivery: delivery) { _, _ in outcomes += 1 }
        fixture.editor.selectedRange = navigation.selection
        delivery.observe(fixture.editor, attached: true)
        authorized = false
        await drainQueuedPublication()
        XCTAssertEqual(outcomes, 0)
        XCTAssertTrue(fixture.editor.revealedRanges.isEmpty)
    }

    func testDismantledEditorCannotReviveItsOldDelivery() async throws {
        let fixture = try SelectionDeliveryWindow()
        defer { fixture.close() }
        let navigation = fixture.navigation()
        let delivery = fixture.delivery(for: navigation)
        var outcomes = 0
        fixture.configure(navigation, delivery: delivery) { _, _ in outcomes += 1 }
        fixture.editor.selectedRange = navigation.selection
        delivery.observe(fixture.editor, attached: true)
        delivery.observe(fixture.editor, attached: false)
        delivery.observe(fixture.editor, attached: true)
        await drainQueuedPublication()
        XCTAssertEqual(outcomes, 0)
        XCTAssertNil(delivery.ticket)
        XCTAssertTrue(fixture.editor.revealedRanges.isEmpty)
    }

    func testEditorMovedToAnotherWindowCannotAcknowledgeTheOriginalAnchor() async throws {
        let fixture = try SelectionDeliveryWindow()
        defer { fixture.close() }
        let navigation = fixture.navigation()
        let delivery = fixture.delivery(for: navigation)
        var outcomes = 0
        fixture.configure(navigation, delivery: delivery) { _, _ in outcomes += 1 }
        fixture.editor.selectedRange = navigation.selection
        delivery.observe(fixture.editor, attached: true)
        let second = UIWindow(windowScene: try XCTUnwrap(fixture.window.windowScene))
        second.rootViewController = UIViewController()
        second.makeKeyAndVisible()
        defer { second.isHidden = true; second.rootViewController = nil }
        fixture.editor.removeFromSuperview()
        second.rootViewController!.view.addSubview(fixture.editor)
        delivery.observe(fixture.editor, attached: true)
        await drainQueuedPublication()
        XCTAssertEqual(outcomes, 0)
        XCTAssertNil(delivery.ticket)
        XCTAssertTrue(fixture.editor.revealedRanges.isEmpty)
    }

    func testAmbiguousNativeEditorsCannotPublishAReveal() async throws {
        let fixture = try SelectionDeliveryWindow()
        defer { fixture.close() }
        let other = UITextView(frame: fixture.editor.frame)
        other.text = fixture.source
        other.isSelectable = true
        fixture.container.addSubview(other)
        let navigation = fixture.navigation()
        let delivery = fixture.delivery(for: navigation)
        var outcomes = 0
        fixture.configure(navigation, delivery: delivery) { _, _ in outcomes += 1 }
        fixture.editor.selectedRange = navigation.selection
        delivery.observe(fixture.editor, attached: true)
        await drainQueuedPublication()
        XCTAssertNil(CherriNativeEditorLocator.enclosing(fixture.anchor))
        XCTAssertEqual(outcomes, 0)
        XCTAssertTrue(fixture.editor.revealedRanges.isEmpty)
    }

    func testEquivalentReplacementViewCannotUseTheOriginalNativeIdentity() async throws {
        let fixture = try SelectionDeliveryWindow()
        defer { fixture.close() }
        let navigation = fixture.navigation()
        let delivery = fixture.delivery(for: navigation)
        var outcomes = 0
        fixture.configure(navigation, delivery: delivery) { _, _ in outcomes += 1 }
        fixture.editor.selectedRange = navigation.selection
        delivery.observe(fixture.editor, attached: true)
        let replacement = UITextView(frame: fixture.editor.frame)
        replacement.text = fixture.source
        replacement.selectedRange = navigation.selection
        fixture.editor.removeFromSuperview()
        fixture.container.addSubview(replacement)
        delivery.observe(replacement, attached: true)
        await drainQueuedPublication()
        XCTAssertEqual(outcomes, 0)
        XCTAssertNil(delivery.ticket)
        XCTAssertTrue(fixture.editor.revealedRanges.isEmpty)
    }

    func testCanonicallyEquivalentButDifferentUTF16SourceIsRejected() async throws {
        let fixture = try SelectionDeliveryWindow(source: "let target = \"e\u{301}\"\nshow(target)\n")
        defer { fixture.close() }
        let navigation = fixture.navigation()
        let delivery = fixture.delivery(for: navigation)
        var outcomes = 0
        fixture.configure(navigation, delivery: delivery) { _, _ in outcomes += 1 }
        fixture.editor.text = fixture.source.precomposedStringWithCanonicalMapping
        fixture.editor.selectedRange = navigation.selection
        XCTAssertEqual(fixture.editor.text, fixture.source)
        XCTAssertFalse(fixture.editor.text.utf16.elementsEqual(fixture.source.utf16))
        delivery.observe(fixture.editor, attached: true)
        await drainQueuedPublication()
        XCTAssertEqual(outcomes, 0)
        XCTAssertTrue(fixture.editor.revealedRanges.isEmpty)
    }

    func testOriginalCodeEditorRevealsDeliveredDefinitionBeforePublishingItsBanner() async throws {
        try await exerciseOriginalEditor(reference: false)
    }

    func testOriginalCodeEditorRevealsOwnedReferenceBeforePublishingItsBanner() async throws {
        try await exerciseOriginalEditor(reference: true)
    }

    func testOriginalCodeEditorRevealsDefinitionBesideUnrelatedNativeParameterField() async throws {
        try await exerciseOriginalEditor(reference: false, includesParameterField: true)
    }

    private func exerciseOriginalEditor(reference: Bool, includesParameterField: Bool = false) async throws {
        let source = "// " + String(repeating: "שלום 🌍 wrapped ", count: 80)
            + "\nlet target = \"value\"\n" + String(repeating: "// spacer\n", count: 70)
            + "show(target)\n"
        let state = DeliveredCodeEditorState(source: source)
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        let previous = scene.windows.first { $0.isKeyWindow }
        let window = UIWindow(windowScene: scene)
        let host = UIHostingController(rootView: DeliveredCodeEditorFixture(state: state, includesParameterField: includesParameterField))
        window.rootViewController = host
        window.makeKeyAndVisible()
        defer {
            window.isHidden = true
            window.rootViewController = nil
            previous?.makeKeyAndVisible()
        }
        host.view.layoutIfNeeded()
        let ready = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated { state.editor?.text?.utf16.elementsEqual(source.utf16) == true }
        }, evaluatedWith: nil)
        await fulfillment(of: [ready], timeout: 5)
        let editor = try XCTUnwrap(state.editor)
        if includesParameterField {
            func selectableTextViews(in root: UIView) -> [UITextView] {
                if let editor = root as? UITextView {
                    return editor.isSelectable && editor.window != nil ? [editor] : []
                }
                return root.subviews.flatMap { selectableTextViews(in: $0) }
            }
            let parameterReady = expectation(for: NSPredicate { _, _ in
                MainActor.assumeIsolated {
                    selectableTextViews(in: host.view).contains {
                        $0 !== editor && ($0.text ?? "") == "Unrelated native parameter"
                    }
                }
            }, evaluatedWith: nil)
            await fulfillment(of: [parameterReady], timeout: 5)
            let candidates = selectableTextViews(in: host.view)
            XCTAssertTrue(candidates.contains { $0 === editor })
            XCTAssertTrue(candidates.contains {
                $0 !== editor && ($0.text ?? "") == "Unrelated native parameter"
            }, "The fixture must contain an actual additional selectable native field")
        }
        state.position.selections = [NSRange(location: source.utf16.count, length: 0)]
        let atEnd = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated { editor.selectedRange.location == source.utf16.count }
        }, evaluatedWith: nil)
        await fulfillment(of: [atEnd], timeout: 5)
        editor.scrollRangeToVisible(editor.selectedRange)
        editor.layoutIfNeeded()
        let scrolled = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated { editor.contentOffset.y > 0 }
        }, evaluatedWith: nil)
        await fulfillment(of: [scrolled], timeout: 5)
        let previousOffset = editor.contentOffset.y
        let selection = (source as NSString).range(of: "target")
        let navigation: CherriSourceNavigation
        if reference {
            let uri = "file:///selection-delivery.cherri"
            let digest = SHA256.hash(data: Data(source.utf8)).map { String(format: "%02x", $0) }.joined()
            let target = CherriReferenceTarget(
                document: .init(uri: uri, version: 1, text: source, sha256: digest),
                location: .init(uri: uri,
                    range: .init(start: .init(line: 1, character: 4),
                                 end: .init(line: 1, character: 10)),
                    name: "target", declaration: true),
                selection: selection)
            navigation = target.navigation.owned(by: state.owner, authorizesReveal: { state.authorized })
        } else {
            navigation = CherriSourceNavigation(source: source, selection: selection, line: 1, column: 4,
                owner: state.owner, authorizesReveal: { state.authorized })
        }
        let acknowledged = expectation(description: "Exact original CodeEditor range revealed before banner")
        var completions = 0
        state.completed = { id, success in
            XCTAssertEqual(id, navigation.id)
            XCTAssertTrue(success)
            XCTAssertTrue(state.deliveredNavigationIDs.contains(id))
            XCTAssertTrue(state.editor === editor)
            XCTAssertEqual(editor.selectedRange, navigation.selection)
            XCTAssertTrue(editor.text.utf16.elementsEqual(source.utf16))
            XCTAssertEqual(state.banner, navigation.message)
            completions += 1
            acknowledged.fulfill()
        }
        state.navigation = navigation
        state.position.selections = [navigation.selection]
        XCTAssertNil(state.banner, "A proposed coordinate must not be a success banner")
        await fulfillment(of: [acknowledged], timeout: 5)
        let start = try XCTUnwrap(editor.position(from: editor.beginningOfDocument, offset: selection.location))
        let visible = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated { editor.bounds.intersects(editor.caretRect(for: start)) }
        }, evaluatedWith: nil)
        await fulfillment(of: [visible], timeout: 5)
        XCTAssertEqual(completions, 1)
        XCTAssertEqual(editor.selectedRange, selection)
        XCTAssertTrue(state.source.utf16.elementsEqual(source.utf16))
        XCTAssertLessThan(editor.contentOffset.y, previousOffset)
        XCTAssertTrue(editor.bounds.intersects(editor.caretRect(for: start)))
        print("[CHERRI_NATIVE_SELECTION_DELIVERY] reference=\(reference) nativeType=\(type(of: editor)) selection=\(editor.selectedRange) callbacks=\(completions) sourceUnchanged=true")
    }
}
