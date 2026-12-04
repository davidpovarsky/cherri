import SwiftUI
import UIKit
import XCTest
@testable import CodeEditorView
@testable import Cherri

@MainActor
final class CherriWorkspaceLayoutTests: XCTestCase {
    func testWindowSizesKeepBothPanesFiniteAndReachable() {
        for horizontal in [false, true] {
            for extent: CGFloat in [0, 10, 16, 180, 390, 768, 1024, 1366] {
                for preference in [-10.0, 0, 0.1, 0.5, 0.9, 1, 10] {
                    let value = CherriWorkspaceSplitMetrics(extent: extent, fraction: preference, horizontal: horizontal)
                    XCTAssertTrue(value.codeExtent.isFinite && value.previewExtent.isFinite)
                    XCTAssertGreaterThanOrEqual(value.codeExtent, 0)
                    XCTAssertGreaterThanOrEqual(value.previewExtent, 0)
                    XCTAssertEqual(value.codeExtent + value.previewExtent, max(0, extent - 16), accuracy: 0.001)
                    if extent > 16 {
                        XCTAssertGreaterThan(value.codeExtent, 0)
                        XCTAssertGreaterThan(value.previewExtent, 0)
                    }
                }
            }
        }
    }

    func testCorruptSavedFractionsAndZeroGeometryCannotProduceNaN() {
        for fraction in [Double.nan, .infinity, -.infinity] {
            let value = CherriWorkspaceSplitMetrics(extent: 800, fraction: fraction, horizontal: true)
            XCTAssertEqual(value.fraction, 0.5)
            XCTAssertEqual(value.resizedFraction(translation: .nan, rightToLeft: false, horizontal: true), 0.5)
        }
        for extent in [CGFloat.nan, .infinity, -.infinity, 0] {
            let value = CherriWorkspaceSplitMetrics(extent: extent, fraction: 0.5, horizontal: false)
            XCTAssertEqual(value.availableExtent, 0)
            XCTAssertEqual(value.resizedFraction(translation: 500, rightToLeft: true, horizontal: false), 0.5)
        }
    }

    func testRTLReversesHorizontalDragButNotVerticalDrag() {
        let value = CherriWorkspaceSplitMetrics(extent: 1016, fraction: 0.5, horizontal: true)
        XCTAssertEqual(value.resizedFraction(translation: 100, rightToLeft: false, horizontal: true), 0.6, accuracy: 0.001)
        XCTAssertEqual(value.resizedFraction(translation: -100, rightToLeft: true, horizontal: true), 0.6, accuracy: 0.001)
        XCTAssertEqual(value.resizedFraction(translation: 100, rightToLeft: true, horizontal: false), 0.6, accuracy: 0.001)
        XCTAssertEqual(value.resizedFraction(translation: -100, rightToLeft: true, horizontal: false), 0.4, accuracy: 0.001)
    }

    func testDragAndAccessibilityRespectMinimumPaneSize() {
        let value = CherriWorkspaceSplitMetrics(extent: 1016, fraction: 0.5, horizontal: true)
        XCTAssertEqual(value.resizedFraction(translation: -10000, rightToLeft: false, horizontal: true), 0.24)
        XCTAssertEqual(value.resizedFraction(translation: 10000, rightToLeft: false, horizontal: true), 0.76)
        XCTAssertEqual(value.clamped(0), 0.24)
        XCTAssertEqual(value.clamped(1), 0.76)
        XCTAssertEqual(value.clamped(.nan), value.fraction)
    }

    private final class Model: ObservableObject {
        @Published var mode = CherriWorkspaceDisplayMode.both
        @Published var horizontal = true
        @Published var fraction = 0.5
    }

    private struct Probe: UIViewRepresentable {
        let identifier: String

        func makeUIView(context: Context) -> UITextView {
            let view: UITextView
            if identifier == "layoutCode" {
                view = CodeView(frame: .zero, with: .cherri(),
                                viewLayout: .init(showMinimap: false, wrapText: true),
                                indentation: .standard, theme: .defaultLight,
                                setText: { _ in }, setMessages: { _ in })
            } else {
                view = UITextView()
            }
            view.accessibilityIdentifier = identifier
            view.text = "Preserve \u{05E9}\u{05DC}\u{05D5}\u{05DD} and \u{1F34E} selection"
            return view
        }

        func updateUIView(_ view: UITextView, context: Context) {}
    }

    private struct Fixture: View {
        @ObservedObject var model: Model

        var body: some View {
            CherriWorkspaceLayout(mode: model.mode, horizontal: model.horizontal, fraction: $model.fraction,
                code: { Probe(identifier: "layoutCode") }, preview: { Probe(identifier: "layoutVisual") })
        }
    }

    private struct Mounted {
        let window: UIWindow
        let previousWindow: UIWindow?
        let controller: UIHostingController<AnyView>

        func close() {
            window.isHidden = true
            window.rootViewController = nil
            previousWindow?.makeKeyAndVisible()
        }
    }

    private func mount(_ model: Model, direction: LayoutDirection = .leftToRight) throws -> Mounted {
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        let previous = scene.windows.first { $0.isKeyWindow }
        let controller = UIHostingController(rootView: AnyView(Fixture(model: model).environment(\.layoutDirection, direction)))
        let window = UIWindow(windowScene: scene)
        window.rootViewController = controller
        window.makeKeyAndVisible()
        controller.view.layoutIfNeeded()
        return Mounted(window: window, previousWindow: previous, controller: controller)
    }

    private func probes(in view: UIView) -> [UITextView] {
        (view as? UITextView).map { [$0] } ?? view.subviews.flatMap { probes(in: $0) }
    }

    private func rect(_ view: UIView, in mounted: Mounted) -> CGRect {
        view.convert(view.bounds, to: mounted.controller.view)
    }

    private func wait(_ condition: () -> Bool) async throws -> Bool {
        let deadline = ProcessInfo.processInfo.systemUptime + 3
        repeat {
            if condition() { return true }
            try await Task.sleep(for: .milliseconds(20))
        } while ProcessInfo.processInfo.systemUptime < deadline
        return false
    }

    func testNativeViewsAndSelectionSurviveModesAndAxisChanges() async throws {
        let model = Model()
        let mounted = try mount(model)
        defer { mounted.close() }
        let ready = try await wait { self.probes(in: mounted.controller.view).count == 2 }
        XCTAssertTrue(ready)
        let code = try XCTUnwrap(probes(in: mounted.controller.view).first { $0.accessibilityIdentifier == "layoutCode" })
        let visual = try XCTUnwrap(probes(in: mounted.controller.view).first { $0.accessibilityIdentifier == "layoutVisual" })
        let text = code.text
        code.selectedRange = NSRange(location: 9, length: 4)
        let selection = code.selectedRange

        for mode in [CherriWorkspaceDisplayMode.code, .preview, .both] {
            model.mode = mode
            let changed = try await wait {
                let width = self.rect(code, in: mounted).width
                return mode == .both ? width < mounted.controller.view.bounds.width * 0.9
                    : abs(width - mounted.controller.view.bounds.width) < 1
            }
            XCTAssertTrue(changed)
            XCTAssertTrue(probes(in: mounted.controller.view).contains { $0 === code })
            XCTAssertTrue(probes(in: mounted.controller.view).contains { $0 === visual })
            XCTAssertEqual(code.text, text)
            XCTAssertEqual(code.selectedRange, selection)
        }
        model.horizontal = false
        let stacked = try await wait { self.rect(visual, in: mounted).minY > self.rect(code, in: mounted).minY }
        XCTAssertTrue(stacked)
        XCTAssertTrue(probes(in: mounted.controller.view).contains { $0 === code })
        XCTAssertEqual(code.selectedRange, selection)
    }

    func testRTLPlacesCodeOnTheRightAndResizesTheRealNativeViews() async throws {
        let model = Model()
        let mounted = try mount(model, direction: .rightToLeft)
        defer { mounted.close() }
        let ready = try await wait { self.probes(in: mounted.controller.view).count == 2 }
        XCTAssertTrue(ready)
        let code = try XCTUnwrap(probes(in: mounted.controller.view).first { $0.accessibilityIdentifier == "layoutCode" })
        let visual = try XCTUnwrap(probes(in: mounted.controller.view).first { $0.accessibilityIdentifier == "layoutVisual" })
        let placed = try await wait { self.rect(code, in: mounted).minX > self.rect(visual, in: mounted).minX }
        XCTAssertTrue(placed, "Custom layout must honor native right-to-left ordering")
        let oldWidth = rect(code, in: mounted).width
        model.fraction = 0.6
        let resized = try await wait { self.rect(code, in: mounted).width > oldWidth + 1 }
        XCTAssertTrue(resized)
        XCTAssertGreaterThan(rect(code, in: mounted).minX, rect(visual, in: mounted).minX)
        model.horizontal = false
        let stacked = try await wait { self.rect(code, in: mounted).maxY < self.rect(visual, in: mounted).minY }
        XCTAssertTrue(stacked, "RTL must not reverse the vertical arrangement on compact windows")
    }

    func testSingleModeRoutesNativeTouchesToTheVisiblePane() async throws {
        let model = Model()
        let mounted = try mount(model)
        defer { mounted.close() }
        let ready = try await wait { self.probes(in: mounted.controller.view).count == 2 }
        XCTAssertTrue(ready)
        let code = try XCTUnwrap(probes(in: mounted.controller.view).first { $0.accessibilityIdentifier == "layoutCode" })
        let visual = try XCTUnwrap(probes(in: mounted.controller.view).first { $0.accessibilityIdentifier == "layoutVisual" })

        for mode in [CherriWorkspaceDisplayMode.preview, .code] {
            model.mode = mode
            let visible = mode == .code ? code : visual
            let hidden = mode == .code ? visual : code
            let routed = try await wait {
                let point = visible.convert(CGPoint(x: visible.bounds.midX, y: visible.bounds.midY), to: mounted.window)
                guard let hit = mounted.window.hitTest(point, with: nil) else { return false }
                return (hit === visible || hit.isDescendant(of: visible))
                    && hit !== hidden && !hit.isDescendant(of: hidden)
            }
            XCTAssertTrue(routed, "Native hit testing must reach the visible pane, never the retained hidden view")
            XCTAssertFalse(hidden.isFirstResponder)

            var ancestors: [[String: String]] = []
            var current: UIView? = hidden
            while let view = current {
                ancestors.append([
                    "class": String(describing: type(of: view)), "alpha": String(describing: view.alpha),
                    "isHidden": String(view.isHidden), "isUserInteractionEnabled": String(view.isUserInteractionEnabled),
                    "accessibilityElementsHidden": String(view.accessibilityElementsHidden)
                ])
                current = view.superview
            }
            let data = try JSONSerialization.data(withJSONObject: ancestors, options: [.prettyPrinted, .sortedKeys])
            let attachment = XCTAttachment(data: data, uniformTypeIdentifier: "public.json")
            attachment.name = "Native hidden pane ancestors in \(mode.rawValue)"
            attachment.lifetime = .keepAlways
            add(attachment)
        }
    }
}
