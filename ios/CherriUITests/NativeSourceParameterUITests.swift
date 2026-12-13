import XCTest

/// Explicit configuration for the existing UI cases, supplied to the test runner.
/// No override preserves each case's original language and device appearance.
enum CherriNativeUICell {
    static var hasLanguageOverride: Bool {
        ProcessInfo.processInfo.environment["CHERRI_UI_LANGUAGE"] != nil
    }

    static func language() throws -> String {
        guard let language = ProcessInfo.processInfo.environment["CHERRI_UI_LANGUAGE"] else { return "en" }
        guard language == "en" || language == "he" else {
            XCTFail("CHERRI_UI_LANGUAGE must be en or he")
            throw CocoaError(.coderInvalidValue)
        }
        return language
    }

    static func applyAppearance() throws {
        guard let appearance = ProcessInfo.processInfo.environment["CHERRI_UI_APPEARANCE"] else { return }
        let expected: XCUIDevice.Appearance
        switch appearance {
        case "light": expected = .light
        case "dark": expected = .dark
        default:
            XCTFail("CHERRI_UI_APPEARANCE must be light or dark")
            throw CocoaError(.coderInvalidValue)
        }
        XCUIDevice.shared.appearance = expected
        XCTAssertEqual(XCUIDevice.shared.appearance, expected,
                       "The actual test destination must have the requested appearance")
        guard XCUIDevice.shared.appearance == expected else { throw CocoaError(.coderInvalidValue) }
        print("[CHERRI_UI_CELL] requestedAppearance=\(appearance) deviceAppearanceVerified=true")
    }
}

/// Creates or opens a real local document, then enters this test's synthetic
/// source through the production editor and keyboard. No preinstalled fixture,
/// app-state injection, test-only edit hooks, or compiler calls are required.
final class NativeSourceParameterUITests: XCTestCase {
    private let fixture = "let settings = {\"age\": 25, \"values\": [\"first\", \"second\"]}\nshow(settings[\"age\"])\n"
    private var app: XCUIApplication!
    private var language = "en"
    private var requestedLanguage = "en"

    private func launchFixtureApp() throws {
        requestedLanguage = try CherriNativeUICell.language()
        try CherriNativeUICell.applyAppearance()
        language = "en"
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(en)",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')",
                               "-Cherri.livePreview", "NO"]
        app.launch()
    }

    private func label(_ value: String) -> String {
        guard language == "he" else { return value }
        // Translate chrome only, preserving every authored byte after the prefix.
        if value.hasPrefix("Value: ") { return "ערך: " + String(value.dropFirst("Value: ".count)) }
        if value.hasPrefix("Key: ") { return "מפתח: " + String(value.dropFirst("Key: ".count)) }
        return ["Dictionary": "מילון", "Expression": "ביטוי", "Close": "סגירה", "Done": "סיום",
                "Source Expression": "ביטוי בקוד המקור", "Remove item": "הסרת פריט",
                "Code": "קוד", "Preview": "תצוגה מקדימה",
                "Enter a single valid Cherri expression.": "יש להזין ביטוי תקין אחד בשפת Cherri."][value] ?? value
    }

    private func wait(_ seconds: TimeInterval = 8, _ predicate: @escaping () -> Bool) -> Bool {
        let deadline = ProcessInfo.processInfo.systemUptime + seconds
        if predicate() { return ProcessInfo.processInfo.systemUptime <= deadline }
        let e = XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in predicate() }, object: nil)
        return XCTWaiter.wait(for: [e], timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime)) == .completed
            && ProcessInfo.processInfo.systemUptime <= deadline
    }

    private func visible(_ query: XCUIElementQuery) -> XCUIElement? {
        let matches = query.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
        // The system document picker exposes a wrapper and a child for
        // the same segmented button. Coalesce only identical frames and
        // labels; distinct visible controls remain ambiguous.
        guard let first = matches.first else { return nil }
        if matches.count == 1 { return first }
        guard matches.allSatisfy({ $0.frame == first.frame && $0.label == first.label }) else { return nil }
        return matches.last
    }

    private func button(_ identifier: String, deadline: TimeInterval? = nil) throws -> XCUIElement {
        let end = min(deadline ?? .infinity, ProcessInfo.processInfo.systemUptime + 8)
        let toolbarTitles = ["buildButton": "Build", "workspaceOptionsButton": "Options",
                             "workspaceDisplayModeMenu": language == "he" ? "תצוגת העורך" : "Workspace View"]
        func current() -> XCUIElement? {
            if let value = visible(app.buttons.matching(identifier: label(identifier))) { return value }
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
                let hierarchy = XCTAttachment(string: app.debugDescription)
                hierarchy.name = "Missing toolbar action \(identifier)"
                hierarchy.lifetime = .keepAlways
                add(hierarchy)
                let screenshot = XCTAttachment(screenshot: app.screenshot())
                screenshot.name = "Missing toolbar action \(identifier) screenshot"
                screenshot.lifetime = .keepAlways
                add(screenshot)
                attachFullSourceObservation("Full editor source at missing toolbar action \(identifier)")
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

    private func attachFullSourceObservation(_ name: String) {
        // Failure-only evidence: hidden editors may still expose their value.
        // Read the complete value instead of debugDescription's truncated text.
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
            .allElementsBoundByAccessibilityElement.filter { $0.exists }
        let sources: [[String: Any]] = editors.map { element in
            let source = element.value as? String
            return ["identifier": element.identifier,
                    "source": source.map { $0 as Any } ?? NSNull(),
                    "utf16Length": source.map { $0.utf16.count as Any } ?? NSNull()]
        }
        let observation: [String: Any] = [
            "navigationBarIdentifiers": app.navigationBars.allElementsBoundByAccessibilityElement
                .filter { $0.exists }.map(\.identifier),
            "editors": sources,
            "documentURLObservation": "The app does not expose its file URL in AX; the host collector pairs the observed document identity with the real app container."
        ]
        if let data = try? JSONSerialization.data(withJSONObject: observation, options: [.sortedKeys, .prettyPrinted]),
           let text = String(data: data, encoding: .utf8) {
            let attachment = XCTAttachment(string: text)
            attachment.name = name
            attachment.lifetime = .keepAlways
            add(attachment)
        }
    }

    private func paneButton(_ mode: String, deadline outerDeadline: TimeInterval? = nil) throws -> XCUIElement {
        guard mode == "code" || mode == "preview" else { throw CocoaError(.userCancelled) }
        let deadline = min(outerDeadline ?? .infinity, ProcessInfo.processInfo.systemUptime + 8)
        let title = label(mode == "code" ? "Code" : "Preview")
        if let segment = visible(app.segmentedControls.buttons.matching(identifier: title)) {
            return segment
        }
        // Regular-width and Both mode expose the production mode menu instead
        // of a segmented picker. Both real taps share one original eight-second
        // control budget; source/edit/compilation assertions below stay intact.
        try button("workspaceDisplayModeMenu", deadline: deadline).tap()
        return try button("workspaceMode_\(mode)", deadline: deadline)
    }

    private func named(_ labels: [String]) -> XCUIElement? {
        let labels = labels.map { label($0) }
        let predicate = NSPredicate(format: "label IN %@ OR identifier IN %@", labels, labels)
        // Prefer actionable elements, not a nested text label for the same row.
        return visible(app.buttons.matching(predicate))
            ?? visible(app.cells.matching(predicate))
            ?? visible(app.otherElements.matching(predicate))
            ?? visible(app.staticTexts.matching(predicate))
    }

    private func openFixture() throws -> XCUIElement {
        try openFixture(source: fixture)
    }

    private func openFixture(source: String) throws -> XCUIElement {
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        let creation = app.buttons.matching(NSPredicate(
            format: "identifier == %@ OR label == %@", "Create Document", "Create Document"
        ))
        guard CherriLocalDocumentBrowserStartup.prepare(app, deadline: deadline) else {
            XCTFail("The real local Cherri document destination must be ready within the shared startup budget")
            throw CocoaError(.userCancelled)
        }
        // Keep the exact successful readiness observation; repeating these
        // remote AX queries consumes the same absolute startup deadline.
        var initialEditors: [XCUIElement] = []
        var initialCreation: [XCUIElement] = []
        let initialReady = wait(min(16, max(0, deadline - ProcessInfo.processInfo.systemUptime))) {
            guard ProcessInfo.processInfo.systemUptime < deadline,
                  self.app.state == .runningForeground else { return false }
            initialEditors = editors.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
            if initialEditors.count == 1 { return true }
            guard initialEditors.isEmpty else { return false }
            initialCreation = creation.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
            return initialCreation.count == 1
        }
        guard initialReady, ProcessInfo.processInfo.systemUptime < deadline else {
            let attachment = XCTAttachment(string: app.debugDescription)
            attachment.name = "Native source fixture startup"
            attachment.lifetime = .keepAlways
            add(attachment)
            XCTFail("One real editor or one real Create Document control is required")
            throw CocoaError(.userCancelled)
        }
        let current = initialEditors
        guard current.count <= 1 else {
            XCTFail("The production editor must be unambiguous")
            throw CocoaError(.userCancelled)
        }
        if current.isEmpty {
            let candidates = initialCreation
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
            // The readiness result has already failed its original deadline.
            // Retain the actual editor/AX state without retrying the predicate.
            XCTContext.runActivity(named: "Native source fixture editor readiness failure") { activity in
                for attachment in [XCTAttachment(string: app.debugDescription),
                                   XCTAttachment(screenshot: app.screenshot())] {
                    attachment.lifetime = .keepAlways
                    activity.add(attachment)
                }
            }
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
        editor.typeText(source)
        return try restoreFixtureLanguage(editor, source: source)
    }

    private func restoreFixtureLanguage(_ editor: XCUIElement, source: String) throws -> XCUIElement {
        guard requestedLanguage == "he" else {
            if CherriNativeUICell.hasLanguageOverride {
                XCTAssertEqual(try button("workspaceDisplayModeMenu").label, "Workspace View")
            }
            return editor
        }
        XCTAssertTrue(wait(12) {
            guard let value = editor.value as? String else { return false }
            return value.utf8.elementsEqual(source.utf8) && value.utf16.elementsEqual(source.utf16)
        }, "The real keyboard must publish the exact fixture before language restoration")
        // Reuse the existing Hebrew UI case's ordinary scene-restoration route.
        // No fixture, document file, or application state is injected.
        app.terminate()
        language = "he"
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(he)", "-AppleLocale", "he_IL",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')", "-Cherri.livePreview", "NO"]
        app.launch()
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
            ProcessInfo.processInfo.systemUptime < deadline && self.app.state == .runningForeground
                && self.visible(editors) != nil
        }), ProcessInfo.processInfo.systemUptime < deadline else {
            attachFullSourceObservation("Hebrew collection document did not restore")
            XCTFail("The same real document must restore within the original 28-second language-relaunch budget")
            throw CocoaError(.userCancelled)
        }
        XCTAssertEqual(try button("workspaceDisplayModeMenu", deadline: deadline).label, "תצוגת העורך")
        try paneButton("code", deadline: deadline).tap()
        guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
            guard ProcessInfo.processInfo.systemUptime < deadline,
                  let current = self.visible(editors), let value = current.value as? String else { return false }
            return value.utf8.elementsEqual(source.utf8) && value.utf16.elementsEqual(source.utf16)
        }), ProcessInfo.processInfo.systemUptime < deadline else {
            attachFullSourceObservation("Hebrew collection restored source mismatch")
            XCTFail("Hebrew scene restoration must preserve every original source byte and UTF-16 unit")
            throw CocoaError(.userCancelled)
        }
        return try XCTUnwrap(visible(editors))
    }

    private func expectSource(_ editor: XCUIElement, _ expected: String) {
        XCTAssertTrue(wait(12) {
            guard let value = editor.value as? String else { return false }
            return value.utf16.elementsEqual(expected.utf16)
        }, "The actual code editor must show the exact expected source")
    }

    private func fileThumbnailTarget(_ query: XCUIElementQuery, in fileView: XCUIElement)
        -> (cell: XCUIElement, point: CGVector)? {
        let cells = query.allElementsBoundByAccessibilityElement.filter {
            $0.exists && $0.isEnabled && $0.isHittable
        }
        guard cells.count == 1, let cell = cells.first else { return nil }
        let frame = cell.frame
        let viewport = app.frame.intersection(fileView.frame)
        let images = cell.images.allElementsBoundByIndex.filter {
            $0.exists && !$0.frame.isEmpty && viewport.contains($0.frame)
        }
        guard images.count == 1, let thumbnail = images.first else { return nil }
        let imageFrame = thumbnail.frame
        guard frame.width > 0, frame.height > 0, frame.contains(imageFrame) else { return nil }
        return (cell, CGVector(dx: (imageFrame.midX - frame.minX) / frame.width,
                              dy: (imageFrame.midY - frame.minY) / frame.height))
    }

    private func closeAndReopenDocument(expecting expected: String) throws {
        // Use the existing native Back route and the original document-browser
        // thumbnail target. No source or document is written during reopening.
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        let documentName = try XCTUnwrap(visible(app.navigationBars),
                                       "One real document navigation bar is required").identifier
        guard !documentName.isEmpty else {
            XCTFail("The actual document must have an observable identity before closing")
            throw CocoaError(.fileReadCorruptFile)
        }
        let identity: [String: Any] = [
            "phase": "before-native-close", "documentName": documentName,
            "fileBrowserIdentifier": "\(documentName), cherri",
            "expectedUTF16Length": expected.utf16.count
        ]
        let identityData = try JSONSerialization.data(withJSONObject: identity, options: [.sortedKeys])
        print("[CHERRI_NATIVE_COLLECTION_DOCUMENT] \(try XCTUnwrap(String(data: identityData, encoding: .utf8)))")
        try button("BackButton", deadline: deadline).tap()
        let fileView = app.collectionViews["File View"]
        let editors = app.textViews.matching(identifier: "cherriCodeEditor")
        guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
            editors.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }.isEmpty
                && fileView.exists && fileView.isHittable
        }), ProcessInfo.processInfo.systemUptime < deadline else {
            attachFullSourceObservation("Document did not close to the native browser")
            XCTFail("The real document must close to its local file browser within the reopening budget")
            throw CocoaError(.userCancelled)
        }
        let savedDocument = fileView.cells.matching(identifier: "\(documentName), cherri")
        // The filename renames; only the observed thumbnail opens the file.
        // The original File View lazily realizes offscreen rows.
        var target = fileThumbnailTarget(savedDocument, in: fileView)
        while target == nil, ProcessInfo.processInfo.systemUptime < deadline {
            guard fileView.exists && fileView.isHittable else { break }
            fileView.swipeUp()
            target = fileThumbnailTarget(savedDocument, in: fileView)
        }
        guard ProcessInfo.processInfo.systemUptime < deadline, let target else {
            attachFullSourceObservation("Exact saved document missing from native browser")
            XCTFail("Exactly one enabled, hittable saved document and its observed thumbnail are required")
            throw CocoaError(.fileNoSuchFile)
        }
        target.cell.coordinate(withNormalizedOffset: target.point).tap()
        guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
            self.visible(editors) != nil
        }), ProcessInfo.processInfo.systemUptime < deadline,
              let reopenedEditor = visible(editors) else {
            attachFullSourceObservation("Exact saved document failed to reopen")
            XCTFail("Opening the exact saved document must restore its real editor within the same 28-second budget")
            throw CocoaError(.userCancelled)
        }
        XCTAssertEqual(try XCTUnwrap(visible(app.navigationBars)).identifier, documentName,
                       "The reopened editor must belong to the same actual document")
        let persisted = wait(12) {
            guard let source = reopenedEditor.value as? String else { return false }
            return source.utf16.elementsEqual(expected.utf16)
        }
        if !persisted { attachFullSourceObservation("Full reopened source at persistence mismatch") }
        XCTAssertTrue(persisted, "Closing and reopening the same real document must preserve every edited UTF-16 unit")
        print("[CHERRI_NATIVE_COLLECTION_PERSISTENCE] nativeCloseAndReopen=true exactSourcePreserved=\(persisted)")
    }

    func testScriptParameterListAndReentryKeepPublishedDraftAndSingleUndo() throws {
        let prefix = "// שלום🍒\nshow("
        let suffix = ")\n"
        let original = "\"old\""
        let source = prefix + original + suffix
        let published = prefix + "\"published\"" + suffix
        let continued = prefix + "\"publishedAgain\"" + suffix
        // The browser retains the original UTF-8 region across publications,
        // including when the replacement has a different byte length.
        let regionID = "nativeSourceRegion_\(prefix.utf8.count):\(prefix.utf8.count + original.utf8.count)"
        continueAfterFailure = false
        app = XCUIApplication()
        try launchFixtureApp()
        let editor = try openFixture(source: source)
        expectCollectionDocument(editor, source)
        let build = try button("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        XCTAssertTrue(wait(15) { self.app.staticTexts["compiledStatusText"].exists })
        // Keep the real code pane exposed while the parameter sheet publishes.
        try button("workspaceDisplayModeMenu").tap()
        try button("workspaceMode_both").tap()
        try button("nativeSourceParameters").tap()
        let originalRow = try button(regionID)
        XCTAssertTrue(originalRow.label.contains("\"old\""))
        originalRow.tap()

        let inputs = app.descendants(matching: .any).matching(identifier: "nativeSourceScalarInput")
        XCTAssertTrue(wait { self.visible(inputs) != nil })
        let firstInput = try XCTUnwrap(visible(inputs))
        XCTAssertEqual(firstInput.value as? String, "old")
        firstInput.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        firstInput.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 3) + "published")
        XCTAssertTrue(wait { (firstInput.value as? String) == "published" })
        expectCollectionDocument(editor, published)

        // Use the native Back action before Done, retaining the same browser
        // and immutable compilation rather than opening a new preview sheet.
        try button("BackButton").tap()
        let publishedRow = try button(regionID)
        XCTAssertTrue(wait { publishedRow.label.contains("\"published\"") },
                      "The retained Script Parameters list must show the acknowledged publication")
        XCTAssertFalse(publishedRow.label.contains("\"old\""))
        attachCollectionState("Script Parameters reflects the first published edit")
        publishedRow.tap()

        XCTAssertTrue(wait { self.visible(inputs) != nil })
        let reopenedInput = try XCTUnwrap(visible(inputs))
        XCTAssertEqual(reopenedInput.value as? String, "published",
                       "Reopening the same original region must begin with its published draft")
        reopenedInput.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        reopenedInput.typeText("Again")
        XCTAssertTrue(wait { (reopenedInput.value as? String) == "publishedAgain" })
        expectCollectionDocument(editor, continued)
        try button("BackButton").tap()
        let continuedRow = try button(regionID)
        XCTAssertTrue(wait { continuedRow.label.contains("\"publishedAgain\"") },
                      "A second edit must publish through the unchanged original source anchor")
        attachCollectionState("Script Parameters reflects the continued edit after reentry")
        try button("Done").tap()
        try paneButton("code").tap()
        expectCollectionDocument(editor, continued)

        try button("workspaceOptionsButton").tap()
        let undo = try button("undoSourceButton")
        XCTAssertTrue(undo.isEnabled)
        undo.tap()
        expectCollectionDocument(editor, source)
        XCTAssertTrue(wait { !self.app.staticTexts["compiledStatusText"].exists })
        try button("workspaceOptionsButton").tap()
        let redo = try button("redoSourceButton")
        XCTAssertTrue(redo.isEnabled)
        redo.tap()
        expectCollectionDocument(editor, continued)
        XCTAssertFalse(app.staticTexts["compiledStatusText"].exists)
        XCTAssertFalse(app.webViews.firstMatch.exists)
        attachCollectionState("One Redo restores both edits made through the same browser")
    }

    func testFunctionBodyParameterCardPreservesDeclarationCallAndUndo() throws {
        // The exact accepted original bridge fixture contains one function-body
        // delay and a different top-level delay; only the former may change.
        let source = "function helper() -> Void { wait(11) }\nhelper()\nwait(9)\n"
        let edited = "function helper() -> Void { wait(23) }\nhelper()\nwait(9)\n"
        continueAfterFailure = false
        app = XCUIApplication()
        try launchFixtureApp()
        let editor = try openFixture(source: source)
        expectSource(editor, source)
        let build = try button("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        XCTAssertTrue(wait(15) { self.app.staticTexts["compiledStatusText"].exists })
        XCTAssertTrue(app.staticTexts["compiledStatusText"].label.contains("V2"))
        try paneButton("preview").tap()

        // Derive the card identity from the actual visible delay parameter,
        // not a guessed ordinal in the compiler's function expansion.
        let bodyDelay = app.descendants(matching: .any).matching(NSPredicate(
            format: "identifier MATCHES %@ AND value == %@",
            "nativeParameter_[0-9]+_WFDelayTime", "11"
        ))
        let cardDeadline = ProcessInfo.processInfo.systemUptime + 10
        let preview = app.scrollViews["nativeShortcutPreview"]
        var observedDelay = visible(bodyDelay)
        while observedDelay == nil, ProcessInfo.processInfo.systemUptime < cardDeadline {
            guard preview.exists && preview.isHittable else { break }
            preview.swipeUp()
            observedDelay = visible(bodyDelay)
        }
        guard ProcessInfo.processInfo.systemUptime < cardDeadline, let observedDelay else {
            attachFullSourceObservation("Missing original function-body action card")
            XCTFail("One actual function-body delay with value 11 must be visible within the original card budget")
            throw CocoaError(.userCancelled)
        }
        let parts = observedDelay.identifier.split(separator: "_")
        guard parts.count == 3, parts[0] == "nativeParameter",
              parts[2] == "WFDelayTime", let actionIndex = Int(parts[1]), actionIndex >= 0 else {
            XCTFail("The observed delay must identify its actual native action card")
            throw CocoaError(.fileReadCorruptFile)
        }
        try button("nativeSourceAction_\(actionIndex)").tap()
        let inputs = app.descendants(matching: .any).matching(identifier: "nativeSourceScalarInput")
        XCTAssertTrue(wait { self.visible(inputs) != nil })
        let input = try XCTUnwrap(visible(inputs))
        XCTAssertEqual(input.value as? String, "11")
        input.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        input.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 2) + "23")
        XCTAssertTrue(wait { (input.value as? String)?.utf16.elementsEqual("23".utf16) == true })
        let save = try button("nativeSourceSave")
        XCTAssertTrue(save.isEnabled)
        save.tap()
        XCTAssertTrue(wait(15) {
            self.app.staticTexts["compiledStatusText"].exists
                && !self.app.buttons["nativeSourceSave"].exists
        }, "The actual function-card edit must compile and publish before the sheet closes")
        try paneButton("code").tap()
        expectSource(editor, edited)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].label.contains("V2"))
        XCTAssertFalse(app.webViews.firstMatch.exists)

        try button("workspaceOptionsButton").tap()
        let undo = try button("undoSourceButton")
        XCTAssertTrue(undo.isEnabled)
        undo.tap()
        expectSource(editor, source)
        XCTAssertTrue(wait { !self.app.staticTexts["compiledStatusText"].exists },
                      "Undo must invalidate the preview of the edited function")
        try button("workspaceOptionsButton").tap()
        let redo = try button("redoSourceButton")
        XCTAssertTrue(redo.isEnabled)
        redo.tap()
        expectSource(editor, edited)
        XCTAssertFalse(app.staticTexts["compiledStatusText"].exists)
    }

    func testEditNestedListFromDictionaryCardPublishesExactSource() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        try launchFixtureApp()
        let editor = try openFixture()
        expectSource(editor, fixture)
        let build = try button("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        XCTAssertTrue(wait(15) { self.app.staticTexts["compiledStatusText"].exists })
        try paneButton("preview").tap()
        let collection = app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH %@", "nativeSourceCollection_"))
        let collectionReady = wait(10) { self.visible(collection) != nil }
        if !collectionReady {
            // The original ten-second result is already false. Capture the
            // real control state without retrying or changing that outcome.
            XCTContext.runActivity(named: "Native collection hit-testing failure") { activity in
                let controls = collection.allElementsBoundByAccessibilityElement.map { element in
                    "exists=\(element.exists) enabled=\(element.isEnabled) hittable=\(element.isHittable) frame=\(element.frame)\n\(element.debugDescription)"
                }.joined(separator: "\n\n")
                for attachment in [XCTAttachment(string: controls + "\n\n" + app.debugDescription),
                                   XCTAttachment(screenshot: app.screenshot())] {
                    attachment.lifetime = .keepAlways
                    activity.add(attachment)
                }
            }
        }
        XCTAssertTrue(collectionReady, "The native Dictionary must link directly to its authored source")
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
        try paneButton("code").tap()
        expectSource(editor, fixture.replacingOccurrences(of: "\"first\"", with: "\"changed\""))
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists)
        XCTAssertFalse(app.webViews.firstMatch.exists)
        let preview = try paneButton("preview")
        guard preview.exists, preview.isHittable else {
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
        let code = try paneButton("code")
        guard code.exists, code.isHittable else {
            XCTFail("The real Code control must remain available after read-only reference navigation")
            throw CocoaError(.userCancelled)
        }
        code.tap()
        expectSource(editor, fixture.replacingOccurrences(of: "\"first\"", with: "\"changed\""))
        try closeAndReopenDocument(expecting: fixture.replacingOccurrences(of: "\"first\"", with: "\"changed\""))
    }

    func testNativeUndoRedoRestoresVisualEditAndClearSourceUI() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        try launchFixtureApp()
        let editor = try openFixture()
        expectSource(editor, fixture)
        let build = try button("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        XCTAssertTrue(wait(15) { self.app.staticTexts["compiledStatusText"].exists })
        try paneButton("preview").tap()
        let collection = app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH %@", "nativeSourceCollection_"))
        XCTAssertTrue(wait(10) { self.visible(collection) != nil })
        try XCTUnwrap(visible(collection)).tap()
        try button("Value: [\"first\", \"second\"]").tap()
        try button("Value: \"first\"").tap()
        let inputs = app.descendants(matching: .any).matching(identifier: "nativeSourceScalarInput")
        XCTAssertTrue(wait { self.visible(inputs) != nil })
        let input = try XCTUnwrap(visible(inputs))
        XCTAssertEqual(input.value as? String, "first")
        input.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        input.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 5) + "changed")
        XCTAssertTrue(wait { (input.value as? String)?.utf16.elementsEqual("changed".utf16) == true })
        try button("nativeSourceSave").tap()
        XCTAssertTrue(wait { self.named(["Value: \"changed\""]) != nil })
        try button("nativeSourceSave").tap()
        XCTAssertTrue(wait { self.named(["Value: [\"changed\", \"second\"]"]) != nil })
        try button("nativeSourceSave").tap()
        XCTAssertTrue(wait(15) { self.visible(collection) != nil }, "The original edit must compile before entering history")
        try paneButton("code").tap()
        let changed = fixture.replacingOccurrences(of: "\"first\"", with: "\"changed\"")
        expectSource(editor, changed)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists)

        try button("workspaceOptionsButton").tap()
        let undo = try button("undoSourceButton")
        XCTAssertTrue(undo.isEnabled)
        undo.tap()
        expectSource(editor, fixture)
        XCTAssertTrue(wait { !self.app.staticTexts["compiledStatusText"].exists }, "Undo must discard the old compiled preview")
        try button("workspaceOptionsButton").tap()
        let redo = try button("redoSourceButton")
        XCTAssertTrue(redo.isEnabled)
        redo.tap()
        expectSource(editor, changed)
        XCTAssertFalse(app.staticTexts["compiledStatusText"].exists)

        try button("clearEditorButton").tap()
        let confirmation = app.alerts["Clear Document?"].buttons["Clear Document"]
        XCTAssertTrue(confirmation.waitForExistence(timeout: 5))
        XCTAssertTrue(confirmation.isHittable)
        confirmation.tap()
        XCTAssertTrue(wait(5) { (editor.value as? String) == "" })
        try button("workspaceOptionsButton").tap()
        try button("undoSourceButton").tap()
        expectSource(editor, changed)
        try button("workspaceOptionsButton").tap()
        try button("redoSourceButton").tap()
        XCTAssertTrue(wait(5) { (editor.value as? String) == "" })
        XCTAssertFalse(app.webViews.firstMatch.exists)
    }

    private func openCollectionControlFixture(showBoth: Bool = false) throws -> (XCUIElement, XCUIElementQuery) {
        continueAfterFailure = false
        app = XCUIApplication()
        try launchFixtureApp()
        let editor = try openFixture()
        expectCollectionDocument(editor, fixture)
        let build = try button("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        XCTAssertTrue(wait(15) { self.app.staticTexts["compiledStatusText"].exists })
        if showBoth {
            try button("workspaceDisplayModeMenu").tap()
            try button("workspaceMode_both").tap()
        } else {
            try paneButton("preview").tap()
        }
        let collections = app.buttons.matching(NSPredicate(
            format: "identifier BEGINSWITH %@", "nativeSourceCollection_"
        ))
        XCTAssertTrue(wait(10) { self.visible(collections) != nil },
                      "The original Dictionary card must expose its native source editor")
        try XCTUnwrap(visible(collections)).tap()
        XCTAssertFalse(try button("nativeSourceSave").isEnabled)
        return (editor, collections)
    }

    private func expectCollectionDocument(_ editor: XCUIElement, _ expected: String) {
        XCTAssertTrue(wait(12) {
            guard editor.exists, let value = editor.value as? String else { return false }
            return value.utf8.elementsEqual(expected.utf8)
        }, "The real document must retain the exact authored UTF-8 source")
    }

    private func expectCollectionDraft(_ expected: String) throws {
        let editors = app.textViews.matching(identifier: "nativeSourceExpression")
        if visible(editors) == nil {
            try button("Source Expression").tap()
        }
        XCTAssertTrue(wait { self.visible(editors) != nil },
                      "The production disclosure must expose the current draft")
        let editor = try XCTUnwrap(visible(editors))
        XCTAssertTrue(wait {
            guard let value = editor.value as? String else { return false }
            return value.utf8.elementsEqual(expected.utf8)
        }, "Collection operations must retain the exact current UTF-8 draft and trivia")
    }

    private func saveCollectionDraft() throws {
        let save = try button("nativeSourceSave")
        XCTAssertTrue(wait { save.isEnabled },
                      "Only a changed, valid current draft can be submitted")
        XCTAssertTrue(save.isHittable)
        save.tap()
    }

    private func removeCollectionItem(_ sourceValue: String) throws {
        let controls = app.buttons.matching(NSPredicate(
            format: "label == %@ AND value == %@", label("Remove item"), sourceValue
        ))
        XCTAssertTrue(wait { self.visible(controls) != nil },
                      "Exactly the requested original row must expose a Remove item control")
        let remove = try XCTUnwrap(visible(controls))
        XCTAssertTrue((remove.value as? String)?.utf8.elementsEqual(sourceValue.utf8) == true)
        XCTAssertTrue(remove.isEnabled)
        remove.tap()
    }

    private func replaceCollectionText(_ current: String, with replacement: String) throws {
        let inputs = app.descendants(matching: .any).matching(identifier: "nativeSourceScalarInput")
        XCTAssertTrue(wait { self.visible(inputs) != nil })
        let input = try XCTUnwrap(visible(inputs))
        XCTAssertTrue((input.value as? String)?.utf8.elementsEqual(current.utf8) == true)
        input.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        input.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: current.count) + replacement)
        XCTAssertTrue(wait {
            (input.value as? String)?.utf8.elementsEqual(replacement.utf8) == true
        }, "The native text field must contain the exact replacement before its Done action")
        try saveCollectionDraft()
    }

    private func attachCollectionState(_ name: String) {
        let hierarchy = XCTAttachment(string: app.debugDescription)
        hierarchy.name = name + " hierarchy"
        hierarchy.lifetime = .keepAlways
        add(hierarchy)
        let image = XCTAttachment(screenshot: app.screenshot())
        image.name = name + " screenshot"
        image.lifetime = .keepAlways
        add(image)
    }

    func testCollectionDraftAddRemoveRetainsUnicodeAndCancelLeavesSourceExact() throws {
        let (editor, collections) = try openCollectionControlFixture()
        try button("Value: [\"first\", \"second\"]").tap()
        try button("Value: \"first\"").tap()
        try replaceCollectionText("first", with: "שלום🍒")
        XCTAssertTrue(wait { self.named(["Value: \"שלום🍒\""]) != nil })

        // The earlier scalar save changed the byte lengths in this live draft.
        // These are ordinary new UI taps, not an injected stale callback.
        try button("nativeSourceAddItem").tap()
        XCTAssertTrue(wait { self.named(["Value: \"\""]) != nil })
        try removeCollectionItem("\"second\"")
        try expectCollectionDraft("[\"שלום🍒\",  \"\"]")
        attachCollectionState("Current Unicode list after Add and Remove")
        try saveCollectionDraft()

        XCTAssertTrue(wait { self.named(["Value: [\"שלום🍒\",  \"\"]"]) != nil })
        try expectCollectionDraft("{\"age\": 25, \"values\": [\"שלום🍒\",  \"\"]}")
        attachCollectionState("Parent dictionary after immediate child publications")
        // Keep this historical selector and its original exact-source target.
        // Close retains valid edits already published to the document.
        // The existing one-Undo/one-Redo transaction contract remains required.
        try button("Close").tap()
        XCTAssertTrue(wait(8) { self.visible(collections) != nil },
                      "Close must dismiss the live parameter sheet")
        try paneButton("code").tap()
        let changed = "let settings = {\"age\": 25, \"values\": [\"שלום🍒\",  \"\"]}\nshow(settings[\"age\"])\n"
        expectCollectionDocument(editor, changed)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].waitForExistence(timeout: 15))
        try button("workspaceOptionsButton").tap()
        let undo = try button("undoSourceButton")
        XCTAssertTrue(undo.isEnabled)
        undo.tap()
        expectCollectionDocument(editor, fixture)
        XCTAssertTrue(wait { !self.app.staticTexts["compiledStatusText"].exists })
        attachCollectionState("Exact original document after native collection Undo")
        try button("workspaceOptionsButton").tap()
        let redo = try button("redoSourceButton")
        XCTAssertTrue(redo.isEnabled)
        redo.tap()
        expectCollectionDocument(editor, changed)
        XCTAssertFalse(app.staticTexts["compiledStatusText"].exists)
        XCTAssertFalse(app.webViews.firstMatch.exists)
        attachCollectionState("Exact live collection edit restored by one Redo")
    }

    func testNestedDictionaryAndListAddRemovePublishAtomicallyWithUndoRedo() throws {
        let (editor, collections) = try openCollectionControlFixture()
        try button("Value: [\"first\", \"second\"]").tap()
        try button("nativeSourceAddItem").tap()
        try button("Value: \"\"").tap()
        try button("nativeSourceChangeType").tap()
        try button("Dictionary").tap()

        try button("nativeSourceAddItem").tap()
        XCTAssertTrue(wait { self.named(["Key: \"key\""]) != nil })
        try button("nativeSourceAddItem").tap()
        XCTAssertTrue(wait { self.named(["Key: \"key2\""]) != nil },
                      "A second Add must use the current dictionary keys")
        try removeCollectionItem("\"key\"")
        try expectCollectionDraft("{ \"key2\": \"\"}")
        attachCollectionState("Nested dictionary after two Adds and one Remove")
        try saveCollectionDraft()

        XCTAssertTrue(wait { self.named(["Value: { \"key2\": \"\"}"]) != nil })
        try removeCollectionItem("\"first\"")
        try expectCollectionDraft("[ \"second\", { \"key2\": \"\"}]")
        attachCollectionState("Parent list retaining the nested dictionary")
        try saveCollectionDraft()

        XCTAssertTrue(wait { self.named(["Value: [ \"second\", { \"key2\": \"\"}]"]) != nil })
        try expectCollectionDraft("{\"age\": 25, \"values\": [ \"second\", { \"key2\": \"\"}]}")
        try saveCollectionDraft()
        XCTAssertTrue(wait(15) { self.visible(collections) != nil },
                      "The complete parent edit must compile before the native sheet dismisses")
        try paneButton("code").tap()
        let changed = "let settings = {\"age\": 25, \"values\": [ \"second\", { \"key2\": \"\"}]}\nshow(settings[\"age\"])\n"
        expectCollectionDocument(editor, changed)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists)
        attachCollectionState("Exact source after nested collection commit")

        try button("workspaceOptionsButton").tap()
        let undo = try button("undoSourceButton")
        XCTAssertTrue(undo.isEnabled)
        undo.tap()
        expectCollectionDocument(editor, fixture)
        XCTAssertTrue(wait { !self.app.staticTexts["compiledStatusText"].exists },
                      "One Undo must restore the whole parent transaction and invalidate its preview")
        attachCollectionState("One Undo restores the original nested collection source")

        try button("workspaceOptionsButton").tap()
        let redo = try button("redoSourceButton")
        XCTAssertTrue(redo.isEnabled)
        redo.tap()
        expectCollectionDocument(editor, changed)
        XCTAssertFalse(app.staticTexts["compiledStatusText"].exists)
        XCTAssertFalse(app.webViews.firstMatch.exists)
        attachCollectionState("One Redo restores the complete nested collection edit")
    }
    func testNestedParameterPublishesExactCodeWhileKeyboardRemainsFocused() throws {
        let (editor, collections) = try openCollectionControlFixture(showBoth: true)
        try button("Value: [\"first\", \"second\"]").tap()
        try button("Value: \"first\"").tap()
        let inputs = app.descendants(matching: .any).matching(identifier: "nativeSourceScalarInput")
        XCTAssertTrue(wait { self.visible(inputs) != nil })
        let input = try XCTUnwrap(visible(inputs))
        XCTAssertEqual(input.value as? String, "first")
        input.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        input.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 5) + "changed")
        XCTAssertTrue(wait { (input.value as? String)?.utf8.elementsEqual("changed".utf8) == true })
        let changed = fixture.replacingOccurrences(of: "\"first\"", with: "\"changed\"")
        expectCollectionDocument(editor, changed)
        XCTAssertTrue(input.exists && input.isHittable && app.keyboards.firstMatch.exists,
                      "The parameter field and keyboard must remain open before any Done or source-editor tap")
        attachFullSourceObservation("Exact nested publication while the native parameter keeps focus")
        attachCollectionState("Nested parameter updates Both source before Done")

        // The second edit has no focus transfer or additional field tap.
        input.typeText("!")
        let continued = fixture.replacingOccurrences(of: "\"first\"", with: "\"changed!\"")
        XCTAssertTrue(wait { (input.value as? String)?.utf8.elementsEqual("changed!".utf8) == true })
        expectCollectionDocument(editor, continued)
        XCTAssertTrue(input.exists && input.isHittable && app.keyboards.firstMatch.exists)
        attachFullSourceObservation("Second exact publication without focus transfer")
        attachCollectionState("Second nested edit retains the keyboard and source")

        try button("nativeSourceChangeType").tap()
        try button("Expression").tap()
        let expressions = app.textViews.matching(identifier: "nativeSourceExpression")
        XCTAssertTrue(wait { self.visible(expressions) != nil })
        let expression = try XCTUnwrap(visible(expressions))
        XCTAssertEqual(expression.value as? String, "\"changed!\"")
        expression.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.1)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        expression.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue,
                                   count: "\"changed!\"".count) + "\"latest")
        XCTAssertTrue(wait {
            (expression.value as? String)?.utf8.elementsEqual("\"latest".utf8) == true
        })
        let incomplete = fixture.replacingOccurrences(of: "\"first\"", with: "\"latest")
        expectCollectionDocument(editor, incomplete)
        XCTAssertTrue(app.staticTexts[label("Enter a single valid Cherri expression.")].waitForExistence(timeout: 5))
        XCTAssertTrue(expression.exists && expression.isHittable && app.keyboards.firstMatch.exists,
                      "An unfinished raw source expression must publish without losing keyboard focus")
        attachFullSourceObservation("Exact incomplete raw expression before Done")
        attachCollectionState("Incomplete raw expression retains source and keyboard")

        expression.typeText("\"")
        let final = fixture.replacingOccurrences(of: "\"first\"", with: "\"latest\"")
        XCTAssertTrue(wait {
            (expression.value as? String)?.utf8.elementsEqual("\"latest\"".utf8) == true
        })
        expectCollectionDocument(editor, final)
        XCTAssertTrue(wait { !self.app.staticTexts[self.label("Enter a single valid Cherri expression.")].exists })
        XCTAssertTrue(expression.exists && expression.isHittable && app.keyboards.firstMatch.exists)
        attachFullSourceObservation("Exact repaired raw expression without focus transfer")
        attachCollectionState("Repaired raw expression publishes before Done")

        try saveCollectionDraft()
        XCTAssertTrue(wait { self.named(["Value: \"latest\""]) != nil })
        try saveCollectionDraft()
        XCTAssertTrue(wait { self.named(["Value: [\"latest\", \"second\"]"]) != nil })
        try saveCollectionDraft()
        XCTAssertTrue(wait(15) { self.visible(collections) != nil })
        try paneButton("code").tap()
        expectCollectionDocument(editor, final)
        try closeAndReopenDocument(expecting: final)
    }

}
