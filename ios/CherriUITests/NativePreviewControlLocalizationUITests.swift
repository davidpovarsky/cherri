import XCTest

/// Ordinary preview acceptance prepares this exact fixture through the real
/// document browser and keyboard. The original checks leave its source,
/// workflow settings and compilation state unchanged.
final class NativePreviewControlLocalizationUITests: XCTestCase {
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

    private func element(_ identifier: String, deadline: TimeInterval? = nil) throws -> XCUIElement {
        let end = min(deadline ?? .infinity, ProcessInfo.processInfo.systemUptime + 8)
        let toolbarTitles = ["buildButton": "Build", "workspaceOptionsButton": "Options",
                             "workspaceDisplayModeMenu": language == "he" ? "תצוגת העורך" : "Workspace View"]
        func current() -> XCUIElement? {
            if let value = visible(app.descendants(matching: .any).matching(identifier: identifier)) { return value }
            // UIKit's real overflow keeps the action label but can omit the
            // SwiftUI toolbar identifier. Limit this fallback to these actions.
            guard let title = toolbarTitles[identifier] else { return nil }
            return visible(app.collectionViews.buttons.matching(NSPredicate(format: "label == %@", title)))
        }
        func overflow() -> XCUIElement? {
            visible(app.navigationBars.buttons.matching(identifier: "OverflowBarButtonItem"))
                ?? visible(app.navigationBars.buttons.matching(NSPredicate(format: "label == %@", "More")))
        }
        if toolbarTitles[identifier] != nil, current() == nil {
            let available = wait(max(0, end - ProcessInfo.processInfo.systemUptime)) {
                ProcessInfo.processInfo.systemUptime < end && (current() != nil || overflow() != nil)
            }
            guard available, ProcessInfo.processInfo.systemUptime < end else {
                XCTFail("Missing unique visible production toolbar action: \(identifier)")
                throw CocoaError(.userCancelled)
            }
            if current() == nil { try XCTUnwrap(overflow()).tap() }
        }
        XCTAssertTrue(wait(max(0, end - ProcessInfo.processInfo.systemUptime)) {
            ProcessInfo.processInfo.systemUptime < end && current() != nil
        }, "Missing unique visible button: \(identifier)")
        guard ProcessInfo.processInfo.systemUptime < end else { throw CocoaError(.userCancelled) }
        return try XCTUnwrap(current())
    }

    private func select(_ mode: String, deadline: TimeInterval? = nil) throws {
        guard mode == "code" || mode == "preview" else { throw CocoaError(.userCancelled) }
        let end = min(deadline ?? .infinity, ProcessInfo.processInfo.systemUptime + 8)
        let titles = mode == "code" ? ["Code", "קוד"] : ["Preview", "תצוגה מקדימה"]
        let segments = app.segmentedControls.buttons.matching(NSPredicate(
            format: "identifier IN %@ OR label IN %@", titles as NSArray, titles as NSArray))
        if let segment = visible(segments), ProcessInfo.processInfo.systemUptime < end {
            segment.tap()
            return
        }
        try element("workspaceDisplayModeMenu", deadline: end).tap()
        try element("workspaceMode_\(mode)", deadline: end).tap()
    }

    private func attach(_ name: String) {
        for attachment in [XCTAttachment(screenshot: app.screenshot()), XCTAttachment(string: app.debugDescription)] {
            attachment.name = name
            attachment.lifetime = .keepAlways
            add(attachment)
        }
    }

    private var language = "en"

    private func launch(_ language: String) {
        self.language = language
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(\(language))",
                               "-AppleLocale", language == "he" ? "he_IL" : "en_US",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')", "-Cherri.livePreview", "NO"]
        app.launch()
    }

    private func prepareRealDocument(hebrew: Bool) throws {
        launch("en")
        let editor = try enterFixture()
        XCTAssertTrue(wait(12) { self.exactSource(editor) },
                      "The real keyboard must publish the exact synthetic fixture before language restoration")
        guard hebrew else { return }
        app.terminate()
        launch("he")
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
            ProcessInfo.processInfo.systemUptime < deadline &&
                self.app.state == .runningForeground && self.visible(editors) != nil
        }), ProcessInfo.processInfo.systemUptime < deadline else {
            attach("Hebrew document scene did not restore")
            XCTFail("The same real document must restore within the explicit 28-second language-relaunch budget")
            throw CocoaError(.userCancelled)
        }
        try select("code", deadline: deadline)
        guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
            guard ProcessInfo.processInfo.systemUptime < deadline,
                  let current = self.visible(editors), let value = current.value as? String else { return false }
            return value.utf16.elementsEqual(self.fixture.utf16) && value.utf8.elementsEqual(self.fixture.utf8)
        }), ProcessInfo.processInfo.systemUptime < deadline else {
            attach("Hebrew restored source mismatch")
            XCTFail("Hebrew scene restoration must preserve the exact original source")
            throw CocoaError(.userCancelled)
        }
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

    private func exactSource(_ editor: XCUIElement) -> Bool {
        guard let source = editor.value as? String else { return false }
        return source.utf8.elementsEqual(fixture.utf8)
    }

    private func checkPreview(hebrew: Bool) throws {
        continueAfterFailure = false
        app = XCUIApplication()
        try prepareRealDocument(hebrew: hebrew)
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
