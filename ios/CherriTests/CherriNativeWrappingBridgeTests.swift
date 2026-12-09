import XCTest
@testable import Cherri

/// Real Swift/C compiler requests and strict whole-workflow verification.
/// These component tests do not execute any Shortcut or claim app UI coverage.
@MainActor
final class CherriNativeWrappingBridgeTests: XCTestCase {
    private func compile(_ source: String, mode: String = "v2") async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: CherriEditorBuildRequest(
            source: source, mode: mode, name: "NEXTNativeWrapping"))
    }

    private func call(_ spelling: String, in compiled: CompiledShortcut) throws -> Int {
        let bytes = Array(compiled.sourceRequest.source.utf8)
        let map = try XCTUnwrap(compiled.previewSourceMap)
        let found = map.entries.filter {
            $0.callStart >= 0 && $0.callEnd <= bytes.count && $0.callStart < $0.callEnd &&
            bytes[$0.callStart..<$0.callEnd].elementsEqual(spelling.utf8)
        }
        XCTAssertEqual(found.count, 1)
        return try XCTUnwrap(found.first).actionIndex
    }

    private func group(_ ordinal: Int = 0, in compiled: CompiledShortcut) throws -> Int {
        let groups = try NativeShortcutAction.decode(compiled.plist).filter { $0.controlMode == 0 }
        return try XCTUnwrap(groups.indices.contains(ordinal) ? groups[ordinal].id : nil)
    }

    private func plan(_ original: CompiledShortcut, index: Int,
                      wrapper: NativeStructureWrapping.Wrapper) async throws
        -> NativeShortcutStructureEditor.Plan {
        let template = try await CherriCompiler.compile(
            request: NativeStructureWrapping.templateRequest(for: original, wrapper: wrapper))
        return try NativeStructureWrapping.plan(original: original, actionIndex: index,
                                                wrapper: wrapper, compiledTemplate: template)
    }

    private func check(_ source: String, wrapper: NativeStructureWrapping.Wrapper,
                       spelling: String? = nil, groupOrdinal: Int = 0,
                       expected: String) async throws {
        let original = try await compile(source)
        let index = try spelling.map { try call($0, in: original) } ?? group(groupOrdinal, in: original)
        let proposed = try await plan(original, index: index, wrapper: wrapper)
        let updated = try XCTUnwrap(proposed.source)
        XCTAssertTrue(updated.utf8.elementsEqual(expected.utf8), "Preserve all authored UTF-8 bytes")
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(updated))
        do { try proposed.verify(rebuilt.plist) } catch {
            for (name, data) in [("original", original.plist), ("expected", proposed.candidatePlist),
                                 ("rebuilt", rebuilt.plist)] {
                let a = XCTAttachment(data: data, uniformTypeIdentifier: "com.apple.property-list")
                a.name = "Wrapping " + name
                a.lifetime = .keepAlways
                add(a)
                print("NEXT_WRAPPING_PLIST " + name + " " + data.base64EncodedString())
            }
            throw error
        }
        XCTAssertEqual(rebuilt.actualMode, "v2")
        XCTAssertEqual(rebuilt.previewSourceMap?.version, 3)
        XCTAssertNil(rebuilt.signedShortcut)
        let added: Int
        switch wrapper { case .conditional: added = 3; case .repeatCount: added = 2 }
        XCTAssertEqual(try NativeShortcutAction.decode(rebuilt.plist).count,
                       try NativeShortcutAction.decode(original.plist).count + added)
        XCTAssertTrue(original.sourceRequest.source.utf8.elementsEqual(source.utf8))
    }

    func testWrapRootActionInRepeat() async throws {
        try await check("wait(9)\nwait(7)\n", wrapper: .repeatCount(2), spelling: "wait(9)",
                        expected: "repeat 2 {\nwait(9)\n}\nwait(7)\n")
    }

    func testWrapRootActionInTrueConditional() async throws {
        try await check("wait(9)\nwait(7)\n", wrapper: .conditional(true), spelling: "wait(9)",
                        expected: "if true {\nwait(9)\n}\nwait(7)\n")
    }

    func testWrapRootActionInFalseConditional() async throws {
        try await check("wait(9)\nwait(7)\n", wrapper: .conditional(false), spelling: "wait(9)",
                        expected: "if false {\nwait(9)\n}\nwait(7)\n")
    }

    func testNestedActionRetainsIndentAndOriginalHeaderOrdinals() async throws {
        let source = "if true {\n  wait(11)\n  wait(12)\n}\nif false {\n  wait(21)\n}\nwait(7)\n"
        let expected = "if true {\n  if false {\n  wait(11)\n  }\n  wait(12)\n}\nif false {\n  wait(21)\n}\nwait(7)\n"
        try await check(source, wrapper: .conditional(false), spelling: "wait(11)", expected: expected)
    }

    func testWholeRepeatWrapsInConditional() async throws {
        let region = "repeat 2 {\n  wait(31)\n}\n"
        try await check("wait(9)\n" + region + "wait(7)\n", wrapper: .conditional(true),
                        expected: "wait(9)\nif true {\n" + region + "}\nwait(7)\n")
    }

    func testWholeConditionalWrapsInRepeat() async throws {
        let region = "if true {\n  wait(31)\n} else {\n  wait(32)\n}\n"
        try await check("wait(9)\n" + region + "wait(7)\n", wrapper: .repeatCount(3),
                        expected: "wait(9)\nrepeat 3 {\n" + region + "}\nwait(7)\n")
    }

    func testNestedConditionalsKeepEveryGeneratedNameAndReference() async throws {
        let region = "repeat 2 { if true { wait(11) } else { wait(12) }\nwait(13) }\n"
        try await check("wait(9)\n" + region + "if false { wait(21) }\nwait(7)\n",
                        wrapper: .conditional(true),
                        expected: "wait(9)\nif true {\n" + region + "}\nif false { wait(21) }\nwait(7)\n")
    }

    func testWholeMenuWrapsInRepeatWithAllBranchesIntact() async throws {
        let region = "menu(\"Pick\") { case \"A\" { wait(31) } case \"B\" { wait(32) } }\n"
        try await check("wait(9)\n" + region + "wait(7)\n", wrapper: .repeatCount(2),
                        expected: "wait(9)\nrepeat 2 {\n" + region + "}\nwait(7)\n")
    }

    func testCompactGroupCommentUnicodeCRLFAndEOFRemainExact() async throws {
        let region = "if true { wait(11) } // שלום café 🍒\r\n"
        try await check("// keep\r\nwait(9)\r\n" + region + "wait(7)", wrapper: .repeatCount(2),
                        expected: "// keep\r\nwait(9)\r\nrepeat 2 {\r\n" + region + "}\r\nwait(7)")
    }

    func testSingleFinalActionPreservesMissingTrailingNewline() async throws {
        try await check("wait(9)", wrapper: .repeatCount(2), spelling: "wait(9)",
                        expected: "repeat 2 {\nwait(9)\n}")
    }

    func testSelectedCommentAndEscapedLiteralBytesRemainExact() async throws {
        let region = "repeat 2 {\n  text(\"first\\nsecond שלום 🍒\") // Number1\n  wait(11)\n}\n"
        try await check("wait(9)\n" + region + "wait(7)\n", wrapper: .conditional(false),
                        expected: "wait(9)\nif false {\n" + region + "}\nwait(7)\n")
    }

    func testClosedInternalProducerReferencesRemainBound() async throws {
        let region = "repeat 2 {\n  let message = text(\"inside\")\n  text(message)\n  wait(11)\n}\n"
        try await check("wait(9)\n" + region + "wait(7)\n", wrapper: .repeatCount(3),
                        expected: "wait(9)\nrepeat 3 {\n" + region + "}\nwait(7)\n")
    }

    func testOrdinaryNumberNamedTextIsNeverRewritten() async throws {
        let region = "repeat 2 { if true { text(\"Number1\")\nwait(11) }\ntext(\"Number\") }\n"
        try await check("wait(9)\n" + region + "wait(7)\n", wrapper: .conditional(true),
                        expected: "wait(9)\nif true {\n" + region + "}\nwait(7)\n")
    }

    func testExternalProducerDependencyIsRejectedBeforePublication() async throws {
        // This lowered result lacks the authored-input proof required for
        // capture. A mapped, dominating text producer is accepted below.
        let original = try await compile("let message = containsText(\"abc\", text: \"a\")\nif true {\n  text(message)\n  wait(11)\n}\nwait(7)\n")
        do {
            _ = try await plan(original, index: group(in: original), wrapper: .repeatCount(2))
            XCTFail("A wrapper must not guess the scope of an external dependency")
        } catch NativeStructureError.unsupported { }
    }

    func testDominatingExternalProducerWrapPreservesOriginalReferenceGraph() async throws {
        let source = "let message = text(\"outside\")\nif true {\n  text(message)\n  wait(11)\n}\nwait(7)\n"
        try await check(source, wrapper: .repeatCount(2),
                        expected: "let message = text(\"outside\")\nrepeat 2 {\nif true {\n  text(message)\n  wait(11)\n}\n}\nwait(7)\n")
    }

    func testContextBoundForItemIsRejected() async throws {
        let original = try await compile("wait(9)\nfor item in [\"a\",\"b\"] {\n  text(item)\n  wait(11)\n}\nwait(7)\n")
        do {
            _ = try await plan(original, index: group(in: original), wrapper: .repeatCount(2))
            XCTFail("Context-bound values are outside the closed-region contract")
        } catch NativeStructureError.unsupported { }
    }

    func testImplicitOutsideConsumerIsRejected() async throws {
        let original = try await compile("wait(9)\nnative.action(\"is.workflow.actions.gettext\", {})\nwait(7)\n")
        do {
            _ = try await plan(original, index: call("wait(9)", in: original), wrapper: .repeatCount(2))
            XCTFail("An implicit Previous observer must keep the edit read-only")
        } catch NativeStructureError.unsupported { }
    }

    func testPartialSameLineGroupIsRejected() async throws {
        let original = try await compile("wait(9)\nif true { wait(11) } if false { wait(12) }\nwait(7)\n")
        do {
            _ = try await plan(original, index: group(in: original), wrapper: .repeatCount(2))
            XCTFail("Two independent groups on one line have no unique source region")
        } catch NativeStructureError.unsupported { }
    }

    func testUnprovedOutsideNumberHeadersDoNotAuthorizeNameGuessing() async throws {
        let original = try await compile("if true { wait(1) } if false { wait(2) }\nwait(9)\nwait(7)\n")
        do {
            _ = try await plan(original, index: call("wait(9)", in: original), wrapper: .conditional(true))
            XCTFail("Unmapped unrelated headers cannot authorize global Number rebasing")
        } catch NativeStructureError.unsafeSource { }
    }

    func testChangedOriginalSourceMapIsRejected() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        let changed = CompiledShortcut(name: original.name, actualMode: original.actualMode,
                                       plist: original.plist, signedShortcut: original.signedShortcut,
                                       sourceRequest: original.sourceRequest.replacingSource("wait(8)\nwait(7)\n"),
                                       previewSourceMap: original.previewSourceMap)
        XCTAssertThrowsError(try NativeStructureWrapping.templateRequest(for: changed, wrapper: .repeatCount(2)))
    }

    func testTemplateFromAnotherRequestedConditionIsRejected() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        let template = try await CherriCompiler.compile(
            request: NativeStructureWrapping.templateRequest(for: original, wrapper: .conditional(false)))
        XCTAssertThrowsError(try NativeStructureWrapping.plan(
            original: original, actionIndex: call("wait(9)", in: original),
            wrapper: .conditional(true), compiledTemplate: template))
    }

    func testUnplannedActionParameterChangeFailsWholeGraphProof() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        let proposed = try await plan(original, index: call("wait(9)", in: original), wrapper: .repeatCount(2))
        let source = try XCTUnwrap(proposed.source)
        let wrong = try await compile(source.replacingOccurrences(of: "wait(7)", with: "wait(8)"))
        XCTAssertThrowsError(try proposed.verify(wrong.plist))
    }

    func testBooleanIsNotAcceptedAsTheSameNumericParameter() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        let proposed = try await plan(original, index: call("wait(9)", in: original), wrapper: .repeatCount(2))
        var root = try XCTUnwrap(PropertyListSerialization.propertyList(
            from: proposed.candidatePlist, options: [], format: nil) as? [String: Any])
        var actions = try XCTUnwrap(root["WFWorkflowActions"] as? [[String: Any]])
        let index = try XCTUnwrap(actions.firstIndex {
            $0["WFWorkflowActionIdentifier"] as? String == "is.workflow.actions.delay"
        })
        var parameters = try XCTUnwrap(actions[index]["WFWorkflowActionParameters"] as? [String: Any])
        parameters["WFDelayTime"] = true
        actions[index]["WFWorkflowActionParameters"] = parameters
        root["WFWorkflowActions"] = actions
        let wrong = try PropertyListSerialization.data(fromPropertyList: root, format: .binary, options: 0)
        XCTAssertThrowsError(try proposed.verify(wrong))
    }

    func testLegacyRemainsOutsideNewV2WrapperContract() async throws {
        let original = try await compile("wait(9)\n", mode: "legacy")
        XCTAssertEqual(original.actualMode, "legacy")
        XCTAssertThrowsError(try NativeStructureWrapping.templateRequest(for: original, wrapper: .repeatCount(2)))
    }

    func testInvalidRepeatCountsAreRejectedBeforeCompilerRequest() async throws {
        let original = try await compile("wait(9)\n")
        for count in [0, -1, 1_000_001, Int.max] {
            XCTAssertThrowsError(try NativeStructureWrapping.templateRequest(for: original, wrapper: .repeatCount(count)))
        }
    }

    private func operations(_ compile: @escaping (CherriEditorBuildRequest) async throws -> CompiledShortcut)
        -> CherriPreviewEditTransaction.Operations {
        .init(editSource: { _, _, _, _ in
            XCTFail("Wrapping must not request a parameter edit")
            throw NativeStructureError.unsupported
        }, decompile: { _, _ in
            XCTFail("Wrapping must never decompile the original source")
            throw NativeStructureError.unsupported
        }, compile: compile)
    }

    func testTransactionPublishesOneOriginalSourceRebuild() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        var compiles = 0
        var publications = 0
        let applied = try await NativeStructureWrapping.apply(
            .repeatCount(2), actionIndex: call("wait(9)", in: original),
            transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1),
            operations: operations { request in
                compiles += 1
                return try await CherriCompiler.compile(request: request)
            }, isCurrent: { true }, publish: { source, rebuilt in
                publications += 1
                XCTAssertEqual(source, "repeat 2 {\nwait(9)\n}\nwait(7)\n")
                XCTAssertEqual(rebuilt.sourceRequest, original.sourceRequest.replacingSource(source))
                XCTAssertEqual(rebuilt.previewSourceMap?.version, 3)
            })
        XCTAssertTrue(applied)
        XCTAssertEqual(compiles, 2)
        XCTAssertEqual(publications, 1)
    }

    func testTransactionStaleAfterTemplateCompilesPublishesNothing() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        var current = true
        var compiles = 0
        var publications = 0
        let applied = try await NativeStructureWrapping.apply(
            .repeatCount(2), actionIndex: call("wait(9)", in: original),
            transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1),
            operations: operations { request in
                compiles += 1
                let result = try await CherriCompiler.compile(request: request)
                current = false
                return result
            }, isCurrent: { current }, publish: { _, _ in publications += 1 })
        XCTAssertFalse(applied)
        XCTAssertEqual(compiles, 1)
        XCTAssertEqual(publications, 0)
    }

    func testTransactionStaleAfterCandidateCompilesPublishesNothing() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        var current = true
        var compiles = 0
        var publications = 0
        let applied = try await NativeStructureWrapping.apply(
            .conditional(true), actionIndex: call("wait(9)", in: original),
            transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1),
            operations: operations { request in
                compiles += 1
                let result = try await CherriCompiler.compile(request: request)
                if compiles == 2 { current = false }
                return result
            }, isCurrent: { current }, publish: { _, _ in publications += 1 })
        XCTAssertFalse(applied)
        XCTAssertEqual(compiles, 2)
        XCTAssertEqual(publications, 0)
    }

    func testTransactionAlreadyStaleDoesNotCompileOrPublish() async throws {
        let original = try await compile("wait(9)\nwait(7)\n")
        var compiles = 0
        var publications = 0
        let applied = try await NativeStructureWrapping.apply(
            .repeatCount(2), actionIndex: call("wait(9)", in: original),
            transaction: CherriPreviewEditTransaction(original: original, buildGeneration: 1, editGeneration: 1),
            operations: operations { request in
                compiles += 1
                return try await CherriCompiler.compile(request: request)
            }, isCurrent: { false }, publish: { _, _ in publications += 1 })
        XCTAssertFalse(applied)
        XCTAssertEqual(compiles, 0)
        XCTAssertEqual(publications, 0)
    }
}
