import Foundation
import XCTest
@testable import Cherri

/// Function ownership grants parameter editing only. The production structural
/// editor must preserve that restriction before its existing graph proof.
@MainActor
final class NativeFunctionStructureBoundaryTests: XCTestCase {
    private func owned(_ compiled: CompiledShortcut) throws -> [CherriPreviewSourceMap.Entry] {
        let map = try XCTUnwrap(compiled.previewSourceMap)
        XCTAssertEqual(map.version, 3)
        let entries = try map.entries.filter { try FunctionSourceTestSupport.owner($0) != nil }
        XCTAssertFalse(entries.isEmpty, "Actual compiler fixture must contain function origins")
        return entries
    }

    func testEveryActualFunctionCallIsStructurallyReadOnly() async throws {
        let fixtures: [(String, String)] = [
            ("direct", "function helper() -> Void {\nwait(11)\nwait(12)\n}\nhelper()\nwait(9)\n"),
            ("if", "function helper() -> Void {\nif true { wait(11) } else { wait(12) }\n}\nhelper()\nwait(9)\n"),
            ("repeat", "function helper() -> Void {\nrepeat 2 { wait(11) }\n}\nhelper()\nwait(9)\n"),
            ("menu", "function helper() -> Void {\nmenu(\"Pick\") { case \"A\" { wait(11) } case \"B\" { wait(12) } }\n}\nhelper()\nwait(9)\n")
        ]
        for (label, source) in fixtures {
            let compiled = try await FunctionSourceTestSupport.compile(source, name: "FunctionStructure-" + label)
            let entries = try owned(compiled)
            let editor = try NativeShortcutStructureEditor(compiled: compiled)
            for entry in entries {
                XCTAssertFalse(editor.canEdit(entry.actionIndex), label)
                XCTAssertFalse(editor.canDuplicate(entry.actionIndex), label)
                XCTAssertNil(editor.neighbor(of: entry.actionIndex, after: true), label)
                XCTAssertNil(editor.neighbor(of: entry.actionIndex, after: false), label)
                XCTAssertThrowsError(try editor.plan(.remove(entry.actionIndex)), label)
                XCTAssertThrowsError(try editor.plan(.duplicate(entry.actionIndex)), label)
            }
            try FunctionSourceTestSupport.record("structure-" + label, compiled)
            print("NEXT_FUNCTION_STRUCTURE_BARRIER_PASS \(label)")
        }
    }

    func testContainingActualNativeGroupsCannotMoveOrDuplicateFunctionBodies() async throws {
        let source = "function helper() -> Void {\nif true { repeat 2 { wait(11) } }\n}\nhelper()\nwait(9)\n"
        let compiled = try await FunctionSourceTestSupport.compile(source, name: "FunctionContainingGroups")
        let entries = try owned(compiled)
        let actions = try NativeShortcutAction.decode(compiled.plist)
        let editor = try NativeShortcutStructureEditor(compiled: compiled)
        var stack: [Int] = [], containing = Set<Int>()
        for action in actions {
            if action.controlMode == 0 { stack.append(action.id) }
            if entries.contains(where: { $0.actionIndex == action.id }) { containing.formUnion(stack) }
            if action.controlMode == 2 { _ = stack.popLast() }
        }
        XCTAssertTrue(stack.isEmpty)
        XCTAssertFalse(containing.isEmpty)
        for index in containing {
            XCTAssertFalse(editor.canEdit(index))
            XCTAssertFalse(editor.canDuplicate(index))
            XCTAssertThrowsError(try editor.plan(.remove(index)))
            XCTAssertThrowsError(try editor.plan(.duplicate(index)))
        }
        try FunctionSourceTestSupport.record("structure-containing-groups", compiled)
    }

    func testIndependentMainBodyDuplicationKeepsStrictOriginalGraphProof() async throws {
        let source = "function helper() -> Void { wait(11) }\nhelper()\nwait(9)\nwait(7)\n"
        let compiled = try await FunctionSourceTestSupport.compile(source, name: "FunctionIndependentMain")
        _ = try owned(compiled)
        let map = try XCTUnwrap(compiled.previewSourceMap)
        let entry = try XCTUnwrap(map.entries.first {
            FunctionSourceTestSupport.text(source, $0.callStart..<$0.callEnd) == "wait(9)"
        })
        XCTAssertNil(try FunctionSourceTestSupport.owner(entry))
        let editor = try NativeShortcutStructureEditor(compiled: compiled)
        XCTAssertTrue(editor.canDuplicate(entry.actionIndex))
        let plan = try editor.plan(.duplicate(entry.actionIndex))
        let updated = try XCTUnwrap(plan.source)
        XCTAssertEqual(Data(updated.utf8), Data(source.replacingOccurrences(of: "wait(9)\n", with: "wait(9)\nwait(9)\n").utf8))
        let rebuilt = try await CherriCompiler.compile(request: compiled.sourceRequest.replacingSource(updated))
        try plan.verify(rebuilt.plist)
        try FunctionSourceTestSupport.record("main-duplicate-original", compiled)
        try FunctionSourceTestSupport.record("main-duplicate-rebuilt", rebuilt)
    }

    func testStructuralConsumerRejectsInvalidFunctionEnvelopeAndOldVersionOwners() async throws {
        let source = "// שלום 🍒\nfunction helper() -> Void { wait(11) }\nhelper()\nwait(9)\n"
        let compiled = try await FunctionSourceTestSupport.compile(source, name: "FunctionInvalidBounds")
        let entry = try XCTUnwrap(owned(compiled).first)
        let map = try XCTUnwrap(compiled.previewSourceMap)
        let selected = try XCTUnwrap(map.entries.firstIndex { $0.actionIndex == entry.actionIndex })
        for label in ["negative", "utf8-split", "outside-source", "outside-call", "old-version"] {
            let bad = try FunctionSourceTestSupport.replacingMap(compiled) { value in
                var entries = try XCTUnwrap(value["entries"] as? [[String: Any]])
                var owner = try XCTUnwrap(entries[selected]["function"] as? [String: Any])
                switch label {
                case "negative": owner["declarationStart"] = -1
                case "utf8-split": owner["declarationStart"] = 4
                case "outside-source": owner["declarationEnd"] = source.utf8.count + 1
                case "outside-call": owner["declarationEnd"] = entry.callEnd - 1
                case "old-version": value["version"] = 2
                default: XCTFail("Unknown fixture")
                }
                entries[selected]["function"] = owner
                value["entries"] = entries
            }
            XCTAssertThrowsError(try NativeShortcutStructureEditor(compiled: bad), label)
        }
    }

    func testOriginalMapTwoTopLevelStructuralContractStillWorks() async throws {
        let source = "wait(9)\nwait(7)\n"
        let (compiled, _) = try FunctionSourceTestSupport.explicit(source, name: "FunctionOldStructural", version: 2)
        let map = try XCTUnwrap(compiled.previewSourceMap)
        XCTAssertEqual(map.version, 2)
        XCTAssertTrue(try map.entries.allSatisfy { try FunctionSourceTestSupport.owner($0) == nil })
        let entry = try XCTUnwrap(map.entries.first)
        let editor = try NativeShortcutStructureEditor(compiled: compiled)
        XCTAssertTrue(editor.canDuplicate(entry.actionIndex))
        let plan = try editor.plan(.duplicate(entry.actionIndex))
        let updated = try XCTUnwrap(plan.source)
        XCTAssertEqual(updated, "wait(9)\nwait(9)\nwait(7)\n")
        let rebuilt = try await CherriCompiler.compile(request: compiled.sourceRequest.replacingSource(updated))
        try plan.verify(rebuilt.plist)
        try FunctionSourceTestSupport.record("old-structure-original", compiled)
        try FunctionSourceTestSupport.record("old-structure-rebuilt", rebuilt)
    }
}
