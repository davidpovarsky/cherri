import CryptoKit
import Foundation

/// A bundled projection of the shared producer. It contains templates and
/// metadata only; loading it never establishes a provider installation.
struct ActionsProviderCatalog: Sendable {
    struct Action: Decodable, Identifiable, Equatable, Sendable {
        let id: String
        let intentIdentifier: String
        let shortcutActionIdentifier: String?
        let cherriName: String?
        let title: String
        let description: String
        let availability: [String: [String: String]]
        let parameterCount: Int
        let authoringStatus: String
        let canInsert: Bool
        let declarations: [String: String]

        var hasDeclaration: Bool {
            authoringStatus == "DESCRIPTOR_ONLY_CALL" && parameterCount == 0
                && cherriName != nil && Set(declarations.keys) == Set(["legacy", "v2"])
        }

        func available(on osVersion: String) -> Bool {
            guard let current = ActionsProviderInventory.versionParts(osVersion) else { return false }
            var rules = availability["LNPlatformNameWildcard"] ?? [:]
            rules.merge(availability["LNPlatformNameIOS"] ?? [:]) { _, platform in platform }
            guard let introduced = rules["introducedVersion"] else { return false }
            if introduced != "*" {
                guard let version = ActionsProviderInventory.versionParts(introduced),
                      !current.lexicographicallyPrecedes(version) else { return false }
            }
            guard let obsolete = rules["obsoletedVersion"] else { return true }
            guard obsolete != "*", let version = ActionsProviderInventory.versionParts(obsolete)
            else { return false }
            return current.lexicographicallyPrecedes(version)
        }

        var unavailableExplanation: String {
            switch authoringStatus {
            case "NEEDS_NATIVE_DESCRIPTOR_EVIDENCE": return "Native descriptor evidence is not available."
            case "NEEDS_PARAMETER_WIRE_EVIDENCE": return "Parameter encoding is not yet supported."
            default: return "A current iOS inventory and explicit activation are required."
            }
        }
    }

    private struct Envelope: Decodable {
        let schema: String
        let payloadSHA256: String
        let payloadBase64: String
    }

    private struct Payload: Decodable {
        let schema: String
        let bundleIdentifier: String
        let teamIdentifier: String
        let providerVersion: String
        let sourceInputs: [String: String]
        let catalogSchema: String
        let count: Int
        let parameterCount: Int
        let descriptorSourceCount: Int
        let discoveryOnlyCount: Int
        let providerActivationIncluded: Bool
        let nativeRuntimeVerified: Bool
        let actions: [Action]
    }

    static let managedMarker = "// <cherri-actions-provider "
    static let maximumResourceBytes = 2 * 1024 * 1024
    static let bundleIdentifier = "com.sindresorhus.Actions"
    static let teamIdentifier = "YG56YK5RN5"
    static let providerVersion = "4.0.1"
    let payloadSHA256: String
    let actions: [Action]
    let sourceInputs: [String: String]

    static func decode(_ data: Data) throws -> Self {
        guard data.count <= maximumResourceBytes else { throw failure("The Actions resource is too large.") }
        let envelope = try JSONDecoder().decode(Envelope.self, from: data)
        guard envelope.schema == "cherri.actions-app-editor/v1",
              let body = Data(base64Encoded: envelope.payloadBase64),
              digest(body) == envelope.payloadSHA256 else {
            throw failure("The Actions resource failed its integrity check.")
        }
        let payload = try JSONDecoder().decode(Payload.self, from: body)
        let inputs: Set<String> = [
            "tools/actions-app/actions_app.py",
            "tools/actions-app/source/4.0.1/actions-app-intents.json",
            "tools/actions-app/source/4.0.1/actions-app-discovery.json",
            "tools/actions-app/source/4.0.1/actions-app-native-descriptors.json"
        ]
        guard payload.schema == "cherri.actions-app-editor-payload/v1",
              payload.catalogSchema == "cherri.actions-app-catalog/v2",
              payload.bundleIdentifier == bundleIdentifier,
              payload.teamIdentifier == teamIdentifier,
              payload.providerVersion == providerVersion,
              !payload.providerActivationIncluded, !payload.nativeRuntimeVerified,
              Set(payload.sourceInputs.keys) == inputs,
              payload.sourceInputs.values.allSatisfy(isDigest),
              payload.count == payload.actions.count, payload.count > 0, payload.count <= 512,
              Set(payload.actions.map(\.id)).count == payload.count,
              payload.actions.allSatisfy({ !$0.canInsert && $0.parameterCount >= 0 && $0.parameterCount <= 256 }),
              payload.parameterCount == payload.actions.reduce(0, { $0 + $1.parameterCount }),
              payload.discoveryOnlyCount == payload.actions.filter({ $0.authoringStatus == "NEEDS_NATIVE_DESCRIPTOR_EVIDENCE" }).count,
              payload.descriptorSourceCount == payload.count - payload.discoveryOnlyCount
        else { throw failure("The Actions resource inventory is inconsistent.") }

        var names = Set<String>()
        for action in payload.actions {
            guard !action.id.isEmpty, !action.title.isEmpty,
                  ["DESCRIPTOR_ONLY_CALL", "NEEDS_PARAMETER_WIRE_EVIDENCE", "NEEDS_NATIVE_DESCRIPTOR_EVIDENCE"].contains(action.authoringStatus)
            else { throw failure("An Actions metadata row is invalid.") }
            if action.authoringStatus == "NEEDS_NATIVE_DESCRIPTOR_EVIDENCE" {
                guard action.cherriName == nil, action.shortcutActionIdentifier == nil,
                      action.declarations.isEmpty else { throw failure("An unproved action contains a declaration.") }
                continue
            }
            guard let name = action.cherriName, isCallableName(name),
                  names.insert(name).inserted,
                  action.shortcutActionIdentifier == bundleIdentifier + "." + action.intentIdentifier
            else { throw failure("An Actions callable identity is invalid.") }
            if action.authoringStatus == "NEEDS_PARAMETER_WIRE_EVIDENCE" {
                guard action.parameterCount > 0, action.declarations.isEmpty
                else { throw failure("A parameterized action contains an unproved declaration.") }
            } else {
                guard action.parameterCount == 0,
                      action.declarations.isEmpty || action.hasDeclaration,
                      action.declarations.values.allSatisfy({ !$0.contains("\0") && $0.utf8.count <= 16_384 && $0.hasSuffix("\n") })
                else { throw failure("An Actions declaration template is invalid.") }
            }
        }
        return Self(payloadSHA256: envelope.payloadSHA256, actions: payload.actions,
                    sourceInputs: payload.sourceInputs)
    }

    static func load(bundle: Bundle = .main) throws -> Self {
        guard let url = bundle.url(forResource: "actions-provider-catalog", withExtension: "json", subdirectory: "Actions")
        else { throw failure("The bundled Actions metadata is unavailable.") }
        let file = try FileHandle(forReadingFrom: url)
        defer { try? file.close() }
        return try decode(file.read(upToCount: maximumResourceBytes + 1) ?? Data())
    }

    func eligibleActions(inventory: ActionsProviderInventory, now: Date, targetOS: String) throws -> [Action] {
        try inventory.validate(now: now, targetOS: targetOS)
        return actions.filter { $0.hasDeclaration && $0.available(on: inventory.osVersion) }
    }

    func declarationBlock(mode: String, inventory: ActionsProviderInventory, now: Date, targetOS: String) throws -> String {
        guard mode == "v2" || mode == "legacy" else { throw Self.failure("Select an explicit language mode before enabling Actions.") }
        let rows = try eligibleActions(inventory: inventory, now: now, targetOS: targetOS)
        guard !rows.isEmpty else { throw Self.failure("This inventory has no supported Actions declarations for iOS.") }
        return Self.managedMarker + payloadSHA256 + " " + mode + ">\n"
            + rows.compactMap { $0.declarations[mode] }.joined(separator: "\n")
            + "// </cherri-actions-provider>\n\n"
    }

    /// Only the exact leading managed block is reusable. No substring in a
    /// comment, string literal or ordinary user declaration counts as activation.
    func installingDeclarations(in source: String, mode: String, inventory: ActionsProviderInventory,
                                now: Date, targetOS: String, declaredNames: Set<String>) throws -> (source: String, block: String) {
        let block = try declarationBlock(mode: mode, inventory: inventory, now: now, targetOS: targetOS)
        if Self.hasManagedPrefix(source) {
            guard Self.exactPrefix(source, block) else { throw Self.failure("The existing Actions block has changed or belongs to another catalog or mode.") }
            return (source, block)
        }
        let names = Set(try eligibleActions(inventory: inventory, now: now, targetOS: targetOS).compactMap(\.cherriName))
        guard names.isDisjoint(with: declaredNames) else {
            throw Self.failure("An Actions callable name is already declared in this document.")
        }
        return (block + source, block)
    }

    func validatedBlock(source: String, session: ActionsProviderSession, mode: String,
                        now: Date, targetOS: String) throws -> String {
        guard session.enabled, let inventory = session.inventory, let installed = session.managedBlock else {
            throw Self.failure("Enable Actions with a current iOS inventory for this document.")
        }
        let expected = try declarationBlock(mode: mode, inventory: inventory, now: now, targetOS: targetOS)
        guard installed.utf8.elementsEqual(expected.utf8), Self.exactPrefix(source, expected) else {
            throw Self.failure("The visible Actions declarations changed. Restore the exact block before reactivating.")
        }
        return expected
    }

    func buildIssue(source: String, session: ActionsProviderSession, mode: String, now: Date, targetOS: String) -> String? {
        guard session.managedBlock != nil || Self.hasManagedPrefix(source) else { return nil }
        do {
            _ = try validatedBlock(source: source, session: session, mode: mode, now: now, targetOS: targetOS)
            return nil
        } catch { return error.localizedDescription }
    }

    func formattingParts(source: String, session: ActionsProviderSession, mode: String,
                         now: Date, targetOS: String) throws -> (prefix: String, body: String) {
        guard session.managedBlock != nil || Self.hasManagedPrefix(source) else { return ("", source) }
        let block = try validatedBlock(source: source, session: session, mode: mode, now: now, targetOS: targetOS)
        // A formatter may change whitespace inside declarations. Keep the exact
        // visible generated block and format only the authored body after it.
        return (block, String(decoding: source.utf8.dropFirst(block.utf8.count), as: UTF8.self))
    }

    func permitsCompletion(_ name: String, source: String, session: ActionsProviderSession,
                           mode: String, now: Date, targetOS: String) -> Bool {
        guard session.managedBlock != nil || Self.hasManagedPrefix(source),
              let action = actions.first(where: { $0.cherriName == name }) else { return true }
        guard (try? validatedBlock(source: source, session: session, mode: mode, now: now, targetOS: targetOS)) != nil,
              let inventory = session.inventory else { return false }
        return action.hasDeclaration && action.available(on: inventory.osVersion)
    }

    static func hasManagedPrefix(_ source: String) -> Bool { exactPrefix(source, managedMarker) }
    static func exactPrefix(_ source: String, _ prefix: String) -> Bool { source.utf8.starts(with: prefix.utf8) }
    static func digest(_ data: Data) -> String { SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined() }
    static func isDigest(_ value: String) -> Bool {
        value.utf8.count == 64 && value.utf8.allSatisfy { (48...57).contains($0) || (97...102).contains($0) }
    }
    static func isCallableName(_ value: String) -> Bool {
        let prefix = Array("appActions".utf8)
        let bytes = Array(value.utf8)
        guard bytes.starts(with: prefix) else { return false }
        let suffix = bytes.dropFirst(prefix.count)
        func letter(_ byte: UInt8) -> Bool { (65...90).contains(byte) || (97...122).contains(byte) }
        guard let first = suffix.first, letter(first) else { return false }
        return suffix.allSatisfy { letter($0) || (48...57).contains($0) || $0 == 95 }
    }
    static func failure(_ message: String) -> ActionsProviderFailure { ActionsProviderFailure(message: message) }
}

struct ActionsProviderFailure: LocalizedError, Equatable {
    let message: String
    var errorDescription: String? { message }
}

/// One activation transaction: prepare the real document assets, capture that
/// context, and use names returned by that exact unsigned compilation. The
/// injected operations are the production boundaries as well as unit seams;
/// this helper never parses declarations or reads a global action catalog.
@MainActor
enum ActionsProviderActivation {
    struct Prepared {
        let request: CherriEditorBuildRequest
        let source: String
        let block: String
    }

    static func prepare(
        catalog: ActionsProviderCatalog, inventory: ActionsProviderInventory,
        source: String, mode: String, targetOS: String, now: @MainActor () -> Date,
        prepareAssets: @MainActor () async throws -> Void,
        currentRequest: @MainActor () -> CherriEditorBuildRequest,
        isCurrent: @MainActor () -> Bool,
        compile: @MainActor (CherriEditorBuildRequest, Bool) async throws -> CompiledShortcut
    ) async throws -> Prepared {
        @MainActor func requireCurrent() throws {
            try Task.checkCancellation()
            guard isCurrent() else { throw CancellationError() }
        }
        try requireCurrent()
        guard mode == "v2" || mode == "legacy" else {
            throw ActionsProviderCatalog.failure("Select an explicit language mode before enabling Actions.")
        }
        try inventory.validate(now: now(), targetOS: targetOS)
        try await prepareAssets()
        try requireCurrent()
        // Preparation can advance the asset revision. Never compile a context
        // captured before that real observer/cache boundary has completed.
        let request = currentRequest()
        guard request.source.utf8.elementsEqual(source.utf8), request.mode == mode else {
            throw CancellationError()
        }
        let compiled = try await compile(request, false)
        try requireCurrent()
        guard request == currentRequest(), compiled.sourceRequest == request,
              compiled.actualMode == mode else { throw CancellationError() }
        let names = try compiled.validatedCallableNames()
        let installed = try catalog.installingDeclarations(
            in: source, mode: mode, inventory: inventory, now: now(),
            targetOS: targetOS, declaredNames: names
        )
        return Prepared(request: request, source: installed.source, block: installed.block)
    }
}

/// Imported metadata is never presented as a new native installation check.
/// The original physical-device inventory schema supplies its own observation.
struct ActionsProviderInventory: Decodable, Equatable, Sendable {
    let schema: String
    let installed: Bool
    let bundleIdentifier: String
    let version: String
    let teamIdentifier: String
    let platform: String
    let osVersion: String
    let observedAt: String
    let infoPlistSha256: String
    let evidenceKind: String

    static let maximumBytes = 64 * 1024

    static func decode(_ data: Data, now: Date, targetOS: String) throws -> Self {
        guard data.count <= maximumBytes else { throw ActionsProviderCatalog.failure("The provider inventory is too large.") }
        let inventory = try JSONDecoder().decode(Self.self, from: data)
        try inventory.validate(now: now, targetOS: targetOS)
        return inventory
    }

    var observationDate: Date? {
        let formatter = ISO8601DateFormatter()
        formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        if let date = formatter.date(from: observedAt) { return date }
        formatter.formatOptions = [.withInternetDateTime]
        return formatter.date(from: observedAt)
    }

    var expiresAt: Date? { observationDate?.addingTimeInterval(3600) }

    func validate(now: Date, targetOS: String) throws {
        guard schema == "cherri.actions-app-provider/v1", installed,
              bundleIdentifier == ActionsProviderCatalog.bundleIdentifier,
              version == ActionsProviderCatalog.providerVersion,
              teamIdentifier == ActionsProviderCatalog.teamIdentifier,
              platform == "ios", evidenceKind == "physical-device-inventory",
              ActionsProviderCatalog.isDigest(infoPlistSha256) else {
            throw ActionsProviderCatalog.failure("Import an iOS inventory for the reviewed Actions version and identity.")
        }
        guard let actual = Self.versionParts(targetOS), let observed = Self.versionParts(osVersion), actual == observed else {
            throw ActionsProviderCatalog.failure("The inventory OS version does not match this iOS target.")
        }
        guard let timestamp = observationDate else { throw ActionsProviderCatalog.failure("The inventory needs a timestamp with its time zone.") }
        let age = now.timeIntervalSince(timestamp)
        guard age.isFinite, age >= 0, age <= 3600 else {
            throw ActionsProviderCatalog.failure("Refresh the target-device inventory; it is stale or dated in the future.")
        }
    }

    static func versionParts(_ value: String) -> [Int]? {
        guard !value.isEmpty, value.utf8.count <= 64,
              value.utf8.allSatisfy({ (48...57).contains($0) || $0 == 46 }) else { return nil }
        let components = value.split(separator: ".", omittingEmptySubsequences: false)
        guard (1...4).contains(components.count), components.allSatisfy({ !$0.isEmpty }) else { return nil }
        let parts = components.compactMap { Int($0) }
        guard parts.count == components.count else { return nil }
        return parts + Array(repeating: 0, count: 4 - parts.count)
    }
}

struct ActionsProviderSession: Equatable, Sendable {
    private(set) var inventory: ActionsProviderInventory?
    private(set) var enabled = false
    private(set) var generation: UInt64 = 0
    private(set) var managedBlock: String?

    mutating func importInventory(_ value: ActionsProviderInventory) {
        inventory = value
        enabled = false
        generation &+= 1
    }

    mutating func activate(block: String) {
        managedBlock = block
        enabled = true
        generation &+= 1
    }

    mutating func disable() {
        enabled = false
        generation &+= 1
    }

    mutating func rejectInventory() {
        inventory = nil
        enabled = false
        generation &+= 1
    }

    mutating func resetForDocument() {
        inventory = nil
        managedBlock = nil
        enabled = false
        generation &+= 1
    }

    @discardableResult
    mutating func expireIfNeeded(now: Date, targetOS: String) -> Bool {
        guard enabled, let inventory else { return false }
        guard (try? inventory.validate(now: now, targetOS: targetOS)) == nil else { return false }
        disable()
        return true
    }
}

/// Provider insertion is one visible UTF-16 edit. No hidden prefix or selection
/// rewrite is applied to CodeEditorView's native storage.
struct ActionsProviderInsertionRequest {
    let source: String
    let selection: NSRange
    let replacement: NSRange
    let generation: UInt64
    let mode: String

    func applying(actionID: String, currentSource: String, currentSelection: NSRange,
                  currentMode: String, catalog: ActionsProviderCatalog, session: ActionsProviderSession,
                  now: Date, targetOS: String) throws -> String {
        guard generation == session.generation, mode == currentMode,
              source.utf16.elementsEqual(currentSource.utf16), selection == currentSelection else {
            throw ActionsProviderCatalog.failure("The source, caret or Actions session changed. Select the action again.")
        }
        let block = try catalog.validatedBlock(source: source, session: session, mode: mode, now: now, targetOS: targetOS)
        guard let action = catalog.actions.first(where: { $0.id == actionID }), action.hasDeclaration,
              let name = action.cherriName, let inventory = session.inventory,
              action.available(on: inventory.osVersion) else {
            throw ActionsProviderCatalog.failure("This action is not enabled for the current iOS target.")
        }
        let units = Array(source.utf16)
        func valid(_ range: NSRange) -> Bool {
            guard range.location >= 0, range.length >= 0, range.location <= units.count,
                  range.length <= units.count - range.location else { return false }
            for offset in [range.location, range.location + range.length] {
                if offset > 0 && offset < units.count,
                   (0xD800...0xDBFF).contains(units[offset - 1]),
                   (0xDC00...0xDFFF).contains(units[offset]) { return false }
            }
            return true
        }
        guard valid(selection), valid(replacement), replacement.location >= block.utf16.count,
              selection.location >= replacement.location,
              selection.location + selection.length <= replacement.location + replacement.length else {
            throw ActionsProviderCatalog.failure("Choose a valid source position after the Actions declarations.")
        }
        return (source as NSString).replacingCharacters(in: replacement, with: name + "()")
    }
}
