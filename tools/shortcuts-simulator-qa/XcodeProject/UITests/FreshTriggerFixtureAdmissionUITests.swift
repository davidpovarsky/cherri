import XCTest

/// These selectors never enable an automation, open a shortcut URL, tap Run, or
/// assert causal execution. They are separate from every historical event test.
final class FreshTriggerFixtureAdmissionUITests: XCTestCase {
    func testFreshProfileIsolationWithOwnedCleanup() throws {
        try inspectOwnedFixture(requireTargetOff: true)
    }

    func testDisableFreshOwnedAutomation() throws {
        try inspectOwnedFixture(requireTargetOff: false)
    }

    private func inspectOwnedFixture(requireTargetOff: Bool) throws {
        continueAfterFailure = false
        executionTimeAllowance = 240
        let environment = ProcessInfo.processInfo.environment
        let profile = try FreshTriggerFixtureProfile.load(environment: environment)
        let path = try XCTUnwrap(environment["CHERRI_FRESH_TRIGGER_OUTPUT"])
        try FreshTriggerFixtureProfile.require(
            path.hasPrefix("/") && URL(fileURLWithPath: path).resolvingSymlinksInPath().path == path,
            "FRESH_UI_OUTPUT_PATH")
        try FreshTriggerFixtureProfile.require(!FileManager.default.fileExists(atPath: path),
                                                "FRESH_UI_OUTPUT_EXISTS")
        let directory = URL(fileURLWithPath: path, isDirectory: true)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false,
                                                attributes: [.posixPermissions: 0o700])
        let session = FreshTriggerAutomationCleanup(profile: profile, directory: directory)
        // XCTest runs registered teardown blocks after a thrown error or failed
        // assertion. Register before the first native UI access.
        addTeardownBlock { try session.disableOwnedTargetAndAudit() }
        try session.openAutomation()
        try session.requireHistoricalOff(stage: "before")
        let target = try session.findToggle(name: profile.name, label: profile.automationLabel)
        let value = try XCTUnwrap(target.value as? String)
        try session.capture("owned-before")
        try FreshTriggerFixtureProfile.require(["0", "1"].contains(value), "FRESH_UI_TARGET_STATE")
        if requireTargetOff {
            try FreshTriggerFixtureProfile.require(value == "0", "FRESH_UI_TARGET_MUST_START_OFF")
        }
        try session.write([
            "schema": "cherri-fresh-trigger-ui-admission/1",
            "scope": "IMPORT_IDENTITY_AND_OFF_STATE_ONLY",
            "name": profile.name, "nonce": profile.nonce,
            "workflowUUID": profile.workflowUUID, "rowId": profile.rowId,
            "nativeBefore": value, "historicalRowsObservedOff": profile.requiredOffAutomations.count,
            "manualShortcutRunRequested": false, "automationEventURLDispatchedByTest": false,
            "automaticTriggerVerified": false, "formalAcceptanceGranted": false
        ], filename: "admission.original.json")
    }
}

/// Only normal Shortcuts UI is used. The cleanup capability is restricted to one
/// freshly imported, root-pinned name; historical rows are observed, never tapped.
private final class FreshTriggerAutomationCleanup {
    private let profile: FreshTriggerFixtureProfile
    private let directory: URL
    private let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
    private var cleanupStarted = false

    init(profile: FreshTriggerFixtureProfile, directory: URL) {
        self.profile = profile
        self.directory = directory
    }

    private func require(_ condition: Bool, _ code: String) throws {
        try FreshTriggerFixtureProfile.require(condition, code)
    }

    func write(_ value: [String: Any], filename: String) throws {
        try JSONSerialization.data(withJSONObject: value, options: [.sortedKeys, .prettyPrinted])
            .write(to: directory.appendingPathComponent(filename), options: .withoutOverwriting)
    }

    func capture(_ stage: String) throws {
        let text = Data(shortcuts.debugDescription.utf8)
        try require(text.count <= 2 * 1024 * 1024, "FRESH_UI_AX_BOUND")
        try text.write(to: directory.appendingPathComponent(stage + ".ax.txt"), options: .withoutOverwriting)
        try XCUIScreen.main.screenshot().pngRepresentation
            .write(to: directory.appendingPathComponent(stage + ".png"), options: .withoutOverwriting)
    }

    func openAutomation() throws {
        shortcuts.activate()
        try require(shortcuts.wait(for: .runningForeground, timeout: 10), "FRESH_UI_SHORTCUTS_FOREGROUND")
        let automationBars = shortcuts.navigationBars.matching(identifier: "Automation")
        try require(automationBars.count <= 1, "FRESH_UI_AUTOMATION_AMBIGUOUS")
        if automationBars.count == 1 { return }
        let all = shortcuts.navigationBars.matching(identifier: "All Shortcuts")
        try require(all.count <= 1, "FRESH_UI_LIBRARY_AMBIGUOUS")
        if all.count == 1 {
            let back = all.buttons.matching(NSPredicate(
                format: "identifier == 'BackButton' AND label == 'Library'"))
                .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
            try require(back.count == 1, "FRESH_UI_LIBRARY_BACK")
            back[0].tap()
            try require(shortcuts.navigationBars.matching(identifier: "Library")
                .firstMatch.waitForExistence(timeout: 10), "FRESH_UI_LIBRARY_TIMEOUT")
        }
        try require(shortcuts.navigationBars.matching(identifier: "Library").count == 1, "FRESH_UI_LIBRARY")
        let sidebar = shortcuts.descendants(matching: .any).matching(identifier: "library.sidebar")
            .allElementsBoundByIndex
        try require(sidebar.count == 1, "FRESH_UI_SIDEBAR")
        let buttons = sidebar[0].buttons.matching(NSPredicate(format: "label == 'Automation'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        try require(buttons.count == 1, "FRESH_UI_AUTOMATION_BUTTON")
        buttons[0].tap()
        try require(automationBars.firstMatch.waitForExistence(timeout: 10) && automationBars.count == 1,
                    "FRESH_UI_AUTOMATION_TIMEOUT")
    }

    func findToggle(name: String, label: String) throws -> XCUIElement {
        // Preserve the original entity selector's twelve-page search bound.
        for page in 0..<12 {
            let rows = shortcuts.switches.matching(NSPredicate(format: "label == %@", label))
                .allElementsBoundByIndex
            try require(rows.count <= 1, "FRESH_UI_DUPLICATE_ROW")
            if let row = rows.first {
                try require(row.staticTexts.matching(NSPredicate(format: "label == %@", name)).count == 1,
                            "FRESH_UI_ROW_NAME")
                let controls = row.switches.matching(NSPredicate(format: "label == 'Automation Toggle'"))
                    .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
                try require(controls.count <= 1, "FRESH_UI_DUPLICATE_TOGGLE")
                if let control = controls.first { return control }
            }
            if page < 11 {
                if page < 5 { shortcuts.swipeDown() } else { shortcuts.swipeUp() }
            }
        }
        throw FreshTriggerFixtureProfile.Failure(code: "FRESH_UI_ROW_NOT_FOUND")
    }

    func requireHistoricalOff(stage: String) throws {
        for (index, row) in profile.requiredOffAutomations.enumerated() {
            let toggle = try findToggle(name: row.0, label: row.1)
            try require(toggle.value as? String == "0", "FRESH_UI_HISTORICAL_ROW_ON_" + String(index))
        }
        try capture("historical-off-" + stage)
    }

    func disableOwnedTargetAndAudit() throws {
        try require(!cleanupStarted, "FRESH_UI_CLEANUP_ALREADY_ATTEMPTED")
        cleanupStarted = true
        var screenshotError: Error?
        var result: [String: Any] = [
            "schema": "cherri-fresh-trigger-owned-cleanup/1",
            "name": profile.name, "nonce": profile.nonce,
            "workflowUUID": profile.workflowUUID, "rowId": profile.rowId,
            "cleanupCompleted": false, "ownedOffTapCount": 0, "otherAutomationTapCount": 0,
            "manualShortcutRunRequested": false, "automationEventURLDispatchedByTest": false,
            "automaticTriggerVerified": false, "formalAcceptanceGranted": false
        ]
        do {
            try openAutomation()
            let toggle = try findToggle(name: profile.name, label: profile.automationLabel)
            guard let before = toggle.value as? String, ["0", "1"].contains(before) else {
                throw FreshTriggerFixtureProfile.Failure(code: "FRESH_UI_CLEANUP_STATE_UNKNOWN")
            }
            result["nativeBefore"] = before
            // A capture failure must not skip disabling the identified owned row.
            do { try capture("cleanup-before") } catch { screenshotError = error }
            if before == "1" {
                toggle.tap()
                result["ownedOffTapCount"] = 1
                let off = XCTNSPredicateExpectation(predicate: NSPredicate(format: "value == '0'"), object: toggle)
                try require(XCTWaiter.wait(for: [off], timeout: 10) == .completed, "FRESH_UI_CLEANUP_OFF_TIMEOUT")
            }
            try require(toggle.value as? String == "0", "FRESH_UI_CLEANUP_NOT_OFF")
            result["nativeAfter"] = "0"
            do { try capture("cleanup-after") } catch { if screenshotError == nil { screenshotError = error } }
            try requireHistoricalOff(stage: "after-cleanup")
            if let error = screenshotError { throw error }
            result["cleanupCompleted"] = true
            result["observedUTC"] = ISO8601DateFormatter().string(from: Date())
            try write(result, filename: "cleanup.original.json")
        } catch {
            result["error"] = String(describing: error)
            result["observedUTC"] = ISO8601DateFormatter().string(from: Date())
            try? write(result, filename: "cleanup.failed.original.json")
            throw error
        }
    }
}
