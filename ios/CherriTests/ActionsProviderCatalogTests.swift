import Foundation
import XCTest
@testable import Cherri

/// Inventories below are explicit synthetic controls. They do not establish an
/// Actions installation on any iOS device or grant native execution coverage.
final class ActionsProviderCatalogTests: XCTestCase {
    private let now = Date(timeIntervalSince1970: 1_796_212_800)
    private let targetOS = "27.0"

    private func resourceData() throws -> Data {
        let url = try XCTUnwrap(Bundle.main.url(forResource: "actions-provider-catalog", withExtension: "json", subdirectory: "Actions"))
        return try Data(contentsOf: url)
    }

    private func catalog() throws -> ActionsProviderCatalog { try ActionsProviderCatalog.decode(resourceData()) }

    private func inventoryData(_ changes: [String: Any] = [:]) throws -> Data {
        let formatter = ISO8601DateFormatter()
        var record: [String: Any] = [
            "schema": "cherri.actions-app-provider/v1", "installed": true,
            "bundleIdentifier": "com.sindresorhus.Actions", "version": "4.0.1",
            "teamIdentifier": "YG56YK5RN5", "platform": "ios", "osVersion": targetOS,
            "observedAt": formatter.string(from: now), "infoPlistSha256": String(repeating: "a", count: 64),
            "evidenceKind": "physical-device-inventory"
        ]
        record.merge(changes) { _, changed in changed }
        return try JSONSerialization.data(withJSONObject: record)
    }

    private func inventory(_ changes: [String: Any] = [:]) throws -> ActionsProviderInventory {
        try ActionsProviderInventory.decode(inventoryData(changes), now: now, targetOS: targetOS)
    }

    private func rewrittenResource(_ mutate: (inout [String: Any]) -> Void) throws -> Data {
        var envelope = try XCTUnwrap(JSONSerialization.jsonObject(with: resourceData()) as? [String: Any])
        let body = try XCTUnwrap(Data(base64Encoded: try XCTUnwrap(envelope["payloadBase64"] as? String)))
        var payload = try XCTUnwrap(JSONSerialization.jsonObject(with: body) as? [String: Any])
        mutate(&payload)
        let replacement = try JSONSerialization.data(withJSONObject: payload, options: [.sortedKeys])
        envelope["payloadBase64"] = replacement.base64EncodedString()
        envelope["payloadSHA256"] = ActionsProviderCatalog.digest(replacement)
        return try JSONSerialization.data(withJSONObject: envelope)
    }

    private func active(_ body: String = "text(\"Synthetic editor body\")\n", mode: String = "v2") throws
        -> (ActionsProviderCatalog, ActionsProviderSession, String, String) {
        let catalog = try catalog()
        let inventory = try inventory()
        let installed = try catalog.installingDeclarations(in: body, mode: mode, inventory: inventory,
                                                           now: now, targetOS: targetOS, declaredNames: [])
        var session = ActionsProviderSession()
        session.importInventory(inventory)
        session.activate(block: installed.block)
        return (catalog, session, installed.source, installed.block)
    }

    private func online(_ catalog: ActionsProviderCatalog) throws -> ActionsProviderCatalog.Action {
        try XCTUnwrap(catalog.actions.first { $0.cherriName == "appActionsIsOnline" })
    }

    func testBundledResourcePreservesCompleteDisabledInventory() throws {
        let value = try catalog()
        XCTAssertEqual(value.actions.count, 227)
        XCTAssertEqual(value.actions.reduce(0) { $0 + $1.parameterCount }, 570)
        XCTAssertEqual(value.actions.filter { $0.authoringStatus == "NEEDS_NATIVE_DESCRIPTOR_EVIDENCE" }.count, 122)
        XCTAssertEqual(Set(value.actions.map(\.id)).count, 227)
        XCTAssertTrue(value.actions.allSatisfy { !$0.canInsert })
    }

    func testResourceRetainsExactSharedDataProvenance() throws {
        let inputs = try catalog().sourceInputs
        XCTAssertEqual(inputs.count, 4)
        XCTAssertEqual(inputs["tools/actions-app/source/4.0.1/actions-app-intents.json"], "d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062")
        XCTAssertEqual(inputs["tools/actions-app/source/4.0.1/actions-app-discovery.json"], "c97a98e809d03c26333f4fd48aa0a89ce7882825184a154a76452019a377e3eb")
        XCTAssertEqual(inputs["tools/actions-app/source/4.0.1/actions-app-native-descriptors.json"], "03108b4bd29e548948afc7537a800713cd775b367acc4d4e5b61cccd3ce8f166")
    }

    func testCorruptResourcePayloadCannotLoad() throws {
        var envelope = try XCTUnwrap(JSONSerialization.jsonObject(with: resourceData()) as? [String: Any])
        envelope["payloadBase64"] = Data("{}".utf8).base64EncodedString()
        XCTAssertThrowsError(try ActionsProviderCatalog.decode(JSONSerialization.data(withJSONObject: envelope)))
    }

    func testResourceCannotClaimProviderActivation() throws {
        let data = try rewrittenResource { $0["providerActivationIncluded"] = true }
        XCTAssertThrowsError(try ActionsProviderCatalog.decode(data))
    }

    func testDuplicateResourceIdentityIsRejected() throws {
        let data = try rewrittenResource {
            var rows = $0["actions"] as! [[String: Any]]
            rows[1]["id"] = rows[0]["id"]
            $0["actions"] = rows
        }
        XCTAssertThrowsError(try ActionsProviderCatalog.decode(data))
    }

    func testUnprovedRowCannotCarryDeclarations() throws {
        let data = try rewrittenResource {
            var rows = $0["actions"] as! [[String: Any]]
            let index = rows.firstIndex { $0["authoringStatus"] as? String == "NEEDS_NATIVE_DESCRIPTOR_EVIDENCE" }!
            rows[index]["declarations"] = ["v2": "unproved()\n", "legacy": "unproved()\n"]
            $0["actions"] = rows
        }
        XCTAssertThrowsError(try ActionsProviderCatalog.decode(data))
    }

    func testResourceRejectsCallableIdentityWithTrailingLineBreak() throws {
        let data = try rewrittenResource {
            var rows = $0["actions"] as! [[String: Any]]
            let index = rows.firstIndex { $0["cherriName"] as? String == "appActionsIsOnline" }!
            rows[index]["cherriName"] = "appActionsIsOnline\n"
            $0["actions"] = rows
        }
        XCTAssertThrowsError(try ActionsProviderCatalog.decode(data))
    }

    func testImportRequiresSeparateExplicitActivation() throws {
        var session = ActionsProviderSession()
        session.importInventory(try inventory())
        XCTAssertNotNil(session.inventory)
        XCTAssertFalse(session.enabled)
        XCTAssertNil(session.managedBlock)
    }

    func testMacInventoryCannotActivateIOS() throws {
        XCTAssertThrowsError(try inventory(["evidenceKind": "macos-codesign-info-plist"]))
        XCTAssertThrowsError(try inventory(["platform": "macos"]))
    }

    func testInventoryRejectsWrongProviderIdentityAndVersion() throws {
        let replacements: [[String: Any]] = [
            ["schema": "unknown"], ["installed": false], ["bundleIdentifier": "example.other"],
            ["teamIdentifier": "OTHER"], ["version": "4.0.2"], ["evidenceKind": "metadata-only"]
        ]
        for replacement in replacements { XCTAssertThrowsError(try inventory(replacement)) }
    }

    func testInventoryBooleanCannotBeReplacedByNumber() throws {
        XCTAssertThrowsError(try inventory(["installed": 1]))
    }

    func testInventoryRejectsStaleFutureAndZonelessObservations() throws {
        let formatter = ISO8601DateFormatter()
        XCTAssertThrowsError(try inventory(["observedAt": formatter.string(from: now.addingTimeInterval(-3601))]))
        XCTAssertThrowsError(try inventory(["observedAt": formatter.string(from: now.addingTimeInterval(1))]))
        XCTAssertThrowsError(try inventory(["observedAt": "2026-12-02T12:00:00"]))
    }

    func testTargetOSUsesExactNumericVersionEquivalence() throws {
        XCTAssertNoThrow(try inventory(["osVersion": "27.0.0.0"]))
        XCTAssertThrowsError(try inventory(["osVersion": "27.0.1"]))
        XCTAssertThrowsError(try inventory(["osVersion": "27beta"]))
        XCTAssertThrowsError(try inventory(["osVersion": "27.0.0.0.0"]))
        XCTAssertThrowsError(try inventory(["osVersion": "27.0\n"]))
    }

    func testInventoryRejectsBadDigestAndOversizedInput() throws {
        XCTAssertThrowsError(try inventory(["infoPlistSha256": "unknown"]))
        XCTAssertThrowsError(try ActionsProviderInventory.decode(Data(repeating: 32, count: 65_537), now: now, targetOS: targetOS))
    }

    func testInventoryRejectsDigestWithTrailingLineBreak() throws {
        for suffix in ["\n", "\r\n", " "] {
            XCTAssertThrowsError(try inventory(["infoPlistSha256": String(repeating: "a", count: 64) + suffix]))
        }
    }

    func testIOSAvailabilityHonorsPlatformOverride() throws {
        let value = try catalog()
        XCTAssertTrue(try online(value).available(on: targetOS))
        XCTAssertFalse(try XCTUnwrap(value.actions.first { $0.cherriName == "appActionsGetDefaultPrinter" }).available(on: targetOS))
        XCTAssertTrue(try XCTUnwrap(value.actions.first { $0.cherriName == "appActionsIsConnectedToVPN" }).available(on: targetOS))
    }

    func testParameterizedAndUnknownActionsStayNoninsertable() throws {
        let value = try catalog()
        for row in value.actions where row.authoringStatus != "DESCRIPTOR_ONLY_CALL" {
            XCTAssertFalse(row.hasDeclaration)
            XCTAssertTrue(row.declarations.isEmpty)
        }
        XCTAssertTrue(try online(value).hasDeclaration)
    }

    func testOptionalInstallationFlagIsNotInvented() throws {
        let row = try online(catalog())
        for declaration in row.declarations.values {
            XCTAssertFalse(declaration.contains("ActionRequiresAppInstallation"))
            XCTAssertTrue(declaration.contains("IsOnlineIntent"))
        }
    }

    func testBothDialectTemplatesUseObservedDescriptor() throws {
        let row = try online(catalog())
        XCTAssertTrue(try XCTUnwrap(row.declarations["v2"]).contains("dictionary ?__actionsAppDescriptor: 'AppIntentDescriptor'"))
        XCTAssertTrue(try XCTUnwrap(row.declarations["legacy"]).contains("appActionsIsOnline(): variable"))
        for declaration in row.declarations.values {
            XCTAssertTrue(declaration.contains("com.sindresorhus.Actions.IsOnlineIntent"))
            XCTAssertTrue(declaration.contains("YG56YK5RN5"))
        }
    }

    func testActivationPreservesOriginalVisibleUnicodeSource() throws {
        let body = "// שלום 😀 e\u{301}\ntext(\"Original source\")\n"
        let (catalog, session, source, block) = try active(body)
        XCTAssertTrue(source.utf8.starts(with: block.utf8))
        XCTAssertEqual(Array(source.utf8.dropFirst(block.utf8.count)), Array(body.utf8))
        let formatting = try catalog.formattingParts(source: source, session: session, mode: "v2", now: now, targetOS: targetOS)
        XCTAssertEqual(Array(formatting.prefix.utf8), Array(block.utf8))
        XCTAssertEqual(Array(formatting.body.utf8), Array(body.utf8))
    }

    func testExactLeadingBlockIsReusedWithoutDuplication() throws {
        let (catalog, session, source, block) = try active()
        let again = try catalog.installingDeclarations(in: source, mode: "v2", inventory: XCTUnwrap(session.inventory),
                                                      now: now, targetOS: targetOS, declaredNames: ["appActionsIsOnline"])
        XCTAssertEqual(Array(source.utf8), Array(again.source.utf8))
        XCTAssertEqual(block, again.block)
    }

    func testEditedAndWrongModeManagedBlocksAreRejected() throws {
        let (catalog, session, source, _) = try active()
        let inventory = try XCTUnwrap(session.inventory)
        XCTAssertThrowsError(try catalog.installingDeclarations(in: source.replacingOccurrences(of: "IsOnlineIntent", with: "ChangedIntent"), mode: "v2", inventory: inventory, now: now, targetOS: targetOS, declaredNames: []))
        XCTAssertThrowsError(try catalog.installingDeclarations(in: source, mode: "legacy", inventory: inventory, now: now, targetOS: targetOS, declaredNames: []))
    }

    func testMarkerTextInsideStringOrCommentIsNotActivation() throws {
        for source in ["text(\"// <cherri-actions-provider example>\")\n", "// Example: // <cherri-actions-provider example>\n"] {
            XCTAssertFalse(ActionsProviderCatalog.hasManagedPrefix(source))
            let (_, _, installed, block) = try active(source)
            XCTAssertEqual(Array(installed.utf8.dropFirst(block.utf8.count)), Array(source.utf8))
        }
    }

    func testCallableCollisionRefusesDeclarationInsertion() throws {
        XCTAssertThrowsError(try catalog().installingDeclarations(in: "text(\"kept\")\n", mode: "v2", inventory: inventory(),
                                                                 now: now, targetOS: targetOS, declaredNames: ["appActionsIsOnline"]))
    }

    func testAutomaticModeDoesNotGuessDeclarationDialect() throws {
        XCTAssertThrowsError(try catalog().declarationBlock(mode: "auto", inventory: inventory(), now: now, targetOS: targetOS))
    }

    func testInsertionUsesVisibleUTF16SourceAfterNonBMPText() throws {
        let body = "// 😀\nappActionsIsO"
        let (catalog, session, source, block) = try active(body)
        let prefix = "appActionsIsO"
        let caret = NSRange(location: source.utf16.count, length: 0)
        let range = NSRange(location: caret.location - prefix.utf16.count, length: prefix.utf16.count)
        let request = ActionsProviderInsertionRequest(source: source, selection: caret, replacement: range,
                                                     generation: session.generation, mode: "v2")
        let edited = try request.applying(actionID: online(catalog).id, currentSource: source, currentSelection: caret,
                                         currentMode: "v2", catalog: catalog, session: session, now: now, targetOS: targetOS)
        XCTAssertEqual(Array(edited.utf8), Array((block + "// 😀\nappActionsIsOnline()").utf8))
    }

    func testInsertionRejectsStaleSourceCaretSessionAndMode() throws {
        let (catalog, session, source, _) = try active()
        let caret = NSRange(location: source.utf16.count, length: 0)
        let request = ActionsProviderInsertionRequest(source: source, selection: caret, replacement: caret,
                                                     generation: session.generation, mode: "v2")
        let id = try online(catalog).id
        XCTAssertThrowsError(try request.applying(actionID: id, currentSource: source + " ", currentSelection: caret, currentMode: "v2", catalog: catalog, session: session, now: now, targetOS: targetOS))
        XCTAssertThrowsError(try request.applying(actionID: id, currentSource: source, currentSelection: NSRange(location: caret.location - 1, length: 0), currentMode: "v2", catalog: catalog, session: session, now: now, targetOS: targetOS))
        XCTAssertThrowsError(try request.applying(actionID: id, currentSource: source, currentSelection: caret, currentMode: "legacy", catalog: catalog, session: session, now: now, targetOS: targetOS))
        var disabled = session
        disabled.disable()
        XCTAssertThrowsError(try request.applying(actionID: id, currentSource: source, currentSelection: caret, currentMode: "v2", catalog: catalog, session: disabled, now: now, targetOS: targetOS))
    }

    func testInsertionRejectsDeclarationRangeAndSplitSurrogate() throws {
        let (catalog, session, source, block) = try active("😀\n")
        for offset in [0, block.utf16.count + 1] {
            let caret = NSRange(location: offset, length: 0)
            let request = ActionsProviderInsertionRequest(source: source, selection: caret, replacement: caret,
                                                         generation: session.generation, mode: "v2")
            XCTAssertThrowsError(try request.applying(actionID: online(catalog).id, currentSource: source, currentSelection: caret,
                                                     currentMode: "v2", catalog: catalog, session: session, now: now, targetOS: targetOS))
        }
    }

    func testExpiryStopsCompletionAndBuildWithoutChangingSource() throws {
        let (catalog, initial, source, _) = try active()
        var session = initial
        let stale = now.addingTimeInterval(3600.01)
        XCTAssertTrue(catalog.permitsCompletion("appActionsIsOnline", source: source, session: session, mode: "v2", now: now, targetOS: targetOS))
        XCTAssertFalse(catalog.permitsCompletion("appActionsIsOnline", source: source, session: session, mode: "v2", now: stale, targetOS: targetOS))
        XCTAssertNotNil(catalog.buildIssue(source: source, session: session, mode: "v2", now: stale, targetOS: targetOS))
        XCTAssertTrue(session.expireIfNeeded(now: stale, targetOS: targetOS))
        XCTAssertFalse(session.enabled)
        XCTAssertGreaterThan(session.generation, initial.generation)
        XCTAssertEqual(session.managedBlock, initial.managedBlock)
    }

    func testReplacementInventoryInvalidatesCapturedInsertion() throws {
        let (catalog, original, source, _) = try active()
        let caret = NSRange(location: source.utf16.count, length: 0)
        let request = ActionsProviderInsertionRequest(source: source, selection: caret, replacement: caret,
                                                     generation: original.generation, mode: "v2")
        var session = original
        session.importInventory(try inventory())
        XCTAssertFalse(session.enabled)
        XCTAssertThrowsError(try request.applying(actionID: online(catalog).id, currentSource: source, currentSelection: caret,
                                                 currentMode: "v2", catalog: catalog, session: session, now: now, targetOS: targetOS))
        session.rejectInventory()
        XCTAssertNil(session.inventory)
        XCTAssertFalse(session.enabled)
        XCTAssertEqual(session.managedBlock, original.managedBlock)
    }

    func testOrdinaryUserExternalSyntaxKeepsExistingCompilerBehavior() throws {
        let catalog = try catalog()
        let source = "// User-authored external code has no managed provider block.\nappActionsIsOnline()\n"
        XCTAssertNil(catalog.buildIssue(source: source, session: ActionsProviderSession(), mode: "v2", now: now, targetOS: targetOS))
        XCTAssertTrue(catalog.permitsCompletion("appActionsIsOnline", source: source, session: ActionsProviderSession(), mode: "v2", now: now, targetOS: targetOS))
    }

    func testDocumentResetDropsActivationAndInvalidatesGeneration() throws {
        let (_, original, _, _) = try active()
        var session = original
        session.resetForDocument()
        XCTAssertFalse(session.enabled)
        XCTAssertNil(session.inventory)
        XCTAssertNil(session.managedBlock)
        XCTAssertGreaterThan(session.generation, original.generation)
    }

    func testChangedManagedBlockBlocksBuildAndProviderCompletion() throws {
        let (catalog, session, source, _) = try active()
        let changed = source.replacingOccurrences(of: "IsOnlineIntent", with: "ChangedIntent")
        XCTAssertNotNil(catalog.buildIssue(source: changed, session: session, mode: "v2", now: now, targetOS: targetOS))
        XCTAssertFalse(catalog.permitsCompletion("appActionsIsOnline", source: changed, session: session, mode: "v2", now: now, targetOS: targetOS))
        XCTAssertTrue(catalog.permitsCompletion("text", source: changed, session: session, mode: "v2", now: now, targetOS: targetOS))
    }

    // These compiler responses are explicit unit fixtures. Real frontend and
    // project-import coverage is supplied separately by the Go contract tests.
    private func symbolFixture(for request: CherriEditorBuildRequest,
                               changes: [String: Any] = [:]) throws -> CherriDocumentCallableSymbols {
        var wire: [String: Any] = [
            "schema": "cherri.document-callables/v1",
            "sourceSha256": ActionsProviderCatalog.digest(Data(request.source.utf8)),
            "mode": request.mode,
            "callableNames": ["show", "text"]
        ]
        wire.merge(changes) { _, replacement in replacement }
        return try JSONDecoder().decode(CherriDocumentCallableSymbols.self,
                                        from: JSONSerialization.data(withJSONObject: wire))
    }

    private func compileFixture(_ request: CherriEditorBuildRequest,
                                symbols: CherriDocumentCallableSymbols?) -> CompiledShortcut {
        CompiledShortcut(name: request.name, actualMode: request.mode, plist: Data(),
                         signedShortcut: nil, sourceRequest: request, previewSourceMap: nil,
                         sourceSymbols: symbols)
    }

    func testCompilerSymbolsBindBothModesAndExactUTF8Source() throws {
        for mode in ["v2", "legacy"] {
            let request = CherriEditorBuildRequest(source: "// שלום 😀 e\u{301}\n", mode: mode, name: "Unit fixture")
            let symbols = try symbolFixture(for: request)
            XCTAssertEqual(try symbols.validatedNames(for: request, actualMode: mode), Set(["show", "text"]))
            let canonicallyEquivalent = CherriEditorBuildRequest(source: "// שלום 😀 é\n", mode: mode, name: request.name)
            XCTAssertThrowsError(try symbols.validatedNames(for: canonicallyEquivalent, actualMode: mode))
        }
    }

    func testCompilerSymbolsRejectWrongSchemaAndSourceHash() throws {
        let request = CherriEditorBuildRequest(source: "show(\"kept\")\n", mode: "v2", name: "Unit fixture")
        for changes in [["schema": "cherri.document-callables/v2"],
                        ["sourceSha256": String(repeating: "0", count: 64)],
                        ["sourceSha256": ActionsProviderCatalog.digest(Data(request.source.utf8)) + "\n"]] {
            XCTAssertThrowsError(try symbolFixture(for: request, changes: changes).validatedNames(for: request, actualMode: "v2"))
        }
    }

    func testCompilerSymbolsRejectWrongRequestedAndActualModes() throws {
        let request = CherriEditorBuildRequest(source: "show(\"kept\")\n", mode: "legacy", name: "Unit fixture")
        XCTAssertThrowsError(try symbolFixture(for: request, changes: ["mode": "v2"]).validatedNames(for: request, actualMode: "legacy"))
        XCTAssertThrowsError(try symbolFixture(for: request).validatedNames(for: request, actualMode: "v2"))
        XCTAssertThrowsError(try symbolFixture(for: request, changes: ["mode": "auto"]).validatedNames(for: request, actualMode: "auto"))
    }

    func testCompilerSymbolsRejectDuplicateAndUnsortedNames() throws {
        let request = CherriEditorBuildRequest(source: "show(\"kept\")\n", mode: "v2", name: "Unit fixture")
        for names in [["show", "show"], ["text", "show"], [""], ["bad\0name"]] {
            XCTAssertThrowsError(try symbolFixture(for: request, changes: ["callableNames": names]).validatedNames(for: request, actualMode: "v2"))
        }
    }

    func testMissingCompilerSymbolsCannotAuthorizeProviderActivation() throws {
        let request = CherriEditorBuildRequest(source: "show(\"kept\")\n", mode: "legacy", name: "Unit fixture")
        // Ordinary compilation remains representable with an older response;
        // provider activation explicitly requires the new same-source metadata.
        let ordinary = CompiledShortcut(name: request.name, actualMode: "legacy", plist: Data(),
                                        signedShortcut: nil, sourceRequest: request, previewSourceMap: nil)
        XCTAssertNil(ordinary.sourceSymbols)
        XCTAssertThrowsError(try ordinary.validatedCallableNames())
    }

    @MainActor
    func testActivationUsesPreparedDocumentContextAndUnsignedCompileForBothModes() async throws {
        for mode in ["v2", "legacy"] {
            let body = mode == "legacy" ? "const kept = \"Legacy fixture\"\nshow(kept)\n" : "let kept = \"V2 fixture\"\nshow(kept)\n"
            let documentID = UUID()
            var revision: UInt64 = 4
            var prepareCount = 0
            var compileCount = 0
            @MainActor func request() -> CherriEditorBuildRequest {
                CherriEditorBuildRequest(source: body, mode: mode, name: "Project entry", document:
                    CherriDocumentCompileContext(uri: "file:///synthetic/entry.cherri", documentID: documentID,
                                                 revision: 8, assetRevision: revision))
            }
            let prepared = try await ActionsProviderActivation.prepare(
                catalog: catalog(), inventory: inventory(), source: body, mode: mode,
                targetOS: targetOS, now: { self.now },
                prepareAssets: { prepareCount += 1; revision = 5 }, currentRequest: { request() },
                isCurrent: { true }, compile: { actual, signed in
                    compileCount += 1
                    XCTAssertFalse(signed)
                    XCTAssertEqual(actual, request())
                    XCTAssertEqual(actual.document?.assetRevision, 5)
                    XCTAssertEqual(actual.document?.uri, "file:///synthetic/entry.cherri")
                    return self.compileFixture(actual, symbols: try self.symbolFixture(for: actual))
                }
            )
            XCTAssertEqual(prepareCount, 1)
            XCTAssertEqual(compileCount, 1)
            XCTAssertEqual(prepared.request, request())
            XCTAssertEqual(Array(prepared.source.utf8.dropFirst(prepared.block.utf8.count)), Array(body.utf8))
            XCTAssertTrue(prepared.block.contains(" " + mode + ">\n"))
        }
    }

    @MainActor
    func testActivationStaleAfterAssetPreparationNeverCompiles() async throws {
        let body = "show(\"unchanged\")\n"
        let request = CherriEditorBuildRequest(source: body, mode: "v2", name: "Unit fixture")
        var isCurrent = true
        var compileCount = 0
        do {
            _ = try await ActionsProviderActivation.prepare(
                catalog: catalog(), inventory: inventory(), source: body, mode: "v2",
                targetOS: targetOS, now: { self.now }, prepareAssets: { isCurrent = false },
                currentRequest: { request }, isCurrent: { isCurrent }, compile: { actual, _ in
                    compileCount += 1
                    return self.compileFixture(actual, symbols: try self.symbolFixture(for: actual))
                })
            XCTFail("A stale editor transaction must not insert declarations.")
        } catch is CancellationError { }
        XCTAssertEqual(compileCount, 0)
        XCTAssertEqual(body, "show(\"unchanged\")\n")
    }

    @MainActor
    func testActivationRejectsAssetRevisionChangedDuringCompile() async throws {
        let body = "show(\"unchanged\")\n"
        let documentID = UUID()
        var revision: UInt64 = 1
        @MainActor func request() -> CherriEditorBuildRequest {
            CherriEditorBuildRequest(source: body, mode: "v2", name: "Unit fixture", document:
                CherriDocumentCompileContext(uri: "file:///synthetic/entry.cherri", documentID: documentID,
                                             revision: 1, assetRevision: revision))
        }
        var compileCount = 0
        do {
            _ = try await ActionsProviderActivation.prepare(
                catalog: catalog(), inventory: inventory(), source: body, mode: "v2",
                targetOS: targetOS, now: { self.now }, prepareAssets: {},
                currentRequest: { request() }, isCurrent: { true }, compile: { actual, _ in
                    compileCount += 1
                    revision = 2
                    return self.compileFixture(actual, symbols: try self.symbolFixture(for: actual))
                })
            XCTFail("A stale asset context must not authorize insertion.")
        } catch is CancellationError { }
        XCTAssertEqual(compileCount, 1)
    }

    @MainActor
    func testActivationRejectsSessionReplacementDuringCompile() async throws {
        let body = "show(\"unchanged\")\n"
        let request = CherriEditorBuildRequest(source: body, mode: "legacy", name: "Unit fixture")
        var generation: UInt64 = 1
        let captured = generation
        do {
            _ = try await ActionsProviderActivation.prepare(
                catalog: catalog(), inventory: inventory(), source: body, mode: "legacy",
                targetOS: targetOS, now: { self.now }, prepareAssets: {},
                currentRequest: { request }, isCurrent: { generation == captured }, compile: { actual, _ in
                    generation += 1
                    return self.compileFixture(actual, symbols: try self.symbolFixture(for: actual))
                })
            XCTFail("Replacing an inventory invalidates an in-flight activation.")
        } catch is CancellationError { }
    }

    @MainActor
    func testActivationRejectsCompilerResponseFromAnotherDocument() async throws {
        let body = "show(\"unchanged\")\n"
        let request = CherriEditorBuildRequest(source: body, mode: "v2", name: "Unit fixture", document:
            CherriDocumentCompileContext(uri: "file:///synthetic/one.cherri", documentID: UUID(), revision: 1, assetRevision: 1))
        let other = CherriEditorBuildRequest(source: body, mode: "v2", name: request.name, document:
            CherriDocumentCompileContext(uri: "file:///synthetic/two.cherri", documentID: UUID(), revision: 1, assetRevision: 1))
        do {
            _ = try await ActionsProviderActivation.prepare(
                catalog: catalog(), inventory: inventory(), source: body, mode: "v2",
                targetOS: targetOS, now: { self.now }, prepareAssets: {},
                currentRequest: { request }, isCurrent: { true }, compile: { _, _ in
                    self.compileFixture(other, symbols: try self.symbolFixture(for: other))
                })
            XCTFail("Equal source text does not grant another document's context.")
        } catch is CancellationError { }
    }

    @MainActor
    func testActivationUsesSameCompileNamesForCollisionRejection() async throws {
        let body = "// Synthetic callable inventory control\n"
        let request = CherriEditorBuildRequest(source: body, mode: "legacy", name: "Unit fixture")
        do {
            _ = try await ActionsProviderActivation.prepare(
                catalog: catalog(), inventory: inventory(), source: body, mode: "legacy",
                targetOS: targetOS, now: { self.now }, prepareAssets: {},
                currentRequest: { request }, isCurrent: { true }, compile: { actual, _ in
                    self.compileFixture(actual, symbols: try self.symbolFixture(for: actual,
                        changes: ["callableNames": ["appActionsIsOnline", "show"]]))
                })
            XCTFail("A real frontend's existing callable must prevent collision.")
        } catch let failure as ActionsProviderFailure {
            XCTAssertTrue(failure.message.contains("already declared"))
        }
    }

    @MainActor
    func testActivationRejectsMissingSymbolsFromSuccessfulCompile() async throws {
        let body = "show(\"unchanged\")\n"
        let request = CherriEditorBuildRequest(source: body, mode: "v2", name: "Unit fixture")
        do {
            _ = try await ActionsProviderActivation.prepare(
                catalog: catalog(), inventory: inventory(), source: body, mode: "v2",
                targetOS: targetOS, now: { self.now }, prepareAssets: {},
                currentRequest: { request }, isCurrent: { true }, compile: { actual, _ in
                    self.compileFixture(actual, symbols: nil)
                })
            XCTFail("A successful plist alone cannot prove callable-name absence.")
        } catch let failure as CompilationDiagnostic {
            XCTAssertTrue(failure.message.contains("did not return source-bound"))
        }
    }

    @MainActor
    func testActivationRejectsInventoryThatExpiresDuringCompile() async throws {
        let body = "show(\"unchanged\")\n"
        let request = CherriEditorBuildRequest(source: body, mode: "v2", name: "Unit fixture")
        var clock = now
        do {
            _ = try await ActionsProviderActivation.prepare(
                catalog: catalog(), inventory: inventory(), source: body, mode: "v2",
                targetOS: targetOS, now: { clock }, prepareAssets: {},
                currentRequest: { request }, isCurrent: { true }, compile: { actual, _ in
                    clock = clock.addingTimeInterval(3600.01)
                    return self.compileFixture(actual, symbols: try self.symbolFixture(for: actual))
                })
            XCTFail("Expired installation evidence cannot authorize insertion.")
        } catch is ActionsProviderFailure { }
    }

    func testLegacyFormattingRefusesWithoutChangingSource() async throws {
        let body = "#define name Legacy\nconst title = \"kept 😀\"\nshow(title)\n"
        let originalBytes = Array(body.utf8)
        do {
            _ = try await CherriCompiler.format(source: body, mode: "legacy")
            XCTFail("The V2 formatter must not reinterpret Legacy source.")
        } catch let failure as CompilationDiagnostic {
            XCTAssertTrue(failure.message.contains("Legacy document is unchanged"))
        }
        XCTAssertEqual(Array(body.utf8), originalBytes)
    }

    func testAutomaticFormattingDoesNotGuessDialect() async throws {
        do {
            _ = try await CherriCompiler.format(source: "show(\"kept\")\n", mode: "auto")
            XCTFail("Automatic mode is not a formatting dialect.")
        } catch let failure as CompilationDiagnostic {
            XCTAssertTrue(failure.message.contains("Automatic mode"))
        }
    }
}
