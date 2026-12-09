import XCTest
@testable import Cherri

/// Full original Core compilation and canonical graph verification for atomic
/// selection plans. These tests do not claim actual drag or UI acceptance.
@MainActor
final class CherriSelectedActionsBridgeTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: .init(
            source: source, mode: "v2", name: "SelectedActions"))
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

    private func verify(_ plan: NativeShortcutStructureEditor.Plan, original: CompiledShortcut,
                        expected: String) async throws -> CompiledShortcut {
        let source = try XCTUnwrap(plan.source)
        XCTAssertTrue(source.utf8.elementsEqual(expected.utf8), "Preserve every authored byte and EOF policy")
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(source))
        try plan.verify(rebuilt.plist)
        XCTAssertEqual(plan.identityOrder.count, try NativeShortcutAction.decode(rebuilt.plist).count)
        let identities = plan.identityOrder.compactMap { $0 }
        XCTAssertEqual(Set(identities).count, identities.count, "Retained identities may not be duplicated")
        return rebuilt
    }

    func testMovesAdjacentUnicodeActionsAndInterveningCommentAsOneRegion() async throws {
        let first = "show(\"שָׁלוֹם 👩‍💻\")", second = "show(\"second\")"
        let selected = first + "\n// Retain this comment\n" + second + "\n"
        let original = try await compile(selected + "wait(3)\nwait(4)")
        let indices = try [call(first, in: original), call(second, in: original)]
        let target = try call("wait(4)", in: original)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(editor.canEditSelection(indices))
        let plan = try editor.plan(.moveSelection(indices, boundary: .after(target)))
        _ = try await verify(plan, original: original,
                             expected: "wait(3)\nwait(4)\n" + String(selected.dropLast()))
        XCTAssertEqual(plan.identityOrder.compactMap { $0 }.count,
                       try NativeShortcutAction.decode(original.plist).count)
    }

    func testNonadjacentSelectionCannotDeleteAnUnselectedAction() async throws {
        let original = try await compile("wait(1)\nwait(2)\nwait(3)")
        let indices = try [call("wait(1)", in: original), call("wait(3)", in: original)]
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertFalse(editor.canEditSelection(indices))
        XCTAssertThrowsError(try editor.plan(.removeSelection(indices)))
        XCTAssertThrowsError(try editor.plan(.duplicateSelection(indices)))
    }

    func testSelectedGroupAbsorbsSelectedDescendantWithoutDuplicatingIdentity() async throws {
        let groupSource = "if true {\n  show(\"inside\")\n}\n"
        let original = try await compile(groupSource + "wait(4)")
        let opener = try XCTUnwrap(NativeShortcutAction.decode(original.plist).first { $0.controlMode == 0 }).id
        let child = try call("show(\"inside\")", in: original)
        let target = try call("wait(4)", in: original)
        let plan = try NativeShortcutStructureEditor(compiled: original)
            .plan(.moveSelection([opener, child], boundary: .after(target)))
        _ = try await verify(plan, original: original, expected: "wait(4)\n" + String(groupSource.dropLast()))
    }

    func testDifferentControlBranchesCannotBecomeOneSelection() async throws {
        let original = try await compile("if true {\n  wait(1)\n} else {\n  wait(2)\n}")
        let indices = try [call("wait(1)", in: original), call("wait(2)", in: original)]
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertFalse(editor.canEditSelection(indices))
        XCTAssertThrowsError(try editor.plan(.removeSelection(indices)))
    }

    func testDuplicateSelectionCreatesOnlyFreshCopiedCardIdentities() async throws {
        let first = "show(\"one\")", second = "show(\"שניים\")"
        let original = try await compile(first + "\n" + second + "\nwait(3)")
        let indices = try [call(first, in: original), call(second, in: original)]
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(editor.canDuplicateSelection(indices))
        let plan = try editor.plan(.duplicateSelection(indices))
        _ = try await verify(plan, original: original,
                             expected: first + "\n" + second + "\n" + first + "\n" + second + "\nwait(3)")
        XCTAssertTrue(plan.identityOrder.contains(nil))
        XCTAssertEqual(plan.identityOrder.compactMap { $0 }.count,
                       try NativeShortcutAction.decode(original.plist).count)
    }

    func testDeleteSelectionLeavesOtherSourceAndCompilerSentinelsExact() async throws {
        let original = try await compile("wait(1)\nwait(2)\nshow(\"last\")")
        let indices = try [call("wait(1)", in: original), call("wait(2)", in: original)]
        let plan = try NativeShortcutStructureEditor(compiled: original).plan(.removeSelection(indices))
        _ = try await verify(plan, original: original, expected: "show(\"last\")")
    }

    func testMovesSelectedProducerAndConsumerTogetherAcrossScope() async throws {
        let region = "let greeting = text(\"שלום\")\nshow(greeting)\n"
        let original = try await compile(region + "if true {\n  wait(3)\n}")
        let indices = try [call("text(\"שלום\")", in: original), call("show(greeting)", in: original)]
        let opener = try XCTUnwrap(NativeShortcutAction.decode(original.plist).first { $0.controlMode == 0 }).id
        let plan = try NativeShortcutStructureEditor(compiled: original)
            .plan(.moveSelection(indices, boundary: .inside(opener, branch: 0, atEnd: false)))
        _ = try await verify(plan, original: original, expected: "if true {\n" + region + "  wait(3)\n}")
    }

    func testSelectedProducerWithUnselectedOutgoingConsumerCannotLeaveScope() async throws {
        let source = "let greeting = text(\"שלום\")\nshow(greeting)\nshow(greeting)\nif true {\n  wait(3)\n}"
        let original = try await compile(source)
        let producer = try call("text(\"שלום\")", in: original)
        let consumers = try XCTUnwrap(original.previewSourceMap).entries.filter {
            $0.actionIdentifier == "is.workflow.actions.showresult"
        }.map(\.actionIndex)
        XCTAssertEqual(consumers.count, 2)
        let firstConsumer = try XCTUnwrap(consumers.min())
        let opener = try XCTUnwrap(NativeShortcutAction.decode(original.plist).first { $0.controlMode == 0 }).id
        XCTAssertThrowsError(try NativeShortcutStructureEditor(compiled: original)
            .plan(.moveSelection([producer, firstConsumer], boundary: .inside(opener, branch: 0, atEnd: true))))
    }

    func testEveryExistingWrapperPreservesTheSameTwoSelectedStatements() async throws {
        let selected = "show(\"שלום\")\nshow(\"world\")\n"
        let original = try await compile(selected + "wait(3)")
        let indices = try [call("show(\"שלום\")", in: original), call("show(\"world\")", in: original)]
        for wrapper: NativeStructureWrapping.Wrapper in [.conditional(true), .repeatCount(3)] {
            let template = try await CherriCompiler.compile(
                request: NativeStructureWrapping.templateRequest(for: original, wrapper: wrapper))
            let plan = try NativeStructureWrapping.plan(original: original, actionIndex: indices[0],
                actionIndices: indices, wrapper: wrapper, compiledTemplate: template)
            let opening = wrapper == .conditional(true) ? "if true" : "repeat 3"
            _ = try await verify(plan, original: original, expected: opening + " {\n" + selected + "}\nwait(3)")
        }
        let items = ["א", "B"]
        let eachTemplate = try await CherriCompiler.compile(
            request: NativeRepeatEachWrapping.templateRequest(for: original, items: items))
        let each = try NativeRepeatEachWrapping.plan(original: original, actionIndex: indices[0],
            actionIndices: indices, items: items, compiledTemplate: eachTemplate)
        _ = try await verify(each, original: original,
                             expected: "for _ in [\"א\", \"B\"] {\n" + selected + "}\nwait(3)")
        let menu = NativeMenuWrapping.Configuration(prompt: "Choose", choices: ["א", "B"], selectedChoice: 1)
        let menuTemplate = try await CherriCompiler.compile(
            request: NativeMenuWrapping.templateRequest(for: original, configuration: menu))
        let menuPlan = try NativeMenuWrapping.plan(original: original, actionIndex: indices[0],
            actionIndices: indices, configuration: menu, compiledTemplate: menuTemplate)
        _ = try await verify(menuPlan, original: original,
            expected: "menu(\"Choose\") {\ncase \"א\" {\nnothing()\n}\ncase \"B\" {\n"
                + selected + "}\n}\nwait(3)")
    }

    func testGeneratedAndRepeatedIndicesCannotAuthorizeSelection() async throws {
        let original = try await compile("show(\"x\")\nwait(2)")
        let index = try call("show(\"x\")", in: original)
        let sentinel = try XCTUnwrap(NativeShortcutAction.decode(original.plist)
            .last { $0.identifier == "is.workflow.actions.nothing" }).id
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertThrowsError(try editor.plan(.removeSelection([index, index])))
        XCTAssertThrowsError(try editor.plan(.removeSelection([index, sentinel])))
        XCTAssertThrowsError(try editor.plan(.removeSelection([])))
    }

    func testNestedGapUsesOriginalSourceBoundaryAndRejectsParentIntoItself() async throws {
        let original = try await compile("wait(1)\nif true {\n  repeat 2 {\n    wait(3)\n    wait(4)\n  }\n}\nwait(9)\n")
        let first = try call("wait(1)", in: original)
        let left = try call("wait(3)", in: original), right = try call("wait(4)", in: original)
        XCTAssertEqual(right, left + 1)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let markers = NativeStructureDropGeometry.gapMarkers(at: CGPoint(x: 100, y: 145),
            frames: [left: CGRect(x: 50, y: 100, width: 210, height: 40),
                     right: CGRect(x: 50, y: 150, width: 210, height: 40)], viewportHeight: 300)
        let boundary = try XCTUnwrap(markers.lazy.compactMap {
            editor.insertionBoundary(at: $0.index, after: $0.after)
        }.first)
        let plan = try editor.plan(.moveTo(first, boundary: boundary))
        _ = try await verify(plan, original: original,
            expected: "if true {\n  repeat 2 {\n    wait(3)\nwait(1)\n    wait(4)\n  }\n}\nwait(9)\n")
        let parent = try XCTUnwrap(NativeShortcutAction.decode(original.plist).first {
            $0.identifier == "is.workflow.actions.repeat.count" && $0.controlMode == 0
        }).id
        XCTAssertThrowsError(try editor.plan(.moveTo(parent, boundary: boundary)),
            "A geometric gap must not bypass the original semantic prohibition on entering one's own group")
    }
}
