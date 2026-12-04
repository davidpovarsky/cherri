import Foundation
import UIKit
import XCTest
@testable import Cherri

private struct NavigationLifecycleCompletion: Equatable {
    let id: UUID
    let revealed: Bool
}

/// Real UIKit exercises the original anchor and editor locator. The existing
/// CodeEditor binding and compiler-navigation tests remain separate controls.
@MainActor
private final class NavigationLifecycleFixture {
    let window: UIWindow
    let container: UIView
    let editor = UITextView(frame: CGRect(x: 0, y: 0, width: 320, height: 200))
    let anchor = CherriSourceNavigationReveal.Anchor()
    let source: String
    let target: CherriSourceNavigation
    let alternate: CherriSourceNavigation
    var completions: [NavigationLifecycleCompletion] = []
    private weak var previousKeyWindow: UIWindow?

    init() throws {
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        let previousWindow = scene.windows.first { $0.isKeyWindow }
        let text = "let target = \"שלום 🌍 e\u{301}\"\n"
            + String(repeating: "// keep this exact source unchanged\n", count: 80)
            + "show(target)\n"
        let newWindow = UIWindow(windowScene: scene)
        let host = UIViewController()
        newWindow.rootViewController = host
        let root = try XCTUnwrap(host.view)
        source = text
        target = CherriSourceNavigation(source: text, selection: (text as NSString).range(of: "target"),
                                        line: 0, column: 4)
        alternate = CherriSourceNavigation(source: text, selection: (text as NSString).range(of: "show(target)"),
                                           line: 81, column: 0)
        window = newWindow
        container = root
        previousKeyWindow = previousWindow
        editor.font = .monospacedSystemFont(ofSize: 17, weight: .regular)
        editor.isEditable = false
        editor.isSelectable = true
        editor.text = source
        editor.selectedRange = target.selection
        container.addSubview(editor)
        anchor.isUserInteractionEnabled = false
        anchor.isAccessibilityElement = false
        anchor.source = source
        anchor.navigation = target
        anchor.completed = { [weak self] id, revealed in
            self?.completions.append(NavigationLifecycleCompletion(id: id, revealed: revealed))
        }
        window.makeKeyAndVisible()
        container.layoutIfNeeded()
        editor.layoutIfNeeded()
    }

    func attach() {
        container.addSubview(anchor)
    }

    func detach() {
        anchor.removeFromSuperview()
    }

    func scrollAwayFromTarget() {
        editor.layoutIfNeeded()
        editor.setContentOffset(CGPoint(x: 0, y: max(0, editor.contentSize.height - editor.bounds.height)), animated: false)
    }

    func close() {
        anchor.navigation = nil
        anchor.completed = nil
        detach()
        window.isHidden = true
        window.rootViewController = nil
        previousKeyWindow?.makeKeyAndVisible()
    }
}

@MainActor
final class CherriSourceNavigationLifecycleTests: XCTestCase {
    func testDetachedPendingRevealRetriesWhenTheSameAnchorReattaches() async throws {
        let fixture = try await makeFixture()
        defer { fixture.close() }
        let originalOffset = fixture.editor.contentOffset

        fixture.attach()
        XCTAssertTrue(fixture.anchor.window === fixture.window)
        fixture.detach()
        XCTAssertNil(fixture.anchor.window)
        await drainMainQueue()
        XCTAssertTrue(fixture.completions.isEmpty)
        XCTAssertEqual(fixture.editor.contentOffset, originalOffset)

        fixture.attach()
        await drainMainQueue()
        XCTAssertEqual(fixture.completions, [NavigationLifecycleCompletion(id: fixture.target.id, revealed: true)])
        try await assertTargetVisible(in: fixture)
        assertOriginalSourceAndSelection(in: fixture)
    }

    func testSupersededDetachedCallbackDoesNotInterfereWithTheCurrentRequest() async throws {
        let fixture = try await makeFixture()
        defer { fixture.close() }

        fixture.attach()
        fixture.detach()
        XCTAssertNil(fixture.anchor.window)
        fixture.anchor.navigation = fixture.alternate
        fixture.editor.selectedRange = fixture.alternate.selection
        // This call runs between A's stale callback and B's reveal. It must not
        // duplicate B if the stale callback has already reached the main queue.
        DispatchQueue.main.async { fixture.anchor.scheduleReveal() }
        fixture.attach()
        await drainMainQueue()

        XCTAssertEqual(fixture.completions, [NavigationLifecycleCompletion(id: fixture.alternate.id, revealed: true)])
        XCTAssertEqual(fixture.editor.selectedRange, fixture.alternate.selection)
        XCTAssertEqual(Array(fixture.editor.text.utf8), Array(fixture.source.utf8))
        XCTAssertTrue(fixture.anchor.window === fixture.window)
    }

    func testCompletedRevealDoesNotRepeatAfterReattachment() async throws {
        let fixture = try await makeFixture()
        defer { fixture.close() }
        fixture.attach()
        await drainMainQueue()
        XCTAssertEqual(fixture.completions, [NavigationLifecycleCompletion(id: fixture.target.id, revealed: true)])
        try await assertTargetVisible(in: fixture)

        fixture.detach()
        await drainMainQueue()
        fixture.scrollAwayFromTarget()
        let offset = fixture.editor.contentOffset
        fixture.attach()
        fixture.anchor.scheduleReveal()
        await drainMainQueue()

        XCTAssertEqual(fixture.completions, [NavigationLifecycleCompletion(id: fixture.target.id, revealed: true)])
        XCTAssertEqual(fixture.editor.contentOffset, offset)
        assertOriginalSourceAndSelection(in: fixture)
    }

    func testReattachedRevealRejectsChangedSourceAndSelection() async throws {
        for changeSource in [true, false] {
            let fixture = try await makeFixture()
            defer { fixture.close() }
            fixture.attach()
            fixture.detach()
            await drainMainQueue()
            XCTAssertTrue(fixture.completions.isEmpty)

            if changeSource {
                fixture.editor.text = fixture.source + "// changed while detached\n"
                fixture.editor.selectedRange = fixture.target.selection
            } else {
                fixture.editor.selectedRange = fixture.alternate.selection
            }
            fixture.editor.layoutIfNeeded()
            fixture.scrollAwayFromTarget()
            let currentSource = Array(fixture.editor.text.utf8)
            let currentSelection = fixture.editor.selectedRange
            let currentOffset = fixture.editor.contentOffset

            fixture.attach()
            await drainMainQueue()
            XCTAssertEqual(fixture.completions, [NavigationLifecycleCompletion(id: fixture.target.id, revealed: false)],
                           changeSource ? "A changed source must reject the pending target" : "A changed selection must reject the pending target")
            XCTAssertEqual(Array(fixture.editor.text.utf8), currentSource)
            XCTAssertEqual(fixture.editor.selectedRange, currentSelection)
            XCTAssertEqual(fixture.editor.contentOffset, currentOffset)
        }
    }

    func testReturningToTheSamePendingRequestCompletesOnlyOnce() async throws {
        let fixture = try await makeFixture()
        defer { fixture.close() }
        fixture.attach()
        fixture.anchor.navigation = fixture.alternate
        fixture.anchor.scheduleReveal()
        fixture.anchor.navigation = fixture.target
        fixture.anchor.scheduleReveal()
        await drainMainQueue()

        XCTAssertEqual(fixture.completions, [NavigationLifecycleCompletion(id: fixture.target.id, revealed: true)],
                       "A to B to A before queue delivery must complete A once and never complete B")
        try await assertTargetVisible(in: fixture)
        assertOriginalSourceAndSelection(in: fixture)
    }

    private func makeFixture() async throws -> NavigationLifecycleFixture {
        let fixture = try NavigationLifecycleFixture()
        do {
            await drainMainQueue()
            fixture.scrollAwayFromTarget()
            XCTAssertNil(fixture.anchor.window)
            XCTAssertTrue(fixture.editor.window === fixture.window)
            XCTAssertGreaterThan(fixture.editor.contentOffset.y, 0)
            let position = try XCTUnwrap(fixture.editor.position(from: fixture.editor.beginningOfDocument,
                                                                offset: fixture.target.selection.location))
            XCTAssertFalse(fixture.editor.bounds.intersects(fixture.editor.caretRect(for: position)),
                           "The target must start outside the real native viewport")
            return fixture
        } catch {
            fixture.close()
            throw error
        }
    }

    private func drainMainQueue() async {
        let drained = expectation(description: "Drain queued reveals and one subsequent scheduling turn")
        DispatchQueue.main.async {
            DispatchQueue.main.async { drained.fulfill() }
        }
        await fulfillment(of: [drained], timeout: 5)
    }

    private func assertTargetVisible(in fixture: NavigationLifecycleFixture) async throws {
        let position = try XCTUnwrap(fixture.editor.position(from: fixture.editor.beginningOfDocument,
                                                            offset: fixture.target.selection.location))
        let visible = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated { fixture.editor.bounds.intersects(fixture.editor.caretRect(for: position)) }
        }, evaluatedWith: nil)
        await fulfillment(of: [visible], timeout: 5)
        XCTAssertTrue(fixture.editor.bounds.intersects(fixture.editor.caretRect(for: position)))
    }

    private func assertOriginalSourceAndSelection(in fixture: NavigationLifecycleFixture) {
        XCTAssertEqual(Array(fixture.editor.text.utf8), Array(fixture.source.utf8))
        XCTAssertEqual(fixture.editor.selectedRange, fixture.target.selection)
    }
}
