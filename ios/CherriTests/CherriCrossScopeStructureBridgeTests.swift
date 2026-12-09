import XCTest
@testable import Cherri

/// Every fixture is compiled by the original Swift bridge and original C
/// archive. Assertions compare authored bytes and the entire rebuilt graph.
final class CherriCrossScopeStructureBridgeTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: CherriEditorBuildRequest(
            source: source, mode: "v2", name: "NEXTCrossScope"))
    }

    private func call(_ spelling: String, in compiled: CompiledShortcut) throws -> Int {
        let source = Array(compiled.sourceRequest.source.utf8)
        let map = try XCTUnwrap(compiled.previewSourceMap)
        XCTAssertEqual(map.version, 3)
        let matches = map.entries.filter {
            $0.callStart >= 0 && $0.callEnd <= source.count &&
            String(decoding: source[$0.callStart..<$0.callEnd], as: UTF8.self) == spelling
        }
        XCTAssertEqual(matches.count, 1, "The original map must identify exactly one authored call")
        return try XCTUnwrap(matches.first).actionIndex
    }

    private func group(_ ordinal: Int, in compiled: CompiledShortcut) throws -> Int {
        let groups = try NativeShortcutAction.decode(compiled.plist).filter { $0.controlMode == 0 }
        guard groups.indices.contains(ordinal) else {
            XCTFail("Missing actual compiled control group")
            throw NativeStructureError.invalidGraph
        }
        return groups[ordinal].id
    }

    private func moved(_ original: CompiledShortcut, index: Int, target: Int,
                       after: Bool, expected: String) async throws {
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(editor.canEdit(index))
        XCTAssertTrue(editor.canEdit(target))
        print("NEXT_CROSS_SCOPE_ORIGINAL " + original.plist.base64EncodedString())
        let plan = try editor.plan(.move(index, relativeTo: target, after: after))
        let source = try XCTUnwrap(plan.source)
        XCTAssertTrue(source.utf8.elementsEqual(expected.utf8),
                      "Move exactly the authored region; keep every other source byte")
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(source))
        do { try plan.verify(rebuilt.plist) } catch {
            for (name, data) in [("original", original.plist), ("expected", plan.candidatePlist), ("rebuilt", rebuilt.plist)] {
                let attachment = XCTAttachment(data: data, uniformTypeIdentifier: "com.apple.property-list")
                attachment.name = "Cross-scope graph " + name
                attachment.lifetime = .keepAlways
                add(attachment)
                print("NEXT_CROSS_SCOPE_PLIST " + name + " " + data.base64EncodedString())
            }
            throw error
        }
        XCTAssertEqual(rebuilt.previewSourceMap?.version, 3)
        XCTAssertNil(rebuilt.signedShortcut)
        XCTAssertEqual(try NativeShortcutAction.decode(original.plist).count,
                       try NativeShortcutAction.decode(rebuilt.plist).count)
    }

    func testRootActionMovesIntoConditionalBranch() async throws {
        let source = "wait(9)\nif true {\n  wait(11)\n  wait(12)\n}\nwait(7)\n"
        let original = try await compile(source)
        try await moved(original, index: call("wait(9)", in: original),
                        target: call("wait(11)", in: original), after: true,
                        expected: "if true {\n  wait(11)\nwait(9)\n  wait(12)\n}\nwait(7)\n")
    }

    func testNestedActionMovesOutsideConditional() async throws {
        let source = "wait(9)\nif true {\n  wait(11)\n  wait(12)\n}\nwait(7)\n"
        let original = try await compile(source)
        try await moved(original, index: call("wait(11)", in: original),
                        target: call("wait(7)", in: original), after: false,
                        expected: "wait(9)\nif true {\n  wait(12)\n}\n  wait(11)\nwait(7)\n")
    }

    func testActionMovesBetweenConditionalArms() async throws {
        let source = "if true {\n  wait(11)\n  wait(12)\n} else {\n  wait(21)\n}\nwait(7)\n"
        let original = try await compile(source)
        try await moved(original, index: call("wait(11)", in: original),
                        target: call("wait(21)", in: original), after: true,
                        expected: "if true {\n  wait(12)\n} else {\n  wait(21)\n  wait(11)\n}\nwait(7)\n")
    }

    func testActionMovesBetweenMenuCases() async throws {
        let source = "menu(\"Pick\") {\ncase \"A\" {\n  wait(11)\n  wait(12)\n}\ncase \"B\" {\n  wait(21)\n}\n}\nwait(7)\n"
        let original = try await compile(source)
        try await moved(original, index: call("wait(11)", in: original),
                        target: call("wait(21)", in: original), after: true,
                        expected: "menu(\"Pick\") {\ncase \"A\" {\n  wait(12)\n}\ncase \"B\" {\n  wait(21)\n  wait(11)\n}\n}\nwait(7)\n")
    }

    func testWholeRepeatMovesIntoConditionalBranch() async throws {
        let region = "repeat 2 {\n  wait(31)\n}\n"
        let source = region + "if true {\n  wait(11)\n  wait(12)\n}\nwait(7)\n"
        let original = try await compile(source)
        try await moved(original, index: group(0, in: original),
                        target: call("wait(11)", in: original), after: true,
                        expected: "if true {\n  wait(11)\n" + region + "  wait(12)\n}\nwait(7)\n")
    }

    func testWholeIfMovesIntoOtherIfWithProvenHeaderNames() async throws {
        let first = "if true {\n  wait(11)\n}\n"
        let source = "wait(9)\n" + first + "if false {\n  wait(21)\n  wait(22)\n}\nwait(7)\n"
        let original = try await compile(source)
        try await moved(original, index: group(0, in: original),
                        target: call("wait(21)", in: original), after: false,
                        expected: "wait(9)\nif false {\n" + first + "  wait(21)\n  wait(22)\n}\nwait(7)\n")
    }

    func testWholeNestedIfMovesOutsideRepeat() async throws {
        let region = "\tif true {\n\t\twait(11)\n\t}\n"
        let source = "wait(9)\nrepeat 2 {\n" + region + "\twait(12)\n}\nwait(7)\n"
        let original = try await compile(source)
        try await moved(original, index: group(1, in: original),
                        target: call("wait(7)", in: original), after: false,
                        expected: "wait(9)\nrepeat 2 {\n\twait(12)\n}\n" + region + "wait(7)\n")
    }

    func testMovePreservesUnicodeCRLFCommentAndMissingFinalNewline() async throws {
        let region = "wait(9) // שלום café 🍒\r\n"
        let source = "// keep 🍒\r\n" + region + "repeat 2 {\r\n\twait(11)\r\n}\r\nwait(7)"
        let original = try await compile(source)
        try await moved(original, index: call("wait(9)", in: original),
                        target: call("wait(11)", in: original), after: true,
                        expected: "// keep 🍒\r\nrepeat 2 {\r\n\twait(11)\r\n" + region + "}\r\nwait(7)")
    }

    func testExternalOutputDependencyRemainsClosedToCrossScopeMove() async throws {
        // Source/native order alone is insufficient: the outer If owns this
        // producer, so moving the inner If into Repeat would escape its scope.
        let source = "if true {\n  let message = text(\"outside\")\n  if true {\n    text(message)\n    wait(11)\n  }\n}\nrepeat 2 {\n  wait(21)\n}\nwait(7)\n"
        let original = try await compile(source)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let index = try group(1, in: original)
        XCTAssertTrue(editor.canEdit(index))
        XCTAssertTrue(editor.canEdit(try call("wait(21)", in: original)))
        XCTAssertThrowsError(try editor.plan(.move(index, relativeTo: call("wait(21)", in: original), after: false)))
        XCTAssertEqual(original.sourceRequest.source, source)
    }

    func testDominatingExternalOutputAllowsWholeGroupCrossScopeMove() async throws {
        // Keep the original global-producer fixture as a positive full-graph
        // check for the explicitly supported dominating-input contract.
        let source = "let message = text(\"outside\")\nif true {\n  text(message)\n  wait(11)\n}\nrepeat 2 {\n  wait(21)\n}\nwait(7)\n"
        let original = try await compile(source)
        try await moved(original, index: group(0, in: original),
                        target: call("wait(21)", in: original), after: false,
                        expected: "let message = text(\"outside\")\nrepeat 2 {\nif true {\n  text(message)\n  wait(11)\n}\n  wait(21)\n}\nwait(7)\n")
        XCTAssertEqual(original.sourceRequest.source, source)
    }

    func testContextBoundForItemRemainsClosedToCrossScopeMove() async throws {
        let source = "for item in [\"a\",\"b\"] {\n  text(item)\n  wait(11)\n}\nif true {\n  wait(21)\n}\nwait(7)\n"
        let original = try await compile(source)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let index = try group(0, in: original)
        XCTAssertTrue(editor.canEdit(index))
        XCTAssertThrowsError(try editor.plan(.move(index, relativeTo: call("wait(21)", in: original), after: false)))
        XCTAssertEqual(original.sourceRequest.source, source)
    }

    func testUnmappedImplicitPreviousConsumerOutsideRegionIsRejected() async throws {
        let region = "repeat 1 {\n  wait(9)\n  text(\"producer\")\n}\n"
        let source = region + "native.action(\"is.workflow.actions.gettext\", {})\nif true {\n  wait(11)\n  wait(12)\n}\nwait(7)\n"
        let original = try await compile(source)
        let actions = try NativeShortcutAction.decode(original.plist)
        let implicit = actions.filter {
            $0.identifier == "is.workflow.actions.gettext" &&
            $0.parameters["WFTextActionText"] == nil && $0.parameters["WFInput"] == nil
        }
        XCTAssertEqual(implicit.count, 1, "The actual compiler must retain the omitted-input consumer")
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let index = try group(0, in: original)
        XCTAssertTrue(editor.canEdit(index))
        XCTAssertThrowsError(try editor.plan(.move(index, relativeTo: call("wait(11)", in: original), after: false)))
    }

    func testWholeMenuMovesIntoConditionalBranch() async throws {
        let region = "menu(\"Pick\") {\ncase \"A\" {\n  wait(31)\n}\ncase \"B\" {\n  wait(32)\n}\n}\n"
        let source = region + "if true {\n  wait(11)\n}\nwait(7)\n"
        let original = try await compile(source)
        try await moved(original, index: group(0, in: original),
                        target: call("wait(11)", in: original), after: true,
                        expected: "if true {\n  wait(11)\n" + region + "}\nwait(7)\n")
    }

    func testOverlappingParentAndChildDropRemainsRejected() async throws {
        let original = try await compile("if true {\n  wait(11)\n  wait(12)\n}\nwait(7)\n")
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertThrowsError(try editor.plan(.move(group(0, in: original),
                                                     relativeTo: call("wait(11)", in: original), after: false)))
    }

    func testLegacyGraphOnlyCallerCannotAuthorizeCrossScopeSourceEdit() async throws {
        let original = try await compile("wait(9)\nif true {\n  wait(11)\n}\nwait(7)\n")
        let editor = try NativeShortcutStructureEditor(plist: original.plist,
                                                      source: original.sourceRequest.source,
                                                      mode: "legacy", origins: [])
        XCTAssertThrowsError(try editor.plan(.move(call("wait(9)", in: original),
                                                     relativeTo: call("wait(11)", in: original), after: true)))
    }

    func testExistingSameScopeMoveStillUsesExactGraphProof() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        try await moved(original, index: call("wait(9)", in: original),
                        target: call("wait(7)", in: original), after: true,
                        expected: "wait(7)\nwait(9)\n")
    }

    func testOutsideDelayOutputCannotRelayChangedImplicitPrevious() async throws {
        let relay = "33333333-3333-4333-8333-333333333333"
        let source = """
        repeat 1 {
          wait(9)
          text("7")
        }
        native.action("is.workflow.actions.delay", {"WFDelayTime": 1, "UUID": "\(relay)"})
        native.action("is.workflow.actions.delay", {"WFDelayTime": {"WFSerializationType": "WFTextTokenAttachment", "Value": {"Type": "ActionOutput", "OutputUUID": "\(relay)"}}})
        repeat 2 {
          wait(11)
          wait(12)
        }
        wait(7)

        """
        let original = try await compile(source)
        let actions = try NativeShortcutAction.decode(original.plist)
        let relayAction = try XCTUnwrap(actions.first { $0.parameters["UUID"] as? String == relay })
        XCTAssertEqual(relayAction.identifier, "is.workflow.actions.delay")
        let consumer = try XCTUnwrap(actions.first {
            let wrapper = $0.parameters["WFDelayTime"] as? [String: Any]
            let value = wrapper?["Value"] as? [String: Any]
            return value?["OutputUUID"] as? String == relay
        })
        XCTAssertEqual(consumer.identifier, "is.workflow.actions.delay")
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let index = try group(0, in: original)
        XCTAssertTrue(editor.canEdit(index))
        XCTAssertThrowsError(try editor.plan(.move(index, relativeTo: call("wait(11)", in: original), after: false)))
        XCTAssertEqual(original.sourceRequest.source, source)
    }
}
