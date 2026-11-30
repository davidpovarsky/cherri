import XCTest

/// One normal Apple permission grant and one synthetic local notification.
/// Scheduling and delivery evidence remain separate from Shortcuts execution.
final class TriggerNotificationPermissionUITests: XCTestCase {
    func testScheduleSyntheticNotificationWithNativeConsent() throws {
        continueAfterFailure = false
        let environment = ProcessInfo.processInfo.environment
        let nonce = try XCTUnwrap(environment["CHERRI_TRIGGER_NOTIFICATION_NONCE"])
        XCTAssertNotNil(nonce.range(of: "^[a-f0-9]{32}$", options: .regularExpression))
        let directory = URL(fileURLWithPath: try XCTUnwrap(environment["CHERRI_TRIGGER_NOTIFICATION_OUTPUT"]))
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        let receiver = XCUIApplication(bundleIdentifier: "org.cherrilang.qa.Receiver")
        receiver.launchArguments = ["--trigger-notification-fixture", nonce]
        receiver.launch()
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        var receipt: [String: Any] = ["schema": "cherri-native-notification-consent-ui/1",
            "nonce": nonce, "sourceBundle": "org.cherrilang.qa.Receiver",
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
        XCUIDevice.shared.press(.home)
        receipt["homePressed"] = true
        try save("backgrounded")
    }
}
