import XCTest
@testable import Cherri

/// Captured ActionOutput inputs require an original authored definition that
/// dominates the new source location. Every successful case recompiles through
/// the real bridge and compares the complete action/reference graph.
@MainActor
final class CherriDominatingInputStructureBridgeTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: CherriEditorBuildRequest(
            source: source, mode: "v2", name: "DominatingNativeInput"))
    }

    private func call(_ spelling: String, in compiled: CompiledShortcut) throws -> Int {
        let source = Array(compiled.sourceRequest.source.utf8)
        let found = try XCTUnwrap(compiled.previewSourceMap).entries.filter {
            $0.callStart >= 0 && $0.callStart < $0.callEnd && $0.callEnd <= source.count &&
                source[$0.callStart..<$0.callEnd].elementsEqual(spelling.utf8)
        }
        XCTAssertEqual(found.count, 1)
        return try XCTUnwrap(found.first).actionIndex
    }

    private func group(_ ordinal: Int = 0, in compiled: CompiledShortcut) throws -> Int {
        let groups = try NativeShortcutAction.decode(compiled.plist).filter { $0.controlMode == 0 }
        return try XCTUnwrap(groups.indices.contains(ordinal) ? groups[ordinal].id : nil)
    }

    private func actions(_ data: Data) throws -> [[String: Any]] {
        let root = try XCTUnwrap(PropertyListSerialization.propertyList(from: data, options: [], format: nil) as? [String: Any])
        return try XCTUnwrap(root["WFWorkflowActions"] as? [[String: Any]])
    }

    private func references(_ value: Any) -> Set<String> {
        if let dictionary = value as? [String: Any] {
            var found = Set<String>()
            if dictionary["Type"] as? String == "ActionOutput", let id = dictionary["OutputUUID"] as? String {
                found.insert(id.lowercased())
            }
            for value in dictionary.values { found.formUnion(references(value)) }
            return found
        }
        if let array = value as? [Any] { return array.reduce(into: Set<String>()) { $0.formUnion(references($1)) } }
        return []
    }

    private func verifyCapture(_ plan: NativeShortcutStructureEditor.Plan, original: CompiledShortcut,
                               expected: String, producer: String, consumer: String) async throws {
        let source = try XCTUnwrap(plan.source)
        XCTAssertTrue(source.utf8.elementsEqual(expected.utf8))
        let before = try actions(original.plist)
        let oldProducer = try call(producer, in: original)
        let oldConsumer = try call(consumer, in: original)
        let oldParameters = try XCTUnwrap(before[oldProducer]["WFWorkflowActionParameters"] as? [String: Any])
        let oldUUID = try XCTUnwrap(oldParameters["UUID"] as? String)
        XCTAssertTrue(references(before[oldConsumer]).contains(oldUUID.lowercased()))
        let candidate = try actions(plan.candidatePlist)
        let retainedProducer = try XCTUnwrap(plan.identityOrder.firstIndex { $0 == oldProducer })
        let retainedConsumer = try XCTUnwrap(plan.identityOrder.firstIndex { $0 == oldConsumer })
        let retainedParameters = try XCTUnwrap(candidate[retainedProducer]["WFWorkflowActionParameters"] as? [String: Any])
        XCTAssertEqual(retainedParameters["UUID"] as? String, oldUUID, "The proposed graph retains the exact original producer UUID")
        XCTAssertTrue(references(candidate[retainedConsumer]).contains(oldUUID.lowercased()), "No retargeting of the original ActionOutput edge")
        let rebuilt = try await CherriCompiler.compile(request: original.sourceRequest.replacingSource(source))
        try plan.verify(rebuilt.plist)
        let after = try actions(rebuilt.plist)
        let newProducer = try call(producer, in: rebuilt)
        let newConsumer = try call(consumer, in: rebuilt)
        let newParameters = try XCTUnwrap(after[newProducer]["WFWorkflowActionParameters"] as? [String: Any])
        let rebuiltUUID = try XCTUnwrap(newParameters["UUID"] as? String)
        XCTAssertTrue(references(after[newConsumer]).contains(rebuiltUUID.lowercased()), "Fresh compiler IDs must retain the original definition/use edge")
    }

    private func wrapping(_ original: CompiledShortcut, index: Int) async throws -> NativeShortcutStructureEditor.Plan {
        let wrapper = NativeStructureWrapping.Wrapper.conditional(true)
        let template = try await CherriCompiler.compile(request: NativeStructureWrapping.templateRequest(for: original, wrapper: wrapper))
        return try NativeStructureWrapping.plan(original: original, actionIndex: index, wrapper: wrapper, compiledTemplate: template)
    }

    func testShowReferenceWrapRetainsDominatingAuthoredDefinition() async throws {
        let producer = "text(\"שלום\")", consumer = "show(message)"
        let original = try await compile("let message = " + producer + "\n" + consumer + "\nwait(1)\n")
        let plan = try await wrapping(original, index: call(consumer, in: original))
        try await verifyCapture(plan, original: original,
                                expected: "let message = " + producer + "\nif true {\n" + consumer + "\n}\nwait(1)\n",
                                producer: producer, consumer: consumer)
    }

    func testWholeGroupCanCaptureAnUnchangedDominatingDefinition() async throws {
        let producer = "text(\"outside\")", consumer = "show(message)"
        let region = "repeat 2 {\n  " + consumer + "\n}\n"
        let original = try await compile("let message = " + producer + "\n" + region + "wait(1)\n")
        let plan = try await wrapping(original, index: group(in: original))
        try await verifyCapture(plan, original: original,
                                expected: "let message = " + producer + "\nif true {\n" + region + "}\nwait(1)\n",
                                producer: producer, consumer: consumer)
    }

    func testShowReferenceMovesIntoGroupWhenDefinitionDominatesDestination() async throws {
        let producer = "text(\"outside\")", consumer = "show(message)"
        let original = try await compile("let message = " + producer + "\n" + consumer + "\nif true {\n  wait(2)\n}\nwait(1)\n")
        let editor = try NativeShortcutStructureEditor(compiled: original)
        let plan = try editor.plan(.moveTo(call(consumer, in: original),
                                          boundary: .inside(group(in: original), branch: 0, atEnd: false)))
        try await verifyCapture(plan, original: original,
                                expected: "let message = " + producer + "\nif true {\n" + consumer + "\n  wait(2)\n}\nwait(1)\n",
                                producer: producer, consumer: consumer)
    }

    func testForwardDefinitionCannotBeCapturedAtEarlierDestination() async throws {
        let source = "if true {\n  wait(2)\n}\nlet message = text(\"outside\")\nshow(message)\n"
        let original = try await compile(source)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertThrowsError(try editor.plan(.moveTo(call("show(message)", in: original),
                                                     boundary: .inside(group(in: original), branch: 0, atEnd: false))))
        XCTAssertEqual(original.sourceRequest.source, source)
    }

    func testSiblingScopeDefinitionCannotEscapeItsBranch() async throws {
        let source = "if true {\n  let message = text(\"inside\")\n  show(message)\n}\nrepeat 2 {\n  wait(2)\n}\nwait(1)\n"
        let original = try await compile(source)
        let editor = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertThrowsError(try editor.plan(.moveTo(call("show(message)", in: original),
                                                     boundary: .inside(group(1, in: original), branch: 0, atEnd: false))))
        XCTAssertEqual(original.sourceRequest.source, source)
    }

    func testOutgoingDefinitionUseRemainsRejected() async throws {
        let source = "let message = text(\"outside\")\nshow(message)\n"
        let original = try await compile(source)
        do {
            _ = try await wrapping(original, index: call("text(\"outside\")", in: original))
            XCTFail("An outgoing use cannot acquire the scope of a newly conditional definition")
        } catch NativeStructureError.unsupported { }
        XCTAssertEqual(original.sourceRequest.source, source)
    }

    func testUnknownInputContractDoesNotBecomeSafeByHavingAnOrigin() async throws {
        let source = "let matches = containsText(\"abc\", text: \"a\")\nshow(matches)\n"
        let original = try await compile(source)
        do {
            _ = try await wrapping(original, index: call("show(matches)", in: original))
            XCTFail("An authored map must not bypass the native input contract proof")
        } catch NativeStructureError.unsupported { }
        XCTAssertEqual(original.sourceRequest.source, source)
    }
}
