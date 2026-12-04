import XCTest

/// Creates or opens a real local document, then enters this test's synthetic
/// source through the production editor and keyboard. No preinstalled fixture,
/// app-state injection, test-only edit hooks, or compiler calls are required.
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
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        let creation = app.buttons.matching(NSPredicate(
            format: "identifier == %@ OR label == %@", "Create Document", "Create Document"
        ))
        guard CherriLocalDocumentBrowserStartup.prepare(app, deadline: deadline) else {
            XCTFail("The real local Cherri document destination must be ready within the shared startup budget")
            throw CocoaError(.userCancelled)
        }
        let initialReady = wait(min(16, max(0, deadline - ProcessInfo.processInfo.systemUptime))) {
            guard ProcessInfo.processInfo.systemUptime < deadline,
                  self.app.state == .runningForeground else { return false }
            let current = editors.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
            if current.count == 1 { return true }
            guard current.isEmpty else { return false }
            return creation.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }.count == 1
        }
        guard initialReady, ProcessInfo.processInfo.systemUptime < deadline else {
            let attachment = XCTAttachment(string: app.debugDescription)
            attachment.name = "Native source fixture startup"
            attachment.lifetime = .keepAlways
            add(attachment)
            XCTFail("One real editor or one real Create Document control is required")
            throw CocoaError(.userCancelled)
        }
        let current = editors.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
        guard current.count <= 1 else {
            XCTFail("The production editor must be unambiguous")
            throw CocoaError(.userCancelled)
        }
        if current.isEmpty {
            let candidates = creation.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
            guard candidates.count == 1, let create = candidates.first,
                  ProcessInfo.processInfo.systemUptime < deadline, create.isHittable else {
                XCTFail("A single real Create Document action must remain available within the startup budget")
                throw CocoaError(.userCancelled)
            }
            create.tap()
        }
        guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
            ProcessInfo.processInfo.systemUptime < deadline &&
                editors.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }.count == 1
        }), ProcessInfo.processInfo.systemUptime <= deadline else {
            XCTFail("The real editor must become interactive within the shared startup budget")
            throw CocoaError(.userCancelled)
        }
        let readyEditors = editors.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
        guard readyEditors.count == 1, let editor = readyEditors.first,
              ProcessInfo.processInfo.systemUptime <= deadline else {
            XCTFail("Exactly one real editor must remain ready within the startup budget")
            throw CocoaError(.userCancelled)
        }
        guard let currentSource = editor.value as? String else {
            XCTFail("The actual editor must expose its source before fixture preparation")
            throw CocoaError(.userCancelled)
        }
        // A previous test may leave another document open. Never assume that
        // its contents are this fixture: clear through the real confirmation,
        // then type and verify this test's own source through the real editor.
        if !currentSource.isEmpty {
            let clearQuery = app.buttons.matching(identifier: "clearEditorButton")
            guard wait(2, { self.visible(clearQuery) != nil }), let clear = visible(clearQuery) else {
                XCTFail("The real Clear action must be available before entering a synthetic fixture")
                throw CocoaError(.userCancelled)
            }
            clear.tap()
            let resetDeadline = ProcessInfo.processInfo.systemUptime + 5
            let confirmation = app.alerts["Clear Document?"].buttons["Clear Document"]
            guard wait(max(0, resetDeadline - ProcessInfo.processInfo.systemUptime), {
                confirmation.exists && confirmation.isHittable
            }), ProcessInfo.processInfo.systemUptime < resetDeadline,
                  confirmation.exists, confirmation.isHittable else {
                XCTFail("The real Clear confirmation must appear within the shared reset budget")
                throw CocoaError(.userCancelled)
            }
            confirmation.tap()
            let remaining = resetDeadline - ProcessInfo.processInfo.systemUptime
            guard remaining > 0, wait(remaining, {
                guard editor.exists, editor.isHittable, let value = editor.value as? String else { return false }
                return value.isEmpty
            }), ProcessInfo.processInfo.systemUptime <= resetDeadline else {
                XCTFail("Clear confirmation must leave an empty source within the same five-second budget")
                throw CocoaError(.userCancelled)
            }
        }
        guard let emptySource = editor.value as? String, emptySource.isEmpty else {
            XCTFail("Fixture typing must start from the actual empty editor")
            throw CocoaError(.userCancelled)
        }
        editor.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
        guard app.keyboards.firstMatch.waitForExistence(timeout: 5) else {
            XCTFail("A real keyboard is required to type the synthetic source")
            throw CocoaError(.userCancelled)
        }
        editor.typeText(fixture)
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
        app.launch()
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
        let previewQuery = app.segmentedControls.buttons.matching(identifier: "Preview")
        guard let preview = visible(previewQuery) else {
            XCTFail("The real Preview control must be available before inspecting a variable reference")
            throw CocoaError(.userCancelled)
        }
        preview.tap()
        XCTAssertTrue(wait { self.visible(collection) != nil })
        let reference = try button("nativeVariableReference")
        XCTAssertEqual(reference.label, "settings (age)")
        reference.tap()
        try button("nativeVariableJump").tap()
        XCTAssertTrue(wait { self.visible(collection) != nil && !self.app.buttons["nativeVariableJump"].exists })
        let codeQuery = app.segmentedControls.buttons.matching(identifier: "Code")
        guard let code = visible(codeQuery) else {
            XCTFail("The real Code control must remain available after read-only reference navigation")
            throw CocoaError(.userCancelled)
        }
        code.tap()
        expectSource(editor, fixture.replacingOccurrences(of: "\"first\"", with: "\"changed\""))
    }
}
