import Foundation
import XCTest
@testable import Cherri

@MainActor
final class CherriLiveSourceParameterTests: XCTestCase {
    private func compile(_ source: String) async throws -> CompiledShortcut {
        let document = CherriDocumentCompileContext(uri: "", documentID: UUID(), revision: 0, assetRevision: 0)
        return try await CherriCompiler.compile(request: .init(
            source: source, mode: "v2", name: "Live Complex Parameters", document: document
        ))
    }

    private func region(_ compiled: CompiledShortcut, catalog: [CherriActionInfo],
                        matching: (NativeSourceExpressionIndex.Region) -> Bool) throws -> NativeSourceExpressionIndex.Region {
        try XCTUnwrap(NativeSourceParameterTransaction.regions(compiled: compiled, catalog: catalog).first(where: matching))
    }

    private func edit(_ compiled: CompiledShortcut, region: NativeSourceExpressionIndex.Region,
                      replacement: String, origin: NativeSourceParameterEdit.Origin = .nativeCard) throws -> NativeSourceParameterEdit {
        NativeSourceParameterEdit(compilationID: compiled.id, region: region,
            expectedExpression: try NativeSourceExpressionIndex(compiled.sourceRequest.source).text(region.range),
            replacement: replacement, origin: origin)
    }

    private func exact(_ actual: String, _ expected: String,
                       file: StaticString = #filePath, line: UInt = #line) {
        XCTAssertEqual(Array(actual.utf8), Array(expected.utf8), file: file, line: line)
    }

    func testNestedCollectionInputPublishesEveryValidValueBeforeRecompile() async throws {
        let source = "// שָׁלוֹם 👩‍💻\nlet data = {\"alpha\": \"FIRST\", \"beta\": [\"OLD_VALUE\", \"NEXT\"]}\nshow(data[\"alpha\"])\n// footer\n"
        let original = try await compile(source)
        let catalog = try await CherriCompiler.actionCatalog()
        let selected = try region(original, catalog: catalog) { $0.label == "data" && $0.origin == .binding }
        let expression = try NativeSourceExpressionIndex(source).text(selected.range)
        var edits = CherriLiveSourceEdits(original: original)
        let values = ["ש", "שלום 👩‍💻", "e\u{301}", "", "final"]
        for value in values {
            let replacement = expression.replacingOccurrences(of: "\"OLD_VALUE\"",
                with: NativeSourceExpressionIndex.quoted(value))
            edits = try edits.applying(edit(original, region: selected, replacement: replacement),
                                       current: edits.request, catalog: catalog)
            exact(edits.request.source, source.replacingOccurrences(of: "\"OLD_VALUE\"",
                with: NativeSourceExpressionIndex.quoted(value)))
            XCTAssertEqual(edits.original.id, original.id)
        }
        XCTAssertEqual(edits.request.document?.revision, UInt64(values.count))
        let rebuilt = try await CherriCompiler.compile(request: edits.request)
        XCTAssertEqual(rebuilt.sourceRequest, edits.request)
        let plist = try PropertyListSerialization.propertyList(from: rebuilt.plist, options: [], format: nil)
        XCTAssertTrue(contains(plist, string: "final"))
        XCTAssertTrue(contains(plist, string: "NEXT"))
        XCTAssertFalse(contains(plist, string: "OLD_VALUE"))
    }

    func testLiveCollectionAndScalarEditsShareHistoryWithoutLosingOtherFields() async throws {
        let source = "let values = [\"first\", \"second\"]\n// keep\nshow(\"before\")\n"
        let original = try await compile(source)
        let catalog = try await CherriCompiler.actionCatalog()
        let selected = try region(original, catalog: catalog) { $0.label == "values" && $0.origin == .binding }
        let showIndex = try XCTUnwrap(original.previewSourceMap?.uniqueParameterIndex(
            actionIdentifier: "is.workflow.actions.showresult", wireKey: "Text"
        ))
        var edits = try CherriLiveSourceEdits(original: original).applying(
            .actionParameter(actionIndex: showIndex, key: "Text", value: .string("changed")),
            current: original.sourceRequest
        )
        edits = try edits.applying(edit(original, region: selected, replacement: "[\"first\", \"חדש\"]"),
                                  current: edits.request, catalog: catalog)
        let accepted = edits.request
        edits = try edits.applying(edit(original, region: selected, replacement: "[\"first\", \"חדש\", \"\"]"),
                                  current: edits.request, catalog: catalog)
        exact(edits.request.source, "let values = [\"first\", \"חדש\", \"\"]\n// keep\nshow(\"changed\")\n")
        // Only the verified native history callback may rebind an earlier
        // exact source to its newer document revision.
        let undone = edits.request.replacingSource(accepted.source)
        XCTAssertThrowsError(try edits.applying(edit(original, region: selected, replacement: "[]"),
                                               current: undone, catalog: catalog))
        edits = try XCTUnwrap(edits.restoringVerifiedHistory(undone))
        edits = try edits.applying(edit(original, region: selected, replacement: "[\"continued\"]"),
                                  current: edits.request, catalog: catalog)
        exact(edits.request.source, "let values = [\"continued\"]\n// keep\nshow(\"changed\")\n")
        let rebuilt = try await CherriCompiler.compile(request: edits.request)
        XCTAssertEqual(rebuilt.sourceRequest, edits.request)
    }

    func testInvalidExpressionAndExternalSourceCannotOverwriteLastAcceptedDraft() async throws {
        let original = try await compile("show(\"original\")\n")
        let catalog = try await CherriCompiler.actionCatalog()
        let selected = try region(original, catalog: catalog) { $0.context == "show" }
        let edits = try CherriLiveSourceEdits(original: original).applying(
            edit(original, region: selected, replacement: "\"valid\""),
            current: original.sourceRequest, catalog: catalog
        )
        exact(edits.request.source, "show(\"valid\")\n")
        for invalid in ["", "1); wait(2); (3", "[\"unfinished\""] {
            XCTAssertThrowsError(try edits.applying(edit(original, region: selected, replacement: invalid),
                                                   current: edits.request, catalog: catalog))
            exact(edits.request.source, "show(\"valid\")\n")
        }
        let external = edits.request.replacingSource("show(\"keyboard\")\n")
        XCTAssertThrowsError(try edits.applying(edit(original, region: selected, replacement: "\"late\""),
                                               current: external, catalog: catalog))
        let returnedBytes = external.replacingSource(edits.request.source)
        XCTAssertThrowsError(try edits.applying(edit(original, region: selected, replacement: "\"late\""),
                                               current: returnedBytes, catalog: catalog))
        exact(edits.request.source, "show(\"valid\")\n")

        // Explicit raw source typing publishes incomplete bytes immediately.
        // Every growing replacement remains anchored to the one original
        // parameter, even after UTF-8 lengths and document revisions change.
        var raw = edits
        for draft in ["[", "[\"a", "[\"ab\"", "[\"ab\", \"ש"] {
            let update = NativeSourceParameterEdit(compilationID: original.id, region: selected,
                expectedExpression: "\"original\"", replacement: draft, origin: .nativeCard, sourceDraft: true)
            raw = try raw.applying(update, current: raw.request, catalog: catalog)
            exact(raw.request.source, "show(" + draft + ")\n")
            XCTAssertTrue(raw.hasIncompleteExpression)
            XCTAssertFalse(raw.matches(compiled: original, request: raw.request),
                           "An incomplete source draft must not authorize semantic preview actions")
            let external = raw.request.replacingSource("show(\"external\")\n")
            XCTAssertThrowsError(try raw.applying(update, current: external, catalog: catalog))
        }
        raw = try raw.applying(edit(original, region: selected, replacement: "[\"ab\", \"שלום\"]"),
                               current: raw.request, catalog: catalog)
        exact(raw.request.source, "show([\"ab\", \"שלום\"])\n")
        XCTAssertFalse(raw.hasIncompleteExpression)
        XCTAssertTrue(raw.matches(compiled: original, request: raw.request))
        let rebuilt = try await CherriCompiler.compile(request: raw.request)
        XCTAssertEqual(rebuilt.sourceRequest, raw.request)
    }

    func testLiveNativeCardStillRequiresOriginalPlistAndSourceMapWitness() async throws {
        let original = try await compile("let values = [\"first\"]\nshow(values)\n")
        let catalog = try await CherriCompiler.actionCatalog()
        let selected = try region(original, catalog: catalog) { $0.label == "values" && $0.origin == .binding }
        let damaged = CompiledShortcut(name: original.name, actualMode: original.actualMode,
            plist: Data("corrupt native plist".utf8), signedShortcut: nil,
            sourceRequest: original.sourceRequest, previewSourceMap: original.previewSourceMap)
        XCTAssertThrowsError(try CherriLiveSourceEdits(original: damaged).applying(
            edit(damaged, region: selected, replacement: "[\"changed\"]"),
            current: damaged.sourceRequest, catalog: catalog
        ))
        let wrongOriginal = NativeSourceParameterEdit(compilationID: original.id, region: selected,
            expectedExpression: "[\"not original\"]", replacement: "[\"changed\"]", origin: .nativeCard)
        XCTAssertThrowsError(try CherriLiveSourceEdits(original: original).applying(
            wrongOriginal, current: original.sourceRequest, catalog: catalog
        ))
        exact(original.sourceRequest.source, "let values = [\"first\"]\nshow(values)\n")
    }

    private func contains(_ object: Any, string: String) -> Bool {
        if let value = object as? String { return value == string }
        if let values = object as? [Any] { return values.contains { contains($0, string: string) } }
        if let values = object as? [String: Any] { return values.values.contains { contains($0, string: string) } }
        return false
    }
}
