import CryptoKit
import Foundation
import XCTest
@testable import Cherri

/// Release integration checks run inside the actual Cherri test host.
/// Every catalog, compile, decompile and source edit uses the shipped Swift/C
/// bridge. These checks do not claim signing or Apple Shortcuts execution.
final class CherriReleaseCoreIntegrationTests: XCTestCase {
    // Canonical CLI source c48862524e65682d56b70dbe52d0a8431751ddf3.
    // Export SHA256 1d7488e4ae9ec9ad83ad72adde3372e6387579bb079697583575ca6718d295d9.
    // The fingerprint
    // joins UTF-8-sorted names, a NUL, the optional Apple identifier and a LF.
    // Update only from a retained canonical CLI export when catalog source changes.
    private let catalogCount = 722
    private let catalogIdentitySHA256 = "f080da6539ca479895266cbe346bc69d2361ca98bec0c5cff569494a89fca0c9"

    func testLinkedCoreMatchesCanonicalReleaseCatalog() async throws {
        let actions = try await CherriCompiler.actionCatalog()
        XCTAssertEqual(actions.count, catalogCount)
        XCTAssertEqual(Set(actions.map(\.name)).count, catalogCount)
        // The accepted Notes descriptor deliberately has no display name.
        let notes = try XCTUnwrap(actions.first { $0.name == "makeNote" }?.appIntent)
        XCTAssertNil(notes.name)
        XCTAssertEqual(notes.bundleIdentifier, "com.apple.mobilenotes")
        XCTAssertEqual(notes.appIntentIdentifier, "CreateNoteLinkAction")
        let rows = actions.sorted { $0.name.utf8.lexicographicallyPrecedes($1.name.utf8) }
        var identity = Data()
        for action in rows {
            XCTAssertFalse(action.name.utf8.contains(0))
            XCTAssertFalse((action.shortcutIdentifier ?? "").utf8.contains(10))
            identity.append(contentsOf: action.name.utf8)
            identity.append(0)
            identity.append(contentsOf: (action.shortcutIdentifier ?? "").utf8)
            identity.append(10)
        }
        let digest = SHA256.hash(data: identity).map { String(format: "%02x", $0) }.joined()
        XCTAssertEqual(digest, catalogIdentitySHA256,
                       "The linked compiler must expose the complete current canonical catalog")
        print("[CHERRI_RELEASE_CORE] catalog=\(actions.count) identity=\(digest)")
    }

    func testCompileTimeMetadataSurvivesLiveCatalogBridge() async throws {
        let actions = try await CherriCompiler.actionCatalog()
        let notes = try XCTUnwrap(actions.first { $0.name == "filterNotesNative" })
        let filter = try XCTUnwrap(notes.parameters?.first { $0.name == "filter" })
        XCTAssertEqual(filter.key, "WFContentItemFilter")
        XCTAssertEqual(filter.type, "variable")
        XCTAssertEqual(filter.optional, true)
        XCTAssertTrue(filter.compileTimeMetadata,
                      "The real C export must preserve the canonical compile-time metadata flag")
        let sort = try XCTUnwrap(notes.parameters?.first { $0.name == "sortBy" })
        XCTAssertFalse(sort.compileTimeMetadata)
        let wait = try XCTUnwrap(actions.first { $0.name == "wait" })
        let seconds = try XCTUnwrap(wait.parameters?.first { $0.name == "seconds" })
        XCTAssertEqual(seconds.key, "WFDelayTime")
        XCTAssertFalse(seconds.compileTimeMetadata)
        print("[CHERRI_RELEASE_CORE] compile-time-metadata=PASS filterNotesNative.filter=true wait.seconds=false")
    }

    func testLegacyAndV2CompileEditExportAndLosslessImportUseLiveBridge() async throws {
        let directory = FileManager.default.temporaryDirectory
            .appendingPathComponent("CherriRelease-" + UUID().uuidString, isDirectory: true)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: directory) }

        let source = "// Cherri release bridge שלום 🍒\nwait(2)\n"
        let expectedSource = "// Cherri release bridge שלום 🍒\nwait(5)\n"
        for mode in ["legacy", "v2"] {
            let original = try await CherriCompiler.compile(
                source: source, name: "Release Bridge", mode: mode)
            XCTAssertEqual(original.actualMode, mode)
            XCTAssertNil(original.signedShortcut)
            let map = try XCTUnwrap(original.previewSourceMap, mode)
            let entry = try XCTUnwrap(map.entries.first {
                $0.actionIdentifier == "is.workflow.actions.delay"
            }, mode)
            let edit = try await CherriCompiler.editPreviewSource(
                compiled: original, actionIndex: entry.actionIndex,
                parameterKey: "WFDelayTime", newExpression: "5")
            XCTAssertTrue(edit.ok, edit.error ?? mode)
            let editedSource = try XCTUnwrap(edit.source, mode)
            XCTAssertTrue(editedSource.utf8.elementsEqual(expectedSource.utf8), mode)
            let rebuilt = try await CherriCompiler.compile(
                request: original.sourceRequest.replacingSource(editedSource))
            let before = try NativeShortcutAction.decode(original.plist)
            let after = try NativeShortcutAction.decode(rebuilt.plist)
            XCTAssertEqual(before.map(\.identifier), after.map(\.identifier), mode)
            let editedWait = try XCTUnwrap(after.first { $0.id == entry.actionIndex })
            XCTAssertEqual((editedWait.parameters["WFDelayTime"] as? NSNumber)?.intValue, 5)
            let expected = try dictionary(rebuilt.plist)

            for (label, format) in [("xml", PropertyListSerialization.PropertyListFormat.xml),
                                    ("binary", PropertyListSerialization.PropertyListFormat.binary)] {
                let exported = try PropertyListSerialization.data(
                    fromPropertyList: expected, format: format, options: 0)
                let url = directory.appendingPathComponent("\(mode)-\(label).shortcut")
                try exported.write(to: url, options: .atomic)
                let imported = try Data(contentsOf: url)
                XCTAssertEqual(imported, exported)
                let decoded = try await CherriCompiler.decompile(
                    plist: imported, name: "Release Bridge")
                XCTAssertFalse(decoded.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                let roundTrip = try await CherriCompiler.compile(
                    source: decoded, name: "Release Bridge", mode: "legacy")
                XCTAssertTrue(NSDictionary(dictionary: try dictionary(roundTrip.plist)).isEqual(to: expected),
                              "\(mode)/\(label) must preserve the complete exported workflow")
                print("[CHERRI_RELEASE_CORE] mode=\(mode) format=\(label) edit-export-import=PASS")
            }
        }
    }

    func testRejectedCompileDoesNotPoisonTheNextRealCompile() async throws {
        for mode in ["legacy", "v2"] {
            do {
                _ = try await CherriCompiler.compile(
                    source: "unknownCherriReleaseAction()\n", name: "Release Invalid", mode: mode)
                XCTFail("Unknown action must not produce an accepted shortcut in \(mode)")
            } catch let diagnostic as CompilationDiagnostic {
                XCTAssertFalse(diagnostic.message.isEmpty)
            }
            let recovered = try await CherriCompiler.compile(
                source: "wait(3)\n", name: "Release Recovery", mode: mode)
            let actions = try NativeShortcutAction.decode(recovered.plist)
            let wait = try XCTUnwrap(actions.first { $0.identifier == "is.workflow.actions.delay" })
            XCTAssertEqual((wait.parameters["WFDelayTime"] as? NSNumber)?.intValue, 3)
            XCTAssertEqual(recovered.actualMode, mode)
        }
    }

    func testNewJournalActionsCompileAndRoundTripThroughLinkedCore() async throws {
        // These are the original Journal factory's required literal fields;
        // no media, entity, picker value or native execution is synthesized.
        let fixtures = [
            ("createJournalEntry", "CreateEntryIntent", "message"),
            ("searchJournalEntries", "SearchEntriesIntent", "criteria")
        ]
        for mode in ["legacy", "v2"] {
            for (name, intent, key) in fixtures {
                let compiled = try await CherriCompiler.compile(
                    source: "\(name)(\"Journal fixture\")\n", name: "Release Journal", mode: mode)
                XCTAssertEqual(compiled.actualMode, mode)
                let actions = try NativeShortcutAction.decode(compiled.plist)
                let journal = actions.filter { $0.identifier == "com.apple.journal." + intent }
                XCTAssertEqual(journal.count, 1)
                let action = try XCTUnwrap(journal.first)
                XCTAssertEqual(action.parameters[key] as? String, "Journal fixture")
                let descriptor = try XCTUnwrap(action.parameters["AppIntentDescriptor"] as? [String: Any])
                XCTAssertTrue(NSDictionary(dictionary: descriptor).isEqual(to: [
                    "Name": "Journal", "BundleIdentifier": "com.apple.journal",
                    "AppIntentIdentifier": intent, "TeamIdentifier": "0000000000"
                ]))
                XCTAssertFalse(try XCTUnwrap(action.parameters["UUID"] as? String).isEmpty)
                XCTAssertEqual(action.parameters.count, 3,
                               "Optional native values and default media must not be fabricated")
                let source = try await CherriCompiler.decompile(
                    plist: compiled.plist, name: "Release Journal")
                let roundTrip = try await CherriCompiler.compile(
                    source: source, name: "Release Journal", mode: "legacy")
                XCTAssertTrue(NSDictionary(dictionary: try dictionary(roundTrip.plist))
                    .isEqual(to: try dictionary(compiled.plist)), "\(mode)/\(name)")
            }
        }
    }

    func testBooksNativeCarriersAndLosslessWorkflowUseLiveBridge() async throws {
        // Carriers and descriptor come from the retained Books native observation
        // 40de9cab719bc7ecdc3455ff12981665656dd699c09f0a08561279c9f0405985.
        // The five literal-enum refusals and Apple Books execution remain separate.
        let intents = ["AudiobookSleepTimerIntent", "ChangeFontSizeIntent", "OpenTableOfContentsIntent"]
        let identifiers = intents.map { "com.apple.iBooksX." + $0 }
        for mode in ["legacy", "v2"] {
            for carrier in ["ExtensionInput", "ActionOutput", "Variable", "minimal"] {
                let optionalFields = carrier != "minimal"
                var prelude = ""
                var expression = "ShortcutInput"
                var referenceBody: [String: Any] = ["Type": "ExtensionInput"]
                if carrier == "ActionOutput" {
                    let binding = mode == "legacy" ? "const" : "let"
                    prelude = "\(binding) JournalFixtureOutput=getVariable(ShortcutInput)\n"
                    expression = "JournalFixtureOutput"
                    referenceBody = ["Type": "ActionOutput", "OutputName": "JournalFixtureOutput"]
                } else if carrier == "Variable" {
                    prelude = mode == "legacy"
                        ? "@JournalFixtureValue=getVariable(ShortcutInput)\n"
                        : "var JournalFixtureValue=getVariable(ShortcutInput)\n"
                    expression = mode == "legacy" ? "@JournalFixtureValue" : "JournalFixtureValue"
                    referenceBody = ["Type": "Variable", "VariableName": "JournalFixtureValue"]
                }
                let magnitude = carrier == "ExtensionInput" ? "0" : "15"
                let timer: String
                let font: String
                let contents: String
                if mode == "legacy" {
                    timer = optionalFields
                        ? "setAudiobookSleepTimer(\(expression), qty(\(magnitude), \"min\"), false)"
                        : "setAudiobookSleepTimer(\(expression))"
                    font = optionalFields
                        ? "changeBookTextSize(\(expression), \(expression), \(expression))"
                        : "changeBookTextSize(\(expression), \(expression))"
                    contents = "openBookTableOfContents(\(expression))"
                } else {
                    timer = optionalFields
                        ? "setAudiobookSleepTimer(option: \(expression), duration: qty(value: \(magnitude), unit: \"min\"), show: false)"
                        : "setAudiobookSleepTimer(option: \(expression))"
                    font = optionalFields
                        ? "changeBookTextSize(changeOperation: \(expression), target: \(expression), book: \(expression))"
                        : "changeBookTextSize(changeOperation: \(expression), target: \(expression))"
                    contents = "openBookTableOfContents(book: \(expression))"
                }
                let compiled = try await CherriCompiler.compile(
                    source: prelude + [timer, font, contents].joined(separator: "\n") + "\n",
                    name: "Release Books", mode: mode)
                XCTAssertEqual(compiled.actualMode, mode)
                XCTAssertNil(compiled.signedShortcut)
                let allActions = try NativeShortcutAction.decode(compiled.plist)
                let books = allActions.filter { identifiers.contains($0.identifier) }
                XCTAssertEqual(books.map(\.identifier), identifiers, "\(mode)/\(carrier)")
                if carrier == "ActionOutput" {
                    let producers = allActions.filter { $0.identifier == "is.workflow.actions.getvariable" }
                    XCTAssertEqual(producers.count, 1)
                    let producer = try XCTUnwrap(producers.first)
                    let uuid = try XCTUnwrap(producer.parameters["UUID"] as? String)
                    XCTAssertFalse(uuid.isEmpty)
                    referenceBody["OutputUUID"] = uuid
                    for action in books {
                        XCTAssertLessThan(producer.id, action.id, "Every output edge must resolve to its earlier producer")
                    }
                }
                let reference: [String: Any] = [
                    "Value": referenceBody, "WFSerializationType": "WFTextTokenAttachment"
                ]
                var expectedFields: [[String: Any]] = [
                    ["option": reference],
                    ["changeOperation": reference, "target": reference],
                    ["target": reference] // Source argument book has the original wire key target.
                ]
                if optionalFields {
                    expectedFields[0]["duration"] = [
                        "Value": ["Magnitude": magnitude, "Unit": "min"],
                        "WFSerializationType": "WFQuantityFieldValue"
                    ]
                    expectedFields[0]["ShowWhenRun"] = false
                    expectedFields[1]["book"] = reference
                }
                var uuids = Set<String>()
                for (index, intent) in intents.enumerated() {
                    let action = try XCTUnwrap(books.first { $0.identifier == identifiers[index] })
                    let uuid = try XCTUnwrap(action.parameters["UUID"] as? String)
                    XCTAssertFalse(uuid.isEmpty)
                    XCTAssertTrue(uuids.insert(uuid).inserted, "Each Books action must have its own instance UUID")
                    var expected = expectedFields[index]
                    expected["AppIntentDescriptor"] = [
                        "Name": "Books", "BundleIdentifier": "com.apple.iBooksX",
                        "AppIntentIdentifier": intent, "TeamIdentifier": "0000000000"
                    ]
                    expected["UUID"] = uuid
                    XCTAssertTrue(NSDictionary(dictionary: action.parameters).isEqual(to: expected),
                                  "\(mode)/\(carrier)/\(intent): exact descriptor, carriers and authored keys")
                    if index == 0 && optionalFields {
                        let show = try XCTUnwrap(action.parameters["ShowWhenRun"] as? NSNumber)
                        XCTAssertEqual(CFGetTypeID(show), CFBooleanGetTypeID())
                        XCTAssertFalse(show.boolValue)
                    }
                }
                let expectedWorkflow = try dictionary(compiled.plist)
                for (label, format) in [("xml", PropertyListSerialization.PropertyListFormat.xml),
                                        ("binary", PropertyListSerialization.PropertyListFormat.binary)] {
                    let exported = try PropertyListSerialization.data(
                        fromPropertyList: expectedWorkflow, format: format, options: 0)
                    let source = try await CherriCompiler.decompile(plist: exported, name: "Release Books")
                    XCTAssertFalse(source.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                    let roundTrip = try await CherriCompiler.compile(
                        source: source, name: "Release Books", mode: "legacy")
                    XCTAssertTrue(NSDictionary(dictionary: try dictionary(roundTrip.plist))
                        .isEqual(to: expectedWorkflow),
                        "\(mode)/\(carrier)/\(label) must preserve the entire workflow and reference graph")
                }
                print("[CHERRI_RELEASE_CORE] books mode=\(mode) carrier=\(carrier) exact-carriers-roundtrip=PASS")
            }
        }
    }

    func testBooksInvalidDurationAndRequiredReferencesAreRejectedByLiveBridge() async throws {
        // The installed declaration rejects negative authoring; the original
        // tolerant native helper's accepted -1 specimen is not relabeled here.
        for mode in ["legacy", "v2"] {
            let binding = mode == "legacy" ? "const" : "let"
            let cases: [(String, String)] = [
                ("missing-option", "setAudiobookSleepTimer()"),
                ("nil-option", "setAudiobookSleepTimer(nil)"),
                ("missing-target", "changeBookTextSize(ShortcutInput)"),
                ("nil-target", "changeBookTextSize(ShortcutInput, nil)"),
                ("fabricated-target", "changeBookTextSize(ShortcutInput, \"fabricated\")"),
                ("missing-book", "openBookTableOfContents()"),
                ("nil-book", "openBookTableOfContents(nil)"),
                ("fabricated-book", "openBookTableOfContents(\"fabricated\")"),
                ("clipboard-book", "openBookTableOfContents(Clipboard)"),
                ("ask-book", "openBookTableOfContents(Ask)"),
                ("negative-duration", "setAudiobookSleepTimer(ShortcutInput, qty(-1, \"min\"))"),
                ("other-duration-unit", "setAudiobookSleepTimer(ShortcutInput, qty(15, \"sec\"))"),
                ("whole-duration-reference", "setAudiobookSleepTimer(ShortcutInput, ShortcutInput)"),
                ("nested-duration-reference", "setAudiobookSleepTimer(ShortcutInput, qty(ShortcutInput, \"min\"))"),
                ("bare-duration", "setAudiobookSleepTimer(ShortcutInput, 15)"),
                ("fabricated-duration", "setAudiobookSleepTimer(ShortcutInput, {\"WFSerializationType\":\"WFQuantityFieldValue\",\"Value\":{\"Magnitude\":\"15\",\"Unit\":\"min\"}})"),
                ("ask-duration", "setAudiobookSleepTimer(ShortcutInput, Ask)"),
                ("bound-magnitude", "\(binding) durationMagnitude=15\nsetAudiobookSleepTimer(ShortcutInput, qty(durationMagnitude, \"min\"))"),
                ("bound-quantity", "\(binding) boundDuration=qty(15,\"min\")\nsetAudiobookSleepTimer(ShortcutInput, boundDuration)")
            ]
            for (label, source) in cases {
                do {
                    _ = try await CherriCompiler.compile(
                        source: source + "\n", name: "Release Books Invalid", mode: mode)
                    XCTFail("\(mode)/\(label) must not produce an accepted shortcut")
                } catch let diagnostic as CompilationDiagnostic {
                    XCTAssertFalse(diagnostic.message.isEmpty, "\(mode)/\(label)")
                }
            }
            let recovered = try await CherriCompiler.compile(
                source: "openBookTableOfContents(ShortcutInput)\n", name: "Release Books Recovery", mode: mode)
            XCTAssertEqual(recovered.actualMode, mode)
            let actions = try NativeShortcutAction.decode(recovered.plist)
            let contents = try XCTUnwrap(actions.first {
                $0.identifier == "com.apple.iBooksX.OpenTableOfContentsIntent"
            })
            let reference = try XCTUnwrap(contents.parameters["target"] as? [String: Any])
            XCTAssertTrue(NSDictionary(dictionary: reference).isEqual(to: [
                "Value": ["Type": "ExtensionInput"], "WFSerializationType": "WFTextTokenAttachment"
            ]))
            print("[CHERRI_RELEASE_CORE] books mode=\(mode) refusals=\(cases.count) recovery=PASS")
        }
    }

    private func dictionary(_ data: Data) throws -> [String: Any] {
        try XCTUnwrap(PropertyListSerialization.propertyList(
            from: data, options: [], format: nil) as? [String: Any])
    }
}
