import Foundation
import XCTest
@testable import Cherri

@MainActor
final class CherriLiveSourceEditsTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        let context = CherriDocumentCompileContext(uri: "", documentID: UUID(), revision: 0, assetRevision: 0)
        return try await CherriCompiler.compile(request: .init(source: source, mode: "v2",
                                                               name: "Live Source", document: context))
    }

    private func index(_ compiled: CompiledShortcut, call: String) throws -> Int {
        let bytes = Array(compiled.sourceRequest.source.utf8)
        let entries = try XCTUnwrap(compiled.previewSourceMap).entries.filter {
            $0.callStart >= 0 && $0.callEnd <= bytes.count && $0.callStart < $0.callEnd
                && bytes[$0.callStart..<$0.callEnd].elementsEqual(call.utf8)
                && $0.parameters.contains { $0.wireKey == "Text" }
        }
        XCTAssertEqual(entries.count, 1, "A real compiler map must identify the authored parameter")
        return try XCTUnwrap(entries.first).actionIndex
    }

    private func edit(_ index: Int, _ text: String) -> ShortcutPreviewEdit {
        .actionParameter(actionIndex: index, key: "Text", value: .string(text))
    }

    private func exact(_ actual: String, _ expected: String,
                       file: StaticString = #filePath, line: UInt = #line) {
        XCTAssertEqual(Array(actual.utf8), Array(expected.utf8), file: file, line: line)
    }

    func testRapidUnicodeInputUsesOriginalCompilerValidationBeforeAnyRecompile() async throws {
        let source = "// שָׁלוֹם — keep this comment\nshow(\"start\")"
        let original = try await compile(source)
        let selected = try index(original, call: "show(\"start\")")
        var edits = CherriLiveSourceEdits(original: original)
        let samples = ["ש", "של", "שלום", "שָׁלוֹם 👩‍💻", "e\u{301}", "é", "line 1\nline 2", "", "start"]
        for text in samples {
            edits = try edits.applying(edit(selected, text), current: edits.request)
            exact(edits.request.source, "// שָׁלוֹם — keep this comment\nshow("
                  + CherriPreviewEditTransaction.expression(for: .string(text)) + ")")
            XCTAssertEqual(edits.original.id, original.id)
        }
        exact(edits.request.source, source)
        XCTAssertEqual(edits.request.document?.revision, UInt64(samples.count))
    }

    func testAlternatingFieldsRetainEveryOtherAuthoredChange() async throws {
        let source = "show(\"first\")\n// untouched\nshow(\"second\")\nshow(\"third\")\n"
        let original = try await compile(source)
        let first = try index(original, call: "show(\"first\")")
        let second = try index(original, call: "show(\"second\")")
        var edits = CherriLiveSourceEdits(original: original)
        edits = try edits.applying(edit(first, "ראשון ארוך 🌍"), current: edits.request)
        edits = try edits.applying(edit(second, ""), current: edits.request)
        edits = try edits.applying(edit(first, "A"), current: edits.request)
        edits = try edits.applying(edit(second, "B\nC"), current: edits.request)
        exact(edits.request.source, "show(\"A\")\n// untouched\nshow(\"B\\nC\")\nshow(\"third\")\n")
        let rebuilt = try await CherriCompiler.compile(request: edits.request)
        XCTAssertEqual(rebuilt.sourceRequest, edits.request)
    }

    func testEmptyParameterRetainsItsCompilerOriginAfterRecompile() async throws {
        let original = try await compile("show(\"שלום דוד\")")
        let selected = try index(original, call: "show(\"שלום דוד\")")
        let cleared = try CherriLiveSourceEdits(original: original)
            .applying(edit(selected, ""), current: original.sourceRequest)
        exact(cleared.request.source, "show(\"\")")
        let rebuilt = try await CherriCompiler.compile(request: cleared.request)
        let emptyIndex = try index(rebuilt, call: "show(\"\")")
        let continued = try CherriLiveSourceEdits(original: rebuilt)
            .applying(edit(emptyIndex, "חדש"), current: rebuilt.sourceRequest)
        exact(continued.request.source, "show(\"חדש\")")
    }

    func testKeyboardEditAndReturningRevisionCannotReviveOldParameterMap() async throws {
        let original = try await compile("show(\"original\")")
        let selected = try index(original, call: "show(\"original\")")
        let edits = CherriLiveSourceEdits(original: original)
        let typed = original.sourceRequest.replacingSource("show(\"keyboard\")")
        XCTAssertThrowsError(try edits.applying(edit(selected, "old callback"), current: typed))
        let returned = typed.replacingSource(original.sourceRequest.source)
        exact(returned.source, original.sourceRequest.source)
        XCTAssertThrowsError(try edits.applying(edit(selected, "old callback"), current: returned))
        exact(edits.request.source, "show(\"original\")")
    }

    func testVerifiedUndoThenImmediateTypingDoesNotNeedARecompile() async throws {
        let original = try await compile("show(\"start\")")
        let selected = try index(original, call: "show(\"start\")")
        let first = try CherriLiveSourceEdits(original: original)
            .applying(edit(selected, "ש"), current: original.sourceRequest)
        let second = try first.applying(edit(selected, "של"), current: first.request)

        // The existing source-history callback has restored the real document.
        // Its source revision advances even when it restores an earlier string.
        let undoneRequest = second.request.replacingSource(first.request.source)
        XCTAssertThrowsError(try second.applying(edit(selected, "שד"), current: undoneRequest))
        let undone = try XCTUnwrap(second.restoringVerifiedHistory(undoneRequest))
        XCTAssertEqual(undone.scalarValues[.init(actionIndex: selected, parameterKey: "Text")], .string("ש"))
        let continued = try undone.applying(edit(selected, "שד"), current: undoneRequest)
        exact(continued.request.source, "show(\"שד\")")
        XCTAssertEqual(continued.original.id, original.id)
        XCTAssertEqual(continued.request.document?.revision, 4)

        let originalRequest = continued.request.replacingSource(original.sourceRequest.source)
        let restoredOriginal = try XCTUnwrap(continued.restoringVerifiedHistory(originalRequest))
        XCTAssertTrue(restoredOriginal.scalarValues.isEmpty)
        let typedAfterOriginal = try restoredOriginal.applying(edit(selected, "again"), current: originalRequest)
        exact(typedAfterOriginal.request.source, "show(\"again\")")
    }

    func testHistoryAuthorizationRejectsUnknownSourceAndChangedContext() async throws {
        let original = try await compile("show(\"start\")")
        let selected = try index(original, call: "show(\"start\")")
        let edits = try CherriLiveSourceEdits(original: original)
            .applying(edit(selected, "edited"), current: original.sourceRequest)
        let restored = edits.request.replacingSource(original.sourceRequest.source)
        let context = try XCTUnwrap(restored.document)
        XCTAssertNil(edits.restoringVerifiedHistory(original.sourceRequest), "An old revision is not a new owned Undo")
        XCTAssertNil(edits.restoringVerifiedHistory(edits.request.replacingSource("show(\"not in history\")")))
        let contexts = [
            CherriDocumentCompileContext(uri: context.uri, documentID: UUID(), revision: context.revision, assetRevision: context.assetRevision),
            CherriDocumentCompileContext(uri: "file:///different.cherri", documentID: context.documentID, revision: context.revision, assetRevision: context.assetRevision),
            CherriDocumentCompileContext(uri: context.uri, documentID: context.documentID, revision: context.revision, assetRevision: context.assetRevision + 1)
        ]
        for changed in contexts {
            let request = CherriEditorBuildRequest(source: restored.source, mode: restored.mode,
                name: restored.name, buildProfile: restored.buildProfile, document: changed)
            XCTAssertNil(edits.restoringVerifiedHistory(request))
        }
        let otherMode = CherriEditorBuildRequest(source: restored.source, mode: "legacy",
            name: restored.name, buildProfile: restored.buildProfile, document: context)
        XCTAssertNil(edits.restoringVerifiedHistory(otherMode))
        XCTAssertNotNil(edits.restoringVerifiedHistory(restored))
    }

    func testAuthorizationHistoryIsBoundedAndKeepsRecentUndoUsable() async throws {
        let original = try await compile("show(\"initial\")")
        let selected = try index(original, call: "show(\"initial\")")
        var edits = CherriLiveSourceEdits(original: original)
        for index in 0..<140 {
            edits = try edits.applying(edit(selected, "value \(index)"), current: edits.request)
        }
        let veryOld = edits.request.replacingSource(original.sourceRequest.source)
        XCTAssertNil(edits.restoringVerifiedHistory(veryOld), "Expired authorization must rebuild instead of trusting a stale map")
        let recent = edits.request.replacingSource("show(\"value 138\")")
        let restored = try XCTUnwrap(edits.restoringVerifiedHistory(recent))
        let continued = try restored.applying(edit(selected, "value 138 next"), current: recent)
        exact(continued.request.source, "show(\"value 138 next\")")
    }

    func testImmediatePathStillRejectsCorruptPlistAndGeneratedParameters() async throws {
        let original = try await compile("show(\"original\")")
        let selected = try index(original, call: "show(\"original\")")
        let corrupted = CompiledShortcut(name: original.name, actualMode: original.actualMode,
            plist: Data("invalid plist".utf8), signedShortcut: nil,
            sourceRequest: original.sourceRequest, previewSourceMap: original.previewSourceMap)
        XCTAssertThrowsError(try CherriLiveSourceEdits(original: corrupted)
            .applying(edit(selected, "replacement"), current: corrupted.sourceRequest))
        XCTAssertThrowsError(try CherriLiveSourceEdits(original: original)
            .applying(.actionParameter(actionIndex: selected, key: "UUID", value: .string("changed")),
                      current: original.sourceRequest))
        exact(original.sourceRequest.source, "show(\"original\")")
    }

    func testUnexpectedChangesOutsideTheAuthorizedRangeAreRejected() async throws {
        let original = try await compile("show(\"first\")\nshow(\"second\")")
        let selected = try index(original, call: "show(\"first\")")
        let edits = CherriLiveSourceEdits(original: original)
        XCTAssertThrowsError(try edits.applying(edit(selected, "replacement"), current: edits.request,
            validate: { _, _, _, _ in
                CherriSourceEditResponse(ok: true,
                    source: "show(\"replacement\")\nshow(\"unexpected\")", error: nil)
            }))
        exact(edits.request.source, "show(\"first\")\nshow(\"second\")")
    }
}
