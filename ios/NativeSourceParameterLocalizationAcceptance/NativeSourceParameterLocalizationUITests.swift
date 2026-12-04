import XCTest

/// Opt-in acceptance of the production parameter editor in Hebrew. The existing
/// fixture helper performs the real OS document handoff before this test.
/// This test never clears a document, edits a fixture, or injects app state.
final class NativeSourceParameterLocalizationUITests: XCTestCase {
    private let fixture = "let settings = {\"age\": 25, \"values\": [\"first\", \"second\"]}\nshow(settings[\"age\"])\n"
    private var app: XCUIApplication!

    private func wait(_ seconds: TimeInterval = 8, _ condition: @escaping () -> Bool) -> Bool {
        XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in condition() },
                                                     object: nil)], timeout: seconds) == .completed
    }

    private func visible(_ query: XCUIElementQuery) -> XCUIElement? {
        let found = query.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
        guard let first = found.first,
              found.allSatisfy({ $0.frame == first.frame && $0.label == first.label }) else { return nil }
        return found.last
    }

    private func button(_ name: String) throws -> XCUIElement {
        let query = app.buttons.matching(NSPredicate(format: "identifier == %@ OR label == %@", name, name))
        let found = wait { self.visible(query) != nil }
        if !found { attach("Missing unique visible button: \(name)") }
        XCTAssertTrue(found, "Missing unique visible button: \(name)")
        return try XCTUnwrap(visible(query))
    }

    private func attach(_ name: String) {
        for attachment in [XCTAttachment(screenshot: app.screenshot()), XCTAttachment(string: app.debugDescription)] {
            attachment.name = name
            attachment.lifetime = .keepAlways
            add(attachment)
        }
    }

    private func exactSource(_ editor: XCUIElement) -> Bool {
        guard let source = editor.value as? String else { return false }
        return source.utf8.elementsEqual(fixture.utf8)
    }

    func testPreparedHebrewNestedParameterInterfacePreservesOriginalSource() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.activate()
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        XCTAssertTrue(wait { self.visible(editors) != nil })
        let editor = try XCTUnwrap(visible(editors))
        XCTAssertTrue(exactSource(editor), "Only the exact prepared synthetic document may be used")
        let build = try button("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        let status = app.staticTexts["compiledStatusText"]
        XCTAssertTrue(status.waitForExistence(timeout: 15))
        let compiledStatus = status.label
        let collections = app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH %@",
                                                           "nativeSourceCollection_"))
        XCTAssertTrue(wait { self.visible(collections) != nil })
        try XCTUnwrap(visible(collections)).tap()
        XCTAssertTrue(app.staticTexts["מילון"].waitForExistence(timeout: 5))
        XCTAssertEqual(try button("nativeSourceAddItem").label, "הוספת פריט")
        XCTAssertEqual(try button("nativeSourceSave").label, "סיום")
        XCTAssertFalse(try button("nativeSourceSave").isEnabled)
        attach("Hebrew dictionary parameters")

        try button("ערך: [\"first\", \"second\"]").tap()
        XCTAssertTrue(app.staticTexts["רשימה"].waitForExistence(timeout: 5))
        try button("ערך: \"first\"").tap()
        let fields = app.descendants(matching: .any).matching(identifier: "nativeSourceScalarInput")
        XCTAssertTrue(wait { self.visible(fields) != nil })
        let field = try XCTUnwrap(visible(fields))
        XCTAssertEqual(field.value as? String, "first", "Authored text is not a localization key")
        let changeType = try button("nativeSourceChangeType")
        XCTAssertEqual(changeType.label, "שינוי סוג")
        changeType.tap()
        attach("Hebrew type menu")
        for title in ["טקסט", "מספר", "ערך בוליאני", "רשימה", "מילון", "ביטוי"] {
            _ = try button(title)
        }
        // This menu choice only reveals the original source editor. It does not
        // select a replacement type or modify the authored expression.
        try button("ביטוי").tap()
        let sourceEditors = app.textViews.matching(identifier: "nativeSourceExpression")
        XCTAssertTrue(wait { self.visible(sourceEditors) != nil })
        let sourceEditor = try XCTUnwrap(visible(sourceEditors))
        XCTAssertEqual(sourceEditor.label, "ביטוי בקוד המקור")
        XCTAssertEqual(sourceEditor.value as? String, "\"first\"")
        XCTAssertEqual(app.webViews.count, 0)
        XCTAssertFalse(try button("nativeSourceSave").isEnabled)
        attach("Hebrew source expression and native controls")

        try button("ביטול").tap()
        _ = try button("ערך: \"first\"")
        try button("ביטול").tap()
        _ = try button("ערך: [\"first\", \"second\"]")
        try button("ביטול").tap()
        XCTAssertTrue(wait { self.exactSource(editor) })
        XCTAssertEqual(status.label, compiledStatus)
        attach("Original source and compiled status after Hebrew parameter navigation")
    }
}
