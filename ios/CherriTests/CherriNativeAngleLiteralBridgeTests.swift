import XCTest
@testable import Cherri

/// The original source-only C edit must remain authorized after each real
/// compilation of a literal. Full-app focus/IME coverage is a separate suite.
@MainActor
final class CherriNativeAngleLiteralBridgeTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        try await CherriCompiler.compile(request: CherriEditorBuildRequest(
            source: source, mode: "v2", name: "NativeAngleLiteral"))
    }

    private func show(_ compiled: CompiledShortcut) throws -> CherriPreviewSourceMap.Entry {
        let entries = try XCTUnwrap(compiled.previewSourceMap).entries.filter {
            $0.actionIdentifier == "is.workflow.actions.showresult"
        }
        XCTAssertEqual(entries.count, 1)
        return try XCTUnwrap(entries.first)
    }

    private func edit(_ compiled: CompiledShortcut, to value: String) throws -> String {
        let entry = try show(compiled)
        XCTAssertEqual(entry.parameters.map(\.wireKey), ["Text"])
        let response = try CherriCompiler.editPreviewSourceImmediately(
            compiled: compiled, actionIndex: entry.actionIndex, parameterKey: "Text",
            newExpression: NativeSourceExpressionIndex.quoted(value))
        XCTAssertTrue(response.ok, response.error ?? "Original C source edit failed")
        let source = try XCTUnwrap(response.source)
        XCTAssertEqual(source, "show(" + NativeSourceExpressionIndex.quoted(value) + ")")
        return source
    }

    func testAngleLiteralRemainsEditableAfterEveryRecompile() async throws {
        for source in ["show(\"<שלום 👩‍💻>\")", "show(r\"<raw שלום>\")", "show(\"<\\\"quoted\\\">\")"] {
            var current = try await compile(source)
            for value in ["a<b>", "a<b>c", "a<b>", "<נִקּוּד>"] {
                let next = try edit(current, to: value)
                current = try await CherriCompiler.compile(request: current.sourceRequest.replacingSource(next))
            }
        }
    }

    func testEmptyAngleAndClearedLiteralKeepSameAuthoredParameter() async throws {
        var current = try await compile("show(\"\")")
        for value in ["<", "<>", "שלום <world>", ""] {
            let next = try edit(current, to: value)
            current = try await CherriCompiler.compile(request: current.sourceRequest.replacingSource(next))
            XCTAssertEqual(try show(current).parameters.map(\.wireKey), ["Text"])
        }
    }

    func testActualNativeTokenReferenceDoesNotAcquireLiteralPermission() async throws {
        let source = "let value = text(\"<inside>\")\nshow(value)"
        let compiled = try await compile(source)
        let entry = try show(compiled)
        XCTAssertNotNil(entry.statement)
        XCTAssertTrue(entry.parameters.isEmpty)
        let response = try CherriCompiler.editPreviewSourceImmediately(
            compiled: compiled, actionIndex: entry.actionIndex, parameterKey: "Text", newExpression: "\"changed\"")
        XCTAssertFalse(response.ok)
        XCTAssertEqual(response.source, source)
        XCTAssertTrue(response.error?.contains("read-only") == true)
    }

    func testEmptyControlAndLiteralLedgerSupportVerifiedHistoryAndRecompile() async throws {
        let source = "if true {\n}\nshow(\"a<b>\")"
        let document = CherriDocumentCompileContext(uri: "", documentID: UUID(), revision: 0, assetRevision: 0)
        let original = try await CherriCompiler.compile(request: CherriEditorBuildRequest(
            source: source, mode: "v2", name: "MixedControlLiteral", document: document))
        let entry = try show(original)
        let control = try XCTUnwrap(original.previewSourceMap?.entries.first {
            $0.actionIdentifier == "is.workflow.actions.conditional"
        })
        XCTAssertNotNil(control.statement)
        XCTAssertTrue(control.parameters.isEmpty)
        XCTAssertEqual(entry.parameters.map(\.wireKey), ["Text"])
        func changed(_ value: String) -> ShortcutPreviewEdit {
            .actionParameter(actionIndex: entry.actionIndex, key: "Text", value: .string(value))
        }
        let first = try CherriLiveSourceEdits(original: original)
            .applying(changed("a<b>c"), current: original.sourceRequest)
        XCTAssertEqual(first.request.source, "if true {\n}\nshow(\"a<b>c\")")
        let second = try first.applying(changed("a<b>cd"), current: first.request)
        let undoRequest = second.request.replacingSource(first.request.source)
        let restored = try XCTUnwrap(second.restoringVerifiedHistory(undoRequest))
        let continued = try restored.applying(changed("a<b>cש"), current: undoRequest)
        XCTAssertEqual(continued.request.source, "if true {\n}\nshow(\"a<b>cש\")")
        let rebuilt = try await CherriCompiler.compile(request: continued.request)
        let recompiledEntry = try show(rebuilt)
        XCTAssertEqual(recompiledEntry.parameters.map(\.wireKey), ["Text"])
        let cleared = try CherriLiveSourceEdits(original: rebuilt).applying(
            .actionParameter(actionIndex: recompiledEntry.actionIndex, key: "Text", value: .string("")),
            current: rebuilt.sourceRequest)
        XCTAssertEqual(cleared.request.source, "if true {\n}\nshow(\"\")")
    }

}
