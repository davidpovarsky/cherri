import XCTest

/// Opt-in palette acceptance. Prepared-document cases are strictly read-only.
/// Insertion requires creating a new empty document through DocumentGroup.
/// Never inserts into, clears or rewrites the shared complex-source fixture.
final class NativeActionPaletteSearchUITests: XCTestCase {
    private let fixture = "let settings = {\"age\": 25, \"values\": [\"first\", \"second\"]}\nshow(settings[\"age\"])\n"
    private var app: XCUIApplication!
    private var capturedFailure = false

    override func record(_ issue: XCTIssue) {
        if !capturedFailure, let app, app.state == .runningForeground {
            capturedFailure = true
            let hierarchy = XCTAttachment(string: app.debugDescription)
            hierarchy.name = "Native palette failure hierarchy"
            hierarchy.lifetime = .keepAlways
            add(hierarchy)
        }
        super.record(issue)
    }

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
        // A failed prior case can leave its known palette open. Close only
        // that native sheet, after checking the original source behind it;
        // the actual Escape assertion below never uses this cleanup path.
        let previousPalette = app.buttons.matching(identifier: "actionPaletteDoneButton")
        if previousPalette.firstMatch.exists {
            XCTAssertTrue(query.firstMatch.exists && sourceMatches(query.firstMatch),
                          "Prior modal cleanup must still belong to the exact shared fixture")
            try button("actionPaletteDoneButton").tap()
            XCTAssertTrue(previousPalette.firstMatch.waitForNonExistence(timeout: 5))
        }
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
        // ContentUnavailableView propagates its identifier to noninteractive
        // text/image children. Its visible title is not a tap target.
        let noResults = app.staticTexts.matching(identifier: "actionPaletteNoResults").matching(
            NSPredicate(format: "label CONTAINS %@", "noPaletteResult67096aab"))
        let list = app.collectionViews["actionPaletteList"]
        XCTAssertTrue(wait {
            guard noResults.count == 1, noResults.firstMatch.exists, list.exists else { return false }
            let frame = noResults.firstMatch.frame
            return frame.minX.isFinite && frame.minY.isFinite
                && frame.width.isFinite && frame.height.isFinite
                && frame.width > 0 && frame.height > 0
                && frame.intersects(list.frame) && frame.intersects(self.app.windows.firstMatch.frame)
        })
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

    // Selected only by the diagnostic manifest. These controls distinguish
    // general native key delivery from the separate Escape requirement; neither
    // substitutes for the unchanged Escape assertion or edits the document.
    func testPreparedSearchCommandAKeyRoutingDiagnostic() throws {
        let editor = try preparedEditor()
        try button("actionsButton").tap()
        let searches = app.searchFields
        XCTAssertTrue(wait { self.visible(searches) != nil })
        let search = try XCTUnwrap(visible(searches))
        search.tap()
        search.typeText("workflow")
        XCTAssertTrue(wait { search.value as? String == "workflow" })
        search.typeKey("a", modifierFlags: .command)
        search.typeText("abcd")
        XCTAssertTrue(wait { search.value as? String == "abcd" },
                      "The Command-A control must select the existing query before replacement")
        attach("Native palette Command-A diagnostic")
        try button("actionPaletteDoneButton").tap()
        XCTAssertTrue(app.buttons["actionPaletteDoneButton"].waitForNonExistence(timeout: 5))
        XCTAssertTrue(wait { self.sourceMatches(editor) })
        print("[CHERRI_PALETTE_KEY_DIAGNOSTIC] commandA=true exactQuery=abcd sourceUnchanged=true")
    }

    func testPreparedSearchArrowKeyRoutingDiagnostic() throws {
        let editor = try preparedEditor()
        try button("actionsButton").tap()
        let searches = app.searchFields
        XCTAssertTrue(wait { self.visible(searches) != nil })
        let search = try XCTUnwrap(visible(searches))
        search.tap()
        search.typeText("abcd")
        XCTAssertTrue(wait { search.value as? String == "abcd" })
        search.typeKey(.leftArrow, modifierFlags: [])
        search.typeText("X")
        XCTAssertTrue(wait { search.value as? String == "abcXd" },
                      "The Left Arrow control must move the insertion point exactly once")
        attach("Native palette Left Arrow diagnostic")
        try button("actionPaletteDoneButton").tap()
        XCTAssertTrue(app.buttons["actionPaletteDoneButton"].waitForNonExistence(timeout: 5))
        XCTAssertTrue(wait { self.sourceMatches(editor) })
        print("[CHERRI_PALETTE_KEY_DIAGNOSTIC] leftArrow=true exactQuery=abcXd sourceUnchanged=true")
    }

    func testNewDocumentPaletteTapAndReturnReplaceOnlyOwnPrefixes() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(en)", "-AppleLocale", "en_US",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')", "-Cherri.livePreview", "NO"]
        app.launch()
        XCTAssertTrue(app.windows.firstMatch.waitForExistence(timeout: 8))
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        // Reuse the observed UI04 document-browser route. Closing an existing
        // editor does not authorize typing into it; only the new empty editor
        // below does. The runner snapshots both app and Files local storage.
        if visible(editors) != nil {
            let back = app.navigationBars.buttons.matching(identifier: "BackButton")
            XCTAssertTrue(wait(5) { self.visible(back) != nil })
            try XCTUnwrap(visible(back)).tap()
            XCTAssertTrue(wait(5) { self.visible(editors) == nil })
        }
        let browse = app.buttons.matching(NSPredicate(format: "label == %@", "Browse")).firstMatch
        XCTAssertTrue(browse.waitForExistence(timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime)))
        XCTAssertTrue(browse.isHittable)
        browse.tap()
        let create = app.buttons.matching(identifier: "Create Document").firstMatch
        XCTAssertTrue(create.waitForExistence(timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime)))
        XCTAssertTrue(create.isHittable)
        XCTAssertNil(visible(editors), "Never reuse or clear an existing document")
        create.tap()
        XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) { self.visible(editors) != nil })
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
        let back = app.navigationBars.buttons.matching(identifier: "BackButton").firstMatch
        XCTAssertTrue(back.waitForExistence(timeout: 5))
        XCTAssertTrue(back.isHittable)
        back.tap()
        XCTAssertTrue(wait { self.visible(editors) == nil })
        print("[CHERRI_ACTION_PALETTE_INSERTION] realDocumentCreation=true initiallyEmpty=true exactTapInsertion=true exactReturnInsertion=true sharedFixtureUsed=false closedThroughNativeBrowser=true")
    }
}
