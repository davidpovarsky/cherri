import XCTest
import CryptoKit

final class TriggerEntityFixtureProfileTests: XCTestCase {
    private func fixture(_ dialect: String = "v2") -> [String: Any] {
        [
            "schema": "cherri-native-entity-event-profile/1",
            "dialect": dialect,
            "compilerSource": TriggerEntityFixtureProfile.s2Source,
            "name": dialect == "v2" ? TriggerEntityFixtureProfile.s2V2Name : TriggerEntityFixtureProfile.s2LegacyName,
            "nonce": dialect == "v2" ? TriggerEntityFixtureProfile.s2V2Nonce : TriggerEntityFixtureProfile.s2LegacyNonce,
            "rowId": dialect == "v2" ? 13 : 14,
            "workflowUUID": "00112233-4455-6677-8899-AABBCCDDEEFF",
            "storedActionCount": dialect == "v2" ? 8 : 10,
            "unsignedSHA256": String(repeating: "1", count: 64),
            "signedSHA256": String(repeating: "2", count: 64),
            "nativeImportBindingSHA256": String(repeating: "3", count: 64),
            "nativeProbeConfigSHA256": TriggerEntityFixtureProfile.modelConfigSHA256,
            "fixtureManifestSHA256": String(repeating: "4", count: 64)
        ]
    }

    private func decode(_ fields: [String: Any]) throws -> TriggerEntityFixtureProfile {
        let data = try JSONSerialization.data(withJSONObject: fields, options: [.sortedKeys])
        let hash = SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
        return try TriggerEntityFixtureProfile.decode(data, expectedSHA256: hash)
    }

    func testHistoricalFallbackKeepsOriginalIdentityAndOffSet() throws {
        let original = try TriggerEntityFixtureProfile.load(environment: [:])
        XCTAssertFalse(original.isS2)
        XCTAssertEqual(original.compilerSource, "ed1c242afe3c9150ae667d85297c7df1eac6cd9d")
        XCTAssertEqual(original.name, "cherri-stage1-legacy-entity-ed1c242a-20261130")
        XCTAssertEqual(original.nonce, "a021bb81591d41c7940c1959e496ce5f")
        XCTAssertEqual(original.rowId, 12)
        XCTAssertEqual(original.workflowUUID, "CBA0F5AD-8323-4A29-B302-1821A2FAA3CA")
        XCTAssertEqual(original.storedActionCount, 10)
        XCTAssertEqual(original.unsignedSHA256, "dd2a13ce472a9e0232be1c951d0aa97ce4846c066e2dff245a978b68b5522334")
        XCTAssertEqual(original.signedSHA256, "057101d7942fde6faafa7be0adc490904c895e0f742e1ee33650eb37a50da63a")
        XCTAssertEqual(original.nativeImportBindingSHA256, "ffc14a41847f87e8a5a499815ef42744df9b4ad4dc5d9c551a5fefd78abad0e2")
        XCTAssertEqual(original.requiredOffAutomations.count, 4)
        XCTAssertNoThrow(try original.requireManifestBinding([:]))
    }

    func testExplicitS2ProfilesKeepFrontendAndIsolationBindings() throws {
        let v2 = try decode(fixture())
        let legacy = try decode(fixture("legacy"))
        XCTAssertTrue(v2.isS2 && legacy.isS2)
        XCTAssertEqual(v2.storedActionCount, 8)
        XCTAssertEqual(legacy.storedActionCount, 10)
        XCTAssertEqual(v2.requiredOffAutomations.count, 5)
        XCTAssertEqual(legacy.requiredOffAutomations.count, 6)
        XCTAssertTrue(v2.requiredOffAutomations.contains { $0.0 == TriggerEntityFixtureProfile.originalLegacy.name })
        XCTAssertTrue(legacy.requiredOffAutomations.contains { $0.0 == v2.name })
        XCTAssertFalse(v2.requiredOffAutomations.contains { $0.0 == v2.name })
        XCTAssertFalse(legacy.requiredOffAutomations.contains { $0.0 == legacy.name })
    }

    func testProfileRequiresBothLocationAndBytePin() {
        for environment in [
            ["CHERRI_TRIGGER_ENTITY_PROFILE": "/unread"],
            ["CHERRI_TRIGGER_ENTITY_PROFILE_SHA256": String(repeating: "1", count: 64)],
            ["CHERRI_TRIGGER_ENTITY_PROFILE": "relative",
             "CHERRI_TRIGGER_ENTITY_PROFILE_SHA256": String(repeating: "1", count: 64)],
            ["CHERRI_TRIGGER_ENTITY_PROFILE": "/unread",
             "CHERRI_TRIGGER_ENTITY_PROFILE_SHA256": String(repeating: "1", count: 64) + "\n"]
        ] {
            XCTAssertThrowsError(try TriggerEntityFixtureProfile.load(environment: environment))
        }
    }

    func testProfileRejectsSubstitutedBytesAndUnboundedInput() throws {
        let data = try JSONSerialization.data(withJSONObject: fixture(), options: [.sortedKeys])
        XCTAssertThrowsError(try TriggerEntityFixtureProfile.decode(data, expectedSHA256: String(repeating: "0", count: 64)))
        let hash = SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
        XCTAssertThrowsError(try TriggerEntityFixtureProfile.decode(data + Data([0x20]), expectedSHA256: hash))
        XCTAssertThrowsError(try TriggerEntityFixtureProfile.decode(Data(), expectedSHA256: hash))
        XCTAssertThrowsError(try TriggerEntityFixtureProfile.decode(Data(repeating: 0x20, count: 65537), expectedSHA256: hash))
    }

    func testProfileRejectsWrongIdentityAndHistoricalReuse() throws {
        let mutations: [(String, Any)] = [
            ("schema", "cherri-native-entity-event-profile/2"),
            ("compilerSource", TriggerEntityFixtureProfile.originalLegacy.compilerSource),
            ("dialect", "automatic"),
            ("name", TriggerEntityFixtureProfile.s2V2Name + "-copy"),
            ("name", TriggerEntityFixtureProfile.s2LegacyName),
            ("nonce", TriggerEntityFixtureProfile.s2V2Nonce + "\n"),
            ("nonce", TriggerEntityFixtureProfile.s2LegacyNonce),
            ("rowId", 12), ("rowId", 0), ("rowId", true), ("rowId", "13"),
            ("workflowUUID", "00112233-4455-6677-8899-aabbccddeeff"),
            ("workflowUUID", "not-a-uuid"),
            ("storedActionCount", 10), ("storedActionCount", true),
            ("unsignedSHA256", String(repeating: "1", count: 64) + "\n"),
            ("signedSHA256", String(repeating: "1", count: 64)),
            ("nativeImportBindingSHA256", ""),
            ("nativeProbeConfigSHA256", String(repeating: "5", count: 64)),
            ("fixtureManifestSHA256", String(repeating: "F", count: 64))
        ]
        for (key, value) in mutations {
            var fields = fixture()
            fields[key] = value
            XCTAssertThrowsError(try decode(fields), key)
        }
    }

    func testProfileRejectsExtraMissingOrClaimedAcceptanceFields() throws {
        for field in ["rowId", "signedSHA256", "fixtureManifestSHA256"] {
            var fields = fixture()
            fields.removeValue(forKey: field)
            XCTAssertThrowsError(try decode(fields), field)
        }
        for field in ["formalAcceptanceGranted", "automaticTriggerVerified", "runtimeConsentTapCount"] {
            var fields = fixture()
            fields[field] = true
            XCTAssertThrowsError(try decode(fields), field)
        }
    }

    func testFreshPreconditionMustBindActualFixtureManifest() throws {
        let profile = try decode(fixture())
        XCTAssertNoThrow(try profile.requireManifestBinding(["fixtureManifestSHA256": profile.fixtureManifestSHA256]))
        XCTAssertThrowsError(try profile.requireManifestBinding([:]))
        XCTAssertThrowsError(try profile.requireManifestBinding(["fixtureManifestSHA256": String(repeating: "5", count: 64)]))
    }
}
