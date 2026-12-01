import XCTest

/// Synthetic admission controls only. These tests never import or execute an
/// Apple shortcut and their authored receipts have no native evidence authority.
final class FreshTriggerFixtureProfileTests: XCTestCase {
    private let source = "e346c3a1ad9fe8d8f831b922cd89a96142e9b983"
    private let nonce = "11111111111111111111111111111111"
    private var now: Date { ISO8601DateFormatter().date(from: "2026-12-01T18:00:00Z")! }

    private func fixture() -> [String: Any] {
        [
            "schema": "cherri-fresh-native-trigger-profile/1", "scope": "IMPORT_IDENTITY_ONLY",
            "owner": "PRO-02/root", "compilerSource": source,
            "builtHarnessSource": String(repeating: "2", count: 40),
            "controllerSource": String(repeating: "3", count: 40),
            "runId": "synthetic-admission-control",
            "simulatorUDID": "D631D98E-2271-4948-B465-8EDBA9BD4D68",
            "kind": "notification-app-entity", "targetBundle": "org.cherrilang.qa.Receiver",
            "targetLabel": "Cherri QA Receiver", "dialect": "legacy",
            "name": "cherri-pro02-entity-e346c3a1-" + nonce, "nonce": nonce,
            "rowId": 31, "workflowUUID": "00112233-4455-6677-8899-AABBCCDDEEFF", "storedActionCount": 10,
            "sourceSHA256": String(repeating: "1", count: 64),
            "unsignedSHA256": String(repeating: "2", count: 64),
            "signedSHA256": String(repeating: "3", count: 64),
            "fixtureManifestSHA256": String(repeating: "4", count: 64),
            "nativeImportBindingSHA256": String(repeating: "5", count: 64),
            "currentObservationSHA256": String(repeating: "6", count: 64),
            "requestSHA256": String(repeating: "7", count: 64), "observedUTC": "2026-12-01T18:00:00Z",
            "actionsEqualUnsigned": true, "exactNameUnique": true, "queryOnly": true,
            "sourceSQLWrites": 0, "nativeImportStatus": "IMPORTED_BOUND",
            "executionAuthorized": false, "manualShortcutDispatchAllowed": false,
            "automaticTriggerVerified": false, "formalAcceptanceGranted": false
        ]
    }

    private func pins(_ value: [String: Any]) -> FreshTriggerFixtureProfile.RootPins {
        .init(compilerSource: value["compilerSource"] as! String,
              builtHarnessSource: value["builtHarnessSource"] as! String,
              controllerSource: value["controllerSource"] as! String,
              runId: value["runId"] as! String, simulatorUDID: value["simulatorUDID"] as! String,
              name: value["name"] as! String, nonce: value["nonce"] as! String)
    }

    private func encoded(_ value: [String: Any]) throws -> Data {
        try JSONSerialization.data(withJSONObject: value, options: [.sortedKeys, .withoutEscapingSlashes])
    }

    private func decode(_ value: [String: Any], pins: FreshTriggerFixtureProfile.RootPins? = nil,
                        now: Date? = nil) throws -> FreshTriggerFixtureProfile {
        let data = try encoded(value)
        return try FreshTriggerFixtureProfile.decode(data, expectedSHA256: FreshTriggerFixtureProfile.hash(data),
                                                      pins: pins ?? self.pins(fixture()), now: now ?? self.now)
    }

    private func reject(_ value: [String: Any], code: String,
                        pins: FreshTriggerFixtureProfile.RootPins? = nil, now: Date? = nil,
                        file: StaticString = #filePath, line: UInt = #line) {
        XCTAssertThrowsError(try decode(value, pins: pins, now: now), file: file, line: line) { error in
            XCTAssertEqual((error as? FreshTriggerFixtureProfile.Failure)?.code, code, file: file, line: line)
        }
    }

    func testSyntheticCurrentProfileIsImportIdentityOnly() throws {
        let profile = try decode(fixture())
        XCTAssertEqual(profile.compilerSource, source)
        XCTAssertEqual(profile.requiredOffAutomations.count, 7)
        XCTAssertEqual(Set(profile.requiredOffAutomations.map { $0.0 }).count, 7)
        XCTAssertFalse(profile.requiredOffAutomations.contains { $0.0 == profile.name })
        XCTAssertFalse(profile.executionAuthorized)
        XCTAssertFalse(profile.manualShortcutDispatchAllowed)
        XCTAssertFalse(profile.automaticTriggerVerified)
        XCTAssertFalse(profile.formalAcceptanceGranted)
    }

    func testNoHistoricalOrMissingEnvironmentFallback() {
        XCTAssertThrowsError(try FreshTriggerFixtureProfile.load(environment: [:], now: now))
        XCTAssertThrowsError(try FreshTriggerFixtureProfile.load(
            environment: ["CHERRI_TRIGGER_ENTITY_PROFILE": "/old/profile.json"], now: now))
        XCTAssertThrowsError(try FreshTriggerFixtureProfile.load(
            environment: ["CHERRI_FRESH_TRIGGER_PROFILE": "/missing/profile.json"], now: now))
    }

    func testUnknownMissingAndAcceptanceFieldsCannotEnterProfile() {
        var value = fixture()
        value["runtimeExecuted"] = true
        reject(value, code: "FRESH_PROFILE_KEYS")
        for key in ["requestSHA256", "nativeImportBindingSHA256", "sourceSQLWrites", "nonce"] {
            value = fixture()
            value.removeValue(forKey: key)
            reject(value, code: "FRESH_PROFILE_KEYS")
        }
        for key in ["executionAuthorized", "manualShortcutDispatchAllowed",
                    "automaticTriggerVerified", "formalAcceptanceGranted"] {
            value = fixture()
            value[key] = true
            reject(value, code: "FRESH_PROFILE_CANNOT_GRANT_EXECUTION")
        }
    }

    func testDuplicateKeysAndNoncanonicalBytesFailEvenWhenRepinned() throws {
        let original = try encoded(fixture())
        let text = String(decoding: original, as: UTF8.self)
        let duplicate = Data(("{\"schema\":\"cherri-fresh-native-trigger-profile/1\"," + String(text.dropFirst())).utf8)
        for data in [duplicate, original + Data([10]),
                     try JSONSerialization.data(withJSONObject: fixture(), options: [.prettyPrinted, .sortedKeys])] {
            XCTAssertThrowsError(try FreshTriggerFixtureProfile.decode(
                data, expectedSHA256: FreshTriggerFixtureProfile.hash(data), pins: pins(fixture()), now: now)) { error in
                XCTAssertEqual((error as? FreshTriggerFixtureProfile.Failure)?.code, "FRESH_PROFILE_CANONICAL")
            }
        }
    }

    func testSubstitutedOrOversizedProfileBytesFail() throws {
        let original = try encoded(fixture())
        XCTAssertThrowsError(try FreshTriggerFixtureProfile.decode(original,
            expectedSHA256: String(repeating: "0", count: 64), pins: pins(fixture()), now: now))
        for data in [Data(), Data(repeating: 32, count: 65537)] {
            XCTAssertThrowsError(try FreshTriggerFixtureProfile.decode(data,
                expectedSHA256: FreshTriggerFixtureProfile.hash(data), pins: pins(fixture()), now: now))
        }
    }

    func testIndependentRootPinsRejectMixedSourcesRunDeviceNameAndNonce() {
        for key in ["compilerSource", "builtHarnessSource", "controllerSource"] {
            var value = fixture()
            value[key] = String(repeating: "a", count: 40)
            reject(value, code: "FRESH_PROFILE_SOURCE")
        }
        var value = fixture()
        value["runId"] = "other-owner-run"
        reject(value, code: "FRESH_PROFILE_RUN")
        value = fixture()
        value["simulatorUDID"] = "00112233-4455-6677-8899-AABBCCDDEEFF"
        reject(value, code: "FRESH_PROFILE_DEVICE")
        value = fixture()
        value["name"] = "cherri-pro02-other-e346c3a1-" + nonce
        reject(value, code: "FRESH_PROFILE_NAME")
        value = fixture()
        value["nonce"] = "22222222222222222222222222222222"
        reject(value, code: "FRESH_PROFILE_NAME")
    }

    func testHistoricalSourceCannotBeReadmittedWithMatchingPins() {
        for historical in [TriggerEntityFixtureProfile.originalLegacy.compilerSource,
                           TriggerEntityFixtureProfile.s2Source] {
            var value = fixture()
            value["compilerSource"] = historical
            reject(value, code: "FRESH_PROFILE_HISTORICAL_SOURCE", pins: pins(value))
        }
    }

    func testEveryHistoricalNonceIsRejectedWithMatchingNameAndRootPins() {
        for historical in [TriggerEntityFixtureProfile.originalLegacy.nonce,
                           "1960c28d511b40d495a8299716b5fc9a",
                           TriggerEntityFixtureProfile.s2V2Nonce,
                           TriggerEntityFixtureProfile.s2LegacyNonce] {
            var value = fixture()
            value["nonce"] = historical
            value["name"] = "cherri-pro02-entity-e346c3a1-" + historical
            reject(value, code: "FRESH_PROFILE_NONCE", pins: pins(value))
        }
    }

    func testOriginalFreshnessWindowIsUnchanged() throws {
        XCTAssertNoThrow(try decode(fixture(), now: now.addingTimeInterval(120)))
        reject(fixture(), code: "FRESH_PROFILE_STALE", now: now.addingTimeInterval(120.001))
        reject(fixture(), code: "FRESH_PROFILE_STALE", now: now.addingTimeInterval(-0.001))
    }

    func testMissingImportOrFalseActionIdentityFailsClosed() {
        for key in ["actionsEqualUnsigned", "exactNameUnique", "queryOnly"] {
            var value = fixture()
            value[key] = false
            reject(value, code: "FRESH_PROFILE_IMPORT_BINDING")
        }
        var value = fixture()
        value["sourceSQLWrites"] = 1
        reject(value, code: "FRESH_PROFILE_IMPORT_BINDING")
        value = fixture()
        value["nativeImportStatus"] = "IMPORTED"
        reject(value, code: "FRESH_PROFILE_IMPORT_BINDING")
    }

    func testArtifactAndNativeIdentityTypeSubstitutionFailsClosed() {
        var value = fixture()
        value["signedSHA256"] = value["unsignedSHA256"]
        reject(value, code: "FRESH_PROFILE_ARTIFACTS")
        value = fixture()
        value["nativeImportBindingSHA256"] = String(repeating: "F", count: 64)
        reject(value, code: "FRESH_PROFILE_ARTIFACTS")
        value = fixture()
        value["workflowUUID"] = "00112233-4455-6677-8899-aabbccddeeff"
        reject(value, code: "FRESH_PROFILE_NATIVE_IDENTITY")
        for key in ["rowId", "storedActionCount", "sourceSQLWrites"] {
            value = fixture()
            value[key] = true
            XCTAssertThrowsError(try decode(value))
        }
    }

    func testNotebookRoutingCannotBecomeNotificationEntitySupport() throws {
        for kind in ["app-open", "app-close"] {
            var value = fixture()
            value["kind"] = kind
            value["targetBundle"] = "com.davidpovarsky.NotebookHebrew"
            value["targetLabel"] = "Notebook Hebrew"
            let profile = try decode(value)
            XCTAssertEqual(profile.automationLabel,
                           "When Notebook Hebrew is " + (kind == "app-open" ? "opened, " : "closed, ") + profile.name)
            XCTAssertFalse(profile.executionAuthorized)
        }
        var value = fixture()
        value["targetBundle"] = "com.davidpovarsky.NotebookHebrew"
        value["targetLabel"] = "Notebook Hebrew"
        reject(value, code: "FRESH_PROFILE_ENTITY_TARGET")
        value = fixture()
        value["targetBundle"] = "com.apple.shortcuts"
        reject(value, code: "FRESH_PROFILE_TARGET")
        value = fixture()
        value["kind"] = "notification"
        reject(value, code: "FRESH_PROFILE_KIND")
    }
}
