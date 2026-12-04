import XCTest

/// Opt-in product acceptance using the existing prepared synthetic document.
/// No settings, authored source or compiler preferences are changed by a test.
final class NativePreviewControlLocalizationUITests: XCTestCase {
    private let fixture = "let settings = {\"age\": 25, \"values\": [\"first\", \"second\"]}\nshow(settings[\"age\"])\n"
    private var app: XCUIApplication!

    private func wait(_ seconds: TimeInterval = 8, _ condition: @escaping () -> Bool) -> Bool {
        XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in condition() },
                                                     object: nil)], timeout: seconds) == .completed
    }

    private func element(_ identifier: String) throws -> XCUIElement {
        var query = app.descendants(matching: .any).matching(identifier: identifier)
        if ["buildButton", "workspaceDisplayModeMenu"].contains(identifier),
           !query.allElementsBoundByAccessibilityElement.contains(where: { $0.isHittable }) {
            let overflow = app.navigationBars.buttons["OverflowBarButtonItem"].firstMatch
            if overflow.exists && overflow.isHittable { overflow.tap() }
        }
        if identifier == "buildButton",
           !query.allElementsBoundByAccessibilityElement.contains(where: { $0.isHittable }) {
            query = app.collectionViews.buttons.matching(NSPredicate(format: "label == %@", "Build"))
        }
        XCTAssertTrue(wait { query.allElementsBoundByAccessibilityElement.contains { $0.isHittable } },
                      "Missing production control: \(identifier)")
        let matches = query.allElementsBoundByAccessibilityElement.filter { $0.isHittable }
        let first = try XCTUnwrap(matches.first)
        XCTAssertTrue(matches.allSatisfy { $0.frame == first.frame && $0.label == first.label },
                      "Only equivalent accessibility wrappers may share an identifier")
        return try XCTUnwrap(matches.last)
    }

    private func select(_ mode: String) throws {
        try element("workspaceDisplayModeMenu").tap()
        try element("workspaceMode_\(mode)").tap()
    }

    private func attach(_ name: String) {
        for attachment in [XCTAttachment(screenshot: app.screenshot()), XCTAttachment(string: app.debugDescription)] {
            attachment.name = name
            attachment.lifetime = .keepAlways
            add(attachment)
        }
    }

    private func checkPreview(hebrew: Bool) throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.activate()
        try select("code")
        let editor = try element("cherriCodeEditor")
        let original = try XCTUnwrap(editor.value as? String)
        XCTAssertTrue(original.utf8.elementsEqual(fixture.utf8),
                      "Only the exact prepared synthetic document may be used")
        let build = try element("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        let status = app.staticTexts["compiledStatusText"]
        XCTAssertTrue(status.waitForExistence(timeout: 15))
        let compiledStatus = status.label
        try select("preview")
        _ = try element("nativeShortcutPreview")

        let workflowTitle = hebrew ? "הגדרות הקיצור" : "Workflow Settings"
        let heading = app.staticTexts[workflowTitle].firstMatch
        XCTAssertTrue(heading.waitForExistence(timeout: 5) && heading.isHittable)
        heading.tap()
        let labels = hebrew
            ? ["הצגה בגיליון השיתוף", "הצגה בחיפוש", "הצמדה לשורת התפריטים", "קבלת תוכן מהמסך",
               "שימוש כפעולה מהירה", "Finder", "שירותים", "קבלת קלט מהחיפוש", "הצגה ב-Apple Watch"]
            : ["Show in Share Sheet", "Show in Search", "Pin in Menu Bar", "Receive On-Screen Content",
               "Use as Quick Action", "Finder", "Services", "Receive Search Input", "Show on Apple Watch"]
        for label in labels {
            XCTAssertTrue(app.switches[label].firstMatch.waitForExistence(timeout: 5),
                          "The real workflow toggle must expose its localized label: \(label)")
        }
        XCTAssertTrue(app.switches[labels[0]].firstMatch.isHittable)
        attach(hebrew ? "Hebrew workflow controls" : "Original English workflow controls")
        // The disclosure's identifier is inherited by its children. Tap its
        // actual header, never the expanded parent's center or a setting.
        heading.tap()
        XCTAssertTrue(wait { !self.app.switches[labels[0]].firstMatch.exists })

        XCTAssertEqual(try element("nativeSourceParameters").label,
                       hebrew ? "פרמטרי הסקריפט" : "Script Parameters")
        XCTAssertEqual(try element("nativeSourceAction_0").label,
                       hebrew ? "עריכת פרמטרי הסקריפט" : "Edit script parameters")
        XCTAssertEqual(try element("nativeSourceCollection_0").label,
                       hebrew ? "עריכת settings" : "Edit settings")
        let parameter = app.otherElements["nativeStructuredParameter_1_Text"].firstMatch
        XCTAssertTrue(parameter.waitForExistence(timeout: 5), "The parameter must retain its own accessibility container")
        let reference = parameter.buttons["nativeVariableReference"].firstMatch
        XCTAssertTrue(reference.exists && reference.isHittable,
                      "The independent native variable button must retain its own identifier")
        XCTAssertEqual(reference.label, "settings (age)", "The authored variable and property stay exact")
        attach("Distinct parameter container and native variable button")
        reference.tap()
        let producingAction = app.buttons["nativeVariableJump"].firstMatch
        XCTAssertTrue(producingAction.waitForExistence(timeout: 5) && producingAction.isHittable,
                      "The contained button must open the actual native variable popover")
        let done = app.buttons.matching(NSPredicate(format: "label == %@ OR label == %@", "Done", "סיום")).firstMatch
        XCTAssertTrue(done.exists && done.isHittable)
        done.tap()
        XCTAssertTrue(wait { !producingAction.exists })
        XCTAssertEqual(app.webViews.count, 0)
        XCTAssertEqual(status.label, compiledStatus)
        attach(hebrew ? "Hebrew source controls preserve authored label" : "English source controls retain original labels")
        try select("code")
        XCTAssertTrue(wait { editor.isHittable })
        let preserved = try XCTUnwrap(editor.value as? String)
        XCTAssertTrue(preserved.utf8.elementsEqual(fixture.utf8))
        XCTAssertEqual(status.label, compiledStatus)
    }

    func testPreparedHebrewNativePreviewControlsPreserveSource() throws {
        try checkPreview(hebrew: true)
    }

    func testPreparedEnglishNativePreviewControlsPreserveSource() throws {
        try checkPreview(hebrew: false)
    }
}
