import XCTest

/// Uses the production Definition button and the original editor. A separate
/// native component test measures actual selection and viewport geometry.
final class CherriDefinitionNavigationUITests: XCTestCase {
    private var app: XCUIApplication!

    private func wait(_ seconds: TimeInterval = 8, _ predicate: @escaping () -> Bool) -> Bool {
        let expectation = XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in predicate() }, object: nil)
        return XCTWaiter.wait(for: [expectation], timeout: seconds) == .completed
    }

    private func unique(_ query: XCUIElementQuery) -> XCUIElement? {
        let visible = query.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
        return visible.count == 1 ? visible[0] : nil
    }

    private func button(_ identifier: String) throws -> XCUIElement {
        let query = app.buttons.matching(identifier: identifier)
        XCTAssertTrue(wait { self.unique(query) != nil }, "One actual visible button is required: \(identifier)")
        return try XCTUnwrap(unique(query))
    }

    private func openEditor() throws -> XCUIElement {
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        XCTAssertTrue(CherriLocalDocumentBrowserStartup.prepare(app, deadline: deadline),
                      "Use the existing real local document startup flow")
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        let create = app.buttons.matching(identifier: "Create Document")
        XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) {
            self.unique(editors) != nil || self.unique(create) != nil
        })
        if unique(editors) == nil { try XCTUnwrap(unique(create)).tap() }
        XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) { self.unique(editors) != nil })
        let editor = try XCTUnwrap(unique(editors))
        let text = try XCTUnwrap(editor.value as? String)
        if !text.isEmpty {
            try button("clearEditorButton").tap()
            let confirm = app.alerts["Clear Document?"].buttons["Clear Document"]
            XCTAssertTrue(confirm.waitForExistence(timeout: 5))
            confirm.tap()
            XCTAssertTrue(wait(5) { (editor.value as? String)?.isEmpty == true })
        }
        editor.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        return editor
    }

    func testDefinitionButtonSelectsDeclarationAndPreservesExactSource() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(en)",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')", "-Cherri.livePreview", "NO"]
        app.launch()
        let editor = try openEditor()
        let source = "let greeting = \"Cherri\"\n" + String(repeating: "// gap\n", count: 40) + "show(greeting)\n"
        editor.typeText(source)
        XCTAssertTrue(wait(12) { (editor.value as? String)?.utf16.elementsEqual(source.utf16) == true })
        let definition = try button("definitionButton")
        XCTAssertEqual(definition.label, "Go to Definition")
        definition.tap()
        let result = app.staticTexts["definitionContent"]
        XCTAssertTrue(wait { result.exists && result.label == "Definition at 1:5" })
        XCTAssertEqual(Array(try XCTUnwrap(editor.value as? String).utf16), Array(source.utf16),
                       "Navigation itself must never rewrite the document")
        let screenshot = XCTAttachment(screenshot: app.screenshot())
        screenshot.name = "Native definition selected before any edit"
        screenshot.lifetime = .keepAlways
        add(screenshot)

        // A real keystroke after the read-only assertion proves the selection
        // belongs to the declaration, rather than the reference or old caret.
        editor.typeText("destination")
        let expected = source.replacingCharacters(in: try XCTUnwrap(Range((source as NSString).range(of: "greeting"), in: source)),
                                                   with: "destination")
        XCTAssertTrue(wait(12) { (editor.value as? String)?.utf16.elementsEqual(expected.utf16) == true },
                      "Typing must replace exactly the declaration selected by the real Definition action")
        XCTAssertFalse(app.webViews.firstMatch.exists)
        print("[CHERRI_DEFINITION_UI] navigationSourceUnchanged=true declarationSelectionProvenByNativeTyping=true")
    }
}
