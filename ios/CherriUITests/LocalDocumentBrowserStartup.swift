import XCTest

/// Select a real local document destination before the existing Create Document
/// action. The caller owns the unchanged absolute startup deadline. No document
/// is created here and no editor, file, or application state is injected.
enum CherriLocalDocumentBrowserStartup {
    static func prepare(_ app: XCUIApplication, deadline: TimeInterval) -> Bool {
        func current() -> Bool {
            ProcessInfo.processInfo.systemUptime < deadline && app.state == .runningForeground
        }
        var capturedFailure = false
        func record(_ stage: String, _ completed: Bool) {
            let row: [String: Any] = [
                "schemaVersion": "1", "stage": stage, "completed": completed,
                "uptimeMs": Int((ProcessInfo.processInfo.systemUptime * 1_000).rounded(.down)),
                "deadlineMs": Int((deadline * 1_000).rounded(.down)),
                "diagnosticOnly": true,
            ]
            if let bytes = try? JSONSerialization.data(withJSONObject: row, options: [.sortedKeys]),
               let json = String(data: bytes, encoding: .utf8) {
                print("[CHERRI_LOCAL_DOCUMENT_STARTUP] \(json)")
            }
            // Preserve the actual failing navigation state after the stage
            // has already failed; this never changes its deadline or result.
            if !completed, !capturedFailure {
                capturedFailure = true
                XCTContext.runActivity(named: "Local document startup failure: \(stage)") { activity in
                    for attachment in [XCTAttachment(string: app.debugDescription),
                                       XCTAttachment(screenshot: app.screenshot())] {
                        attachment.lifetime = .keepAlways
                        activity.add(attachment)
                    }
                }
            }
        }
        func waitFor(_ query: @escaping () -> XCUIElement) -> XCUIElement? {
            var observed: XCUIElement?
            func observe() -> Bool {
                guard current() else { return false }
                let element = query()
                guard element.exists, element.isHittable, current() else { return false }
                observed = element
                return true
            }
            // A control that is already ready needs no waiter registration or
            // polling turn. Use the same real observation for both paths.
            if observe() { return observed }
            let predicate = NSPredicate { _, _ in observe() }
            let expectation = XCTNSPredicateExpectation(predicate: predicate, object: nil)
            let completed = XCTWaiter.wait(for: [expectation],
                                          timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime))
            guard completed == .completed, current() else { return nil }
            return observed
        }
        func tap(_ stage: String, _ query: @escaping () -> XCUIElement) -> Bool {
            // waitFor already observed this exact element as hittable.
            // Recheck the foreground/deadline before its real tap; do not
            // repeat the same successful accessibility observation.
            guard let element = waitFor(query), current() else {
                record(stage, false)
                return false
            }
            element.tap()
            let completed = current()
            record(stage, completed)
            return completed
        }
        func localFolder() -> XCUIElement {
            app.otherElements.matching(NSPredicate(
                format: "identifier BEGINSWITH %@ AND identifier CONTAINS %@ AND identifier ENDSWITH %@",
                "DOC.browsingRoot Source: ", "com.apple.FileProvider.LocalStorage", "Title: Cherri"
            )).firstMatch
        }

        func existingDestinationReady() -> Bool {
            guard current() else { return false }
            // Resolve just the two known existing destinations together. Two
            // independent negative queries needlessly consume the same startup
            // budget when the browser is initially showing its Locations screen.
            let existing = app.descendants(matching: .any).matching(NSPredicate(
                format: "identifier == %@ OR (identifier BEGINSWITH %@ AND identifier CONTAINS %@ AND identifier ENDSWITH %@)",
                "cherriCodeEditor", "DOC.browsingRoot Source: ", "com.apple.FileProvider.LocalStorage", "Title: Cherri"
            )).allElementsBoundByAccessibilityElement
            if let editor = existing.first(where: {
                $0.elementType == .textView && $0.identifier == "cherriCodeEditor"
            }), editor.isHittable, current() {
                record("existing-editor", true)
                return true
            }
            if let destination = existing.first(where: {
                let identifier = $0.identifier
                return $0.elementType == .other && identifier.hasPrefix("DOC.browsingRoot Source: ") &&
                    identifier.contains("com.apple.FileProvider.LocalStorage") && identifier.hasSuffix("Title: Cherri")
            }), destination.isHittable, current() {
                record("existing-local-folder", true)
                return true
            }
            return false
        }

        if existingDestinationReady() { return true }
        guard let browse = waitFor({
            app.buttons.matching(NSPredicate(format: "label == %@", "Browse")).firstMatch
        }), current() else {
            record("browse", false)
            return false
        }
        // The document browser can restore its real local destination while
        // Browse becomes ready. Recheck the same exact predicate before a tap
        // that would leave that destination and repeat its navigation.
        if existingDestinationReady() { return true }
        guard current() else {
            record("browse", false)
            return false
        }
        browse.tap()
        let browsed = current()
        record("browse", browsed)
        guard browsed,
              tap("local-device", {
                  app.descendants(matching: .any).matching(NSPredicate(format: "label IN %@", ["On My iPhone", "On My iPad"] as NSArray)).firstMatch
              }),
              tap("cherri-folder", {
                  app.collectionViews["File View"].descendants(matching: .any)
                      .matching(NSPredicate(format: "label == %@", "Cherri")).firstMatch
              }),
              waitFor(localFolder) != nil, current() else {
            record("local-folder-ready", false)
            return false
        }
        record("local-folder-ready", true)
        return true
    }
}
