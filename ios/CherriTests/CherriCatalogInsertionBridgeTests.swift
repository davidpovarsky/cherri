import XCTest
@testable import Cherri

/// Original compiler verification of inserted catalog source and retained action
/// identity. Real palette gestures are separate UI acceptance requirements.
@MainActor
final class CherriCatalogInsertionBridgeTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: .init(source: source, mode: "v2", name: "CatalogInsertion"))
    }

    private func call(_ spelling: String, in compiled: CompiledShortcut) throws -> Int {
        let bytes = Array(compiled.sourceRequest.source.utf8)
        let entries = try XCTUnwrap(compiled.previewSourceMap).entries.filter {
            $0.callStart >= 0 && $0.callStart < $0.callEnd && $0.callEnd <= bytes.count
                && bytes[$0.callStart..<$0.callEnd].elementsEqual(spelling.utf8)
        }
        XCTAssertEqual(entries.count, 1)
        return try XCTUnwrap(entries.first).actionIndex
    }

    @discardableResult
    private func verify(_ plan: NativeShortcutStructureEditor.InsertionPlan,
                        original: CompiledShortcut, expected: String) async throws -> CompiledShortcut {
        XCTAssertTrue(plan.source.utf8.elementsEqual(expected.utf8), "Preserve source bytes, literal text and EOF policy")
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(plan.source))
        try plan.verify(rebuilt.plist)
        let identities = try plan.identityOrder(for: rebuilt.plist)
        let oldCount = try NativeShortcutAction.decode(original.plist).count
        XCTAssertEqual(identities.count, try NativeShortcutAction.decode(rebuilt.plist).count)
        XCTAssertEqual(identities.compactMap { $0 }, Array(0..<oldCount), "Every existing identity remains in order exactly once")
        return rebuilt
    }

    func testAppendPreservesUnicodeAndBothEOFPolicies() async throws {
        for source in ["show(\"שָׁלוֹם 👩‍💻\")", "show(\"שָׁלוֹם 👩‍💻\")\n"] {
            let original = try await compile(source)
            let plan = try NativeShortcutStructureEditor(compiled: original).planInsertion("wait(2)", boundary: .end)
            let expected = source.hasSuffix("\n") ? source + "wait(2)\n" : source + "\nwait(2)"
            let rebuilt = try await verify(plan, original: original, expected: expected)
            let identities = try plan.identityOrder(for: rebuilt.plist)
            XCTAssertEqual(try XCTUnwrap(identities.last), try NativeShortcutAction.decode(original.plist).count - 1,
                           "The terminal Nothing identity stays terminal")
        }
    }

    func testAppendDoesNotReassignAnAuthoredNothingToANewFallthroughBoundary() async throws {
        let original = try await compile("wait(1)\nnothing()")
        let authoredNothing = try call("nothing()", in: original)
        let plan = try NativeShortcutStructureEditor(compiled: original).planInsertion("wait(2)", boundary: .end)
        let rebuilt = try await verify(plan, original: original, expected: "wait(1)\nnothing()\nwait(2)")
        let identities = try plan.identityOrder(for: rebuilt.plist)
        XCTAssertEqual(identities[authoredNothing], authoredNothing)
        XCTAssertNil(try XCTUnwrap(identities.last), "A newly emitted fallthrough Nothing gets a new identity")
    }

    func testInsertAtExactBoundaryPreservesCRLFAndComments() async throws {
        let source = "show(\"first\")\r\n// keep this comment\r\nwait(3)\r\n"
        let original = try await compile(source)
        let target = try call("wait(3)", in: original)
        let plan = try NativeShortcutStructureEditor(compiled: original)
            .planInsertion("show(\"שניים\")", boundary: .before(target))
        _ = try await verify(plan, original: original,
            expected: "show(\"first\")\r\n// keep this comment\r\nshow(\"שניים\")\r\nwait(3)\r\n")
    }

    func testInsertionWithinExistingBranchUsesItsIndentAndPreservesSuffix() async throws {
        let original = try await compile("if true {\n\twait(1)\n}\nwait(3)")
        let opener = try XCTUnwrap(NativeShortcutAction.decode(original.plist).first { $0.controlMode == 0 }).id
        let plan = try NativeShortcutStructureEditor(compiled: original)
            .planInsertion("show(\"inside\")", boundary: .inside(opener, branch: 0, atEnd: false))
        _ = try await verify(plan, original: original,
            expected: "if true {\n\tshow(\"inside\")\n\twait(1)\n}\nwait(3)")
    }

    func testInsertionIntoEmptyBranchPreservesOuterGroup() async throws {
        let original = try await compile("if true {\n}\nwait(3)")
        let opener = try XCTUnwrap(NativeShortcutAction.decode(original.plist).first { $0.controlMode == 0 }).id
        let plan = try NativeShortcutStructureEditor(compiled: original)
            .planInsertion("wait(2)", boundary: .inside(opener, branch: 0, atEnd: true))
        _ = try await verify(plan, original: original, expected: "if true {\n    wait(2)\n}\nwait(3)")
    }

    func testMultilineSnippetAndEscapedUnicodeLiteralRemainExact() async throws {
        let snippet = "show(\n  \"שָׁלוֹם 👩‍💻\\nsecond\"\n)"
        let original = try await compile("wait(3)")
        let target = try call("wait(3)", in: original)
        let plan = try NativeShortcutStructureEditor(compiled: original).planInsertion(snippet, boundary: .before(target))
        _ = try await verify(plan, original: original, expected: snippet + "\nwait(3)")
    }

    func testInsertedGroupMayRenumberOnlyProvenGeneratedNumberNames() async throws {
        let source = "if true {\n  wait(1)\n}\nwait(3)"
        let original = try await compile(source)
        let opener = try XCTUnwrap(NativeShortcutAction.decode(original.plist).first { $0.controlMode == 0 }).id
        let snippet = "if false {\n  wait(2)\n}"
        let plan = try NativeShortcutStructureEditor(compiled: original).planInsertion(snippet, boundary: .before(opener))
        _ = try await verify(plan, original: original, expected: snippet + "\n" + source)
    }

    func testChangedRetainedActionCannotPassInsertionVerification() async throws {
        let original = try await compile("wait(1)\nwait(3)")
        let target = try call("wait(3)", in: original)
        let plan = try NativeShortcutStructureEditor(compiled: original).planInsertion("wait(2)", boundary: .before(target))
        let rebuilt = try await verify(plan, original: original, expected: "wait(1)\nwait(2)\nwait(3)")
        var root = try XCTUnwrap(PropertyListSerialization.propertyList(from: rebuilt.plist, format: nil) as? [String: Any])
        var actions = try XCTUnwrap(root["WFWorkflowActions"] as? [[String: Any]])
        actions[0]["WFWorkflowActionIdentifier"] = "is.workflow.actions.vibrate"
        root["WFWorkflowActions"] = actions
        let tampered = try PropertyListSerialization.data(fromPropertyList: root, format: .binary, options: 0)
        XCTAssertThrowsError(try plan.verify(tampered))
        XCTAssertThrowsError(try plan.identityOrder(for: tampered))
    }

    func testUnmappedBoundaryAndUnauthenticatedSourceCannotInsert() async throws {
        let original = try await compile("wait(1)")
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let sentinel = try XCTUnwrap(NativeShortcutAction.decode(original.plist).last).id
        XCTAssertThrowsError(try editor.planInsertion("wait(2)", boundary: .before(sentinel)))
        XCTAssertThrowsError(try editor.planInsertion("", boundary: .end))
        XCTAssertThrowsError(try editor.planInsertion("wait(2)\0", boundary: .end))
        let lowLevel = try NativeShortcutStructureEditor(plist: original.plist,
            source: original.sourceRequest.source, mode: "v2", origins: [])
        XCTAssertThrowsError(try lowLevel.planInsertion("wait(2)", boundary: .end))
    }
}
