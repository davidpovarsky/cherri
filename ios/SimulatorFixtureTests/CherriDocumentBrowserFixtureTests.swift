import Foundation
import XCTest

/// A separately selected simulator fixture, outside the original Cherri schemes.
/// This warms the real app/browser without creating or opening a document. It is
/// not a cold-launch, editor, rename, compiler, or native-acceptance test.
final class CherriDocumentBrowserFixtureTests: XCTestCase {
    private enum Stop: Error { case deadline, observationLimit }
    private let prefix = "CHERRI_DOCUMENT_BROWSER_FIXTURE_TERMINAL:"

    func testPrepareWarmDocumentBrowserWithoutCreatingDocument() throws {
        continueAfterFailure = false
        executionTimeAllowance = 240
        let started = ProcessInfo.processInfo.systemUptime
        let deadline = started + 180
        let nonce = UUID().uuidString
        let app = XCUIApplication(bundleIdentifier: "org.cherrilang.Cherri")
        // Match the existing English UI surface; do not enable RP39 gates,
        // alter preferences, inject source, or override Live Preview.
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(en)"]
        var observations = [[String: Any]]()
        var launchCalls = 0
        var launchReturned = false
        var terminationCalls = 0
        var browserReady = false
        var failure: String?

        func onTime() throws {
            guard ProcessInfo.processInfo.systemUptime < deadline else {
                throw Stop.deadline
            }
        }
        func matches(_ query: XCUIElementQuery) throws -> [XCUIElement] {
            try onTime()
            let found = query.allElementsBoundByAccessibilityElement
            // A synchronous AX call may return late. Such a return never
            // establishes readiness; the independent XCTest/owner caps remain.
            try onTime()
            return found
        }
        func hittable(_ found: [XCUIElement]) throws -> Bool {
            guard found.count == 1 else { return false }
            try onTime()
            let result = found[0].isHittable
            try onTime()
            return result
        }
        func label(_ value: String) -> NSPredicate {
            NSPredicate(format: "identifier == %@ OR label == %@", value, value)
        }

        do {
            guard app.state == .notRunning else {
                failure = "APP_ALREADY_RUNNING"
                throw Stop.observationLimit
            }
            try onTime()
            launchCalls += 1
            app.launch()
            launchReturned = true
            try onTime()
            while !browserReady {
                guard observations.count < 360 else { throw Stop.observationLimit }
                let began = ProcessInfo.processInfo.systemUptime
                try onTime()
                let foregroundBefore = app.state == .runningForeground
                try onTime()
                let recents = try matches(app.tabBars.buttons.matching(label("Recents")))
                let browse = try matches(app.tabBars.buttons.matching(label("Browse")))
                let create = try matches(app.buttons.matching(label("Create Document")))
                let empty = try matches(app.staticTexts.matching(label("No Recents")))
                let editors = try matches(app.textViews.matching(identifier: "cherriCodeEditor"))
                let alerts = try matches(app.alerts)
                let recentsHittable = try hittable(recents)
                let browseHittable = try hittable(browse)
                let createHittable = try hittable(create)
                let recentsSelected = recents.count == 1 && recents[0].isSelected
                try onTime()
                let foregroundAfter = app.state == .runningForeground
                try onTime()
                browserReady = foregroundBefore && foregroundAfter
                    && recents.count == 1 && browse.count == 1 && create.count == 1
                    && empty.count == 1 && editors.isEmpty && alerts.isEmpty
                    && recentsHittable && browseHittable && createHittable && recentsSelected
                observations.append([
                    "ordinal": observations.count,
                    "startedElapsedSeconds": began - started,
                    "finishedElapsedSeconds": ProcessInfo.processInfo.systemUptime - started,
                    "foregroundBefore": foregroundBefore, "foregroundAfter": foregroundAfter,
                    "recentsCount": recents.count, "browseCount": browse.count,
                    "createCount": create.count, "emptyRecentsCount": empty.count,
                    "editorCount": editors.count, "alertCount": alerts.count,
                    "recentsHittable": recentsHittable, "browseHittable": browseHittable,
                    "createHittable": createHittable, "recentsSelected": recentsSelected,
                    "ready": browserReady,
                ])
                if !browserReady {
                    try onTime()
                    let remaining = deadline - ProcessInfo.processInfo.systemUptime
                    _ = RunLoop.current.run(mode: .default,
                        before: Date(timeIntervalSinceNow: min(0.5, max(0, remaining))))
                }
            }
            try onTime()
            let screenshot = XCTAttachment(screenshot: app.screenshot())
            try onTime()
            screenshot.name = "document-browser-ready-without-creation"
            screenshot.lifetime = .keepAlways
            add(screenshot)
        } catch {
            browserReady = false
            if failure == nil {
                failure = error is Stop ? "READINESS_NOT_COMPLETED" : "FIXTURE_ERROR"
            }
        }

        // Exactly one cleanup of the app this fixture launched. DocumentManager
        // and other system services are not killed or represented as absent.
        if launchCalls == 1 {
            terminationCalls += 1
            app.terminate()
        }
        let appNotRunning = app.state == .notRunning
        let success = browserReady && failure == nil && launchReturned
            && launchCalls == 1 && terminationCalls == 1 && appNotRunning
        let failureValue: Any
        if let code = failure {
            failureValue = code
        } else {
            failureValue = NSNull()
        }
        let receipt: [String: Any] = [
            "schema": "cherri-document-browser-fixture-witness/1",
            "nonce": nonce, "bundleIdentifier": "org.cherrilang.Cherri",
            "scope": "warm-app-and-system-browser-precondition-only",
            "readinessBudgetSeconds": 180, "testMaximumSeconds": 240,
            "launchCalls": launchCalls, "launchReturned": launchReturned,
            "terminationCalls": terminationCalls, "appNotRunning": appNotRunning,
            "newDocumentTaps": 0, "documentsOpened": 0,
            "browserReady": browserReady, "observations": observations,
            "status": success ? "READY_AND_APP_TERMINATED" : "FAILED",
            "failure": failureValue,
            "elapsedSeconds": ProcessInfo.processInfo.systemUptime - started,
            "coldStartupQualified": false, "nativeAcceptanceGranted": false,
        ]
        let data = try JSONSerialization.data(withJSONObject: receipt, options: [.sortedKeys])
        let attachment = XCTAttachment(data: data, uniformTypeIdentifier: "public.json")
        attachment.name = "document-browser-fixture-witness.original.json"
        attachment.lifetime = .keepAlways
        add(attachment)
        print(prefix + String(decoding: data, as: UTF8.self))
        XCTAssertTrue(success, "The explicit warm-browser fixture must complete before RP39 runs")
    }
}
