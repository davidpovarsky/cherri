import XCTest

/// Actual native SwiftUI field editing with the existing bounded document startup.
final class CherriPreviewDocumentUITests: XCTestCase {
    private var app: XCUIApplication!
    private enum Stop: Error { case failed }

    override func setUpWithError() throws {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = [
            "--uitesting",
            "-AppleLanguages", "(en)",
            "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')",
            // The existing AppStorage option is disabled only in the launch
            // argument domain. Every compilation below requires a real Build tap.
            "-Cherri.livePreview", "NO",
        ]
        app.launch()
    }

    override func tearDownWithError() throws {
        app = nil
    }

    private struct Controls {
        let state: CherriEditorStartupObservation
        let creation: XCUIElement?

        func recheckingForeground(_ value: Bool) -> Self {
            Self(state: state.recheckingForeground(value), creation: creation)
        }
    }

    private func startupControls(_ scope: CherriEditorStartupControlScope) -> Controls {
        let window = app.windows.firstMatch.exists
        let foreground = app.state == .runningForeground
        let matched = scope.resolve(
            creation: {
                app.buttons.matching(NSPredicate(
                    format: "identifier == %@ OR label == %@", "Create Document", "Create Document"))
                    .allElementsBoundByAccessibilityElement
            },
            editor: {
                app.textViews.matching(NSPredicate(format: "identifier == %@", "cherriCodeEditor"))
                    .allElementsBoundByAccessibilityElement
            }
        )
        let state: CherriEditorStartupObservation
        if scope == .editorOnly {
            state = .matchedEditor(windowExists: window, appRunningForeground: foreground,
                                   editorCount: matched.editors.count,
                                   editorHittable: { matched.editors[0].isHittable })
        } else {
            state = .matchedControls(
                windowExists: window, appRunningForeground: foreground,
                createDocumentCount: matched.creation.count, editorCount: matched.editors.count,
                createDocumentHittable: { matched.creation[0].isHittable },
                editorHittable: { matched.editors[0].isHittable }
            )
        }
        let current = state.recheckingForeground(app.state == .runningForeground)
        return Controls(state: current,
                        creation: current.createDocumentHittable && !current.editorExists
                            ? matched.creation.first : nil)
    }

    /// Uses the unchanged shared 28-second decision budget, 10-second window
    /// allowance and 6-second document-control allowance. A late/failed predicate
    /// never authorizes a fallback creation tap; at most one document is created.
    private func openedEditor() throws -> XCUIElement {
        var deadline = CherriEditorStartupDeadline()
        let window = app.windows.firstMatch
        let windowReady = window.waitForExistence(timeout: deadline.remaining(maximum: 10))
        guard windowReady, CherriLocalDocumentBrowserStartup.prepare(app, deadline: deadline.diagnosticStartedAt + CherriEditorStartupDeadline.budgetSeconds) else {
            XCTFail("The real local Cherri folder must be selected within the original startup budget")
            throw Stop.failed
        }
        let first = startupControls(.documentAndEditor)
        guard windowReady, first.state.windowExists, first.state.appRunningForeground,
              deadline.remaining() > 0 else {
            XCTFail("Preview requires a foreground app window within the existing startup budget")
            throw Stop.failed
        }
        if !first.state.editorExists {
            var controls = first
            if deadline.needsDocumentWait(first.state) {
                let observations = CherriEditorStartupWaitObservation<Controls>(phase: .document)
                let completed = CherriEditorStartupPollingWait.evaluate(
                    deadline: ProcessInfo.processInfo.systemUptime + deadline.remaining(maximum: 6)
                ) {
                    let observed = self.startupControls(.documentAndEditor)
                    return observations.record(observed, state: observed.state)
                }
                guard let observed = observations.takeCompleted(waitCompleted: completed) else {
                    XCTFail("Preview document readiness did not complete within the original allowance")
                    throw Stop.failed
                }
                controls = observed.recheckingForeground(app.state == .runningForeground)
            }
            if let create = controls.creation, deadline.claimDocumentCreation(controls.state) {
                create.tap()
            }
        }
        let editor = app.textViews["cherriCodeEditor"]
        let scope: CherriEditorStartupControlScope = deadline.documentCreationIssued ? .editorOnly : .documentAndEditor
        let observations = CherriEditorStartupWaitObservation<Controls>(phase: .editor)
        let completed = CherriEditorStartupPollingWait.evaluate(
            deadline: ProcessInfo.processInfo.systemUptime + deadline.remaining()
        ) {
            let observed = self.startupControls(scope)
            return observations.record(observed, state: observed.state)
        }
        guard let observed = observations.takeCompleted(waitCompleted: completed),
              deadline.accepts(observed.state.recheckingForeground(app.state == .runningForeground),
                               waitCompleted: completed) else {
            XCTFail("Preview editor must be interactive within the unchanged startup budget")
            throw Stop.failed
        }
        return editor
    }

    private func wait(_ seconds: TimeInterval = 5, _ predicate: @escaping () -> Bool) -> Bool {
        let expectation = XCTNSPredicateExpectation(predicate: NSPredicate { _, _ in predicate() }, object: nil)
        return XCTWaiter.wait(for: [expectation], timeout: seconds) == .completed
    }

    private func require(_ condition: Bool, _ message: String) throws {
        guard condition else {
            XCTFail(message)
            throw Stop.failed
        }
    }

    private func expectSource(_ editor: XCUIElement, _ source: String, timeout: TimeInterval = 5) throws {
        let matched = wait(timeout) {
            guard editor.exists, let value = editor.value as? String else { return false }
            return value.utf16.elementsEqual(source.utf16)
        }
        if !matched {
            // Retain bounded mismatch geometry and hashes, never arbitrary source.
            let observed = (editor.value as? String) ?? ""
            let expectedUnits = Array(source.utf16)
            let observedUnits = Array(observed.utf16)
            let commonCount = min(expectedUnits.count, observedUnits.count)
            let mismatch = (0..<commonCount).first { expectedUnits[$0] != observedUnits[$0] }
                ?? commonCount
            let receipt: [String: Any] = [
                "expectedSha256": CherriJoinedContract.digest(source),
                "observedSha256": CherriJoinedContract.digest(observed),
                "expectedUTF16Length": expectedUnits.count,
                "observedUTF16Length": observedUnits.count,
                "firstMismatchUTF16Offset": mismatch,
                "hasGeneratedParenthesisSuffix": observed.utf16.elementsEqual((source + ")").utf16),
            ]
            let attachment = XCTAttachment(data: try JSONSerialization.data(withJSONObject: receipt),
                                           uniformTypeIdentifier: "public.json")
            attachment.name = "Preview exact source mismatch"
            attachment.lifetime = .keepAlways
            add(attachment)
        }
        try require(matched, "Preview editor must contain the exact current synthetic UTF-16 source")
    }

    /// No source or title is logged. Only an observed empty editor permits typing
    /// the fixed synthetic fixture; a failed reset stops this test.
    private func replaceSource(_ editor: XCUIElement, _ source: String,
                               generatingClosingParenthesis: Bool = false) throws {
        let clear = app.buttons["clearEditorButton"]
        try require(clear.waitForExistence(timeout: 2) && clear.isHittable,
                    "Preview requires the existing Clear action")
        clear.tap()
        let resetDeadline = ProcessInfo.processInfo.systemUptime + 5
        let confirm = app.alerts["Clear Document?"].buttons["Clear Document"]
        try require(wait(max(0, resetDeadline - ProcessInfo.processInfo.systemUptime)) {
            confirm.exists && confirm.isHittable
        } && ProcessInfo.processInfo.systemUptime < resetDeadline,
                    "The real Clear confirmation must fit the original reset budget")
        confirm.tap()
        let remaining = resetDeadline - ProcessInfo.processInfo.systemUptime
        try require(remaining > 0, "Clear must leave time for the original empty-source observation")
        try expectSource(editor, "", timeout: remaining)
        try require(ProcessInfo.processInfo.systemUptime <= resetDeadline,
                    "Clear confirmation and empty source must share the original five seconds")
        try require(wait {
            !self.app.staticTexts["diagnosticStatusText"].exists
                && !self.app.staticTexts["diagnosticItem_0"].exists
                && !self.app.staticTexts["compiledStatusText"].exists
                && !self.app.buttons["shareSignedShortcutButton"].exists
        }, "Clearing source must invalidate old diagnostics, compilation and signed export")
        if !source.isEmpty {
            editor.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
            try require(app.keyboards.firstMatch.waitForExistence(timeout: 2),
                        "Preview synthetic typing requires the real keyboard")
            if generatingClosingParenthesis {
                try require(source.hasSuffix(")"),
                            "The authored completion fixture must include its generated parenthesis")
                // Real keyboard input intentionally exercises the existing token
                // completion contract. The caret stays before the generated ')'.
                editor.typeText(String(source.dropLast()))
            } else {
                editor.typeText(source)
            }
            try expectSource(editor, source)
        }
    }

    private func build(_ editor: XCUIElement, source: String, succeeds: Bool) throws {
        try expectSource(editor, source)
        let button = app.buttons["buildButton"]
        try require(wait { button.exists && button.isHittable && button.isEnabled },
                    "Preview Build must be enabled and hittable")
        button.tap()
        let compiled = app.staticTexts["compiledStatusText"]
        let diagnostic = app.staticTexts["diagnosticStatusText"]
        try require(wait(8) {
            succeeds ? (compiled.exists && !diagnostic.exists)
                     : (diagnostic.exists && !compiled.exists)
        }, succeeds ? "Preview current source must compile through Build"
                    : "Preview invalid current source must render a diagnostic")
        try expectSource(editor, source)
    }

    private func observedSource(_ editor: XCUIElement) throws -> String {
        try XCTUnwrap(editor.value as? String, "The real editor value is required")
    }


    @discardableResult
    private func pane(_ name: String) throws -> [String: Any] {
        let control = app.segmentedControls.buttons[name]
        let exists = control.exists
        if exists {
            let hittable = control.isHittable
            try require(hittable, "The real workspace pane must be selectable")
            control.tap()
            return ["target": name, "exists": exists, "hittable": hittable,
                    "tapIssued": true, "selectionObserved": false]
        }
        return ["target": name, "exists": exists, "hittable": NSNull(),
                "tapIssued": false, "selectionObserved": false]
    }

    private func fields(_ key: String, value: String,
                        trace: CherriUIReadinessTrace? = nil) -> [XCUIElement] {
        let native = app.scrollViews["nativeShortcutPreview"]
        let nativeExists = native.exists
        guard nativeExists else {
            trace?.fields(nativeExists: nativeExists, candidateCount: 0, matchingCount: 0)
            return []
        }
        let predicate = NSPredicate(format: "identifier BEGINSWITH %@ AND (label == %@ OR identifier ENDSWITH %@)",
                                    "nativeParameter_", key, "_" + key)
        let candidates = native.textViews.matching(predicate).allElementsBoundByAccessibilityElement
            + native.textFields.matching(predicate).allElementsBoundByAccessibilityElement
        let matches = candidates.filter { ($0.value as? String)?.utf16.elementsEqual(value.utf16) == true }
        trace?.fields(nativeExists: nativeExists, candidateCount: candidates.count, matchingCount: matches.count)
        return matches
    }

    private func field(_ key: String, value: String,
                       boundary: CherriUIReadinessTrace.Boundary? = nil,
                       pane: [String: Any]? = nil) throws -> XCUIElement {
        let trace = boundary.map { CherriUIReadinessTrace($0, pane: pane) }
        var lastObservedMatchCount: Int? = nil
        let fieldReady = wait(8) {
            lastObservedMatchCount = self.fields(key, value: value, trace: trace).count
            return lastObservedMatchCount == 1
        }
        trace?.finish(waitCompleted: fieldReady)
        try require(fieldReady,
                    "Exactly one actual native editable field must expose key \(key) and synthetic value \(value); last observed matches: \(lastObservedMatchCount.map { String($0) } ?? "NOT_OBSERVED")")
        return try XCTUnwrap(fields(key, value: value).first)
    }

    /// Uses the actual native text control. No compiler call, JS injection,
    /// app-state injection or convenience preview button is used.
    private func replaceField(_ field: XCUIElement, old: String, new: String) throws {
        try require(field.isHittable, "The actual native field must be hittable")
        field.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.5)).tap()
        try require(app.keyboards.firstMatch.waitForExistence(timeout: 3), "Real field editing requires the keyboard")
        field.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: old.utf16.count) + new)
        try require(wait { (field.value as? String)?.utf16.elementsEqual(new.utf16) == true },
                    "The original native field must contain the exact typed value before blur")
    }

    private func previewStage(_ stage: String, source: String, elapsed: Double? = nil) throws {
        var value: [String: Any] = [
            "schema": "cherri-native-preview-ui/1", "stage": stage,
            "renderer": "swiftui",
            "sourceSha256": CherriJoinedContract.digest(source),
            "testId": "CherriPreviewDocumentUITests/testBRG28ActualWebKitFieldEditAndNumericRejectionUI",
        ]
        if let elapsed { value["elapsedSeconds"] = elapsed }
        let bytes = try JSONSerialization.data(withJSONObject: value, options: [.sortedKeys])
        print("CHERRI_NATIVE_PREVIEW_UI \(String(decoding: bytes, as: UTF8.self))")
    }

    func testBRG28ActualWebKitFieldEditAndNumericRejectionUI() throws {
        let source = "// BRG28 public source preserved\nshow(\"BRG28_KEEP\")\nshow(\"BRG28_EDIT\")\nwait(2)\n// שלום 🍒 preserve tail\n"
        let updated = source.replacingOccurrences(of: "show(\"BRG28_EDIT\")", with: "show(\"BRG28_CHANGED\")")
        let editor = try openedEditor()
        try replaceSource(editor, source)
        try build(editor, source: source, succeeds: true)
        try previewStage("actual-source-built", source: source)
        let initialPane = try pane("Preview")
        let target = try field("Text", value: "BRG28_EDIT", boundary: .firstText, pane: initialPane)
        let kept = try field("Text", value: "BRG28_KEEP", boundary: .keptText, pane: initialPane)
        let started = ProcessInfo.processInfo.systemUptime
        try replaceField(target, old: "BRG28_EDIT", new: "BRG28_CHANGED")
        // Blur through another real native field; this invokes the existing
        // checked source-map -> rebuild -> atomic publication route.
        kept.tap()
        try pane("Code")
        try expectSource(editor, updated)
        try require(app.staticTexts["compiledStatusText"].exists
                    && !app.staticTexts["diagnosticStatusText"].exists
                    && !app.buttons["shareSignedShortcutButton"].exists,
                    "The committed edit requires its successful new native compilation and no stale signature")
        try previewStage("source-and-native-rebuild-published", source: updated,
                         elapsed: ProcessInfo.processInfo.systemUptime - started)
        try pane("Preview")
        _ = try field("Text", value: "BRG28_CHANGED")
        _ = try field("Text", value: "BRG28_KEEP")
        try require(fields("Text", value: "BRG28_EDIT").isEmpty, "The old rendered value must be gone")
        try previewStage("new-native-graph-rendered", source: updated)

        let number = try field("WFDelayTime", value: "2")
        try replaceField(number, old: "2", new: "invalid-number")
        (try field("Text", value: "BRG28_KEEP")).tap()
        _ = try field("WFDelayTime", value: "2")
        try pane("Code")
        try expectSource(editor, updated)
        try require(app.staticTexts["compiledStatusText"].exists
                    && !app.buttons["shareSignedShortcutButton"].exists,
                    "Rejected numeric native input must preserve the committed source and preview")
        try previewStage("invalid-dom-number-preserved-source", source: updated)
        print("CHERRI_NATIVE_PREVIEW_UI_CHECKPOINT=BRG28_WEBKIT_FIELDS_COMPLETE")
    }
    /// RP41 owns this actual mapped-and-generated native workflow. The complete
    /// source, comments and unrelated calls are checked through the real editor.
    func testRP41ActualMappedAndGeneratedPreviewSourceUI() throws {
        let contract = try CherriJoinedContract(
            testId: "CherriPreviewDocumentUITests/testRP41ActualMappedAndGeneratedPreviewSourceUI"
        )
        let fixture = try contract.fixture("rp41-expanded-preview")
        let editor = try openedEditor()
        try replaceSource(editor, fixture.source)
        try build(editor, source: fixture.source, succeeds: true)
        try contract.stage("expanded-native-source-built", inputSource: fixture.source,
                           observedSource: observedSource(editor))

        try pane("Preview")
        let mapped = try field("WFDelayTime", value: "2")
        let generated = try field("WFNumberActionNumber", value: "1")
        try replaceField(mapped, old: "2", new: "9")
        generated.tap()
        try pane("Code")
        try expectSource(editor, fixture.expectedSource)
        try require(app.staticTexts["compiledStatusText"].exists
                    && !app.staticTexts["diagnosticStatusText"].exists
                    && !app.buttons["shareSignedShortcutButton"].exists,
                    "RP41 mapped source publication requires its current native rebuild")
        try contract.stage("only-mapped-source-region-published", inputSource: fixture.source,
                           observedSource: observedSource(editor))

        try pane("Preview")
        _ = try field("WFDelayTime", value: "9")
        try require(fields("WFDelayTime", value: "2").isEmpty,
                    "RP41 must render the newly compiled mapped value")
        _ = try field("WFNumberActionNumber", value: "1")
        try pane("Code")
        try expectSource(editor, fixture.expectedSource)
        try contract.stage("mapped-native-graph-rendered", inputSource: fixture.source,
                           observedSource: observedSource(editor))
        try pane("Preview")
        let generatedAgain = try field("WFNumberActionNumber", value: "1")

        // The Bool condition's Number action is compiler-generated. Editing its
        // actual native field must reach the source-map rejection, not a
        // test convenience button or an invented out-of-range action index.
        try replaceField(generatedAgain, old: "1", new: "0")
        (try field("WFDelayTime", value: "9")).tap()
        let diagnostic = app.staticTexts["diagnosticStatusText"]
        try require(wait {
            diagnostic.exists
                && diagnostic.label.contains("Visual edit cannot safely update this source")
                && diagnostic.label.contains("Source preserved.")
        }, "RP41 generated action editing must display the actual read-only-source explanation")
        try pane("Code")
        try expectSource(editor, fixture.expectedSource)
        try require(!app.buttons["shareSignedShortcutButton"].exists,
                    "A rejected generated edit must not publish a signed artifact")
        try contract.stage("generated-edit-explained-source-preserved", inputSource: fixture.source,
                           observedSource: observedSource(editor))

        // Rebuilding that unchanged document independently confirms which value
        // remains authoritative after the rejected native candidate.
        try build(editor, source: fixture.expectedSource, succeeds: true)
        try pane("Preview")
        _ = try field("WFNumberActionNumber", value: "1")
        _ = try field("WFDelayTime", value: "9")
        try require(fields("WFNumberActionNumber", value: "0").isEmpty,
                    "The rejected generated value must not enter the rebuilt native graph")
        try pane("Code")
        try expectSource(editor, fixture.expectedSource)
        try contract.stage("unchanged-source-native-rebuild-confirmed", inputSource: fixture.source,
                           observedSource: observedSource(editor))
        try contract.finish()
    }

    /// New route coverage supplements, rather than substitutes for, the original
    /// BRG28/RP41 contracts. The historical method identities above remain exact.
    func testNativeOnlyFieldsAndClearConfirmationPreserveSourceUI() throws {
        let source = "// Native source remains exact\nshow(\"NATIVE_KEEP\")\nshow(\"NATIVE_EDIT\")\n// שלום 🍒 preserve tail\n"
        let updated = source.replacingOccurrences(of: "show(\"NATIVE_EDIT\")", with: "show(\"NATIVE_CHANGED\")")
        let editor = try openedEditor()
        try replaceSource(editor, source)
        try build(editor, source: source, succeeds: true)
        try pane("Preview")
        let native = app.scrollViews["nativeShortcutPreview"]
        try require(wait(3) { native.exists && native.isHittable },
                    "The shipping preview route must expose a real native container")
        try require(!app.webViews.firstMatch.exists, "The native editor must not create a WebView")
        try require(native.otherElements["nativeAction_0"].exists,
                    "The native container must expose an actual original action row")
        let target = try field("Text", value: "NATIVE_EDIT")
        let kept = try field("Text", value: "NATIVE_KEEP")
        try replaceField(target, old: "NATIVE_EDIT", new: "NATIVE_CHANGED")
        kept.tap()
        try pane("Code")
        try expectSource(editor, updated)
        try require(app.staticTexts["compiledStatusText"].exists
                    && !app.staticTexts["diagnosticStatusText"].exists
                    && !app.buttons["shareSignedShortcutButton"].exists,
                    "A committed native field requires its current rebuild and no stale signed artifact")
        try pane("Preview")
        _ = try field("Text", value: "NATIVE_CHANGED")
        _ = try field("Text", value: "NATIVE_KEEP")
        try require(fields("Text", value: "NATIVE_EDIT").isEmpty && !app.webViews.firstMatch.exists,
                    "Recompiled native state must replace the old field and remain WebView-free")
        try pane("Code")

        let clear = app.buttons["clearEditorButton"]
        try require(clear.exists && clear.isHittable, "Clear must be the real user action")
        clear.tap()
        let cancelDeadline = ProcessInfo.processInfo.systemUptime + 5
        let alert = app.alerts["Clear Document?"]
        let cancel = alert.buttons["Cancel"]
        try require(wait(max(0, cancelDeadline - ProcessInfo.processInfo.systemUptime)) {
            alert.exists && cancel.exists && cancel.isHittable
        } && ProcessInfo.processInfo.systemUptime < cancelDeadline,
                    "Destructive Clear must present a real cancel option")
        try require((editor.value as? String)?.utf16.elementsEqual(updated.utf16) == true,
                    "Presenting Clear must not alter source before confirmation")
        cancel.tap()
        let cancelRemaining = cancelDeadline - ProcessInfo.processInfo.systemUptime
        try require(cancelRemaining > 0, "Cancel must finish within its bounded transition")
        try expectSource(editor, updated, timeout: cancelRemaining)
        try require(ProcessInfo.processInfo.systemUptime <= cancelDeadline && !alert.exists,
                    "Cancel must dismiss the actual confirmation and preserve the entire source")
        try require(app.staticTexts["compiledStatusText"].exists,
                    "Cancelling Clear must retain the current compiled preview")

        // This helper uses the same destructive confirmation, not a fixture hook.
        try replaceSource(editor, "")
        try pane("Preview")
        try require(!native.exists && !app.webViews.firstMatch.exists,
                    "Confirmed Clear must remove the stale native graph without creating a WebView")
        try pane("Code")
        try expectSource(editor, "")
        print("CHERRI_NATIVE_PREVIEW_UI_CHECKPOINT=NATIVE_ONLY_FIELDS_AND_CONFIRMED_CLEAR_COMPLETE")
    }

}
