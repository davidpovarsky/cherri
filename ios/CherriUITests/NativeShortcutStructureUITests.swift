import XCTest

/// New structural behavior, not a replay of any protected editor test.
final class NativeShortcutStructureUITests: XCTestCase {
    func testNativeDragThenMenuMovesActualSourceAndCompiledPreview() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["--uitesting", "-Cherri.livePreview", "NO",
                               "-AppleLanguages", "(en)", "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')"]
        app.launch()
        let editor = app.textViews["cherriCodeEditor"]
        let creation = app.buttons.matching(NSPredicate(format: "identifier == %@ OR label == %@",
                                                         "Create Document", "Create Document"))
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        let ready = XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in
            if editor.exists && editor.isHittable { return true }
            return creation.allElementsBoundByAccessibilityElement.filter { $0.isHittable }.count == 1
        }, object: nil)
        let initial = XCTWaiter.wait(for: [ready], timeout: min(16, max(0, deadline - ProcessInfo.processInfo.systemUptime)))
        if initial != .completed {
            let attachment = XCTAttachment(string: app.debugDescription)
            attachment.name = "Structure startup AX tree"
            attachment.lifetime = .keepAlways
            add(attachment)
        }
        XCTAssertEqual(initial, .completed, "A real editor or one hittable creation control is required")
        if !editor.exists {
            let candidates = creation.allElementsBoundByAccessibilityElement.filter { $0.isHittable }
            XCTAssertEqual(candidates.count, 1)
            XCTAssertLessThan(ProcessInfo.processInfo.systemUptime, deadline)
            try XCTUnwrap(candidates.first).tap()
        }
        XCTAssertTrue(editor.waitForExistence(timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime)))
        XCTAssertTrue(editor.isHittable)
        if let value = editor.value as? String, !value.isEmpty {
            let clear = app.buttons["clearEditorButton"]
            XCTAssertTrue(clear.waitForExistence(timeout: 3))
            clear.tap()
            // The release integration uses a genuine destructive confirmation.
            if app.alerts.firstMatch.exists {
                let confirm = app.alerts.firstMatch.buttons.matching(NSPredicate(format: "label CONTAINS[c] %@", "Clear")).firstMatch
                XCTAssertTrue(confirm.exists)
                confirm.tap()
            }
        }
        try expectSource(editor, "")
        let original = "wait(1)\nwait(2)\n"
        let moved = "wait(2)\nwait(1)\n"
        editor.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        editor.typeText(original)
        try expectSource(editor, original)

        let build = app.buttons["buildButton"]
        XCTAssertTrue(build.waitForExistence(timeout: 5))
        XCTAssertTrue(build.isHittable)
        build.tap()
        XCTAssertTrue(app.staticTexts["compiledStatusText"].waitForExistence(timeout: 12))
        XCTAssertTrue(app.scrollViews["nativeShortcutPreview"].waitForExistence(timeout: 6))
        XCTAssertFalse(app.webViews.firstMatch.exists)

        let from = app.descendants(matching: .any).matching(identifier: "nativeActionDrag_0").firstMatch
        let to = app.descendants(matching: .any).matching(identifier: "nativeAction_1").firstMatch
        XCTAssertTrue(from.waitForExistence(timeout: 6))
        XCTAssertTrue(to.waitForExistence(timeout: 6))
        XCTAssertTrue(from.isHittable)
        XCTAssertTrue(to.isHittable)
        from.press(forDuration: 1.0, thenDragTo: to)
        try expectSource(editor, moved)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].waitForExistence(timeout: 12))

        let menu = app.buttons["nativeActionOptions_0"]
        XCTAssertTrue(menu.waitForExistence(timeout: 6))
        menu.tap()
        let moveDown = app.buttons["Move Down"]
        XCTAssertTrue(moveDown.waitForExistence(timeout: 5))
        moveDown.tap()
        try expectSource(editor, original)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].waitForExistence(timeout: 12))
        XCTAssertFalse(app.webViews.firstMatch.exists)
    }

    private func expectSource(_ editor: XCUIElement, _ source: String) throws {
        let predicate = NSPredicate { _, _ in
            guard let value = editor.value as? String else { return false }
            return value.utf16.elementsEqual(source.utf16)
        }
        let e = XCTNSPredicateExpectation(predicate: predicate, object: nil)
        XCTAssertEqual(XCTWaiter.wait(for: [e], timeout: 12), .completed,
                       "Editor must expose the exact expected UTF-16 source")
    }
}
