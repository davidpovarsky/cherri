import Foundation
import XCTest
@testable import Cherri

final class NativeSourceParameterTests: XCTestCase {
    func testNestedDraftEditsPreserveCommentsAndUnicode() throws {
        let source = "{\n    \"\u{05e9}\u{05dc}\u{05d5}\u{05dd}\": [\"a\", \"b\"], // keep comment\n    \"flag\": false\n}"
        let outer = try XCTUnwrap(NativeSourceCollection(source))
        XCTAssertEqual(outer.kind, .dictionary)
        let first = try XCTUnwrap(outer.rows.first)
        let inner = try XCTUnwrap(NativeSourceCollection(outer.index.text(first.value)))
        let value = try XCTUnwrap(inner.rows.last)
        let nested = try inner.replacing(value.value, with: NativeSourceExpressionIndex.quoted("\u{05d7}\u{05d3}\u{05e9} \u{1f642}"))
        let result = try outer.replacing(first.value, with: nested)
        XCTAssertEqual(Array(result.utf8), Array(source.replacingOccurrences(of: "\"b\"", with: "\"\u{05d7}\u{05d3}\u{05e9} \u{1f642}\"").utf8))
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
        let source = "\u{05e9}\u{05dc}\u{05d5}\u{05dd}\u{1f642}"
        XCTAssertEqual(source.utf8.count, 12)
        XCTAssertThrowsError(try NativeSourceExpressionIndex.replacing(source, range: 1..<2, with: "x"))
        XCTAssertThrowsError(try NativeSourceExpressionIndex.replacing(source, range: 9..<10, with: "x"))
        XCTAssertEqual(Array(try NativeSourceExpressionIndex.replacing(source, range: 8..<12, with: "x").utf8),
                       Array("\u{05e9}\u{05dc}\u{05d5}\u{05dd}x".utf8))
        let quoted = NativeSourceExpressionIndex.quoted("a\"\\\n\t\0\u{05e9}\u{1f642}")
        XCTAssertEqual(quoted, "\"a\\\"\\\\\\n\\t\\0\u{05e9}\u{1f642}\"")

        let hebrew = "\u{05E9}\u{05DC}\u{05D5}\u{05DD}"
        XCTAssertEqual(hebrew.utf8.count, 8)
        XCTAssertThrowsError(try NativeSourceExpressionIndex.replacing(hebrew, range: 0..<1, with: "x"))
        XCTAssertThrowsError(try NativeSourceExpressionIndex.replacing(hebrew, range: 3..<3, with: "x"))
        XCTAssertEqual(try NativeSourceExpressionIndex.replacing(hebrew, range: 0..<2, with: "x"), "x\u{05DC}\u{05D5}\u{05DD}")
        let emoji = "a\u{1F352}b"
        XCTAssertEqual(emoji.utf8.count, 6)
        for i in 2...4 {
            XCTAssertThrowsError(try NativeSourceExpressionIndex.replacing(emoji, range: i..<i, with: "x"))
        }
        XCTAssertEqual(try NativeSourceExpressionIndex.replacing(emoji, range: 1..<5, with: "x"), "axb")
        let quotedCherry = NativeSourceExpressionIndex.quoted("a\"\\\n\t\0\u{1F352}")
        XCTAssertEqual(quotedCherry, "\"a\\\"\\\\\\n\\t\\0\u{1F352}\"")
    }

    @MainActor
    func testCompilerParserValidatesComplexExpressions() async throws {
        try await NativeSourceParameterTransaction.validate("{\"name\": \"\u{05e9}\u{05dc}\u{05d5}\u{05dd}\", \"items\": [\"one\", \"two\"], \"flag\": false}")
        try await NativeSourceParameterTransaction.validate("f\"Value: {selected}\"")
        do {
            try await NativeSourceParameterTransaction.validate("1); wait(2); (3")
            XCTFail("Multiple statements must not validate as one expression")
        } catch {}
    }

    @MainActor
    func testRealV2SourceDictionaryEditRebuildsNativeValues() async throws {
        let original = "// Header \u{05e9}\u{05dc}\u{05d5}\u{05dd} \u{1f642}\nlet data = {\"alpha\": \"FIRST\", \"beta\": [\"OLD_VALUE\", \"NEXT\"]}\nshow(data[\"alpha\"])\n// footer\n"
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

    func testDictionaryAppendAvoidsEscapedAndRawKeyCollisions() throws {
        let cases = [
            ("{\"key\": 1}", "key2"),
            ("{\"\\u006bey\": 1}", "key2"),
            ("{r\"key\": 1}", "key2"),
            ("{\"key\": 1, \"\\u006bey2\": 2}", "key3")
        ]
        for (source, expectedKey) in cases {
            let original = try XCTUnwrap(NativeSourceCollection(source))
            let added = try XCTUnwrap(NativeSourceCollection(try original.appending()))
            XCTAssertEqual(added.rows.count, original.rows.count + 1)
            for (before, after) in zip(original.rows, added.rows) {
                XCTAssertEqual(Array(original.index.text(before.entry).utf8), Array(added.index.text(after.entry).utf8))
            }
            let last = try XCTUnwrap(added.rows.last)
            XCTAssertEqual(added.index.text(try XCTUnwrap(last.key)), "\"\(expectedKey)\"")
        }
    }

    func testDictionaryAppendRefusesComputedKeysWithoutMutation() throws {
        for source in ["{chosen: 1}", "{f\"key\": 1}", "{\"\\0\": 1}", "{r\"a\" + r\"b\": 1}"] {
            let original = try XCTUnwrap(NativeSourceCollection(source))
            XCTAssertThrowsError(try original.appending()) { error in
                guard let failure = error as? NativeSourceExpressionIndex.Failure,
                      case .unresolvedDictionaryKey = failure else {
                    return XCTFail("Expected an unresolved key, got \(error)")
                }
            }
            XCTAssertEqual(Array(original.index.source.utf8), Array(source.utf8))
        }
    }

    func testVariableChoicesPreserveExactUnicodeSpellings() {
        let composed = "caf\u{00e9}", decomposed = "cafe\u{0301}"
        XCTAssertEqual(composed, decomposed, "Fixture must expose Swift's canonical String equality")
        let choices = NativeSourceVariableChoice.choices(from: [composed, decomposed, composed, "not a name", "1invalid"])
        XCTAssertEqual(choices.count, 2)
        XCTAssertEqual(Set(choices.map(\.id)), Set([Data(composed.utf8), Data(decomposed.utf8)]))
        XCTAssertNotEqual(choices[0].id, choices[1].id)
    }

    func testVariableChoicesUseMobileKindsInsteadOfLSPKinds() {
        let items = [
            CherriCompletionItem(label: "show", kind: 0),
            CherriCompletionItem(label: "selected", kind: 1),
            CherriCompletionItem(label: "input", kind: 2, insertText: "input: "),
            CherriCompletionItem(label: "Color", kind: 3),
            CherriCompletionItem(label: "return", kind: 4),
            CherriCompletionItem(label: "repeat", kind: 5),
            CherriCompletionItem(label: "Record", kind: 6),
            CherriCompletionItem(label: "lspConstant", kind: 21),
            CherriCompletionItem(label: "futureKind", kind: 999),
            CherriCompletionItem(label: "selected", kind: 1),
            CherriCompletionItem(label: "not a binding", kind: 1)
        ]
        XCTAssertEqual(NativeSourceVariableChoice.choices(from: items).map(\.name), ["selected"])
    }

    func testMobileVariableChoicesPreserveExactUnicodeSpellings() {
        let composed = "caf\u{00e9}", decomposed = "cafe\u{0301}"
        let items = [
            CherriCompletionItem(label: composed, kind: 1),
            CherriCompletionItem(label: decomposed, kind: 1),
            CherriCompletionItem(label: composed, kind: 1),
            CherriCompletionItem(label: "\u{05e9}\u{05dc}\u{05d5}\u{05dd}", kind: 1)
        ]
        let choices = NativeSourceVariableChoice.choices(from: items)
        XCTAssertEqual(choices.count, 3)
        XCTAssertEqual(Set(choices.map(\.id)), Set(items.map { Data($0.label.utf8) }))
    }

    @MainActor
    func testRealMobileVariableChoicesIncludeFunctionBindings() async throws {
        let source = "function greet(person: Text) -> Void {\n    let local = \"hello\"\n    show(person)\n}\nlet outer = \"world\"\ngreet(outer)\n"
        let items = try await CherriCompiler.complete(source: source, line: 3, column: 10)
        let choices = NativeSourceVariableChoice.choices(from: items)
        XCTAssertTrue(choices.contains { $0.name == "person" },
                      "A lexical function argument must be available as a value")
        XCTAssertTrue(choices.contains { $0.name == "local" },
                      "The current function's local binding must be available")
        XCTAssertFalse(choices.contains { ["show", "Text", "input"].contains($0.name) },
                       "Actions, types and named-argument labels are not variable values")
    }

    func testNestedCompletionContextUsesCurrentDraftAndUTF8Offset() throws {
        let prefix = "// \u{05e9}\u{05dc}\u{05d5}\u{05dd}\nlet values = "
        let original = "[\"old\", [0]]", suffix = "\nshow(values)\n"
        let draft = "[\"changed\u{1f642}\", [1, 2]]"
        let collection = try XCTUnwrap(NativeSourceCollection(draft))
        let range = try XCTUnwrap(collection.rows.last).value
        let context = try NativeSourceExpressionIndex.completionContext(
            prefix + original + suffix, offset: prefix.utf8.count, original: original, draft: draft, selection: range
        )
        XCTAssertEqual(Array(context.source.utf8), Array((prefix + draft + suffix).utf8))
        XCTAssertEqual(context.offset, prefix.utf8.count + range.lowerBound)
        let nested = "[\"\u{05e9}\u{05dc}\u{05d5}\u{05dd}\", 2]"
        let inner = try XCTUnwrap(NativeSourceCollection(nested))
        let child = try NativeSourceExpressionIndex.completionContext(
            context.source, offset: context.offset, original: collection.index.text(range),
            draft: nested, selection: try XCTUnwrap(inner.rows.last).value
        )
        XCTAssertEqual(Array(child.source.utf8), Array((prefix + "[\"changed\u{1f642}\", " + nested + "]" + suffix).utf8))
        XCTAssertEqual(Array(child.source.utf8)[child.offset], 50)
        XCTAssertThrowsError(try NativeSourceExpressionIndex.completionContext(
            prefix + original + suffix, offset: prefix.utf8.count, original: "[1]", draft: draft, selection: range
        ))
    }

    @MainActor
    func testCancellationBeforeValidationAndAfterRebuildDoesNotPublish() async throws {
        let cancelledValidation = Task { @MainActor in
            withUnsafeCurrentTask { $0?.cancel() }
            do {
                try await NativeSourceParameterTransaction.validate("[1]")
                return false
            } catch is CancellationError {
                return true
            } catch {
                return false
            }
        }
        let validationWasCancelled = await cancelledValidation.value
        XCTAssertTrue(validationWasCancelled)

        let source = "let values = [\"old\"]\nshow(values[0])\n"
        let compiled = try await CherriCompiler.compile(source: source, name: "NativeComplexCancellation", mode: "v2")
        let catalog = try await CherriCompiler.actionCatalog()
        let region = try XCTUnwrap(NativeSourceParameterTransaction.regions(compiled: compiled, catalog: catalog)
            .first { $0.label == "values" && $0.origin == .binding })
        let expression = try NativeSourceExpressionIndex(source).text(region.range)
        let replacement = "[\"new\"]"
        let updated = try NativeSourceExpressionIndex.replacing(source, range: region.range, with: replacement)
        let rebuilt = try await CherriCompiler.compile(request: compiled.sourceRequest.replacingSource(updated))
        let edit = NativeSourceParameterEdit(compilationID: compiled.id, region: region,
                                             expectedExpression: expression, replacement: replacement)
        let transaction = CherriPreviewEditTransaction(original: compiled, buildGeneration: 1, editGeneration: 1)
        let task = Task { @MainActor in
            var publications = 0
            let applied = try await NativeSourceParameterTransaction.apply(edit, transaction: transaction, catalog: catalog,
                compile: { request in
                    XCTAssertEqual(request, rebuilt.sourceRequest)
                    withUnsafeCurrentTask { $0?.cancel() }
                    return rebuilt
                }, isCurrent: { true }, publish: { _, _ in publications += 1 })
            return (applied, publications)
        }
        let result = try await task.value
        XCTAssertFalse(result.0)
        XCTAssertEqual(result.1, 0)
    }

    @MainActor
    func testActualCompilerNamedDictionaryAndListCardsLinkToSource() async throws {
        let source = "let settings = {\"age\": 25, \"values\": [\"first\", \"second\"]}\nlet fruits = [\"apple\", \"pear\"]\nshow(settings[\"age\"])\nshow(fruits[0])\n"
        let compiled = try await CherriCompiler.compile(source: source, name: "NativeSourceCards", mode: "v2")
        let catalog = try await CherriCompiler.actionCatalog()
        let actions = try NativeShortcutAction.decode(compiled.plist)
        let regions = NativeSourceParameterTransaction.regions(compiled: compiled, catalog: catalog)
        let mapped = NativeSourceParameterTransaction.mappedRegions(compiled: compiled, all: regions, actions: actions)
        let settings = try XCTUnwrap(actions.first { ($0.parameters["CustomOutputName"] as? String) == "settings" && $0.identifier == "is.workflow.actions.dictionary" })
        let fruits = try XCTUnwrap(actions.first { ($0.parameters["CustomOutputName"] as? String) == "fruits" && $0.identifier == "is.workflow.actions.list" })
        XCTAssertEqual(mapped[settings.id]?.first?.label, "settings")
        XCTAssertEqual(mapped[fruits.id]?.first?.label, "fruits")
        XCTAssertEqual(mapped[settings.id]?.first?.origin, .binding)
        XCTAssertEqual(mapped[fruits.id]?.first?.origin, .binding)
    }

    func testNamedCollectionLinkDoesNotGuessAmbiguousOrRawOrigins() throws {
        let source = "let data = [1]\nif true {\n let data = [2]\n}\nlet Dictionary = {\"k\": 1}\nvar mutable = [3]\nlet valid = [4]\n"
        let index = try NativeSourceExpressionIndex(source)
        let regions = index.regions(actionNames: [])
        let unique = index.uniqueTopLevelCollectionBindings(in: regions)
        XCTAssertEqual(Set(unique.keys), Set([Data("valid".utf8)]))
        let raw = try NativeSourceExpressionIndex("let valid = [1]\nnative.action(\"some\", {})")
        XCTAssertTrue(raw.uniqueTopLevelCollectionBindings(in: raw.regions(actionNames: [])).isEmpty)

        let composed = "caf\u{00e9}", decomposed = "cafe\u{0301}"
        XCTAssertEqual(composed, decomposed, "This fixture exposes canonical String equality")
        let unicode = try NativeSourceExpressionIndex("let \(composed) = [1]\nlet \(decomposed) = [2]\n")
        let separate = unicode.uniqueTopLevelCollectionBindings(in: unicode.regions(actionNames: []))
        XCTAssertEqual(Set(separate.keys), Set([Data(composed.utf8), Data(decomposed.utf8)]))
        let first = try XCTUnwrap(separate[Data(composed.utf8)])
        let second = try XCTUnwrap(separate[Data(decomposed.utf8)])
        XCTAssertEqual(Array(first.label.utf8), Array(composed.utf8))
        XCTAssertEqual(Array(second.label.utf8), Array(decomposed.utf8))
        XCTAssertNotEqual(first.range, second.range)
    }

    private func contains(_ value: Any, string: String) -> Bool {
        if let text = value as? String { return text == string }
        if let dictionary = value as? [String: Any] { return dictionary.values.contains { contains($0, string: string) } }
        if let array = value as? [Any] { return array.contains { contains($0, string: string) } }
        return false
    }
}
