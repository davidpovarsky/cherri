import XCTest

/// Next-wave selection, catalog and edge-scroll interaction acceptance.
/// Document/browser helpers match the frozen existing QA implementation.
/// This class is authored independently; execution evidence is required.
/// Source is typed through the real editor; there is no compiler or app-state injection.
final class NativeSelectionCatalogUITests: XCTestCase {
    private var original = "// Preserve this comment\nwait(9)\nif true {\n  wait(11)\n  wait(12)\n}\nwait(7)\n"
    private var app: XCUIApplication!
    private var language = "en"

    private func wait(_ seconds: TimeInterval = 8, _ condition: @escaping () -> Bool) -> Bool {
        XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in condition() },
                                                     object: nil)], timeout: seconds) == .completed
    }

    private func visible(_ query: XCUIElementQuery) -> XCUIElement? {
        let elements = query.allElementsBoundByAccessibilityElement.filter { $0.exists && $0.isHittable }
        guard let first = elements.first else { return nil }
        if elements.count == 1 { return first }
        let frame = first.frame
        let label = first.label
        guard elements.dropFirst().allSatisfy({ $0.frame == frame && $0.label == label }) else { return nil }
        return elements.last
    }

    private func waitForStartup(deadline: TimeInterval, _ observe: @escaping () -> Bool) -> Bool {
        func currentObservation() -> Bool {
            guard ProcessInfo.processInfo.systemUptime < deadline else { return false }
            return observe() && ProcessInfo.processInfo.systemUptime < deadline
        }
        // Reuse the first successful observation, as the shared browser helper
        // does, instead of registering a second poll for an already ready control.
        if currentObservation() { return true }
        return wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), currentObservation)
            && ProcessInfo.processInfo.systemUptime < deadline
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

    private func launch(_ language: String, livePreview: Bool = false) throws {
        try CherriNativeUICell.applyAppearance()
        self.language = language
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(\(language))",
                               "-AppleLocale", language == "he" ? "he_IL" : "en_US",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')", "-Cherri.livePreview", livePreview ? "YES" : "NO"]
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
            let actual = XCTAttachment(string: editor.value as? String ?? "<no source value>")
            actual.name = "Actual complete authored source at mismatch"
            actual.lifetime = .keepAlways
            add(actual)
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

    private func observedLocalCreation() -> XCUIElement? {
        // The native browser can label its local root "On My iPhone" or
        // "On My iPad" while its current folder menu is Cherri. Keep all three
        // proofs together and return the creation control already observed here.
        let local = app.otherElements.matching(NSPredicate(
            format: "identifier BEGINSWITH %@",
            "DOC.browsingRoot Source: com.apple.FileProvider.LocalStorage, Title: "
        )).firstMatch
        let menu = app.buttons.matching(NSPredicate(format: "label == %@", "Cherri, Actions Menu"))
        guard local.exists, local.isHittable, visible(menu) != nil else { return nil }
        return visible(app.collectionViews["File View"].cells.matching(identifier: "Create Document"))
    }

    private func openActualLocalFolder(deadline: TimeInterval) throws
        -> (editor: Bool, creation: XCUIElement?) {
        let editor = app.textViews["cherriCodeEditor"]
        let folder = app.otherElements.matching(NSPredicate(
            format: "identifier BEGINSWITH %@ AND identifier CONTAINS %@ AND identifier ENDSWITH %@",
            "DOC.browsingRoot Source: ", "com.apple.FileProvider.LocalStorage", "Title: Cherri"
        )).firstMatch
        var editorReady = false
        var creation: XCUIElement?
        func ready() -> Bool {
            creation = nil
            editorReady = editor.exists && editor.isHittable
            if editorReady { return true }
            if folder.exists && folder.isHittable { return true }
            creation = observedLocalCreation()
            return creation != nil
        }
        let fileView = app.collectionViews["File View"]
        let container = fileView.cells.matching(identifier: "Cherri, Container")
        let localDevice = app.cells.matching(NSPredicate(
            format: "identifier IN %@",
            ["DOC.sidebar.item.On My iPhone", "DOC.sidebar.item.On My iPad"] as NSArray
        ))
        var destinationReady = false
        var containerTarget: (cell: XCUIElement, point: CGVector)?
        var localDeviceControl: XCUIElement?
        XCTAssertTrue(waitForStartup(deadline: deadline) {
            destinationReady = ready()
            if destinationReady { return true }
            containerTarget = self.fileThumbnailTarget(container, in: fileView)
            if containerTarget != nil { return true }
            localDeviceControl = self.visible(localDevice)
            return localDeviceControl != nil
        }, "The actual local destination must be visible")
        if destinationReady { return (editorReady, creation) }
        if containerTarget == nil {
            let control = try XCTUnwrap(localDeviceControl)
            XCTAssertLessThan(ProcessInfo.processInfo.systemUptime, deadline)
            control.tap()
            localDeviceControl = nil
            // A real navigation transition invalidates the previous observation.
            XCTAssertTrue(waitForStartup(deadline: deadline) {
                destinationReady = ready()
                if destinationReady { return true }
                containerTarget = self.fileThumbnailTarget(container, in: fileView)
                return containerTarget != nil
            }, "The exact local Cherri folder thumbnail must be available")
        }
        if destinationReady { return (editorReady, creation) }
        // UI14 recorded a real filename tap without folder navigation. Keep
        // the observed thumbnail opening region and its original viewport proof.
        let target = try XCTUnwrap(containerTarget)
        XCTAssertLessThan(ProcessInfo.processInfo.systemUptime, deadline)
        target.cell.coordinate(withNormalizedOffset: target.point).tap()
        containerTarget = nil
        XCTAssertTrue(waitForStartup(deadline: deadline) { ready() },
                      "The actual local Cherri folder must open")
        return (editorReady, creation)
    }

    private func prepareDocument(hebrew: Bool, livePreview: Bool = false) throws {
        continueAfterFailure = false
        app = XCUIApplication()
        try launch("en", livePreview: livePreview)
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        let editor = app.textViews["cherriCodeEditor"]
        // UI02 spent its startup budget repeatedly resolving the same two
        // same-frame Browse buttons. Keep the successful control until the tap.
        let browse = app.buttons.matching(NSPredicate(format: "label == %@", "Browse"))
        var restoredEditor = false
        var browseControl: XCUIElement?
        XCTAssertTrue(waitForStartup(deadline: deadline) {
            restoredEditor = editor.exists && editor.isHittable
            if restoredEditor { return true }
            browseControl = self.visible(browse)
            return browseControl != nil
        })
        if !restoredEditor {
            let observedBrowse = try XCTUnwrap(browseControl)
            if !observedBrowse.isSelected {
                observedBrowse.tap()
                browseControl = nil
                XCTAssertTrue(waitForStartup(deadline: deadline) {
                    self.visible(browse)?.isSelected == true
                }, "The actual system Browse tab must become selected")
            }
        }
        let destination = try openActualLocalFolder(deadline: deadline)
        XCTAssertLessThan(ProcessInfo.processInfo.systemUptime, deadline)
        var editorReady = destination.editor
        var creationControl = destination.creation
        if !editorReady, creationControl == nil {
            XCTAssertTrue(CherriLocalDocumentBrowserStartup.prepare(app, deadline: deadline))
        }
        // The local-provider/menu/creation proof above already resolved the
        // exact native cell. Observe again only when it was not yet available.
        if !editorReady, creationControl == nil {
            let creation = app.cells.matching(identifier: "Create Document")
            XCTAssertTrue(waitForStartup(
                deadline: min(deadline, ProcessInfo.processInfo.systemUptime + 16)
            ) {
                editorReady = editor.exists && editor.isHittable
                if editorReady { return true }
                creationControl = self.visible(creation)
                return creationControl != nil
            })
        }
        if !editorReady {
            let creation = try XCTUnwrap(creationControl)
            XCTAssertLessThan(ProcessInfo.processInfo.systemUptime, deadline)
            creation.tap()
        }
        XCTAssertTrue(editor.waitForExistence(timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime)))
        XCTAssertTrue(editor.isHittable)
        let prior = try XCTUnwrap(editor.value as? String)
        if !prior.isEmpty {
            try button("clearEditorButton").tap()
            let confirmation = app.alerts["Clear Document?"].buttons["Clear Document"]
            XCTAssertTrue(confirmation.waitForExistence(timeout: 5))
            XCTAssertTrue(confirmation.isHittable)
            confirmation.tap()
            XCTAssertTrue(wait(5) { (editor.value as? String) == "" })
        }
        XCTAssertEqual(editor.value as? String, "")
        editor.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        editor.typeText(original)
        try expectSource(original)
        if hebrew {
            // Validate the real document binding through Build, then give the
            // system a normal background/foreground lifecycle before a forced
            // test relaunch. No source, file or application state is injected.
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
            try launch("he", livePreview: livePreview)
            let reopenDeadline = ProcessInfo.processInfo.systemUptime + 28
            let fileView = app.collectionViews["File View"]
            let savedDocument = fileView.cells.matching(identifier: "\(documentName), cherri")
            // The actual system row has two hit regions: its filename renames,
            // while its thumbnail opens. UI13's Image exists in AX but is not an
            // independent hit target. Require one enabled, hittable exact row,
            // then derive the opening point from its observed thumbnail frame.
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
            // The system File View creates offscreen cells lazily. UI07 showed
            // the saved document below the last realized row, so scroll the
            // observed collection before requiring that exact cell to exist.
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
            try expectSource(original)
        }
        if CherriNativeUICell.hasLanguageOverride {
            XCTAssertEqual(try button("workspaceDisplayModeMenu").label,
                           language == "he" ? "תצוגת העורך" : "Workspace View")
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
    private func recoveryBoth() throws {
        try button("workspaceDisplayModeMenu").tap()
        try button("workspaceMode_both").tap()
        let editor = app.textViews["cherriCodeEditor"]
        let preview = app.scrollViews["nativeShortcutPreview"]
        XCTAssertTrue(wait(8) { editor.exists && editor.isHittable && preview.exists && preview.isHittable },
                      "Both production editors must be visible together")
    }

    private func recoveryCompiled() throws {
        XCTAssertTrue(wait(15) {
            self.app.staticTexts["compiledStatusText"].exists
                && !self.app.staticTexts["pendingPreviewStatusText"].exists
                && !self.app.staticTexts["diagnosticStatusText"].exists
        }, "The current source must compile automatically without a Build tap")
        XCTAssertFalse(app.webViews.firstMatch.exists)
    }

    private func recoveryObserve(_ stage: String, expected: String, seconds: TimeInterval = 2) throws {
        let editor = app.textViews["cherriCodeEditor"]
        let started = ProcessInfo.processInfo.systemUptime
        let matched = wait(seconds) {
            editor.exists && editor.isHittable
                && (editor.value as? String)?.utf16.elementsEqual(expected.utf16) == true
        }
        let actual = editor.exists ? (editor.value as? String ?? "<missing value>") : "<missing editor>"
        let row: [String: Any] = [
            "schema": "cherri-native-recovery-ui/1", "stage": stage, "language": language,
            "expectedSource": expected, "observedSource": actual,
            "sourceMatchedUTF16": matched, "observationSeconds": ProcessInfo.processInfo.systemUptime - started,
            "keyboardVisible": app.keyboards.firstMatch.exists,
            "editorFrame": editor.exists ? String(describing: editor.frame) : "<missing>",
            "appFrame": String(describing: app.frame),
            "compiledCurrent": app.staticTexts["compiledStatusText"].exists
                && !app.staticTexts["pendingPreviewStatusText"].exists,
        ]
        let bytes = try JSONSerialization.data(withJSONObject: row, options: [.sortedKeys, .prettyPrinted])
        let proof = XCTAttachment(data: bytes, uniformTypeIdentifier: "public.json")
        proof.name = stage + " — complete source observation"
        proof.lifetime = .keepAlways
        add(proof)
        attach(stage)
        XCTAssertTrue(matched, "Visible source must change before code focus, submit, save or manual compilation")
    }

    private func recoveryField(_ identifier: String, scroll: Bool = true) throws -> XCUIElement {
        let query = app.descendants(matching: .any).matching(identifier: identifier)
        let preview = app.scrollViews["nativeShortcutPreview"]
        for attempt in 0..<6 {
            if let field = visible(query) { return field }
            guard scroll, attempt < 5, preview.exists && preview.isHittable else { break }
            preview.swipeUp()
        }
        attach("Recovery missing actual field " + identifier)
        XCTFail("The actual native field must be visible: \(identifier)")
        throw CocoaError(.userCancelled)
    }

    private func recoveryHistory(_ identifier: String, expected: String) throws {
        func row() -> XCUIElement? {
            visible(app.descendants(matching: .any).matching(identifier: identifier))
        }
        let options = try button("workspaceOptionsButton")
        let overflow = options.identifier != "workspaceOptionsButton"
        options.tap()
        if overflow {
            let anchor = app.navigationBars.descendants(matching: .any)
                .matching(identifier: "workspaceOptionsButton")
            XCTAssertTrue(wait(4) { row() != nil || self.visible(anchor) != nil })
            if row() == nil { try XCTUnwrap(visible(anchor)).tap() }
        }
        XCTAssertTrue(wait(8) { row() != nil })
        let action = try XCTUnwrap(row())
        XCTAssertTrue(action.isEnabled && action.isHittable)
        action.tap()
        try recoveryObserve("Shared " + identifier, expected: expected)
    }

    private func recoveryDrag(from source: Int, to target: Int, after: Bool) throws {
        let preview = app.scrollViews["nativeShortcutPreview"]
        let headerQuery = app.descendants(matching: .any).matching(identifier: "nativeActionDrag_\(source)")
        let targetQuery = app.descendants(matching: .any).matching(identifier: "nativeAction_\(target)")
        XCTAssertTrue(preview.exists && preview.isHittable)
        XCTAssertTrue(headerQuery.firstMatch.waitForExistence(timeout: 8))
        XCTAssertTrue(targetQuery.firstMatch.waitForExistence(timeout: 8))
        let header = headerQuery.firstMatch
        let card = targetQuery.firstMatch
        var ready = false
        var start = CGPoint.zero
        var end = CGPoint.zero
        for _ in 0..<6 {
            let viewport = app.frame.intersection(preview.frame).insetBy(dx: 6, dy: 6)
            start = CGPoint(x: header.frame.midX, y: header.frame.midY)
            end = CGPoint(x: card.frame.midX,
                          y: after ? card.frame.maxY - 8 : card.frame.minY + 8)
            if header.exists && header.isHittable && card.exists
                && viewport.contains(start) && viewport.contains(end) {
                ready = true
                break
            }
            if max(start.y, end.y) > viewport.maxY { preview.swipeUp() }
            else if min(start.y, end.y) < viewport.minY { preview.swipeDown() }
            else { break }
        }
        XCTAssertTrue(ready, "The measured header and insertion edge must be visible before a real drag")
        XCTAssertGreaterThan(header.frame.width, 80, "The whole title area must lift, not a tiny drag handle")
        XCTAssertGreaterThanOrEqual(header.frame.height, 44, "The native header must provide a touch-sized lift target")
        attach("Full native header before actual insertion-edge drag")
        let origin = app.coordinate(withNormalizedOffset: .zero)
        origin.withOffset(CGVector(dx: start.x, dy: start.y))
            .press(forDuration: 1.0,
                   thenDragTo: origin.withOffset(CGVector(dx: end.x, dy: end.y)),
                   withVelocity: .slow, thenHoldForDuration: 0.15)
        attach("Actual native state after insertion-edge drag")
    }


    private func requireSelectedWait(_ index: Int, value: String, selected: Bool) throws {
        let parameter = try recoveryField("nativeParameter_\(index)_WFDelayTime")
        XCTAssertEqual(parameter.value as? String, value)
        let control = try recoveryField("nativeActionSelect_\(index)")
        let selectedTitle = language == "he" ? "נבחרה" : "Selected"
        let unselectedTitle = language == "he" ? "לא נבחרה" : "Not selected"
        XCTAssertEqual(control.value as? String, selected ? selectedTitle : unselectedTitle,
                       "The original payload, not a same-kind positional neighbor, must remain selected")
    }

    func testSelectedHeadersMoveAtomicallyWithSharedUndoRedo() throws {
        original = "wait(1)\nwait(2)\nwait(3)\n"
        try prepareDocument(hebrew: CherriNativeUICell.language() == "he", livePreview: true)
        try recoveryCompiled()
        try recoveryBoth()
        try button("nativeSelectionToggle").tap()
        try recoveryField("nativeActionSelect_0").tap()
        try recoveryField("nativeActionSelect_1").tap()
        // Lift from the second selected title so both endpoints can fit in the
        // compact viewport; the first selected action must travel with it.
        try recoveryDrag(from: 1, to: 2, after: true)
        let moved = "wait(3)\nwait(1)\nwait(2)\n"
        try recoveryObserve("Two real selected headers moved before code focus", expected: moved)
        try recoveryCompiled()
        try requireSelectedWait(0, value: "3", selected: false)
        try requireSelectedWait(1, value: "1", selected: true)
        try requireSelectedWait(2, value: "2", selected: true)
        try recoveryHistory("undoSourceButton", expected: original)
        try recoveryCompiled()
        try requireSelectedWait(0, value: "1", selected: true)
        try requireSelectedWait(1, value: "2", selected: true)
        try requireSelectedWait(2, value: "3", selected: false)
        try recoveryHistory("redoSourceButton", expected: moved)
        try recoveryCompiled()
        try requireSelectedWait(0, value: "3", selected: false)
        try requireSelectedWait(1, value: "1", selected: true)
        try requireSelectedWait(2, value: "2", selected: true)
    }

    func testHebrewSourceSelectionDeleteIsOneUndoableSourceTransaction() throws {
        original = "show(\"שלום דוד\")\nshow(\"שָׁלוֹם 👩‍💻\")\nwait(3)\n"
        try prepareDocument(hebrew: true, livePreview: true)
        try recoveryCompiled()
        try recoveryBoth()
        try button("nativeSelectionToggle").tap()
        try recoveryField("nativeActionSelect_0").tap()
        try recoveryField("nativeActionSelect_1").tap()
        let preview = app.scrollViews["nativeShortcutPreview"]
        for _ in 0..<4 {
            if visible(app.descendants(matching: .any).matching(identifier: "nativeSelectionOptions")) != nil { break }
            preview.swipeDown()
        }
        try button("nativeSelectionOptions").tap()
        let delete = app.buttons.matching(NSPredicate(format: "label IN %@", ["Delete", "מחיקה"] as NSArray))
        XCTAssertTrue(wait { self.visible(delete) != nil })
        try XCTUnwrap(visible(delete)).tap()
        let apply = app.alerts.buttons.matching(NSPredicate(format: "label IN %@", ["Apply", "החלה"] as NSArray))
        XCTAssertTrue(wait { self.visible(apply) != nil })
        try XCTUnwrap(visible(apply)).tap()
        try recoveryObserve("Hebrew selection deleted before code focus", expected: "wait(3)\n")
        try recoveryCompiled()
        try recoveryHistory("undoSourceButton", expected: original)
        try recoveryCompiled()
        for (index, text) in ["שלום דוד", "שָׁלוֹם 👩‍💻"].enumerated() {
            XCTAssertEqual(try recoveryField("nativeParameter_\(index)_Text").value as? String, text)
            XCTAssertEqual(try recoveryField("nativeActionSelect_\(index)").value as? String, "נבחרה")
        }
        try recoveryHistory("redoSourceButton", expected: "wait(3)\n")
        try recoveryCompiled()
        XCTAssertEqual(try recoveryField("nativeActionSelect_0").value as? String, "לא נבחרה")
    }

    func testActualCatalogRowDragInsertsExactSharedSnippetAtFirstBoundary() throws {
        original = "wait(9)\nwait(7)\n"
        try prepareDocument(hebrew: CherriNativeUICell.language() == "he", livePreview: true)
        try recoveryCompiled()
        // End the setup code-keyboard session by an actual pane transition,
        // then establish Both before opening the catalog. There are no pane,
        // focus, submit, save or Build actions after the real row drop.
        try selectPane("preview")
        try recoveryBoth()
        XCTAssertFalse(app.keyboards.firstMatch.exists)
        try recoveryObserve("Both editors before catalog presentation", expected: original)
        let preview = app.scrollViews["nativeShortcutPreview"]
        let editor = app.textViews["cherriCodeEditor"]
        let first = try recoveryField("nativeAction_0")
        let firstFrame = first.frame
        let target = CGPoint(x: firstFrame.midX, y: firstFrame.minY + 8)
        XCTAssertTrue(app.frame.intersection(preview.frame).contains(target))
        try button("nativeCatalogOpen").tap()
        let search = app.searchFields.firstMatch
        XCTAssertTrue(search.waitForExistence(timeout: 8) && search.isHittable)
        search.tap()
        search.typeText("getClipboard")
        let row = try recoveryField("paletteAction_getClipboard", scroll: false)
        XCTAssertGreaterThanOrEqual(row.frame.height, 44)
        attach("Actual full-catalog row before long-press drag")
        let origin = app.coordinate(withNormalizedOffset: .zero)
        row.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.35))
            .press(forDuration: 1, thenDragTo: origin.withOffset(CGVector(dx: target.x, dy: target.y)),
                   withVelocity: .slow, thenHoldForDuration: 0.2)
        let inserted = "getClipboard()\n" + original
        try recoveryObserve("Catalog drop changed visible Both source before any compile wait", expected: inserted)
        XCTAssertTrue(editor.exists && editor.isHittable && preview.exists && preview.isHittable)
        XCTAssertFalse(app.keyboards.firstMatch.exists, "Validated row lift must finish catalog search")
        XCTAssertTrue(wait(2) { !self.app.buttons["actionPaletteDoneButton"].exists })
        XCTAssertTrue(app.frame.intersection(preview.frame).contains(target))
        let geometry: [String: Any] = [
            "stage": "actual catalog drop geometry",
            "appFrame": String(describing: app.frame),
            "editorFrame": String(describing: editor.frame),
            "previewFrame": String(describing: preview.frame),
            "originalFirstCardFrame": String(describing: firstFrame),
            "requestedDropPoint": String(describing: target),
            "duringGestureSheetGeometry": "Requires synchronized runtime video; this XCTest records real endpoints"
        ]
        let geometryProof = XCTAttachment(data: try JSONSerialization.data(
            withJSONObject: geometry, options: [.sortedKeys, .prettyPrinted]), uniformTypeIdentifier: "public.json")
        geometryProof.name = "Real Both catalog drop endpoint geometry"
        geometryProof.lifetime = .keepAlways
        add(geometryProof)
        try recoveryCompiled()
        XCTAssertEqual(try recoveryField("nativeAction_0").frame.minY, firstFrame.minY, accuracy: 3,
                       "The measured first insertion boundary must remain in the same visible canvas position")
        try recoveryHistory("undoSourceButton", expected: original)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: inserted)
        try recoveryCompiled()
    }

    func testHebrewShowWrapPublishesVisibleBothSourceBeforeCompilationWait() throws {
        original = "show(\"שלום דוד\")"
        try prepareDocument(hebrew: true, livePreview: true)
        try recoveryCompiled()
        try recoveryBoth()
        try recoveryObserve("Original Hebrew action and source before wrapping", expected: original)
        try recoveryField("nativeActionOptions_0").tap()
        try button("עטיפה בתנאי").tap()
        let apply = try button("nativeWrapApply")
        XCTAssertTrue(apply.isEnabled)
        apply.tap()
        let wrapped = "if true {\nshow(\"שלום דוד\")\n}"
        // Source is observed immediately, while the original template/source
        // compilation can still be pending. No sheet-dismiss or compile wait.
        try recoveryObserve("Wrapper source visible before any compile wait", expected: wrapped)
        XCTAssertFalse(app.staticTexts["nativeWrapError"].exists)
        try recoveryCompiled()
        try recoveryHistory("undoSourceButton", expected: original)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: wrapped)
        try recoveryCompiled()
    }

    func testStationaryEdgeDragReachesEndAndPreservesEveryOtherAction() throws {
        let lines = (1...18).map { "wait(\($0))" }
        original = lines.joined(separator: "\n") + "\n"
        try prepareDocument(hebrew: CherriNativeUICell.language() == "he", livePreview: true)
        try recoveryCompiled()
        try selectPane("preview")
        let preview = app.scrollViews["nativeShortcutPreview"]
        let header = try recoveryField("nativeActionDrag_0")
        let viewport = app.frame.intersection(preview.frame)
        let start = CGPoint(x: header.frame.midX, y: header.frame.midY)
        let end = CGPoint(x: viewport.midX, y: viewport.maxY - 38)
        XCTAssertTrue(viewport.contains(start) && viewport.contains(end))
        XCTAssertGreaterThan(header.frame.width, 80)
        XCTAssertGreaterThanOrEqual(header.frame.height, 44)
        attach("Actual initial viewport before stationary-edge drag")
        let origin = app.coordinate(withNormalizedOffset: .zero)
        origin.withOffset(CGVector(dx: start.x, dy: start.y))
            .press(forDuration: 1, thenDragTo: origin.withOffset(CGVector(dx: end.x, dy: end.y)),
                   withVelocity: .slow, thenHoldForDuration: 6)
        attach("Actual endpoint after sustained edge autoscroll")
        try recoveryCompiled()
        try recoveryBoth()
        let moved = (Array(lines.dropFirst()) + [lines[0]]).joined(separator: "\n") + "\n"
        try recoveryObserve("End drop preserves complete source permutation", expected: moved)
        try recoveryHistory("undoSourceButton", expected: original)
        try recoveryCompiled()
    }

    private func recoveryGap(after previous: Int, before next: Int, sourceHeader: Int? = nil) throws -> CGPoint {
        let upper = try recoveryField("nativeAction_\(previous)")
        let lower = try recoveryField("nativeAction_\(next)")
        let preview = app.scrollViews["nativeShortcutPreview"]
        if let sourceHeader {
            let header = app.descendants(matching: .any).matching(identifier: "nativeActionDrag_\(sourceHeader)").firstMatch
            var ready = false
            // Match the existing six-gesture viewport budget. A title and the
            // gap must be visible together, including in compact Both layouts.
            for _ in 0..<6 {
                let viewport = app.frame.intersection(preview.frame).insetBy(dx: 6, dy: 6)
                let start = CGPoint(x: header.frame.midX, y: header.frame.midY)
                let end = CGPoint(x: max(upper.frame.minX, lower.frame.minX) + 10,
                                  y: (upper.frame.maxY + lower.frame.minY) / 2)
                if header.exists && header.isHittable && upper.exists && lower.exists
                    && viewport.contains(start) && viewport.contains(end) {
                    ready = true
                    break
                }
                if max(start.y, end.y) > viewport.maxY { preview.swipeUp() }
                else if min(start.y, end.y) < viewport.minY { preview.swipeDown() }
                else { break }
            }
            XCTAssertTrue(ready, "The measured title and gap must share the actual viewport")
        }
        let upperFrame = upper.frame, lowerFrame = lower.frame
        let gap = lowerFrame.minY - upperFrame.maxY
        XCTAssertGreaterThan(gap, 0, "The drop must land outside both actual card bounds")
        XCTAssertLessThanOrEqual(gap, 12, "Use the observed adjacent row spacing, not a larger blank region")
        let left = max(upperFrame.minX, lowerFrame.minX), right = min(upperFrame.maxX, lowerFrame.maxX)
        XCTAssertGreaterThan(right, left)
        let target = CGPoint(x: (left + right) / 2, y: (upperFrame.maxY + lowerFrame.minY) / 2)
        XCTAssertTrue(app.frame.intersection(preview.frame).contains(target))
        XCTAssertFalse(upperFrame.contains(target))
        XCTAssertFalse(lowerFrame.contains(target))
        let proof = XCTAttachment(string: "Upper card: \(upperFrame)\nLower card: \(lowerFrame)\nActual gap target: \(target)")
        proof.name = "Measured drop strictly between native cards"
        proof.lifetime = .keepAlways
        add(proof)
        return target
    }

    func testActualGapDropsMoveAndInsertBeforeFocusWithExactUndoRedo() throws {
        original = "wait(1)\nwait(2)\nwait(3)\n"
        try prepareDocument(hebrew: CherriNativeUICell.language() == "he", livePreview: true)
        try recoveryCompiled()
        try selectPane("preview")
        try recoveryBoth()
        let header = try recoveryField("nativeActionDrag_0")
        let target = try recoveryGap(after: 1, before: 2, sourceHeader: 0)
        let preview = app.scrollViews["nativeShortcutPreview"]
        let start = CGPoint(x: header.frame.midX, y: header.frame.midY)
        XCTAssertTrue(app.frame.intersection(preview.frame).contains(start))
        let origin = app.coordinate(withNormalizedOffset: .zero)
        attach("Native title before measured gap drop")
        origin.withOffset(CGVector(dx: start.x, dy: start.y))
            .press(forDuration: 1, thenDragTo: origin.withOffset(CGVector(dx: target.x, dy: target.y)),
                   withVelocity: .slow, thenHoldForDuration: 0.2)
        let moved = "wait(2)\nwait(1)\nwait(3)\n"
        try recoveryObserve("Real title drop in gap before code focus", expected: moved)
        try recoveryCompiled()
        try recoveryHistory("undoSourceButton", expected: original)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: moved)
        try recoveryCompiled()

        let catalogTarget = try recoveryGap(after: 1, before: 2)
        try button("nativeCatalogOpen").tap()
        let search = app.searchFields.firstMatch
        XCTAssertTrue(search.waitForExistence(timeout: 8) && search.isHittable)
        search.tap()
        search.typeText("getClipboard")
        let row = try recoveryField("paletteAction_getClipboard", scroll: false)
        row.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.35))
            .press(forDuration: 1,
                   thenDragTo: origin.withOffset(CGVector(dx: catalogTarget.x, dy: catalogTarget.y)),
                   withVelocity: .slow, thenHoldForDuration: 0.2)
        let inserted = "wait(2)\nwait(1)\ngetClipboard()\nwait(3)\n"
        try recoveryObserve("Real shared catalog drop in gap before code focus", expected: inserted)
        XCTAssertFalse(app.keyboards.firstMatch.exists)
        XCTAssertTrue(wait(2) { !self.app.buttons["actionPaletteDoneButton"].exists })
        try recoveryCompiled()
        let restoredGap = try recoveryGap(after: 1, before: 2)
        XCTAssertEqual(restoredGap.x, catalogTarget.x, accuracy: 3)
        XCTAssertEqual(restoredGap.y, catalogTarget.y, accuracy: 3,
                       "The measured insertion gap must retain its position after catalog search and sheet dismissal")
        try recoveryHistory("undoSourceButton", expected: moved)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: inserted)
        try recoveryCompiled()
    }
}
