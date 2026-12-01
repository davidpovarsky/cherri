import XCTest
import CryptoKit
import CoreFoundation

private typealias DifferentialCommand = QAImportCommand

final class CherriDifferentialBatchUITests: XCTestCase {
    private var runDirectory: URL!
    private let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
    private let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")

    override func setUpWithError() throws {
        continueAfterFailure = true
        executionTimeAllowance = 3300
        let path = try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_QA_DIFF_RUN_DIR"])
        runDirectory = URL(fileURLWithPath: path, isDirectory: true)
        try FileManager.default.createDirectory(at: runDirectory, withIntermediateDirectories: true)
    }

    private func write(_ value: [String: Any], to name: String) throws {
        let data = try JSONSerialization.data(withJSONObject: value, options: [.prettyPrinted, .sortedKeys])
        try data.write(to: runDirectory.appendingPathComponent(name), options: .atomic)
    }

    private func capture(_ name: String) {
        try? XCUIScreen.main.screenshot().pngRepresentation.write(
            to: runDirectory.appendingPathComponent(name + ".png"), options: .atomic)
    }

    private func hasName(_ snapshot: XCUIElementSnapshot, name: String) -> Bool {
        if snapshot.label.contains(name) || snapshot.identifier.contains(name) { return true }
        return snapshot.children.contains { hasName($0, name: name) }
    }

    private func consentFrame(_ snapshot: XCUIElementSnapshot, label: String) -> CGRect? {
        if snapshot.label == label, snapshot.isEnabled, !snapshot.frame.isEmpty {
            return snapshot.frame
        }
        for child in snapshot.children {
            if let result = consentFrame(child, label: label) { return result }
        }
        return nil
    }

    // This explicit diagnostic command records the current AX hierarchy only.
    // It never opens a shortcut, taps consent or supplies runtime evidence.
    private func observeImportSheet(_ command: DifferentialCommand) throws -> [String: Any] {
        let name = try XCTUnwrap(command.shortcutName)
        let folder = runDirectory.appendingPathComponent(command.id + "-sheet-observation", isDirectory: true)
        guard !FileManager.default.fileExists(atPath: folder.path) else {
            throw NSError(domain: "CherriQAImportObservation", code: 1,
                          userInfo: [NSLocalizedDescriptionKey: "OBSERVATION_OUTPUT_EXISTS"])
        }
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: false,
                                               attributes: [.posixPermissions: 0o700])
        let started = Date()
        let deadline = started.addingTimeInterval(25)
        let formatter = ISO8601DateFormatter()
        formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        func require(_ condition: Bool, _ code: String) throws {
            guard condition else {
                throw NSError(domain: "CherriQAImportObservation", code: 2,
                              userInfo: [NSLocalizedDescriptionKey: code])
            }
        }
        func budget() throws { try require(Date() < deadline, "OBSERVATION_DEADLINE") }
        func save(_ value: Any, _ filename: String) throws {
            let bytes = try JSONSerialization.data(withJSONObject: value, options: [.prettyPrinted, .sortedKeys])
            try require(bytes.count <= 2 * 1024 * 1024, "OBSERVATION_BYTES")
            let url = folder.appendingPathComponent(filename)
            try bytes.write(to: url, options: .withoutOverwriting)
            try FileManager.default.setAttributes([.posixPermissions: 0o600], ofItemAtPath: url.path)
        }
        func flatten(_ snapshot: XCUIElementSnapshot) throws -> [[String: Any]] {
            var rows: [[String: Any]] = []
            func visit(_ node: XCUIElementSnapshot, _ path: [Int]) throws {
                try require(rows.count < 8192 && path.count <= 64, "OBSERVATION_TREE_BOUNDS")
                try require(node.label.utf8.count <= 4096 && node.identifier.utf8.count <= 4096,
                            "OBSERVATION_LABEL_BOUNDS")
                let f = node.frame
                try require([f.minX, f.minY, f.width, f.height].allSatisfy { $0.isFinite },
                            "OBSERVATION_FRAME")
                rows.append(["path": path, "type": Int(node.elementType.rawValue),
                             "label": node.label, "identifier": node.identifier,
                             "enabled": node.isEnabled, "selected": node.isSelected,
                             "frame": ["x": Double(f.minX), "y": Double(f.minY),
                                       "width": Double(f.width), "height": Double(f.height)],
                             "childCount": node.children.count])
                for (index, child) in node.children.enumerated() {
                    try visit(child, path + [index])
                }
            }
            try visit(snapshot, [])
            return rows
        }
        try save(["schema": "cherri-import-sheet-observation/1", "expectedName": name,
                  "startedUTC": formatter.string(from: started), "nativeImportInvoked": false,
                  "nativeRuntimeInvoked": false, "tapCount": 0], "intent.original.json")
        let state = shortcuts.state
        try budget()
        try require(state == .runningForeground || state == .runningBackground,
                    "OBSERVATION_SHORTCUTS_NOT_RUNNING")
        if state != .runningForeground {
            shortcuts.activate()
            try budget()
            let foreground = shortcuts.wait(for: .runningForeground, timeout: min(8, deadline.timeIntervalSinceNow))
            try budget()
            try require(foreground, "OBSERVATION_SHORTCUTS_NOT_FOREGROUND")
        }
        let before = try shortcuts.snapshot()
        try save(try flatten(before), "snapshot.before.original.json")
        try budget()
        let buttons = shortcuts.buttons.matching(NSPredicate(
            format: "label == 'Add Shortcut' OR label == '+ Add Shortcut' OR label == 'Replace'")).allElementsBoundByIndex
        try budget()
        try require(buttons.count <= 32, "OBSERVATION_CANDIDATE_BOUNDS")
        var candidates: [[String: Any]] = []
        for (index, button) in buttons.enumerated() {
            let exists = button.exists
            try budget()
            let hittable = exists && button.isHittable
            try budget()
            var row: [String: Any] = ["queryIndex": index, "exists": exists,
                                     "hittable": hittable, "observedUTC": formatter.string(from: Date())]
            if exists {
                let candidate = try button.snapshot()
                try budget()
                row["snapshot"] = try flatten(candidate)
            }
            candidates.append(row)
            try save(row, String(format: "candidate-%02d.original.json", index))
        }
        let after = try shortcuts.snapshot()
        try save(try flatten(after), "snapshot.after.original.json")
        try budget()
        let png = XCUIScreen.main.screenshot().pngRepresentation
        try require(png.count <= 8 * 1024 * 1024, "OBSERVATION_IMAGE_BOUNDS")
        try png.write(to: folder.appendingPathComponent("screen.original.png"), options: .withoutOverwriting)
        try FileManager.default.setAttributes([.posixPermissions: 0o600],
            ofItemAtPath: folder.appendingPathComponent("screen.original.png").path)
        try budget()
        let result: [String: Any] = ["schema": "cherri-import-sheet-observation/1",
            "outcome": "OBSERVED_AX_ONLY", "expectedName": name, "candidateCount": candidates.count,
            "completedUTC": formatter.string(from: Date()), "nativeImportInvoked": false,
            "nativeRuntimeInvoked": false, "tapCount": 0, "formalAcceptanceGranted": false]
        try save(result, "result.original.json")
        return result
    }



    // Separate diagnostic: one observed Editor navigation, no import or Run.
    private func navigateExistingEditor(_ command: DifferentialCommand) throws -> [String: Any] {
        let name = try XCTUnwrap(command.shortcutName)
        guard command.operation == "navigate-existing-editor",
              command.id.range(of: "^editor-nav-[0-9a-f]{32}$", options: .regularExpression) != nil,
              !name.isEmpty, name.utf8.count <= 4096 else {
            throw NSError(domain: "CherriQAEditorNavigation", code: 1,
                          userInfo: [NSLocalizedDescriptionKey: "EDITOR_COMMAND_CONTEXT"])
        }
        let folder = runDirectory.appendingPathComponent(command.id + "-editor-navigation", isDirectory: true)
        guard !FileManager.default.fileExists(atPath: folder.path) else {
            throw NSError(domain: "CherriQAEditorNavigation", code: 1,
                          userInfo: [NSLocalizedDescriptionKey: "EDITOR_OUTPUT_EXISTS"])
        }
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: false,
                                               attributes: [.posixPermissions: 0o700])
        let started = Date()
        let deadline = started.addingTimeInterval(25)
        let formatter = ISO8601DateFormatter()
        formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        var invocationCount = 0
        var selectedButton: XCUIElement?
        func require(_ condition: Bool, _ code: String) throws {
            guard condition else {
                throw NSError(domain: "CherriQAEditorNavigation", code: 2,
                              userInfo: [NSLocalizedDescriptionKey: code])
            }
        }
        func budget() throws { try require(Date() < deadline, "EDITOR_NAVIGATION_DEADLINE") }
        func save(_ value: Any, _ filename: String) throws {
            let bytes = try JSONSerialization.data(withJSONObject: value, options: [.prettyPrinted, .sortedKeys])
            try require(bytes.count <= 2 * 1024 * 1024, "EDITOR_OBSERVATION_BYTES")
            let url = folder.appendingPathComponent(filename)
            try bytes.write(to: url, options: .withoutOverwriting)
            try FileManager.default.setAttributes([.posixPermissions: 0o600], ofItemAtPath: url.path)
        }
        func model(_ snapshot: XCUIElementSnapshot) throws -> (QAImportSheetSelection.Node, [[String: Any]]) {
            var rows: [[String: Any]] = []
            func visit(_ node: XCUIElementSnapshot, _ path: [Int]) throws -> QAImportSheetSelection.Node {
                try require(rows.count < 8192 && path.count <= 64, "EDITOR_TREE_BOUNDS")
                try require(node.label.utf8.count <= 4096 && node.identifier.utf8.count <= 4096,
                            "EDITOR_LABEL_BOUNDS")
                let f = node.frame
                try require([f.minX, f.minY, f.width, f.height].allSatisfy { $0.isFinite }, "EDITOR_FRAME")
                rows.append(["path": path, "type": Int(node.elementType.rawValue),
                             "label": node.label, "identifier": node.identifier,
                             "enabled": node.isEnabled, "selected": node.isSelected,
                             "frame": ["x": Double(f.minX), "y": Double(f.minY),
                                       "width": Double(f.width), "height": Double(f.height)],
                             "childCount": node.children.count])
                let kind: QAImportSheetSelection.Kind
                switch node.elementType {
                case .application: kind = .application
                case .window: kind = .window
                case .other: kind = .other
                case .sheet: kind = .sheet
                case .scrollView: kind = .scrollView
                case .navigationBar: kind = .navigationBar
                case .cell: kind = .cell
                case .collectionView: kind = .collectionView
                case .button: kind = .button
                case .staticText: kind = .staticText
                default: kind = .unsupported
                }
                let children = try node.children.enumerated().map { try visit($0.element, path + [$0.offset]) }
                return QAImportSheetSelection.Node(kind: kind, label: node.label, identifier: node.identifier,
                    enabled: node.isEnabled, selected: node.isSelected, frame: f, children: children)
            }
            let root = try visit(snapshot, [])
            return (root, rows)
        }
        func screenshot(_ filename: String) throws {
            try budget()
            let png = XCUIScreen.main.screenshot().pngRepresentation
            try budget()
            try require(png.count <= 8 * 1024 * 1024, "EDITOR_IMAGE_BOUNDS")
            let url = folder.appendingPathComponent(filename)
            try png.write(to: url, options: .withoutOverwriting)
            try FileManager.default.setAttributes([.posixPermissions: 0o600], ofItemAtPath: url.path)
            try budget()
        }
        var ordinal = 0
        func observe() throws -> QAExistingEditorNavigation.Decision {
            selectedButton = nil
            try budget()
            let foreground = shortcuts.state == .runningForeground
            try budget()
            let bars = shortcuts.navigationBars.matching(identifier: name).allElementsBoundByIndex
            try budget()
            let buttons = bars.count == 1 ? bars[0].buttons.matching(
                NSPredicate(format: "label == %@", "Editor")).allElementsBoundByIndex : []
            try budget()
            try save(["navigationBarQueryCount": bars.count, "buttonQueryCount": buttons.count,
                "observedUTC": formatter.string(from: Date())], String(format: "query-%02d.original.json", ordinal))
            try budget()
            try require(buttons.count <= 1, "EDITOR_QUERY_NOT_UNIQUE")
            var candidates: [QAImportSheetSelection.Candidate] = []
            for (index, button) in buttons.enumerated() {
                let exists = button.exists
                try budget()
                let hittable = exists && button.isHittable
                try budget()
                var node: QAImportSheetSelection.Node?
                var row: [String: Any] = ["queryIndex": index, "exists": exists,
                    "hittable": hittable, "observedUTC": formatter.string(from: Date())]
                if exists {
                    let snapshot = try button.snapshot()
                    try budget()
                    let observed = try model(snapshot)
                    node = observed.0
                    row["snapshot"] = observed.1
                }
                try save(row, String(format: "candidate-%02d.original.json", ordinal))
                try budget()
                candidates.append(QAImportSheetSelection.Candidate(queryIndex: index, exists: exists,
                    hittable: hittable, snapshot: node))
            }
            let snapshot = try shortcuts.snapshot()
            try budget()
            let current = try model(snapshot)
            try save(current.1, String(format: "snapshot-%02d.original.json", ordinal))
            try budget()
            let decision = bars.count == 1 ? QAExistingEditorNavigation.select(current: current.0,
                candidates: candidates, context: .init(expectedName: name, foreground: foreground,
                alreadyInvoked: invocationCount > 0, now: Date(), deadline: deadline)) :
                QAExistingEditorNavigation.rejected("NO_UNIQUE_REQUESTED_EDITOR_QUERY")
            var evidence: [String: Any] = ["reason": decision.reason,
                "navigationBarQueryCount": bars.count, "buttonQueryCount": buttons.count,
                "currentNavigationBarCount": decision.currentNavigationBarCount,
                "matchedCandidateCount": decision.matchedCandidateCount,
                "observedUTC": formatter.string(from: Date()), "canNavigate": decision.canNavigate]
            if let binding = decision.binding {
                selectedButton = buttons[binding.queryIndex]
                evidence["queryIndex"] = binding.queryIndex
                evidence["navigationBarPath"] = binding.navigationBarPath
                evidence["buttonPath"] = binding.buttonPath
            }
            try save(evidence, String(format: "selection-%02d.original.json", ordinal))
            ordinal += 1
            try budget()
            return decision
        }
        try save(["schema": "cherri-existing-editor-navigation/1", "expectedName": name,
            "startedUTC": formatter.string(from: started), "deadlineUTC": formatter.string(from: deadline),
            "nativeImportInvoked": false, "nativeRuntimeInvoked": false,
            "navigationInvocationCount": 0, "formalAcceptanceGranted": false], "intent.original.json")
        do {
            try require(!name.isEmpty && name.utf8.count <= 4096, "EDITOR_NAME_BOUND")
            let state = shortcuts.state
            try budget()
            try require(state == .runningForeground || state == .runningBackground, "EDITOR_SHORTCUTS_NOT_RUNNING")
            if state != .runningForeground {
                shortcuts.activate()
                try budget()
                let foreground = shortcuts.wait(for: .runningForeground, timeout: min(8, deadline.timeIntervalSinceNow))
                try budget()
                try require(foreground, "EDITOR_SHORTCUTS_NOT_FOREGROUND")
            }
            let selected = try QAExistingEditorNavigation.inspectForNavigation(observe: observe,
                capture: { try screenshot("screen.before.original.png") })
            try budget()
            try require(selected.canNavigate, selected.reason)
            let button = try XCTUnwrap(selectedButton)
            try require(invocationCount == 0, "EDITOR_NAVIGATION_ALREADY_INVOKED")
            // Claim once before the native call. A returned tap is not itself
            // proof that the editor displayed any action or executed a workflow.
            invocationCount = 1
            try save(["expectedName": name, "navigationInvocationCount": invocationCount,
                "invokedUTC": formatter.string(from: Date()), "buttonLabel": "Editor",
                "nativeImportInvoked": false, "nativeRuntimeInvoked": false,
                "formalAcceptanceGranted": false], "navigation-intent.original.json")
            try budget()
            button.tap()
            try budget()
            try save(["returnedUTC": formatter.string(from: Date()), "navigationInvocationCount": invocationCount],
                     "navigation-return.original.json")
            let after = try shortcuts.snapshot()
            try budget()
            let current = try model(after)
            try save(current.1, "snapshot.after.original.json")
            try budget()
            try screenshot("screen.after.original.png")
            try budget()
            let result: [String: Any] = ["schema": "cherri-existing-editor-navigation/1",
                "outcome": "EDITOR_NAVIGATION_AND_AX_RETAINED", "expectedName": name,
                "completedUTC": formatter.string(from: Date()), "selectionObservations": ordinal,
                "navigationInvocationCount": invocationCount, "nativeImportInvoked": false,
                "nativeRuntimeInvoked": false, "formalAcceptanceGranted": false,
                "actionListRequiresOriginalIntake": true]
            try save(result, "result.original.json")
            return result
        } catch {
            let failure: [String: Any] = ["schema": "cherri-existing-editor-navigation/1",
                "outcome": "EDITOR_NAVIGATION_FAILED", "expectedName": name,
                "completedUTC": formatter.string(from: Date()), "reason": (error as NSError).localizedDescription,
                "selectionObservations": ordinal, "navigationInvocationCount": invocationCount,
                "nativeImportInvoked": false, "nativeRuntimeInvoked": false,
                "formalAcceptanceGranted": false]
            try? save(failure, "failure.original.json")
            throw error
        }
    }


    // Additive observer for the complete original scenarios. It never launches
    // a workflow or supplies a native value. The separately owned collector
    // publishes actual invocation progress; XCTest records only AX and taps.
    private func observeOriginalRuntime(_ command: DifferentialCommand) throws -> [String: Any] {
        let name = try XCTUnwrap(command.shortcutName)
        let noncePrefix = "runtime-original-"
        func require(_ condition: Bool, _ code: String) throws {
            guard condition else {
                throw NSError(domain: "CherriCompleteRuntimeUI", code: 1,
                              userInfo: [NSLocalizedDescriptionKey: code])
            }
        }
        try require(command.operation == "runtime-observe-original" &&
                    command.id.range(of: "^runtime-original-[0-9a-f]{32}$", options: .regularExpression) != nil,
                    "ORIGINAL_UI_COMMAND")
        let nonce = String(command.id.dropFirst(noncePrefix.count))
        let requestURL = runDirectory.appendingPathComponent("runtime-observation-" + command.id + ".json")
        let requestBytes = try Data(contentsOf: requestURL)
        try require(requestBytes.count <= 65536, "ORIGINAL_UI_REQUEST_BOUND")
        let request = try XCTUnwrap(JSONSerialization.jsonObject(with: requestBytes) as? [String: Any])
        try require(Set(request.keys) == Set(["schema", "runNonce", "shortcutName", "deviceUdid",
            "executionProtocol", "expectedDisplays", "menuChoices", "progressFile"]),
            "ORIGINAL_UI_REQUEST_SCHEMA")
        let executionProtocol = try XCTUnwrap(request["executionProtocol"] as? String)
        let device = try XCTUnwrap(request["deviceUdid"] as? String)
        let displays = try XCTUnwrap(request["expectedDisplays"] as? [String])
        let choices = try XCTUnwrap(request["menuChoices"] as? [String])
        let progressName = "native-progress-" + command.id + ".json"
        try require(request["schema"] as? String == "cherri-native-complete-ui-request/1" &&
                    request["runNonce"] as? String == nonce && request["shortcutName"] as? String == name &&
                    request["progressFile"] as? String == progressName && !name.isEmpty &&
                    device.range(of: "^[0-9A-Fa-f-]{36}$", options: .regularExpression) != nil &&
                    displays.count <= 256 && choices.count <= 32 &&
                    (displays + choices).allSatisfy { $0.utf8.count <= 65536 },
                    "ORIGINAL_UI_REQUEST_CONTEXT")
        let bundle: String
        switch executionProtocol {
        case "ios-imported-workflow-engine/1", "ios-imported-dedicated53-engine/1": bundle = "org.cherrilang.qa.Receiver"
        case "ios-shortcuts-x-callback/1": bundle = "com.apple.shortcuts"
        default: throw NSError(domain: "CherriCompleteRuntimeUI", code: 2,
                              userInfo: [NSLocalizedDescriptionKey: "ORIGINAL_UI_PROTOCOL"])
        }
        let app = XCUIApplication(bundleIdentifier: bundle)
        let folder = runDirectory.appendingPathComponent(command.id + "-original-runtime-ui", isDirectory: true)
        try require(!FileManager.default.fileExists(atPath: folder.path), "ORIGINAL_UI_OUTPUT_EXISTS")
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: false,
                                               attributes: [.posixPermissions: 0o700])
        let deadline = Date().addingTimeInterval(40)
        var sequence = 0
        var observationOrdinal = 0
        var eventBytes = Data()
        var tapped = Set<String>()
        var displayIndex = 0
        var choiceIndex = 0
        func budget() throws { try require(Date() < deadline, "ORIGINAL_UI_DEADLINE") }
        func digest(_ bytes: Data) -> String {
            SHA256.hash(data: bytes).map { String(format: "%02x", $0) }.joined()
        }
        func saveBytes(_ bytes: Data, _ filename: String) throws -> [String: Any] {
            try require(bytes.count <= 2 * 1024 * 1024, "ORIGINAL_UI_FILE_BOUND")
            let url = folder.appendingPathComponent(filename)
            try bytes.write(to: url, options: .withoutOverwriting)
            try FileManager.default.setAttributes([.posixPermissions: 0o600], ofItemAtPath: url.path)
            return ["path": command.id + "-original-runtime-ui/" + filename,
                    "bytes": bytes.count, "sha256": digest(bytes)]
        }
        func save(_ value: Any, _ filename: String) throws -> [String: Any] {
            let bytes = try JSONSerialization.data(withJSONObject: value, options: [.sortedKeys])
            return try saveBytes(bytes, filename)
        }
        func emit(_ event: String, _ detail: [String: Any], _ uptime: TimeInterval) throws {
            let row: [String: Any] = ["schema": "cherri-native-complete-ui-events/2",
                "sequence": sequence, "runNonce": nonce, "shortcutName": name, "deviceUdid": device,
                "executionProtocol": executionProtocol, "uptime": uptime, "event": event, "detail": detail]
            var raw = try JSONSerialization.data(withJSONObject: row, options: [.sortedKeys])
            raw.append(10)
            try require(eventBytes.count + raw.count <= 2 * 1024 * 1024, "ORIGINAL_UI_STREAM_BOUND")
            _ = try saveBytes(raw, String(format: "event-%04d.original.jsonl", sequence))
            eventBytes.append(raw)
            sequence += 1
        }
        func progress() throws -> (Data, [String: Any])? {
            let url = runDirectory.appendingPathComponent(progressName)
            guard FileManager.default.fileExists(atPath: url.path) else { return nil }
            let properties = try url.resourceValues(forKeys: [.isRegularFileKey, .isSymbolicLinkKey])
            try require(properties.isRegularFile == true && properties.isSymbolicLink == false,
                        "ORIGINAL_UI_PROGRESS_FILE")
            let raw = try Data(contentsOf: url)
            try require(raw.count > 0 && raw.count <= 65536, "ORIGINAL_UI_PROGRESS_BOUND")
            let value = try XCTUnwrap(JSONSerialization.jsonObject(with: raw) as? [String: Any])
            try require(Set(value.keys) == Set(["schema", "runNonce", "shortcutName", "deviceUdid",
                "executionProtocol", "state", "uptime", "frameId", "invocationId", "index",
                "identifier", "prepareSequence"]), "ORIGINAL_UI_PROGRESS_SCHEMA")
            try require(value["schema"] as? String == "cherri-native-complete-progress/1" &&
                        value["runNonce"] as? String == nonce &&
                        value["shortcutName"] as? String == name &&
                        value["deviceUdid"] as? String == device &&
                        value["executionProtocol"] as? String == executionProtocol,
                        "ORIGINAL_UI_PROGRESS_CONTEXT")
            return (raw, value)
        }
        func integer(_ value: Any?) -> Int? {
            guard let number = value as? NSNumber, CFGetTypeID(number) != CFBooleanGetTypeID() else { return nil }
            let raw = number.doubleValue
            guard raw.isFinite, raw >= 0, raw <= 100000, raw.rounded() == raw else { return nil }
            return Int(raw)
        }
        func typeName(_ value: XCUIElement.ElementType) -> String {
            switch value {
            case .application: return "application"
            case .window: return "window"
            case .sheet: return "sheet"
            case .alert: return "alert"
            case .button: return "button"
            case .staticText: return "staticText"
            case .textView: return "textView"
            case .other: return "other"
            default: return "unsupported"
            }
        }
        typealias Node = (path: [Int], snapshot: XCUIElementSnapshot)
        func flatten(_ root: XCUIElementSnapshot) throws -> ([Node], [[String: Any]]) {
            var nodes: [Node] = []
            var rows: [[String: Any]] = []
            func visit(_ item: XCUIElementSnapshot, _ path: [Int]) throws {
                try require(nodes.count < 8192 && path.count <= 64 &&
                            item.label.utf8.count <= 65536 && item.identifier.utf8.count <= 4096,
                            "ORIGINAL_UI_AX_BOUND")
                let frame = item.frame
                try require([frame.minX, frame.minY, frame.width, frame.height].allSatisfy { $0.isFinite },
                            "ORIGINAL_UI_AX_FRAME")
                nodes.append((path, item))
                rows.append(["path": path, "type": Int(item.elementType.rawValue),
                    "typeName": typeName(item.elementType), "label": item.label,
                    "identifier": item.identifier, "enabled": item.isEnabled, "selected": item.isSelected,
                    "frame": ["x": Double(frame.minX), "y": Double(frame.minY),
                              "width": Double(frame.width), "height": Double(frame.height)],
                    "childCount": item.children.count])
                for (index, child) in item.children.enumerated() { try visit(child, path + [index]) }
            }
            try visit(root, [])
            return (nodes, rows)
        }
        _ = try saveBytes(requestBytes, "request.original.json")
        try emit("started", ["tapCount": 0], ProcessInfo.processInfo.systemUptime)
        do {
            while Date() < deadline {
                guard let observedProgress = try progress() else {
                    Thread.sleep(forTimeInterval: 0.05)
                    continue
                }
                let value = observedProgress.1
                if value["state"] as? String == "finished" {
                    try require(displayIndex == displays.count && choiceIndex == choices.count,
                                "ORIGINAL_UI_INCOMPLETE_EXPECTED_SEQUENCE")
                    _ = try saveBytes(observedProgress.0, "progress.finished.original.json")
                    try emit("finished", ["tapCount": tapped.count], ProcessInfo.processInfo.systemUptime)
                    _ = try saveBytes(eventBytes, "events.original.jsonl")
                    return ["outcome": "ORIGINAL_RUNTIME_AX_AND_TAPS_RETAINED",
                            "displayCount": displayIndex, "choiceCount": choiceIndex,
                            "tapCount": tapped.count, "nativeRuntimeInvoked": false,
                            "formalAcceptanceGranted": false]
                }
                try require(value["state"] as? String != "error", "ORIGINAL_UI_NATIVE_ERROR")
                guard value["state"] as? String == "active",
                      let invocation = value["invocationId"] as? String,
                      let identifier = value["identifier"] as? String,
                      !tapped.contains(invocation),
                      identifier == "is.workflow.actions.showresult" ||
                        identifier == "is.workflow.actions.choosefrommenu" else {
                    Thread.sleep(forTimeInterval: 0.05)
                    continue
                }
                let frameID = try XCTUnwrap(value["frameId"] as? String)
                let actionIndex = try XCTUnwrap(integer(value["index"]))
                let prepareSequence = try XCTUnwrap(integer(value["prepareSequence"]))
                try require(invocation.range(of: "^[A-Za-z0-9._:-]{1,128}$", options: .regularExpression) != nil &&
                            frameID.range(of: "^[A-Za-z0-9._:-]{1,128}$", options: .regularExpression) != nil,
                            "ORIGINAL_UI_INVOCATION_ID")
                try budget()
                try require(app.state == .runningForeground, "ORIGINAL_UI_NATIVE_APP_NOT_FOREGROUND")
                let snapshot = try app.snapshot()
                try budget()
                let flattened = try flatten(snapshot)
                let observedAt = ProcessInfo.processInfo.systemUptime
                let observation = observationOrdinal
                observationOrdinal += 1
                let progressPin = try saveBytes(observedProgress.0,
                    String(format: "progress-%04d.original.json", observation))
                let snapshotPin = try save(["schema": "cherri-native-complete-ax/1",
                    "bundleIdentifier": bundle, "applicationState": Int(app.state.rawValue),
                    "uptime": observedAt, "nodes": flattened.1],
                    String(format: "snapshot-%04d.original.json", observation))
                let containers = flattened.0.filter {
                    ($0.snapshot.elementType == .alert || $0.snapshot.elementType == .sheet) &&
                    !$0.snapshot.frame.isEmpty
                }
                // A not-yet-present modal is observed and retained, not tapped.
                if containers.isEmpty {
                    Thread.sleep(forTimeInterval: 0.05)
                    continue
                }
                try require(containers.count == 1, "ORIGINAL_UI_MODAL_NOT_UNIQUE")
                let container = containers[0]
                let descendants = flattened.0.filter {
                    $0.path.count > container.path.count &&
                    Array($0.path.prefix(container.path.count)) == container.path
                }
                let result = identifier == "is.workflow.actions.showresult"
                try require(result ? displayIndex < displays.count : choiceIndex < choices.count,
                            "ORIGINAL_UI_UNEXPECTED_MODAL")
                let wanted = result ? displays[displayIndex] : choices[choiceIndex]
                let contents = descendants.filter {
                    (result ? ($0.snapshot.elementType == .staticText || $0.snapshot.elementType == .textView) :
                              $0.snapshot.elementType == .button) && $0.snapshot.label == wanted
                }
                let buttons = descendants.filter {
                    $0.snapshot.elementType == .button && $0.snapshot.isEnabled && !$0.snapshot.frame.isEmpty &&
                    (result ? ["Done", "OK"].contains($0.snapshot.label) : $0.snapshot.label == wanted)
                }
                try require(contents.count == 1 && buttons.count == 1, "ORIGINAL_UI_CONTENT_OR_BUTTON_NOT_UNIQUE")
                let content = contents[0], button = buttons[0]
                let current = try XCTUnwrap(try progress())
                try require(current.1["state"] as? String == "active" &&
                            current.1["invocationId"] as? String == invocation &&
                            current.1["frameId"] as? String == frameID &&
                            integer(current.1["index"]) == actionIndex &&
                            integer(current.1["prepareSequence"]) == prepareSequence &&
                            current.1["identifier"] as? String == identifier,
                            "ORIGINAL_UI_INVOCATION_CHANGED_BEFORE_TAP")
                _ = try saveBytes(current.0, String(format: "progress-pre-tap-%04d.original.json", sequence))
                try emit(result ? "result-observed" : "choice-observed", [
                    "invocationId": invocation, "frameId": frameID,
                    "index": actionIndex, "identifier": identifier,
                    "prepareSequence": prepareSequence,
                    "progress": progressPin, "snapshot": snapshotPin,
                    "containerPath": container.path, "contentPath": content.path,
                    "buttonPath": button.path, "actualText": content.snapshot.label], observedAt)
                try budget()
                let invokedAt = ProcessInfo.processInfo.systemUptime
                _ = try save(["invocationId": invocation, "frameId": frameID,
                    "buttonPath": button.path, "uptime": invokedAt, "tapCount": 1],
                    String(format: "tap-intent-%04d.original.json", sequence))
                tapped.insert(invocation)
                let frame = button.snapshot.frame
                app.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0))
                    .withOffset(CGVector(dx: frame.midX - app.frame.minX,
                                         dy: frame.midY - app.frame.minY)).tap()
                let returnedAt = ProcessInfo.processInfo.systemUptime
                try emit("tapped", ["invocationId": invocation, "frameId": frameID,
                    "buttonPath": button.path, "tapCount": 1, "returnedUptime": returnedAt], invokedAt)
                if result { displayIndex += 1 } else { choiceIndex += 1 }
                try budget()
            }
            throw NSError(domain: "CherriCompleteRuntimeUI", code: 3,
                          userInfo: [NSLocalizedDescriptionKey: "ORIGINAL_UI_DEADLINE"])
        } catch {
            _ = try? saveBytes(eventBytes, "events.failed.original.jsonl")
            _ = try? save(["outcome": "ORIGINAL_RUNTIME_UI_FAILED",
                "reason": (error as NSError).localizedDescription, "tapCount": tapped.count,
                "displayCount": displayIndex, "choiceCount": choiceIndex,
                "nativeRuntimeInvoked": false, "formalAcceptanceGranted": false],
                "failure.original.json")
            throw error
        }
    }

    private func importShortcut(_ command: DifferentialCommand) throws -> [String: Any] {
        try QAImportedShortcutObserver(runDirectory: runDirectory, shortcuts: shortcuts,
            capture: { self.capture($0) }).importShortcut(command)
    }

    private func consentForRuntime(_ command: DifferentialCommand) throws -> [String: Any] {
        let completion = runDirectory.appendingPathComponent("completion-" + command.id + ".json")
        let deadline = Date().addingTimeInterval(40)
        var taps: [String] = []
        var lastInspection = Date.distantPast
        while Date() < deadline {
            if FileManager.default.fileExists(atPath: completion.path) {
                return ["outcome": "CALLBACK_OBSERVED_BY_HOST", "consentTaps": taps]
            }
            if Date().timeIntervalSince(lastInspection) > 2 {
                lastInspection = Date()
                for app in [shortcuts, springboard] where app.state == .runningForeground {
                    let snapshot = try app.snapshot()
                    for label in ["Always Allow", "Allow Once", "Allow", "Open"] {
                        if let frame = consentFrame(snapshot, label: label) {
                            capture(command.id + "-consent-" + String(taps.count))
                            app.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0))
                                .withOffset(CGVector(dx: frame.midX - app.frame.minX,
                                                     dy: frame.midY - app.frame.minY)).tap()
                            taps.append(label)
                            Thread.sleep(forTimeInterval: 0.5)
                            break
                        }
                    }
                }
            }
            Thread.sleep(forTimeInterval: 0.2)
        }
        capture(command.id + "-runtime-timeout")
        return ["outcome": "CALLBACK_NOT_OBSERVED", "consentTaps": taps]
    }

    func testDifferentialImportsAndRuntimeConsent() throws {
        try write(["ready": true], to: "ready.json")
        let deadline = Date().addingTimeInterval(3200)
        var lastID = ""
        while Date() < deadline {
            let path = runDirectory.appendingPathComponent("command.json")
            guard let data = try? Data(contentsOf: path),
                  let command = try? JSONDecoder().decode(DifferentialCommand.self, from: data),
                  command.id != lastID else {
                Thread.sleep(forTimeInterval: 0.2)
                continue
            }
            XCTAssertNotNil(command.id.range(of: "^[A-Za-z0-9_-]+$", options: .regularExpression))
            lastID = command.id
            var started: [String: Any] = [
                "id": command.id, "operation": command.operation, "outcome": "STARTED",
                "timestamp": ISO8601DateFormatter().string(from: Date())
            ]
            if let name = command.shortcutName {
                started["shortcutName"] = name
            }
            try write(started, to: "phase-started-" + command.id + ".json")
            var receipt: [String: Any]
            switch command.operation {
            case "observe-import": receipt = try observeImportSheet(command)
            case "navigate-existing-editor": receipt = try navigateExistingEditor(command)
            case "import": receipt = try importShortcut(command)
            case "runtime": receipt = try consentForRuntime(command)
            case "runtime-observe-original": receipt = try observeOriginalRuntime(command)
            case "finish":
                try write(["id": command.id, "outcome": "FINISHED"], to: "ack-" + command.id + ".json")
                return
            default:
                XCTFail("Unknown differential command")
                receipt = ["outcome": "UNKNOWN_COMMAND"]
            }
            receipt["id"] = command.id
            receipt["operation"] = command.operation
            receipt["timestamp"] = ISO8601DateFormatter().string(from: Date())
            try write(receipt, to: "ack-" + command.id + ".json")
        }
        XCTFail("Differential batch exceeded its bounded deadline")
    }
}
