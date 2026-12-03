import Foundation
import XCTest
@testable import Cherri

final class NativeShortcutStructureEditTests: XCTestCase {
    private let show = "is.workflow.actions.showresult"
    private let nothing = "is.workflow.actions.nothing"
    private let conditional = "is.workflow.actions.conditional"
    private let repeating = "is.workflow.actions.repeat.count"

    private func action(_ id: String, _ params: [String: Any] = [:]) -> [String: Any] {
        ["WFWorkflowActionIdentifier": id, "WFWorkflowActionParameters": params]
    }

    private func plist(_ actions: [[String: Any]]) throws -> Data {
        try PropertyListSerialization.data(fromPropertyList: [
            "WFWorkflowActions": actions, "WFWorkflowName": "fixture"
        ], format: .binary, options: 0)
    }

    private func origin(_ index: Int, call: String, in source: String, identifier: String? = nil) throws -> NativeShortcutStructureEditor.Origin {
        let data = Data(source.utf8)
        let range = try XCTUnwrap(data.range(of: Data(call.utf8)))
        return .init(index: index, identifier: identifier ?? show, start: range.lowerBound, end: range.upperBound)
    }

    func testV2MovePreservesUnicodeCommentsAndGeneratedNothing() throws {
        let first = "show(\"A\")", second = "show(\"B\")"
        let header = "// \u{05e9}\u{05dc}\u{05d5}\u{05dd} café\n"
        let source = header + first + " // first\n" + second + "\n"
        let data = try plist([action(show, ["Text":"A"]), action(show, ["Text":"B"]), action(nothing)])
        let editor = try NativeShortcutStructureEditor(plist: data, source: source, mode: "v2", origins: [
            origin(0, call: first, in: source), origin(1, call: second, in: source)
        ])
        XCTAssertFalse(editor.canEdit(2))
        let plan = try editor.plan(.move(0, relativeTo: 1, after: true))
        XCTAssertEqual(Array(try XCTUnwrap(plan.source).utf8), Array((header + second + "\n" + first + " // first\n").utf8))
        try plan.verify(plist([action(show, ["Text":"B"]), action(show, ["Text":"A"]), action(nothing)]))
        XCTAssertThrowsError(try plan.verify(data))
        XCTAssertThrowsError(try editor.plan(.move(0, relativeTo: 2, after: true)))
        XCTAssertThrowsError(try editor.plan(.remove(2)))
    }

    func testDuplicateAndRemovePreserveOtherWireValues() throws {
        let source = "show(\"A\")\nshow(\"B\")\n"
        let a = action(show, ["Text":"A"]), b = action(show, ["Text":"B"])
        let editor = try NativeShortcutStructureEditor(plist: plist([a,b,action(nothing)]), source: source, mode: "v2", origins: [
            origin(0, call: "show(\"A\")", in: source), origin(1, call: "show(\"B\")", in: source)
        ])
        let duplicate = try editor.plan(.duplicate(0))
        XCTAssertEqual(duplicate.source, "show(\"A\")\nshow(\"A\")\nshow(\"B\")\n")
        try duplicate.verify(plist([a,a,b,action(nothing)]))
        let remove = try editor.plan(.remove(0))
        XCTAssertEqual(remove.source, "show(\"B\")\n")
        try remove.verify(plist([b,action(nothing)]))
    }

    func testAssignmentAndInlineMultipleCallsAreNotWholeCalls() throws {
        let source = "let x = show(\"A\")\nshow(\"B\"); show(\"C\")\nshow(\"D\")"
        let data = try plist(["A","B","C","D"].map { action(show, ["Text":$0]) })
        let editor = try NativeShortcutStructureEditor(plist: data, source: source, mode: "v2", origins: [
            origin(0, call: "show(\"A\")", in: source), origin(1, call: "show(\"B\")", in: source),
            origin(2, call: "show(\"C\")", in: source), origin(3, call: "show(\"D\")", in: source)
        ])
        for i in 0..<3 { XCTAssertFalse(editor.canEdit(i), "ambiguous source \(i)") }
        XCTAssertTrue(editor.canEdit(3), "A complete terminal call may lack a final newline")
    }

    func testNestedLegacyGroupMovesAtomicallyAndCrossBranchFails() throws {
        let start = action(conditional, ["GroupingIdentifier":"a", "WFControlFlowMode":0])
        let middle = action(conditional, ["GroupingIdentifier":"a", "WFControlFlowMode":1])
        let end = action(conditional, ["GroupingIdentifier":"a", "WFControlFlowMode":2])
        let loop = action(repeating, ["GroupingIdentifier":"b", "WFControlFlowMode":0])
        let loopEnd = action(repeating, ["GroupingIdentifier":"b", "WFControlFlowMode":2])
        let one = action(show, ["Text":"one"]), two = action(show, ["Text":"two"])
        let last = action(show, ["Text":"last"])
        let group = [start,loop,one,loopEnd,middle,two,end]
        let editor = try NativeShortcutStructureEditor(plist: plist(group + [last]), source: "", mode: "legacy", origins: [])
        XCTAssertTrue(editor.canEdit(0))
        XCTAssertFalse(editor.canEdit(4))
        XCTAssertFalse(editor.canEdit(6))
        XCTAssertThrowsError(try editor.plan(.move(2, relativeTo: 5, after: true)))
        XCTAssertThrowsError(try editor.plan(.move(0, relativeTo: 2, after: true)))
        let plan = try editor.plan(.move(0, relativeTo: 7, after: true))
        XCTAssertNil(plan.source)
        try plan.verify(plist([last] + group))
    }

    func testNativeReferencesAreRemappedOnlyToTheirCorrespondingAction() throws {
        let old = UUID().uuidString, replacement = UUID().uuidString
        let producer = action(show, ["UUID":old,"Text":"A"])
        let consumer = action(show, ["Text":["OutputUUID":old]])
        let other = action(show, ["Text":"B"])
        let editor = try NativeShortcutStructureEditor(plist: plist([producer,consumer,other]), source: "", mode: "legacy", origins: [])
        XCTAssertFalse(editor.canDuplicate(0))
        XCTAssertThrowsError(try editor.plan(.remove(0)))
        XCTAssertThrowsError(try editor.plan(.move(0, relativeTo: 1, after: true)))
        let plan = try editor.plan(.move(2, relativeTo: 0, after: false))
        try plan.verify(plist([other,action(show,["UUID":replacement,"Text":"A"]),action(show,["Text":["OutputUUID":replacement]])]))
        XCTAssertThrowsError(try plan.verify(plist([other,producer,action(show,["Text":["OutputUUID":replacement]])])))
    }

    func testGraphComparisonDoesNotConflateFalseAndZero() throws {
        let editor = try NativeShortcutStructureEditor(plist: plist([action(show,["Text":false]),action(show,["Text":"B"])]), source: "", mode: "legacy", origins: [])
        let plan = try editor.plan(.move(1, relativeTo: 0, after: false))
        XCTAssertThrowsError(try plan.verify(plist([action(show,["Text":"B"]),action(show,["Text":0])])))
    }

    func testMoveTerminalCallPreservesNoFinalNewline() throws {
        let source = "show(\"A\")\r\nshow(\"B\")"
        let a = action(show, ["Text":"A"]), b = action(show, ["Text":"B"])
        let editor = try NativeShortcutStructureEditor(plist: plist([a,b]), source: source, mode: "v2", origins: [
            origin(0, call: "show(\"A\")", in: source), origin(1, call: "show(\"B\")", in: source)
        ])
        let plan = try editor.plan(.move(1, relativeTo: 0, after: false))
        XCTAssertEqual(plan.source, "show(\"B\")\r\nshow(\"A\")")
        try plan.verify(plist([b,a]))
    }

    func testV2CompleteGroupWithElseAndQuotedBraces() throws {
        let source = "show(\"before\")\nif (true) { // {\n\tshow(\"{one}\")\n} else {\n\tshow(\"two\")\n}\nshow(\"after\")\n"
        let first = action(show, ["Text":"before"])
        let last = action(show, ["Text":"after"])
        let group = [
            action(conditional, ["GroupingIdentifier":"g", "WFControlFlowMode":0]),
            action(show, ["Text":"{one}"]),
            action(conditional, ["GroupingIdentifier":"g", "WFControlFlowMode":1]),
            action(show, ["Text":"two"]),
            action(conditional, ["GroupingIdentifier":"g", "WFControlFlowMode":2])
        ]
        let editor = try NativeShortcutStructureEditor(plist: plist([first]+group+[last]), source: source, mode: "v2", origins: [
            origin(0, call: "show(\"before\")", in: source),
            origin(2, call: "show(\"{one}\")", in: source),
            origin(4, call: "show(\"two\")", in: source),
            origin(6, call: "show(\"after\")", in: source)
        ])
        XCTAssertTrue(editor.canEdit(1))
        let moved = try editor.plan(.move(1, relativeTo: 0, after: false))
        XCTAssertEqual(moved.source, "if (true) { // {\n\tshow(\"{one}\")\n} else {\n\tshow(\"two\")\n}\nshow(\"before\")\nshow(\"after\")\n")
        try moved.verify(plist(group+[first,last]))
        XCTAssertThrowsError(try editor.plan(.move(2, relativeTo: 4, after: false)))
    }

    func testAmbiguousSameKindNestedGroupIsReadOnly() throws {
        let source = "if true {\n\tif true {\n\t\tshow(\"A\")\n\t}\n}\nshow(\"B\")\n"
        let rows = [
            action(conditional,["GroupingIdentifier":"outer","WFControlFlowMode":0]),
            action(conditional,["GroupingIdentifier":"inner","WFControlFlowMode":0]),
            action(show,["Text":"A"]),
            action(conditional,["GroupingIdentifier":"inner","WFControlFlowMode":2]),
            action(conditional,["GroupingIdentifier":"outer","WFControlFlowMode":2]),
            action(show,["Text":"B"])
        ]
        let editor = try NativeShortcutStructureEditor(plist: plist(rows), source: source, mode: "v2", origins: [
            origin(2, call: "show(\"A\")", in: source), origin(5, call: "show(\"B\")", in: source)
        ])
        XCTAssertFalse(editor.canEdit(0))
        XCTAssertFalse(editor.canEdit(1))
    }

    @MainActor
    func testActualV2CompleteIfGroupRebuild() async throws {
        let source = "wait(9)\nif (true) {\n\twait(1)\n}\nwait(7)\n"
        let compiled = try await CherriCompiler.compile(source: source, name: "NativeIfReorder", mode: "v2")
        let rows = try NativeShortcutAction.decode(compiled.plist)
        let group = try XCTUnwrap(rows.first { $0.identifier == conditional && $0.controlMode == 0 })
        let target = try XCTUnwrap(compiled.previewSourceMap?.entries.first { $0.actionIdentifier == "is.workflow.actions.delay" })
        let planner = try NativeShortcutStructureEditor(compiled: compiled)
        print("STRUCTURE_NATIVE_ROWS", rows.map { "\($0.id):\($0.identifier):\($0.controlMode.map(String.init) ?? "-")" })
        print("STRUCTURE_NATIVE_MAP", compiled.previewSourceMap?.entries.map { "\($0.actionIndex):\($0.callStart)..<\($0.callEnd)" } ?? [])
        XCTAssertTrue(planner.canEdit(group.id))
        let tx = CherriPreviewEditTransaction(original: compiled, buildGeneration: 1, editGeneration: 1)
        var resultSource: String?
        let published = try await NativeShortcutStructureEditor.apply(
            .move(group.id, relativeTo: target.actionIndex, after: false),
            transaction: tx, operations: .live, isCurrent: { true },
            publish: { source, _ in resultSource = source }
        )
        XCTAssertTrue(published)
        XCTAssertEqual(resultSource, "if (true) {\n\twait(1)\n}\nwait(9)\nwait(7)\n")
    }

    @MainActor
    func testActualV2CompilerMoveAndStaleGuard() async throws {
        let source = "// preserved comment\nwait(1)\nwait(2)\n"
        let compiled = try await CherriCompiler.compile(source: source, name: "NativeReorder", mode: "v2")
        let entries = try XCTUnwrap(compiled.previewSourceMap).entries.filter {
            $0.actionIdentifier == "is.workflow.actions.delay"
        }
        XCTAssertEqual(entries.count, 2)
        guard entries.count == 2 else { return }
        let operation = NativeStructureOperation.move(entries[0].actionIndex, relativeTo: entries[1].actionIndex, after: true)
        let tx = CherriPreviewEditTransaction(original: compiled, buildGeneration: 1, editGeneration: 1)
        var publications = 0
        let rejected = try await NativeShortcutStructureEditor.apply(operation, transaction: tx, operations: .live,
                                                                     isCurrent: { false }, publish: { _, _ in publications += 1 })
        XCTAssertFalse(rejected)
        XCTAssertEqual(publications, 0)
        let published = try await NativeShortcutStructureEditor.apply(operation, transaction: tx, operations: .live,
                                                                      isCurrent: { true }, publish: { updated, result in
            publications += 1
            XCTAssertEqual(updated, "// preserved comment\nwait(2)\nwait(1)\n")
            XCTAssertEqual(result.actualMode, "v2")
        })
        XCTAssertTrue(published)
        XCTAssertEqual(publications, 1)
    }
}
