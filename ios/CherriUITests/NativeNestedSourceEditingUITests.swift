import XCTest

final class NativeNestedSourceEditingUITests: XCTestCase {
    private let original = "// Preserve this comment\nwait(9)\nif true { wait(11) }\nwait(7)\n"
    private var app: XCUIApplication!
    private var language = "en"

    private func wait(_ seconds: TimeInterval = 8, _ condition: @escaping () -> Bool) -> Bool {
        XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in condition() },
                                                     object: nil)], timeout: seconds) == .completed
    }

    private func visible(_ query: XCUIElementQuery) -> XCUIElement? {
        let elements = query.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
        guard let first = elements.first,
              elements.allSatisfy({ $0.frame == first.frame && $0.label == first.label }) else { return nil }
        return elements.last
    }

    private func attach(_ name: String) {
        for attachment in [XCTAttachment(screenshot: app.screenshot()), XCTAttachment(string: app.debugDescription)] {
            attachment.name = name
            attachment.lifetime = .keepAlways
            add(attachment)
        }
    }

    override func tearDownWithError() throws {
        if app != nil {
            attach("Final native editing state")
            app.terminate()
        }
    }

    private func launch(_ language: String) {
        self.language = language
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(\(language))",
                               "-AppleLocale", language == "he" ? "he_IL" : "en_US",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')", "-Cherri.livePreview", "NO"]
        app.launch()
    }

    private func button(_ identifier: String, deadline: TimeInterval? = nil) throws -> XCUIElement {
        let end = min(deadline ?? .infinity, ProcessInfo.processInfo.systemUptime + 8)
        let toolbarTitles = ["buildButton": "Build", "workspaceOptionsButton": "Options",
                             "workspaceDisplayModeMenu": language == "he" ? "תצוגת העורך" : "Workspace View"]
        func current() -> XCUIElement? {
            if identifier == "workspaceOptionsButton",
               let value = visible(app.descendants(matching: .any).matching(identifier: identifier)) { return value }
            if let value = visible(app.buttons.matching(NSPredicate(format: "identifier == %@ OR label == %@", identifier, identifier))) { return value }
            guard let title = toolbarTitles[identifier] else { return nil }
            return visible(app.descendants(matching: .any).matching(NSPredicate(format: "label == %@", title)))
        }
        func overflow() -> XCUIElement? {
            visible(app.navigationBars.buttons.matching(identifier: "OverflowBarButtonItem"))
                ?? visible(app.navigationBars.buttons.matching(NSPredicate(format: "label == %@", "More")))
        }
        if toolbarTitles[identifier] != nil, current() == nil {
            guard wait(max(0, end - ProcessInfo.processInfo.systemUptime), {
                current() != nil || overflow() != nil
            }), ProcessInfo.processInfo.systemUptime < end else {
                XCTFail("Missing production toolbar action: \(identifier)")
                throw CocoaError(.userCancelled)
            }
            if current() == nil { try XCTUnwrap(overflow()).tap() }
        }
        guard wait(max(0, end - ProcessInfo.processInfo.systemUptime), { current() != nil }),
              ProcessInfo.processInfo.systemUptime < end else {
            XCTFail("Missing unique visible button: \(identifier)")
            throw CocoaError(.userCancelled)
        }
        return try XCTUnwrap(current())
    }

    private func selectPane(_ mode: String) throws {
        let end = ProcessInfo.processInfo.systemUptime + 8
        let titles = mode == "code" ? ["Code", "קוד"] : ["Preview", "תצוגה מקדימה"]
        let segments = app.segmentedControls.buttons.matching(NSPredicate(
            format: "identifier IN %@ OR label IN %@", titles as NSArray, titles as NSArray))
        if let segment = visible(segments) { segment.tap(); return }
        try button("workspaceDisplayModeMenu", deadline: end).tap()
        try button("workspaceMode_\(mode)", deadline: end).tap()
    }

    private func expectSource(_ expected: String) throws {
        let editor = app.textViews["cherriCodeEditor"]
        guard wait(12, {
            guard let value = editor.value as? String else { return false }
            return value.utf16.elementsEqual(expected.utf16)
        }) else {
            attach("Unexpected authored source")
            XCTFail("The visible source must match every original UTF-16 unit")
            throw CocoaError(.fileReadCorruptFile)
        }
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

    private func openActualLocalFolder(deadline: TimeInterval) throws {
        let editor = app.textViews["cherriCodeEditor"]
        let folder = app.otherElements.matching(NSPredicate(
            format: "identifier BEGINSWITH %@ AND identifier CONTAINS %@ AND identifier ENDSWITH %@",
            "DOC.browsingRoot Source: ", "com.apple.FileProvider.LocalStorage", "Title: Cherri"
        )).firstMatch
        func ready() -> Bool {
            (editor.exists && editor.isHittable) || (folder.exists && folder.isHittable)
        }
        if ready() { return }
        let fileView = app.collectionViews["File View"]
        let container = fileView.cells.matching(identifier: "Cherri, Container")
        let localDevice = app.cells.matching(identifier: "DOC.sidebar.item.On My iPhone")
        XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) {
            ready() || self.fileThumbnailTarget(container, in: fileView) != nil
                || self.visible(localDevice) != nil
        }, "The actual local destination must be visible")
        if ready() { return }
        if fileThumbnailTarget(container, in: fileView) == nil {
            try XCTUnwrap(visible(localDevice)).tap()
        }
        XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) {
            ready() || self.fileThumbnailTarget(container, in: fileView) != nil
        }, "The exact local Cherri folder thumbnail must be available")
        if ready() { return }

        // The filename triggers rename. Only the thumbnail opens the item.
        let target = try XCTUnwrap(fileThumbnailTarget(container, in: fileView))
        XCTAssertLessThan(ProcessInfo.processInfo.systemUptime, deadline)
        target.cell.coordinate(withNormalizedOffset: target.point).tap()
        XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) { ready() },
                      "The actual local Cherri folder must open")
    }

    private func prepareDocument(hebrew: Bool) throws {
        continueAfterFailure = false
        app = XCUIApplication()
        launch("en")
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        let editor = app.textViews["cherriCodeEditor"]

        let browse = app.tabBars["DOC.browsingModeTabBar"].buttons["Browse"]
        XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) {
            (editor.exists && editor.isHittable) || (browse.exists && browse.isHittable)
        })
        // A restored document can belong to an earlier test. Create a fresh one before typing.
        if editor.exists {
            try button("BackButton", deadline: deadline).tap()
            XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) {
                !editor.exists && browse.exists && browse.isHittable
            })
        }
        if !browse.isSelected {
            browse.tap()
            XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) {
                browse.isSelected
            }, "The actual system Browse tab must become selected")
        }
        try openActualLocalFolder(deadline: deadline)
        XCTAssertTrue(CherriLocalDocumentBrowserStartup.prepare(app, deadline: deadline))

        let creation = app.cells.matching(identifier: "Create Document")
        XCTAssertTrue(wait(min(16, max(0, deadline - ProcessInfo.processInfo.systemUptime))) {
            self.visible(creation) != nil
        })
        try XCTUnwrap(visible(creation)).tap()
        XCTAssertTrue(editor.waitForExistence(timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime)))
        XCTAssertTrue(editor.isHittable)
        XCTAssertEqual(editor.value as? String, "")
        editor.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        editor.typeText(original)
        try expectSource(original)
        if hebrew {
            try buildAndShowPreview()
            try selectPane("code")
            try expectSource(original)
            XCUIDevice.shared.press(.home)
            XCTAssertTrue(wait(5) {
                self.app.state == .runningBackground || self.app.state == .runningBackgroundSuspended
            })
            app.activate()
            try expectSource(original)
            attach("Original document after ordinary background lifecycle")
            let documentName = try XCTUnwrap(app.navigationBars.allElementsBoundByAccessibilityElement
                .first(where: { $0.exists && $0.isHittable })).identifier
            XCTAssertFalse(documentName.isEmpty)
            app.terminate()
            launch("he")
            let reopenDeadline = ProcessInfo.processInfo.systemUptime + 28
            let fileView = app.collectionViews["File View"]
            let savedDocument = fileView.cells.matching(identifier: "\(documentName), cherri")

            func savedDocumentTarget() -> (cell: XCUIElement, point: CGVector)? {
                fileThumbnailTarget(savedDocument, in: fileView)
            }
            func editorVisible() -> Bool {
                let field = app.textViews["cherriCodeEditor"]
                return field.exists && field.isHittable
            }
            XCTAssertTrue(wait(max(0, reopenDeadline - ProcessInfo.processInfo.systemUptime)) {
                editorVisible() || (fileView.exists && fileView.isHittable)
            }, "The actual document browser or editor must be available")

            while !editorVisible(), savedDocumentTarget() == nil,
                  ProcessInfo.processInfo.systemUptime < reopenDeadline {
                guard fileView.exists && fileView.isHittable else { break }
                fileView.swipeUp()
            }
            if !editorVisible() {
                XCTAssertTrue(ProcessInfo.processInfo.systemUptime < reopenDeadline)
                attach("Exact saved document before Hebrew reopening")
                let target = try XCTUnwrap(savedDocumentTarget(),
                                           "The exact saved document and its thumbnail must be visible")
                target.cell.coordinate(withNormalizedOffset: target.point).tap()
            }
            XCTAssertTrue(wait(max(0, reopenDeadline - ProcessInfo.processInfo.systemUptime)) {
                editorVisible()
            }, "Opening the exact saved document must restore its source")
            XCTAssertEqual(try XCTUnwrap(visible(app.navigationBars)).identifier, documentName)
            try expectSource(original)
        }
    }

    private func buildAndShowPreview() throws {
        let build = try button("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        XCTAssertTrue(app.staticTexts["compiledStatusText"].waitForExistence(timeout: 15))
        try selectPane("preview")
        XCTAssertTrue(app.scrollViews["nativeShortcutPreview"].waitForExistence(timeout: 8))
        XCTAssertFalse(app.webViews.firstMatch.exists)
    }

    private func reveal(_ identifier: String) throws -> XCUIElement {
        let query = app.buttons.matching(identifier: identifier)
        let preview = app.scrollViews["nativeShortcutPreview"]
        for _ in 0..<6 {
            if let found = visible(query) { return found }
            XCTAssertTrue(preview.exists)
            preview.swipeUp()
        }
        attach("Missing expected source-bound native control")
        XCTFail("Missing source-bound native control: \(identifier)")
        throw CocoaError(.userCancelled)
    }

    private func history(_ identifier: String, expected: String) throws {
        let title = identifier == "undoSourceButton"
            ? (language == "he" ? "ביטול עריכת הקוד" : "Undo Source Edit")
            : (language == "he" ? "ביצוע מחדש של עריכת הקוד" : "Redo Source Edit")

        func currentHistoryButton() -> XCUIElement? {
            // The system menu can expose a history action as either a button or static text.
            visible(app.descendants(matching: .any).matching(identifier: identifier))
        }
        let options = try button("workspaceOptionsButton")
        let throughSystemOverflow = options.identifier != "workspaceOptionsButton"
        options.tap()
        if throughSystemOverflow {
            let toolbarOptions = app.navigationBars.descendants(matching: .any).matching(identifier: "workspaceOptionsButton")
            XCTAssertTrue(wait(4) { self.visible(toolbarOptions) != nil })
            try XCTUnwrap(visible(toolbarOptions)).tap()
        }
        attach("Actual source-history menu for \(identifier)")
        let ready = wait(8) { currentHistoryButton() != nil }
        if !ready {
            let details = "Any type query:\n" + app.descendants(matching: .any).matching(identifier: identifier).debugDescription
                + "\nButton query:\n" + app.buttons.matching(identifier: identifier).debugDescription
                + "\nStaticText query:\n" + app.staticTexts.matching(identifier: identifier).debugDescription
            let diagnostic = XCTAttachment(string: details)
            diagnostic.name = "Observed system-menu automation queries"
            diagnostic.lifetime = .keepAlways
            add(diagnostic)
        }
        XCTAssertTrue(ready)
        let control = try XCTUnwrap(currentHistoryButton())
        XCTAssertEqual(control.label, title)
        XCTAssertTrue(control.isEnabled)
        XCTAssertTrue(control.isHittable)
        control.tap()
        try expectSource(expected)
        XCTAssertTrue(wait { !self.app.staticTexts["compiledStatusText"].exists },
                      "Changing source history must invalidate the old compiled preview")
    }

    func testEnglishGroupDuplicationAndSourceHistoryUseActualApp() throws {
        try prepareDocument(hebrew: false)
        try buildAndShowPreview()

        // The generated Number precedes the If, putting the nested Wait at index 3.
        try reveal("nativeActionOptions_2").tap()
        try button("Duplicate").tap()
        try selectPane("code")
        let doubled = original.replacingOccurrences(of: "if true { wait(11) }\n",
                                                     with: "if true { wait(11) }\nif true { wait(11) }\n")
        try expectSource(doubled)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists,
                      "A structural edit publishes only after the original compiler and graph proof")
        attach("Exact source after real group duplication")
        try history("undoSourceButton", expected: original)
        try history("redoSourceButton", expected: doubled)
        try buildAndShowPreview()
        XCTAssertFalse(app.webViews.firstMatch.exists)
        attach("Native duplicated control groups after rebuilding")
    }

    func testHebrewNestedCardParameterAndSourceHistoryUseActualApp() throws {
        try prepareDocument(hebrew: true)
        try buildAndShowPreview()
        let control = try reveal("nativeSourceAction_3")
        XCTAssertEqual(control.label, "עריכת פרמטרי הסקריפט")
        control.tap()
        let inputs = app.descendants(matching: .any).matching(identifier: "nativeSourceScalarInput")
        XCTAssertTrue(wait { self.visible(inputs) != nil })
        let input = try XCTUnwrap(visible(inputs))
        XCTAssertEqual(input.value as? String, "11")
        attach("Hebrew nested parameter before editing")
        input.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        input.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 2) + "23")
        XCTAssertTrue(wait { (input.value as? String) == "23" })
        try button("nativeSourceSave").tap()
        XCTAssertTrue(wait(15) { !self.app.descendants(matching: .any).matching(identifier: "nativeSourceScalarInput").firstMatch.exists },
                      "The source editor dismisses after successful compilation")
        try selectPane("code")
        let edited = original.replacingOccurrences(of: "wait(11)", with: "wait(23)")
        try expectSource(edited)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists)
        attach("Hebrew source after actual nested parameter transaction")
        try history("undoSourceButton", expected: original)
        try history("redoSourceButton", expected: edited)
        try buildAndShowPreview()
        XCTAssertEqual(try reveal("nativeSourceAction_3").label, "עריכת פרמטרי הסקריפט")
        XCTAssertFalse(app.webViews.firstMatch.exists)
        attach("Hebrew native source-bound preview")
    }
}
