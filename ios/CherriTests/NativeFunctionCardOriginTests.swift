import Foundation
import XCTest
@testable import Cherri

/// Exercise immutable UI intent against the real original compiler, including
/// authentic older maps and the separately supported collection-binding path.
@MainActor
final class NativeFunctionCardOriginTests: XCTestCase {
    private let source = "function originHelper() -> Void { wait(14) }\noriginHelper()\nwait(8)\n"

    private func card(_ compiled: CompiledShortcut, entry: CherriPreviewSourceMap.Entry,
                      catalog: [CherriActionInfo]) throws -> NativeSourceExpressionIndex.Region {
        let all = NativeSourceParameterTransaction.regions(compiled: compiled, catalog: catalog)
        let mapped = NativeSourceParameterTransaction.mappedRegions(
            compiled: compiled, all: all, actions: try NativeShortcutAction.decode(compiled.plist))
        let parameter = try XCTUnwrap(entry.parameters.first { $0.wireKey == "WFDelayTime" })
        return try XCTUnwrap(mapped[entry.actionIndex]?.first {
            $0.range == parameter.argumentStart..<parameter.argumentEnd
        })
    }

    private func withoutMap(_ compiled: CompiledShortcut) -> CompiledShortcut {
        CompiledShortcut(name: compiled.name, actualMode: compiled.actualMode,
            plist: compiled.plist, signedShortcut: compiled.signedShortcut,
            sourceRequest: compiled.sourceRequest, previewSourceMap: nil,
            sourceSymbols: compiled.sourceSymbols)
    }

    func testNativeCardOriginKeepsValidMappedVersions() async throws {
        let catalog = try await CherriCompiler.actionCatalog()
        for version in [1, 2, 3] {
            let name = "OriginAuthenticV\(version)"
            let original: CompiledShortcut
            if version == 3 {
                original = try await FunctionSourceTestSupport.compile(source, name: name)
            } else {
                original = try FunctionSourceTestSupport.explicit("wait(14)\nwait(8)\n",
                    name: name, version: version).0
            }
            let map = try XCTUnwrap(original.previewSourceMap)
            XCTAssertEqual(map.version, version)
            let entry = try XCTUnwrap(map.entries.first {
                $0.actionIdentifier == "is.workflow.actions.delay"
                    && (version != 3 || $0.function != nil)
            })
            let region = try card(original, entry: entry, catalog: catalog)
            let expected = try NativeSourceExpressionIndex.replacing(
                original.sourceRequest.source, range: region.range, with: "31")
            var builds = 0, publications = 0
            let result = try await NativeSourceParameterTransaction.apply(
                NativeSourceParameterEdit(compilationID: original.id, region: region,
                    expectedExpression: "14", replacement: "31", origin: .nativeCard),
                transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1),
                catalog: catalog, compile: { request in
                    builds += 1
                    return try await CherriCompiler.compile(request: request)
                }, isCurrent: { true }, publish: { text, rebuilt in
                    publications += 1
                    XCTAssertEqual(Data(text.utf8), Data(expected.utf8))
                    try FunctionSourceTestSupport.assertOnlyParameterChanged(original, rebuilt,
                        entry: entry, key: "WFDelayTime", value: NSNumber(value: 31))
                    try FunctionSourceTestSupport.record("origin-valid-v\(version)-edited", rebuilt)
                })
            XCTAssertTrue(result)
            XCTAssertEqual(builds, 1)
            XCTAssertEqual(publications, 1)
            try FunctionSourceTestSupport.record("origin-valid-v\(version)-original", original)
        }
    }

    func testNativeCardOriginRejectsMissingMapAndDowngradedFunctionMap() async throws {
        let original = try await FunctionSourceTestSupport.compile(source, name: "OriginDowngrade")
        let catalog = try await CherriCompiler.actionCatalog()
        let entry = try XCTUnwrap(original.previewSourceMap?.entries.first { $0.function != nil })
        let region = try card(original, entry: entry, catalog: catalog)
        for version in [0, 1, 2] {
            let bad: CompiledShortcut
            if version == 0 {
                bad = withoutMap(original)
            } else {
                bad = try FunctionSourceTestSupport.replacingMap(original) { value in
                    var entries = try XCTUnwrap(value["entries"] as? [[String: Any]])
                    for index in entries.indices { entries[index].removeValue(forKey: "function") }
                    value["entries"] = entries
                    value["version"] = version
                }
                // A superficial supported-version check alone cannot reject
                // this downgraded envelope. The original C integrity check must.
                XCTAssertTrue(try XCTUnwrap(bad.previewSourceMap).supportsNativeSourceEditing)
            }
            var builds = 0, publications = 0, rejected = false
            do {
                _ = try await NativeSourceParameterTransaction.apply(
                    NativeSourceParameterEdit(compilationID: bad.id, region: region,
                        expectedExpression: "14", replacement: "31", origin: .nativeCard),
                    transaction: CherriPreviewEditTransaction(original: bad, buildGeneration: 1, editGeneration: 1),
                    catalog: catalog, compile: { request in
                        builds += 1
                        return try await CherriCompiler.compile(request: request)
                    }, isCurrent: { true }, publish: { _, _ in publications += 1 })
            } catch {
                rejected = true
            }
            XCTAssertTrue(rejected, "version \(version)")
            XCTAssertEqual(builds, 0, "version \(version)")
            XCTAssertEqual(publications, 0, "version \(version)")
            try FunctionSourceTestSupport.record("origin-rejected-v\(version)-map.json",
                JSONEncoder().encode(bad.previewSourceMap))
        }
    }

    func testNativeCollectionCardOriginKeepsOriginalBindingEdit() async throws {
        let fixtures = [
            ("settings", "let settings = {\"entry\": \"ORIGIN_OLD\", \"values\": [\"kept\"]}\nshow(settings[\"entry\"])\n"),
            ("fruits", "let fruits = [\"ORIGIN_OLD\", \"kept\"]\nshow(fruits[0])\n")
        ]
        let catalog = try await CherriCompiler.actionCatalog()
        for (label, source) in fixtures {
            let original = try await FunctionSourceTestSupport.compile(source, name: "OriginCollection-" + label)
            let all = NativeSourceParameterTransaction.regions(compiled: original, catalog: catalog)
            let region = try XCTUnwrap(all.first { $0.label == label && $0.origin == .binding })
            let mapped = NativeSourceParameterTransaction.mappedRegions(compiled: original, all: all,
                actions: try NativeShortcutAction.decode(original.plist))
            XCTAssertEqual(mapped.values.filter { $0.contains(region) }.count, 1)
            let expression = FunctionSourceTestSupport.text(source, region.range)
            let replacement = expression.replacingOccurrences(of: "ORIGIN_OLD", with: "ORIGIN_NEW")
            var changedLiterals = 0
            func expectedValue(_ value: Any) -> Any {
                if let dictionary = value as? [String: Any] {
                    return dictionary.mapValues(expectedValue)
                }
                if let array = value as? [Any] { return array.map(expectedValue) }
                if let text = value as? String, text == "ORIGIN_OLD" {
                    changedLiterals += 1
                    return "ORIGIN_NEW"
                }
                return value
            }
            let expectedGraph = expectedValue(try PropertyListSerialization.propertyList(
                from: original.plist, options: [], format: nil))
            XCTAssertEqual(changedLiterals, 1)
            var builds = 0, publications = 0
            let applied = try await NativeSourceParameterTransaction.apply(
                NativeSourceParameterEdit(compilationID: original.id, region: region,
                    expectedExpression: expression, replacement: replacement, origin: .nativeCard),
                transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1),
                catalog: catalog, compile: { request in
                    builds += 1
                    return try await CherriCompiler.compile(request: request)
                }, isCurrent: { true }, publish: { text, rebuilt in
                    publications += 1
                    XCTAssertEqual(Data(text.utf8),
                        Data(source.replacingOccurrences(of: "ORIGIN_OLD", with: "ORIGIN_NEW").utf8))
                    let actual = try PropertyListSerialization.propertyList(
                        from: rebuilt.plist, options: [], format: nil)
                    XCTAssertEqual(try FunctionSourceTestSupport.wire(actual),
                                   try FunctionSourceTestSupport.wire(expectedGraph))
                    try FunctionSourceTestSupport.record("origin-collection-" + label + "-edited", rebuilt)
                })
            XCTAssertTrue(applied)
            XCTAssertEqual(builds, 1)
            XCTAssertEqual(publications, 1)
            try FunctionSourceTestSupport.record("origin-collection-" + label + "-original", original)
        }
    }

    func testUnmappedArgumentRejectsCardIntentAndKeepsBrowserIntent() async throws {
        let source = "function helper() -> Void { text(text(\"before\"))\nwait(4) }\nhelper()\nwait(2)\n"
        let original = try await FunctionSourceTestSupport.compile(source, name: "OriginUnmapped")
        let catalog = try await CherriCompiler.actionCatalog()
        let all = NativeSourceParameterTransaction.regions(compiled: original, catalog: catalog)
        let region = try XCTUnwrap(all.first {
            FunctionSourceTestSupport.text(source, $0.range) == "text(\"before\")"
        })
        guard case .argument(let call) = region.origin else { return XCTFail("Expected authored argument") }
        XCTAssertFalse(try XCTUnwrap(original.previewSourceMap).entries.contains {
            $0.callStart == call.lowerBound && $0.callEnd == call.upperBound
        })
        var cardBuilds = 0, cardPublications = 0, cardRejected = false
        do {
            _ = try await NativeSourceParameterTransaction.apply(
                NativeSourceParameterEdit(compilationID: original.id, region: region,
                    expectedExpression: "text(\"before\")", replacement: "text(\"after\")", origin: .nativeCard),
                transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1),
                catalog: catalog, compile: { request in
                    cardBuilds += 1
                    return try await CherriCompiler.compile(request: request)
                }, isCurrent: { true }, publish: { _, _ in cardPublications += 1 })
        } catch {
            cardRejected = true
        }
        XCTAssertTrue(cardRejected)
        XCTAssertEqual(cardBuilds, 0)
        XCTAssertEqual(cardPublications, 0)
        for (label, snapshot) in [("with-map", original), ("without-map", withoutMap(original))] {
            var builds = 0, publications = 0
            let applied = try await NativeSourceParameterTransaction.apply(
                NativeSourceParameterEdit(compilationID: snapshot.id, region: region,
                    expectedExpression: "text(\"before\")", replacement: "text(\"after\")", origin: .sourceBrowser),
                transaction: CherriPreviewEditTransaction(original: snapshot, buildGeneration: 1, editGeneration: 1),
                catalog: catalog, compile: { request in
                    builds += 1
                    return try await CherriCompiler.compile(request: request)
                }, isCurrent: { true }, publish: { text, rebuilt in
                    publications += 1
                    XCTAssertEqual(Data(text.utf8),
                        Data(source.replacingOccurrences(of: "\"before\"", with: "\"after\"").utf8))
                    try FunctionSourceTestSupport.record("origin-browser-" + label + "-edited", rebuilt)
                })
            XCTAssertTrue(applied)
            XCTAssertEqual(builds, 1)
            XCTAssertEqual(publications, 1)
        }
    }
}
