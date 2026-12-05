import XCTest
@testable import Cherri

/// These tests call the shipped Swift bridge and the original Go C archive.
/// No compiler response, plist, source map or edit operation is substituted.
final class CherriNestedSourceBridgeTests: XCTestCase {
    private let shortcutName = "NEXTNestedSource"

    private func compile(_ source: String, mode: String = "v2",
                         document: CherriDocumentCompileContext? = nil) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: CherriEditorBuildRequest(
            source: source, mode: mode, name: shortcutName, document: document))
    }

    private func text(_ source: String, _ start: Int, _ end: Int) -> String {
        String(decoding: Array(source.utf8)[start..<end], as: UTF8.self)
    }

    private func replacing(_ source: String, _ parameter: CherriPreviewSourceMap.Parameter,
                           with value: String) -> String {
        let bytes = Array(source.utf8)
        return String(decoding: bytes[..<parameter.argumentStart], as: UTF8.self)
            + value + String(decoding: bytes[parameter.argumentEnd...], as: UTF8.self)
    }

    func testRealBridgeNestedControlsPreserveBytes() async throws {
        let fixtures: [(String, String, Int)] = [
            ("if-else-utf8-crlf", "// שלום café 🍒\r\nif true {\r\n\twait(11)\r\n} else {\r\n\twait(12)\r\n}\r\nwait(13)", 3),
            ("else-if", "if true { wait(11) } else if false { wait(12) } else { wait(13) }\nwait(14)\n", 4),
            ("menu", "menu(\"Pick\") { case \"A\" { wait(11) } case \"B\" { wait(12) } }\nwait(13)\n", 3),
            ("repeat", "repeat 2 { if true { wait(11) } else { wait(12) }\nwait(13) }\nwait(14)\n", 4),
            ("for", "for item in [\"a\",\"b\"] { wait(11)\ntext(item) }\nwait(12)\n", 2),
            ("if-value", "let chosen = if true { wait(11)\nyield \"a\" } else { wait(12)\nyield \"b\" }\ntext(chosen)\n", 2),
            ("repeat-value", "let values = repeat 2 { wait(11)\nyield \"a\" }\ncount(values)\n", 1),
            ("menu-value", "let chosen = menu(\"Pick\") { case \"A\" { wait(11)\nyield \"a\" } case \"B\" { wait(12)\nyield \"b\" } }\ntext(chosen)\n", 2)
        ]
        for (label, source, count) in fixtures {
            let original = try await compile(source)
            let map = try XCTUnwrap(original.previewSourceMap, label)
            XCTAssertEqual(map.version, 2, label)
            XCTAssertNil(map.document, label)
            XCTAssertNil(original.signedShortcut, label)
            let entries = map.entries.filter { $0.actionIdentifier == "is.workflow.actions.delay" }
            XCTAssertEqual(entries.count, count, label)
            let entry = try XCTUnwrap(entries.first, label)
            XCTAssertEqual(text(source, entry.callStart, entry.callEnd), "wait(11)", label)
            let parameter = try XCTUnwrap(entry.parameters.first { $0.wireKey == "WFDelayTime" }, label)
            let edit = try await CherriCompiler.editPreviewSource(
                compiled: original, actionIndex: entry.actionIndex,
                parameterKey: "WFDelayTime", newExpression: "99")
            XCTAssertTrue(edit.ok, "\(label): \(edit.error ?? "")")
            let expected = replacing(source, parameter, with: "99")
            let updated = try XCTUnwrap(edit.source, label)
            XCTAssertTrue(updated.utf8.elementsEqual(expected.utf8), label)
            let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(updated))
            let before = try NativeShortcutAction.decode(original.plist)
            let after = try NativeShortcutAction.decode(rebuilt.plist)
            XCTAssertEqual(before.map(\.identifier), after.map(\.identifier), label)
            for action in before where action.identifier == "is.workflow.actions.delay" {
                let expected = action.id == entry.actionIndex ? 99 : (action.parameters["WFDelayTime"] as? NSNumber)?.intValue
                XCTAssertEqual((after[action.id].parameters["WFDelayTime"] as? NSNumber)?.intValue, expected, label)
            }
            print("NEXT_NESTED_CASE_PASS \(label)")
        }
    }

    func testAutomaticAndLegacyKeepOriginalVersionOneBridge() async throws {
        for mode in ["auto", "legacy"] {
            let original = try await compile("wait(2)\n", mode: mode)
            let map = try XCTUnwrap(original.previewSourceMap)
            XCTAssertEqual(map.version, 1, mode)
            let entry = try XCTUnwrap(map.entries.first { $0.actionIdentifier == "is.workflow.actions.delay" })
            let edit = try await CherriCompiler.editPreviewSource(
                compiled: original, actionIndex: entry.actionIndex,
                parameterKey: "WFDelayTime", newExpression: "3")
            XCTAssertTrue(edit.ok, edit.error ?? mode)
            XCTAssertEqual(edit.source, "wait(3)\n", mode)
        }
    }

    @MainActor
    func testDocumentTransactionRebuildsBeforeSinglePublication() async throws {
        let document = CherriDocumentCompileContext(uri: "", documentID: UUID(),
                                                    revision: 7, assetRevision: 4)
        let source = "// שלום\r\nif true {\r\n\twait(11)\r\n}\r\nwait(13)\r\n"
        let original = try await compile(source, document: document)
        let map = try XCTUnwrap(original.previewSourceMap)
        XCTAssertEqual(map.document, document)
        let entry = try XCTUnwrap(map.entries.first { $0.actionIdentifier == "is.workflow.actions.delay" })
        let parameter = try XCTUnwrap(entry.parameters.first)
        let transaction = CherriPreviewEditTransaction(original: original, buildGeneration: 3, editGeneration: 5)
        var publications = 0
        let applied = try await transaction.perform(
            .actionParameter(actionIndex: entry.actionIndex, key: "WFDelayTime", value: .integer(99)),
            operations: .live, isCurrent: { true },
            publish: { source, rebuilt in
                publications += 1
                XCTAssertTrue(source.utf8.elementsEqual(self.replacing(original.sourceRequest.source, parameter, with: "99").utf8))
                XCTAssertEqual(rebuilt.sourceRequest.document?.revision, 8)
                XCTAssertEqual(rebuilt.sourceRequest.document?.assetRevision, 4)
                XCTAssertEqual(rebuilt.sourceRequest.document?.documentID, document.documentID)
                XCTAssertEqual(rebuilt.previewSourceMap?.document, rebuilt.sourceRequest.document)
                XCTAssertEqual(rebuilt.previewSourceMap?.version, 2)
            })
        XCTAssertTrue(applied)
        XCTAssertEqual(publications, 1)
    }

    @MainActor
    func testNativeParameterCardsJoinNestedOriginalCallAndApplyExpression() async throws {
        let original = try await compile("if true {\n\twait(11)\n} else {\n\twait(12)\n}\nwait(13)\n")
        let catalog = try await CherriCompiler.actionCatalog()
        let regions = NativeSourceParameterTransaction.regions(compiled: original, catalog: catalog)
        let actions = try NativeShortcutAction.decode(original.plist)
        let mapped = NativeSourceParameterTransaction.mappedRegions(compiled: original, all: regions, actions: actions)
        let entry = try XCTUnwrap(original.previewSourceMap?.entries.first { $0.actionIdentifier == "is.workflow.actions.delay" })
        let region = try XCTUnwrap(mapped[entry.actionIndex]?.first)
        let index = try NativeSourceExpressionIndex(original.sourceRequest.source)
        XCTAssertEqual(index.text(region.range), "11")
        var publications = 0
        let applied = try await NativeSourceParameterTransaction.apply(
            NativeSourceParameterEdit(compilationID: original.id, region: region,
                                      expectedExpression: "11", replacement: "23"),
            transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1),
            catalog: catalog, compile: { try await CherriCompiler.compile(request: $0) },
            isCurrent: { true }, publish: { source, rebuilt in
                publications += 1
                XCTAssertEqual(source, original.sourceRequest.source.replacingOccurrences(of: "wait(11)", with: "wait(23)"))
                let after = try NativeShortcutAction.decode(rebuilt.plist)
                XCTAssertEqual((after[entry.actionIndex].parameters["WFDelayTime"] as? NSNumber)?.intValue, 23)
            })
        XCTAssertTrue(applied)
        XCTAssertEqual(publications, 1)
    }

    func testVersionTwoStructuralDuplicateUsesOriginalSourceAndGraphProof() async throws {
        let source = "wait(9)\nif true {\n\twait(11)\n}\nwait(7)\n"
        let original = try await compile(source)
        let actions = try NativeShortcutAction.decode(original.plist)
        let group = try XCTUnwrap(actions.first {
            $0.identifier == "is.workflow.actions.conditional" && $0.controlMode == 0
        })
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(editor.canDuplicate(group.id))
        let plan = try editor.plan(.duplicate(group.id))
        let updated = try XCTUnwrap(plan.source)
        XCTAssertEqual(updated, "wait(9)\nif true {\n\twait(11)\n}\nif true {\n\twait(11)\n}\nwait(7)\n")
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(updated))
        try plan.verify(rebuilt.plist)
    }

    func testExpandedAndStaleOriginsRemainReadOnly() async throws {
        let source = "copy repeated { if true { wait(2) } }\npaste repeated\npaste repeated\nwait(3)\n"
        let original = try await compile(source)
        let map = try XCTUnwrap(original.previewSourceMap)
        XCTAssertEqual(map.entries.count, 1)
        XCTAssertEqual(text(source, map.entries[0].callStart, map.entries[0].callEnd), "wait(3)")
        let actions = try NativeShortcutAction.decode(original.plist)
        let hidden = try XCTUnwrap(actions.first { $0.identifier == "is.workflow.actions.delay" && $0.id != map.entries[0].actionIndex })
        let rejected = try await CherriCompiler.editPreviewSource(
            compiled: original, actionIndex: hidden.id, parameterKey: "WFDelayTime", newExpression: "9")
        XCTAssertFalse(rejected.ok)
        XCTAssertEqual(rejected.source, source)
        let stale = CompiledShortcut(name: original.name, actualMode: original.actualMode,
                                     plist: original.plist, signedShortcut: nil,
                                     sourceRequest: original.sourceRequest.replacingSource(source + "// changed\n"),
                                     previewSourceMap: map)
        let staleEdit = try await CherriCompiler.editPreviewSource(
            compiled: stale, actionIndex: map.entries[0].actionIndex,
            parameterKey: "WFDelayTime", newExpression: "9")
        XCTAssertFalse(staleEdit.ok)
        XCTAssertEqual(staleEdit.source, stale.sourceRequest.source)
        XCTAssertThrowsError(try NativeShortcutStructureEditor(compiled: stale))
    }
}
