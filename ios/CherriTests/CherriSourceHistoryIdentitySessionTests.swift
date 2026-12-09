import UIKit
import XCTest
@testable import Cherri

@MainActor
final class CherriSourceHistoryIdentitySessionTests: XCTestCase {
    @MainActor
    private final class Box {
        var document = CherriDocument(text: "wait(1)\nwait(2)")
        let session = CherriSourceEditorSession()
        var restored: [String] = []
        var globalRestores = 0
    }

    private func withEditor(_ body: (Box, UITextView, UndoManager) throws -> Void) throws {
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first)
        let previous = scene.windows.first { $0.isKeyWindow }
        let window = UIWindow(windowScene: scene)
        let controller = UIViewController()
        let view = UITextView(frame: window.bounds)
        controller.view.addSubview(view)
        window.rootViewController = controller
        window.makeKeyAndVisible()
        let box = Box()
        view.text = box.document.text
        XCTAssertTrue(view.becomeFirstResponder())
        let manager = try XCTUnwrap(view.undoManager)
        manager.groupsByEvent = false
        box.session.bind(view, attached: true,
            current: { box.document.sourceUndoSnapshot }, write: { box.document.text = $0 },
            restored: { box.globalRestores += 1 })
        defer {
            box.session.detach(); window.isHidden = true; window.rootViewController = nil
            previous?.makeKey()
        }
        try body(box, view, manager)
    }

    func testEntryMetadataIsRestoredAfterNativeSourceAndBeforeGlobalCallback() throws {
        try withEditor { box, view, manager in
            let before = box.document.text
            let after = "wait(2)\nwait(1)"
            view.selectedRange = NSRange(location: 5, length: 1)
            let beforeCaret = view.selectedRange
            XCTAssertTrue(try box.session.publish(after, actionName: "Move Actions", historyRestored: { snapshot in
                XCTAssertTrue(snapshot.source.utf8.elementsEqual(box.document.text.utf8))
                XCTAssertTrue(snapshot.source.utf8.elementsEqual(view.text.utf8))
                XCTAssertEqual(box.restored.count, box.globalRestores,
                               "Entry metadata must be installed before the existing global restoration hook")
                box.restored.append(snapshot.source)
            }))
            XCTAssertTrue(box.restored.isEmpty, "Forward publication must not claim a history restoration")
            manager.undo()
            XCTAssertEqual(view.text, before)
            XCTAssertEqual(view.selectedRange, beforeCaret)
            manager.redo()
            XCTAssertEqual(view.text, after)
            XCTAssertEqual(box.restored, [before, after])
            XCTAssertEqual(box.globalRestores, 2)
            XCTAssertTrue(view.undoManager === manager)
        }
    }

    func testRejectedStaleSourceDoesNotInvokeIdentityRestoration() throws {
        try withEditor { box, view, manager in
            try box.session.publish("wait(2)\nwait(1)", actionName: "Move Actions", historyRestored: { _ in
                XCTFail("A rejected source Undo must not restore any identity metadata")
            })
            box.document.text = "wait(99)"
            view.text = box.document.text
            manager.undo()
            XCTAssertEqual(box.document.text, "wait(99)")
            XCTAssertEqual(box.globalRestores, 0)
        }
    }
}
