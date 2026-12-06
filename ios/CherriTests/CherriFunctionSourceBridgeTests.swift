import CherriCore
import CoreFoundation
import Foundation
import XCTest
@testable import Cherri

/// Only original Swift/C compilation and the actual native-card transaction.
/// Synthetic input text is retained; no response, source map or graph is mocked.
enum FunctionSourceTestSupport {
    static func compile(_ source: String, name: String,
                        mode: String = "v2",
                        document: CherriDocumentCompileContext? = nil) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: CherriEditorBuildRequest(
            source: source, mode: mode, name: name, document: document))
    }

    static func text(_ source: String, _ range: Range<Int>) -> String {
        String(decoding: Array(source.utf8)[range], as: UTF8.self)
    }

    static func object(_ map: CherriPreviewSourceMap) throws -> [String: Any] {
        try XCTUnwrap(JSONSerialization.jsonObject(with: JSONEncoder().encode(map)) as? [String: Any])
    }

    static func owner(_ entry: CherriPreviewSourceMap.Entry) throws -> [String: Any]? {
        let value = try XCTUnwrap(JSONSerialization.jsonObject(with: JSONEncoder().encode(entry)) as? [String: Any])
        return value["function"] as? [String: Any]
    }

    static func replacingMap(_ compiled: CompiledShortcut,
                             _ mutation: (inout [String: Any]) throws -> Void) throws -> CompiledShortcut {
        var value = try object(XCTUnwrap(compiled.previewSourceMap))
        try mutation(&value)
        let map = try JSONDecoder().decode(CherriPreviewSourceMap.self,
            from: JSONSerialization.data(withJSONObject: value, options: [.sortedKeys]))
        return CompiledShortcut(name: compiled.name, actualMode: compiled.actualMode,
            plist: compiled.plist, signedShortcut: compiled.signedShortcut,
            sourceRequest: compiled.sourceRequest, previewSourceMap: map,
            sourceSymbols: compiled.sourceSymbols)
    }

    /// Explicit original JSON bridge is used only to test decoding/version
    /// compatibility, including the unmodified consumer baseline.
    static func explicit(_ source: String, name: String, version: Int) throws -> (CompiledShortcut, [String: Any]) {
        let request: [String: Any] = [
            "source": source, "name": name, "mode": "v2", "buildProfile": "debug",
            "signed": false, "previewSourceMapVersion": version, "deriveUUIDs": true
        ]
        let json = String(decoding: try JSONSerialization.data(withJSONObject: request), as: UTF8.self)
        let pointer = json.withCString { CherriCompileDocument(UnsafeMutablePointer(mutating: $0)) }
        let actual = try XCTUnwrap(pointer)
        defer { CherriFree(actual) }
        let bytes = Data(String(cString: actual).utf8)
        let response = try XCTUnwrap(JSONSerialization.jsonObject(with: bytes) as? [String: Any])
        XCTAssertEqual(response["ok"] as? Bool, true, response["error"] as? String ?? "")
        let originalMap = try XCTUnwrap(response["previewSourceMap"] as? [String: Any])
        let map = try JSONDecoder().decode(CherriPreviewSourceMap.self,
            from: JSONSerialization.data(withJSONObject: originalMap))
        let plist = try XCTUnwrap(Data(base64Encoded: XCTUnwrap(response["plistBase64"] as? String)))
        try record(name + "-raw-response.json", bytes)
        return (CompiledShortcut(name: name, actualMode: "v2", plist: plist, signedShortcut: nil,
            sourceRequest: CherriEditorBuildRequest(source: source, mode: "v2", name: name),
            previewSourceMap: map), originalMap)
    }

    static func record(_ name: String, _ data: Data) throws {
        guard let path = ProcessInfo.processInfo.environment["CHERRI_FUNCTION_TEST_EVIDENCE"] else { return }
        let directory = URL(fileURLWithPath: path, isDirectory: true)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
        try data.write(to: directory.appendingPathComponent(name), options: .withoutOverwriting)
    }

    static func record(_ name: String, _ compiled: CompiledShortcut) throws {
        try record(name + ".cherri", Data(compiled.sourceRequest.source.utf8))
        try record(name + ".plist", compiled.plist)
        if let map = compiled.previewSourceMap {
            try record(name + "-map.json", JSONEncoder().encode(map))
        }
    }

    /// Complete typed property-list comparison: no UUID/name normalization,
    /// absent-key erasure, dictionary-carrier collapse or action omission.
    static func wire(_ value: Any) throws -> String {
        if let dictionary = value as? [String: Any] {
            return "D{" + (try dictionary.keys.sorted().map {
                Data($0.utf8).base64EncodedString() + ":" + (try wire(dictionary[$0]!))
            }).joined(separator: ",") + "}"
        }
        if let array = value as? [Any] { return "A[" + (try array.map(wire)).joined(separator: ",") + "]" }
        if let string = value as? String { return "S" + Data(string.utf8).base64EncodedString() }
        if let data = value as? Data { return "B" + data.base64EncodedString() }
        if let date = value as? Date { return "T" + String(date.timeIntervalSinceReferenceDate.bitPattern) }
        if let number = value as? NSNumber {
            if CFGetTypeID(number) == CFBooleanGetTypeID() { return number.boolValue ? "Y" : "N" }
            let type = String(cString: number.objCType)
            if type == "f" || type == "d" { return "R" + String(number.doubleValue.bitPattern) }
            return "I" + number.stringValue
        }
        throw CocoaError(.propertyListReadCorrupt)
    }

    static func assertOnlyParameterChanged(_ before: CompiledShortcut, _ after: CompiledShortcut,
                                          entry: CherriPreviewSourceMap.Entry,
                                          key: String, value: Any,
                                          file: StaticString = #filePath, line: UInt = #line) throws {
        var expected = try XCTUnwrap(PropertyListSerialization.propertyList(from: before.plist, options: [], format: nil) as? [String: Any])
        var actions = try XCTUnwrap(expected["WFWorkflowActions"] as? [[String: Any]])
        var parameters = try XCTUnwrap(actions[entry.actionIndex]["WFWorkflowActionParameters"] as? [String: Any])
        parameters[key] = value
        actions[entry.actionIndex]["WFWorkflowActionParameters"] = parameters
        expected["WFWorkflowActions"] = actions
        let actual = try PropertyListSerialization.propertyList(from: after.plist, options: [], format: nil)
        XCTAssertEqual(try wire(actual), try wire(expected), file: file, line: line)
    }
}

@MainActor
final class CherriFunctionSourceBridgeTests: XCTestCase {
    private let source = "function helper() -> Void { wait(11) }\nhelper()\nwait(9)\n"

    private func body(_ compiled: CompiledShortcut) throws -> CherriPreviewSourceMap.Entry {
        let map = try XCTUnwrap(compiled.previewSourceMap)
        XCTAssertEqual(map.version, 3)
        return try XCTUnwrap(map.entries.first { (try? FunctionSourceTestSupport.owner($0)) != nil })
    }

    private func card(_ compiled: CompiledShortcut, entry: CherriPreviewSourceMap.Entry,
                      catalog: [CherriActionInfo]) throws -> NativeSourceExpressionIndex.Region {
        let all = NativeSourceParameterTransaction.regions(compiled: compiled, catalog: catalog)
        let actions = try NativeShortcutAction.decode(compiled.plist)
        let mapped = NativeSourceParameterTransaction.mappedRegions(compiled: compiled, all: all, actions: actions)
        let parameter = try XCTUnwrap(entry.parameters.first)
        return try XCTUnwrap(mapped[entry.actionIndex]?.first {
            $0.range == parameter.argumentStart..<parameter.argumentEnd
        })
    }

    func testExplicitV2RequestsFunctionMapThree() async throws {
        let compiled = try await FunctionSourceTestSupport.compile(source, name: "FunctionRequest")
        let entry = try body(compiled)
        let owner = try XCTUnwrap(FunctionSourceTestSupport.owner(entry))
        XCTAssertEqual(owner["name"] as? String, "helper")
        let start = try XCTUnwrap(owner["declarationStart"] as? Int)
        let end = try XCTUnwrap(owner["declarationEnd"] as? Int)
        XCTAssertEqual(FunctionSourceTestSupport.text(source, start..<end), "function helper() -> Void { wait(11) }")
        XCTAssertEqual(FunctionSourceTestSupport.text(source, entry.callStart..<entry.callEnd), "wait(11)")
        XCTAssertNil(compiled.signedShortcut)
        try FunctionSourceTestSupport.record("request-original", compiled)
    }

    func testOriginalV3JSONOwnersSurviveSwiftCodableRoundTrip() throws {
        let (compiled, original) = try FunctionSourceTestSupport.explicit(source, name: "FunctionCodable", version: 3)
        let roundTrip = try FunctionSourceTestSupport.object(XCTUnwrap(compiled.previewSourceMap))
        let actual = try JSONSerialization.data(withJSONObject: roundTrip, options: [.sortedKeys])
        let expected = try JSONSerialization.data(withJSONObject: original, options: [.sortedKeys])
        XCTAssertEqual(actual, expected)
        try FunctionSourceTestSupport.record("codable-roundtrip.json", actual)
        XCTAssertEqual(try body(compiled).actionIdentifier, "is.workflow.actions.delay")
    }

    func testNativeFunctionCardsApplyExactSourceAndWholeTypedGraphs() async throws {
        let fixtures: [(String, String)] = [
            ("direct", source),
            ("unicode-crlf", "// שלום café 🍒\r\nfunction helper() -> Void {\r\n\tif true { wait(11) } else { wait(12) }\r\n}\r\nhelper()\r\nwait(9)"),
            ("return", "function helper() -> Text { return text(\"hello\") }\nlet result = helper()\ntext(result)\nwait(9)\n"),
            ("menu", "function helper() -> Void { menu(\"Pick\") { case \"A\" { wait(11) } case \"B\" { wait(12) } } }\nhelper()\nwait(9)\n"),
            ("repeat-for", "function helper() -> Void { repeat 2 { wait(11) }\nfor item in [\"a\", \"b\"] { wait(12)\ntext(item) } }\nhelper()\nwait(9)\n"),
            ("else-if", "function helper() -> Void { if true { wait(11) } else if false { wait(12) } else { wait(13) } }\nhelper()\nwait(9)\n"),
            ("return-control", "function helper() -> Text { return if true { wait(11)\nyield \"a\" } else { wait(12)\nyield \"b\" } }\nlet result = helper()\ntext(result)\nwait(9)\n"),
            ("unicode-name", "function שלום() -> Void { wait(11) }\nשלום()\nwait(9)\n")
        ]
        let catalog = try await CherriCompiler.actionCatalog()
        for (label, text) in fixtures {
            let original = try await FunctionSourceTestSupport.compile(text, name: "FunctionCard-" + label)
            let entry = try body(original)
            let parameter = try XCTUnwrap(entry.parameters.first)
            let region = try card(original, entry: entry, catalog: catalog)
            let before = FunctionSourceTestSupport.text(text, region.range)
            let isText = parameter.wireKey == "WFTextActionText"
            let replacement = isText ? "\"שלום 🍒\"" : "23"
            let expected = try NativeSourceExpressionIndex.replacing(text, range: region.range, with: replacement)
            var publications = 0, builds = 0
            try FunctionSourceTestSupport.record(label + "-original", original)
            let applied = try await NativeSourceParameterTransaction.apply(
                NativeSourceParameterEdit(compilationID: original.id, region: region,
                    expectedExpression: before, replacement: replacement),
                transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 3, editGeneration: 7),
                catalog: catalog, compile: { request in
                    builds += 1
                    return try await CherriCompiler.compile(request: request)
                }, isCurrent: { true }, publish: { source, rebuilt in
                    publications += 1
                    XCTAssertEqual(Data(source.utf8), Data(expected.utf8), label)
                    XCTAssertEqual(rebuilt.previewSourceMap?.version, 3, label)
                    try FunctionSourceTestSupport.assertOnlyParameterChanged(original, rebuilt,
                        entry: entry, key: parameter.wireKey,
                        value: isText ? "שלום 🍒" as Any : NSNumber(value: 23))
                    try FunctionSourceTestSupport.record(label + "-edited", rebuilt)
                })
            XCTAssertTrue(applied, label)
            XCTAssertEqual(builds, 1, label)
            XCTAssertEqual(publications, 1, label)
            print("NEXT_FUNCTION_NATIVE_CARD_PASS \(label)")
        }
    }

    func testNativeCardRejectsMissingForgedAndCorruptOwnerBeforeRebuild() async throws {
        let original = try await FunctionSourceTestSupport.compile(source, name: "FunctionForgery")
        let entry = try body(original)
        let catalog = try await CherriCompiler.actionCatalog()
        let region = try card(original, entry: entry, catalog: catalog)
        let map = try XCTUnwrap(original.previewSourceMap)
        let selected = try XCTUnwrap(map.entries.firstIndex { $0.actionIndex == entry.actionIndex })
        let cases = ["missing", "wrong-name", "wrong-start", "wrong-end", "out-of-bounds",
                     "integrity", "duplicate-call", "duplicate-argument", "old-version", "unknown-version"]
        for label in cases {
            let bad = try FunctionSourceTestSupport.replacingMap(original) { value in
                var entries = try XCTUnwrap(value["entries"] as? [[String: Any]])
                var owner = try XCTUnwrap(entries[selected]["function"] as? [String: Any])
                switch label {
                case "missing": entries[selected].removeValue(forKey: "function")
                case "wrong-name": owner["name"] = "other"; entries[selected]["function"] = owner
                case "wrong-start": owner["declarationStart"] = 1; entries[selected]["function"] = owner
                case "wrong-end": owner["declarationEnd"] = (owner["declarationEnd"] as! Int) - 1; entries[selected]["function"] = owner
                case "out-of-bounds": owner["declarationEnd"] = self.source.utf8.count + 1; entries[selected]["function"] = owner
                case "integrity": value["integritySHA256"] = String(repeating: "0", count: 64)
                case "duplicate-call": entries.append(entries[selected])
                case "duplicate-argument":
                    var parameters = entries[selected]["parameters"] as! [[String: Any]]
                    parameters.append(parameters[0]); entries[selected]["parameters"] = parameters
                case "old-version": value["version"] = 2
                case "unknown-version": value["version"] = 4
                default: XCTFail("Unknown fixture")
                }
                value["entries"] = entries
            }
            var publications = 0, builds = 0
            do {
                _ = try await NativeSourceParameterTransaction.apply(
                    NativeSourceParameterEdit(compilationID: bad.id, region: region,
                        expectedExpression: "11", replacement: "23"),
                    transaction: CherriPreviewEditTransaction(original: bad, buildGeneration: 1, editGeneration: 1),
                    catalog: catalog, compile: { request in
                        builds += 1
                        return try await CherriCompiler.compile(request: request)
                    }, isCurrent: { true }, publish: { _, _ in publications += 1 })
                XCTFail("Forged native-card mapping was accepted: \(label)")
            } catch {}
            XCTAssertEqual(builds, 0, label)
            XCTAssertEqual(publications, 0, label)
            try FunctionSourceTestSupport.record("forged-" + label + "-map.json", JSONEncoder().encode(bad.previewSourceMap))
            print("NEXT_FUNCTION_NATIVE_FORGERY_REJECTED \(label)")
        }
    }


    func testNativeCardCannotDowngradeByErasingItsParameterMap() async throws {
        let original = try await FunctionSourceTestSupport.compile(source, name: "FunctionCardDowngrade")
        let entry = try body(original)
        let catalog = try await CherriCompiler.actionCatalog()
        let capturedRegion = try card(original, entry: entry, catalog: catalog)
        let originalMap = try XCTUnwrap(original.previewSourceMap)
        let selected = try XCTUnwrap(originalMap.entries.firstIndex { $0.actionIndex == entry.actionIndex })
        try FunctionSourceTestSupport.record("downgrade-original", original)
        for label in ["owner-and-parameters", "owner-and-argument-span", "entire-entry"] {
            let bad = try FunctionSourceTestSupport.replacingMap(original) { value in
                var entries = try XCTUnwrap(value["entries"] as? [[String: Any]])
                if label == "entire-entry" {
                    entries.remove(at: selected)
                } else {
                    entries[selected].removeValue(forKey: "function")
                    if label == "owner-and-parameters" {
                        entries[selected]["parameters"] = [] as [[String: Any]]
                    } else {
                        var parameters = try XCTUnwrap(entries[selected]["parameters"] as? [[String: Any]])
                        parameters[0]["argumentStart"] = (parameters[0]["argumentStart"] as! Int) + 1
                        entries[selected]["parameters"] = parameters
                    }
                }
                value["entries"] = entries
            }
            let all = NativeSourceParameterTransaction.regions(compiled: bad, catalog: catalog)
            let mapped = NativeSourceParameterTransaction.mappedRegions(
                compiled: bad, all: all, actions: try NativeShortcutAction.decode(bad.plist))
            if label == "entire-entry" {
                XCTAssertNil(mapped[entry.actionIndex])
            } else {
                // This is the actual card join that admitted the corrupt map.
                XCTAssertTrue(mapped[entry.actionIndex]?.contains(capturedRegion) == true, label)
            }
            // A card selection already captured by the UI must remain a card
            // edit even if all sidecar metadata has subsequently been erased.
            let edit = NativeSourceParameterEdit(compilationID: bad.id, region: capturedRegion,
                expectedExpression: "11", replacement: "23", origin: .nativeCard)
            var builds = 0, publications = 0, rejected = false
            do {
                _ = try await NativeSourceParameterTransaction.apply(edit,
                    transaction: CherriPreviewEditTransaction(original: bad, buildGeneration: 1, editGeneration: 1),
                    catalog: catalog, compile: { request in
                        builds += 1
                        return try await CherriCompiler.compile(request: request)
                    }, isCurrent: { true }, publish: { _, rebuilt in
                        publications += 1
                        try FunctionSourceTestSupport.record("downgrade-unexpected-" + label, rebuilt)
                    })
            } catch {
                rejected = true
            }
            XCTAssertTrue(rejected, label)
            XCTAssertEqual(builds, 0, label)
            XCTAssertEqual(publications, 0, label)
            try FunctionSourceTestSupport.record("downgrade-" + label + "-map.json",
                JSONEncoder().encode(bad.previewSourceMap))
            print("NEXT_FUNCTION_CARD_DOWNGRADE \(label) rejected=\(rejected) builds=\(builds) publications=\(publications)")
        }
    }

    func testNativeCardDocumentRevisionPublishesExactlyOnce() async throws {
        let document = CherriDocumentCompileContext(uri: "", documentID: UUID(), revision: 7, assetRevision: 4)
        let original = try await FunctionSourceTestSupport.compile(source, name: "FunctionDocument", document: document)
        let catalog = try await CherriCompiler.actionCatalog()
        let entry = try body(original), region = try card(original, entry: body(original), catalog: catalog)
        var publications = 0
        let applied = try await NativeSourceParameterTransaction.apply(
            NativeSourceParameterEdit(compilationID: original.id, region: region,
                expectedExpression: "11", replacement: "23"),
            transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 4, editGeneration: 9),
            catalog: catalog, compile: { try await CherriCompiler.compile(request: $0) },
            isCurrent: { true }, publish: { text, rebuilt in
                publications += 1
                XCTAssertEqual(Data(text.utf8), Data(self.source.replacingOccurrences(of: "wait(11)", with: "wait(23)").utf8))
                XCTAssertEqual(rebuilt.sourceRequest.document?.revision, 8)
                XCTAssertEqual(rebuilt.sourceRequest.document?.assetRevision, 4)
                XCTAssertEqual(rebuilt.sourceRequest.document?.documentID, document.documentID)
                XCTAssertEqual(rebuilt.previewSourceMap?.document, rebuilt.sourceRequest.document)
                try FunctionSourceTestSupport.assertOnlyParameterChanged(original, rebuilt,
                    entry: entry, key: "WFDelayTime", value: NSNumber(value: 23))
                try FunctionSourceTestSupport.record("document-edited", rebuilt)
            })
        XCTAssertTrue(applied)
        XCTAssertEqual(publications, 1)
        try FunctionSourceTestSupport.record("document-original", original)
    }

    func testNativeCardStaleIdentityAndCancellationNeverPublish() async throws {
        let original = try await FunctionSourceTestSupport.compile(source, name: "FunctionStale")
        let catalog = try await CherriCompiler.actionCatalog()
        let region = try card(original, entry: body(original), catalog: catalog)
        let transaction = CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1)
        var publications = 0, builds = 0
        for (id, expected) in [(UUID(), "11"), (original.id, "not-current")] {
            do {
                _ = try await NativeSourceParameterTransaction.apply(
                    NativeSourceParameterEdit(compilationID: id, region: region,
                        expectedExpression: expected, replacement: "23"),
                    transaction: transaction, catalog: catalog,
                    compile: { request in builds += 1; return try await CherriCompiler.compile(request: request) },
                    isCurrent: { true }, publish: { _, _ in publications += 1 })
                XCTFail("Stale transaction accepted")
            } catch {}
        }
        let edit = NativeSourceParameterEdit(compilationID: original.id, region: region,
            expectedExpression: "11", replacement: "23")
        let stale = try await NativeSourceParameterTransaction.apply(edit, transaction: transaction, catalog: catalog,
            compile: { request in builds += 1; return try await CherriCompiler.compile(request: request) },
            isCurrent: { false }, publish: { _, _ in publications += 1 })
        XCTAssertFalse(stale)
        let cancelled = Task { @MainActor in
            withUnsafeCurrentTask { $0?.cancel() }
            return try await NativeSourceParameterTransaction.apply(edit, transaction: transaction, catalog: catalog,
                compile: { request in builds += 1; return try await CherriCompiler.compile(request: request) },
                isCurrent: { true }, publish: { _, _ in publications += 1 })
        }
        let cancellationApplied = try await cancelled.value
        XCTAssertFalse(cancellationApplied)
        XCTAssertEqual(builds, 0)
        XCTAssertEqual(publications, 0)
    }

    func testInvalidFunctionExpressionAndFailedActualRebuildNeverPublish() async throws {
        let original = try await FunctionSourceTestSupport.compile(source, name: "FunctionInvalid")
        let catalog = try await CherriCompiler.actionCatalog()
        let region = try card(original, entry: body(original), catalog: catalog)
        for replacement in ["23); wait(1); (23", "\"not-a-number\""] {
            var publications = 0
            do {
                _ = try await NativeSourceParameterTransaction.apply(
                    NativeSourceParameterEdit(compilationID: original.id, region: region,
                        expectedExpression: "11", replacement: replacement),
                    transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1),
                    catalog: catalog, compile: { try await CherriCompiler.compile(request: $0) },
                    isCurrent: { true }, publish: { _, _ in publications += 1 })
                XCTFail("Invalid function expression was published")
            } catch {}
            XCTAssertEqual(publications, 0)
        }
    }

    func testUnmappedOriginalSourceBrowserArgumentStillUsesItsOwnSpan() async throws {
        let text = "function helper() -> Void { text(text(\"hidden\"))\nwait(11) }\nhelper()\nwait(9)\n"
        let original = try await FunctionSourceTestSupport.compile(text, name: "FunctionUnmapped")
        let catalog = try await CherriCompiler.actionCatalog()
        let regions = NativeSourceParameterTransaction.regions(compiled: original, catalog: catalog)
        let index = try NativeSourceExpressionIndex(text)
        let region = try XCTUnwrap(regions.first { index.text($0.range) == "text(\"hidden\")" })
        guard case .argument(let call) = region.origin else { return XCTFail("Fixture must be an argument") }
        XCTAssertFalse(try XCTUnwrap(original.previewSourceMap).entries.contains {
            $0.callStart == call.lowerBound && $0.callEnd == call.upperBound
        })
        var publications = 0
        let result = try await NativeSourceParameterTransaction.apply(
            NativeSourceParameterEdit(compilationID: original.id, region: region,
                expectedExpression: "text(\"hidden\")", replacement: "text(\"changed\")"),
            transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1),
            catalog: catalog, compile: { try await CherriCompiler.compile(request: $0) },
            isCurrent: { true }, publish: { source, rebuilt in
                publications += 1
                XCTAssertEqual(Data(source.utf8), Data(text.replacingOccurrences(of: "\"hidden\"", with: "\"changed\"").utf8))
                try FunctionSourceTestSupport.record("unmapped-edited", rebuilt)
            })
        XCTAssertTrue(result)
        XCTAssertEqual(publications, 1)
        try FunctionSourceTestSupport.record("unmapped-original", original)
    }

    func testAutomaticAndLegacyKeepVersionOneAndNoFunctionMetadata() async throws {
        for mode in ["auto", "legacy"] {
            let original = try await FunctionSourceTestSupport.compile("wait(2)\n", name: "FunctionOld-" + mode, mode: mode)
            let map = try XCTUnwrap(original.previewSourceMap)
            XCTAssertEqual(map.version, 1)
            XCTAssertTrue(try map.entries.allSatisfy { try FunctionSourceTestSupport.owner($0) == nil })
            let entry = try XCTUnwrap(map.entries.first)
            let edit = try await CherriCompiler.editPreviewSource(compiled: original,
                actionIndex: entry.actionIndex, parameterKey: "WFDelayTime", newExpression: "3")
            XCTAssertTrue(edit.ok, edit.error ?? "")
            XCTAssertEqual(edit.source, "wait(3)\n")
            try FunctionSourceTestSupport.record("old-" + mode, original)
        }
    }
}
