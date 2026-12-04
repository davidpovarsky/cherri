import Foundation
import XCTest

/// Opt-in acceptance on the existing synthetic local document. The original
/// fixture helper performs the OS document handoff before activation. No source,
/// app-state injection, hidden edit control, or reconstructed preview is used.
final class NativeRichVariableLocalizationUITests: XCTestCase {
    private let fixture = "let settings = {\"age\": 25, \"values\": [\"first\", \"second\"]}\nshow(settings[\"age\"])\n"
    private var app: XCUIApplication!
    private var capturedFailure = false

    override func record(_ issue: XCTIssue) {
        if !capturedFailure, let app, app.state == .runningForeground {
            capturedFailure = true
            let hierarchy = XCTAttachment(string: app.debugDescription)
            hierarchy.name = "Rich variable failure hierarchy"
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
        let found = query.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
        guard let first = found.first,
              found.allSatisfy({ $0.frame == first.frame && $0.label == first.label }) else { return nil }
        return found.last
    }

    private func button(_ identifier: String) throws -> XCUIElement {
        let query = app.buttons.matching(identifier: identifier)
        XCTAssertTrue(wait { self.visible(query) != nil }, "One visible native control is required: \(identifier)")
        return try XCTUnwrap(visible(query))
    }

    private func referenceButton() throws -> XCUIElement {
        // The baseline's enclosing parameter row forwards its identifier to
        // this Button. Its exact native label is confirmed by the prepared
        // fixture and actual AX capture; never infer or edit a source mapping.
        let query = app.buttons.matching(NSPredicate(format: "label == %@", "settings (age)"))
        XCTAssertTrue(wait { self.visible(query) != nil })
        return try XCTUnwrap(visible(query))
    }

    private func attach(_ title: String) {
        let screenshot = XCTAttachment(screenshot: app.screenshot())
        screenshot.name = title
        screenshot.lifetime = .keepAlways
        add(screenshot)
    }

    func testPreparedHebrewVariablePopoverPreservesSourceAndReference() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.activate()
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        XCTAssertTrue(wait { self.visible(editors) != nil })
        let editor = try XCTUnwrap(visible(editors))
        XCTAssertEqual(Array(try XCTUnwrap(editor.value as? String).utf8), Array(fixture.utf8),
                       "The exact existing synthetic fixture is required before inspection")
        let build = try button("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        let status = app.staticTexts["compiledStatusText"]
        XCTAssertTrue(status.waitForExistence(timeout: 15))
        let compiledStatus = status.label
        let reference = try referenceButton()
        XCTAssertEqual(reference.label, "settings (age)")
        XCTAssertEqual(reference.value as? String, "סוג: ActionOutput")
        reference.tap()
        XCTAssertTrue(app.staticTexts["משתנה"].waitForExistence(timeout: 5))
        XCTAssertEqual(try button("nativeVariableJump").label, "הצגת הפעולה שיצרה את הערך")
        // The unchanged production source-range guard does not offer an edit
        // closure for this fixture's reference. Do not require or expose an
        // edit without a proven argument range. Its localized title is covered
        // by the actual-bundle unit test, not claimed as this UI path's proof.
        XCTAssertFalse(app.buttons["nativeVariableEditSource"].exists)
        XCTAssertEqual(try button("nativeVariableDone").label, "סיום")
        try button("פרטי ההפניה").tap()
        let uuid = app.staticTexts["nativeVariableUUID"]
        XCTAssertTrue(uuid.waitForExistence(timeout: 5))
        XCTAssertNotNil(UUID(uuidString: uuid.label), "The native reference identifier must remain a UUID, without injected bidi marks")
        let originalUUID = uuid.label
        XCTAssertTrue(uuid.isHittable)
        XCTAssertEqual(app.webViews.count, 0)
        attach("Hebrew native variable details and exact reference")
        try button("nativeVariableDone").tap()
        XCTAssertTrue(app.buttons["nativeVariableDone"].waitForNonExistence(timeout: 5))
        XCTAssertEqual(Array(try XCTUnwrap(editor.value as? String).utf8), Array(fixture.utf8))

        try referenceButton().tap()
        try button("פרטי ההפניה").tap()
        XCTAssertEqual(app.staticTexts["nativeVariableUUID"].label, originalUUID)
        try button("nativeVariableJump").tap()
        XCTAssertTrue(app.buttons["nativeVariableJump"].waitForNonExistence(timeout: 5))
        XCTAssertEqual(Array(try XCTUnwrap(editor.value as? String).utf8), Array(fixture.utf8))
        XCTAssertEqual(status.label, compiledStatus)
        attach("Read-only native producer navigation preserved source")
        print("[CHERRI_RICH_VARIABLE_UI] localizedHebrew=true exactSourcePreserved=true referencePreserved=true nativeProducerJump=true")
    }
}
