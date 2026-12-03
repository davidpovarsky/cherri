import Foundation
import XCTest
@testable import Cherri

final class NativeSourceParameterTests: XCTestCase {
    func testNestedDraftEditsPreserveCommentsAndUnicode() throws {
        let source = "{\n    \"????\": [\"a\", \"b\"], // keep comment\n    \"flag\": false\n}"
        let outer = try XCTUnwrap(NativeSourceCollection(source))
        XCTAssertEqual(outer.kind, .dictionary)
        let first = try XCTUnwrap(outer.rows.first)
        let inner = try XCTUnwrap(NativeSourceCollection(outer.index.text(first.value)))
        let value = try XCTUnwrap(inner.rows.last)
        let nested = try inner.replacing(value.value, with: NativeSourceExpressionIndex.quoted("??? ??"))
        let result = try outer.replacing(first.value, with: nested)
        XCTAssertEqual(Array(result.utf8), Array(source.replacingOccurrences(of: "\"b\"", with: "\"??? ??\"").utf8))
        XCTAssertEqual(try XCTUnwrap(NativeSourceCollection(result)).rows.count, 2)
    }

    func testCollectionAddDeleteAndComments() throws {
        let original = "{\n  \"a\": 1, // keep a\n  \"b\": [false, 0],\n}"
        let collection = try XCTUnwrap(NativeSourceCollection(original))
        let added = try collection.appending()
        let after = try XCTUnwrap(NativeSourceCollection(added))
        XCTAssertEqual(after.rows.count, 3)
        XCTAssertTrue(added.contains("// keep a"))
        let deleted = try after.removing(after.rows[1])
        let final = try XCTUnwrap(NativeSourceCollection(deleted))
        XCTAssertEqual(final.rows.count, 2)
        XCTAssertTrue(deleted.contains("// keep a"))
        XCTAssertTrue(deleted.contains("\"a\": 1"))
        XCTAssertTrue(deleted.contains("\"key\": \"\""))
        let guarded = try XCTUnwrap(NativeSourceCollection("[1 /* preserve */ + 2, 3]"))
        XCTAssertThrowsError(try guarded.removing(guarded.rows[0]))
    }

    func testSourceIndexTreatsStringsAndCommentsAsOpaque() throws {
        let source = """
        // let fake = {"x": 0}
        let values = {"a": ["x,y", r"}{", f"Value: {show("x")}", true]}
        wait(1)
        show(values["a"])
        """
        let index = try NativeSourceExpressionIndex(source)
        let roots = index.regions(actionNames: ["show", "wait"], labels: ["show":["text"],"wait":["seconds"]])
        XCTAssertEqual(roots.count, 3)
        XCTAssertEqual(roots.map(\.label), ["values", "seconds", "text"])
        XCTAssertEqual(index.text(roots[2].range), "values[\"a\"]")
        let dict = try XCTUnwrap(NativeSourceCollection(index.text(roots[0].range)))
        let list = try XCTUnwrap(NativeSourceCollection(dict.index.text(dict.rows[0].value)))
        XCTAssertEqual(list.rows.count, 4)
        XCTAssertEqual(list.index.text(list.rows[2].value), "f\"Value: {show(\"x\")}\"")
    }

    func testDuplicateBindingsAreSeparateSourceRegions() throws {
        let source = "let x = [1]\nif (true) {\n let x = [2]\n show(x)\n}\nshow(x)"
        let index = try NativeSourceExpressionIndex(source)
        let roots = index.regions(actionNames: ["show"])
        let bindings = roots.filter { $0.origin == .binding }
        XCTAssertEqual(bindings.count, 2)
        XCTAssertNotEqual(bindings[0].range, bindings[1].range)
        let updated = try NativeSourceExpressionIndex.replacing(source, range: bindings[1].range, with: "[3]")
        XCTAssertEqual(updated, source.replacingOccurrences(of: "let x = [2]", with: "let x = [3]"))
        XCTAssertEqual(roots.filter { $0.label == "Argument 1" }.count, 2)
    }

    func testUTF8BoundaryAndStringEscaping() throws {
        let source = "????"
        XCTAssertThrowsError(try NativeSourceExpressionIndex.replacing(source, range: 1..<2, with: "x"))
        let quoted = NativeSourceExpressionIndex.quoted("a\"\\\n\t\0??")
        XCTAssertEqual(quoted, "\"a\\\"\\\\\\n\\t\\0??\"")
    }

    @MainActor
    func testCompilerParserValidatesComplexExpressions() async throws {
        try await NativeSourceParameterTransaction.validate("{\"name\": \"????\", \"items\": [\"one\", \"two\"], \"flag\": false}")
        try await NativeSourceParameterTransaction.validate("f\"Value: {selected}\"")
        do {
            try await NativeSourceParameterTransaction.validate("1); wait(2); (3")
            XCTFail("Multiple statements must not validate as one expression")
        } catch {}
    }

    @MainActor
    func testRealV2SourceDictionaryEditRebuildsNativeValues() async throws {
        let original = "// Header ???? ??\nlet data = {\"alpha\": \"FIRST\", \"beta\": [\"OLD_VALUE\", \"NEXT\"]}\nshow(data[\"alpha\"])\n// footer\n"
        let compiled = try await CherriCompiler.compile(source: original, name: "NativeComplexSource", mode: "v2")
        let catalog = try await CherriCompiler.actionCatalog()
        let regions = NativeSourceParameterTransaction.regions(compiled: compiled, catalog: catalog)
        let region = try XCTUnwrap(regions.first { $0.label == "data" && $0.origin == .binding })
        let sourceIndex = try NativeSourceExpressionIndex(original)
        let expression = sourceIndex.text(region.range)
        let dict = try XCTUnwrap(NativeSourceCollection(expression))
        let beta = try XCTUnwrap(dict.rows.last)
        let list = try XCTUnwrap(NativeSourceCollection(dict.index.text(beta.value)))
        let changedList = try list.replacing(list.rows[0].value, with: "\"NEW_VALUE\"")
        let replacement = try dict.replacing(beta.value, with: changedList)
        let edit = NativeSourceParameterEdit(compilationID: compiled.id, region: region,
                                             expectedExpression: expression, replacement: replacement)
        let tx = CherriPreviewEditTransaction(original: compiled, buildGeneration: 1, editGeneration: 1)
        var publications: [(String, CompiledShortcut)] = []
        let result = try await NativeSourceParameterTransaction.apply(edit, transaction: tx, catalog: catalog,
            compile: { try await CherriCompiler.compile(request: $0) }, isCurrent: { true },
            publish: { publications.append(($0,$1)) })
        XCTAssertTrue(result)
        XCTAssertEqual(publications.count, 1)
        let updated = try XCTUnwrap(publications.first)
        XCTAssertEqual(Array(updated.0.utf8), Array(original.replacingOccurrences(of: "OLD_VALUE", with: "NEW_VALUE").utf8))
        let plist = try PropertyListSerialization.propertyList(from: updated.1.plist, options: [], format: nil)
        XCTAssertTrue(contains(plist, string: "NEW_VALUE"))
        XCTAssertFalse(contains(plist, string: "OLD_VALUE"))
        XCTAssertTrue(contains(plist, string: "NEXT"))
    }

    @MainActor
    func testStaleAndFailedCompileDoNotPublish() async throws {
        let original = "let values = [\"a\", \"b\"]\nshow(values[0])\n"
        let compiled = try await CherriCompiler.compile(source: original, name: "NativeComplexStale", mode: "v2")
        let catalog = try await CherriCompiler.actionCatalog()
        let region = try XCTUnwrap(NativeSourceParameterTransaction.regions(compiled: compiled, catalog: catalog).first { $0.label == "values" })
        let expression = try NativeSourceExpressionIndex(original).text(region.range)
        let tx = CherriPreviewEditTransaction(original: compiled, buildGeneration: 1, editGeneration: 1)
        var builds = 0, publications = 0
        let edit = NativeSourceParameterEdit(compilationID: compiled.id, region: region, expectedExpression: expression, replacement: "[\"new\"]")
        let stale = try await NativeSourceParameterTransaction.apply(edit, transaction: tx, catalog: catalog,
            compile: { request in builds += 1; return try await CherriCompiler.compile(request: request) },
            isCurrent: { false }, publish: { _,_ in publications += 1 })
        XCTAssertFalse(stale)
        XCTAssertEqual(builds, 0)
        do {
            _ = try await NativeSourceParameterTransaction.apply(edit, transaction: tx, catalog: catalog,
                compile: { _ in builds += 1; throw CocoaError(.fileReadCorruptFile) },
                isCurrent: { true }, publish: { _,_ in publications += 1 })
            XCTFail("Failed compile must be reported")
        } catch {}
        XCTAssertEqual(builds, 1)
        XCTAssertEqual(publications, 0)
    }

    private func contains(_ value: Any, string: String) -> Bool {
        if let text = value as? String { return text == string }
        if let dictionary = value as? [String: Any] { return dictionary.values.contains { contains($0, string: string) } }
        if let array = value as? [Any] { return array.contains { contains($0, string: string) } }
        return false
    }
}
