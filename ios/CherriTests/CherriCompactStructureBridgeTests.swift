import XCTest
@testable import Cherri

/// Original Swift bridge, original Go C archive, original source maps and strict
/// whole-graph verification. No synthetic compiler response or plist fixture.
final class CherriCompactStructureBridgeTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: CherriEditorBuildRequest(
            source: source, mode: "v2", name: "NEXTCompactStructure"))
    }
    private func duplicate(_ region: String, prefix: String = "wait(9)\n",
                           suffix: String = "wait(7)\n") async throws {
        let source = prefix + region + suffix
        let original = try await compile(source)
        XCTAssertEqual(original.previewSourceMap?.version, 3)
        let actions = try NativeShortcutAction.decode(original.plist)
        let group = try XCTUnwrap(actions.first { $0.controlMode == 0 })
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(editor.canDuplicate(group.id), "Missing original-source group: \(region)")
        let plan = try editor.plan(.duplicate(group.id))
        let updated = try XCTUnwrap(plan.source)
        XCTAssertTrue(updated.utf8.elementsEqual((prefix + region + region + suffix).utf8),
                      "Every authored byte outside insertion must remain unchanged")
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(updated))
        do { try plan.verify(rebuilt.plist) } catch {
            for (name, data) in [("original", original.plist), ("expected", plan.candidatePlist), ("rebuilt", rebuilt.plist)] {
                let attachment = XCTAttachment(data: data, uniformTypeIdentifier: "com.apple.property-list")
                attachment.name = "Compact graph " + name
                attachment.lifetime = .keepAlways
                add(attachment)
                print("NEXT_COMPACT_PLIST " + name + " " + data.base64EncodedString())
            }
            throw error
        }
        XCTAssertEqual(rebuilt.previewSourceMap?.version, 3)
        print("NEXT_COMPACT_GRAPH_PASS \(region.debugDescription)")
    }
    func testActualUIInlineIfFixture() async throws {
        try await duplicate("if true { wait(11) }\n", prefix: "// Preserve this comment\nwait(9)\n")
    }
    func testInlineIfElse() async throws {
        try await duplicate("if true { wait(11) } else { wait(12) }\n")
    }
    func testInlineElseIfChain() async throws {
        try await duplicate("if true { wait(11) } else if false { wait(12) } else { wait(13) }\n")
    }
    func testInlineRepeatWithNestedIf() async throws {
        try await duplicate("repeat 2 { if true { wait(11) } else { wait(12) }\nwait(13) }\n")
    }
    func testInlineFor() async throws {
        try await duplicate("for item in [\"a\",\"b\"] { wait(11)\ntext(item) }\n")
    }
    func testInlineMenu() async throws {
        try await duplicate("menu(\"Pick\") { case \"A\" { wait(11) } case \"B\" { wait(12) } }\n")
    }
    func testMixedOpening() async throws {
        try await duplicate("if true { wait(11)\n\twait(12)\n}\n")
    }
    func testMixedClosing() async throws {
        try await duplicate("if true {\n\twait(11) }\n")
    }
    func testUnicodeCRLFPreservesAuthoredBytes() async throws {
        try await duplicate("if true { wait(11) } // שלום 🍒\r\n",
                            prefix: "// café\r\nwait(9)\r\n", suffix: "wait(7)\r\n")
    }
    func testInlineGroupRemovalUsesFullGraphProof() async throws {
        let source = "wait(9)\nif true { wait(11) }\nwait(7)\n"
        let original = try await compile(source)
        let actions = try NativeShortcutAction.decode(original.plist)
        let group = try XCTUnwrap(actions.first { $0.controlMode == 0 })
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let plan = try editor.plan(.remove(group.id))
        XCTAssertEqual(plan.source, "wait(9)\nwait(7)\n")
        let rebuilt = try await compile(try XCTUnwrap(plan.source))
        try plan.verify(rebuilt.plist)
    }
    func testInlineGroupMoveUsesFullGraphProof() async throws {
        let source = "wait(9)\nif true { wait(11) }\nwait(7)\n"
        let original = try await compile(source)
        let actions = try NativeShortcutAction.decode(original.plist)
        let group = try XCTUnwrap(actions.first { $0.controlMode == 0 })
        let target = try XCTUnwrap(actions.first)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let plan = try editor.plan(.move(group.id, relativeTo: target.id, after: false))
        XCTAssertEqual(plan.source, "if true { wait(11) }\nwait(9)\nwait(7)\n")
        let rebuilt = try await compile(try XCTUnwrap(plan.source))
        try plan.verify(rebuilt.plist)
    }
    func testSameLineIndependentGroupsRemainReadOnly() async throws {
        let original = try await compile("wait(9)\nif true { wait(11) } if false { wait(12) }\nwait(7)\n")
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let actions = try NativeShortcutAction.decode(original.plist)
        let groups = actions.filter { $0.controlMode == 0 }
        XCTAssertEqual(groups.count, 2)
        for group in groups {
            XCTAssertFalse(editor.canDuplicate(group.id))
            XCTAssertThrowsError(try editor.plan(.duplicate(group.id)))
        }
    }

    func testNestedHeadersPreserveOrdinaryNumberText() async throws {
        try await duplicate("repeat 2 { if true { text(\"Number1\")\nwait(11) }\ntext(\"Number\") }\n")
    }
    func testIncompleteGlobalHeaderOwnershipKeepsStrictProof() async throws {
        let prefix = "if true { wait(1) } if false { wait(2) }\n"
        let region = "repeat 2 { if true { wait(11) } }\n"
        let suffix = "wait(7)\n"
        let original = try await compile(prefix + region + suffix)
        let actions = try NativeShortcutAction.decode(original.plist)
        let group = try XCTUnwrap(actions.first { $0.identifier == "is.workflow.actions.repeat.count" && $0.controlMode == 0 })
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let plan = try editor.plan(.duplicate(group.id))
        XCTAssertEqual(plan.source, prefix + region + region + suffix)
        let rebuilt = try await compile(try XCTUnwrap(plan.source))
        // Independently uneditable headers outside the source-owned envelope
        // cannot authorize guessed global name rebasing.
        XCTAssertThrowsError(try plan.verify(rebuilt.plist))
        XCTAssertEqual(original.sourceRequest.source, prefix + region + suffix)
    }
    func testCompactFinalLinePreservesMissingNewline() async throws {
        let source = "wait(9)\nif true { wait(11) }"
        let original = try await compile(source)
        let actions = try NativeShortcutAction.decode(original.plist)
        let group = try XCTUnwrap(actions.first { $0.controlMode == 0 })
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let plan = try editor.plan(.duplicate(group.id))
        XCTAssertEqual(plan.source, "wait(9)\nif true { wait(11) }\nif true { wait(11) }")
        let rebuilt = try await compile(try XCTUnwrap(plan.source))
        try plan.verify(rebuilt.plist)
    }
}
