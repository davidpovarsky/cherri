import XCTest
@testable import Cherri

/// Empty-group provenance is supplied by the original compiler, including at
/// document boundaries. Tests recompile real source and verify the whole graph.
@MainActor
final class CherriNativeControlOriginBridgeTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: CherriEditorBuildRequest(
            source: source, mode: "v2", name: "NativeControlOrigin"))
    }

    private func call(_ spelling: String, in compiled: CompiledShortcut) throws -> Int {
        let bytes = Array(compiled.sourceRequest.source.utf8)
        let entries = try XCTUnwrap(compiled.previewSourceMap).entries.filter {
            $0.callStart >= 0 && $0.callStart < $0.callEnd && $0.callEnd <= bytes.count &&
                bytes[$0.callStart..<$0.callEnd].elementsEqual(spelling.utf8)
        }
        XCTAssertEqual(entries.count, 1)
        return try XCTUnwrap(entries.first).actionIndex
    }

    private func groups(_ compiled: CompiledShortcut) throws -> [NativeShortcutAction] {
        try NativeShortcutAction.decode(compiled.plist).filter { $0.controlMode == 0 }
    }

    private func verify(_ plan: NativeShortcutStructureEditor.Plan, original: CompiledShortcut,
                        expected: String) async throws -> CompiledShortcut {
        let source = try XCTUnwrap(plan.source)
        XCTAssertTrue(source.utf8.elementsEqual(expected.utf8))
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(source))
        try plan.verify(rebuilt.plist)
        XCTAssertEqual(plan.identityOrder.count, try NativeShortcutAction.decode(rebuilt.plist).count)
        return rebuilt
    }

    func testOnlyPayloadMovesOutAndBackIntoEmptyIfAtDocumentStart() async throws {
        let source = "if true {\nshow(\"שלום דוד\")\n}"
        let original = try await compile(source)
        let opener = try XCTUnwrap(groups(original).first).id
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let out = try editor.plan(.moveTo(call("show(\"שלום דוד\")", in: original), boundary: .after(opener)))
        let empty = try await verify(out, original: original, expected: "if true {\n}\nshow(\"שלום דוד\")")
        let emptyOpener = try XCTUnwrap(groups(empty).first).id
        let emptyEditor = try NativeShortcutStructureEditor(compiled: empty)
        XCTAssertTrue(emptyEditor.canEdit(emptyOpener), "The original control origin must survive losing its last child")
        let boundary = try XCTUnwrap(emptyEditor.insertionBoundary(at: emptyOpener, after: true))
        let back = try emptyEditor.plan(.moveTo(call("show(\"שלום דוד\")", in: empty), boundary: boundary))
        _ = try await verify(back, original: empty, expected: source)
    }

    func testEmptyWholeRepeatAcceptsDropWithOnlyRightSourceAnchor() async throws {
        let original = try await compile("repeat 2 {\n}\nshow(\"move\")\n")
        let opener = try XCTUnwrap(groups(original).first).id
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(editor.canEdit(opener))
        let plan = try editor.plan(.moveTo(call("show(\"move\")", in: original), boundary: .inside(opener, branch: 0, atEnd: true)))
        _ = try await verify(plan, original: original, expected: "repeat 2 {\nshow(\"move\")\n}\n")
    }

    func testEmptyWholeRepeatEachAcceptsDropWithoutInventingItemBinding() async throws {
        let original = try await compile("for _ in [\"א\"] {\n}\nshow(\"move\")")
        let opener = try XCTUnwrap(groups(original).first).id
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(editor.canEdit(opener))
        let plan = try editor.plan(.moveTo(call("show(\"move\")", in: original), boundary: .inside(opener, branch: 0, atEnd: false)))
        _ = try await verify(plan, original: original, expected: "for _ in [\"א\"] {\nshow(\"move\")\n}")
    }

    func testEntirelyEmptyMenuAcceptsDropIntoExactChoice() async throws {
        let original = try await compile("menu(\"בחר\") {\ncase \"א\" {\n}\ncase \"ב\" {\n}\n}\nshow(\"move\")\n")
        let opener = try XCTUnwrap(groups(original).first).id
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(editor.canEdit(opener))
        let plan = try editor.plan(.moveTo(call("show(\"move\")", in: original), boundary: .inside(opener, branch: 2, atEnd: false)))
        _ = try await verify(plan, original: original,
                             expected: "menu(\"בחר\") {\ncase \"א\" {\n}\ncase \"ב\" {\nshow(\"move\")\n}\n}\n")
    }

    func testGeneratedEmptyCopyControlCannotBorrowSurroundingAnchors() async throws {
        let source = "wait(1)\ncopy copied {\n  if true {\n  }\n}\npaste copied\nwait(2)\n"
        let compiled = try await compile(source)
        let generated = try XCTUnwrap(groups(compiled).first).id
        let editor = try NativeShortcutStructureEditor(compiled: compiled)
        XCTAssertFalse(editor.canEdit(generated))
        XCTAssertNil(editor.insertionBoundary(at: generated, after: true))
        XCTAssertThrowsError(try editor.plan(.remove(generated)))
        XCTAssertEqual(compiled.sourceRequest.source, source)
    }

    func testElseEndAndGeneratedHeaderValuesHaveNoIndependentOrigins() async throws {
        let compiled = try await compile("if true {\n} else {\n}\n")
        let actions = try NativeShortcutAction.decode(compiled.plist)
        let editor = try NativeShortcutStructureEditor(compiled: compiled)
        for action in actions {
            if action.controlMode == 0 {
                XCTAssertTrue(editor.canEdit(action.id))
            } else {
                XCTAssertFalse(editor.canEdit(action.id))
            }
        }
    }

    func testDistinctEmptyConditionsRetainTheirActualSourceAndGraph() async throws {
        let source = "if true {\n}\nif false {\n}"
        let compiled = try await compile(source)
        let originalGroups = try groups(compiled)
        XCTAssertEqual(originalGroups.count, 2)
        let editor = try NativeShortcutStructureEditor(compiled: compiled)
        let plan = try editor.plan(.moveTo(originalGroups[0].id, boundary: .after(originalGroups[1].id)))
        _ = try await verify(plan, original: compiled, expected: "if false {\n}\nif true {\n}")
    }
}
