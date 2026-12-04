import XCTest

/// Uses the production Definition button and the original editor. A separate
/// native component test measures actual selection and viewport geometry.
final class CherriDefinitionNavigationUITests: XCTestCase {
    private var app: XCUIApplication!
    private var capturedFailure = false

    override func record(_ issue: XCTIssue) {
        if !capturedFailure, let app, app.state == .runningForeground {
            capturedFailure = true
            let hierarchy = XCTAttachment(string: app.debugDescription)
            hierarchy.name = "Definition UI failure hierarchy"
            hierarchy.lifetime = .keepAlways
            add(hierarchy)
        }
        super.record(issue)
    }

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
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        if unique(editors) != nil {
            // The original document browser's observed native back control
            // closes the previous document without changing its source.
            let back = app.navigationBars.buttons.matching(identifier: "BackButton")
            XCTAssertTrue(wait(5) { self.unique(back) != nil })
            try XCTUnwrap(unique(back)).tap()
            XCTAssertTrue(wait(5) { self.unique(editors) == nil })
        }
        // These are the actual native controls observed on this prepared local
        // document browser. The File Provider root's older AX predicate does
        // not match here; the acceptance runner independently verifies that
        // exactly one new local document contains this test's resulting source.
        let browse = app.buttons.matching(NSPredicate(format: "label == %@", "Browse")).firstMatch
        XCTAssertTrue(browse.waitForExistence(timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime)))
        XCTAssertTrue(browse.isHittable)
        browse.tap()
        let create = app.buttons.matching(identifier: "Create Document").firstMatch
        XCTAssertTrue(create.waitForExistence(timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime)))
        XCTAssertTrue(create.isHittable)
        XCTAssertNil(unique(editors), "Use an isolated new document; never replace another acceptance fixture")
        create.tap()
        XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) { self.unique(editors) != nil })
        let editor = try XCTUnwrap(unique(editors))
        let text = try XCTUnwrap(editor.value as? String)
        XCTAssertTrue(text.isEmpty, "The existing --uitesting new-document initializer must be empty")
        editor.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        return editor
    }

    func testDefinitionButtonSelectsDeclarationAndPreservesExactSource() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(en)", "-AppleLocale", "en_US",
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
        // Close through the real document browser so the runner can verify the
        // saved local file, instead of inferring persistence from editor text.
        let back = app.navigationBars.buttons.matching(identifier: "BackButton").firstMatch
        XCTAssertTrue(back.waitForExistence(timeout: 5))
        XCTAssertTrue(back.isHittable)
        back.tap()
        XCTAssertTrue(wait { self.unique(self.app.textViews.matching(identifier: "cherriCodeEditor")) == nil })
        print("[CHERRI_DEFINITION_UI] navigationSourceUnchanged=true declarationSelectionProvenByNativeTyping=true documentClosedThroughNativeBrowser=true")
    }
}
