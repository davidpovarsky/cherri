import XCTest

/// Ordinary-scheme adoption of the two externally authored layout cases.
/// Enter the exact synthetic document through the real local DocumentGroup and
/// keyboard. Hebrew additionally requires normal scene restoration of those
/// same bytes after a language relaunch; no preinstalled fixture or app hook.
final class NativeWorkspaceLayoutUITests: XCTestCase {
    private let fixture = "let settings = {\"age\": 25, \"values\": [\"first\", \"second\"]}\nshow(settings[\"age\"])\n"
    private var app: XCUIApplication!
    private var workspaceMenuLabel = ""

    private func wait(_ timeout: TimeInterval = 8, _ condition: @escaping () -> Bool) -> Bool {
        XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in condition() }, object: nil)],
                      timeout: timeout) == .completed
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

    private func element(_ identifier: String, deadline: TimeInterval? = nil) throws -> XCUIElement {
        func current() -> Bool { deadline.map { ProcessInfo.processInfo.systemUptime < $0 } ?? true }
        guard current() else { throw CocoaError(.userCancelled) }
        var matches = app.descendants(matching: .any).matching(identifier: identifier)
        let toolbarControls = ["buildButton", "workspaceOptionsButton", "workspaceDisplayModeMenu"]
        if toolbarControls.contains(identifier),
           !matches.allElementsBoundByAccessibilityElement.contains(where: { $0.isHittable }) {
            let overflow = app.navigationBars.buttons["OverflowBarButtonItem"].firstMatch
            if overflow.exists && overflow.isHittable && current() {
                overflow.tap()
                attach("Native toolbar overflow")
            }
        }
        // UIKit's native overflow preserves these visible action labels but
        // does not copy the original toolbar accessibility identifiers.
        if let title = ["buildButton": "Build", "workspaceOptionsButton": "Options"][identifier],
           !matches.allElementsBoundByAccessibilityElement.contains(where: { $0.isHittable }) {
            let menuActions = app.collectionViews.buttons.matching(NSPredicate(format: "label == %@", title))
            if menuActions.allElementsBoundByAccessibilityElement.contains(where: { $0.isHittable }) {
                matches = menuActions
            }
        }
        let remaining = deadline.map { max(0, $0 - ProcessInfo.processInfo.systemUptime) } ?? 8
        let visibleExists = wait(min(8, remaining)) {
            current() && matches.allElementsBoundByAccessibilityElement.contains { $0.isHittable }
        }
        if !visibleExists { attach("Missing production control \(identifier)") }
        XCTAssertTrue(visibleExists,
                      "The production control must be visible: \(identifier)")
        let visible = matches.allElementsBoundByAccessibilityElement.filter { $0.isHittable }
        let first = try XCTUnwrap(visible.first)
        XCTAssertTrue(visible.allSatisfy { $0.frame == first.frame && $0.label == first.label },
                      "Distinct controls must not share an accessibility identifier: \(identifier)")
        guard current() else { throw CocoaError(.userCancelled) }
        return try XCTUnwrap(visible.last)
    }

    private func select(_ mode: String, deadline: TimeInterval? = nil) throws {
        try openModeMenu(deadline: deadline)
        try element("workspaceMode_\(mode)", deadline: deadline).tap()
    }

    private func openModeMenu(deadline: TimeInterval? = nil) throws {
        let menu = try element("workspaceDisplayModeMenu", deadline: deadline)
        workspaceMenuLabel = menu.label
        menu.tap()
    }

    private func launch(_ language: String) throws {
        try CherriNativeUICell.applyAppearance()
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(\(language))",
                               "-AppleLocale", language == "he" ? "he_IL" : "en_US",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')", "-Cherri.livePreview", "NO"]
        app.launch()
    }

    private func openPreparedDocument(language: String = "en") throws -> XCUIElement {
        continueAfterFailure = false
        app = XCUIApplication()
        try launch("en")
        let entered = try enterFixture()
        XCTAssertTrue(wait(12) { (entered.value as? String)?.utf16.elementsEqual(self.fixture.utf16) == true },
                      "The real keyboard must publish the exact synthetic fixture before layout checks")
        if language == "he" {
            // Use normal document scene restoration, never guessed Hebrew
            // browser labels or an injected file. Failure retains AX and pixels.
            app.terminate()
            try launch("he")
            let deadline = ProcessInfo.processInfo.systemUptime + 28
            let menus = app.descendants(matching: .any).matching(identifier: "workspaceDisplayModeMenu")
            guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
                ProcessInfo.processInfo.systemUptime < deadline && self.visible(menus) != nil
            }) else {
                attach("Hebrew document scene did not restore")
                XCTFail("The same real document scene must restore within the explicit 28-second language-relaunch budget")
                throw CocoaError(.userCancelled)
            }
            try select("code", deadline: deadline)
            let editors = app.textViews.matching(identifier: "cherriCodeEditor")
            guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
                guard ProcessInfo.processInfo.systemUptime < deadline,
                      let editor = self.visible(editors), let value = editor.value as? String else { return false }
                return value.utf16.elementsEqual(self.fixture.utf16)
            }), ProcessInfo.processInfo.systemUptime < deadline else {
                attach("Hebrew restored source mismatch")
                XCTFail("Hebrew restoration must retain the exact original document bytes")
                throw CocoaError(.userCancelled)
            }
        } else {
            try select("code")
        }
        let editor = try element("cherriCodeEditor")
        XCTAssertEqual(editor.value as? String, fixture,
                       "Only the exact prepared synthetic document may be used")
        XCTAssertEqual(Array(try XCTUnwrap(editor.value as? String).utf8), Array(fixture.utf8))
        return editor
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

    private func attach(_ name: String) {
        let screenshot = XCTAttachment(screenshot: app.screenshot())
        screenshot.name = name
        screenshot.lifetime = .keepAlways
        add(screenshot)
        let tree = XCTAttachment(string: app.debugDescription)
        tree.name = name + " accessibility"
        tree.lifetime = .keepAlways
        add(tree)
    }

    func testPreparedDocumentModesResizeAndPreserveSource() throws {
        let requestedLanguage = try CherriNativeUICell.language()
        let editor = try openPreparedDocument(language: requestedLanguage)
        let rightToLeft = workspaceMenuLabel == "תצוגת העורך"
        XCTAssertTrue(["Workspace View", "תצוגת העורך"].contains(workspaceMenuLabel))
        if CherriNativeUICell.hasLanguageOverride {
            XCTAssertEqual(workspaceMenuLabel, requestedLanguage == "he" ? "תצוגת העורך" : "Workspace View")
        }
        let build = try element("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        XCTAssertTrue(app.staticTexts["compiledStatusText"].waitForExistence(timeout: 15))
        let compiledStatus = app.staticTexts["compiledStatusText"].label

        try select("both")
        let divider = try element("workspacePanelDivider")
        let preview = try element("nativeShortcutPreview")
        XCTAssertEqual(editor.value as? String, fixture)
        XCTAssertEqual(divider.label, rightToLeft ? "גודל חלונית הקוד" : "Code Panel Size")
        XCTAssertEqual(app.webViews.count, 0, "Both panes must use the original native editor and native cards")

        // A native ScrollView can expose its scroll-content origin above the
        // safe area. The visible divider's long axis identifies the actual
        // arrangement without assuming equal accessibility frame origins.
        let horizontal = divider.frame.height > divider.frame.width
        if horizontal {
            if rightToLeft {
                XCTAssertGreaterThan(editor.frame.midX, preview.frame.midX)
            } else {
                XCTAssertLessThan(editor.frame.midX, preview.frame.midX)
            }
        } else {
            XCTAssertLessThan(editor.frame.midY, preview.frame.midY)
        }
        let oldExtent = horizontal ? editor.frame.width : editor.frame.height
        let start = divider.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
        let end = start.withOffset(CGVector(dx: horizontal ? (rightToLeft ? -60 : 60) : 0,
                                           dy: horizontal ? 0 : 60))
        start.press(forDuration: 0.15, thenDragTo: end)
        attach("Native split immediately after drag")
        XCTAssertTrue(wait {
            (horizontal ? editor.frame.width : editor.frame.height) > oldExtent + 8
        }, "Dragging the real divider must enlarge the code pane in the correct direction")
        XCTAssertEqual(editor.value as? String, fixture)
        attach(rightToLeft ? "Hebrew native split after drag" : "Native split after drag")

        try openModeMenu()
        try element("workspaceEqualSplit").tap()
        XCTAssertTrue(wait { (divider.value as? String) == "50%" }, "Equal Split must reset the accessible value")
        let previousDividerPoint = CGPoint(x: divider.frame.midX, y: divider.frame.midY)
        try select("preview")
        _ = try element("nativeShortcutPreview")
        attach("Visual mode hides the original editor")
        // XCTest retains identifiers for some visually hidden SwiftUI/UIKit
        // descendants. Prove input routing with real events rather than
        // treating presence in its inspection tree as VoiceOver eligibility.
        XCTAssertFalse(app.keyboards.firstMatch.exists)
        // Use the retained editor's lower trailing margin, away from the
        // preview's own editable fields in this exact synthetic fixture.
        editor.coordinate(withNormalizedOffset: CGVector(dx: 0.95, dy: 0.95)).tap()
        XCTAssertTrue(wait { !self.app.keyboards.firstMatch.exists },
                      "Tapping the retained editor's region in Visual must not focus its keyboard")
        let inactiveDividerPoint = app.coordinate(withNormalizedOffset: .zero)
            .withOffset(CGVector(dx: previousDividerPoint.x, dy: previousDividerPoint.y))
        inactiveDividerPoint.press(forDuration: 0.15, thenDragTo: inactiveDividerPoint.withOffset(
            CGVector(dx: horizontal ? -60 : 0, dy: horizontal ? 0 : 60)))
        XCTAssertFalse(app.keyboards.firstMatch.exists)
        let workflowTitle = rightToLeft ? "הגדרות הקיצור" : "Workflow Settings"
        let shareSheetTitle = rightToLeft ? "הצגה בגיליון השיתוף" : "Show in Share Sheet"
        let workflow = app.buttons.matching(NSPredicate(format: "identifier == %@ OR label == %@",
            "nativeWorkflowSettings", workflowTitle)).firstMatch
        XCTAssertTrue(workflow.waitForExistence(timeout: 5) && workflow.isHittable)
        // The existing DisclosureGroup propagates its identifier to child
        // toggles. Identify the real control by type and visible label, and
        // tap only the header when closing so no setting can be changed.
        let workflowHeader = workflow.staticTexts[workflowTitle].firstMatch
        workflowHeader.tap()
        let shareSheet = app.switches[shareSheetTitle].firstMatch
        XCTAssertTrue(shareSheet.waitForExistence(timeout: 5) && shareSheet.isHittable,
                      "The visible native preview must respond to its disclosure header")
        workflowHeader.tap()
        XCTAssertTrue(wait { !shareSheet.exists })
        XCTAssertEqual(app.staticTexts["compiledStatusText"].label, compiledStatus)
        try select("code")
        XCTAssertTrue(wait { editor.isHittable })
        XCTAssertEqual(editor.value as? String, fixture)
        editor.coordinate(withNormalizedOffset: CGVector(dx: 0.95, dy: 0.95)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5),
                      "The original editor must receive input after returning to Code")
        XCTAssertEqual(app.staticTexts["compiledStatusText"].label, compiledStatus)
        try select("both")
        _ = try element("workspacePanelDivider")
        XCTAssertEqual(divider.value as? String, "50%", "A drag while the divider is hidden must not resize the panes")
        XCTAssertEqual(editor.value as? String, fixture)
        XCTAssertEqual(app.staticTexts["compiledStatusText"].label, compiledStatus)
        attach("Native modes preserve document and compilation")
    }

    func testPreparedHebrewWorkspaceLocalizesModeAndResizeControls() throws {
        _ = try openPreparedDocument(language: "he")
        let menu = try element("workspaceDisplayModeMenu")
        XCTAssertEqual(menu.label, "תצוגת העורך", "Run this case on the dedicated Hebrew-language simulator")
        menu.tap()
        XCTAssertEqual(try element("workspaceMode_code").label, "קוד")
        XCTAssertEqual(try element("workspaceMode_preview").label, "חזותי")
        XCTAssertEqual(try element("workspaceMode_both").label, "שניהם")
        try element("workspaceMode_both").tap()
        XCTAssertEqual(try element("workspacePanelDivider").label, "גודל חלונית הקוד")
        menu.tap()
        XCTAssertEqual(try element("workspaceEqualSplit").label, "חלוקה שווה")
        try element("workspaceEqualSplit").tap()
        attach("Hebrew accessible workspace controls")
    }
}
