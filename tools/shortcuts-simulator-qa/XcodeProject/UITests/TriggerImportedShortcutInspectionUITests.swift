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
    private func capture(_ stage: String, shortcuts: XCUIApplication, directory: URL, name: String) throws -> XCUIElementSnapshot {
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
            "runtimeRequested": false, "nodes": nodes], options: [.prettyPrinted, .sortedKeys])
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
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { $0.identifier.contains(name) }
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
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { $0.identifier.contains(name) }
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
        let bars = shortcuts.navigationBars.allElementsBoundByIndex.filter { $0.identifier.contains(name) }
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

}
