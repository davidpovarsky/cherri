import SwiftUI
import UIKit
import XCTest
@testable import Cherri

@MainActor
final class NativeRichVariableLayoutTests: XCTestCase {
    private struct Measurement: UIViewRepresentable {
        let identifier: String
        var ideal: CGSize?

        func makeUIView(context: Context) -> UIView {
            let view = UIView()
            view.accessibilityIdentifier = identifier
            return view
        }

        func updateUIView(_ view: UIView, context: Context) {}

        func sizeThatFits(_ proposal: ProposedViewSize, uiView: UIView, context: Context) -> CGSize? {
            ideal ?? proposal.replacingUnspecifiedDimensions()
        }
    }

    private struct FlowFixture: View {
        let prefix: String
        let direction: LayoutDirection

        var body: some View {
            // Use the production Layout, so this detects both missing and
            // accidental double mirroring by the SwiftUI layout engine.
            NativeReferenceFlow(spacing: 5) {
                Measurement(identifier: prefix + "a", ideal: CGSize(width: 70, height: 22))
                Measurement(identifier: prefix + "b", ideal: CGSize(width: 55, height: 30))
                Measurement(identifier: prefix + "c", ideal: CGSize(width: 80, height: 18))
            }
            .background(Measurement(identifier: prefix + "bounds"))
            .frame(width: 150)
            .environment(\.layoutDirection, direction)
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

    private func mount<V: View>(_ root: V) throws -> Mounted {
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        let previous = scene.windows.first { $0.isKeyWindow }
        let controller = UIHostingController(rootView: AnyView(root))
        let window = UIWindow(windowScene: scene)
        window.rootViewController = controller
        window.makeKeyAndVisible()
        controller.view.layoutIfNeeded()
        return Mounted(window: window, previousWindow: previous, controller: controller)
    }

    private func view(_ identifier: String, in root: UIView) -> UIView? {
        var pending = [root]
        while let view = pending.popLast() {
            if view.accessibilityIdentifier == identifier { return view }
            pending.append(contentsOf: view.subviews)
        }
        return nil
    }

    private func rect(_ identifier: String, in mounted: Mounted) throws -> CGRect {
        let view = try XCTUnwrap(view(identifier, in: mounted.controller.view))
        return view.convert(view.bounds, to: mounted.controller.view)
    }

    func testProductionFlowMirrorsAndWrapsUsingNativeLayoutDirection() async throws {
        let mounted = try mount(VStack(spacing: 30) {
            FlowFixture(prefix: "ltr-", direction: .leftToRight)
            FlowFixture(prefix: "rtl-", direction: .rightToLeft)
        })
        defer { mounted.close() }
        let ready = expectation(for: NSPredicate { _, _ in
            MainActor.assumeIsolated {
                self.view("rtl-c", in: mounted.controller.view)?.bounds.width == 80
            }
        }, evaluatedWith: nil)
        await fulfillment(of: [ready], timeout: 5)
        let ltr = try rect("ltr-bounds", in: mounted)
        let rtl = try rect("rtl-bounds", in: mounted)
        XCTAssertEqual(ltr.width, 150, accuracy: 0.5)
        XCTAssertEqual(rtl.width, ltr.width, accuracy: 0.5)
        XCTAssertEqual(ltr.height, 53, accuracy: 0.5)
        XCTAssertEqual(rtl.height, ltr.height, accuracy: 0.5)
        for identifier in ["a", "b", "c"] {
            let left = try rect("ltr-" + identifier, in: mounted)
            let right = try rect("rtl-" + identifier, in: mounted)
            print("[CHERRI_RICH_FLOW] item=\(identifier) ltr=\(left) rtl=\(right) ltrBounds=\(ltr) rtlBounds=\(rtl)")
            XCTAssertEqual(left.width, right.width, accuracy: 0.5)
            XCTAssertEqual(left.minX - ltr.minX, rtl.maxX - right.maxX, accuracy: 0.5)
            XCTAssertEqual(left.minY - ltr.minY, right.minY - rtl.minY, accuracy: 0.5)
            XCTAssertTrue(ltr.insetBy(dx: -0.5, dy: -0.5).contains(left))
            XCTAssertTrue(rtl.insetBy(dx: -0.5, dy: -0.5).contains(right))
        }
        XCTAssertGreaterThan(try rect("ltr-c", in: mounted).minY, try rect("ltr-b", in: mounted).maxY)
        XCTAssertGreaterThan(try rect("rtl-c", in: mounted).minY, try rect("rtl-b", in: mounted).maxY)
    }

    func testActualLongRichReferenceExpandsForAccessibilityDynamicType() throws {
        let reference = NativeRichReference(
            label: String(repeating: "שלום 🦋 e\u{301} ", count: 18), type: "Variable", outputUUID: nil,
            modifiers: ["LongPropertyWithoutWhitespace1234567890"], producerIndex: nil,
            producerIdentifier: nil, icon: "f_cursive")
        let value = NativeRichValue(segments: [.text("לפני "), .reference(reference), .text(" אחרי")])
        var heights: [LayoutDirection: [CGFloat]] = [:]
        for direction in [LayoutDirection.leftToRight, .rightToLeft] {
            for size in [DynamicTypeSize.large, .accessibility5] {
                let mounted = try mount(NativeRichValueView(value: value, onJump: { _ in
                    XCTFail("Read-only layout must not trigger a producing-action jump")
                })
                .environment(\.layoutDirection, direction)
                .environment(\.dynamicTypeSize, size))
                let measured = mounted.controller.sizeThatFits(in: CGSize(width: 240, height: 10_000))
                mounted.close()
                print("[CHERRI_RICH_DYNAMIC_TYPE] direction=\(direction) size=\(size) measured=\(measured)")
                XCTAssertTrue(measured.width.isFinite && measured.height.isFinite)
                XCTAssertEqual(measured.width, 240, accuracy: 0.5)
                XCTAssertGreaterThan(measured.height, 0)
                XCTAssertLessThan(measured.height, 10_000)
                heights[direction, default: []].append(measured.height)
            }
            let values = try XCTUnwrap(heights[direction])
            XCTAssertGreaterThan(values[1], values[0], "The actual long chip must expand when Dynamic Type increases")
        }
        for index in 0..<2 {
            XCTAssertEqual(try XCTUnwrap(heights[.leftToRight])[index],
                           try XCTUnwrap(heights[.rightToLeft])[index], accuracy: 0.5)
        }
    }
}
