import CryptoKit
import Foundation
import XCTest
@testable import Cherri

/// Release integration checks run inside the actual Cherri test host.
/// Every catalog, compile, decompile and source edit uses the shipped Swift/C
/// bridge. These checks do not claim signing or Apple Shortcuts execution.
final class CherriReleaseCoreIntegrationTests: XCTestCase {
    // Canonical CLI source 257acc2365e636fbac9f3671f0fec3828fdaf48f.
    // Export SHA256 2d5925b596ce6dc2c2e3618bbc82083ee8ec552c45068071252fd3e1a996f21c.
    // The fingerprint
    // joins UTF-8-sorted names, a NUL, the optional Apple identifier and a LF.
    // Update only from a retained canonical CLI export when catalog source changes.
    private let catalogCount = 719
    private let catalogIdentitySHA256 = "1a001617c7c71f7013de50919e5c7215678d6424c5f7715e38af4def1df573f7"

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

    private func dictionary(_ data: Data) throws -> [String: Any] {
        try XCTUnwrap(PropertyListSerialization.propertyList(
            from: data, options: [], format: nil) as? [String: Any])
    }
}
