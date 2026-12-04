import Foundation
import XCTest

/// Ordinary palette acceptance prepares its own exact synthetic source through the real editor.
/// The insertion case closes any previous document without editing it, then creates a new empty document.
/// The external shared prepared fixture is neither imported nor required by this ordinary cohort.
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

    private func launchEnglish() {
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(en)", "-AppleLocale", "en_US",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')", "-Cherri.livePreview", "NO"]
        app.launch()
    }

    private func enterFixture() throws -> XCUIElement {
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

    private func newEmptyDocument() throws -> XCUIElement {
        app = XCUIApplication()
        launchEnglish()
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        XCTAssertTrue(app.windows.firstMatch.waitForExistence(timeout: 8))
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        guard CherriLocalDocumentBrowserStartup.prepare(app, deadline: deadline),
              ProcessInfo.processInfo.systemUptime < deadline else {
            attach("Palette new-document startup")
            XCTFail("The real editor or local document folder must be ready within the shared startup budget")
            throw CocoaError(.userCancelled)
        }
        // A previous ordinary case may leave its document open. Close it through
        // the real Back control without clearing or typing into that document.
        if visible(editors) != nil {
            let backs = app.navigationBars.buttons.matching(identifier: "BackButton")
            guard wait(min(5, max(0, deadline - ProcessInfo.processInfo.systemUptime)), {
                ProcessInfo.processInfo.systemUptime < deadline && self.visible(backs) != nil
            }), ProcessInfo.processInfo.systemUptime < deadline, let back = visible(backs) else {
                attach("Palette real document close control")
                XCTFail("One real Back button must close the previous document")
                throw CocoaError(.userCancelled)
            }
            back.tap()
            guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
                editors.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }.isEmpty
            }) else {
                XCTFail("The previous editor must leave before a new document is created")
                throw CocoaError(.userCancelled)
            }
        }
        XCTAssertEqual(editors.count, 0,
                       "Start at the real document browser; never reuse or clear an existing document")
        guard ProcessInfo.processInfo.systemUptime < deadline,
              CherriLocalDocumentBrowserStartup.prepare(app, deadline: deadline),
              ProcessInfo.processInfo.systemUptime < deadline else {
            attach("Palette new local document destination")
            XCTFail("The real local Cherri folder must remain within the same 28-second startup budget")
            throw CocoaError(.userCancelled)
        }
        XCTAssertEqual(editors.count, 0)
        let createControls = app.descendants(matching: .any).matching(
            NSPredicate(format: "identifier == %@ OR label == %@", "Create Document", "Create Document"))
        guard wait(min(8, max(0, deadline - ProcessInfo.processInfo.systemUptime)), {
            ProcessInfo.processInfo.systemUptime < deadline && self.visible(createControls) != nil
        }), ProcessInfo.processInfo.systemUptime < deadline, let create = visible(createControls) else {
            XCTFail("One real Create Document control must be ready within the shared startup budget")
            throw CocoaError(.userCancelled)
        }
        create.tap()
        guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
            ProcessInfo.processInfo.systemUptime < deadline &&
                editors.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }.count == 1
        }), ProcessInfo.processInfo.systemUptime < deadline else {
            attach("Palette newly created editor")
            XCTFail("One newly created editor must become ready within the shared startup budget")
            throw CocoaError(.userCancelled)
        }
        let editor = try XCTUnwrap(visible(editors))
        XCTAssertEqual(editor.value as? String, "",
                       "Only the newly created empty document authorizes synthetic typing")
        return editor
    }

    private func preparedEditor() throws -> XCUIElement {
        continueAfterFailure = false
        app = XCUIApplication()
        launchEnglish()
        _ = try enterFixture()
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
        // Preserve the original retained-catalog expectation. Final source binding
        // must authenticate the actual default catalog before this case is credited.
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
        let editor = try newEmptyDocument()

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
