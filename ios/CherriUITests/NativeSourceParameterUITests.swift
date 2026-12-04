import XCTest

/// Uses a synthetic .cherri file installed in the dedicated simulator's real
/// Documents folder. Exercises the production document picker and editor;
/// no app-state injection, test-only edit hooks, or compiler calls.
final class NativeSourceParameterUITests: XCTestCase {
    private let fixture = "let settings = {\"age\": 25, \"values\": [\"first\", \"second\"]}\nshow(settings[\"age\"])\n"
    private var app: XCUIApplication!

    private func wait(_ seconds: TimeInterval = 8, _ predicate: @escaping () -> Bool) -> Bool {
        let e = XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in predicate() }, object: nil)
        return XCTWaiter.wait(for: [e], timeout: seconds) == .completed
    }

    private func visible(_ query: XCUIElementQuery) -> XCUIElement? {
        let matches = query.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
        // The system document picker exposes a wrapper and a child for
        // the same segmented button. Coalesce only identical frames and
        // labels; distinct visible controls remain ambiguous.
        guard let first = matches.first else { return nil }
        guard matches.allSatisfy({ $0.frame == first.frame && $0.label == first.label }) else { return nil }
        return matches.last
    }

    private func button(_ identifier: String) throws -> XCUIElement {
        let query = app.buttons.matching(identifier: identifier)
        XCTAssertTrue(wait { self.visible(query) != nil }, "Missing unique visible button: \(identifier)")
        return try XCTUnwrap(visible(query))
    }

    private func named(_ labels: [String]) -> XCUIElement? {
        let predicate = NSPredicate(format: "label IN %@ OR identifier IN %@", labels, labels)
        // Prefer actionable elements, not a nested text label for the same row.
        return visible(app.buttons.matching(predicate))
            ?? visible(app.cells.matching(predicate))
            ?? visible(app.otherElements.matching(predicate))
            ?? visible(app.staticTexts.matching(predicate))
    }

    private func openFixture() throws -> XCUIElement {
        let editor = app.textViews["cherriCodeEditor"]
        // The runner opens the fixture through simctl openurl before this
        // test, using the actual iPadOS document handoff. If the runner
        // relaunched the app, that same file must appear in Recents.
        if wait(8, { editor.exists && editor.isHittable }) { return editor }
        let fixtureNames = ["NativeComplexFixture", "NativeComplexFixture.cherri"]
        if wait(8, { self.named(fixtureNames) != nil }), let file = named(fixtureNames) {
            file.tap()
        }
        guard wait(20, { editor.exists && editor.isHittable }) else {
            let attachment = XCTAttachment(string: app.debugDescription)
            attachment.name = "Native source fixture picker"
            attachment.lifetime = .keepAlways
            add(attachment)
            XCTFail("The real document editor must open through the OS file handoff")
            throw CocoaError(.fileNoSuchFile)
        }
        return editor
    }

    private func expectSource(_ editor: XCUIElement, _ expected: String) {
        XCTAssertTrue(wait(12) {
            guard let value = editor.value as? String else { return false }
            return value.utf16.elementsEqual(expected.utf16)
        }, "The actual code editor must show the exact expected source")
    }

    func testEditNestedListFromDictionaryCardPublishesExactSource() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(en)",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')",
                               "-Cherri.livePreview", "NO"]
        app.activate()
        let editor = try openFixture()
        expectSource(editor, fixture)
        let build = try button("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        XCTAssertTrue(wait(15) { self.app.staticTexts["compiledStatusText"].exists })
        if let preview = visible(app.segmentedControls.buttons.matching(identifier: "Preview")) {
            preview.tap()
        }
        let collection = app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH %@", "nativeSourceCollection_"))
        XCTAssertTrue(wait(10) { self.visible(collection) != nil }, "The native Dictionary must link directly to its authored source")
        try XCTUnwrap(visible(collection)).tap()
        try button("Value: [\"first\", \"second\"]").tap()
        try button("Value: \"first\"").tap()
        let inputs = app.descendants(matching: .any).matching(identifier: "nativeSourceScalarInput")
        XCTAssertTrue(wait { self.visible(inputs) != nil })
        let input = try XCTUnwrap(visible(inputs))
        XCTAssertEqual(input.value as? String, "first")
        // Tap at the actual end of the single-line text, as in the
        // production editor tests. A central tap placed the caret before
        // "first" on this iPad and did not delete the original characters.
        input.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        input.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 5) + "changed")
        XCTAssertTrue(wait { (input.value as? String)?.utf16.elementsEqual("changed".utf16) == true },
                      "Real input must contain the exact replacement before saving")
        try button("nativeSourceSave").tap()
        XCTAssertTrue(wait { self.named(["Value: \"changed\""]) != nil })
        try button("nativeSourceSave").tap()
        XCTAssertTrue(wait { self.named(["Value: [\"changed\", \"second\"]"]) != nil })
        try button("nativeSourceSave").tap()
        XCTAssertTrue(wait(15) { self.visible(collection) != nil }, "Save must dismiss only after successful compilation")
        XCTAssertTrue(try XCTUnwrap(visible(collection)).exists)
        if let code = visible(app.segmentedControls.buttons.matching(identifier: "Code")) {
            code.tap()
        }
        expectSource(editor, fixture.replacingOccurrences(of: "\"first\"", with: "\"changed\""))
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists)
        XCTAssertFalse(app.webViews.firstMatch.exists)
        let reference = try button("nativeVariableReference")
        XCTAssertEqual(reference.label, "settings (age)")
        reference.tap()
        try button("nativeVariableJump").tap()
        XCTAssertTrue(wait { self.visible(collection) != nil && !self.app.buttons["nativeVariableJump"].exists })

    }
}
