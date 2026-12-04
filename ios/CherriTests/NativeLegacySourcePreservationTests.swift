import Foundation
import CryptoKit
import XCTest
@testable import Cherri

@MainActor
final class NativeLegacySourcePreservationTests: XCTestCase {
    private func digest(_ data: Data) -> String {
        SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
    }

    private func transaction(_ original: CompiledShortcut) -> CherriPreviewEditTransaction {
        CherriPreviewEditTransaction(original: original, buildGeneration: 7, editGeneration: 3)
    }

    private func noRebuildOperations(
        editSource: @escaping (CompiledShortcut, Int, String, String) async throws -> CherriSourceEditResponse
    ) -> CherriPreviewEditTransaction.Operations {
        .init(editSource: editSource, decompile: { _, _ in
            XCTFail("Editing an authored Legacy document must never decompile its plist")
            throw NativeStructureError.unsafeSource
        }, compile: { _ in
            XCTFail("Rejected or stale edits must not rebuild")
            throw NativeStructureError.stale
        })
    }

    func testLegacyParameterEditPreservesOriginalUTF8AndBuildRequest() async throws {
        let source = "// cherri: legacy\r\n// שלום 🍒 café\r\nconst route = text(\"Before\") // keep this comment\r\nshow(route)\r\n// unchanged footer"
        let expected = source.replacingOccurrences(of: "text(\"Before\")", with: "text(\"After\")")
        for mode in ["auto", "legacy"] {
            for profile in [CherriBuildProfile.debug, .release] {
                let request = CherriEditorBuildRequest(source: source, mode: mode, name: "  Legacy Original  ", buildProfile: profile)
                let compiled = try await CherriCompiler.compile(request: request)
                let map = try XCTUnwrap(compiled.previewSourceMap)
                XCTAssertEqual(map.mode, "legacy")
                XCTAssertEqual(map.sourceSHA256, digest(Data(source.utf8)))
                XCTAssertEqual(map.plistSHA256, digest(compiled.plist))
                let index = try XCTUnwrap(map.uniqueParameterIndex(actionIdentifier: "is.workflow.actions.gettext", wireKey: "WFTextActionText"))
                var publications = 0
                var result: CompiledShortcut?
                let edited = try await transaction(compiled).perform(
                    .actionParameter(actionIndex: index, key: "WFTextActionText", value: .string("After")),
                    operations: .live, isCurrent: { true }, publish: { source, rebuilt in
                        XCTAssertEqual(Array(source.utf8), Array(expected.utf8))
                        result = rebuilt
                        publications += 1
                    })
                XCTAssertTrue(edited)
                XCTAssertEqual(publications, 1)
                let rebuilt = try XCTUnwrap(result)
                XCTAssertEqual(rebuilt.sourceRequest, request.replacingSource(expected))
                XCTAssertEqual(rebuilt.actualMode, "legacy")
                XCTAssertEqual(Array(compiled.sourceRequest.source.utf8), Array(source.utf8))
            }
        }
    }

    func testLegacyMapFromDifferentSourceRejectsWithoutPublishing() async throws {
        let source = "// cherri: legacy\ntext(\"Before\")\n"
        let original = try await CherriCompiler.compile(source: source, name: "Legacy Map", mode: "auto")
        let map = try XCTUnwrap(original.previewSourceMap)
        let index = try XCTUnwrap(map.uniqueParameterIndex(actionIdentifier: "is.workflow.actions.gettext", wireKey: "WFTextActionText"))
        let changed = original.sourceRequest.replacingSource("// keep another authored header\n" + source)
        let mixed = CompiledShortcut(name: original.name, actualMode: "legacy", plist: original.plist,
                                     signedShortcut: Data([1, 2, 3]), sourceRequest: changed, previewSourceMap: map)
        var publications = 0
        do {
            _ = try await transaction(mixed).perform(
                .actionParameter(actionIndex: index, key: "WFTextActionText", value: .string("After")),
                operations: noRebuildOperations(editSource: { try await CherriCompiler.editPreviewSource(compiled: $0, actionIndex: $1, parameterKey: $2, newExpression: $3) }),
                isCurrent: { true }, publish: { _, _ in publications += 1 })
            XCTFail("An old map must not edit a different authored source")
        } catch { XCTAssertEqual(publications, 0) }
        XCTAssertEqual(mixed.sourceRequest, changed)
        XCTAssertEqual(mixed.plist, original.plist)
        XCTAssertEqual(mixed.signedShortcut, Data([1, 2, 3]))
    }

    func testLegacyMetadataRefusalPreservesSourcePlistAndSignature() async throws {
        let source = "// cherri: legacy\n// authored metadata remains intact\nwait(1)\n"
        let original = try await CherriCompiler.compile(source: source, name: "Legacy Metadata", mode: "auto")
        let signed = CompiledShortcut(name: original.name, actualMode: original.actualMode, plist: original.plist,
                                      signedShortcut: Data([4, 5, 6]), sourceRequest: original.sourceRequest,
                                      previewSourceMap: original.previewSourceMap)
        let operations = noRebuildOperations(editSource: { _, _, _, _ in
            XCTFail("Metadata without source origins must be refused before parameter editing")
            throw NativeStructureError.unsupported
        })
        var publications = 0
        for edit in [ShortcutPreviewEdit.workflowType(value: "QuickActions", enabled: true),
                     .quickActionSurface(value: "Finder", enabled: true)] {
            do {
                _ = try await transaction(signed).perform(edit, operations: operations,
                    isCurrent: { true }, publish: { _, _ in publications += 1 })
                XCTFail("Metadata has no proven source mapping")
            } catch { XCTAssertEqual(publications, 0) }
        }
        XCTAssertEqual(Array(signed.sourceRequest.source.utf8), Array(source.utf8))
        XCTAssertEqual(signed.plist, original.plist)
        XCTAssertEqual(signed.signedShortcut, Data([4, 5, 6]))
    }

    func testLegacyWholeLineMovePreservesCommentsCRLFAndTerminalEOF() async throws {
        let source = "// cherri: legacy\r\n// שלום\r\nwait(1) // first\r\nwait(2)"
        let expected = "// cherri: legacy\r\n// שלום\r\nwait(2)\r\nwait(1) // first"
        let original = try await CherriCompiler.compile(source: source, name: "Legacy Move", mode: "auto")
        let entries = try XCTUnwrap(original.previewSourceMap).entries.filter { $0.actionIdentifier == "is.workflow.actions.delay" }
        XCTAssertEqual(entries.count, 2)
        guard entries.count == 2 else { return }
        let operation = NativeStructureOperation.move(entries[0].actionIndex, relativeTo: entries[1].actionIndex, after: true)
        let planner = try NativeShortcutStructureEditor(compiled: original)
        XCTAssertTrue(planner.canEdit(entries[0].actionIndex))
        let plan = try planner.plan(operation)
        XCTAssertEqual(Array(try XCTUnwrap(plan.source).utf8), Array(expected.utf8))
        var publications = 0
        let edited = try await NativeShortcutStructureEditor.apply(operation, transaction: transaction(original),
            operations: .live, isCurrent: { true }, publish: { source, rebuilt in
                XCTAssertEqual(Array(source.utf8), Array(expected.utf8))
                XCTAssertEqual(rebuilt.sourceRequest, original.sourceRequest.replacingSource(expected))
                XCTAssertEqual(rebuilt.actualMode, "legacy")
                try plan.verify(rebuilt.plist)
                publications += 1
            })
        XCTAssertTrue(edited)
        XCTAssertEqual(publications, 1)
    }

    func testLegacyUnmappedStructureCannotFallBackToGraphDecompilation() async throws {
        let original = try await CherriCompiler.compile(source: "// cherri: legacy\nwait(1)\nwait(2)\n", name: "Legacy Unmapped", mode: "auto")
        let unmapped = CompiledShortcut(name: original.name, actualMode: "legacy", plist: original.plist,
                                        signedShortcut: Data([7, 8, 9]), sourceRequest: original.sourceRequest, previewSourceMap: nil)
        XCTAssertThrowsError(try NativeShortcutStructureEditor(compiled: unmapped))
        let operations = noRebuildOperations(editSource: { _, _, _, _ in
            XCTFail("A structure plan cannot use a scalar parameter fallback")
            throw NativeStructureError.unsupported
        })
        var publications = 0
        do {
            _ = try await NativeShortcutStructureEditor.apply(.remove(0), transaction: transaction(unmapped),
                operations: operations, isCurrent: { true }, publish: { _, _ in publications += 1 })
            XCTFail("Unmapped compiled source must refuse the structure edit")
        } catch { XCTAssertEqual(publications, 0) }
        XCTAssertEqual(unmapped.sourceRequest, original.sourceRequest)
        XCTAssertEqual(unmapped.plist, original.plist)
        XCTAssertEqual(unmapped.signedShortcut, Data([7, 8, 9]))
    }

    func testLegacyEditBecomingStaleAfterMappingDoesNotRebuild() async throws {
        let original = try await CherriCompiler.compile(source: "// cherri: legacy\nwait(1)\n", name: "Legacy Stale", mode: "auto")
        let index = try XCTUnwrap(original.previewSourceMap?.uniqueParameterIndex(actionIdentifier: "is.workflow.actions.delay", wireKey: "WFDelayTime"))
        var current = true
        var mappingCalls = 0
        var publications = 0
        let operations = noRebuildOperations(editSource: { compiled, index, key, expression in
            let response = try await CherriCompiler.editPreviewSource(compiled: compiled, actionIndex: index, parameterKey: key, newExpression: expression)
            XCTAssertTrue(response.ok, response.error ?? "")
            current = false
            mappingCalls += 1
            return response
        })
        let edited = try await transaction(original).perform(.actionParameter(actionIndex: index, key: "WFDelayTime", value: .integer(3)),
            operations: operations, isCurrent: { current }, publish: { _, _ in publications += 1 })
        XCTAssertFalse(edited)
        XCTAssertEqual(mappingCalls, 1)
        XCTAssertEqual(publications, 0)
    }
}
