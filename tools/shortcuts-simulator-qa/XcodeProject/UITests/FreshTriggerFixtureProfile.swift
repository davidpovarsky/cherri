import Foundation
import CryptoKit

/// A host-validated import identity. This never authorizes a trigger event or
/// converts an imported workflow into runtime acceptance.
struct FreshTriggerFixtureProfile: Decodable {
    let schema: String
    let scope: String
    let owner: String
    let compilerSource: String
    let builtHarnessSource: String
    let controllerSource: String
    let runId: String
    let simulatorUDID: String
    let kind: String
    let targetBundle: String
    let targetLabel: String
    let dialect: String
    let name: String
    let nonce: String
    let rowId: Int
    let workflowUUID: String
    let storedActionCount: Int
    let sourceSHA256: String
    let unsignedSHA256: String
    let signedSHA256: String
    let fixtureManifestSHA256: String
    let nativeImportBindingSHA256: String
    let currentObservationSHA256: String
    let requestSHA256: String
    let observedUTC: String
    let actionsEqualUnsigned: Bool
    let exactNameUnique: Bool
    let queryOnly: Bool
    let sourceSQLWrites: Int
    let nativeImportStatus: String
    let executionAuthorized: Bool
    let manualShortcutDispatchAllowed: Bool
    let automaticTriggerVerified: Bool
    let formalAcceptanceGranted: Bool

    private enum CodingKeys: String, CodingKey, CaseIterable {
        case schema, scope, owner, compilerSource, builtHarnessSource, controllerSource
        case runId, simulatorUDID, kind, targetBundle, targetLabel, dialect, name, nonce
        case rowId, workflowUUID, storedActionCount, sourceSHA256, unsignedSHA256, signedSHA256
        case fixtureManifestSHA256, nativeImportBindingSHA256, currentObservationSHA256
        case requestSHA256, observedUTC, actionsEqualUnsigned, exactNameUnique, queryOnly
        case sourceSQLWrites, nativeImportStatus, executionAuthorized
        case manualShortcutDispatchAllowed, automaticTriggerVerified, formalAcceptanceGranted
    }

    struct Failure: Error, CustomStringConvertible {
        let code: String
        var description: String { code }
    }

    /// These independent pins come from the central owner, not from profile JSON.
    struct RootPins {
        let compilerSource: String
        let builtHarnessSource: String
        let controllerSource: String
        let runId: String
        let simulatorUDID: String
        let name: String
        let nonce: String
    }

    static func require(_ condition: Bool, _ code: String) throws {
        guard condition else { throw Failure(code: code) }
    }

    static func matches(_ value: String, _ pattern: String) -> Bool {
        value.range(of: pattern, options: .regularExpression) == value.startIndex..<value.endIndex
    }

    static func hash(_ data: Data) -> String {
        SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
    }

    static func load(environment: [String: String], now: Date = Date()) throws -> FreshTriggerFixtureProfile {
        func value(_ key: String) throws -> String {
            guard let found = environment["CHERRI_FRESH_TRIGGER_" + key], !found.isEmpty else {
                throw Failure(code: "FRESH_PROFILE_MISSING_" + key)
            }
            return found
        }
        let path = try value("PROFILE")
        let pin = try value("PROFILE_SHA256")
        try require(path.hasPrefix("/") && URL(fileURLWithPath: path).resolvingSymlinksInPath().path == path,
                    "FRESH_PROFILE_PATH")
        let attributes = try FileManager.default.attributesOfItem(atPath: path)
        try require(attributes[.type] as? FileAttributeType == .typeRegular, "FRESH_PROFILE_REGULAR_FILE")
        let handle = try FileHandle(forReadingFrom: URL(fileURLWithPath: path))
        defer { try? handle.close() }
        let data = try handle.read(upToCount: 65537) ?? Data()
        let pins = try RootPins(
            compilerSource: value("COMPILER_SOURCE"), builtHarnessSource: value("HARNESS_SOURCE"),
            controllerSource: value("CONTROLLER_SOURCE"), runId: value("RUN_ID"),
            simulatorUDID: value("SIMULATOR_UDID"), name: value("NAME"), nonce: value("NONCE"))
        return try decode(data, expectedSHA256: pin, pins: pins, now: now)
    }

    static func decode(_ data: Data, expectedSHA256: String, pins: RootPins,
                       now: Date) throws -> FreshTriggerFixtureProfile {
        try require(!data.isEmpty && data.count <= 65536, "FRESH_PROFILE_BOUND")
        try require(matches(expectedSHA256, "^[a-f0-9]{64}$"), "FRESH_PROFILE_PIN")
        try require(hash(data) == expectedSHA256, "FRESH_PROFILE_HASH")
        guard let object = try JSONSerialization.jsonObject(with: data) as? [String: Any] else {
            throw Failure(code: "FRESH_PROFILE_OBJECT")
        }
        try require(Set(object.keys) == Set(CodingKeys.allCases.map { $0.rawValue }), "FRESH_PROFILE_KEYS")
        // The admission writer emits compact sorted JSON. Requiring its exact
        // encoding rejects duplicate JSON keys without a second JSON parser.
        let canonical = try JSONSerialization.data(withJSONObject: object,
                                                   options: [.sortedKeys, .withoutEscapingSlashes])
        try require(data == canonical, "FRESH_PROFILE_CANONICAL")
        let profile = try JSONDecoder().decode(Self.self, from: data)
        try require(profile.schema == "cherri-fresh-native-trigger-profile/1" &&
                    profile.scope == "IMPORT_IDENTITY_ONLY" && profile.owner == "PRO-02/root",
                    "FRESH_PROFILE_SCOPE")
        try require([profile.compilerSource, profile.builtHarnessSource, profile.controllerSource]
            .allSatisfy { matches($0, "^[a-f0-9]{40}$") }, "FRESH_PROFILE_SOURCE_SYNTAX")
        try require(profile.compilerSource == pins.compilerSource &&
                    profile.builtHarnessSource == pins.builtHarnessSource &&
                    profile.controllerSource == pins.controllerSource, "FRESH_PROFILE_SOURCE")
        try require(![TriggerEntityFixtureProfile.originalLegacy.compilerSource,
                      TriggerEntityFixtureProfile.s2Source].contains(profile.compilerSource),
                    "FRESH_PROFILE_HISTORICAL_SOURCE")
        try require(profile.runId == pins.runId && matches(profile.runId, "^[A-Za-z0-9_-]{1,128}$"),
                    "FRESH_PROFILE_RUN")
        try require(profile.simulatorUDID == pins.simulatorUDID &&
                    UUID(uuidString: profile.simulatorUDID)?.uuidString == profile.simulatorUDID,
                    "FRESH_PROFILE_DEVICE")
        try require(profile.name == pins.name &&
                    matches(profile.name, "^cherri-pro02-[a-z0-9-]{1,114}$") &&
                    profile.name.contains(String(profile.compilerSource.prefix(8))) &&
                    profile.name.contains(profile.nonce), "FRESH_PROFILE_NAME")
        try require(profile.nonce == pins.nonce && matches(profile.nonce, "^[a-f0-9]{32}$") &&
                    ![TriggerEntityFixtureProfile.originalLegacy.nonce,
                      "1960c28d511b40d495a8299716b5fc9a",
                      TriggerEntityFixtureProfile.s2V2Nonce,
                      TriggerEntityFixtureProfile.s2LegacyNonce].contains(profile.nonce),
                    "FRESH_PROFILE_NONCE")
        try require(["legacy", "v2"].contains(profile.dialect), "FRESH_PROFILE_DIALECT")
        try require(["notification-app-entity", "app-open", "app-close"].contains(profile.kind),
                    "FRESH_PROFILE_KIND")
        let targets = ["org.cherrilang.qa.Receiver": "Cherri QA Receiver",
                       "com.davidpovarsky.NotebookHebrew": "Notebook Hebrew"]
        try require(targets[profile.targetBundle] == profile.targetLabel, "FRESH_PROFILE_TARGET")
        try require(profile.kind != "notification-app-entity" ||
                    profile.targetBundle == "org.cherrilang.qa.Receiver", "FRESH_PROFILE_ENTITY_TARGET")
        try require(profile.rowId > 0 && (1...5000).contains(profile.storedActionCount) &&
                    UUID(uuidString: profile.workflowUUID)?.uuidString == profile.workflowUUID,
                    "FRESH_PROFILE_NATIVE_IDENTITY")
        let hashes = [profile.sourceSHA256, profile.unsignedSHA256, profile.signedSHA256,
                      profile.fixtureManifestSHA256, profile.nativeImportBindingSHA256,
                      profile.currentObservationSHA256, profile.requestSHA256]
        try require(hashes.allSatisfy { matches($0, "^[a-f0-9]{64}$") } &&
                    profile.unsignedSHA256 != profile.signedSHA256, "FRESH_PROFILE_ARTIFACTS")
        try require(profile.actionsEqualUnsigned && profile.exactNameUnique && profile.queryOnly &&
                    profile.sourceSQLWrites == 0 && profile.nativeImportStatus == "IMPORTED_BOUND",
                    "FRESH_PROFILE_IMPORT_BINDING")
        try require(!profile.executionAuthorized && !profile.manualShortcutDispatchAllowed &&
                    !profile.automaticTriggerVerified && !profile.formalAcceptanceGranted,
                    "FRESH_PROFILE_CANNOT_GRANT_EXECUTION")
        let fractional = ISO8601DateFormatter()
        fractional.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        let plain = ISO8601DateFormatter()
        guard let observed = fractional.date(from: profile.observedUTC) ??
                plain.date(from: profile.observedUTC) else { throw Failure(code: "FRESH_PROFILE_CLOCK") }
        try require((0...120).contains(now.timeIntervalSince(observed)), "FRESH_PROFILE_STALE")
        return profile
    }

    var automationLabel: String {
        switch kind {
        case "app-open": return "When " + targetLabel + " is opened, " + name
        case "app-close": return "When " + targetLabel + " is closed, " + name
        default: return "When I get a notification from " + targetLabel + ", " + name
        }
    }

    var requiredOffAutomations: [(String, String)] {
        let prefix = "When I get a notification from Cherri QA Receiver, "
        return TriggerEntityFixtureProfile.originalLegacy.requiredOffAutomations.map { ($0.0, $0.1 + $0.0) } +
            [TriggerEntityFixtureProfile.originalLegacy.name, TriggerEntityFixtureProfile.s2V2Name,
             TriggerEntityFixtureProfile.s2LegacyName].map { ($0, prefix + $0) }
    }
}
