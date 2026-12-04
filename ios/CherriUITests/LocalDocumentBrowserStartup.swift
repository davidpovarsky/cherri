import XCTest

/// Select a real local document destination before the existing Create Document
/// action. The caller owns the unchanged absolute startup deadline. No document
/// is created here and no editor, file, or application state is injected.
enum CherriLocalDocumentBrowserStartup {
    static func prepare(_ app: XCUIApplication, deadline: TimeInterval) -> Bool {
        func current() -> Bool {
            ProcessInfo.processInfo.systemUptime < deadline && app.state == .runningForeground
        }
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
        }
        func waitFor(_ query: @escaping () -> XCUIElement) -> XCUIElement? {
            var observed: XCUIElement?
            let predicate = NSPredicate { _, _ in
                guard current() else { return false }
                let element = query()
                guard element.exists, element.isHittable, current() else { return false }
                observed = element
                return true
            }
            let expectation = XCTNSPredicateExpectation(predicate: predicate, object: nil)
            let completed = XCTWaiter.wait(for: [expectation],
                                          timeout: max(0, deadline - ProcessInfo.processInfo.systemUptime))
            guard completed == .completed, current() else { return nil }
            return observed
        }
        func tap(_ stage: String, _ query: @escaping () -> XCUIElement) -> Bool {
            guard let element = waitFor(query), current(), element.isHittable, current() else {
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

        guard current() else { return false }
        let editor = app.textViews["cherriCodeEditor"]
        if editor.exists && editor.isHittable && current() {
            record("existing-editor", true)
            return true
        }
        let destination = localFolder()
        if destination.exists && destination.isHittable && current() {
            record("existing-local-folder", true)
            return true
        }
        guard tap("browse", { app.buttons.matching(NSPredicate(format: "label == %@", "Browse")).firstMatch }),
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
