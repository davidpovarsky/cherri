import Foundation
import XCTest
@testable import Cherri

@MainActor
final class CherriPreviewNavigationTests: XCTestCase {
    private struct CodecVector: Decodable {
        let name: String
        let mapping: CherriPreviewNavigationMap
        let canonicalUTF8Base64: String
        let sha256: String
    }

    private struct CompilerVector: Decodable {
        struct Response: Decodable {
            let name: String
            let mode: String
            let plistBase64: String
            let previewSourceMap: CherriPreviewSourceMap
            let previewNavigationMap: CherriPreviewNavigationMap
            let document: CherriDocumentCompileContext
        }
        let name: String
        let source: String
        let response: Response

        func compiled() throws -> CompiledShortcut {
            CompiledShortcut(name: response.name, actualMode: response.mode,
                plist: try XCTUnwrap(Data(base64Encoded: response.plistBase64)),
                signedShortcut: nil,
                sourceRequest: CherriEditorBuildRequest(source: source, mode: response.mode,
                    name: response.name, document: response.document),
                previewSourceMap: response.previewSourceMap,
                previewNavigationMap: response.previewNavigationMap)
        }
    }

    private func fixtureData(_ name: String) throws -> Data {
        let root = try XCTUnwrap(Bundle(for: Self.self).resourceURL)
        return try Data(contentsOf: root.appendingPathComponent("TestFixtures")
            .appendingPathComponent("PreviewNavigation").appendingPathComponent(name + ".json"))
    }

    private func vectors() throws -> [CompilerVector] {
        try JSONDecoder().decode([CompilerVector].self, from: fixtureData("compiler-vectors"))
    }

    private func target(_ compiled: CompiledShortcut) throws -> Int? {
        compiled.previewNavigationMap?.validatedInitialAction(
            in: compiled, actions: try NativeShortcutAction.decode(compiled.plist))
    }

    private func copy(_ compiled: CompiledShortcut, request: CherriEditorBuildRequest? = nil,
                      plist: Data? = nil, map: CherriPreviewNavigationMap? = nil,
                      actualMode: String? = nil) -> CompiledShortcut {
        CompiledShortcut(name: compiled.name, actualMode: actualMode ?? compiled.actualMode,
            plist: plist ?? compiled.plist, signedShortcut: nil,
            sourceRequest: request ?? compiled.sourceRequest,
            previewSourceMap: compiled.previewSourceMap,
            previewNavigationMap: map ?? compiled.previewNavigationMap)
    }

    private func mutated(_ index: Int = 0, resign: Bool = true,
                         _ mutation: (inout [String: Any]) throws -> Void) throws -> CherriPreviewNavigationMap {
        let raw = try XCTUnwrap(JSONSerialization.jsonObject(with: fixtureData("compiler-vectors")) as? [[String: Any]])
        let response = try XCTUnwrap(raw[index]["response"] as? [String: Any])
        var object = try XCTUnwrap(response["previewNavigationMap"] as? [String: Any])
        try mutation(&object)
        func decode() throws -> CherriPreviewNavigationMap {
            try JSONDecoder().decode(CherriPreviewNavigationMap.self,
                from: JSONSerialization.data(withJSONObject: object, options: [.sortedKeys]))
        }
        if resign { object["integritySHA256"] = try decode().calculatedIntegritySHA256 }
        return try decode()
    }

    func testSharedIntegrityVectorsPreserveExactUTF8Framing() throws {
        let cases = try JSONDecoder().decode([CodecVector].self, from: fixtureData("integrity-vectors"))
        XCTAssertEqual(cases.count, 3)
        for item in cases {
            XCTAssertEqual(item.mapping.canonicalIntegrityBytes.base64EncodedString(), item.canonicalUTF8Base64, item.name)
            XCTAssertEqual(item.mapping.calculatedIntegritySHA256, item.sha256, item.name)
            XCTAssertEqual(item.mapping.integritySHA256, item.sha256, item.name)
        }
    }

    func testActualCompilerVectorsKeepNoArgumentOriginAndTopLevelPosition() throws {
        let cases = try vectors()
        XCTAssertEqual(cases.map(\.name), ["no_arguments_first", "unicode_crlf", "ordinary_top_level"])
        for (index, item) in cases.enumerated() {
            let compiled = try item.compiled()
            XCTAssertEqual(try target(compiled), index < 2 ? 21 : nil)
            let snapshot = try NativeShortcutRenderSnapshot(compiled: compiled, catalog: [], metadataJSON: nil)
            XCTAssertEqual(snapshot.actions.count, compiled.previewNavigationMap?.actionCount)
            XCTAssertEqual(snapshot.initialNavigationActionIndex, index < 2 ? 21 : nil)
            if index < 2 {
                let targetIndex = try XCTUnwrap(target(compiled))
                XCTAssertEqual(snapshot.actions[targetIndex].identifier, "is.workflow.actions.getclipboard")
                XCTAssertTrue(snapshot.mapped[targetIndex, default: []].isEmpty,
                              "Navigation must not infer edit authority for a no-argument call")
            } else {
                XCTAssertEqual(snapshot.actions.first?.identifier, "is.workflow.actions.getclipboard")
            }
        }
    }

    func testStaleRequestAndChangedPlistDisableNavigation() throws {
        let original = try vectors()[0].compiled()
        let request = original.sourceRequest
        let context = try XCTUnwrap(request.document)
        let stale = CherriDocumentCompileContext(uri: context.uri, documentID: context.documentID,
            revision: context.revision + 1, assetRevision: context.assetRevision)
        for changed in [
            CherriEditorBuildRequest(source: request.source + " ", mode: request.mode, name: request.name, document: context),
            CherriEditorBuildRequest(source: request.source, mode: request.mode, name: request.name + " ", document: context),
            CherriEditorBuildRequest(source: request.source, mode: "auto", name: request.name, document: context),
            CherriEditorBuildRequest(source: request.source, mode: request.mode, name: request.name, document: stale),
            CherriEditorBuildRequest(source: request.source, mode: request.mode, name: request.name)
        ] {
            XCTAssertNil(try target(copy(original, request: changed)))
        }
        var plist = original.plist
        plist.append(contentsOf: "\n".utf8)
        XCTAssertNil(try target(copy(original, plist: plist)))
        XCTAssertNil(try target(copy(original, actualMode: "legacy")))
    }

    func testDocumentCaseIsPreservedInCodecAndOnlyUUIDMatchingIgnoresCase() throws {
        let original = try vectors()[0].compiled()
        let rawID = "abcdefab-cdef-4abc-8def-abcdefabcdef"
        let map = try mutated { value in
            var document = try XCTUnwrap(value["document"] as? [String: Any])
            document["documentId"] = rawID
            value["document"] = document
        }
        let request = original.sourceRequest
        let context = try XCTUnwrap(request.document)
        let current = CherriDocumentCompileContext(uri: context.uri, documentID: try XCTUnwrap(UUID(uuidString: rawID)),
            revision: context.revision, assetRevision: context.assetRevision)
        let updated = CherriEditorBuildRequest(source: request.source, mode: request.mode, name: request.name, document: current)
        XCTAssertEqual(map.document?.documentId, rawID)
        XCTAssertEqual(try target(copy(original, request: updated, map: map)), 21)
        let uppercase = try mutated { value in
            var document = try XCTUnwrap(value["document"] as? [String: Any])
            document["documentId"] = rawID.uppercased()
            value["document"] = document
        }
        XCTAssertNotEqual(map.canonicalIntegrityBytes, uppercase.canonicalIntegrityBytes)
        XCTAssertEqual(try target(copy(original, request: updated, map: uppercase)), 21)
    }

    func testChangedEnvelopeAndIntegrityDisableNavigation() throws {
        let original = try vectors()[0].compiled()
        let changes: [(String, Any)] = [
            ("version", 2), ("mode", "legacy"), ("name", "Other"),
            ("buildProfile", "release"), ("sourceSHA256", String(repeating: "0", count: 64)),
            ("plistSHA256", String(repeating: "0", count: 64)), ("actionCount", 31)
        ]
        for (key, value) in changes {
            let map = try mutated { $0[key] = value }
            XCTAssertNil(try target(copy(original, map: map)), key)
        }
        let corrupt = try mutated(resign: false) { $0["integritySHA256"] = String(repeating: "0", count: 64) }
        XCTAssertNil(try target(copy(original, map: corrupt)))
        for (key, value) in [("uri", "file:///different.cherri"), ("documentId", UUID().uuidString),
                            ("revision", "8"), ("assetRevision", "3")] {
            let map = try mutated { object in
                var doc = try XCTUnwrap(object["document"] as? [String: Any])
                if key == "revision" || key == "assetRevision" { doc[key] = Int(value)! }
                else { doc[key] = value }
                object["document"] = doc
            }
            XCTAssertNil(try target(copy(original, map: map)), key)
        }
    }

    func testInvalidAnchorBoundsAreRejectedEvenWithRecalculatedIntegrity() throws {
        let original = try vectors()[0].compiled()
        let changes: [(String, Any)] = [
            ("reason", "guessed"), ("actionIndex", -1), ("actionIndex", 0),
            ("actionIndex", 32), ("generatedPrefixEnd", 20),
            ("actionIdentifier", "is.workflow.actions.delay"),
            ("callStart", -1), ("callStart", 42), ("callEnd", 500)
        ]
        for (key, value) in changes {
            let map = try mutated { object in
                var action = try XCTUnwrap(object["initialAction"] as? [String: Any])
                action[key] = value
                object["initialAction"] = action
            }
            XCTAssertNil(try target(copy(original, map: map)), "\(key)=\(value)")
        }
        for (key, value) in [("name", "" as Any), ("name", "\0" as Any),
                            ("declarationStart", 30 as Any), ("declarationEnd", 40 as Any)] {
            let map = try mutated { object in
                var action = try XCTUnwrap(object["initialAction"] as? [String: Any])
                var function = try XCTUnwrap(action["function"] as? [String: Any])
                function[key] = value
                action["function"] = function
                object["initialAction"] = action
            }
            XCTAssertNil(try target(copy(original, map: map)), key)
        }
    }

    func testUTF8ContinuationOffsetsAndCanonicalNormalizationAreRejected() throws {
        let original = try vectors()[1].compiled()
        let bytes = Array(original.sourceRequest.source.utf8)
        let continuation = try XCTUnwrap(bytes.indices.first { $0 > 24 && bytes[$0] & 0xc0 == 0x80 })
        let map = try mutated(1) { object in
            var action = try XCTUnwrap(object["initialAction"] as? [String: Any])
            action["callStart"] = continuation
            object["initialAction"] = action
        }
        XCTAssertNil(try target(copy(original, map: map)))
        let request = original.sourceRequest
        let changed = request.source.replacingOccurrences(of: "é", with: "e\u{0301}")
        XCTAssertFalse(changed.utf8.elementsEqual(request.source.utf8))
        XCTAssertNil(try target(copy(original, request: CherriEditorBuildRequest(
            source: changed, mode: request.mode, name: request.name, document: request.document))))
    }

    func testMalformedOptionalNavigationPayloadDoesNotDiscardCompilation() throws {
        for json in ["{}", "[]", "\"invalid\"", "{\"version\":1}", "{\"version\":99999999999999999999999}"] {
            let value = try JSONDecoder().decode(CherriPreviewNavigationPayload.self, from: Data(json.utf8))
            XCTAssertNil(value.value, json)
        }
    }

    func testInitialNavigationWaitsForCurrentVisibleMeasuredSnapshot() {
        var state = NativePreviewInitialNavigation()
        func take(visible: Bool = true, current: Bool = true, height: CGFloat = 400) -> Int? {
            state.takeTarget(isPresented: visible, isCurrentSource: current,
                viewportHeight: height, initialActionIndex: 21, hasSelection: false, isDragging: false)
        }
        XCTAssertNil(take(visible: false))
        XCTAssertNil(take(current: false))
        for height in [CGFloat.zero, -1, .nan, .infinity] { XCTAssertNil(take(height: height)) }
        XCTAssertFalse(state.hasPresented)
        XCTAssertEqual(take(), 21)
        XCTAssertTrue(state.hasPresented)
        XCTAssertNil(take(visible: false))
        XCTAssertNil(take())
    }

    func testUserScrollBeforeCurrentSnapshotPreventsDelayedReveal() {
        var state = NativePreviewInitialNavigation()
        XCTAssertNil(state.takeTarget(isPresented: true, isCurrentSource: false,
            viewportHeight: 400, initialActionIndex: 21, hasSelection: false, isDragging: false))
        state.userDidScroll()
        XCTAssertFalse(state.hasPresented)
        XCTAssertNil(state.takeTarget(isPresented: true, isCurrentSource: true,
            viewportHeight: 400, initialActionIndex: 21, hasSelection: false, isDragging: false))
        XCTAssertTrue(state.hasPresented)
    }

    func testInitialNavigationPreservesNoAnchorSelectionAndExistingDrag() {
        for (anchor, selected, dragging) in [(nil as Int?, false, false), (0, false, false),
                                           (21, true, false), (21, false, true)] {
            var state = NativePreviewInitialNavigation()
            XCTAssertNil(state.takeTarget(isPresented: true, isCurrentSource: true,
                viewportHeight: 400, initialActionIndex: anchor, hasSelection: selected, isDragging: dragging))
            XCTAssertTrue(state.hasPresented)
            XCTAssertNil(state.takeTarget(isPresented: true, isCurrentSource: true,
                viewportHeight: 400, initialActionIndex: 21, hasSelection: false, isDragging: false))
        }
    }

    func testOriginalBridgeOptsInOnlyForExplicitV2AndKeepsNoArgumentAuthoritySeparate() async throws {
        let source = "function helper() -> Void { getClipboard()\nwait(17) }\nhelper()\n"
        let compiled = try await FunctionSourceTestSupport.compile(source, name: "Native navigation")
        XCTAssertEqual(compiled.previewSourceMap?.version, 3)
        let index = try XCTUnwrap(target(compiled))
        XCTAssertEqual(index, compiled.previewNavigationMap?.initialAction?.actionIndex)
        XCTAssertEqual(try NativeShortcutAction.decode(compiled.plist)[index].identifier, "is.workflow.actions.getclipboard")
        XCTAssertFalse(compiled.previewSourceMap?.entries.contains { $0.actionIndex == index } ?? true)
        for mode in ["legacy", "auto"] {
            let result = try await FunctionSourceTestSupport.compile("wait(17)\n", name: "No navigation opt-in", mode: mode)
            XCTAssertNil(result.previewNavigationMap)
        }
        let topLevel = try await FunctionSourceTestSupport.compile("getClipboard()\nwait(17)\n", name: "Top level")
        XCTAssertNotNil(topLevel.previewNavigationMap)
        XCTAssertNil(try target(topLevel))
    }
}
