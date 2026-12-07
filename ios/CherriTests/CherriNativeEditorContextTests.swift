import CryptoKit
import Foundation
import XCTest
@testable import Cherri

/// Native consumer controls for the actual document-context C ABI. These do
/// not replay the original compiler or accepted References cohorts.
@MainActor
final class CherriNativeEditorContextTests: XCTestCase {
    private let fixtureURI = "untitled:cherri/context-validation"

    private func digest(_ source: String) -> String {
        SHA256.hash(data: Data(source.utf8)).map { String(format: "%02x", $0) }.joined()
    }

    private func cursor(_ source: String, _ needle: String, last: Bool = false,
                        advance: Int = 0) throws -> CherriCompletionRequest {
        let range = (source as NSString).range(of: needle, options: last ? .backwards : [])
        XCTAssertNotEqual(range.location, NSNotFound)
        return .init(source: source, selection: NSRange(location: range.location + advance, length: 0))
    }

    private func registration(_ source: String, uri: String = "", id: UUID = UUID(),
                              revision: UInt64 = 0) -> CherriLanguageDocumentRegistration {
        .init(context: .init(uri: uri, documentID: id, revision: revision, assetRevision: 0),
              source: source)
    }

    private func range(_ line: Int, _ start: Int, _ end: Int) -> [String: Any] {
        ["start": ["line": line, "character": start], "end": ["line": line, "character": end]]
    }

    private func request(_ method: CherriEditorMethod, source: String,
                         newName: String? = nil) -> CherriNativeEditorRequest {
        .init(method: method,
              textDocument: .init(uri: fixtureURI, version: 7, sha256: digest(source)),
              position: .init(line: 0, character: 0), newName: newName)
    }

    private func wire(_ method: CherriEditorMethod, source: String,
                      payload: [String: Any]) -> [String: Any] {
        var result: [String: Any] = [
            "ok": true, "method": method.rawValue,
            "textDocument": ["uri": fixtureURI, "version": 7, "sha256": digest(source)],
            "documents": [["uri": fixtureURI, "version": 7, "text": source, "sha256": digest(source)]]
        ]
        result.merge(payload) { _, next in next }
        return result
    }

    private func decode(_ value: [String: Any]) throws -> CherriNativeEditorResponse {
        try JSONDecoder().decode(CherriNativeEditorResponse.self,
            from: JSONSerialization.data(withJSONObject: value))
    }

    private func validate(_ value: [String: Any], method: CherriEditorMethod,
                          source: String, at position: CherriCompletionRequest? = nil,
                          newName: String? = nil) throws {
        try CherriNativeEditorValidation.validate(decode(value),
            requested: request(method, source: source, newName: newName),
            sourcePosition: position ?? .init(source: source, selection: .init(location: 0, length: 0)),
            overlays: [fixtureURI: source])
    }

    func testCompletionAppliesOriginalSpanAfterHebrewEmojiAndCRLF() throws {
        let source = "// שָׁלוֹם 🌍\r\nlet value=1\r\nlet copy=valu\r\n"
        let position = try cursor(source, "valu", last: true, advance: 4)
        let value = wire(.completion, source: source, payload: [
            "completion": ["uri": fixtureURI, "version": 7, "languageVersion": "v2",
                           "schemaFingerprint": "fixture-original-metadata",
                           "items": [["label": "value", "kind": 6,
                                      "textEdit": ["range": range(2, 9, 13), "newText": "value"]]]]
        ])
        try validate(value, method: .completion, source: source, at: position)
        let item = try XCTUnwrap(decode(value).completion?.items.first)
        let applied = try XCTUnwrap(position.applying(item, to: position))
        XCTAssertEqual(Array(applied.utf8), Array("// שָׁלוֹם 🌍\r\nlet value=1\r\nlet copy=value\r\n".utf8))
    }

    func testChangedIdentityAndCanonicallyEqualDifferentBytesCannotAuthorizeResponse() throws {
        let original = "// e\u{301}\nlet value=1"
        let normalized = "// \u{e9}\nlet value=1"
        XCTAssertEqual(original, normalized)
        let base = wire(.hover, source: original, payload: ["hover": ["ok": false]])
        for identity in [
            ["uri": "untitled:cherri/other", "version": 7, "sha256": digest(original)] as [String: Any],
            ["uri": fixtureURI, "version": 8, "sha256": digest(original)],
            ["uri": fixtureURI, "version": 7, "sha256": digest(normalized)]
        ] {
            var altered = base; altered["textDocument"] = identity
            XCTAssertThrowsError(try validate(altered, method: .hover, source: original))
        }
        var altered = base
        altered["documents"] = [["uri": fixtureURI, "version": 7, "text": normalized, "sha256": digest(normalized)]]
        XCTAssertThrowsError(try validate(altered, method: .hover, source: original))
    }

    func testUnbackedDefinitionAndSplitSurrogateCannotNavigate() throws {
        let source = "/* 🌍 */ let value=1\n"
        var value = wire(.definition, source: source, payload: [
            "definition": ["ok": true, "uri": "file:///ungranted/foreign.cherri", "range": range(0, 0, 1)]
        ])
        XCTAssertThrowsError(try validate(value, method: .definition, source: source))
        value["definition"] = ["ok": true, "uri": fixtureURI, "range": range(0, 4, 5)]
        XCTAssertThrowsError(try validate(value, method: .definition, source: source))
        let point = CherriWirePosition(line: 0, character: 4)
        XCTAssertNil(CherriSourceNavigation.selection(for: .init(start: point, end: point),
                                                       in: source, allowEmpty: true))
    }

    func testOriginalHeterogeneousRenameEditsPreserveNamedArgumentSemantics() throws {
        let source = "function echo(_value:Text)->Text{return _value}\nlet result=echo(value:\"שלום\")\n"
        let expected = "function echo(_input:Text)->Text{return _input}\nlet result=echo(input:\"שלום\")\n"
        let edits: [[String: Any]] = [
            ["range": range(0, 14, 20), "newText": "_input"],
            ["range": range(0, 40, 46), "newText": "_input"],
            ["range": range(1, 16, 21), "newText": "input"]
        ]
        let identity: [String: Any] = ["uri": fixtureURI, "version": 7, "sha256": digest(source)]
        let value = wire(.rename, source: source, payload: [
            "documentEdits": [["textDocument": identity, "source": expected, "sha256": digest(expected), "edits": edits]]
        ])
        try validate(value, method: .rename, source: source, newName: "_input")
        let applied = try CherriNativeEditorValidation.renamedSource(
            decode(value), requested: request(.rename, source: source, newName: "_input"), original: source)
        XCTAssertEqual(Array(applied.utf8), Array(expected.utf8))
    }

    func testImplicitAliasInsertionUsesTheOriginalZeroLengthEdit() throws {
        let source = "import \"./lib.cherri\"\nlet result=lib.echo(\"x\")\n"
        let expected = "import \"./lib.cherri\" as tools\nlet result=tools.echo(\"x\")\n"
        let value = wire(.renameModuleAlias, source: source, payload: [
            "documentEdits": [[
                "textDocument": ["uri": fixtureURI, "version": 7, "sha256": digest(source)],
                "source": expected, "sha256": digest(expected),
                "edits": [["range": range(0, 21, 21), "newText": " as tools"],
                          ["range": range(1, 11, 14), "newText": "tools"]]
            ]]
        ])
        try validate(value, method: .renameModuleAlias, source: source, newName: "tools")
        XCTAssertEqual(try CherriNativeEditorValidation.renamedSource(decode(value),
            requested: request(.renameModuleAlias, source: source, newName: "tools"), original: source), expected)
    }

    func testOverlappingEditsAndUnexplainedResultBytesCannotPublish() throws {
        let source = "let value=1\nlet other=value\n"
        let expected = "let changed=1\nlet other=changed\n"
        let editA: [String: Any] = ["range": range(0, 4, 9), "newText": "changed"]
        let editB: [String: Any] = ["range": range(1, 10, 15), "newText": "changed"]
        let identity: [String: Any] = ["uri": fixtureURI, "version": 7, "sha256": digest(source)]
        let base = wire(.rename, source: source, payload: [:])
        for (result, edits) in [(expected, [editA, editA, editB]),
                                (expected + "// unexpected\n", [editA, editB])] {
            var altered = base
            altered["documentEdits"] = [["textDocument": identity, "source": result,
                                         "sha256": digest(result), "edits": edits]]
            XCTAssertThrowsError(try validate(altered, method: .rename, source: source, newName: "changed"))
        }
    }

    func testOriginalBridgeKeepsRealUntitledIdentityAndNamedLabelRename() async throws {
        let source = "function echo(_value:Text)->Text{return _value}\nlet result=echo(value:\"שלום\")\n"
        let expected = "function echo(_input:Text)->Text{return _input}\nlet result=echo(input:\"שלום\")\n"
        let service = CherriNativeLanguageDocuments(), owner = UUID()
        let entry = registration(source)
        service.update(owner: owner, registration: entry)
        defer { service.close(owner: owner) }
        let position = try cursor(source, "value:", last: true, advance: 1)
        let capability = try await service.query(owner: owner, sourcePosition: position, method: .renameCapability)
        XCTAssertEqual(capability.response.symbol?.name, "value")
        XCTAssertEqual(capability.response.symbol?.declaredName, "_value")
        XCTAssertEqual(capability.response.symbol?.renameMethod, "rename")
        XCTAssertEqual(capability.request.textDocument.uri, entry.uri)
        XCTAssertNotEqual(entry.uri, "file:///mobile.cherri")
        let renamed = try await service.rename(capability, newName: "_input")
        let proposed = try CherriNativeEditorValidation.renamedSource(
            renamed.response, requested: renamed.request, original: source)
        XCTAssertEqual(Array(proposed.utf8), Array(expected.utf8))
        XCTAssertTrue(service.isCurrent(capability))
        let unchanged = try await service.analyze(owner: owner, source: source)
        XCTAssertTrue(unchanged.valid)
        XCTAssertEqual(unchanged.uri, entry.uri)
    }

    func testClosingOwnerInvalidatesCapabilityEvenWhenReplacementWindowHasSameBytes() async throws {
        let source = "let value=1\nlet other=value\n"
        let service = CherriNativeLanguageDocuments(), oldOwner = UUID(), newOwner = UUID()
        let entry = registration(source)
        service.update(owner: oldOwner, registration: entry)
        let capability = try await service.query(owner: oldOwner,
            sourcePosition: cursor(source, "value"), method: .renameCapability)
        service.close(owner: oldOwner)
        service.update(owner: newOwner, registration: entry)
        defer { service.close(owner: newOwner) }
        XCTAssertFalse(service.isCurrent(capability))
        do {
            _ = try await service.rename(capability, newName: "changed")
            XCTFail("A closed owner cannot publish a rename into a replacement window")
        } catch is CherriReferenceFailure { }
        let current = try await service.analyze(owner: newOwner, source: source)
        XCTAssertTrue(current.valid)
        XCTAssertEqual(current.uri, entry.uri)
    }

    func testDiagnosticsUseActualOwnerAndKeepAnotherDocumentSeparate() async throws {
        let service = CherriNativeLanguageDocuments(), first = UUID(), second = UUID()
        let good = registration("let value=1\nlet other=value\n")
        let bad = registration("let broken =\n")
        service.update(owner: first, registration: good)
        service.update(owner: second, registration: bad)
        defer { service.close(owner: first); service.close(owner: second) }
        let failed = try await service.analyze(owner: second, source: bad.source)
        XCTAssertFalse(failed.valid)
        XCTAssertFalse(failed.diagnostics.isEmpty)
        XCTAssertEqual(failed.uri, bad.uri)
        let definition = try await service.query(owner: first,
            sourcePosition: cursor(good.source, "value", last: true), method: .definition)
        let target = try XCTUnwrap(CherriNativeEditorValidation.definitionTarget(definition.response))
        XCTAssertEqual(target.document.uri, good.uri)
        XCTAssertEqual(Array(target.document.text.utf8), Array(good.source.utf8))
        XCTAssertEqual(target.selection, (good.source as NSString).range(of: "value"))
    }

    func testImportedDefinitionUsesExactOverlayAndRefusesImplicitForeignRename() async throws {
        let directory = FileManager.default.temporaryDirectory.appendingPathComponent("CherriContext-" + UUID().uuidString)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        defer { try? FileManager.default.removeItem(at: directory) }
        let mainURL = directory.appendingPathComponent("main.cherri")
        let libURL = directory.appendingPathComponent("lib.cherri")
        let source = "import \"./lib.cherri\" as kit\nlet result=kit.echo(\"x\")\n"
        let disk = "function echo(value:Text)->Text{return value}\n"
        let overlay = "// exact open Hebrew שלום 🌍 source\n" + disk
        try source.write(to: mainURL, atomically: true, encoding: .utf8)
        try disk.write(to: libURL, atomically: true, encoding: .utf8)
        let service = CherriNativeLanguageDocuments(), owner = UUID(), dependency = UUID()
        service.update(owner: owner, registration: registration(source, uri: mainURL.absoluteString))
        service.update(owner: dependency, registration: registration(overlay, uri: libURL.absoluteString))
        defer { service.close(owner: owner); service.close(owner: dependency) }
        let position = try cursor(source, "echo", advance: 1)
        let found = try await service.query(owner: owner, sourcePosition: position, method: .definition)
        let target = try XCTUnwrap(CherriNativeEditorValidation.definitionTarget(found.response))
        XCTAssertEqual(target.document.uri, libURL.absoluteString)
        XCTAssertEqual(Array(target.document.text.utf8), Array(overlay.utf8))
        XCTAssertEqual(target.location.range.start.line, 1)
        XCTAssertEqual((target.document.text as NSString).substring(with: target.selection), "echo")
        XCTAssertEqual(try String(contentsOf: libURL, encoding: .utf8), disk)
        let capability = try await service.query(owner: owner, sourcePosition: position, method: .renameCapability)
        XCTAssertNil(capability.response.symbol?.renameMethod)
        do {
            _ = try await service.rename(capability, newName: "changed")
            XCTFail("An imported declaration must not be rewritten through the current document")
        } catch is CherriReferenceFailure { }
        service.close(owner: dependency)
        try FileManager.default.removeItem(at: libURL)
        do {
            _ = try await service.query(owner: owner, sourcePosition: position, method: .definition)
            XCTFail("A closed, removed dependency cannot be served from an old overlay")
        } catch is CherriReferenceFailure { }
    }

    func testOriginalTypeAndEnumRenameUseTheirExplicitCapability() async throws {
        let source = "type Label=Text\nenum Mode { Ready=\"ready\", Done=\"done\" }\nfunction echo(value:Label)->Label{return value}\nlet original:Label=\"original\"\nlet state:Mode=.Ready\nlet result=echo(original)\n// original Label Ready\n"
        for (name, replacement, kind) in [("Label", "Caption", "type"), ("Mode", "State", "enum")] {
            let service = CherriNativeLanguageDocuments(), owner = UUID()
            let entry = registration(source)
            service.update(owner: owner, registration: entry)
            defer { service.close(owner: owner) }
            let capability = try await service.query(owner: owner,
                sourcePosition: cursor(source, name, advance: 1), method: .renameCapability)
            XCTAssertEqual(capability.response.symbol?.kind, kind)
            XCTAssertEqual(capability.response.symbol?.renameMethod, "renameTypeSymbol")
            let renamed = try await service.rename(capability, newName: replacement)
            XCTAssertEqual(renamed.request.method, .renameTypeSymbol)
            let marker = try XCTUnwrap(source.range(of: "// original"))
            let expected = String(source[..<marker.lowerBound]).replacingOccurrences(of: name, with: replacement)
                + String(source[marker.lowerBound...])
            XCTAssertEqual(try CherriNativeEditorValidation.renamedSource(renamed.response,
                requested: renamed.request, original: source), expected)
            XCTAssertTrue(service.isCurrent(capability))
        }
    }

    func testOriginalImplicitAliasRenameUsesRealFileContextAndInsertion() async throws {
        let directory = FileManager.default.temporaryDirectory.appendingPathComponent("CherriAlias-" + UUID().uuidString)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: false)
        defer { try? FileManager.default.removeItem(at: directory) }
        let mainURL = directory.appendingPathComponent("main.cherri")
        let libURL = directory.appendingPathComponent("lib.cherri")
        let source = "import \"./lib.cherri\"\nlet result=lib.echo(\"x\")\n"
        let expected = "import \"./lib.cherri\" as tools\nlet result=tools.echo(\"x\")\n"
        try "function echo(value:Text)->Text{return value}\n".write(to: libURL, atomically: true, encoding: .utf8)
        try source.write(to: mainURL, atomically: true, encoding: .utf8)
        let service = CherriNativeLanguageDocuments(), owner = UUID()
        service.update(owner: owner, registration: registration(source, uri: mainURL.absoluteString))
        defer { service.close(owner: owner) }
        let capability = try await service.query(owner: owner,
            sourcePosition: cursor(source, "lib.echo", advance: 1), method: .renameCapability)
        XCTAssertEqual(capability.response.symbol?.renameMethod, "renameModuleAlias")
        let renamed = try await service.rename(capability, newName: "tools")
        XCTAssertEqual(renamed.request.method, .renameModuleAlias)
        XCTAssertEqual(try CherriNativeEditorValidation.renamedSource(renamed.response,
            requested: renamed.request, original: source), expected)
        XCTAssertTrue(renamed.response.documentEdits?.first?.edits.contains {
            $0.range.start == $0.range.end && $0.newText == " as tools"
        } == true)
        XCTAssertEqual(try String(contentsOf: mainURL, encoding: .utf8), source)
    }
}


extension CherriNativeEditorContextTests {
    func testOriginalEnumMemberRenamePreservesImplicitAndExplicitWireValues() async throws {
        for explicit in [false, true] {
            let declaration = explicit ? "Ready=\"wire-ready\"" : "Ready"
            let source = "// 😀 שלום\r\nenum Mode{\(declaration),Done=\"done\"}\r\nlet a:Mode=.Ready\r\n"
            let wire = explicit ? "wire-ready" : "Ready"
            let expected = "// 😀 שלום\r\nenum Mode{Available=\"\(wire)\",Done=\"done\"}\r\nlet a:Mode=.Available\r\n"
            let service = CherriNativeLanguageDocuments(), owner = UUID()
            let entry = registration(source)
            service.update(owner: owner, registration: entry)
            defer { service.close(owner: owner) }
            let capability = try await service.query(owner: owner,
                sourcePosition: cursor(source, "Ready", last: true, advance: 1),
                method: .renameCapability)
            XCTAssertEqual(capability.response.symbol?.kind, "enumMember")
            XCTAssertEqual(capability.response.symbol?.name, "Ready")
            XCTAssertEqual(capability.response.symbol?.renameMethod, "renameEnumMember")
            let renamed = try await service.rename(capability, newName: "Available")
            XCTAssertEqual(renamed.request.method, .renameEnumMember)
            XCTAssertEqual(renamed.request.textDocument.uri, entry.uri)
            let proposal = try CherriNativeEditorValidation.renamedSource(
                renamed.response, requested: renamed.request, original: source)
            XCTAssertEqual(Array(proposal.utf8), Array(expected.utf8))
            let changes = try XCTUnwrap(renamed.response.documentEdits?.first)
            XCTAssertEqual(changes.edits.count, 2)
            XCTAssertEqual(changes.edits.first?.newText,
                           explicit ? "Available" : "Available=\"Ready\"")
            XCTAssertTrue(service.isCurrent(capability))
            let unchanged = try await service.analyze(owner: owner, source: source)
            XCTAssertTrue(unchanged.valid)
            XCTAssertEqual(unchanged.uri, entry.uri)
        }
    }

    func testOriginalEnumMemberRenameRefusesCollisionAndStaleOwner() async throws {
        let source = "enum Mode{Ready,Done=\"done\"}\nlet state:Mode=.Ready\n"
        let service = CherriNativeLanguageDocuments(), owner = UUID(), documentID = UUID()
        let entry = registration(source, id: documentID)
        service.update(owner: owner, registration: entry)
        defer { service.close(owner: owner) }
        let capability = try await service.query(owner: owner,
            sourcePosition: cursor(source, "Ready", last: true, advance: 1),
            method: .renameCapability)
        XCTAssertEqual(capability.response.symbol?.renameMethod, "renameEnumMember")
        do {
            _ = try await service.rename(capability, newName: "Done")
            XCTFail("A rename cannot rebind another member of the original enum")
        } catch is CherriReferenceFailure { }
        XCTAssertTrue(service.isCurrent(capability))
        let current = try await service.analyze(owner: owner, source: source)
        XCTAssertTrue(current.valid)
        service.update(owner: owner, registration: registration(
            "// changed\n" + source, id: documentID, revision: 1))
        XCTAssertFalse(service.isCurrent(capability))
        do {
            _ = try await service.rename(capability, newName: "Available")
            XCTFail("A stale enum capability cannot publish into a changed document")
        } catch is CherriReferenceFailure { }
    }
}
