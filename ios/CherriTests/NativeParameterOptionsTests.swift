import Foundation
import XCTest
@testable import Cherri

@MainActor
final class NativeParameterOptionsTests: XCTestCase {
    private let source = "// שָׁלוֹם 👩‍💻\ngetDeviceDetail(\"Device Name\")\ngetLocalIP(\"IPv4\")\nwait(7)\n// keep\n"

    private func compile() async throws -> CompiledShortcut {
        let document = CherriDocumentCompileContext(uri: "", documentID: UUID(), revision: 0, assetRevision: 0)
        return try await CherriCompiler.compile(request: .init(
            source: source, mode: "v2", name: "Native Catalog Options", document: document))
    }

    func testOriginalCatalogOptionsPublishExactWireValuesBeforeRecompilation() async throws {
        let original = try await compile()
        let catalog = try await CherriCompiler.actionCatalog()
        let snapshot = try NativeShortcutRenderSnapshot(compiled: original, catalog: catalog, metadataJSON: nil)
        var edits = CherriLiveSourceEdits(original: original)
        let selections = [("getDeviceDetail", 0, "WFDeviceDetail", "Device Model"),
                          ("getLocalIP", 1, "WFIPAddressTypeOption", "IPv6")]
        var expected = source
        for (name, index, key, choice) in selections {
            let action = try XCTUnwrap(snapshot.actions.first { $0.id == index })
            let value = try XCTUnwrap(action.parameters[key].flatMap(NativePreviewScalar.decode))
            let definitions = snapshot.catalogByIdentifier[action.identifier] ?? []
            let options = NativeParameterOptions.values(
                action: action, key: key, value: value, entries: definitions,
                mapped: snapshot.mapped[index] ?? [], sourceMap: original.previewSourceMap)
            let metadata = try XCTUnwrap(catalog.first { $0.name == name }?.parameters?.first { $0.key == key })
            XCTAssertEqual(options, try XCTUnwrap(metadata.enumValues))
            XCTAssertTrue(options.contains(choice))
            if name == "getLocalIP" {
                XCTAssertGreaterThan(definitions.count, 1,
                    "The authored call must disambiguate catalog aliases sharing the same wire identifier")
            }
            edits = try edits.applying(.actionParameter(actionIndex: index, key: key, value: .string(choice)),
                                      current: edits.request)
            expected = expected.replacingOccurrences(of: NativeSourceExpressionIndex.quoted(NativePreviewScalar.text(value)),
                                                     with: NativeSourceExpressionIndex.quoted(choice))
            XCTAssertEqual(Array(edits.request.source.utf8), Array(expected.utf8),
                           "A menu selection publishes exact source before any new compilation")
            XCTAssertEqual(edits.original.id, original.id)
        }
        XCTAssertEqual(edits.request.document?.revision, 2)
        let rebuilt = try await CherriCompiler.compile(request: edits.request)
        let actions = try NativeShortcutAction.decode(rebuilt.plist)
        XCTAssertEqual(actions.count, snapshot.actions.count)
        for (_, index, key, choice) in selections {
            XCTAssertEqual(actions[index].parameters[key] as? String, choice)
        }
        XCTAssertEqual(actions[2].parameters["WFDelayTime"] as? Int, 7)
        XCTAssertEqual(rebuilt.sourceRequest, edits.request)
    }

    func testOptionsRequireOneOriginalMappedContractAndKnownExactValue() async throws {
        let original = try await compile()
        let catalog = try await CherriCompiler.actionCatalog()
        let snapshot = try NativeShortcutRenderSnapshot(compiled: original, catalog: catalog, metadataJSON: nil)
        let action = try XCTUnwrap(snapshot.actions.first)
        let definition = try XCTUnwrap(catalog.first { $0.name == "getDeviceDetail" })
        let mapped = try XCTUnwrap(snapshot.mapped[action.id])
        func options(_ value: ShortcutPreviewValue = .string("Device Name"),
                     entries: [CherriActionInfo]? = nil,
                     regions: [NativeSourceExpressionIndex.Region]? = nil) -> [String] {
            NativeParameterOptions.values(action: action, key: "WFDeviceDetail", value: value,
                entries: entries ?? [definition], mapped: regions ?? mapped, sourceMap: original.previewSourceMap)
        }
        XCTAssertFalse(options().isEmpty)
        XCTAssertTrue(options(entries: [definition, definition]).isEmpty, "Duplicate contracts must not be guessed")
        XCTAssertTrue(options(entries: catalog.filter { $0.name == "getLocalIP" }).isEmpty)
        XCTAssertTrue(options(regions: []).isEmpty, "Generated or unmapped values retain the existing source-safe path")
        XCTAssertTrue(options(.string("device name")).isEmpty, "Wire strings are exact and case-sensitive")
        XCTAssertTrue(options(.bool(true)).isEmpty)
        XCTAssertTrue(NativeParameterOptions.values(action: action, key: "WFDeviceDetail", value: .string("Device Name"),
            entries: [definition], mapped: mapped, sourceMap: nil).isEmpty)
    }
}
