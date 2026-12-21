import XCTest

/// Actual gesture coverage for source-preserving transfer across control scopes.
/// Source is typed through the real editor; there is no compiler or app-state injection.
final class NativeCrossScopeSourceEditingUITests: XCTestCase {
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

    private func launch(_ language: String, livePreview: Bool = false) {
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

    private func observedCreationControl() -> XCUIElement? {
        // iOS 27.2's original DocumentGroup landing presents the same native
        // action as a Button above its local browser, rather than a File View
        // cell. Accept only those observed roles and the exact creation name.
        let cells = app.cells.matching(identifier: "Create Document")
            .allElementsBoundByAccessibilityElement
        let buttons = app.buttons.matching(NSPredicate(format: "label == %@", "Create Document"))
            .allElementsBoundByAccessibilityElement
        let matches = (cells + buttons).filter { $0.exists && $0.isEnabled && $0.isHittable }
        guard let first = matches.first,
              matches.allSatisfy({ $0.frame == first.frame && $0.label == first.label }) else { return nil }
        return matches.last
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
        return observedCreationControl()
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

    private func prepareDocument(hebrew: Bool, livePreview: Bool = false,
                                 requireNewDocument: Bool = false) throws {
        continueAfterFailure = false
        app = XCUIApplication()
        launch("en", livePreview: livePreview)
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
        if requireNewDocument, restoredEditor {
            // This scenario must exercise document creation even when the
            // system restores the last editor. Use the ordinary browser route
            // and retain the same absolute startup deadline.
            try button("BackButton", deadline: deadline).tap()
            let fileView = app.collectionViews["File View"]
            XCTAssertTrue(waitForStartup(deadline: deadline) {
                (!editor.exists || !editor.isHittable) && fileView.exists && fileView.isHittable
            }, "The restored document must close before creating the new Show document")
        } else if !restoredEditor {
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
        // exact native control. Observe again only when it was not yet available.
        if !editorReady, creationControl == nil {
            XCTAssertTrue(waitForStartup(
                deadline: min(deadline, ProcessInfo.processInfo.systemUptime + 16)
            ) {
                editorReady = editor.exists && editor.isHittable
                if editorReady { return true }
                creationControl = self.observedCreationControl()
                return creationControl != nil
            })
        }
        if requireNewDocument {
            guard !editorReady else {
                XCTFail("New Show document coverage requires the actual Create Document route")
                throw CocoaError(.userCancelled)
            }
            let creation = try XCTUnwrap(creationControl)
            if creation.elementType == .button {
                XCTAssertEqual(creation.label, "Create Document")
            } else {
                XCTAssertEqual(creation.elementType, .cell)
                XCTAssertEqual(creation.identifier, "Create Document")
            }
            XCTAssertTrue(creation.isEnabled && creation.isHittable)
            attach("Actual Create Document route before new Show fixture")
        }
        if !editorReady {
            let creation = try XCTUnwrap(creationControl)
            XCTAssertLessThan(ProcessInfo.processInfo.systemUptime, deadline)
            creation.tap()
        }
        XCTAssertTrue(editor.waitForExistence(timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime)))
        XCTAssertTrue(editor.isHittable)
        let prior = try XCTUnwrap(editor.value as? String)
        if requireNewDocument {
            // CherriDocument's real --uitesting initializer starts empty.
            // Observe that initial state before any clear or source entry so a
            // reused document cannot satisfy this scenario by being erased.
            let documentName = try XCTUnwrap(visible(app.navigationBars)).identifier
            XCTAssertFalse(documentName.isEmpty)
            XCTAssertEqual(prior, "", "The actual newly created document must start empty")
            attach("Actual new Show document before fixture entry")
        } else if !prior.isEmpty {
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
            launch("he", livePreview: livePreview)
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

    /// A full swipe can move an observed row past a short Both-mode viewport.
    /// Scroll toward that exact control using a bounded gesture inside the real
    /// container; the original lookup attempts and interaction checks still apply.
    private func scrollTowardObservedControl(_ query: XCUIElementQuery,
                                             in preview: XCUIElement) -> Bool {
        let candidates = query.allElementsBoundByAccessibilityElement.filter { $0.exists }
        guard candidates.count == 1 else { return false }
        let target = candidates[0].frame
        let viewport = app.frame.intersection(preview.frame).insetBy(dx: 6, dy: 6)
        guard !viewport.isNull, viewport.width > 20, viewport.height > 20,
              target.minY.isFinite, target.maxY.isFinite,
              target.width > 0, target.height > 0 else { return false }
        let distance = target.midY - viewport.midY
        guard abs(distance) > 8 else { return false }
        let step = min(abs(distance), viewport.height * 0.6)
        let direction: CGFloat = distance > 0 ? 1 : -1
        let start = CGPoint(x: viewport.maxX, y: viewport.midY + direction * step / 2)
        let end = CGPoint(x: viewport.maxX, y: viewport.midY - direction * step / 2)
        print("[CHERRI_MEASURED_REVEAL] target=\(target) viewport=\(viewport) start=\(start) end=\(end)")
        let origin = app.coordinate(withNormalizedOffset: .zero)
        origin.withOffset(CGVector(dx: start.x - app.frame.minX, dy: start.y - app.frame.minY))
            .press(forDuration: 0.05,
                   thenDragTo: origin.withOffset(CGVector(dx: end.x - app.frame.minX, dy: end.y - app.frame.minY)),
                   withVelocity: .slow, thenHoldForDuration: 0)
        return true
    }

    private func reveal(_ identifier: String) throws -> XCUIElement {
        let query = app.buttons.matching(identifier: identifier)
        let preview = app.scrollViews["nativeShortcutPreview"]
        for _ in 0..<6 {
            if let found = visible(query) { return found }
            XCTAssertTrue(preview.exists)
            if !scrollTowardObservedControl(query, in: preview) { preview.swipeUp() }
        }
        attach("Missing expected source-bound native control")
        XCTFail("Missing source-bound native control: \(identifier)")
        throw CocoaError(.userCancelled)
    }

    private func history(_ identifier: String, expected: String) throws {
        let title = identifier == "undoSourceButton"
            ? (language == "he" ? "ביטול עריכת הקוד" : "Undo Source Edit")
            : (language == "he" ? "ביצוע מחדש של עריכת הקוד" : "Redo Source Edit")
        // UI08 captured the enabled original button in the system menu's
        // collection even when the pre-menu firstMatch predicate query missed it.
        // Resolve that observed exact identifier afresh from the visible menu.
        func currentHistoryButton() -> XCUIElement? {
            // UI09's original XCTest report explicitly records a Button vs
            // StaticText automation-type mismatch for this system menu.
            // Resolve the unchanged authored identifier independently of that
            // platform type; still require the exact label, enabled and hittable.
            visible(app.descendants(matching: .any).matching(identifier: identifier))
        }
        let options = try button("workspaceOptionsButton")
        let throughSystemOverflow = options.identifier != "workspaceOptionsButton"
        options.tap()
        if throughSystemOverflow {
            // The observed UIKit overflow item returned to the real toolbar
            // without opening the SwiftUI Menu. Activate that actual control.
            let toolbarOptions = app.navigationBars.descendants(matching: .any).matching(identifier: "workspaceOptionsButton")
            // UI10 observed relocation to the toolbar. References UI01 instead
            // shows the exact enabled history row already open in the overflow
            // submenu. Require one observed native route within the same bound;
            // avoid a second Options tap when its submenu is already visible.
            XCTAssertTrue(wait(4) {
                currentHistoryButton() != nil || self.visible(toolbarOptions) != nil
            })
            if currentHistoryButton() == nil {
                try XCTUnwrap(visible(toolbarOptions)).tap()
            }
        }
        attach("Actual source-history menu for \(identifier)")
        let historyDeadline = ProcessInfo.processInfo.systemUptime + 8
        var observedHistory: XCUIElement?
        var observedAt: TimeInterval?
        let ready = wait(8) {
            observedHistory = currentHistoryButton()
            if observedHistory != nil { observedAt = ProcessInfo.processInfo.systemUptime }
            return observedHistory != nil
        }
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
        // Act on the exact successful observation. A second full descendant
        // query can lose the transient system-menu element it just resolved.
        let control = try XCTUnwrap(observedHistory)
        XCTAssertEqual(control.label, title)
        XCTAssertTrue(control.isEnabled)
        XCTAssertTrue(control.isHittable)
        XCTAssertLessThan(ProcessInfo.processInfo.systemUptime, historyDeadline)
        print("[CHERRI_NATIVE_HISTORY_TARGET] identifier=\(identifier) observedAt=\(observedAt ?? -1) invokedAt=\(ProcessInfo.processInfo.systemUptime)")
        control.tap()
        try expectSource(expected)
        XCTAssertTrue(wait { !self.app.staticTexts["compiledStatusText"].exists },
                      "Changing source history must invalidate the old compiled preview")
    }


    private func drag(from index: Int, to target: Int, releaseImmediately: Bool = false) throws {
        let handleQuery = app.descendants(matching: .any).matching(identifier: "nativeActionDrag_\(index)")
        let targetQuery = app.buttons.matching(identifier: "nativeSourceAction_\(target)")
        let targetCardQuery = app.descendants(matching: .any).matching(identifier: "nativeAction_\(target)")
        let preview = app.scrollViews["nativeShortcutPreview"]
        XCTAssertTrue(preview.exists && preview.isHittable)
        func unique(_ query: XCUIElementQuery) throws -> XCUIElement {
            XCTAssertEqual(query.count, 1, "Require the exact actual compiled action control")
            let element = query.element(boundBy: 0)
            guard element.exists else { throw CocoaError(.userCancelled) }
            return element
        }
        // UI03 proves that the native cards can extend below the phone's
        // viewport. Scroll the real container by the measured header positions;
        // never inject a drag payload or change the app's layout/state.
        var observedScrollStartLoss: CGFloat = 0
        for _ in 0..<6 {
            let handle = try unique(handleQuery)
            let parameterControl = try unique(targetQuery)
            let targetCard = try unique(targetCardQuery)
            let destination = try unique(targetCard.descendants(matching: .any).matching(NSPredicate(format: "label == %@", "Wait")))
            let viewport = preview.frame.intersection(app.frame).insetBy(dx: 4, dy: 6)
            let start = CGPoint(x: handle.frame.midX, y: handle.frame.midY)
            let finish = CGPoint(x: destination.frame.midX, y: destination.frame.midY)
            let geometry = XCTAttachment(string: "Source: \(handle.frame); target title: \(destination.frame); parameter control: \(parameterControl.frame); viewport: \(viewport)")
            geometry.name = "Actual native drag viewport geometry"
            geometry.lifetime = .keepAlways
            add(geometry)
            // A noninteractive SwiftUI title can throw from isHittable
            // while clipped. Require its complete observed frame inside the
            // actual viewport; only the interactive drag handle needs a hit point.
            if viewport.contains(handle.frame) && viewport.contains(destination.frame)
                && handle.isHittable {
                XCTAssertTrue(handle.isEnabled && destination.isEnabled)
                attach("Observed native drag source and destination")
                // UI04 lifted a real drag, but the drop on the parameter
                // button was cancelled. Use the observed noninteractive title
                // within the same exact card and allow the real drop to settle.
                // Resolve fresh query geometry before the gesture. A retained
                // AX snapshot identity may be recycled while the lazy stack scrolls.
                let from = app.coordinate(withNormalizedOffset: .zero)
                    .withOffset(CGVector(dx: handle.frame.midX, dy: handle.frame.midY))
                let to = app.coordinate(withNormalizedOffset: .zero)
                    .withOffset(CGVector(dx: destination.frame.midX, dy: destination.frame.midY))
                // UI07 reached the bottom-edge target, then the long hover
                // scrolled the target away. The root case releases immediately
                // after an ordinary faster drag; its exact fixture and source,
                // graph and history assertions remain unchanged.
                from.press(forDuration: 1.0, thenDragTo: to,
                           withVelocity: releaseImmediately ? .fast : .slow,
                           thenHoldForDuration: releaseImmediately ? 0.0 : 1.0)
                attach("Actual native state immediately after drag")
                return
            }
            let lower = max(handle.frame.maxY, destination.frame.maxY) - viewport.maxY
            let upper = min(handle.frame.minY, destination.frame.minY) - viewport.minY
            guard lower <= upper else {
                attach("Native action headers exceed one viewport")
                XCTFail("The exact source and destination headers must fit in the observed viewport")
                throw CocoaError(.userCancelled)
            }
            let requested = (lower + upper) / 2
            let calibrated = requested + (requested > 0 ? observedScrollStartLoss : -observedScrollStartLoss)
            let distance = min(max(calibrated, -viewport.height * 0.6), viewport.height * 0.6)
            guard abs(requested) > 1 else {
                attach("Native action header is covered")
                XCTFail("An observed header remains covered without a scroll displacement")
                throw CocoaError(.userCancelled)
            }
            let y = distance > 0 ? viewport.maxY - 12 : viewport.minY + 12
            let from = app.coordinate(withNormalizedOffset: .zero)
                .withOffset(CGVector(dx: preview.frame.midX, dy: y))
            let to = app.coordinate(withNormalizedOffset: .zero)
                .withOffset(CGVector(dx: preview.frame.midX, dy: y - distance))
            from.press(forDuration: 0.05, thenDragTo: to, withVelocity: .slow, thenHoldForDuration: 0)
            // Measure UIKit pan recognition loss from this actual gesture;
            // compensate only a same-direction observed displacement.
            let actualScroll = start.y - (try unique(handleQuery)).frame.midY
            if actualScroll * distance > 0 && abs(actualScroll) <= abs(distance) * 2 {
                observedScrollStartLoss = max(0, min(abs(distance) - abs(actualScroll), viewport.height / 4))
            }
        }
        attach("Missing expected source-bound native drag controls after scrolling")
        XCTFail("Both original action headers must be visible before the actual drag")
        throw CocoaError(.userCancelled)
    }

    func testActualRootActionDragIntoIfPreservesSourceAndHistory() throws {
        try prepareDocument(hebrew: false)
        try buildAndShowPreview()
        // The retained original C fixture proves Wait0, Number1, If2,
        // Wait3, Wait4, EndIf5, Wait6, Nothing7. These are then required
        // to exist as actual visible AX controls, not injected UI state.
        try drag(from: 0, to: 3, releaseImmediately: true)
        try selectPane("code")
        let moved = "// Preserve this comment\nif true {\n  wait(11)\nwait(9)\n  wait(12)\n}\nwait(7)\n"
        try expectSource(moved)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists,
                      "The original compiler and complete graph proof must precede publication")
        attach("Actual root action after cross-scope drag")
        try history("undoSourceButton", expected: original)
        try history("redoSourceButton", expected: moved)
        try buildAndShowPreview()
        XCTAssertFalse(app.webViews.firstMatch.exists)
        attach("Rebuilt cross-scope action preview")
    }

    func testActualWholeRepeatDragIntoIfPreservesSourceAndHistory() throws {
        original = "if true {\n  wait(11)\n  wait(12)\n}\nrepeat 2 {\n  wait(31)\n}\nwait(7)\n"
        try prepareDocument(hebrew: false)
        try buildAndShowPreview()
        // Place the entire Repeat after the If so both real headers fit in
        // one phone viewport after ordinary scrolling. The actual controls
        // and the full exact authored-source result remain mandatory.
        try drag(from: 5, to: 2)
        try selectPane("code")
        let moved = "if true {\nrepeat 2 {\n  wait(31)\n}\n  wait(11)\n  wait(12)\n}\nwait(7)\n"
        try expectSource(moved)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists)
        attach("Actual complete Repeat group after cross-scope drag")
        try history("undoSourceButton", expected: original)
        try history("redoSourceButton", expected: moved)
        try buildAndShowPreview()
        XCTAssertFalse(app.webViews.firstMatch.exists)
        attach("Rebuilt nested Repeat and If preview")
    }
}


extension NativeCrossScopeSourceEditingUITests {
    private func openWrap(_ kind: String, at index: Int = 0) throws {
        try reveal("nativeActionOptions_\(index)").tap()
        // UI01's original AX proves UIKit preserves the visible menu labels
        // but drops these SwiftUI accessibility identifiers. Resolve the exact
        // localized native menu row after opening the source-bound action.
        let titles = ["Wrap in If": "עטיפה בתנאי", "Wrap in Repeat": "עטיפה בחזרה",
                      "Wrap in Menu": "עטיפה בתפריט"]
        let title = language == "he" ? try XCTUnwrap(titles[kind]) : kind
        let deadline = ProcessInfo.processInfo.systemUptime + 8
        let query = app.descendants(matching: .any).matching(NSPredicate(format: "label == %@", title))
        var observed: XCUIElement?
        // LiveControls2 records the real UIKit menu row but XCTest cannot rebind
        // its Button-only query after the successful observation. Keep that same
        // exact visible row, independent of its legacy/modern automation type.
        guard wait(max(0, deadline - ProcessInfo.processInfo.systemUptime), {
            observed = self.visible(query)
            return observed != nil
        }), ProcessInfo.processInfo.systemUptime < deadline else {
            XCTFail("Missing unique visible Wrap menu row: \(title)")
            throw CocoaError(.userCancelled)
        }
        let control = try XCTUnwrap(observed)
        XCTAssertEqual(control.label, title)
        XCTAssertTrue(control.isEnabled && control.isHittable)
        XCTAssertLessThan(ProcessInfo.processInfo.systemUptime, deadline)
        control.tap()
        XCTAssertTrue(app.buttons["nativeWrapApply"].waitForExistence(timeout: 5))
        XCTAssertFalse(app.webViews.firstMatch.exists)
    }

    private func applyWrap(expected: String) throws {
        let apply = app.buttons["nativeWrapApply"]
        XCTAssertTrue(apply.exists && apply.isEnabled && apply.isHittable)
        apply.tap()
        XCTAssertTrue(wait(20) { !self.app.buttons["nativeWrapApply"].exists },
                      "A successful original-compiler edit must dismiss its sheet")
        try selectPane("code")
        try expectSource(expected)
        try recoveryCompiled()
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists,
                      "Publish only the original compiler's accepted complete graph")
        attach("Actual source after native wrapping")
        try history("undoSourceButton", expected: original)
        try history("redoSourceButton", expected: expected)
        try buildAndShowPreview()
        XCTAssertFalse(app.webViews.firstMatch.exists)
    }

    func testActualIfWrapPublishesSourceAndSingleUndo() throws {
        original = "// keep authored comment\nwait(9)\nwait(7)\n"
        try prepareDocument(hebrew: false)
        try buildAndShowPreview()
        try openWrap("Wrap in If")
        try button("nativeWrapCancel").tap()
        try selectPane("code")
        try expectSource(original)
        try selectPane("preview")
        try openWrap("Wrap in If")
        let condition = app.switches["nativeWrapCondition"]
        XCTAssertTrue(condition.exists && condition.isHittable)
        XCTAssertEqual(condition.value as? String, "1")
        attach("Actual native condition before changing its switch")
        // UI05's recorded native row kept its trailing switch on after a
        // center-row tap. Tap the observed switch area inside the same AX
        // control, then require its actual off value before applying.
        condition.coordinate(withNormalizedOffset: CGVector(dx: 0.95, dy: 0.5)).tap()
        XCTAssertTrue(wait(5) { (condition.value as? String) == "0" },
                      "The native condition switch must actually become off")
        attach("Actual native condition after changing its switch")
        try applyWrap(expected: "// keep authored comment\nif false {\nwait(9)\n}\nwait(7)\n")
    }

    func testActualRepeatWrapReadsNativeCountAndHistory() throws {
        original = "wait(9)\nwait(7)\n"
        try prepareDocument(hebrew: false)
        try buildAndShowPreview()
        try openWrap("Wrap in Repeat")
        let stepper = app.steppers["nativeWrapRepeatStepper"]
        XCTAssertTrue(stepper.exists && stepper.isHittable)
        // UI03's original AX exposes the native Stepper's suffixed child ID.
        let increment = stepper.buttons["nativeWrapRepeatStepper-Increment"]
        XCTAssertTrue(increment.exists && increment.isHittable)
        increment.tap()
        try applyWrap(expected: "repeat 3 {\nwait(9)\n}\nwait(7)\n")
    }

    func testActualMenuWrapMovesWholeGroupIntoChosenBranch() throws {
        original = "repeat 2 {\n  wait(9) // preserve body\n}\nwait(7)\n"
        try prepareDocument(hebrew: false)
        try buildAndShowPreview()
        try openWrap("Wrap in Menu")
        try button("nativeWrapAddChoice").tap()
        try button("nativeWrapPayloadChoice").tap()
        try button("Option 2").tap()
        try applyWrap(expected: "menu(\"Choose an option\") {\ncase \"Option 1\" {\nnothing()\n}\ncase \"Option 2\" {\nrepeat 2 {\n  wait(9) // preserve body\n}\n}\ncase \"Option 3\" {\nnothing()\n}\n}\nwait(7)\n")
    }

    func testActualHebrewMenuWrapPreservesDocumentAndHistory() throws {
        original = "// Hebrew document\nwait(9)\nwait(7)\n"
        try prepareDocument(hebrew: true)
        try buildAndShowPreview()
        try openWrap("Wrap in Menu")
        XCTAssertEqual(app.textFields["nativeWrapMenuPrompt"].value as? String, "בחירת אפשרות")
        try applyWrap(expected: "// Hebrew document\nmenu(\"בחירת אפשרות\") {\ncase \"אפשרות 1\" {\nwait(9)\n}\ncase \"אפשרות 2\" {\nnothing()\n}\n}\nwait(7)\n")
    }
}


extension NativeCrossScopeSourceEditingUITests {
    func testActualFindReferencesNavigatesDeclarationAndPreservesHistory() throws {
        // A caret at the final identifier's UTF-16 end is accepted by the
        // original resolver. Type every byte through the actual native editor.
        original = "let value=1\nlet other=value"
        try prepareDocument(hebrew: false)
        try button("findReferencesButton").tap()
        XCTAssertTrue(app.buttons["referenceDismiss"].waitForExistence(timeout: 12))
        XCTAssertFalse(app.webViews.firstMatch.exists)
        let declaration = app.buttons["referenceResult_0"]
        let usage = app.buttons["referenceResult_1"]
        XCTAssertTrue(declaration.exists && usage.exists)
        XCTAssertTrue(declaration.label.contains("Declaration"))
        XCTAssertTrue(declaration.label.contains("1:5"))
        XCTAssertTrue(usage.label.contains("Usage"))
        XCTAssertTrue(usage.label.contains("2:11"))
        attach("Actual native symbol references from authored document")

        let declarations = app.switches["referenceIncludeDeclarations"]
        XCTAssertTrue(declarations.exists && declarations.isHittable)
        XCTAssertEqual(declarations.value as? String, "1")
        declarations.coordinate(withNormalizedOffset: CGVector(dx: 0.95, dy: 0.5)).tap()
        XCTAssertTrue(wait(5) { declarations.value as? String == "0" })
        XCTAssertFalse(declaration.exists)
        XCTAssertTrue(usage.exists)
        declarations.coordinate(withNormalizedOffset: CGVector(dx: 0.95, dy: 0.5)).tap()
        XCTAssertTrue(wait(5) { declarations.value as? String == "1" })
        XCTAssertTrue(declaration.exists && declaration.isHittable)
        declaration.tap()

        XCTAssertTrue(wait(8) { !self.app.buttons["referenceDismiss"].exists })
        try expectSource(original)
        XCTAssertTrue(app.staticTexts["definitionContent"].exists)
        attach("Actual declaration selected without a source mutation")
        let editor = app.textViews["cherriCodeEditor"]
        XCTAssertTrue(editor.exists && editor.isHittable)
        // Typing over the revealed selection proves its real range. Navigation
        // itself must not add a source undo entry.
        editor.typeText("x")
        try expectSource("let x=1\nlet other=value")
        try history("undoSourceButton", expected: original)
        try history("redoSourceButton", expected: "let x=1\nlet other=value")
        attach("Actual reference navigation and one source undo redo")
    }
}

extension NativeCrossScopeSourceEditingUITests {
    func testActualSourceHistoryMenuRemainsAvailableAcrossToolbarChanges() throws {
        original = "let value=1\nlet other=value"
        try prepareDocument(hebrew: false)

        // Use the shipped source edit and its existing native undo manager.
        // No symbol search, compiler call or application-state injection is needed.
        let clearDeadline = ProcessInfo.processInfo.systemUptime + 8
        let clearQuery = app.buttons.matching(identifier: "clearEditorButton")
        if visible(clearQuery) == nil {
            // UI01 observed Clear Source beyond the right edge of the actual
            // horizontal completion toolbar. Scroll that real container before
            // requiring the same enabled, hittable control.
            let toolbars = app.scrollViews.containing(.button, identifier: "clearEditorButton")
            XCTAssertEqual(toolbars.count, 1)
            let toolbar = toolbars.element(boundBy: 0)
            XCTAssertTrue(toolbar.exists && toolbar.isHittable)
            XCTAssertEqual(clearQuery.count, 1)
            let offscreen = clearQuery.element(boundBy: 0)
            XCTAssertEqual(offscreen.label, "Clear Source")
            XCTAssertTrue(offscreen.exists && offscreen.isEnabled)
            let viewport = app.frame.intersection(toolbar.frame)
            XCTAssertFalse(viewport.isNull || viewport.isEmpty)
            XCTAssertGreaterThan(offscreen.frame.minX, viewport.maxX)
            attach("Actual horizontal toolbar before revealing Clear Source")
            toolbar.swipeLeft()
        }
        let clear = try button("clearEditorButton", deadline: clearDeadline)
        XCTAssertEqual(clear.label, "Clear Source")
        XCTAssertTrue(clear.isEnabled && clear.isHittable)
        clear.tap()
        let confirmation = app.alerts["Clear Document?"].buttons["Clear Document"]
        XCTAssertTrue(confirmation.waitForExistence(timeout: 5))
        XCTAssertTrue(confirmation.isEnabled && confirmation.isHittable)
        confirmation.tap()
        try expectSource("")
        try history("undoSourceButton", expected: original)

        // The retained iOS 27 failure moved Options out of overflow while its
        // enabled Redo row was already open. Require the real toolbar anchor.
        let options = app.navigationBars.descendants(matching: .any)
            .matching(identifier: "workspaceOptionsButton")
        XCTAssertTrue(wait(8) { self.visible(options) != nil })
        let anchor = try XCTUnwrap(visible(options))
        XCTAssertEqual(anchor.label, "Options")
        XCTAssertTrue(anchor.isEnabled && anchor.isHittable)
        anchor.tap()

        let query = app.descendants(matching: .any).matching(identifier: "redoSourceButton")
        XCTAssertTrue(wait(8) { self.visible(query) != nil })
        let redo = try XCTUnwrap(visible(query))
        XCTAssertEqual(redo.label, "Redo Source Edit")
        XCTAssertTrue(redo.isEnabled && redo.isHittable)
        try expectSource(original)
        attach("Actual pinned history menu before native toolbar settling")

        // This is a persistence assertion, not extra time for a missing control.
        // The original failure removed the already-visible row after about 3 s.
        let disappears = XCTNSPredicateExpectation(
            predicate: NSPredicate { _, _ in !query.firstMatch.exists }, object: nil)
        disappears.isInverted = true
        XCTAssertEqual(XCTWaiter.wait(for: [disappears], timeout: 6), .completed,
                       "The open source-history menu must retain its Redo control")
        let retained = try XCTUnwrap(visible(query))
        XCTAssertEqual(retained.label, "Redo Source Edit")
        XCTAssertTrue(retained.isEnabled && retained.isHittable)
        attach("Actual pinned history menu retained before Redo")
        retained.tap()
        try expectSource("")
        XCTAssertTrue(wait { !self.app.staticTexts["compiledStatusText"].exists })
    }
}


// Owner-reported native editor regressions. These controls exercise the shipped
// document browser, UITextView, original action cards and real system gestures.
// Screenshots and full source are retained before any code-focus transition.
extension NativeCrossScopeSourceEditingUITests {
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
            if !scrollTowardObservedControl(query, in: preview) { preview.swipeUp() }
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

    private func recoveryCloseReopen(expected: String) throws {
        let deadline = ProcessInfo.processInfo.systemUptime + 28
        let documentName = try XCTUnwrap(visible(app.navigationBars)).identifier
        XCTAssertFalse(documentName.isEmpty)
        try button("BackButton", deadline: deadline).tap()
        let fileView = app.collectionViews["File View"]
        let editor = app.textViews["cherriCodeEditor"]
        XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) {
            (!editor.exists || !editor.isHittable) && fileView.exists && fileView.isHittable
        })
        let row = fileView.cells.matching(identifier: "\(documentName), cherri")
        var target = fileThumbnailTarget(row, in: fileView)
        while target == nil && ProcessInfo.processInfo.systemUptime < deadline {
            guard fileView.exists && fileView.isHittable else { break }
            fileView.swipeUp()
            target = fileThumbnailTarget(row, in: fileView)
        }
        XCTAssertLessThan(ProcessInfo.processInfo.systemUptime, deadline)
        let saved = try XCTUnwrap(target, "The exact saved document must exist in the native browser")
        saved.cell.coordinate(withNormalizedOffset: saved.point).tap()
        XCTAssertTrue(wait(max(0, deadline - ProcessInfo.processInfo.systemUptime)) {
            editor.exists && editor.isHittable
        })
        XCTAssertEqual(try XCTUnwrap(visible(app.navigationBars)).identifier, documentName)
        try recoveryObserve("Native close and reopen preserved every source byte", expected: expected, seconds: 12)
    }

    private func recoveryShowWrap(hebrew: Bool) throws {
        let text = hebrew ? "שלום דוד" : "Hello David"
        original = "show(\"\(text)\")"
        try prepareDocument(hebrew: hebrew, livePreview: true, requireNewDocument: true)
        try recoveryCompiled()
        try recoveryBoth()
        try recoveryObserve("One authored show with no trailing newline", expected: original)
        try openWrap("Wrap in If")
        XCTAssertTrue(app.buttons["nativeWrapApply"].isEnabled)
        app.buttons["nativeWrapApply"].tap()
        XCTAssertTrue(wait(20) { !self.app.buttons["nativeWrapApply"].exists },
                      "A normal authored show must wrap through the real sheet")
        XCTAssertFalse(app.staticTexts["nativeWrapError"].exists)
        let wrapped = "if true {\nshow(\"\(text)\")\n}"
        try recoveryObserve("Actual show wrapped in If without EOF newline", expected: wrapped)
        try recoveryCompiled()
        try recoveryHistory("undoSourceButton", expected: original)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: wrapped)
        try recoveryCompiled()
    }

    func testRecoveryShowWrapWithoutFinalNewlineEnglish() throws {
        try recoveryShowWrap(hebrew: false)
    }

    func testRecoveryShowWrapWithoutFinalNewlineHebrew() throws {
        try recoveryShowWrap(hebrew: true)
    }

    private func recoveryThreeActionDrag(hebrew: Bool) throws {
        original = "wait(1)\nwait(2)\nwait(3)\n"
        try prepareDocument(hebrew: hebrew, livePreview: true)
        try recoveryCompiled()
        try selectPane("preview")
        try recoveryDrag(from: 0, to: 2, after: true)
        try recoveryBoth()
        let moved = "wait(2)\nwait(3)\nwait(1)\n"
        try recoveryObserve("First actual action moved after third", expected: moved)
        try recoveryCompiled()
        try selectPane("preview")
        for (index, value) in ["2", "3", "1"].enumerated() {
            XCTAssertEqual(try recoveryField("nativeParameter_\(index)_WFDelayTime").value as? String, value)
        }
        app.scrollViews["nativeShortcutPreview"].swipeDown()
        try recoveryDrag(from: 2, to: 0, after: false)
        try recoveryBoth()
        try recoveryObserve("Last actual action returned before first", expected: original)
        try recoveryCompiled()
        try recoveryHistory("undoSourceButton", expected: moved)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: original)
        try recoveryCompiled()
    }

    func testRecoveryThreeActionHeaderDragEnglish() throws {
        try recoveryThreeActionDrag(hebrew: false)
    }

    func testRecoveryThreeActionHeaderDragHebrew() throws {
        try recoveryThreeActionDrag(hebrew: true)
    }

    private func recoveryCrossScopeDrag(hebrew: Bool) throws {
        original = "wait(9)\nif true {\n  wait(11)\n}\nwait(7)\n"
        try prepareDocument(hebrew: hebrew, livePreview: true)
        try recoveryCompiled()
        try selectPane("preview")
        // Original compiler: Wait0, generated Number1, If2, Wait3, End4, Wait5.
        try recoveryDrag(from: 0, to: 3, after: false)
        try recoveryBoth()
        let inside = "if true {\nwait(9)\n  wait(11)\n}\nwait(7)\n"
        try recoveryObserve("Actual action inserted inside If", expected: inside)
        try recoveryCompiled()
        try selectPane("preview")
        app.scrollViews["nativeShortcutPreview"].swipeDown()
        // Current graph: generated Number0, If1, Wait2, Wait3, End4, Wait5.
        try recoveryDrag(from: 2, to: 1, after: false)
        try recoveryBoth()
        try recoveryObserve("Actual action moved outside If", expected: original)
        try recoveryCompiled()
        try recoveryHistory("undoSourceButton", expected: inside)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: original)
        try recoveryCompiled()
    }

    func testRecoveryHeaderDragIntoAndOutOfIfEnglish() throws {
        try recoveryCrossScopeDrag(hebrew: false)
    }

    func testRecoveryHeaderDragIntoAndOutOfIfHebrew() throws {
        try recoveryCrossScopeDrag(hebrew: true)
    }

    private func recoveryInlineEdits(hebrew: Bool) throws {
        original = "show(\"Seed\")\nwait(2)\n"
        try prepareDocument(hebrew: hebrew, livePreview: true)
        try recoveryCompiled()
        try recoveryBoth()
        let field = try recoveryField("nativeParameter_0_Text")
        field.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        // Dispatch to the current first responder. Repeated field.typeText or
        // tap calls could reacquire focus and conceal the reported regression.
        app.typeKey("a", modifierFlags: .command)
        app.typeText("A")
        try recoveryObserve("First scalar input before any focus transition",
                            expected: "show(\"A\")\nwait(2)\n")
        for (suffix, expected) in [("ב", "Aב"), ("\u{05B0}", "Aב\u{05B0}"), ("🙂", "Aב\u{05B0}🙂")] {
            app.typeText(suffix)
            try recoveryObserve("One Unicode input event " + expected,
                                expected: "show(\"\(expected)\")\nwait(2)\n")
            XCTAssertTrue(app.keyboards.firstMatch.exists)
        }
        app.typeKey("a", modifierFlags: .command)
        app.typeText(XCUIKeyboardKey.delete.rawValue)
        let emptied = "show(\"\")\nwait(2)\n"
        try recoveryObserve("Empty scalar source while its keyboard remains open", expected: emptied)
        XCTAssertTrue(app.keyboards.firstMatch.exists)

        let rapid = hebrew ? "שלום דוד🙂e\u{0301} 0123456789" : "Rapid David🙂e\u{0301} 0123456789"
        app.typeText(rapid)
        try recoveryObserve("Rapid scalar typing retained all Unicode units",
                            expected: "show(\"\(rapid)\")\nwait(2)\n")
        XCTAssertTrue(app.keyboards.firstMatch.exists)
        app.typeText(XCUIKeyboardKey.delete.rawValue + "!")
        let changed = String(rapid.dropLast()) + "!"
        try recoveryObserve("Backspace and replacement without leaving scalar",
                            expected: "show(\"\(changed)\")\nwait(2)\n")
        let secondLine = hebrew ? "שורה שנייה" : "Second line"
        app.typeText("\n" + secondLine)
        try recoveryObserve("Multiline scalar source before focus transition",
                            expected: "show(\"\(changed)\\n\(secondLine)\")\nwait(2)\n")
        XCTAssertTrue(app.keyboards.firstMatch.exists)

        app.typeKey("a", modifierFlags: .command)
        app.typeText(XCUIKeyboardKey.delete.rawValue)
        try recoveryObserve("Second empty edit before deletion", expected: emptied)
        try recoveryCompiled()
        try reveal("nativeActionOptions_0").tap()
        try button(hebrew ? "מחיקה" : "Delete").tap()
        let confirmation = app.alerts.firstMatch
        XCTAssertTrue(confirmation.waitForExistence(timeout: 5))
        let apply = confirmation.buttons[hebrew ? "החלה" : "Apply"]
        XCTAssertTrue(apply.exists && apply.isHittable && apply.isEnabled)
        apply.tap()
        let deleted = "wait(2)\n"
        try recoveryObserve("Confirmed action deletion updates visible code immediately", expected: deleted)
        try recoveryCompiled()
        try recoveryHistory("undoSourceButton", expected: emptied)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: deleted)
        try recoveryCompiled()

        let editor = app.textViews["cherriCodeEditor"]
        editor.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        app.typeKey("a", modifierFlags: .command)
        let fromCode = hebrew ? "קוד אל אריח" : "Code to tile"
        let finalSource = "show(\"\(fromCode)\")\nwait(7)"
        app.typeText(finalSource)
        try recoveryObserve("Actual code input preserved without trailing newline", expected: finalSource)
        try recoveryCompiled()
        XCTAssertEqual(try recoveryField("nativeParameter_0_Text").value as? String, fromCode,
                       "Typing code must update the actual native tile automatically")
        try recoveryObserve("Code-to-tile result before save or focus-dependent rebuild", expected: finalSource)
        try recoveryCloseReopen(expected: finalSource)
    }

    func testRecoveryBothImmediateScalarDeleteAndPersistenceEnglish() throws {
        try recoveryInlineEdits(hebrew: false)
    }

    func testRecoveryBothImmediateScalarDeleteAndPersistenceHebrew() throws {
        try recoveryInlineEdits(hebrew: true)
    }
}


// Candidate-only regressions for the source-map gaps found during independent
// recovery. The baseline source/build is retained separately on the native host.
extension NativeCrossScopeSourceEditingUITests {
    private func recoverySynchronizedPreviewKeepingKeyboard() throws {
        let synchronized = app.descendants(matching: .any)
            .matching(identifier: "nativePreviewSynchronizedSource").firstMatch
        let pending = app.descendants(matching: .any)
            .matching(identifier: "nativePreviewPendingSource").firstMatch
        XCTAssertTrue(wait(15) {
            synchronized.exists && !pending.exists
                && self.app.staticTexts["compiledStatusText"].exists
                && !self.app.staticTexts["pendingPreviewStatusText"].exists
                && !self.app.staticTexts["diagnosticStatusText"].exists
        }, "The current document request must reach the actual synchronized preview")
        XCTAssertTrue(app.keyboards.firstMatch.exists,
                      "Waiting for real compilation must retain the scalar first responder")
    }

    private func recoveryEmptyIfDrag(hebrew: Bool) throws {
        original = "if true {\n  wait(1)\n}\n"
        try prepareDocument(hebrew: hebrew, livePreview: true)
        try recoveryCompiled()
        try selectPane("preview")
        // Original compiler graph: Number0, If1, Wait2, End3, Nothing4.
        try recoveryDrag(from: 2, to: 1, after: false)
        try recoveryBoth()
        let outside = "  wait(1)\nif true {\n}\n"
        try recoveryObserve("Only If payload moved out, preserving indentation", expected: outside)
        try recoveryCompiled()
        try selectPane("preview")
        app.scrollViews["nativeShortcutPreview"].swipeDown()
        // Recompiled graph: Wait0, Number1, empty If2, End3, Nothing4.
        // Its lower insertion half means inside the empty authored branch,
        // immediately before End3. This is a real header drag, not a move API.
        try recoveryDrag(from: 0, to: 2, after: true)
        try recoveryBoth()
        try recoveryObserve("Actual drag restored the sole payload into empty If", expected: original)
        try recoveryCompiled()
        XCTAssertEqual(try recoveryField("nativeParameter_2_WFDelayTime").value as? String, "1")
        try recoveryHistory("undoSourceButton", expected: outside)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: original)
        try recoveryCompiled()
    }

    func testRecoverySolePayloadDragOutOfAndBackIntoIfEnglish() throws {
        try recoveryEmptyIfDrag(hebrew: false)
    }

    func testRecoverySolePayloadDragOutOfAndBackIntoIfHebrew() throws {
        try recoveryEmptyIfDrag(hebrew: true)
    }

    private func recoveryAngleLiteral(hebrew: Bool) throws {
        original = "show(\"Seed\")"
        try prepareDocument(hebrew: hebrew, livePreview: true)
        try recoveryCompiled()
        try recoveryBoth()
        let field = try recoveryField("nativeParameter_0_Text")
        field.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        app.typeKey("a", modifierFlags: .command)
        let literal = hebrew ? "שלום a<b> דוד" : "a<b>"
        app.typeText(literal)
        let source = "show(\"\(literal)\")"
        try recoveryObserve("Literal angle text is immediate source, not a token", expected: source)
        try recoverySynchronizedPreviewKeepingKeyboard()
        try recoveryObserve("Angle text after actual preview synchronization", expected: source)
        XCTAssertTrue(field.exists && field.isEnabled && field.isHittable,
                      "The recompiled literal must retain its editable native scalar")
        XCTAssertEqual(field.value as? String, literal)
        // These inputs go to the existing first responder after compilation.
        // Retapping the field here would hide focus loss or revoked editability.
        app.typeText("!")
        try recoveryObserve("Append after angle-literal compilation",
                            expected: "show(\"\(literal)!\")")
        try recoverySynchronizedPreviewKeepingKeyboard()
        app.typeText(XCUIKeyboardKey.delete.rawValue)
        try recoveryObserve("Backspace after angle-literal compilation", expected: source)
        try recoverySynchronizedPreviewKeepingKeyboard()
        let suffix = hebrew ? "ך" : "Z"
        app.typeText(suffix)
        try recoveryObserve("Subsequent scalar edit remains authorized",
                            expected: "show(\"\(literal)\(suffix)\")")
        try recoverySynchronizedPreviewKeepingKeyboard()
        app.typeText(XCUIKeyboardKey.delete.rawValue)
        try recoveryObserve("Final exact literal and EOF retained", expected: source)
    }

    func testRecoveryAngleLiteralRemainsEditableAfterCompilationEnglish() throws {
        try recoveryAngleLiteral(hebrew: false)
    }

    func testRecoveryAngleLiteralRemainsEditableAfterCompilationHebrew() throws {
        try recoveryAngleLiteral(hebrew: true)
    }

    private func recoveryRepeatEachWrap(hebrew: Bool) throws {
        let text = hebrew ? "שלום דוד" : "Hello David"
        original = "show(\"\(text)\")"
        try prepareDocument(hebrew: hebrew, livePreview: true)
        try recoveryCompiled()
        try recoveryBoth()
        try recoveryObserve("Authored show before actual Repeat Each sheet", expected: original)
        try reveal("nativeActionOptions_0").tap()
        try button(hebrew ? "עטיפה בחזרה על כל פריט" : "Wrap in Repeat Each").tap()
        let apply = app.buttons["nativeWrapApply"]
        XCTAssertTrue(apply.waitForExistence(timeout: 5))
        let fields = app.descendants(matching: .any).matching(NSPredicate(
            format: "identifier BEGINSWITH %@", "nativeWrapRepeatEachItem_"))
        let first = try XCTUnwrap(visible(fields))
        XCTAssertEqual(first.value as? String, hebrew ? "פריט 1" : "Item 1")
        attach("Original Repeat Each list sheet and localized default item")
        first.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        app.typeKey("a", modifierFlags: .command)
        let firstItem = hebrew ? "א" : "A"
        let secondItem = hebrew ? "ב" : "B"
        app.typeText(firstItem)
        XCTAssertEqual(first.value as? String, firstItem)
        try button("nativeWrapRepeatEachAddItem").tap()
        let addedItems = fields.matching(NSPredicate(format: "identifier != %@", first.identifier))
        XCTAssertTrue(wait(5) { self.visible(addedItems) != nil })
        let second = try XCTUnwrap(visible(addedItems))
        XCTAssertNotEqual(second.identifier, first.identifier)
        second.tap()
        app.typeText(secondItem)
        XCTAssertEqual(second.value as? String, secondItem)
        XCTAssertEqual(first.value as? String, firstItem)
        attach("Two list items entered through actual Repeat Each controls")
        XCTAssertTrue(apply.isEnabled && apply.isHittable)
        apply.tap()
        XCTAssertTrue(wait(20) { !apply.exists },
                      "The real Repeat Each wrapping transaction must dismiss the sheet")
        XCTAssertFalse(app.staticTexts["nativeWrapError"].exists)
        let wrapped = "for _ in [\"\(firstItem)\", \"\(secondItem)\"] {\nshow(\"\(text)\")\n}"
        try recoveryObserve("Actual Repeat Each uses discard binding and exact source", expected: wrapped)
        try recoveryCompiled()
        // Real compiler: List0, RepeatEach1, authored Show2, End3, Nothing4.
        XCTAssertEqual(try recoveryField("nativeParameter_2_Text").value as? String, text)
        try recoveryHistory("undoSourceButton", expected: original)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: wrapped)
        try recoveryCompiled()
    }

    func testRecoveryShowRepeatEachWrapEnglish() throws {
        try recoveryRepeatEachWrap(hebrew: false)
    }

    func testRecoveryShowRepeatEachWrapHebrew() throws {
        try recoveryRepeatEachWrap(hebrew: true)
    }
}


// Original P0 whole-group and catalog-choice gestures. The fixtures retain every
// branch, choice, comment and source byte; all interactions use shipped controls.
extension NativeCrossScopeSourceEditingUITests {
    func testWholeIfHeaderDragPreservesBothBranchesAndNativeHistory() throws {
        let group = "if true {\n  wait(11) // keep If body\n} else {\n  wait(12)\n}\n"
        original = "wait(7)\n" + group
        try prepareDocument(hebrew: false, livePreview: true)
        try recoveryCompiled()
        try selectPane("preview")
        // Original compiler: Wait0, Number1, If2, Wait3, Else4, Wait5, End6.
        // Lifting the original If header must include both branches and its
        // generated condition producer, without selecting any individual row.
        try recoveryDrag(from: 2, to: 0, after: false)
        try recoveryBoth()
        let moved = group + "wait(7)\n"
        try recoveryObserve("Whole If header moved both branches before Wait", expected: moved)
        try recoveryCompiled()
        try recoveryHistory("undoSourceButton", expected: original)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: moved)
        try recoveryCompiled()
        XCTAssertFalse(app.webViews.firstMatch.exists)
    }

    func testWholeMenuHeaderDragPreservesAllChoicesAndNativeHistory() throws {
        let group = "menu(\"Pick a path\") {\ncase \"First\" {\n  wait(11) // keep Menu body\n}\ncase \"Second\" {\n  wait(12)\n}\n}\n"
        original = "wait(7)\n" + group
        try prepareDocument(hebrew: true, livePreview: true)
        try recoveryCompiled()
        try selectPane("preview")
        // Original compiler: Wait0, Menu1, Case2, Wait3, Case4, Wait5, End6.
        try recoveryDrag(from: 1, to: 0, after: false)
        try recoveryBoth()
        let moved = group + "wait(7)\n"
        try recoveryObserve("Whole Menu header moved every choice in Hebrew UI", expected: moved)
        try recoveryCompiled()
        try recoveryHistory("undoSourceButton", expected: original)
        try recoveryCompiled()
        try recoveryHistory("redoSourceButton", expected: moved)
        try recoveryCompiled()
        XCTAssertFalse(app.webViews.firstMatch.exists)
    }

    func testCatalogEnumPickerPublishesWireValueBeforeCodeFocusHebrew() throws {
        original = "// שָׁלוֹם 👩‍💻\ngetDeviceDetail(\"Device Name\")\nwait(7)\n"
        try prepareDocument(hebrew: true, livePreview: true)
        try recoveryCompiled()
        try recoveryBoth()
        let identifier = "nativeParameter_0_WFDeviceDetail"
        let picker = try recoveryField(identifier)
        XCTAssertEqual(picker.value as? String, "Device Name")
        picker.tap()
        let choice = app.descendants(matching: .any).matching(identifier: identifier + "_option_2")
        XCTAssertTrue(wait(8) { self.visible(choice) != nil })
        let option = try XCTUnwrap(visible(choice))
        XCTAssertEqual(option.label, "Device Model", "The picker must display the original catalog wire value")
        XCTAssertTrue(option.isEnabled && option.isHittable)
        option.tap()
        let changed = original.replacingOccurrences(of: "\"Device Name\"", with: "\"Device Model\"")
        try recoveryObserve("Catalog choice published before Code focus or Build", expected: changed)
        XCTAssertEqual(try recoveryField(identifier).value as? String, "Device Model")
        try recoveryCompiled()

        // Only after proving immediate publication do we focus the real editor
        // and send physical-keyboard events through the native responder chain.
        // These are the same single-step history endpoints as the button tests.
        let editor = app.textViews["cherriCodeEditor"]
        editor.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        app.typeKey("z", modifierFlags: .command)
        try recoveryObserve("Command Z restored the original enum source", expected: original)
        try recoveryCompiled()
        XCTAssertEqual(try recoveryField(identifier).value as? String, "Device Name")
        app.typeKey("z", modifierFlags: [.command, .shift])
        try recoveryObserve("Shift Command Z restored the selected enum source", expected: changed)
        try recoveryCompiled()
        XCTAssertEqual(try recoveryField(identifier).value as? String, "Device Model")

        let preview = app.scrollViews["nativeShortcutPreview"]
        app.typeKey("1", modifierFlags: .command)
        XCTAssertTrue(wait(8) {
            editor.exists && editor.isHittable && (!preview.exists || !preview.isHittable)
        }, "Command 1 must show Code alone")
        try recoveryObserve("Command 1 retained exact source", expected: changed)
        app.typeKey("2", modifierFlags: .command)
        XCTAssertTrue(wait(8) {
            preview.exists && preview.isHittable && (!editor.exists || !editor.isHittable)
        }, "Command 2 must show Visual alone")
        XCTAssertEqual(try recoveryField(identifier).value as? String, "Device Model")
        attach("Command 2 showed the original native preview")
        app.typeKey("3", modifierFlags: .command)
        XCTAssertTrue(wait(8) {
            editor.exists && editor.isHittable && preview.exists && preview.isHittable
        }, "Command 3 must restore Both without a toolbar tap")
        try recoveryObserve("Command 3 restored Both with every source byte intact", expected: changed)
    }
}
