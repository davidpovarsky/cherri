// Source-only extension. The assembler appends it to the exact original QA file.
// This is a distinct entry point and a new harness, never the original test02.
import CoreFoundation

private enum CherriOwnedEditorCaptureContract {
    static let device = "03100A57-3D45-4E53-BE26-2C66BD48E694"
    static let name = "qa-scroll-editor-next-4343abda-v2"
    static let recordUUID = "80DA67BE-35C1-4D9A-82F6-464483576039"
    static let originalSource = "062e68132fe49fb844d1df1c6f88e3241e01ea33be76eecf0b6bc6af261d4321"
    static let originalUnsigned = "54462ecc8aa363f44cceab9b9b551c0f0746e5c98d9763c07eecd3bc74ad46d6"
    static let storedGraph = "7e928bf2b5f83aa85c99339fee6a5d4199351dbedf837ff886b543bebcd012ea"
    static let compiledCaptureCommit = "__OWNED_CAPTURE_SOURCE_COMMIT__"
    static func integer(_ value: Any?, equals expected: Int) -> Bool {
        guard let number = value as? NSNumber,
              CFGetTypeID(number) != CFBooleanGetTypeID(),
              !["f", "d"].contains(String(cString: number.objCType)) else { return false }
        return number.doubleValue == Double(expected) && number.intValue == expected
    }
    static func falseBoolean(_ value: Any?) -> Bool {
        guard let number = value as? NSNumber,
              CFGetTypeID(number) == CFBooleanGetTypeID() else { return false }
        return !number.boolValue
    }
    static func trueBoolean(_ value: Any?) -> Bool {
        guard let number = value as? NSNumber,
              CFGetTypeID(number) == CFBooleanGetTypeID() else { return false }
        return number.boolValue
    }
    static func instant(_ value: String) -> Date? {
        let parser = ISO8601DateFormatter()
        parser.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        if let date = parser.date(from: value) { return date }
        parser.formatOptions = [.withInternetDateTime]
        return parser.date(from: value)
    }
    static func validatedProof(_ data: Data, digest: String, now: Date) throws -> [String: Any] {
        guard !data.isEmpty, data.count <= 1_048_576,
              digest.range(of: "^[0-9a-f]{64}$", options: .regularExpression) != nil,
              SHA256.hash(data: data).map({ String(format: "%02x", $0) }).joined() == digest,
              let proof = try JSONSerialization.jsonObject(with: data) as? [String: Any],
              proof["schema"] as? String == "cherri-owned-import-verification-only/1",
              proof["status"] as? String == "COPIED_STORED_GRAPH_VERIFIED",
              proof["fixture"] as? String == name,
              proof["deviceUdid"] as? String == device,
              proof["storedTypedSHA256"] as? String == storedGraph,
              integer(proof["storedTypedActionCount"], equals: 44),
              proof["originalImportStatus"] as? String == "FAILED",
              proof["originalImportFailure"] as? String == "AMBIGUOUS_NAMED_LIBRARY_CELLS",
              proof["originalLibraryFailure"] as? String == "LIBRARY_STORED_ACTIONS",
              falseBoolean(proof["originalImportAccepted"]),
              falseBoolean(proof["observedAppleEditorAX"]),
              falseBoolean(proof["workflowExecuted"]),
              falseBoolean(proof["formalAcceptanceGranted"]),
              falseBoolean(proof["diagnosticCaptureAccepted"]),
              let record = proof["nativeRecord"] as? [String: Any],
              integer(record["rowId"], equals: 1), integer(record["actionRowId"], equals: 1),
              record["workflowUUID"] as? String == recordUUID,
              let originals = proof["originalInputSHA256"] as? [String: String],
              originals["source.cherri"] == originalSource,
              originals["unsigned.shortcut"] == originalUnsigned,
              let current = proof["currentRecordObservation"] as? [String: Any],
              current["schema"] as? String == "cherri-owned-current-record-observation/1",
              current["deviceUdid"] as? String == device,
              current["exactName"] as? String == name,
              trueBoolean(current["queryOnly"]),
              integer(current["sourceSQLWrites"], equals: 0),
              integer(current["nativeRecordCount"], equals: 1),
              falseBoolean(current["workflowExecuted"]),
              let completed = current["readCompletedUTC"] as? String,
              let ended = instant(completed),
              now.timeIntervalSince(ended) >= 0, now.timeIntervalSince(ended) <= 300,
              let rows = current["records"] as? [[String: Any]], rows.count == 1,
              let columns = rows[0]["nativeColumns"] as? [String: Any],
              integer(columns["Z_PK"], equals: 1),
              columns["ZWORKFLOWID"] as? String == recordUUID,
              columns["ZNAME"] as? String == name,
              integer(columns["ZHIDDENFROMLIBRARYANDSYNC"], equals: 0),
              integer(columns["ZTOMBSTONED"], equals: 0),
              integer(rows[0]["storedCount"], equals: 44),
              rows[0]["originalTypedSHA"] as? String == storedGraph else {
            throw NSError(domain: "CherriOwnedEditorCapture", code: 1,
                          userInfo: [NSLocalizedDescriptionKey: "OWNED_VERIFICATION_PACKET_REJECTED"])
        }
        return proof
    }
}

extension CherriSimulatorQAUITests {
    func test90_OwnedBoundRecordEditorCapture() throws {
        let env = ProcessInfo.processInfo.environment
        let expectedShortcutName = CherriOwnedEditorCaptureContract.name
        let execRunNonce = env["CHERRI_QA_EXEC_RUN_NONCE"] ?? ""
        let maxPages = 16
        guard env["SIMULATOR_UDID"] == CherriOwnedEditorCaptureContract.device,
              env["CHERRI_QA_EXPECTED_SHORTCUT_NAME"] == expectedShortcutName,
              env["CHERRI_QA_EXPECT_SIGNED_IMPORT"] == "false",
              env["CHERRI_QA_EXPECT_RUNTIME_RUN"] == "false",
              env["CHERRI_QA_DEFER_RUNTIME_TO_PHASE4B"] == "true",
              env["CHERRI_QA_OWNED_CAPTURE_SOURCE_COMMIT"] == CherriOwnedEditorCaptureContract.compiledCaptureCommit,
              env["CHERRI_QA_SOURCE_SHA"] == CherriOwnedEditorCaptureContract.compiledCaptureCommit,
              env["CHERRI_QA_MAX_EDITOR_PAGES"] == "16",
              CherriOwnedEditorCaptureContract.compiledCaptureCommit.range(
                of: "^[0-9a-f]{40}$", options: .regularExpression) != nil,
              execRunNonce.range(of: "^owned-editor-[0-9a-f]{32}$", options: .regularExpression) != nil,
              let outputPath = env["CHERRI_QA_SHARED_OUTPUT_DIR"],
              outputPath.hasPrefix("/Users/m1/builds/cherri-next-inspector-owned-editor-4343abda/"),
              let proofPath = env["CHERRI_QA_OWNED_VERIFICATION_PATH"],
              let proofSHA = env["CHERRI_QA_OWNED_VERIFICATION_SHA256"] else {
            XCTFail("OWNED_CAPTURE_LAUNCH_CONTRACT")
            return
        }
        let outDir = URL(fileURLWithPath: outputPath).standardizedFileURL
        let proofURL = URL(fileURLWithPath: proofPath).standardizedFileURL
        guard outDir.path.hasPrefix("/Users/m1/builds/cherri-next-inspector-owned-editor-4343abda/evidence/"),
              outDir.resolvingSymlinksInPath() == outDir,
              proofURL.resolvingSymlinksInPath() == proofURL,
              proofURL.deletingLastPathComponent() == outDir,
              proofURL.lastPathComponent == "verification-packet.original.json",
              FileManager.default.fileExists(atPath: outDir.path) else {
            XCTFail("OWNED_CAPTURE_PATH_SCOPE")
            return
        }
        let proof = try CherriOwnedEditorCaptureContract.validatedProof(
            Data(contentsOf: proofURL), digest: proofSHA, now: Date())
        var ownedState: [String: Any] = [
            "schema": "cherri-owned-bound-editor-observation/1",
            "deviceUdid": CherriOwnedEditorCaptureContract.device,
            "fixture": expectedShortcutName,
            "nativeRecordUUID": CherriOwnedEditorCaptureContract.recordUUID,
            "verificationSHA256": proofSHA,
            "captureSourceCommit": CherriOwnedEditorCaptureContract.compiledCaptureCommit,
            "runNonce": execRunNonce,
            "originalImportAccepted": false,
            "workflowExecuted": false,
            "formalAcceptanceGranted": false,
            "observedEditor": false,
            "status": "STARTED",
            "originalImportFailure": proof["originalImportFailure"] ?? "UNAVAILABLE"
        ]
        func saveJSON(_ value: Any, _ name: String) throws {
            let data = try JSONSerialization.data(withJSONObject: value, options: [.prettyPrinted, .sortedKeys])
            try data.write(to: outDir.appendingPathComponent(name), options: .atomic)
        }
        defer {
            if ownedState["status"] as? String == "STARTED" {
                ownedState["status"] = "FAILED_BEFORE_COMPLETE_OBSERVATION"
            }
            try? saveJSON(ownedState, "owned-editor-state.json")
        }
        func stop(_ reason: String) throws {
            ownedState["status"] = "FAILED"
            ownedState["reason"] = reason
            try saveJSON(ownedState, "owned-editor-state.json")
            XCTFail(reason)
            throw NSError(domain: "CherriOwnedEditorCapture", code: 2,
                          userInfo: [NSLocalizedDescriptionKey: reason])
        }
        let shortcuts = XCUIApplication(bundleIdentifier: "com.apple.shortcuts")
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let editorForeground = activateOrLaunchShortcuts(shortcuts, budget: 25, activationWait: 10)
        let launched = editorForeground.canInspect
        var libraryForegroundTransition = QALibraryForegroundGate.acquire(
            isForeground: { shortcuts.state == .runningForeground },
            activate: { shortcuts.activate() },
            waitForForeground: { shortcuts.wait(for: .runningForeground, timeout: $0) })
        let foregroundVerified = libraryForegroundTransition.canInspect
        guard launched, foregroundVerified, shortcuts.state == .runningForeground else {
            try stop("OWNED_SHORTCUTS_FOREGROUND_UNAVAILABLE")
            return
        }
        func keepEditorForeground() -> Bool {
            let value: Bool? = QAEditorForegroundRecovery.inspect(
                editorForeground, state: { self.appLivenessState(shortcuts) }, query: { true })
            if value != true {
                ownedState["reason"] = "OWNED_EDITOR_FOREGROUND_LOST"
                libraryForegroundTransition = libraryForegroundTransition.stoppingAfterForegroundLoss()
                XCTFail("OWNED_EDITOR_FOREGROUND_LOST")
            }
            return value == true
        }
        func observedSnapshot(_ name: String, screen: Int) throws {
            guard keepEditorForeground() else { return }
            let snapshot = try shortcuts.snapshot()
            let viewport = shortcuts.frame
            let nodes = flattenSnapshot(snapshot, screenIndex: screen, viewport: viewport)
            let encoder = JSONEncoder()
            encoder.outputFormatting = [.sortedKeys]
            try encoder.encode(nodes).write(to: outDir.appendingPathComponent(name + ".json"), options: .atomic)
            let screenshot = XCUIScreen.main.screenshot()
            try screenshot.pngRepresentation.write(to: outDir.appendingPathComponent(name + ".png"), options: .atomic)
        }
        func currentUniqueCell(stage: String) throws -> XCUIElement {
            guard keepEditorForeground() else {
                throw NSError(domain: "CherriOwnedEditorCapture", code: 3)
            }
            let query = shortcuts.cells.matching(NSPredicate(format: "label == %@ OR label BEGINSWITH %@",
                expectedShortcutName, expectedShortcutName + ", "))
            let count = query.count
            guard count > 0, count <= 8 else {
                try stop("OWNED_EXACT_CELL_BOUNDS")
                throw NSError(domain: "CherriOwnedEditorCapture", code: 4)
            }
            let cells = query.allElementsBoundByIndex
            var inventory: [[String: Any]] = []
            var hittable: [XCUIElement] = []
            var selectedIndices: [Int] = []
            for (index, cell) in cells.enumerated() {
                guard keepEditorForeground() else {
                    throw NSError(domain: "CherriOwnedEditorCapture", code: 5)
                }
                let exists = cell.exists
                let canHit = exists && cell.isHittable
                let frame = cell.frame
                guard QAEvidenceGeometry.isValid(frame) else {
                    try stop("OWNED_CELL_GEOMETRY")
                    throw NSError(domain: "CherriOwnedEditorCapture", code: 6)
                }
                inventory.append(["queryIndex": index, "exists": exists, "hittable": canHit,
                    "label": sanitizeUIString(cell.label) ?? "",
                    "frame": ["x": Double(frame.origin.x), "y": Double(frame.origin.y),
                              "width": Double(frame.width), "height": Double(frame.height)]])
                if canHit {
                    hittable.append(cell)
                    selectedIndices.append(index)
                }
            }
            try saveJSON(["schema": "cherri-owned-current-cell-selection/1",
                "stage": stage, "fixture": expectedShortcutName,
                "nativeRecordUUID": CherriOwnedEditorCaptureContract.recordUUID,
                "verificationSHA256": proofSHA, "candidates": inventory,
                "hittableIndices": selectedIndices], stage + "-selection.json")
            guard hittable.count == 1 else {
                try stop("OWNED_HITTABLE_CELL_NOT_UNIQUE")
                throw NSError(domain: "CherriOwnedEditorCapture", code: 7)
            }
            let cell = hittable[0]
            guard cell.exists, cell.isHittable,
                  cell.label == expectedShortcutName || cell.label.hasPrefix(expectedShortcutName + ", ") else {
                try stop("OWNED_HITTABLE_CELL_IDENTITY")
                throw NSError(domain: "CherriOwnedEditorCapture", code: 8)
            }
            return cell
        }
        try observedSnapshot("owned-library-before", screen: 0)
        _ = try currentUniqueCell(stage: "initial")
        let cell = try currentUniqueCell(stage: "before-navigation")
        let editCandidates = cell.buttons.matching(NSPredicate(
            format: "label == %@ OR label == %@ OR label == 'Edit' OR label == 'More' OR identifier CONTAINS 'ellipsis'",
            "Edit, " + expectedShortcutName, "More, " + expectedShortcutName)).allElementsBoundByIndex
        guard editCandidates.count <= 8, keepEditorForeground() else {
            try stop("OWNED_EDIT_CONTROL_BOUNDS")
            return
        }
        let controls = editCandidates.filter { $0.exists && $0.isHittable }
        guard controls.count <= 1 else {
            try stop("OWNED_EDIT_CONTROL_AMBIGUOUS")
            return
        }
        if let control = controls.first {
            ownedState["navigation"] = "SCOPED_EDIT_OR_MORE"
            control.tap()
        } else {
            ownedState["navigation"] = "SCOPED_CONTEXT_MENU"
            cell.press(forDuration: 0.9)
        }
        Thread.sleep(forTimeInterval: 1.2)
        try observedSnapshot("owned-after-scoped-navigation", screen: 1)
        if !shortcuts.searchFields["Search Actions"].exists && !shortcuts.buttons["Scripting"].exists {
            var edits: [XCUIElement] = []
            for application in [shortcuts, springboard] {
                guard keepEditorForeground() else { return }
                guard application.state != .notRunning && application.state != .unknown else { continue }
                let query = application.buttons.matching(NSPredicate(format: "label == 'Edit' OR label == 'Edit Shortcut'"))
                guard query.count <= 8 else {
                    try stop("OWNED_MENU_EDIT_BOUNDS")
                    return
                }
                edits.append(contentsOf: query.allElementsBoundByIndex.filter { $0.exists && $0.isHittable })
            }
            guard edits.count == 1 else {
                try stop("OWNED_MENU_EDIT_NOT_UNIQUE")
                return
            }
            edits[0].tap()
            Thread.sleep(forTimeInterval: 1.5)
        }
        guard keepEditorForeground(),
              let state = evaluateEditorState(in: shortcuts, expectedShortcutName: expectedShortcutName,
                                              foreground: editorForeground),
              state.editorOpened, state.identityVerified else {
            try stop("OWNED_EDITOR_IDENTITY_UNVERIFIED")
            return
        }
        let headerPredicate = NSPredicate(format: "label == %@ OR label == %@",
            expectedShortcutName, expectedShortcutName + ", Actions Menu")
        let exactHeaders = shortcuts.navigationBars.descendants(matching: .any).matching(headerPredicate)
        guard exactHeaders.count > 0, exactHeaders.count <= 8,
              !shortcuts.navigationBars["New Shortcut"].exists else {
            try stop("OWNED_EXACT_EDITOR_HEADER_REQUIRED")
            return
        }
        let editorOpened = state.editorOpened
        let editorIdentityVerified = state.identityVerified
        let headerLabels = state.headerLabels
        let shortcutExistsInLibrary = true
        let libraryCells = [expectedShortcutName]
        let importConsentTapped = false
        let importSheetCaptured = false
        ownedState["observedEditor"] = true
        try observedSnapshot("owned-editor-before-pages", screen: 2)

        // OWNED_CAPTURE_REUSES_ORIGINAL_STEP4

        let expectedAnchors = (1...28).map { String(format: "ANCHOR_CARD_%02d", $0) }
        let missingAnchors = expectedAnchors.filter { expected in
            !orderedAnchors.contains(where: { $0.contains(expected) })
        }
        let rtlObserved = orderedAnchors.contains(where: { $0.contains("ANCHOR_RTL_01") })
        ownedState["missingAnchors"] = missingAnchors
        ownedState["rtlAnchorObserved"] = rtlObserved
        ownedState["capturedPages"] = screenshotManifest.count
        ownedState["observedNodeCount"] = allMergedNodes.count
        ownedState["expectedCompiledActions"] = 44
        ownedState["observedNativeActionCount"] = NSNull()
        ownedState["expectedGraphIsNotObservedAX"] = true
        ownedState["bottomEvidence"] = bottomEvidence
        guard !allMergedNodes.isEmpty, !screenshotManifest.isEmpty,
              FileManager.default.fileExists(atPath: outDir.appendingPathComponent("editor-tree.json").path) else {
            try stop("OWNED_EDITOR_TREE_NOT_PERSISTED")
            return
        }
        for entry in screenshotManifest {
            let bytes = try Data(contentsOf: outDir.appendingPathComponent(entry.fileName))
            let digest = SHA256.hash(data: bytes).map { String(format: "%02x", $0) }.joined()
            guard digest == entry.imageSha256 else {
                try stop("OWNED_SCREENSHOT_READBACK_MISMATCH")
                return
            }
        }
        ownedState["status"] = missingAnchors.isEmpty && rtlObserved
            ? "OBSERVED_EDITOR_ANCHORS_COMPLETE" : "PARTIAL_OBSERVED_EDITOR"
        try saveJSON(ownedState, "owned-editor-state.json")
        XCTAssertTrue(missingAnchors.isEmpty && rtlObserved, "OWNED_EDITOR_ANCHORS_INCOMPLETE")
    }
}
