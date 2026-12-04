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
        XCTAssertTrue(wait { self.unique(query) != nil }, "One actual visible button is required: \(identifier)")
        return try XCTUnwrap(unique(query))
    }

    private func openEditor() throws -> XCUIElement {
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
            guard wait(2, { self.unique(clearQuery) != nil }), let clear = unique(clearQuery) else {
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
        XCTAssertTrue(wait {
            self.app.textViews.matching(identifier: "cherriCodeEditor")
                .allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }.isEmpty
        })
        print("[CHERRI_DEFINITION_UI] navigationSourceUnchanged=true declarationSelectionProvenByNativeTyping=true documentClosedThroughNativeBrowser=true")
    }
}
