import XCTest

/// UI observation of an already imported synthetic trigger specimen.
/// Navigation never substitutes for the separate import and runtime gates.
final class TriggerImportedShortcutInspectionUITests: XCTestCase {
    func testInspectImportedSyntheticShortcut() throws {
        continueAfterFailure = false
        let environment = ProcessInfo.processInfo.environment
        let name = try XCTUnwrap(environment["CHERRI_TRIGGER_INSPECT_NAME"])
        let expectedCount = try XCTUnwrap(Int(environment["CHERRI_TRIGGER_INSPECT_COUNT"] ?? ""))
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        _ = try capture("library", shortcuts: shortcuts, directory: directory, name: name)
        let cells = shortcuts.cells.matching(NSPredicate(
            format: "label == %@ OR label BEGINSWITH %@", name, name + ", ")).allElementsBoundByIndex
        XCTAssertEqual(cells.count, expectedCount, "Only the explicitly counted synthetic records may be inspected")
        let cell = try XCTUnwrap(cells.first)
        XCTAssertTrue(cell.isHittable)
        cell.press(forDuration: 1.2)
        _ = try capture("context-menu", shortcuts: shortcuts, directory: directory, name: name)
        let editCandidates = shortcuts.buttons.matching(NSPredicate(
            format: "label == 'Edit' OR label == 'Edit Shortcut' OR label == 'Editor'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(editCandidates.count, 1, "Require one observed native edit command")
        try XCTUnwrap(editCandidates.first).tap()
        _ = try capture("after-context-edit", shortcuts: shortcuts, directory: directory, name: name)
        let navigationBars = shortcuts.navigationBars.matching(identifier: name).allElementsBoundByIndex
        if navigationBars.count == 1 {
            let editorButtons = navigationBars[0].buttons.matching(NSPredicate(
                format: "label == 'Edit' OR label == 'Editor'")).allElementsBoundByIndex
                .filter { $0.exists && $0.isHittable }
            XCTAssertLessThanOrEqual(editorButtons.count, 1)
            if let editor = editorButtons.first {
                editor.tap()
                _ = try capture("after-editor-navigation", shortcuts: shortcuts, directory: directory, name: name)
            }
        }
    }
    // Exact native title forms observed on iOS 27.2. Do not trim or accept a substring.
    private static let iconTitlePrefix = "\u{200C}\u{2009}      \u{2009}\u{200C}"
    private func exactShortcutHeader(_ identifier: String, name: String) -> Bool {
        identifier == name || identifier == Self.iconTitlePrefix + name
    }

    func testSyntheticHeaderIdentityRejectsSimilarNames() {
        let name = "cherri-stage1-input-ed1c242a-20261130"
        XCTAssertTrue(exactShortcutHeader(name, name: name))
        XCTAssertTrue(exactShortcutHeader(Self.iconTitlePrefix + name, name: name))
        for other in [name + "-copy", "prefix-" + name, name + "x",
                      Self.iconTitlePrefix + name + "-copy", " " + name, name + "\n"] {
            XCTAssertFalse(exactShortcutHeader(other, name: name), other)
        }
    }

    private func capture(_ stage: String, shortcuts: XCUIApplication, directory: URL, name: String, runtimeRequested: Bool = false) throws -> XCUIElementSnapshot {
        let snapshot = try shortcuts.snapshot()
        var nodes: [[String: Any]] = []
        func visit(_ node: XCUIElementSnapshot, _ path: [Int]) throws {
            guard nodes.count < 8192, path.count <= 64,
                  node.label.utf8.count <= 65536, node.identifier.utf8.count <= 4096 else {
                throw NSError(domain: "CherriTriggerUI", code: 1,
                              userInfo: [NSLocalizedDescriptionKey: "AX bounds"])
            }
            nodes.append(["path": path, "type": Int(node.elementType.rawValue),
                "label": node.label, "identifier": node.identifier, "value": (node.value as? String) ?? "",
                "enabled": node.isEnabled, "selected": node.isSelected,
                "frame": ["x": node.frame.minX, "y": node.frame.minY,
                          "width": node.frame.width, "height": node.frame.height]])
            for (index, child) in node.children.enumerated() { try visit(child, path + [index]) }
        }
        try visit(snapshot, [])
        try JSONSerialization.data(withJSONObject: ["stage": stage, "shortcutName": name,
            "runtimeRequested": runtimeRequested, "observedUTC": ISO8601DateFormatter().string(from: Date()), "nodes": nodes], options: [.prettyPrinted, .sortedKeys])
            .write(to: directory.appendingPathComponent(stage + ".json"), options: .withoutOverwriting)
        try XCUIScreen.main.screenshot().pngRepresentation
            .write(to: directory.appendingPathComponent(stage + ".png"), options: .withoutOverwriting)
        return snapshot
    }

    func testInspectCurrentSyntheticEditorAction() throws {
        continueAfterFailure = false
        let environment = ProcessInfo.processInfo.environment
        let name = try XCTUnwrap(environment["CHERRI_TRIGGER_INSPECT_NAME"])
        let expected = try XCTUnwrap(environment["CHERRI_TRIGGER_EXPECT_TEXT"])
        XCTAssertFalse(expected.isEmpty)
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { exactShortcutHeader($0.identifier, name: name) }
        XCTAssertEqual(bars.count, 1, "The existing requested synthetic editor must be current")
        let editors = shortcuts.descendants(matching: .any).matching(identifier: "editor").allElementsBoundByIndex
        XCTAssertEqual(editors.count, 1)
        let editor = try XCTUnwrap(editors.first)
        func hasText(_ node: XCUIElementSnapshot) -> Bool {
            if node.label.contains(expected) || (node.value as? String)?.contains(expected) == true { return true }
            return node.children.contains { hasText($0) }
        }
        var found = false
        for page in 0..<6 {
            let snapshot = try capture("editor-page-" + String(page), shortcuts: shortcuts,
                                       directory: directory, name: name)
            if hasText(snapshot) { found = true; break }
            if page < 5 { editor.swipeUp() }
        }
        XCTAssertTrue(found, "The exact compiler Text action content must exist in the native editor")
    }

    func testSearchNativeControlTextAction() throws {
        continueAfterFailure = false
        let environment = ProcessInfo.processInfo.environment
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let bars = shortcuts.navigationBars.matching(identifier: "New Shortcut").allElementsBoundByIndex
        XCTAssertEqual(bars.count, 1)
        let bar = try XCTUnwrap(bars.first)
        let editors = bar.buttons.matching(NSPredicate(format: "label == 'Editor'")).allElementsBoundByIndex
        XCTAssertEqual(editors.count, 1)
        try XCTUnwrap(editors.first).tap()
        _ = try capture("native-empty-editor", shortcuts: shortcuts, directory: directory, name: "New Shortcut")
        let searchFields = shortcuts.searchFields.allElementsBoundByIndex
        XCTAssertEqual(searchFields.count, 1)
        let search = try XCTUnwrap(searchFields.first)
        XCTAssertTrue(search.isHittable)
        search.tap()
        search.typeText("Text")
        _ = shortcuts.staticTexts["Text"].waitForExistence(timeout: 8)
        _ = try capture("native-text-search", shortcuts: shortcuts, directory: directory, name: "New Shortcut")
    }

    func testAddNativeControlTextAction() throws {
        continueAfterFailure = false
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        if shortcuts.staticTexts["Speed up your typing by sliding your finger across the letters to compose a word."].exists {
            let continued = shortcuts.buttons.matching(NSPredicate(format: "label == 'Continue'")).allElementsBoundByIndex
            XCTAssertEqual(continued.count, 1)
            try XCTUnwrap(continued.first).tap()
        }
        let choices = shortcuts.cells.matching(NSPredicate(format: "label == 'Text'")).allElementsBoundByIndex
        XCTAssertEqual(choices.count, 1)
        try XCTUnwrap(choices.first).tap()
        _ = try capture("native-text-added", shortcuts: shortcuts, directory: directory, name: "New Shortcut")
        let textViews = shortcuts.textViews.allElementsBoundByIndex.filter { $0.isHittable }
        XCTAssertEqual(textViews.count, 1)
        let text = try XCTUnwrap(textViews.first)
        let original = (text.value as? String) ?? ""
        XCTAssertTrue(original.isEmpty || original == "Text")
        text.tap()
        text.typeText("CHERRI_QA_NATIVE_TEXT_CONTROL_20261130")
        _ = try capture("native-text-entered", shortcuts: shortcuts, directory: directory, name: "New Shortcut")
        let menus = shortcuts.buttons.matching(NSPredicate(format: "label CONTAINS 'Actions Menu'")).allElementsBoundByIndex
        XCTAssertEqual(menus.count, 1)
        try XCTUnwrap(menus.first).tap()
        _ = try capture("native-control-actions-menu", shortcuts: shortcuts, directory: directory, name: "New Shortcut")
    }

    func testRenameAndSaveNativeTextControl() throws {
        continueAfterFailure = false
        let name = "cherri-native-text-control-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let rename = shortcuts.buttons.matching(NSPredicate(format: "label == 'Rename'")).allElementsBoundByIndex
        XCTAssertEqual(rename.count, 1)
        try XCTUnwrap(rename.first).tap()
        _ = try capture("native-rename-field", shortcuts: shortcuts, directory: directory, name: name)
        let fields = shortcuts.textFields.allElementsBoundByIndex.filter { $0.isHittable }
        XCTAssertEqual(fields.count, 1)
        let field = try XCTUnwrap(fields.first)
        let original = try XCTUnwrap(field.value as? String)
        XCTAssertEqual(original, "Text")
        field.tap()
        field.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: original.count) + name + "\n")
        _ = try capture("native-renamed-control", shortcuts: shortcuts, directory: directory, name: name)
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { exactShortcutHeader($0.identifier, name: name) }
        XCTAssertEqual(bars.count, 1)
        let bar = try XCTUnwrap(bars.first)
        let back = bar.buttons.matching(identifier: "BackButton").allElementsBoundByIndex
        XCTAssertEqual(back.count, 1)
        try XCTUnwrap(back.first).tap()
        let cells = shortcuts.cells.matching(NSPredicate(format: "label == %@ OR label BEGINSWITH %@", name, name + ", "))
        XCTAssertTrue(cells.firstMatch.waitForExistence(timeout: 10))
        XCTAssertEqual(cells.count, 1)
        _ = try capture("native-control-library", shortcuts: shortcuts, directory: directory, name: name)
    }
    func testObserveNativeControlExportMenu() throws {
        continueAfterFailure = false
        let name = "cherri-native-text-control-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { exactShortcutHeader($0.identifier, name: name) }
        XCTAssertEqual(bars.count, 1, "Only the unique native synthetic control may be exported")
        _ = try capture("native-control-export-start", shortcuts: shortcuts, directory: directory, name: name)
        let visibleRename = shortcuts.buttons.matching(NSPredicate(format: "label == 'Rename'")).allElementsBoundByIndex
            .filter { $0.exists && $0.isHittable }
        if visibleRename.isEmpty {
            let menus = shortcuts.buttons.matching(NSPredicate(format: "label CONTAINS 'Actions Menu'")).allElementsBoundByIndex
                .filter { $0.exists && $0.isHittable }
            XCTAssertEqual(menus.count, 1)
            try XCTUnwrap(menus.first).tap()
        } else {
            XCTAssertEqual(visibleRename.count, 1)
        }
        _ = try capture("native-control-export-menu", shortcuts: shortcuts, directory: directory, name: name)
        let share = shortcuts.buttons.matching(NSPredicate(format: "label == 'Share'")).allElementsBoundByIndex
            .filter { $0.exists && $0.isHittable }
        XCTAssertEqual(share.count, 1)
        try XCTUnwrap(share.first).tap()
        _ = try capture("native-control-share-sheet", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testDismissNativeControlExportAccountAlert() throws {
        continueAfterFailure = false
        let name = "cherri-native-text-control-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        _ = try capture("native-export-account-block", shortcuts: shortcuts, directory: directory, name: name)
        let alerts = shortcuts.alerts.allElementsBoundByIndex.filter { alert in
            alert.staticTexts["In order to do this, you must be signed into iCloud."].exists
        }
        XCTAssertEqual(alerts.count, 1, "Only the observed export-account alert may be acknowledged")
        let alert = try XCTUnwrap(alerts.first)
        let okay = alert.buttons.matching(NSPredicate(format: "label == 'OK'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(okay.count, 1)
        try XCTUnwrap(okay.first).tap()
        let dismissed = XCTNSPredicateExpectation(predicate: NSPredicate(format: "exists == false"), object: alert)
        XCTAssertEqual(XCTWaiter.wait(for: [dismissed], timeout: 10), .completed)
        _ = try capture("native-export-account-alert-dismissed", shortcuts: shortcuts, directory: directory, name: name)
        try JSONSerialization.data(withJSONObject: [
            "schema": "cherri-native-export-account-block/1",
            "shortcutName": name,
            "observedUTC": ISO8601DateFormatter().string(from: Date()),
            "exportStatus": "BLOCKED_ICLOUD_SIGN_IN_REQUIRED",
            "nativeExportFileProduced": false,
            "accountSettingsChanged": false,
            "runtimeRequested": false
        ], options: [.prettyPrinted, .sortedKeys])
        .write(to: directory.appendingPathComponent("result.json"), options: .withoutOverwriting)
    }

    func testOpenCurrentCompiledNotificationEditor() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        _ = try capture("notification-before-editor", shortcuts: shortcuts, directory: directory, name: name)
        let editors = shortcuts.navigationBars.matching(identifier: name).buttons
            .matching(NSPredicate(format: "label == 'Editor'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(editors.count, 1, "Require the current unique synthetic notification Editor control")
        try XCTUnwrap(editors.first).tap()
        _ = try capture("notification-after-editor", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testObserveCurrentCompiledNotificationOptions() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { exactShortcutHeader($0.identifier, name: name) }
        XCTAssertEqual(bars.count, 1)
        _ = try capture("notification-before-options", shortcuts: shortcuts, directory: directory, name: name)
        let triggers = shortcuts.otherElements.matching(NSPredicate(
            format: "label BEGINSWITH 'When I receive a notification from'"))
            .allElementsBoundByIndex
        XCTAssertEqual(triggers.count, 1)
        let trigger = try XCTUnwrap(triggers.first)
        let apps = trigger.buttons.matching(NSPredicate(format: "label == 'App'"))
            .allElementsBoundByIndex
        XCTAssertEqual(apps.count, 1)
        XCTAssertTrue(((try XCTUnwrap(apps.first).value as? String) ?? "").contains("Cherri QA Receiver"))
        let row = trigger.frame
        let options = shortcuts.buttons.matching(NSPredicate(format: "label == 'Action Options'"))
            .allElementsBoundByIndex.filter {
                $0.exists && $0.isHittable && row.contains(CGPoint(x: $0.frame.midX, y: $0.frame.midY))
            }
        XCTAssertEqual(options.count, 1, "Require the unique visible Options control in this exact app-bound trigger row")
        try XCTUnwrap(options.first).tap()
        _ = try capture("notification-after-options", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testObserveCurrentNotificationMainMenu() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { exactShortcutHeader($0.identifier, name: name) }
        XCTAssertEqual(bars.count, 1)
        _ = try capture("notification-before-main-menu", shortcuts: shortcuts, directory: directory, name: name)
        let menu = try XCTUnwrap(bars.first).buttons.allElementsBoundByIndex.filter {
            $0.exists && $0.isHittable && exactShortcutHeader($0.label, name: name + ", Actions Menu")
        }
        XCTAssertEqual(menu.count, 1, "Require the current synthetic shortcut's unique native Actions Menu")
        try XCTUnwrap(menu.first).tap()
        _ = try capture("notification-main-menu", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testOpenCurrentNotificationActivationUI() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { exactShortcutHeader($0.identifier, name: name) }
        XCTAssertEqual(bars.count, 1)
        let editors = try XCTUnwrap(bars.first).buttons.matching(NSPredicate(format: "label == 'Editor'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertLessThanOrEqual(editors.count, 1)
        if let editor = editors.first { editor.tap() }
        _ = try capture("notification-before-activation-ui", shortcuts: shortcuts, directory: directory, name: name)
        let triggers = shortcuts.otherElements.matching(NSPredicate(
            format: "label BEGINSWITH 'When I receive a notification from'"))
            .allElementsBoundByIndex
        XCTAssertEqual(triggers.count, 1)
        let apps = try XCTUnwrap(triggers.first).buttons.matching(NSPredicate(format: "label == 'App'"))
            .allElementsBoundByIndex
        XCTAssertEqual(apps.count, 1)
        XCTAssertEqual(try XCTUnwrap(apps.first).value as? String, "\u{FFFC}\u{00A0}Cherri QA Receiver")
        let conditions = shortcuts.descendants(matching: .any)
            .matching(identifier: "editor.action.WFNotificationTrigger.Conditions").allElementsBoundByIndex
        XCTAssertEqual(conditions.count, 1)
        let titles = try XCTUnwrap(conditions.first).buttons.matching(NSPredicate(format: "label == 'Title'"))
            .allElementsBoundByIndex
        XCTAssertEqual(titles.count, 1)
        XCTAssertEqual(try XCTUnwrap(titles.first).value as? String, "CHERRI_QA_TRIGGER")
        let condition = try XCTUnwrap(conditions.first)
        let fields = condition.buttons.matching(identifier: "enum").allElementsBoundByIndex
        XCTAssertEqual(fields.count, 1)
        XCTAssertEqual(try XCTUnwrap(fields.first).value as? String, "Title")
        XCTAssertEqual(condition.staticTexts.matching(NSPredicate(format: "label == 'contains'")).count, 1)
        XCTAssertEqual(condition.buttons.matching(identifier: "minus.circle").count, 1)
        let banners = shortcuts.staticTexts.matching(NSPredicate(format: "label == 'Automation is turned off'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(banners.count, 1)
        try JSONSerialization.data(withJSONObject: [
            "shortcutName": name, "nativeActivationUIRequested": true,
            "nativePlayRequested": false, "activationSucceeded": false,
            "automaticTriggerVerified": false,
            "observedUTC": ISO8601DateFormatter().string(from: Date())
        ], options: [.prettyPrinted, .sortedKeys])
        .write(to: directory.appendingPathComponent("activation-ui-intent.json"), options: .withoutOverwriting)
        try XCTUnwrap(banners.first).tap()
        _ = try capture("notification-after-activation-ui", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testInspectCurrentNotificationDetails() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { exactShortcutHeader($0.identifier, name: name) }
        XCTAssertEqual(bars.count, 1)
        _ = try capture("notification-before-details", shortcuts: shortcuts, directory: directory, name: name)
        let information = shortcuts.buttons.matching(NSPredicate(format: "label == 'info'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(information.count, 1)
        try XCTUnwrap(information.first).tap()
        _ = try capture("notification-details", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testInspectCurrentNotificationLibraryControls() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Details").count, 1)
        XCTAssertEqual(shortcuts.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", name)).count, 1)
        let done = shortcuts.navigationBars.matching(identifier: "Details").buttons
            .matching(NSPredicate(format: "label == 'Done'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(done.count, 1)
        try XCTUnwrap(done.first).tap()
        _ = try capture("notification-details-closed", shortcuts: shortcuts, directory: directory, name: name)
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { exactShortcutHeader($0.identifier, name: name) }
        XCTAssertEqual(bars.count, 1)
        let back = try XCTUnwrap(bars.first).buttons.matching(identifier: "BackButton")
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(back.count, 1)
        try XCTUnwrap(back.first).tap()
        let cells = shortcuts.cells.matching(NSPredicate(format: "label == %@ OR label BEGINSWITH %@", name, name + ", "))
        XCTAssertTrue(cells.firstMatch.waitForExistence(timeout: 10))
        XCTAssertEqual(cells.count, 1)
        _ = try capture("notification-current-library", shortcuts: shortcuts, directory: directory, name: name)
        XCTAssertTrue(cells.firstMatch.isHittable)
        cells.firstMatch.press(forDuration: 1.2)
        _ = try capture("notification-library-menu", shortcuts: shortcuts, directory: directory, name: name)
    }

    /// Establishes the ordinary collection route before a new strict import.
    /// No shortcut, automation toggle, or permission state is changed here.
    func testPrepareAllShortcutsForFreshImport() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-count-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Automation").count, 1)
        _ = try capture("automation-before-library-route", shortcuts: shortcuts, directory: directory, name: name)
        let back = shortcuts.navigationBars.matching(identifier: "Automation").buttons
            .matching(NSPredicate(format: "identifier == 'BackButton' AND label == 'Library'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(back.count, 1)
        try XCTUnwrap(back.first).tap()
        XCTAssertTrue(shortcuts.navigationBars.matching(identifier: "Library").firstMatch.waitForExistence(timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Library").count, 1)
        let sidebar = shortcuts.descendants(matching: .any).matching(identifier: "library.sidebar")
            .allElementsBoundByIndex
        XCTAssertEqual(sidebar.count, 1)
        _ = try capture("library-before-all-shortcuts", shortcuts: shortcuts, directory: directory, name: name)
        let all = try XCTUnwrap(sidebar.first).buttons.matching(NSPredicate(format: "label == 'All Shortcuts'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(all.count, 1)
        try XCTUnwrap(all.first).tap()
        XCTAssertTrue(shortcuts.navigationBars.matching(identifier: "All Shortcuts").firstMatch.waitForExistence(timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "All Shortcuts").count, 1)
        _ = try capture("all-shortcuts-ready-for-fresh-import", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testObserveCurrentLibraryNavigation() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let previews = shortcuts.otherElements.matching(NSPredicate(format: "label == 'Preview'"))
            .allElementsBoundByIndex
        XCTAssertLessThanOrEqual(previews.count, 1)
        if !previews.isEmpty {
            let matching = shortcuts.cells.matching(NSPredicate(
                format: "label == %@ OR label BEGINSWITH %@", name, name + ", "))
            XCTAssertEqual(matching.count, 1)
            _ = try capture("notification-preview-before-edit", shortcuts: shortcuts, directory: directory, name: name)
            let edits = shortcuts.buttons.matching(NSPredicate(format: "label == 'Edit'"))
                .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
            XCTAssertEqual(edits.count, 1)
            try XCTUnwrap(edits.first).tap()
        }
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { exactShortcutHeader($0.identifier, name: name) }
        XCTAssertEqual(bars.count, 1)
        _ = try capture("notification-before-library-navigation", shortcuts: shortcuts, directory: directory, name: name)
        let back = try XCTUnwrap(bars.first).buttons.matching(identifier: "BackButton")
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(back.count, 1)
        try XCTUnwrap(back.first).tap()
        let named = NSPredicate(format: "label == %@ OR label BEGINSWITH %@", name, name + ", ")
        XCTAssertTrue(shortcuts.cells.matching(named).firstMatch.waitForExistence(timeout: 10))
        XCTAssertEqual(shortcuts.cells.matching(named).count, 1)
        _ = try capture("notification-library-after-back", shortcuts: shortcuts, directory: directory, name: name)
        let library = shortcuts.navigationBars.matching(identifier: "All Shortcuts").buttons
            .matching(NSPredicate(format: "identifier == 'BackButton' AND label == 'Library'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(library.count, 1)
        try XCTUnwrap(library.first).tap()
        _ = try capture("native-library-navigation", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testInspectNativeAutomationCollection() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Library").count, 1)
        let sidebars = shortcuts.descendants(matching: .any).matching(identifier: "library.sidebar")
            .allElementsBoundByIndex
        XCTAssertEqual(sidebars.count, 1)
        let automation = try XCTUnwrap(sidebars.first).buttons.matching(NSPredicate(format: "label == 'Automation'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(automation.count, 1)
        _ = try capture("native-before-automation-collection", shortcuts: shortcuts, directory: directory, name: name)
        try XCTUnwrap(automation.first).tap()
        _ = try capture("native-automation-collection", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testLocateCurrentNotificationAutomation() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Automation").count, 1)
        var found = false
        for page in 0..<5 {
            _ = try capture("native-automation-page-" + String(page), shortcuts: shortcuts, directory: directory, name: name)
            let candidates = shortcuts.switches.matching(NSPredicate(format: "label ENDSWITH %@", ", " + name))
                .allElementsBoundByIndex
            XCTAssertLessThanOrEqual(candidates.count, 1)
            if let row = candidates.first, row.isHittable {
                XCTAssertEqual(row.staticTexts.matching(NSPredicate(format: "label == %@", name)).count, 1)
                let toggles = row.switches.matching(NSPredicate(format: "label == 'Automation Toggle'"))
                    .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
                XCTAssertEqual(toggles.count, 1)
                let toggle = try XCTUnwrap(toggles.first)
                XCTAssertEqual(toggle.value as? String, "0")
                try JSONSerialization.data(withJSONObject: [
                    "shortcutName": name, "rowLabel": row.label, "nativeToggleValue": (toggle.value as? String) ?? "",
                    "activationRequested": false, "automaticTriggerVerified": false,
                    "observedUTC": ISO8601DateFormatter().string(from: Date())
                ], options: [.prettyPrinted, .sortedKeys])
                .write(to: directory.appendingPathComponent("located-automation.json"), options: .withoutOverwriting)
                found = true
                break
            }
            if page < 4 { shortcuts.swipeUp() }
        }
        XCTAssertTrue(found, "The current synthetic automation must be uniquely located without toggling another row")
    }

    func testEnableCurrentNotificationAutomation() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let environment = ProcessInfo.processInfo.environment
        let proofURL = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_ACTIVATION_PRECONDITION"]))
        let proof = try XCTUnwrap(JSONSerialization.jsonObject(with: Data(contentsOf: proofURL)) as? [String: Any])
        XCTAssertEqual(proof["name"] as? String, name)
        XCTAssertEqual(proof["compilerSource"] as? String, "ed1c242afe3c9150ae667d85297c7df1eac6cd9d")
        XCTAssertEqual(proof["workflowUUID"] as? String, "4C3E2880-691B-4FA3-A939-B7818FE65E44")
        XCTAssertEqual(proof["rowId"] as? Int, 7)
        XCTAssertEqual(proof["storedActionCount"] as? Int, 8)
        XCTAssertEqual(proof["actionsEqualUnsigned"] as? Bool, true)
        XCTAssertEqual(proof["exactNameUnique"] as? Bool, true)
        XCTAssertEqual(proof["queryOnly"] as? Bool, true)
        XCTAssertEqual(proof["sourceSQLWrites"] as? Int, 0)
        XCTAssertEqual(proof["unsignedSHA256"] as? String, "7faeac58da2a47f2d1617f92935261a1f29a6d5f3596ba77504b0e8c2208e2ab")
        XCTAssertEqual(proof["signedSHA256"] as? String, "e2a34e797815d22171d2cf3fc7e4e42ec64f69bb77b3a8098820b5ceb77d293b")
        let observed = try XCTUnwrap(ISO8601DateFormatter().date(from: try XCTUnwrap(proof["observedUTC"] as? String)))
        XCTAssertTrue((0...120).contains(Date().timeIntervalSince(observed)))
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Automation").count, 1)
        let label = "When I get a notification from Cherri QA Receiver, " + name
        let rows = shortcuts.switches.matching(NSPredicate(format: "label == %@", label)).allElementsBoundByIndex
        XCTAssertEqual(rows.count, 1)
        let row = try XCTUnwrap(rows.first)
        XCTAssertEqual(row.staticTexts.matching(NSPredicate(format: "label == %@", name)).count, 1)
        let toggles = row.switches.matching(NSPredicate(format: "label == 'Automation Toggle'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(toggles.count, 1)
        let toggle = try XCTUnwrap(toggles.first)
        XCTAssertEqual(toggle.value as? String, "0")
        _ = try capture("native-before-notification-toggle", shortcuts: shortcuts, directory: directory, name: name)
        toggle.tap()
        _ = try capture("native-after-notification-toggle", shortcuts: shortcuts, directory: directory, name: name)
        try JSONSerialization.data(withJSONObject: [
            "shortcutName": name, "nativeToggleTapped": true,
            "nativeToggleValueAfterTap": (toggle.value as? String) ?? "",
            "activationConfirmed": false, "automaticTriggerVerified": false,
            "nativePlayRequested": false, "sourceNotificationScheduledByThisTest": false,
            "observedUTC": ISO8601DateFormatter().string(from: Date())
        ], options: [.prettyPrinted, .sortedKeys])
        .write(to: directory.appendingPathComponent("toggle-observation.json"), options: .withoutOverwriting)
    }


    /// Scoped diagnostics using actual app transitions and Apple's native toggles.
    /// Existing strict import failures remain unchanged and no shortcut Play is used.
    func testObserveGenuineAppOpenCloseEvents() throws {
        continueAfterFailure = false
        executionTimeAllowance = 210
        let environment = ProcessInfo.processInfo.environment
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let proofURL = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_ACTIVATION_PRECONDITION"]))
        let proof = try XCTUnwrap(JSONSerialization.jsonObject(with: Data(contentsOf: proofURL)) as? [String: Any])
        XCTAssertEqual(proof["compilerSource"] as? String, "ed1c242afe3c9150ae667d85297c7df1eac6cd9d")
        XCTAssertEqual(proof["queryOnly"] as? Bool, true)
        XCTAssertEqual(proof["sourceSQLWrites"] as? Int, 0)
        let observed = try XCTUnwrap(ISO8601DateFormatter().date(from: try XCTUnwrap(proof["observedUTC"] as? String)))
        XCTAssertTrue((0...120).contains(Date().timeIntervalSince(observed)))
        let records = try XCTUnwrap(proof["records"] as? [[String: Any]])
        let specs: [(String, Int, String, Int)] = [
            ("cherri-stage1-app-open-ed1c242a-20261130", 8, "AEF272A4-096F-4086-B222-A366F108CD21", 3),
            ("cherri-stage1-app-close-ed1c242a-20261130", 9, "7E24051D-F84D-48CF-97D7-47C24D55609E", 3),
            ("cherri-stage1-input-ed1c242a-20261130", 7, "4C3E2880-691B-4FA3-A939-B7818FE65E44", 8)]
        XCTAssertEqual(records.count, specs.count)
        for spec in specs {
            let matches = records.filter { $0["name"] as? String == spec.0 }
            XCTAssertEqual(matches.count, 1)
            let record = try XCTUnwrap(matches.first)
            XCTAssertEqual(record["rowId"] as? Int, spec.1)
            XCTAssertEqual(record["workflowUUID"] as? String, spec.2)
            XCTAssertEqual(record["storedActionCount"] as? Int, spec.3)
            XCTAssertEqual(record["actionsEqualUnsigned"] as? Bool, true)
            XCTAssertEqual(record["exactNameUnique"] as? Bool, true)
            XCTAssertEqual(record["artifactHashesVerified"] as? Bool, true)
        }
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        let receiver = XCUIApplication(bundleIdentifier: "org.cherrilang.qa.Receiver")
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        var timeline: [[String: Any]] = []
        func append(_ stage: String, _ fields: [String: Any] = [:]) throws {
            var row = fields
            row["stage"] = stage
            row["observedUTC"] = ISO8601DateFormatter().string(from: Date())
            row["uptime"] = ProcessInfo.processInfo.systemUptime
            timeline.append(row)
            try JSONSerialization.data(withJSONObject: timeline, options: [.prettyPrinted, .sortedKeys])
                .write(to: directory.appendingPathComponent("timeline.json"), options: .atomic)
        }
        func toggle(name: String, rowLabel: String, from: String, to: String, upward: Bool, stage: String) throws {
            XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Automation").count, 1)
            for page in 0..<6 {
                let rows = shortcuts.switches.matching(NSPredicate(format: "label == %@", rowLabel))
                    .allElementsBoundByIndex
                XCTAssertLessThanOrEqual(rows.count, 1)
                if let row = rows.first, row.isHittable {
                    XCTAssertEqual(row.staticTexts.matching(NSPredicate(format: "label == %@", name)).count, 1)
                    let controls = row.switches.matching(NSPredicate(format: "label == 'Automation Toggle'"))
                        .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
                    XCTAssertLessThanOrEqual(controls.count, 1)
                    if let control = controls.first {
                    XCTAssertEqual(control.value as? String, from)
                    _ = try capture(stage + "-before", shortcuts: shortcuts, directory: directory, name: name)
                    if from != to { control.tap() }
                    XCTAssertEqual(control.value as? String, to)
                    _ = try capture(stage + "-after", shortcuts: shortcuts, directory: directory, name: name)
                    try append(stage, ["name": name, "rowLabel": rowLabel, "nativeBefore": from, "nativeAfter": to])
                    return
                    }
                }
                _ = try capture(stage + "-search-" + String(page), shortcuts: shortcuts, directory: directory, name: name)
                if page < 5 { if upward { shortcuts.swipeUp() } else { shortcuts.swipeDown() } }
            }
            XCTFail("Exact requested automation row could not be reached")
        }
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let open = specs[0].0
        let close = specs[1].0
        let notification = specs[2].0
        XCTAssertEqual(proof["recoverPartialOpenRun"] as? String, "47f5adc9a1867a9fa8947a7430c7f92d753cf0f9")
        try toggle(name: open, rowLabel: "When Cherri QA Receiver is opened, " + open,
                   from: "1", to: "0", upward: false, stage: "recover-partial-open")
        try toggle(name: close, rowLabel: "When Cherri QA Receiver is closed, " + close,
                   from: "1", to: "0", upward: false, stage: "recover-partial-close")
        try toggle(name: open, rowLabel: "When Cherri QA Receiver is opened, " + open,
                   from: "0", to: "1", upward: false, stage: "enable-open")
        try toggle(name: close, rowLabel: "When Cherri QA Receiver is closed, " + close,
                   from: "0", to: "1", upward: false, stage: "enable-close")
        try toggle(name: notification, rowLabel: "When I get a notification from Cherri QA Receiver, " + notification,
                   from: "0", to: "0", upward: true, stage: "verify-completed-notification-off")
        func observe(_ stage: String) throws {
            let end = Date().addingTimeInterval(45)
            var index = 0
            while Date() < end {
                for (name, app) in [("springboard", springboard), ("receiver", receiver), ("shortcuts", shortcuts)]
                    where app.state == .runningForeground {
                    _ = try capture(stage + "-" + String(index) + "-" + name,
                                    shortcuts: app, directory: directory, name: open + " | " + close)
                }
                index += 1
                Thread.sleep(forTimeInterval: 3)
            }
        }
        try append("before-open-app", ["receiverState": receiver.state.rawValue, "shortcutsState": shortcuts.state.rawValue])
        XCUIDevice.shared.press(.home)
        let icons = springboard.icons.matching(NSPredicate(format: "label == 'Cherri QA Receiver'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(icons.count, 1)
        _ = try capture("native-home-before-app-icon", shortcuts: springboard, directory: directory, name: open)
        try XCTUnwrap(icons.first).tap()
        XCTAssertTrue(receiver.wait(for: .runningForeground, timeout: 10))
        try append("after-open-app", ["receiverState": receiver.state.rawValue])
        try observe("opened-event")
        try append("before-home-close", ["receiverState": receiver.state.rawValue])
        XCUIDevice.shared.press(.home)
        let backgrounded = XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in
            receiver.state != .runningForeground
        }, object: receiver)
        XCTAssertEqual(XCTWaiter.wait(for: [backgrounded], timeout: 10), .completed)
        try append("after-home-close", ["receiverState": receiver.state.rawValue])
        try observe("closed-event")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        try toggle(name: open, rowLabel: "When Cherri QA Receiver is opened, " + open,
                   from: "1", to: "0", upward: false, stage: "disable-completed-open")
        try toggle(name: close, rowLabel: "When Cherri QA Receiver is closed, " + close,
                   from: "1", to: "0", upward: false, stage: "disable-completed-close")
        try JSONSerialization.data(withJSONObject: [
            "schema": "cherri-native-app-transition-observation/1",
            "names": [open, close], "nativeAppTransitionsPerformed": true,
            "manualShortcutRunRequested": false, "runtimeConsentTapCount": 0,
            "formalAcceptanceGranted": false, "automaticTriggerVerified": false,
            "originalImportFailuresPreserved": true,
            "completedUTC": ISO8601DateFormatter().string(from: Date())
        ], options: [.prettyPrinted, .sortedKeys])
        .write(to: directory.appendingPathComponent("result.original.json"), options: .withoutOverwriting)
    }

    /// Restores only the completed owned entity fixture to its original OFF state.
    func testDisableCompletedEntityNotificationAutomation() throws {
        continueAfterFailure = false
        let environment = ProcessInfo.processInfo.environment
        let profile = try TriggerEntityFixtureProfile.load(environment: environment)
        let name = profile.name
        let proof = try XCTUnwrap(JSONSerialization.jsonObject(with: Data(contentsOf:
            URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_ACTIVATION_PRECONDITION"])))) as? [String: Any])
        XCTAssertEqual(proof["name"] as? String, name)
        XCTAssertEqual(proof["compilerSource"] as? String, profile.compilerSource)
        XCTAssertEqual(proof["rowId"] as? Int, profile.rowId)
        XCTAssertEqual(proof["workflowUUID"] as? String, profile.workflowUUID)
        XCTAssertEqual(proof["storedActionCount"] as? Int, profile.storedActionCount)
        XCTAssertEqual(proof["unsignedSHA256"] as? String, profile.unsignedSHA256)
        XCTAssertEqual(proof["nativeImportBindingSHA256"] as? String, profile.nativeImportBindingSHA256)
        XCTAssertEqual(proof["actionsEqualUnsigned"] as? Bool, true)
        XCTAssertEqual(proof["queryOnly"] as? Bool, true)
        XCTAssertEqual(proof["sourceSQLWrites"] as? Int, 0)
        try profile.requireManifestBinding(proof)
        if profile.isS2 {
            XCTAssertEqual(proof["signedSHA256"] as? String, profile.signedSHA256)
            XCTAssertEqual(proof["exactNameUnique"] as? Bool, true)
            XCTAssertEqual(proof["nativeImportStatus"] as? String, "IMPORTED_BOUND")
            XCTAssertEqual(proof["nativeProbeConfigSHA256"] as? String, profile.nativeProbeConfigSHA256)
            XCTAssertEqual(proof["nativeModelSchema"] as? String, "cherri-native-action-model/2")
            XCTAssertEqual(proof["formalAcceptanceGranted"] as? Bool, false)
        }
        let observed = try XCTUnwrap(ISO8601DateFormatter().date(from: try XCTUnwrap(proof["observedUTC"] as? String)))
        XCTAssertTrue((0...120).contains(Date().timeIntervalSince(observed)))
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Automation").count, 1)
        let rows = shortcuts.switches.matching(NSPredicate(format: "label == %@",
            "When I get a notification from Cherri QA Receiver, " + name)).allElementsBoundByIndex
        XCTAssertEqual(rows.count, 1)
        let row = try XCTUnwrap(rows.first)
        XCTAssertEqual(row.staticTexts.matching(NSPredicate(format: "label == %@", name)).count, 1)
        let toggles = row.switches.matching(NSPredicate(format: "label == 'Automation Toggle'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(toggles.count, 1)
        let toggle = try XCTUnwrap(toggles.first)
        XCTAssertEqual(toggle.value as? String, "1")
        _ = try capture("entity-before-disable", shortcuts: shortcuts, directory: directory, name: name)
        toggle.tap()
        let off = XCTNSPredicateExpectation(predicate: NSPredicate(format: "value == '0'"), object: toggle)
        XCTAssertEqual(XCTWaiter.wait(for: [off], timeout: 10), .completed)
        _ = try capture("entity-after-disable", shortcuts: shortcuts, directory: directory, name: name)
        XCTAssertEqual(toggle.value as? String, "0")
        try JSONSerialization.data(withJSONObject: ["name": name, "nativeBefore": "1", "nativeAfter": "0",
            "observedUTC": ISO8601DateFormatter().string(from: Date()), "runtimeRequested": false,
            "originalFailuresPreserved": true, "formalAcceptanceGranted": false],
            options: [.prettyPrinted, .sortedKeys])
            .write(to: directory.appendingPathComponent("result.original.json"), options: .withoutOverwriting)
    }

    func testObserveCurrentSyntheticSurface() throws {
        continueAfterFailure = false
        let environment = ProcessInfo.processInfo.environment
        let name = try XCTUnwrap(environment["CHERRI_TRIGGER_INSPECT_NAME"])
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        _ = try capture("current-shortcuts", shortcuts: shortcuts, directory: directory, name: name)
        _ = try capture("current-springboard", shortcuts: XCUIApplication(bundleIdentifier: "com.apple.springboard"),
                        directory: directory, name: name)
    }

    func testObserveNativeControlExportOptions() throws {
        continueAfterFailure = false
        let name = "cherri-native-text-control-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let title = shortcuts.descendants(matching: .any).matching(identifier: "LP.CaptionBar.TopCaption").allElementsBoundByIndex
        XCTAssertEqual(title.count, 1)
        XCTAssertEqual(try XCTUnwrap(title.first).label, name)
        let options = shortcuts.buttons.matching(NSPredicate(format: "label == 'Options '")).allElementsBoundByIndex
            .filter { $0.exists && $0.isHittable }
        XCTAssertEqual(options.count, 1)
        try XCTUnwrap(options.first).tap()
        _ = try capture("native-control-share-options", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testSelectNativeControlFileExport() throws {
        continueAfterFailure = false
        let name = "cherri-native-text-control-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Options").count, 1)
        let files = shortcuts.staticTexts.matching(NSPredicate(format: "label == 'File'")).allElementsBoundByIndex
            .filter { $0.exists && $0.isHittable }
        XCTAssertEqual(files.count, 1)
        try XCTUnwrap(files.first).tap()
        _ = try capture("native-control-file-options", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testObserveNativeFileShareDestinations() throws {
        continueAfterFailure = false
        let name = "cherri-native-text-control-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Options").count, 1)
        let close = shortcuts.buttons.matching(NSPredicate(format: "label == 'close'")).allElementsBoundByIndex
            .filter { $0.exists && $0.isHittable }
        XCTAssertEqual(close.count, 1)
        try XCTUnwrap(close.first).tap()
        let save = shortcuts.descendants(matching: .any).matching(NSPredicate(format: "label == 'Save to Files'"))
        _ = save.firstMatch.waitForExistence(timeout: 15)
        _ = try capture("native-file-share-destinations", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testReturnFromNativeControlShareToLibrary() throws {
        continueAfterFailure = false
        let name = "cherri-native-text-control-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        _ = try capture("native-share-before-dismiss", shortcuts: shortcuts, directory: directory, name: name)
        let dismiss = shortcuts.descendants(matching: .any).matching(identifier: "PopoverDismissRegion").allElementsBoundByIndex
            .filter { $0.exists && $0.isHittable }
        XCTAssertLessThanOrEqual(dismiss.count, 1)
        if let overlay = dismiss.first {
            overlay.tap()
            let disappeared = XCTNSPredicateExpectation(predicate: NSPredicate(format: "exists == false"),
                object: shortcuts.descendants(matching: .any).matching(identifier: "PopoverDismissRegion").firstMatch)
            XCTAssertEqual(XCTWaiter.wait(for: [disappeared], timeout: 10), .completed)
        }
        _ = try capture("native-share-after-dismiss", shortcuts: shortcuts, directory: directory, name: name)
        let back = shortcuts.navigationBars.matching(identifier: name).buttons.matching(identifier: "BackButton")
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(back.count, 1, "Require the unique visible Back control belonging to this native control")
        try XCTUnwrap(back.first).tap()
        let cell = shortcuts.cells.matching(NSPredicate(format: "label == %@ OR label BEGINSWITH %@", name, name + ", "))
        XCTAssertTrue(cell.firstMatch.waitForExistence(timeout: 10))
        XCTAssertEqual(cell.count, 1)
        _ = try capture("native-library-before-compiled-fixtures", shortcuts: shortcuts, directory: directory, name: name)
    }

    func testObserveCurrentCompiledPlainRun() throws {
        continueAfterFailure = false
        let name = "cherri-stage1-plain-20261130"
        let marker = "CHERRI_QA_COMPILED_TEXT_7A193AC8"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let namedBars = shortcuts.navigationBars.matching(identifier: name)
        XCTAssertGreaterThanOrEqual(namedBars.count, 1)
        let editor = namedBars.buttons.matching(NSPredicate(format: "label == 'Editor'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertLessThanOrEqual(editor.count, 1)
        if let button = editor.first { button.tap() }
        let before = try capture("compiled-plain-before-play", shortcuts: shortcuts, directory: directory, name: name)
        func contains(_ snapshot: XCUIElementSnapshot, _ text: String) -> Bool {
            snapshot.label.contains(text) || (snapshot.value as? String)?.contains(text) == true ||
                snapshot.children.contains { contains($0, text) }
        }
        XCTAssertTrue(contains(before, marker), "Require the exact compiler output argument before this manual diagnostic")
        let play = shortcuts.buttons.matching(NSPredicate(format: "label == 'play'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(play.count, 1)
        var receipt: [String: Any] = [
            "schema": "cherri-native-manual-play-diagnostic/1",
            "shortcutName": name, "compilerCommitSha": "7a193ac89d663dabd748711302cdc5aadd7ed1f5",
            "expectedNativeRecordUUID": "AD426665-BD4E-4536-88FA-8FA7E09ADBB0",
            "componentImportGate": "FAIL_LIBRARY_STORED_ACTIONS",
            "formalAcceptanceGranted": false, "automaticTriggerVerified": false,
            "outputVerified": false, "sourceEditInvoked": false,
            "playTapRequestedUTC": ISO8601DateFormatter().string(from: Date())
        ]
        try JSONSerialization.data(withJSONObject: receipt, options: [.prettyPrinted, .sortedKeys])
            .write(to: directory.appendingPathComponent("play-intent.json"), options: .withoutOverwriting)
        try XCTUnwrap(play.first).tap()
        receipt["playTapReturnedUTC"] = ISO8601DateFormatter().string(from: Date())
        receipt["playTapReturned"] = true
        try JSONSerialization.data(withJSONObject: receipt, options: [.prettyPrinted, .sortedKeys])
            .write(to: directory.appendingPathComponent("play-observation.json"), options: .withoutOverwriting)
        _ = try capture("compiled-plain-after-play", shortcuts: shortcuts, directory: directory,
                        name: name, runtimeRequested: true)
    }

    func testChooseNativeControlLocalFileExport() throws {
        continueAfterFailure = false
        let name = "cherri-native-text-control-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_TRIGGER_INSPECT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        let titles = shortcuts.descendants(matching: .any).matching(identifier: "LP.CaptionBar.TopCaption")
            .allElementsBoundByIndex.filter { $0.exists }
        XCTAssertEqual(titles.count, 1)
        XCTAssertEqual(try XCTUnwrap(titles.first).label, name)
        let options = shortcuts.buttons.matching(NSPredicate(format: "label == 'Options '"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(options.count, 1)
        try XCTUnwrap(options.first).tap()
        let file = shortcuts.staticTexts.matching(NSPredicate(format: "label == 'File'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(file.count, 1)
        try XCTUnwrap(file.first).tap()
        _ = try capture("native-control-local-file-options", shortcuts: shortcuts, directory: directory, name: name)
        let close = shortcuts.buttons.matching(NSPredicate(format: "label == 'close'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(close.count, 1)
        try XCTUnwrap(close.first).tap()
        let saveQuery = shortcuts.staticTexts.matching(NSPredicate(format: "label == 'Save to Files'"))
        XCTAssertTrue(saveQuery.firstMatch.waitForExistence(timeout: 15))
        _ = try capture("native-control-save-to-files", shortcuts: shortcuts, directory: directory, name: name)
        let save = saveQuery.allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(save.count, 1)
        try XCTUnwrap(save.first).tap()
        _ = try capture("native-control-save-picker", shortcuts: shortcuts, directory: directory, name: name)
    }

}
