import XCTest

/// One normal Apple permission grant and one synthetic local notification.
/// Scheduling and delivery evidence remain separate from Shortcuts execution.
final class TriggerNotificationPermissionUITests: XCTestCase {
    func testScheduleSyntheticNotificationWithNativeConsent() throws {
        try scheduleSyntheticNotificationWithNativeConsent(annotateEntity: false)
    }

    private func scheduleSyntheticNotificationWithNativeConsent(annotateEntity: Bool) throws {
        continueAfterFailure = false
        let environment = ProcessInfo.processInfo.environment
        let nonce = try XCTUnwrap(environment["CHERRI_TRIGGER_NOTIFICATION_NONCE"])
        XCTAssertEqual(nonce.range(of: "^[a-f0-9]{32}$", options: .regularExpression), nonce.startIndex..<nonce.endIndex)
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_NOTIFICATION_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let receiver = XCUIApplication(bundleIdentifier: "org.cherrilang.qa.Receiver")
        receiver.launchArguments = [annotateEntity ? "--trigger-notification-entity-fixture" : "--trigger-notification-fixture", nonce]
        if annotateEntity {
            XCTAssertEqual(nonce, "a021bb81591d41c7940c1959e496ce5f")
            receiver.launchArguments += ["--trigger-event-nonce", nonce,
                "--trigger-event-shortcut", "cherri-stage1-legacy-entity-ed1c242a-20261130"]
        }
        receiver.launch()
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        var receipt: [String: Any] = ["schema": "cherri-native-notification-consent-ui/1",
            "nonce": nonce, "sourceBundle": "org.cherrilang.qa.Receiver",
            "entityAnnotationRequested": annotateEntity,
            "consentPromptObserved": false, "allowTapped": false,
            "notificationScheduledObserved": false, "shortcutsEventVerified": false]
        func save(_ stage: String) throws {
            try JSONSerialization.data(withJSONObject: receipt, options: [.prettyPrinted, .sortedKeys])
                .write(to: directory.appendingPathComponent(stage + ".json"), options: .withoutOverwriting)
            try XCUIScreen.main.screenshot().pngRepresentation
                .write(to: directory.appendingPathComponent(stage + ".png"), options: .withoutOverwriting)
        }
        let alert = springboard.alerts.firstMatch
        if alert.waitForExistence(timeout: 8) {
            let snapshot = try alert.snapshot()
            func labels(_ node: XCUIElementSnapshot) -> [String] {
                [node.label] + node.children.flatMap { labels($0) }
            }
            let observed = labels(snapshot)
            let text = observed.joined(separator: " ")
            receipt["consentPromptObserved"] = true
            receipt["alertLabels"] = observed
            try save("permission-observed")
            XCTAssertTrue(text.contains("Cherri QA Receiver") && text.lowercased().contains("notifications"),
                          "Only this synthetic receiver's notification prompt may be accepted")
            let allowed = alert.buttons.matching(NSPredicate(format: "label == 'Allow'")).allElementsBoundByIndex
            XCTAssertEqual(allowed.count, 1)
            let button = try XCTUnwrap(allowed.first)
            XCTAssertTrue(button.exists && button.isHittable)
            button.tap()
            receipt["allowTapped"] = true
        }
        let status = receiver.staticTexts["qa.receiver.triggerStatus"]
        let scheduled = XCTNSPredicateExpectation(predicate: NSPredicate(
            format: "label CONTAINS %@", "CHERRI_QA_NOTIFICATION_SCHEDULED"), object: status)
        XCTAssertEqual(XCTWaiter.wait(for: [scheduled], timeout: 12), .completed,
                       "The native notification request must be accepted after real authorization")
        receipt["notificationScheduledObserved"] = true
        try save("scheduled")
        var homeObserved = false
        var timelyBackgroundObserved = false
        let homeStarted = Date()
        let backgroundDeadline = homeStarted.addingTimeInterval(10)
        for attempt in 0..<2 {
            guard Date() < backgroundDeadline else { break }
            if attempt > 0 {
                // A retry is permitted only while this owned source UI is still
                // visibly foreground. It never schedules another notification.
                guard receiver.state == .runningForeground,
                      status.exists && status.isHittable else { break }
            }
            XCUIDevice.shared.press(.home)
            let observationDeadline = attempt == 0
                ? min(Date().addingTimeInterval(4), backgroundDeadline) : backgroundDeadline
            while receiver.state == .runningForeground && Date() < observationDeadline {
                Thread.sleep(forTimeInterval: 0.2)
            }
            let icons = springboard.icons.matching(NSPredicate(format: "label == 'Cherri QA Receiver'"))
                .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
            homeObserved = icons.count == 1
            timelyBackgroundObserved = receiver.state != .runningForeground && homeObserved && Date() <= backgroundDeadline
            receipt["homeBudgetSeconds"] = 10
            receipt["homeElapsedSeconds"] = Date().timeIntervalSince(homeStarted)
            receipt["timelyBackgroundObserved"] = timelyBackgroundObserved
            receipt["homePressed"] = true
            receipt["homePressAttempt"] = attempt + 1
            receipt["receiverStateAfterHome"] = receiver.state.rawValue
            receipt["freshReceiverStateAfterHome"] = XCUIApplication(bundleIdentifier: "org.cherrilang.qa.Receiver").state.rawValue
            receipt["springboardStateAfterHome"] = springboard.state.rawValue
            receipt["visibleOwnedReceiverHomeIconCount"] = icons.count
            try save("after-home-attempt-" + String(attempt + 1))
            if timelyBackgroundObserved { break }
        }
        XCTAssertNotEqual(receiver.state, .runningForeground)
        XCTAssertTrue(homeObserved, "A visible owned Home icon must confirm the native Home surface")
        XCTAssertTrue(timelyBackgroundObserved, "All attempts share the original ten-second background budget")
        try save("backgrounded")
    }

    /// Reuses the normal notification source, then only observes the resulting
    /// native UI. It never invokes Run, opens automation-event, or grants runtime consent.
    func testScheduleAndObserveCurrentNotificationEvent() throws {
        continueAfterFailure = false
        executionTimeAllowance = 180
        let environment = ProcessInfo.processInfo.environment
        let nonce = try XCTUnwrap(environment["CHERRI_TRIGGER_NOTIFICATION_NONCE"])
        XCTAssertEqual(nonce, "3892d1f662174a2f8507c7c9215597bb")
        let name = "cherri-stage1-input-ed1c242a-20261130"
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_EVENT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let eventURL = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_EVENT_RECEIPT"]))
        XCTAssertFalse(FileManager.default.fileExists(atPath: eventURL.path))
        let preconditionURL = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_ACTIVATION_PRECONDITION"]))
        let proof = try XCTUnwrap(JSONSerialization.jsonObject(with: Data(contentsOf: preconditionURL)) as? [String: Any])
        XCTAssertEqual(proof["name"] as? String, name)
        XCTAssertEqual(proof["compilerSource"] as? String, "ed1c242afe3c9150ae667d85297c7df1eac6cd9d")
        XCTAssertEqual(proof["workflowUUID"] as? String, "4C3E2880-691B-4FA3-A939-B7818FE65E44")
        XCTAssertEqual(proof["rowId"] as? Int, 7)
        XCTAssertEqual(proof["storedActionCount"] as? Int, 8)
        XCTAssertEqual(proof["actionsEqualUnsigned"] as? Bool, true)
        XCTAssertEqual(proof["exactNameUnique"] as? Bool, true)
        XCTAssertEqual(proof["queryOnly"] as? Bool, true)
        XCTAssertEqual(proof["sourceSQLWrites"] as? Int, 0)
        let observed = try XCTUnwrap(ISO8601DateFormatter().date(from: try XCTUnwrap(proof["observedUTC"] as? String)))
        XCTAssertTrue((0...120).contains(Date().timeIntervalSince(observed)))
        func save(_ value: [String: Any], _ filename: String) throws {
            try JSONSerialization.data(withJSONObject: value, options: [.prettyPrinted, .sortedKeys])
                .write(to: directory.appendingPathComponent(filename), options: .withoutOverwriting)
        }
        func capture(_ application: XCUIApplication, _ bundle: String, _ ordinal: Int) throws {
            var nodes: [[String: Any]] = []
            func visit(_ node: XCUIElementSnapshot, _ path: [Int]) throws {
                XCTAssertLessThan(nodes.count, 8192)
                XCTAssertLessThan(path.count, 65)
                let frame = node.frame
                nodes.append(["path": path, "label": node.label, "identifier": node.identifier,
                    "type": Int(node.elementType.rawValue), "value": (node.value as? String) ?? "",
                    "enabled": node.isEnabled,
                    "frame": ["x": frame.minX, "y": frame.minY, "width": frame.width, "height": frame.height]])
                for (index, child) in node.children.enumerated() { try visit(child, path + [index]) }
            }
            try visit(application.snapshot(), [])
            let stem = String(format: "%03d", ordinal) + "-" + bundle
            try save(["nodes": nodes, "observedUTC": ISO8601DateFormatter().string(from: Date()),
                "uptime": ProcessInfo.processInfo.systemUptime, "runtimeConsentTapCount": 0],
                stem + ".json")
            try XCUIScreen.main.screenshot().pngRepresentation
                .write(to: directory.appendingPathComponent(stem + ".png"), options: .withoutOverwriting)
        }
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
        XCTAssertEqual(try XCTUnwrap(toggles.first).value as? String, "1")
        try capture(shortcuts, "com.apple.shortcuts", 0)
        try save(["name": name, "nonce": nonce, "nativeToggleValue": "1",
            "manualShortcutRunRequested": false, "automationEventURLDispatchedByTest": false,
            "observedUTC": ISO8601DateFormatter().string(from: Date())], "before-source.json")
        try testScheduleSyntheticNotificationWithNativeConsent()
        let receiver = XCUIApplication(bundleIdentifier: "org.cherrilang.qa.Receiver")
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let deadline = Date().addingTimeInterval(90)
        var ordinal = 1
        while Date() < deadline {
            for (bundle, application) in [("com.apple.springboard", springboard), ("com.apple.shortcuts", shortcuts), ("org.cherrilang.qa.Receiver", receiver)] where application.state == .runningForeground {
                try capture(application, bundle, ordinal)
            }
            if FileManager.default.fileExists(atPath: eventURL.path) { break }
            ordinal += 1
            Thread.sleep(forTimeInterval: 3)
        }
        try save(["name": name, "nonce": nonce,
            "eventReceiptFileObserved": FileManager.default.fileExists(atPath: eventURL.path),
            "manualShortcutRunRequested": false, "automationEventURLDispatchedByTest": false,
            "runtimeConsentTapCount": 0, "automaticTriggerVerified": false,
            "formalAcceptanceGranted": false,
            "completedUTC": ISO8601DateFormatter().string(from: Date())], "observation-result.json")
    }


    /// One fresh annotated Legacy source event, bound to its actual strict import.
    /// Event evidence remains separate; a UI pass or entity query does not grant acceptance.
    func testScheduleAndObserveAnnotatedEntityNotificationEvent() throws {
        continueAfterFailure = false
        executionTimeAllowance = 240
        let environment = ProcessInfo.processInfo.environment
        let nonce = try XCTUnwrap(environment["CHERRI_TRIGGER_NOTIFICATION_NONCE"])
        XCTAssertEqual(nonce, "a021bb81591d41c7940c1959e496ce5f")
        let name = "cherri-stage1-legacy-entity-ed1c242a-20261130"
        let proofURL = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_ACTIVATION_PRECONDITION"]))
        let proof = try XCTUnwrap(JSONSerialization.jsonObject(with: Data(contentsOf: proofURL)) as? [String: Any])
        XCTAssertEqual(proof["name"] as? String, name)
        XCTAssertEqual(proof["compilerSource"] as? String, "ed1c242afe3c9150ae667d85297c7df1eac6cd9d")
        XCTAssertEqual(proof["workflowUUID"] as? String, "CBA0F5AD-8323-4A29-B302-1821A2FAA3CA")
        XCTAssertEqual(proof["rowId"] as? Int, 12)
        XCTAssertEqual(proof["storedActionCount"] as? Int, 10)
        XCTAssertEqual(proof["actionsEqualUnsigned"] as? Bool, true)
        XCTAssertEqual(proof["exactNameUnique"] as? Bool, true)
        XCTAssertEqual(proof["queryOnly"] as? Bool, true)
        XCTAssertEqual(proof["sourceSQLWrites"] as? Int, 0)
        XCTAssertEqual(proof["unsignedSHA256"] as? String, "dd2a13ce472a9e0232be1c951d0aa97ce4846c066e2dff245a978b68b5522334")
        XCTAssertEqual(proof["signedSHA256"] as? String, "057101d7942fde6faafa7be0adc490904c895e0f742e1ee33650eb37a50da63a")
        XCTAssertEqual(proof["nativeImportStatus"] as? String, "IMPORTED_BOUND")
        XCTAssertEqual(proof["nativeImportBindingSHA256"] as? String, "ffc14a41847f87e8a5a499815ef42744df9b4ad4dc5d9c551a5fefd78abad0e2")
        XCTAssertEqual(proof["nativeProbeConfigSHA256"] as? String, "c1b8d46d1af4cfc38fdde1027294264c0f60a3eeda985d379b6a56b663e26a29")
        XCTAssertEqual(proof["nativeModelSchema"] as? String, "cherri-native-action-model/2")
        XCTAssertEqual(proof["formalAcceptanceGranted"] as? Bool, false)
        let observed = try XCTUnwrap(ISO8601DateFormatter().date(from: try XCTUnwrap(proof["observedUTC"] as? String)))
        XCTAssertTrue((0...120).contains(Date().timeIntervalSince(observed)))
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_EVENT_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        func save(_ value: [String: Any], _ file: String) throws {
            try JSONSerialization.data(withJSONObject: value, options: [.prettyPrinted, .sortedKeys])
                .write(to: directory.appendingPathComponent(file), options: .withoutOverwriting)
        }
        func capture(_ application: XCUIApplication, _ stage: String) throws {
            var nodes: [[String: Any]] = []
            func visit(_ node: XCUIElementSnapshot, _ path: [Int]) throws {
                XCTAssertLessThan(nodes.count, 8192)
                XCTAssertLessThan(path.count, 65)
                nodes.append(["path": path, "label": node.label, "identifier": node.identifier,
                    "type": Int(node.elementType.rawValue), "value": (node.value as? String) ?? "",
                    "enabled": node.isEnabled,
                    "frame": ["x": node.frame.minX, "y": node.frame.minY,
                              "width": node.frame.width, "height": node.frame.height]])
                for (index, child) in node.children.enumerated() { try visit(child, path + [index]) }
            }
            try visit(application.snapshot(), [])
            try save(["nodes": nodes, "observedUTC": ISO8601DateFormatter().string(from: Date()),
                "runtimeConsentTapCount": 0], stage + ".json")
            try XCUIScreen.main.screenshot().pngRepresentation
                .write(to: directory.appendingPathComponent(stage + ".png"), options: .withoutOverwriting)
        }
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        shortcuts.activate()
        XCTAssertTrue(shortcuts.wait(for: .runningForeground, timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "All Shortcuts").count, 1)
        try capture(shortcuts, "all-shortcuts-before-automation")
        let back = shortcuts.navigationBars.matching(identifier: "All Shortcuts").buttons
            .matching(NSPredicate(format: "identifier == 'BackButton' AND label == 'Library'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(back.count, 1)
        try XCTUnwrap(back.first).tap()
        XCTAssertTrue(shortcuts.navigationBars.matching(identifier: "Library").firstMatch.waitForExistence(timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Library").count, 1)
        let sidebar = shortcuts.descendants(matching: .any).matching(identifier: "library.sidebar")
            .allElementsBoundByIndex
        XCTAssertEqual(sidebar.count, 1)
        let automation = try XCTUnwrap(sidebar.first).buttons.matching(NSPredicate(format: "label == 'Automation'"))
            .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
        XCTAssertEqual(automation.count, 1)
        try XCTUnwrap(automation.first).tap()
        XCTAssertTrue(shortcuts.navigationBars.matching(identifier: "Automation").firstMatch.waitForExistence(timeout: 10))
        XCTAssertEqual(shortcuts.navigationBars.matching(identifier: "Automation").count, 1)
        func toggle(_ exactName: String, _ exactLabel: String, _ expected: String, _ stage: String) throws -> XCUIElement {
            for page in 0..<12 {
                let rows = shortcuts.switches.matching(NSPredicate(format: "label == %@", exactLabel))
                    .allElementsBoundByIndex
                XCTAssertLessThanOrEqual(rows.count, 1)
                if let row = rows.first {
                    XCTAssertEqual(row.staticTexts.matching(NSPredicate(format: "label == %@", exactName)).count, 1)
                    let controls = row.switches.matching(NSPredicate(format: "label == 'Automation Toggle'"))
                        .allElementsBoundByIndex.filter { $0.exists && $0.isHittable }
                    XCTAssertLessThanOrEqual(controls.count, 1)
                    if let control = controls.first {
                        try capture(shortcuts, stage)
                        XCTAssertEqual(control.value as? String, expected)
                        return control
                    }
                }
                if page < 5 { shortcuts.swipeUp() } else if page < 11 { shortcuts.swipeDown() }
            }
            XCTFail("Exact owned automation control was not visible")
            throw NSError(domain: "CherriEntityTriggerUI", code: 1)
        }
        let off = [
            ("cherri-stage1-input-ed1c242a-20261130", "When I get a notification from Cherri QA Receiver, "),
            ("cherri-stage1-entity-ed1c242a-20261130", "When I get a notification from Cherri QA Receiver, "),
            ("cherri-stage1-app-open-ed1c242a-20261130", "When Cherri QA Receiver is opened, "),
            ("cherri-stage1-app-close-ed1c242a-20261130", "When Cherri QA Receiver is closed, ")
        ]
        for (index, row) in off.enumerated() {
            _ = try toggle(row.0, row.1 + row.0, "0", "other-owned-off-" + String(index))
        }
        let control = try toggle(name, "When I get a notification from Cherri QA Receiver, " + name,
                                 "0", "entity-before-toggle")
        control.tap()
        let enabled = XCTNSPredicateExpectation(predicate: NSPredicate(format: "value == '1'"), object: control)
        XCTAssertEqual(XCTWaiter.wait(for: [enabled], timeout: 10), .completed)
        try capture(shortcuts, "entity-after-toggle")
        XCTAssertEqual(control.value as? String, "1")
        try save(["name": name, "nonce": nonce, "nativeBefore": "0", "nativeAfter": "1",
            "observedUTC": ISO8601DateFormatter().string(from: Date()),
            "sourceScheduledByThisStep": false, "formalAcceptanceGranted": false], "activation-observation.json")
        try scheduleSyntheticNotificationWithNativeConsent(annotateEntity: true)
        let receiver = XCUIApplication(bundleIdentifier: "org.cherrilang.qa.Receiver")
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let deadline = Date().addingTimeInterval(90)
        var ordinal = 0
        while Date() < deadline {
            for (bundle, app) in [("springboard", springboard), ("shortcuts", shortcuts), ("receiver", receiver)]
                where app.state == .runningForeground {
                try capture(app, String(format: "%03d", ordinal) + "-" + bundle)
            }
            ordinal += 1
            Thread.sleep(forTimeInterval: 3)
        }
        try save(["name": name, "nonce": nonce, "manualShortcutRunRequested": false,
            "automationEventURLDispatchedByTest": false, "runtimeConsentTapCount": 0,
            "hostMustResolveCurrentDataContainerAfterRun": true,
            "priorNativeImportFailuresPreserved": true, "nativeImportBound": true,
            "automaticTriggerVerified": false,
            "formalAcceptanceGranted": false, "completedUTC": ISO8601DateFormatter().string(from: Date())],
            "observation-result.json")
    }

}
