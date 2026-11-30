import Foundation
import CryptoKit

/// Expected identities only. Import and automatic execution still require their
/// independent original receipts; this profile cannot grant either acceptance.
struct TriggerEntityFixtureProfile: Decodable {
    let schema: String
    let dialect: String
    let compilerSource: String
    let name: String
    let nonce: String
    let rowId: Int
    let workflowUUID: String
    let storedActionCount: Int
    let unsignedSHA256: String
    let signedSHA256: String
    let nativeImportBindingSHA256: String
    let nativeProbeConfigSHA256: String
    let fixtureManifestSHA256: String

    private enum CodingKeys: String, CodingKey, CaseIterable {
        case schema, dialect, compilerSource, name, nonce, rowId, workflowUUID
        case storedActionCount, unsignedSHA256, signedSHA256
        case nativeImportBindingSHA256, nativeProbeConfigSHA256, fixtureManifestSHA256
    }

    struct Failure: Error, CustomStringConvertible {
        let code: String
        var description: String { code }
    }

    static let s2Source = "cec7e9d597bae4291cdbb2f02e3ab89c00979eb0"
    static let s2V2Name = "cherri-stage1-v2-entity-cec7e9d5-20261130"
    static let s2LegacyName = "cherri-stage1-legacy-entity-cec7e9d5-20261130"
    static let s2V2Nonce = "7261f1f5f325c0d0d6d05a26cf667c54"
    static let s2LegacyNonce = "669acf4e70558b291197df1c865bf6f0"
    static let modelConfigSHA256 = "c1b8d46d1af4cfc38fdde1027294264c0f60a3eeda985d379b6a56b663e26a29"

    static let originalLegacy = TriggerEntityFixtureProfile(
        schema: "cherri-native-entity-event-profile/historical",
        dialect: "legacy",
        compilerSource: "ed1c242afe3c9150ae667d85297c7df1eac6cd9d",
        name: "cherri-stage1-legacy-entity-ed1c242a-20261130",
        nonce: "a021bb81591d41c7940c1959e496ce5f",
        rowId: 12, workflowUUID: "CBA0F5AD-8323-4A29-B302-1821A2FAA3CA",
        storedActionCount: 10,
        unsignedSHA256: "dd2a13ce472a9e0232be1c951d0aa97ce4846c066e2dff245a978b68b5522334",
        signedSHA256: "057101d7942fde6faafa7be0adc490904c895e0f742e1ee33650eb37a50da63a",
        nativeImportBindingSHA256: "ffc14a41847f87e8a5a499815ef42744df9b4ad4dc5d9c551a5fefd78abad0e2",
        nativeProbeConfigSHA256: modelConfigSHA256, fixtureManifestSHA256: "")

    var isS2: Bool { schema == "cherri-native-entity-event-profile/1" }

    private static func require(_ condition: Bool, _ code: String) throws {
        if !condition { throw Failure(code: code) }
    }

    private static func isHash(_ value: String) -> Bool {
        value.range(of: "^[a-f0-9]{64}$", options: .regularExpression) == value.startIndex..<value.endIndex
    }

    static func load(environment: [String: String]) throws -> TriggerEntityFixtureProfile {
        let path = environment["CHERRI_TRIGGER_ENTITY_PROFILE"]
        let pin = environment["CHERRI_TRIGGER_ENTITY_PROFILE_SHA256"]
        if path == nil && pin == nil { return originalLegacy }
        guard let path = path, let pin = pin else { throw Failure(code: "PROFILE_PAIR") }
        try require(path.hasPrefix("/") && isHash(pin), "PROFILE_LOCATION_OR_PIN")
        let attributes = try FileManager.default.attributesOfItem(atPath: path)
        try require(attributes[.type] as? FileAttributeType == .typeRegular, "PROFILE_REGULAR_FILE")
        let handle = try FileHandle(forReadingFrom: URL(fileURLWithPath: path))
        defer { try? handle.close() }
        let data = try handle.read(upToCount: 65537) ?? Data()
        return try decode(data, expectedSHA256: pin)
    }

    static func decode(_ data: Data, expectedSHA256: String) throws -> TriggerEntityFixtureProfile {
        try require(!data.isEmpty && data.count <= 65536, "PROFILE_BOUND")
        try require(isHash(expectedSHA256), "PROFILE_PIN_SYNTAX")
        let actual = SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
        try require(actual == expectedSHA256, "PROFILE_HASH")
        guard let object = try JSONSerialization.jsonObject(with: data) as? [String: Any] else {
            throw Failure(code: "PROFILE_OBJECT")
        }
        try require(Set(object.keys) == Set(CodingKeys.allCases.map { $0.rawValue }), "PROFILE_KEYS")
        let profile = try JSONDecoder().decode(TriggerEntityFixtureProfile.self, from: data)
        try require(profile.schema == "cherri-native-entity-event-profile/1", "PROFILE_SCHEMA")
        try require(profile.compilerSource == s2Source, "PROFILE_SOURCE")
        try require(["v2", "legacy"].contains(profile.dialect), "PROFILE_DIALECT")
        let v2 = profile.dialect == "v2"
        try require(profile.name == (v2 ? s2V2Name : s2LegacyName), "PROFILE_NAME")
        try require(profile.nonce == (v2 ? s2V2Nonce : s2LegacyNonce), "PROFILE_NONCE")
        try require(profile.storedActionCount == (v2 ? 8 : 10), "PROFILE_ACTION_COUNT")
        try require(profile.rowId > 12, "PROFILE_FRESH_ROW")
        try require(UUID(uuidString: profile.workflowUUID)?.uuidString == profile.workflowUUID, "PROFILE_UUID")
        try require([profile.unsignedSHA256, profile.signedSHA256, profile.nativeImportBindingSHA256,
                     profile.nativeProbeConfigSHA256, profile.fixtureManifestSHA256].allSatisfy(isHash),
                    "PROFILE_ARTIFACT_HASH")
        try require(profile.unsignedSHA256 != profile.signedSHA256, "PROFILE_SIGNED_IDENTITY")
        try require(profile.nativeProbeConfigSHA256 == modelConfigSHA256, "PROFILE_NATIVE_CONFIG")
        return profile
    }

    func requireManifestBinding(_ proof: [String: Any]) throws {
        if isS2 {
            try Self.require(proof["fixtureManifestSHA256"] as? String == fixtureManifestSHA256,
                             "PROFILE_MANIFEST_BINDING")
        }
    }

    var requiredOffAutomations: [(String, String)] {
        let notification = "When I get a notification from Cherri QA Receiver, "
        var rows = [
            ("cherri-stage1-input-ed1c242a-20261130", notification),
            ("cherri-stage1-entity-ed1c242a-20261130", notification),
            ("cherri-stage1-app-open-ed1c242a-20261130", "When Cherri QA Receiver is opened, "),
            ("cherri-stage1-app-close-ed1c242a-20261130", "When Cherri QA Receiver is closed, ")
        ]
        if isS2 {
            rows.append((Self.originalLegacy.name, notification))
            if dialect == "legacy" { rows.append((Self.s2V2Name, notification)) }
        }
        return rows
    }
}
