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

    func testNestedProducerPreservesUnrelatedActionIdentitiesAcrossAcceptedRevisions() async throws {
        let source = "// שָׁלוֹם 👩‍💻\r\nshow(\"first\")\r\nwait(7)\r\nshow(\"last\")\r\n"
        let original = try await compile(source)
        let catalog = try await CherriCompiler.actionCatalog()
        let selected = try region(original, catalog: catalog) {
            $0.context == "show" && (try? NativeSourceExpressionIndex(source).text($0.range)) == "\"first\""
        }
        let oldFirst = try actionIndex(original, call: "show(\"first\")")
        let oldWait = try actionIndex(original, call: "wait(7)")
        let oldLast = try actionIndex(original, call: "show(\"last\")")
        var edits = try CherriLiveSourceEdits(original: original).applying(
            edit(original, region: selected, replacement: "text(\"חדש 👩‍💻\")"),
            current: original.sourceRequest, catalog: catalog
        )
        let rebuilt = try await CherriCompiler.compile(request: edits.request)
        let order = try XCTUnwrap(edits.identityOrder(from: original, to: rebuilt))
        let actions = try NativeShortcutAction.decode(rebuilt.plist)
        let newProducer = try XCTUnwrap(actions.first { $0.identifier == "is.workflow.actions.gettext" })
        XCTAssertNil(order[newProducer.id], "A producer introduced inside an edited parameter needs a new identity")
        XCTAssertEqual(order[try actionIndex(rebuilt, call: "show(text(\"חדש 👩‍💻\"))")], oldFirst)
        XCTAssertEqual(order[try actionIndex(rebuilt, call: "wait(7)")], oldWait)
        XCTAssertEqual(order[try actionIndex(rebuilt, call: "show(\"last\")")], oldLast)
        let identities = Dictionary(uniqueKeysWithValues: try NativeShortcutAction.decode(original.plist).map { ($0.id, UUID()) })
        let selectedIDs = Set([identities[oldWait]!, identities[oldLast]!])
        let retainedIDs = Set(order.compactMap { $0.flatMap { identities[$0] } })
        XCTAssertEqual(selectedIDs.intersection(retainedIDs), selectedIDs)

        // The open sheet still owns its immutable original source anchor after
        // a real derived rebuild. Removing the new producer shifts later rows
        // back; their identities must follow the accepted revision, not indices.
        edits = try edits.applying(edit(original, region: selected, replacement: "\"restored\""),
                                  current: edits.request, catalog: catalog)
        let restored = try await CherriCompiler.compile(request: edits.request)
        let restoredOrder = try XCTUnwrap(edits.identityOrder(from: rebuilt, to: restored))
        XCTAssertEqual(restoredOrder[try actionIndex(restored, call: "wait(7)")],
                       try actionIndex(rebuilt, call: "wait(7)"))
        XCTAssertEqual(restoredOrder[try actionIndex(restored, call: "show(\"last\")")],
                       try actionIndex(rebuilt, call: "show(\"last\")"))
        exact(restored.sourceRequest.source, source.replacingOccurrences(of: "\"first\"", with: "\"restored\""))
    }

    func testSourceIdentityMappingRejectsStaleAndAmbiguousWitnesses() async throws {
        let source = "show(\"same\")\nwait(7)\nshow(\"same\")\n"
        let original = try await compile(source)
        let catalog = try await CherriCompiler.actionCatalog()
        let selected = try region(original, catalog: catalog) { $0.context == "show" }
        let edits = try CherriLiveSourceEdits(original: original).applying(
            edit(original, region: selected, replacement: "text(\"same\")"),
            current: original.sourceRequest, catalog: catalog
        )
        let rebuilt = try await CherriCompiler.compile(request: edits.request)
        XCTAssertNil(edits.identityOrder(from: original, to: original),
                     "A completed older build must never supply identities for the newer source request")
        let order = try XCTUnwrap(edits.identityOrder(from: original, to: rebuilt))
        let oldShows = try XCTUnwrap(original.previewSourceMap).entries.filter {
            $0.actionIdentifier == "is.workflow.actions.showresult"
        }.sorted { $0.actionIndex < $1.actionIndex }
        XCTAssertEqual(oldShows.count, 2)
        XCTAssertEqual(order[try actionIndex(rebuilt, call: "show(text(\"same\"))")], oldShows[0].actionIndex)
        XCTAssertEqual(order[try actionIndex(rebuilt, call: "show(\"same\")")], oldShows[1].actionIndex,
                       "Identical authored labels are disambiguated only by their proved source ranges")

        let map = try XCTUnwrap(rebuilt.previewSourceMap)
        let first = try XCTUnwrap(map.entries.first)
        let duplicate = CherriPreviewSourceMap(version: map.version, name: map.name, mode: map.mode,
            buildProfile: map.buildProfile, sourceSHA256: map.sourceSHA256,
            plistSHA256: map.plistSHA256, actionCount: map.actionCount,
            entries: map.entries + [first], integritySHA256: map.integritySHA256, document: map.document)
        let ambiguous = CompiledShortcut(name: rebuilt.name, actualMode: rebuilt.actualMode,
            plist: rebuilt.plist, signedShortcut: nil, sourceRequest: rebuilt.sourceRequest, previewSourceMap: duplicate)
        XCTAssertNil(edits.identityOrder(from: original, to: ambiguous),
                     "Duplicate compiler owners must never be resolved by row order or display labels")
    }

    private func actionIndex(_ compiled: CompiledShortcut, call: String) throws -> Int {
        let bytes = Array(compiled.sourceRequest.source.utf8)
        let entries = try XCTUnwrap(compiled.previewSourceMap).entries.filter {
            $0.callStart >= 0 && $0.callEnd <= bytes.count && $0.callStart < $0.callEnd
                && bytes[$0.callStart..<$0.callEnd].elementsEqual(call.utf8)
        }
        XCTAssertEqual(entries.count, 1)
        return try XCTUnwrap(entries.first).actionIndex
    }

    private func contains(_ object: Any, string: String) -> Bool {
        if let value = object as? String { return value == string }
        if let values = object as? [Any] { return values.contains { contains($0, string: string) } }
        if let values = object as? [String: Any] { return values.values.contains { contains($0, string: string) } }
        return false
    }
}
