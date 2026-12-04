import XCTest

/// Opt-in palette acceptance. Prepared-document cases are strictly read-only.
/// Insertion requires creating a new empty document through DocumentGroup.
/// Never inserts into, clears or rewrites the shared complex-source fixture.
final class NativeActionPaletteSearchUITests: XCTestCase {
    private let fixture = "let settings = {\"age\": 25, \"values\": [\"first\", \"second\"]}\nshow(settings[\"age\"])\n"
    private var app: XCUIApplication!

    private func wait(_ seconds: TimeInterval = 8, _ condition: @escaping () -> Bool) -> Bool {
        XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in condition() },
                                                     object: nil)], timeout: seconds) == .completed
    }

    private func visible(_ query: XCUIElementQuery) -> XCUIElement? {
        let rows = query.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
        guard let first = rows.first,
              rows.allSatisfy({ $0.frame == first.frame && $0.label == first.label }) else { return nil }
        return rows.last
    }

    private func button(_ identifier: String) throws -> XCUIElement {
        let query = app.buttons.matching(identifier: identifier)
        XCTAssertTrue(wait { self.visible(query) != nil }, "One visible button is required: \(identifier)")
        return try XCTUnwrap(visible(query))
    }

    private func sourceMatches(_ editor: XCUIElement) -> Bool {
        guard let value = editor.value as? String else { return false }
        return value.utf8.elementsEqual(fixture.utf8)
    }

    private func attach(_ name: String) {
        for attachment in [XCTAttachment(screenshot: app.screenshot()), XCTAttachment(string: app.debugDescription)] {
            attachment.name = name
            attachment.lifetime = .keepAlways
            add(attachment)
        }
    }

    private func preparedEditor() throws -> XCUIElement {
        continueAfterFailure = false
        app = XCUIApplication()
        app.activate()
        let query = app.textViews.matching(identifier: "cherriCodeEditor")
        XCTAssertTrue(wait { self.visible(query) != nil })
        let editor = try XCTUnwrap(visible(query))
        XCTAssertTrue(sourceMatches(editor), "Only the exact original synthetic fixture may be inspected")
        return editor
    }

    func testPreparedIdentifierSearchKeepsFocusAndSource() throws {
        let editor = try preparedEditor()
        try button("actionsButton").tap()
        let counters = app.staticTexts.matching(identifier: "actionPaletteCompilerCount")
        XCTAssertTrue(wait { self.visible(counters) != nil })
        let counter = try XCTUnwrap(visible(counters))
        // This opt-in fixture is pinned to the retained 06bc compiler catalog.
        // An integration with another catalog must provide its own expectation.
        XCTAssertEqual(counter.label, "Compiler catalog: 505 of 505 actions")
        let searches = app.searchFields
        XCTAssertTrue(wait { self.visible(searches) != nil })
        let search = try XCTUnwrap(visible(searches))
        search.tap()
        search.typeText("is.workflow.actions.")
        XCTAssertTrue(wait { search.value as? String == "is.workflow.actions." })
        // No second tap: this fails if a result-list identity reset loses focus.
        search.typeText("showresult")
        let identifier = "is.workflow.actions.showresult"
        XCTAssertTrue(wait { search.value as? String == identifier })
        XCTAssertTrue(wait { counter.label == "Compiler catalog: 1 of 505 actions" })
        let show = try button("paletteAction_show")
        XCTAssertTrue(show.isEnabled)
        XCTAssertEqual(app.webViews.count, 0)
        attach("Native palette identifier match with retained search focus")

        search.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: identifier.utf16.count))
        search.typeText("noPaletteResult67096aab")
        XCTAssertTrue(wait { search.value as? String == "noPaletteResult67096aab" })
        let noResults = app.descendants(matching: .any).matching(identifier: "actionPaletteNoResults")
        XCTAssertTrue(wait { self.visible(noResults) != nil })
        XCTAssertEqual(counter.label, "Compiler catalog: 0 of 505 actions")
        // Import stays part of the native list; the empty state is not an overlay.
        XCTAssertTrue(app.buttons["actionsProviderImportButton"].exists)
        let done = try button("actionPaletteDoneButton")
        XCTAssertEqual(done.label, "Done")
        attach("Native palette no-results controls")
        done.tap()
        XCTAssertTrue(app.buttons["actionPaletteDoneButton"].waitForNonExistence(timeout: 5))
        XCTAssertTrue(wait { self.sourceMatches(editor) })
        print("[CHERRI_ACTION_PALETTE_UI] identifierSearch=true focusRetained=true counts=505,1,0 noResults=true sourceUnchanged=true")
    }

    func testPreparedPaletteEscapePreservesSource() throws {
        let editor = try preparedEditor()
        try button("actionsButton").tap()
        let searches = app.searchFields
        XCTAssertTrue(wait { self.visible(searches) != nil })
        let search = try XCTUnwrap(visible(searches))
        search.tap()
        search.typeText("workflow")
        XCTAssertTrue(wait { search.value as? String == "workflow" })
        // Native iPad hardware-key routing, not a substitute Done button tap.
        search.typeKey(.escape, modifierFlags: [])
        XCTAssertTrue(app.buttons["actionPaletteDoneButton"].waitForNonExistence(timeout: 5))
        XCTAssertTrue(wait { self.sourceMatches(editor) })
        print("[CHERRI_ACTION_PALETTE_ESCAPE] nativeEscape=true sourceUnchanged=true")
    }

    func testNewDocumentPaletteTapAndReturnReplaceOnlyOwnPrefixes() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(en)"]
        app.launch()
        XCTAssertTrue(app.windows.firstMatch.waitForExistence(timeout: 8))
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        XCTAssertEqual(editors.count, 0,
                       "Start at the real document browser; never reuse or clear an existing document")
        XCTAssertTrue(CherriLocalDocumentBrowserStartup.prepare(
            app, deadline: ProcessInfo.processInfo.systemUptime + 15))
        XCTAssertEqual(editors.count, 0)
        let createControls = app.descendants(matching: .any).matching(
            NSPredicate(format: "identifier == %@ OR label == %@", "Create Document", "Create Document"))
        XCTAssertTrue(wait { self.visible(createControls) != nil })
        let create = try XCTUnwrap(visible(createControls))
        create.tap()
        XCTAssertTrue(wait { self.visible(editors) != nil })
        let editor = try XCTUnwrap(visible(editors))
        XCTAssertEqual(editor.value as? String, "",
                       "Only the newly created empty document authorizes synthetic typing")

        func exact(_ expected: String) -> Bool {
            guard let actual = editor.value as? String else { return false }
            return actual.utf8.elementsEqual(expected.utf8)
        }
        func search(_ query: String) throws -> XCUIElement {
            try button("actionsButton").tap()
            let fields = app.searchFields
            XCTAssertTrue(wait { self.visible(fields) != nil })
            let field = try XCTUnwrap(visible(fields))
            field.tap()
            field.typeText(query)
            XCTAssertTrue(wait { field.value as? String == query })
            return field
        }

        editor.tap()
        editor.typeText("sho")
        XCTAssertTrue(wait { exact("sho") })
        _ = try search("is.workflow.actions.showresult")
        try button("paletteAction_show").tap()
        XCTAssertTrue(app.buttons["actionPaletteDoneButton"].waitForNonExistence(timeout: 5))
        XCTAssertTrue(wait { exact("show(<#input#>)") }, "The original callback must replace only the captured sho prefix")
        attach("Identifier insertion into a newly created document")

        // This document was created above and has exactly this test's bytes.
        // Use the original, confirmed user action only on that owned document.
        XCTAssertTrue(exact("show(<#input#>)"))
        try button("clearEditorButton").tap()
        let confirmation = app.alerts["Clear Document?"].buttons["Clear Document"]
        XCTAssertTrue(confirmation.waitForExistence(timeout: 5) && confirmation.isHittable)
        confirmation.tap()
        XCTAssertTrue(wait { exact("") })
        editor.tap()
        editor.typeText("not")
        XCTAssertTrue(wait { exact("not") })
        let field = try search("is.workflow.actions.nothing")
        XCTAssertTrue(try button("paletteAction_nothing").isEnabled)
        field.typeText("\n")
        XCTAssertTrue(app.buttons["actionPaletteDoneButton"].waitForNonExistence(timeout: 5))
        XCTAssertTrue(wait { exact("nothing()") }, "Return must use the same current prefix replacement callback")
        XCTAssertEqual(app.webViews.count, 0)
        attach("Unique Return insertion into the same owned document")
        print("[CHERRI_ACTION_PALETTE_INSERTION] realDocumentCreation=true initiallyEmpty=true exactTapInsertion=true exactReturnInsertion=true sharedFixtureUsed=false")
    }
}
