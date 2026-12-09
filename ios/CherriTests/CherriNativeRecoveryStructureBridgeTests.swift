import XCTest
@testable import Cherri

/// Original compiler/C bridge acceptance for structural source plans. These
/// assertions are separate from the full-app gesture and focus acceptance.
@MainActor
final class CherriNativeRecoveryStructureBridgeTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: CherriEditorBuildRequest(
            source: source, mode: "v2", name: "NativeRecoveryStructure"))
    }

    private func call(_ spelling: String, in compiled: CompiledShortcut) throws -> Int {
        let bytes = Array(compiled.sourceRequest.source.utf8)
        let map = try XCTUnwrap(compiled.previewSourceMap)
        let entries = map.entries.filter {
            $0.callStart >= 0 && $0.callStart < $0.callEnd && $0.callEnd <= bytes.count &&
                bytes[$0.callStart..<$0.callEnd].elementsEqual(spelling.utf8)
        }
        XCTAssertEqual(entries.count, 1)
        return try XCTUnwrap(entries.first).actionIndex
    }

    private func group(in compiled: CompiledShortcut) throws -> Int {
        try XCTUnwrap(NativeShortcutAction.decode(compiled.plist).first { $0.controlMode == 0 }).id
    }

    private func verify(_ plan: NativeShortcutStructureEditor.Plan,
                        original: CompiledShortcut, expected: String) async throws -> CompiledShortcut {
        let source = try XCTUnwrap(plan.source)
        XCTAssertTrue(source.utf8.elementsEqual(expected.utf8), "Every authored byte and EOF policy must be retained")
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(source))
        try plan.verify(rebuilt.plist)
        XCTAssertEqual(plan.identityOrder.count, try NativeShortcutAction.decode(rebuilt.plist).count)
        let retained = plan.identityOrder.compactMap { $0 }
        XCTAssertEqual(Set(retained).count, retained.count, "Do not assign one retained card identity to two actions")
        XCTAssertNil(rebuilt.signedShortcut)
        return rebuilt
    }

    private func wrap(_ source: String, spelling: String,
                      wrapper: NativeStructureWrapping.Wrapper, expected: String) async throws {
        let original = try await compile(source)
        let index = try call(spelling, in: original)
        XCTAssertTrue(try NativeShortcutStructureEditor(compiled: original).canEdit(index))
        let template = try await CherriCompiler.compile(
            request: NativeStructureWrapping.templateRequest(for: original, wrapper: wrapper))
        let plan = try NativeStructureWrapping.plan(original: original, actionIndex: index,
                                                    wrapper: wrapper, compiledTemplate: template)
        _ = try await verify(plan, original: original, expected: expected)
        XCTAssertTrue(plan.identityOrder.contains(index))
    }

    func testOwnerHebrewShowWithoutFinalNewlineWrapsInIf() async throws {
        try await wrap("show(\"שלום דוד\")", spelling: "show(\"שלום דוד\")", wrapper: .conditional(true),
                       expected: "if true {\nshow(\"שלום דוד\")\n}")
    }

    func testOwnerHebrewShowWithFinalNewlineWrapsInRepeat() async throws {
        try await wrap("show(\"שלום דוד\")\n", spelling: "show(\"שלום דוד\")", wrapper: .repeatCount(3),
                       expected: "repeat 3 {\nshow(\"שלום דוד\")\n}\n")
    }

    func testEmptyTextRemainsAnEditableAuthoredAction() async throws {
        try await wrap("show(\"\")", spelling: "show(\"\")", wrapper: .conditional(false),
                       expected: "if false {\nshow(\"\")\n}")
        let original = try await compile("show(\"\")")
        let index = try call("show(\"\")", in: original)
        let entry = try XCTUnwrap(original.previewSourceMap?.entries.first { $0.actionIndex == index })
        XCTAssertNotNil(entry.statement)
        XCTAssertEqual(entry.parameters.map(\.wireKey), ["Text"])
    }

    func testMultilineUnicodeCallPreservesAllSourceBytes() async throws {
        let call = "show(\n  \"שָׁלוֹם 👩‍💻\\nsecond\"\n)"
        try await wrap(call, spelling: call, wrapper: .repeatCount(2), expected: "repeat 2 {\n" + call + "\n}")
    }

    func testNoArgumentClipboardActionHasStructuralOrigin() async throws {
        try await wrap("getClipboard()", spelling: "getClipboard()", wrapper: .repeatCount(2),
                       expected: "repeat 2 {\ngetClipboard()\n}")
    }

    func testBindingMoveRetainsDeclarationPrefixAndIdentity() async throws {
        let source = "let message = text(\"שלום\")\nwait(1)"
        let original = try await compile(source)
        let index = try call("text(\"שלום\")", in: original)
        let target = try call("wait(1)", in: original)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(editor.canEdit(index))
        let plan = try editor.plan(.moveTo(index, boundary: .after(target)))
        let rebuilt = try await verify(plan, original: original, expected: "wait(1)\nlet message = text(\"שלום\")")
        let newIndex = try call("text(\"שלום\")", in: rebuilt)
        XCTAssertEqual(plan.identityOrder[newIndex], index)
    }

    func testReferenceStatementMovesWithoutChangingProducerAndRejectsUnsafeWrap() async throws {
        let source = "let message = text(\"שלום\")\nshow(message)\nwait(1)\n"
        let original = try await compile(source)
        let index = try call("show(message)", in: original)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(editor.canEdit(index))
        let plan = try editor.plan(.moveTo(index, boundary: .after(call("wait(1)", in: original))))
        _ = try await verify(plan, original: original,
                             expected: "let message = text(\"שלום\")\nwait(1)\nshow(message)\n")
        // The mapped text producer above is a valid capture (also exercised by
        // CherriDominatingInputStructureBridgeTests). Keep the rejection oracle
        // on a lowered producer without the required authored-input proof.
        let unprovedSource = "let matches = containsText(\"abc\", text: \"a\")\nshow(matches)\n"
        let unproved = try await compile(unprovedSource)
        let unprovedIndex = try call("show(matches)", in: unproved)
        XCTAssertTrue(try NativeShortcutStructureEditor(compiled: unproved).canEdit(unprovedIndex))
        let template = try await CherriCompiler.compile(
            request: NativeStructureWrapping.templateRequest(for: unproved, wrapper: .conditional(true)))
        XCTAssertThrowsError(try NativeStructureWrapping.plan(
            original: unproved, actionIndex: unprovedIndex, wrapper: .conditional(true), compiledTemplate: template))
        XCTAssertEqual(unproved.sourceRequest.source, unprovedSource)
        XCTAssertEqual(original.sourceRequest.source, source)
    }

    func testGeneratedNestedInputMovesWithItsAuthoredStatementOnly() async throws {
        let source = "show(text(\"שלום\"))"
        let original = try await compile(source)
        let index = try call(source, in: original)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let generated = try NativeShortcutAction.decode(original.plist).filter {
            $0.identifier == "is.workflow.actions.gettext"
        }
        XCTAssertFalse(generated.isEmpty)
        for action in generated { XCTAssertFalse(editor.canEdit(action.id)) }
        XCTAssertTrue(editor.canEdit(index))
        try await wrap(source, spelling: source, wrapper: .conditional(true),
                       expected: "if true {\n" + source + "\n}")
    }

    func testShowWrapsInMenuWithExactHebrewChoiceAndEOF() async throws {
        let source = "show(\"שלום דוד\")"
        let original = try await compile(source)
        let configuration = NativeMenuWrapping.Configuration(prompt: "בחר", choices: ["א", "ב"], selectedChoice: 1)
        let template = try await CherriCompiler.compile(request: NativeMenuWrapping.templateRequest(
            for: original, configuration: configuration))
        let plan = try NativeMenuWrapping.plan(original: original, actionIndex: call(source, in: original),
                                               configuration: configuration, compiledTemplate: template)
        _ = try await verify(plan, original: original,
                             expected: "menu(\"בחר\") {\ncase \"א\" {\nnothing()\n}\ncase \"ב\" {\n" + source + "\n}\n}")
    }

    func testGroupHeaderDropEntersFirstBranchAndEndDropLeavesGroup() async throws {
        let source = "show(\"move\")\nif true {\nshow(\"inside\")\n}\n"
        let original = try await compile(source)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let opener = try group(in: original)
        let boundary = try XCTUnwrap(editor.insertionBoundary(at: opener, after: true))
        XCTAssertEqual(boundary, .inside(opener, branch: 0, atEnd: false))
        let moved = try editor.plan(.moveTo(call("show(\"move\")", in: original), boundary: boundary))
        let inside = try await verify(moved, original: original,
                                     expected: "if true {\nshow(\"move\")\nshow(\"inside\")\n}\n")
        let insideEditor = try NativeShortcutStructureEditor(compiled: inside)
        let end = try XCTUnwrap(NativeShortcutAction.decode(inside.plist).first { $0.controlMode == 2 }).id
        let outside = try XCTUnwrap(insideEditor.insertionBoundary(at: end, after: true))
        let returned = try insideEditor.plan(.moveTo(call("show(\"move\")", in: inside), boundary: outside))
        _ = try await verify(returned, original: inside,
                             expected: "if true {\nshow(\"inside\")\n}\nshow(\"move\")\n")
    }

    func testEmptyElseBranchAcceptsPreciseDrop() async throws {
        let source = "show(\"move\")\nif true {\nshow(\"inside\")\n} else {\n}\n"
        let original = try await compile(source)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let opener = try group(in: original)
        let plan = try editor.plan(.moveTo(call("show(\"move\")", in: original),
                                           boundary: .inside(opener, branch: 1, atEnd: false)))
        _ = try await verify(plan, original: original,
                             expected: "if true {\nshow(\"inside\")\n} else {\nshow(\"move\")\n}\n")
    }

    func testMoveWholeShowGroupKeepsGeneratedHeaderAndCardIdentity() async throws {
        let source = "if true {\nshow(\"inside\")\n}\nshow(\"outside\")\n"
        let original = try await compile(source)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let plan = try editor.plan(.moveTo(group(in: original), boundary: .after(call("show(\"outside\")", in: original))))
        _ = try await verify(plan, original: original,
                             expected: "show(\"outside\")\nif true {\nshow(\"inside\")\n}\n")
        XCTAssertEqual(Set(plan.identityOrder.compactMap { $0 }), Set(try NativeShortcutAction.decode(original.plist).indices))
    }

    func testDeleteShowRemovesExactSourceAndPreservesRemainingIdentity() async throws {
        let original = try await compile("show(\"delete\")\nshow(\"keep\")")
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let removed = try call("show(\"delete\")", in: original)
        let kept = try call("show(\"keep\")", in: original)
        let plan = try editor.plan(.remove(removed))
        let rebuilt = try await verify(plan, original: original, expected: "show(\"keep\")")
        XCTAssertFalse(plan.identityOrder.contains(removed))
        XCTAssertEqual(plan.identityOrder[try call("show(\"keep\")", in: rebuilt)], kept)
    }

    func testDuplicateShowAssignsFreshIdentityOnlyToNewCopy() async throws {
        let original = try await compile("show(\"שלום\")")
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let index = try call("show(\"שלום\")", in: original)
        XCTAssertTrue(editor.canDuplicate(index))
        let plan = try editor.plan(.duplicate(index))
        _ = try await verify(plan, original: original, expected: "show(\"שלום\")\nshow(\"שלום\")")
        XCTAssertEqual(plan.identityOrder.filter { $0 == nil }.count, 1)
        XCTAssertEqual(plan.identityOrder.filter { $0 == index }.count, 1)
    }

    func testShowWrapsInRepeatEachWithEditableHebrewItems() async throws {
        let source = "show(\"שלום דוד\")"
        let original = try await compile(source)
        let items = ["א", "ב"]
        let template = try await CherriCompiler.compile(request: NativeRepeatEachWrapping.templateRequest(
            for: original, items: items))
        let plan = try NativeRepeatEachWrapping.plan(original: original, actionIndex: call(source, in: original),
                                                     items: items, compiledTemplate: template)
        _ = try await verify(plan, original: original,
                             expected: "for _ in [\"א\", \"ב\"] {\n" + source + "\n}")
        XCTAssertEqual(plan.identityOrder.filter { $0 == nil }.count, 3)
    }

    func testRepeatEachNeverShadowsAnExistingSourceName() async throws {
        let source = "let cherriRepeatItem = text(\"existing\")\nshow(\"inside\")"
        let original = try await compile(source)
        let items = ["one"]
        let template = try await CherriCompiler.compile(request: NativeRepeatEachWrapping.templateRequest(
            for: original, items: items))
        let plan = try NativeRepeatEachWrapping.plan(original: original, actionIndex: call("show(\"inside\")", in: original),
                                                     items: items, compiledTemplate: template)
        _ = try await verify(plan, original: original,
                             expected: "let cherriRepeatItem = text(\"existing\")\nfor _ in [\"one\"] {\nshow(\"inside\")\n}")
    }

    func testRepeatEachRejectsInvalidListBeforeCompilerRequest() async throws {
        let original = try await compile("show(\"inside\")")
        XCTAssertThrowsError(try NativeRepeatEachWrapping.templateRequest(for: original, items: []))
        XCTAssertThrowsError(try NativeRepeatEachWrapping.templateRequest(for: original, items: Array(repeating: "one", count: 65)))
        XCTAssertThrowsError(try NativeRepeatEachWrapping.templateRequest(for: original, items: [String(repeating: "x", count: 4097)]))
    }

    func testWholeDiscardRepeatEachMovesIntoAndOutOfConditional() async throws {
        let region = "for _ in [\"A\", \"ב\"] {\n  show(\"item\")\n}\n"
        let source = region + "if true {\n  show(\"other\")\n}\n"
        let original = try await compile(source)
        let groups = try NativeShortcutAction.decode(original.plist).filter { $0.controlMode == 0 }
        XCTAssertEqual(groups.count, 2)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let moveIn = try editor.plan(.moveTo(groups[0].id, boundary: .inside(groups[1].id, branch: 0, atEnd: false)))
        let inside = try await verify(moveIn, original: original,
                                     expected: "if true {\n" + region + "  show(\"other\")\n}\n")
        let nestedGroups = try NativeShortcutAction.decode(inside.plist).filter { $0.controlMode == 0 }
        XCTAssertEqual(nestedGroups.count, 2)
        let nestedEditor = try NativeShortcutStructureEditor(compiled: inside)
        let moveOut = try nestedEditor.plan(.moveTo(nestedGroups[1].id, boundary: .after(nestedGroups[0].id)))
        _ = try await verify(moveOut, original: inside,
                             expected: "if true {\n  show(\"other\")\n}\n" + region)
    }

    func testShowMovesIntoAndOutOfDiscardRepeatEach() async throws {
        let source = "show(\"move\")\nfor _ in [\"A\"] {\n  show(\"inside\")\n}\n"
        let original = try await compile(source)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let plan = try editor.plan(.moveTo(call("show(\"move\")", in: original),
                                          boundary: .inside(group(in: original), branch: 0, atEnd: false)))
        let inside = try await verify(plan, original: original,
                                     expected: "for _ in [\"A\"] {\nshow(\"move\")\n  show(\"inside\")\n}\n")
        let nested = try NativeShortcutStructureEditor(compiled: inside)
        let outside = try nested.plan(.moveTo(call("show(\"move\")", in: inside), boundary: .after(group(in: inside))))
        _ = try await verify(outside, original: inside,
                             expected: "for _ in [\"A\"] {\n  show(\"inside\")\n}\nshow(\"move\")\n")
    }

    func testSyntheticNothingRemainsProtected() async throws {
        let original = try await compile("show(\"שלום\")")
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let nothing = try XCTUnwrap(NativeShortcutAction.decode(original.plist).last)
        XCTAssertEqual(nothing.identifier, "is.workflow.actions.nothing")
        XCTAssertFalse(editor.canEdit(nothing.id))
        XCTAssertNil(editor.insertionBoundary(at: nothing.id, after: true))
    }
}
