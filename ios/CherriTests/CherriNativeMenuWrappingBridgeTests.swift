import XCTest
import CryptoKit
@testable import Cherri

/// Actual original Swift/C compilations and complete native graph comparison.
/// No Shortcut/provider execution and no app UI acceptance is implied.
@MainActor
final class CherriNativeMenuWrappingBridgeTests: XCTestCase {
    typealias Configuration = NativeMenuWrapping.Configuration

    private func compile(_ source: String, mode: String = "v2") async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: .init(
            source: source, mode: mode, name: "NEXTNativeMenuWrapping"))
    }

    private func call(_ spelling: String, in compiled: CompiledShortcut) throws -> Int {
        let bytes = Array(compiled.sourceRequest.source.utf8)
        let map = try XCTUnwrap(compiled.previewSourceMap)
        let matches = map.entries.filter {
            $0.callStart >= 0 && $0.callStart < $0.callEnd && $0.callEnd <= bytes.count &&
            bytes[$0.callStart..<$0.callEnd].elementsEqual(spelling.utf8)
        }
        XCTAssertEqual(matches.count, 1)
        return try XCTUnwrap(matches.first).actionIndex
    }

    private func group(in compiled: CompiledShortcut) throws -> Int {
        try XCTUnwrap(NativeShortcutAction.decode(compiled.plist).first { $0.controlMode == 0 }).id
    }

    private func plan(_ original: CompiledShortcut, index: Int, configuration: Configuration)
        async throws -> NativeShortcutStructureEditor.Plan {
        let template = try await CherriCompiler.compile(
            request: NativeMenuWrapping.templateRequest(for: original, configuration: configuration))
        return try NativeMenuWrapping.plan(original: original, actionIndex: index,
                                          configuration: configuration, compiledTemplate: template)
    }

    private func check(_ source: String, configuration: Configuration,
                       spelling: String? = nil, expected: String) async throws {
        let original = try await compile(source)
        let index = try spelling.map { try call($0, in: original) } ?? group(in: original)
        let proposed = try await plan(original, index: index, configuration: configuration)
        let updated = try XCTUnwrap(proposed.source)
        XCTAssertTrue(updated.utf8.elementsEqual(expected.utf8), "Original source bytes must survive")
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(updated))
        do { try proposed.verify(rebuilt.plist) } catch {
            for (name, data) in [("original", original.plist), ("expected", proposed.candidatePlist),
                                 ("rebuilt", rebuilt.plist)] {
                let attachment = XCTAttachment(data: data, uniformTypeIdentifier: "com.apple.property-list")
                attachment.name = "Menu wrapping " + name
                attachment.lifetime = .keepAlways
                add(attachment)
                print("NEXT_MENU_WRAPPING_PLIST " + name + " " + data.base64EncodedString())
            }
            throw error
        }
        XCTAssertEqual(rebuilt.actualMode, "v2")
        XCTAssertEqual(rebuilt.previewSourceMap?.version, 3)
        XCTAssertNil(rebuilt.signedShortcut)
        XCTAssertEqual(try NativeShortcutAction.decode(rebuilt.plist).count,
                       try NativeShortcutAction.decode(original.plist).count + 2 * configuration.choices.count + 1)
        XCTAssertTrue(original.sourceRequest.source.utf8.elementsEqual(source.utf8))
    }

    private var twoChoices: Configuration {
        .init(prompt: "Pick", choices: ["Keep", "Other"], selectedChoice: 0)
    }

    func testRootActionInFirstMenuChoice() async throws {
        try await check("wait(9)\nwait(7)\n", configuration: twoChoices, spelling: "wait(9)",
                        expected: "menu(\"Pick\") {\ncase \"Keep\" {\nwait(9)\n}\ncase \"Other\" {\nnothing()\n}\n}\nwait(7)\n")
    }

    func testRootActionInMiddleMenuChoice() async throws {
        let config = Configuration(prompt: "Pick", choices: ["Before", "Keep", "After"], selectedChoice: 1)
        try await check("wait(9)\nwait(7)\n", configuration: config, spelling: "wait(9)",
                        expected: "menu(\"Pick\") {\ncase \"Before\" {\nnothing()\n}\ncase \"Keep\" {\nwait(9)\n}\ncase \"After\" {\nnothing()\n}\n}\nwait(7)\n")
    }

    func testRootActionInLastMenuChoice() async throws {
        let config = Configuration(prompt: "Pick", choices: ["Before", "Keep"], selectedChoice: 1)
        try await check("wait(9)\nwait(7)\n", configuration: config, spelling: "wait(9)",
                        expected: "menu(\"Pick\") {\ncase \"Before\" {\nnothing()\n}\ncase \"Keep\" {\nwait(9)\n}\n}\nwait(7)\n")
    }

    func testOneChoiceAndTerminalEOFRemainExact() async throws {
        try await check("wait(9)", configuration: .init(prompt: "", choices: ["Keep"], selectedChoice: 0),
                        spelling: "wait(9)", expected: "menu(\"\") {\ncase \"Keep\" {\nwait(9)\n}\n}")
    }

    func testNestedIndentCRLFCommentsAndEOFRemainExact() async throws {
        let source = "// שלום 🍒\r\nrepeat 2 {\r\n\twait(9) // unchanged\r\n\twait(8)\r\n}\r\nwait(7)"
        let expected = "// שלום 🍒\r\nrepeat 2 {\r\n\tmenu(\"Pick\") {\r\n\tcase \"Keep\" {\r\n\twait(9) // unchanged\r\n\t}\r\n\tcase \"Other\" {\r\n\tnothing()\r\n\t}\r\n\t}\r\n\twait(8)\r\n}\r\nwait(7)"
        try await check(source, configuration: twoChoices, spelling: "wait(9)", expected: expected)
    }

    func testWholeConditionalAndOriginalNumberOwnersRemainExact() async throws {
        let region = "if true { wait(11) } else { wait(12) } // keep\n"
        try await check("wait(9)\n" + region + "if false { wait(21) }\nwait(7)\n",
                        configuration: .init(prompt: "Pick", choices: ["Keep"], selectedChoice: 0),
                        expected: "wait(9)\nmenu(\"Pick\") {\ncase \"Keep\" {\n" + region + "}\n}\nif false { wait(21) }\nwait(7)\n")
    }

    func testWholeMenuKeepsEveryOriginalChoiceAndBranch() async throws {
        let region = "menu(\"Old\") { case \"A\" { wait(11) } case \"B\" { wait(12) } }\n"
        try await check("wait(9)\n" + region + "wait(7)\n",
                        configuration: .init(prompt: "New", choices: ["Keep"], selectedChoice: 0),
                        expected: "wait(9)\nmenu(\"New\") {\ncase \"Keep\" {\n" + region + "}\n}\nwait(7)\n")
    }

    func testWholeRepeatKeepsInternalProducerEdgesAndEscapedBody() async throws {
        let region = "repeat 2 {\n  let message = text(\"inside\\nשלום 🍒\")\n  text(message)\n  wait(11)\n}\n"
        try await check("wait(9)\n" + region + "wait(7)\n",
                        configuration: .init(prompt: "Pick", choices: ["Keep"], selectedChoice: 0),
                        expected: "wait(9)\nmenu(\"Pick\") {\ncase \"Keep\" {\n" + region + "}\n}\nwait(7)\n")
    }

    func testLiteralPromptAndChoiceCannotInjectSource() async throws {
        let config = Configuration(prompt: "בחירה \"🍒\"\nnext\\path",
                                   choices: ["}\ncase \"injected\"", "בטל"], selectedChoice: 0)
        try await check("wait(9)\nwait(7)\n", configuration: config, spelling: "wait(9)",
                        expected: "menu(\"בחירה \\\"🍒\\\"\\nnext\\\\path\") {\ncase \"}\\ncase \\\"injected\\\"\" {\nwait(9)\n}\ncase \"בטל\" {\nnothing()\n}\n}\nwait(7)\n")
    }

    func testCanonicallyEquivalentChoiceBytesRemainDistinct() async throws {
        let composed = "é", decomposed = "e\u{301}"
        let config = Configuration(prompt: "Unicode", choices: [composed, decomposed], selectedChoice: 1)
        try await check("wait(9)\n", configuration: config, spelling: "wait(9)",
                        expected: "menu(\"Unicode\") {\ncase \"é\" {\nnothing()\n}\ncase \"e\u{301}\" {\nwait(9)\n}\n}\n")
    }

    func testInvalidConfigurationIsRejectedBeforeTemplateRequest() async throws {
        let original = try await compile("wait(9)\n")
        let invalid: [Configuration] = [
            .init(prompt: "", choices: [], selectedChoice: 0),
            .init(prompt: "", choices: ["A"], selectedChoice: -1),
            .init(prompt: "", choices: ["A"], selectedChoice: 1),
            .init(prompt: "", choices: ["A", "A"], selectedChoice: 0),
            .init(prompt: "", choices: (0..<65).map(String.init), selectedChoice: 0),
            .init(prompt: String(repeating: "a", count: 16_385), choices: ["A"], selectedChoice: 0),
            .init(prompt: "", choices: [String(repeating: "a", count: 4_097)], selectedChoice: 0)
        ]
        for config in invalid {
            XCTAssertThrowsError(try NativeMenuWrapping.templateRequest(for: original, configuration: config))
        }
    }

    func testLegacyRemainsOutsideMenuWrappingContract() async throws {
        let original = try await compile("wait(9)\n", mode: "legacy")
        XCTAssertThrowsError(try NativeMenuWrapping.templateRequest(for: original, configuration: twoChoices))
    }

    func testStaleOriginalSourceMapCannotBeUsed() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        let changed = CompiledShortcut(name: original.name, actualMode: original.actualMode,
                                       plist: original.plist, signedShortcut: original.signedShortcut,
                                       sourceRequest: original.sourceRequest.replacingSource("wait(8)\nwait(7)\n"),
                                       previewSourceMap: original.previewSourceMap)
        XCTAssertThrowsError(try NativeMenuWrapping.templateRequest(for: changed, configuration: twoChoices))
    }

    func testTemplateFromDifferentPayloadChoiceIsRejected() async throws {
        let original = try await compile("wait(9)\n")
        let wrong = Configuration(prompt: "Pick", choices: ["Keep", "Other"], selectedChoice: 1)
        let template = try await CherriCompiler.compile(
            request: NativeMenuWrapping.templateRequest(for: original, configuration: wrong))
        XCTAssertThrowsError(try NativeMenuWrapping.plan(
            original: original, actionIndex: call("wait(9)", in: original),
            configuration: twoChoices, compiledTemplate: template))
    }

    func testCanonicalStringEqualityCannotSubstituteDifferentTemplateBytes() async throws {
        let original = try await compile("wait(9)\n")
        let requested = Configuration(prompt: "e\u{301}", choices: ["A"], selectedChoice: 0)
        let different = Configuration(prompt: "é", choices: ["A"], selectedChoice: 0)
        let template = try await CherriCompiler.compile(
            request: NativeMenuWrapping.templateRequest(for: original, configuration: different))
        let request = try NativeMenuWrapping.templateRequest(for: original, configuration: requested)
        XCTAssertEqual(template.sourceRequest.source, request.source)
        XCTAssertFalse(template.sourceRequest.source.utf8.elementsEqual(request.source.utf8))
        XCTAssertThrowsError(try NativeMenuWrapping.plan(
            original: original, actionIndex: call("wait(9)", in: original),
            configuration: requested, compiledTemplate: template))
    }

    private func replacingPlist(_ original: CompiledShortcut,
                                root: [String: Any]) throws -> CompiledShortcut {
        CompiledShortcut(name: original.name, actualMode: original.actualMode,
                         plist: try PropertyListSerialization.data(fromPropertyList: root, format: .binary, options: 0),
                         signedShortcut: original.signedShortcut, sourceRequest: original.sourceRequest,
                         previewSourceMap: original.previewSourceMap)
    }

    func testMalformedTemplateModesGroupsAndBranchesAreRejected() async throws {
        let original = try await compile("wait(9)\n")
        let template = try await CherriCompiler.compile(
            request: NativeMenuWrapping.templateRequest(for: original, configuration: twoChoices))
        let root = try XCTUnwrap(PropertyListSerialization.propertyList(
            from: template.plist, options: [], format: nil) as? [String: Any])
        let actions = try XCTUnwrap(root["WFWorkflowActions"] as? [[String: Any]])
        for mutation in 0..<4 {
            var changed = root
            var rows = actions
            if mutation == 0 || mutation == 1 {
                var parameters = try XCTUnwrap(rows[1]["WFWorkflowActionParameters"] as? [String: Any])
                if mutation == 0 { parameters["WFControlFlowMode"] = true }
                else { parameters["GroupingIdentifier"] = UUID().uuidString }
                rows[1]["WFWorkflowActionParameters"] = parameters
            } else if mutation == 2 {
                rows[4]["WFWorkflowActionIdentifier"] = "is.workflow.actions.delay"
            } else {
                rows.insert(["WFWorkflowActionIdentifier": "is.workflow.actions.nothing"], at: 0)
            }
            changed["WFWorkflowActions"] = rows
            let bad = try replacingPlist(template, root: changed)
            XCTAssertThrowsError(try NativeMenuWrapping.plan(
                original: original, actionIndex: call("wait(9)", in: original),
                configuration: twoChoices, compiledTemplate: bad))
        }
    }

    func testChangedMenuPromptChoiceAndOutsideActionFailWholeGraphProof() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        let proposed = try await plan(original, index: call("wait(9)", in: original), configuration: twoChoices)
        let source = try XCTUnwrap(proposed.source)
        let mutations = [
            source.replacingOccurrences(of: "menu(\"Pick\")", with: "menu(\"Different\")"),
            source.replacingOccurrences(of: "case \"Other\"", with: "case \"Changed\""),
            source.replacingOccurrences(of: "wait(7)", with: "wait(8)")
        ]
        for changed in mutations {
            let rebuilt = try await compile(changed)
            XCTAssertThrowsError(try proposed.verify(rebuilt.plist))
        }
    }

    func testExternalProducerDependencyIsRejected() async throws {
        // Preserve rejection when the external result lacks a capture proof;
        // the original mapped, dominating fixture is checked separately below.
        let original = try await compile("let message = containsText(\"abc\", text: \"a\")\nif true {\n  text(message)\n  wait(11)\n}\nwait(7)\n")
        do {
            _ = try await plan(original, index: group(in: original), configuration: twoChoices)
            XCTFail("An external producer must not be silently moved into a conditional branch")
        } catch NativeStructureError.unsupported { }
    }

    func testDominatingExternalProducerMenuPreservesOriginalReferenceGraph() async throws {
        let source = "let message = text(\"outside\")\nif true {\n  text(message)\n  wait(11)\n}\nwait(7)\n"
        try await check(source, configuration: twoChoices,
                        expected: "let message = text(\"outside\")\nmenu(\"Pick\") {\ncase \"Keep\" {\nif true {\n  text(message)\n  wait(11)\n}\n}\ncase \"Other\" {\nnothing()\n}\n}\nwait(7)\n")
    }

    func testImplicitOutsideConsumerIsRejected() async throws {
        let original = try await compile("wait(9)\nnative.action(\"is.workflow.actions.gettext\", {})\nwait(7)\n")
        do {
            _ = try await plan(original, index: call("wait(9)", in: original), configuration: twoChoices)
            XCTFail("Implicit Previous consumers must retain the original source")
        } catch NativeStructureError.unsupported { }
    }

    func testPartialSameLineGroupsRemainReadOnly() async throws {
        let original = try await compile("wait(9)\nif true { wait(11) } if false { wait(12) }\nwait(7)\n")
        do {
            _ = try await plan(original, index: group(in: original), configuration: twoChoices)
            XCTFail("Two groups on one source line do not form one proved source region")
        } catch NativeStructureError.unsupported { }
    }

    func testContextBoundForItemRemainsOutsideClosedRegionContract() async throws {
        let original = try await compile("for item in [\"a\",\"b\"] {\ntext(item)\nwait(11)\n}\nwait(7)\n")
        do {
            _ = try await plan(original, index: group(in: original), configuration: twoChoices)
            XCTFail("A loop-local item cannot be treated as an independent payload")
        } catch NativeStructureError.unsupported { }
    }

    private func operations(_ compile: @escaping (CherriEditorBuildRequest) async throws -> CompiledShortcut)
        -> CherriPreviewEditTransaction.Operations {
        .init(editSource: { _, _, _, _ in
            XCTFail("Menu wrapping never performs a parameter edit")
            throw NativeStructureError.unsupported
        }, decompile: { _, _ in
            XCTFail("Menu wrapping never decompiles original source")
            throw NativeStructureError.unsupported
        }, compile: compile)
    }

    func testTransactionPublishesOneCompleteOriginalSourceRebuild() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        var compiles = 0, publications = 0
        let applied = try await NativeMenuWrapping.apply(
            twoChoices, actionIndex: call("wait(9)", in: original),
            transaction: .init(original: original, buildGeneration: 1, editGeneration: 1),
            operations: operations { request in
                compiles += 1
                return try await CherriCompiler.compile(request: request)
            }, isCurrent: { true }, publish: { source, rebuilt in
                publications += 1
                XCTAssertEqual(rebuilt.sourceRequest, original.sourceRequest.replacingSource(source))
                XCTAssertTrue(rebuilt.sourceRequest.source.utf8.elementsEqual(source.utf8))
                XCTAssertEqual(rebuilt.previewSourceMap?.version, 3)
                XCTAssertNil(rebuilt.signedShortcut)
            })
        XCTAssertTrue(applied)
        XCTAssertEqual(compiles, 2)
        XCTAssertEqual(publications, 1)
    }

    func testEachStaleTransactionBoundaryPublishesNothing() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        for boundary in 0...2 {
            var current = boundary != 0
            var compiles = 0, publications = 0
            let applied = try await NativeMenuWrapping.apply(
                twoChoices, actionIndex: call("wait(9)", in: original),
                transaction: .init(original: original, buildGeneration: 1, editGeneration: 1),
                operations: operations { request in
                    compiles += 1
                    let result = try await CherriCompiler.compile(request: request)
                    if compiles == boundary { current = false }
                    return result
                }, isCurrent: { current }, publish: { _, _ in publications += 1 })
            XCTAssertFalse(applied)
            XCTAssertEqual(compiles, boundary)
            XCTAssertEqual(publications, 0)
        }
    }

    func testCandidateCompilerFailurePublishesNothing() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        var compiles = 0, publications = 0
        do {
            _ = try await NativeMenuWrapping.apply(
                twoChoices, actionIndex: call("wait(9)", in: original),
                transaction: .init(original: original, buildGeneration: 1, editGeneration: 1),
                operations: operations { request in
                    compiles += 1
                    if compiles == 2 { throw NativeStructureError.unsupported }
                    return try await CherriCompiler.compile(request: request)
                }, isCurrent: { true }, publish: { _, _ in publications += 1 })
            XCTFail("The injected second-compile failure must propagate")
        } catch NativeStructureError.unsupported { }
        XCTAssertEqual(compiles, 2)
        XCTAssertEqual(publications, 0)
    }
    /// Deliberately forged negative fixture. The actual original template source,
    /// request and map spans remain fixed; only the synthetic plist hash/count
    /// and affected identifier are rebound to reach topology validation.
    /// This is never represented as an authentic compiler result or app edit.
    private func requireSyntheticTopologyRejection(
        _ mutation: (inout [[String: Any]]) throws -> Void
    ) async throws {
        let original = try await compile("wait(9)\n")
        let template = try await CherriCompiler.compile(
            request: NativeMenuWrapping.templateRequest(for: original, configuration: twoChoices))
        var root = try XCTUnwrap(PropertyListSerialization.propertyList(
            from: template.plist, options: [], format: nil) as? [String: Any])
        var actions = try XCTUnwrap(root["WFWorkflowActions"] as? [[String: Any]])
        try mutation(&actions)
        root["WFWorkflowActions"] = actions
        let data = try PropertyListSerialization.data(fromPropertyList: root, format: .binary, options: 0)
        let old = try XCTUnwrap(template.previewSourceMap)
        let entries = try old.entries.map { entry -> CherriPreviewSourceMap.Entry in
            guard actions.indices.contains(entry.actionIndex) else {
                throw NativeStructureError.invalidGraph
            }
            return .init(actionIndex: entry.actionIndex,
                         actionIdentifier: try XCTUnwrap(
                            actions[entry.actionIndex]["WFWorkflowActionIdentifier"] as? String),
                         callStart: entry.callStart, callEnd: entry.callEnd, parameters: entry.parameters)
        }
        let map = CherriPreviewSourceMap(
            version: old.version, name: old.name, mode: old.mode, buildProfile: old.buildProfile,
            sourceSHA256: old.sourceSHA256,
            plistSHA256: SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined(),
            actionCount: actions.count, entries: entries, integritySHA256: old.integritySHA256,
            document: old.document)
        let forged = CompiledShortcut(
            name: template.name, actualMode: template.actualMode, plist: data,
            signedShortcut: template.signedShortcut, sourceRequest: template.sourceRequest,
            previewSourceMap: map)
        XCTAssertEqual(map.sourceSHA256, old.sourceSHA256)
        XCTAssertTrue(forged.sourceRequest.source.utf8.elementsEqual(template.sourceRequest.source.utf8))
        XCTAssertNotEqual(map.plistSHA256, old.plistSHA256)
        XCTAssertThrowsError(try NativeMenuWrapping.plan(
            original: original, actionIndex: call("wait(9)", in: original),
            configuration: twoChoices, compiledTemplate: forged)) { error in
            guard let structureError = error as? NativeStructureError else {
                return XCTFail("Expected topology rejection, received \(error)")
            }
            switch structureError {
            case .invalidGraph: break
            default: XCTFail("Expected invalidGraph after hash/count binding, received \(error)")
            }
        }
    }

    func testSyntheticBoundTemplateRejectsBooleanControlMode() async throws {
        try await requireSyntheticTopologyRejection { actions in
            var parameters = try XCTUnwrap(actions[1]["WFWorkflowActionParameters"] as? [String: Any])
            parameters["WFControlFlowMode"] = true
            actions[1]["WFWorkflowActionParameters"] = parameters
        }
    }

    func testSyntheticBoundTemplateRejectsForeignBranchGroup() async throws {
        try await requireSyntheticTopologyRejection { actions in
            var parameters = try XCTUnwrap(actions[1]["WFWorkflowActionParameters"] as? [String: Any])
            parameters["GroupingIdentifier"] = UUID().uuidString
            actions[1]["WFWorkflowActionParameters"] = parameters
        }
    }

    func testSyntheticBoundTemplateRejectsNonemptyUnselectedBranch() async throws {
        try await requireSyntheticTopologyRejection { actions in
            actions[4]["WFWorkflowActionIdentifier"] = "is.workflow.actions.delay"
            actions[4]["WFWorkflowActionParameters"] = ["WFDelayTime": 1]
        }
    }

    func testSyntheticBoundTemplateRejectsAdditionalAction() async throws {
        try await requireSyntheticTopologyRejection { actions in
            actions.append(["WFWorkflowActionIdentifier": "is.workflow.actions.nothing"])
        }
    }

}
