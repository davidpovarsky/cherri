import XCTest

/// Included only by project-workspace-acceptance.yml, not the ordinary scheme.
/// Run on a dedicated simulator after the existing
/// prepare_native_source_ui_fixture.py opens its exact synthetic document.
/// These tests interact with the production document, toolbar, editor and
/// native cards. They neither clear nor replace an arbitrary user document.
final class NativeWorkspaceLayoutUITests: XCTestCase {
    private let fixture = "let settings = {\"age\": 25, \"values\": [\"first\", \"second\"]}\nshow(settings[\"age\"])\n"
    private var app: XCUIApplication!
    private var workspaceMenuLabel = ""

    private func wait(_ timeout: TimeInterval = 8, _ condition: @escaping () -> Bool) -> Bool {
        XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in condition() }, object: nil)],
                      timeout: timeout) == .completed
    }

    private func element(_ identifier: String) throws -> XCUIElement {
        var matches = app.descendants(matching: .any).matching(identifier: identifier)
        let toolbarControls = ["buildButton", "workspaceOptionsButton", "workspaceDisplayModeMenu"]
        if toolbarControls.contains(identifier),
           !matches.allElementsBoundByAccessibilityElement.contains(where: { $0.isHittable }) {
            let overflow = app.navigationBars.buttons["OverflowBarButtonItem"].firstMatch
            if overflow.exists && overflow.isHittable {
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
        let visibleExists = wait { matches.allElementsBoundByAccessibilityElement.contains { $0.isHittable } }
        if !visibleExists { attach("Missing production control \(identifier)") }
        XCTAssertTrue(visibleExists,
                      "The production control must be visible: \(identifier)")
        let visible = matches.allElementsBoundByAccessibilityElement.filter { $0.isHittable }
        let first = try XCTUnwrap(visible.first)
        XCTAssertTrue(visible.allSatisfy { $0.frame == first.frame && $0.label == first.label },
                      "Distinct controls must not share an accessibility identifier: \(identifier)")
        return try XCTUnwrap(visible.last)
    }

    private func select(_ mode: String) throws {
        try openModeMenu()
        try element("workspaceMode_\(mode)").tap()
    }

    private func openModeMenu() throws {
        let menu = try element("workspaceDisplayModeMenu")
        workspaceMenuLabel = menu.label
        menu.tap()
    }

    private func openPreparedDocument() throws -> XCUIElement {
        continueAfterFailure = false
        app = XCUIApplication()
        app.activate()
        // The fixture helper performs the normal operating-system document
        // handoff before this test. Do not inject app preferences or source.
        try select("code")
        let editor = try element("cherriCodeEditor")
        XCTAssertEqual(editor.value as? String, fixture,
                       "Only the exact prepared synthetic document may be used")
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
        let editor = try openPreparedDocument()
        let rightToLeft = workspaceMenuLabel == "תצוגת העורך"
        XCTAssertTrue(["Workspace View", "תצוגת העורך"].contains(workspaceMenuLabel))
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
        let workflow = app.buttons.matching(NSPredicate(format: "identifier == %@ OR label == %@",
            "nativeWorkflowSettings", "Workflow Settings")).firstMatch
        XCTAssertTrue(workflow.waitForExistence(timeout: 5) && workflow.isHittable)
        // The existing DisclosureGroup propagates its identifier to child
        // toggles. Identify the real control by type and visible label, and
        // tap only the header when closing so no setting can be changed.
        let workflowHeader = workflow.staticTexts["Workflow Settings"].firstMatch
        workflowHeader.tap()
        let shareSheet = app.switches["Show in Share Sheet"].firstMatch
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
        _ = try openPreparedDocument()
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
