import CryptoKit
import Foundation
import XCTest
@testable import Cherri

/// New Swift consumer acceptance. Original Go reference cohorts are not replayed.
@MainActor
final class CherriSymbolReferencesTests: XCTestCase {
    private let uri = "file:///references/main.cherri"

    private func digest(_ source: String) -> String {
        SHA256.hash(data: Data(source.utf8)).map { String(format: "%02x", $0) }.joined()
    }

    private func document(_ uri: String, _ source: String, version: Int? = 7,
                          sha256: String? = nil) -> CherriReferenceDocument {
        .init(uri: uri, version: version, text: source, sha256: sha256 ?? digest(source))
    }

    private func location(_ uri: String, line: Int, start: Int, end: Int,
                          name: String, declaration: Bool) -> CherriReferenceLocation {
        .init(uri: uri, range: .init(start: .init(line: line, character: start),
                                    end: .init(line: line, character: end)),
              name: name, declaration: declaration)
    }

    private func request(_ uri: String? = nil, version: Int = 7) -> CherriReferenceRequest {
        .init(textDocument: .init(uri: uri ?? self.uri, version: version),
              position: .init(line: 0, character: 4))
    }

    private func response(_ documents: [CherriReferenceDocument],
                          _ locations: [CherriReferenceLocation],
                          identity: CherriReferenceRequest.Document? = nil,
                          coverage: String = "authorized-import-closure") -> CherriReferenceResponse {
        .init(ok: true, error: nil, textDocument: identity ?? request().textDocument,
              coverage: coverage, documents: documents, locations: locations)
    }

    private func registration(_ source: String, uri: String = "", id: UUID = UUID(),
                              revision: UInt64 = 0) -> CherriLanguageDocumentRegistration {
        .init(context: .init(uri: uri, documentID: id, revision: revision, assetRevision: 0),
              source: source)
    }

    private func cursor(_ source: String, at symbol: String, backwards: Bool = false) throws -> CherriCompletionRequest {
        let range = (source as NSString).range(of: symbol, options: backwards ? .backwards : [])
        XCTAssertNotEqual(range.location, NSNotFound)
        return .init(source: source, selection: NSRange(location: range.location, length: 0))
    }

    func testTwoAuthorizedSnapshotsPreserveHebrewEmojiCRLFAndExactSelections() throws {
        let source = "// שָׁלוֹם 🌍\r\nlet value=1\r\nlet other=value\r\n"
        let importedURI = "file:///references/lib.cherri"
        let imported = "// e\u{301} 🌍\r\nlet value=2\r\n"
        let declared = location(uri, line: 1, start: 4, end: 9, name: "value", declaration: true)
        let used = location(uri, line: 2, start: 10, end: 15, name: "value", declaration: false)
        let other = location(importedURI, line: 1, start: 4, end: 9, name: "value", declaration: true)
        let targets = try CherriReferenceValidation.targets(
            response([document(uri, source), document(importedURI, imported, version: nil)], [declared, used, other]),
            requested: request(), source: source, overlays: [uri: source])
        XCTAssertEqual(targets.count, 3)
        XCTAssertEqual(targets.map { ($0.document.text as NSString).substring(with: $0.selection) },
                       ["value", "value", "value"])
        XCTAssertEqual(targets[0].selection, (source as NSString).range(of: "value"))
        XCTAssertEqual(targets[1].selection, (source as NSString).range(of: "value", options: .backwards))
        XCTAssertEqual(Array(targets[2].document.text.utf8), Array(imported.utf8))
        XCTAssertEqual(targets[2].linePreview, "let value=2")
        XCTAssertEqual(Array(targets[0].navigation.source.utf8), Array(source.utf8))
        XCTAssertFalse(targets[1].navigation.message.contains("Definition"))
    }

    func testCanonicalUnicodeEqualityDoesNotAuthorizeChangedSourceBytes() {
        let original = "// e\u{301}\nlet value=1"
        let normalized = "// \u{e9}\nlet value=1"
        XCTAssertEqual(original, normalized)
        XCTAssertThrowsError(try CherriReferenceValidation.targets(
            response([document(uri, normalized)], []), requested: request(),
            source: original, overlays: [uri: original]))
    }

    func testWrongDocumentVersionURIOrCoverageCannotNavigate() {
        let source = "let value=1"
        let docs = [document(uri, source)]
        let invalid = [
            response(docs, [], identity: .init(uri: "file:///references/other.cherri", version: 7)),
            response(docs, [], identity: .init(uri: uri, version: 8)),
            response(docs, [], coverage: "current-document-only"),
            CherriReferenceResponse(ok: true, error: nil, textDocument: nil,
                                    coverage: "authorized-import-closure", documents: docs, locations: []),
        ]
        for reply in invalid {
            XCTAssertThrowsError(try CherriReferenceValidation.targets(
                reply, requested: request(), source: source, overlays: [uri: source]))
        }
    }

    func testForgedSnapshotDigestAndMissingEntryAreRejected() {
        let source = "let value=1"
        for docs in [[document(uri, source, sha256: String(repeating: "0", count: 64))],
                     [document("file:///references/lib.cherri", source)], []] {
            XCTAssertThrowsError(try CherriReferenceValidation.targets(
                response(docs, []), requested: request(), source: source, overlays: [uri: source]))
        }
    }

    func testOpenDependencyMustMatchItsExactOverlayAndVersion() {
        let source = "let value=1", dependency = "file:///references/lib.cherri"
        for stale in [document(dependency, "let x=2", version: 7),
                      document(dependency, "let x=1", version: nil),
                      document(dependency, "let x=1", version: 6)] {
            XCTAssertThrowsError(try CherriReferenceValidation.targets(
                response([document(uri, source), stale], []), requested: request(),
                source: source, overlays: [uri: source, dependency: "let x=1"]))
        }
    }

    func testDuplicateSnapshotsDuplicateLocationsAndUnbackedLocationsAreRejected() {
        let source = "let value=1"
        let doc = document(uri, source)
        let loc = location(uri, line: 0, start: 4, end: 9, name: "value", declaration: true)
        let absent = location("file:///references/missing.cherri", line: 0, start: 4, end: 9,
                              name: "value", declaration: false)
        for reply in [response([doc, doc], [loc]), response([doc], [loc, loc]),
                      response([doc], [absent])] {
            XCTAssertThrowsError(try CherriReferenceValidation.targets(
                reply, requested: request(), source: source, overlays: [uri: source]))
        }
    }

    func testReturnedNameAndEveryUTF16BoundaryMustMatchTheOriginalText() {
        let source = "🌍 value\r\n"
        let invalid = [
            location(uri, line: 0, start: 3, end: 8, name: "other", declaration: false),
            location(uri, line: 0, start: 1, end: 2, name: "🌍", declaration: false),
            location(uri, line: 0, start: 3, end: Int.max, name: "value", declaration: false),
            location(uri, line: 0, start: 8, end: 9, name: "\r", declaration: false),
            location(uri, line: -1, start: 0, end: 1, name: "v", declaration: false),
        ]
        for loc in invalid {
            XCTAssertThrowsError(try CherriReferenceValidation.targets(
                response([document(uri, source)], [loc]), requested: request(),
                source: source, overlays: [uri: source]))
        }
    }

    func testEmptyVerifiedReferenceSetIsAValidResult() throws {
        let source = "let value=1"
        let result = try CherriReferenceValidation.targets(
            response([document(uri, source)], []), requested: request(),
            source: source, overlays: [uri: source])
        XCTAssertTrue(result.isEmpty)
    }

    func testUntitledDocumentsHaveStableDistinctIdentityAndNoFileAuthority() {
        let one = registration("let value=1"), two = registration("let value=1")
        XCTAssertNotEqual(one.uri, two.uri)
        XCTAssertTrue(one.uri.hasPrefix("untitled:cherri/"))
        XCTAssertNil(one.context.fileURL)
        XCTAssertTrue(CherriLanguageDocumentState.isInScope(one.uri, entry: one.uri))
        XCTAssertFalse(CherriLanguageDocumentState.isInScope(two.uri, entry: one.uri))
        XCTAssertFalse(CherriLanguageDocumentState.isInScope(uri, entry: one.uri))
    }

    func testOverlayScopeUsesPathComponentsAndRejectsParentSiblingAndRemoteURI() {
        XCTAssertTrue(CherriLanguageDocumentState.isInScope(
            "file:///references/sub/lib.cherri", entry: uri))
        for target in ["file:///references-sibling/lib.cherri", "file:///outside.cherri",
                       "file:///references/../outside.cherri", "https://example.invalid/references/lib.cherri"] {
            XCTAssertFalse(CherriLanguageDocumentState.isInScope(target, entry: uri))
        }
    }

    func testDifferentWindowBytesRemainConflictingEvenWhenSwiftStringsCompareEqual() {
        let a = registration("// e\u{301}\nlet value=1", uri: uri)
        let b = registration("// \u{e9}\nlet value=1", uri: uri)
        XCTAssertEqual(a.source, b.source)
        let state = CherriLanguageDocumentState(generation: 7, owners: [UUID(): a, UUID(): b])
        XCTAssertEqual(state.documents().conflicts, [uri])
        XCTAssertNil(state.documents().consistent[uri])
    }

    func testOriginalBridgeResolvesFunctionAndInvalidatesAnEditedWindow() async throws {
        let service = CherriNativeLanguageDocuments(), owner = UUID()
        let source = "function echo(value:Text)->Text{return value}\nlet result=echo(\"echo\")\n// echo\n"
        let original = registration(source)
        service.update(owner: owner, registration: original)
        defer { service.close(owner: owner) }
        let result = try await service.find(owner: owner, sourcePosition: cursor(source, at: "echo"))
        XCTAssertEqual(result.targets.count, 2)
        XCTAssertEqual(result.targets.map(\.location.declaration), [true, false])
        XCTAssertEqual(result.targets.map(\.location.range.start.line), [0, 1])
        XCTAssertEqual(result.targets.map(\.location.range.start.character), [9, 11])
        XCTAssertTrue(result.targets.allSatisfy { $0.document.uri == original.uri && $0.location.name == "echo" })
        XCTAssertTrue(service.isCurrent(result))
        service.update(owner: owner, registration: registration(source + "\n", id: original.context.documentID, revision: 1))
        XCTAssertFalse(service.isCurrent(result))
        do {
            _ = try await service.refreshed(result.targets[0], in: result)
            XCTFail("An old reference must not survive a real source revision")
        } catch let error as CherriReferenceFailure {
            XCTAssertEqual(error.message, CherriReferenceText.stale)
        }
    }

    func testOriginalBridgeDistinguishesOuterVariableFromParameterStringAndComment() async throws {
        let service = CherriNativeLanguageDocuments(), owner = UUID()
        let source = "let value=1\nfunction pick(value:Number)->Number{return value}\nlet other=value\nlet same=\"value\"\n// value\n"
        service.update(owner: owner, registration: registration(source))
        defer { service.close(owner: owner) }
        let result = try await service.find(owner: owner, sourcePosition: cursor(source, at: "value"))
        XCTAssertEqual(result.targets.count, 2)
        XCTAssertEqual(result.targets.map(\.location.range.start.line), [0, 2])
        XCTAssertEqual(result.targets.map(\.location.range.start.character), [4, 10])
        XCTAssertEqual(result.targets.map(\.location.declaration), [true, false])
    }

    func testOriginalBridgeReadsAuthorizedImportOverlayThenRefusesRemovedDependency() async throws {
        let root = FileManager.default.temporaryDirectory.appendingPathComponent("CherriReference-" + UUID().uuidString)
        try FileManager.default.createDirectory(at: root, withIntermediateDirectories: false)
        defer { try? FileManager.default.removeItem(at: root) }
        let mainURL = root.appendingPathComponent("main.cherri"), libURL = root.appendingPathComponent("lib.cherri")
        let main = "import \"./lib.cherri\" as kit\nlet result=kit.echo(\"x\")\n"
        let disk = "function echo(value:Text)->Text{return value}\n"
        let overlay = "// original overlay\n" + disk
        try main.write(to: mainURL, atomically: true, encoding: .utf8)
        try disk.write(to: libURL, atomically: true, encoding: .utf8)
        let service = CherriNativeLanguageDocuments(), entryOwner = UUID(), dependencyOwner = UUID()
        service.update(owner: entryOwner, registration: registration(main, uri: mainURL.absoluteString))
        service.update(owner: dependencyOwner, registration: registration(overlay, uri: libURL.absoluteString))
        defer { service.close(owner: entryOwner); service.close(owner: dependencyOwner) }
        let result = try await service.find(owner: entryOwner, sourcePosition: cursor(main, at: "echo"))
        XCTAssertEqual(result.targets.count, 2)
        XCTAssertEqual(Set(result.documents.map(\.uri)), [mainURL.absoluteString, libURL.absoluteString])
        let declaration = try XCTUnwrap(result.targets.first { $0.location.declaration })
        XCTAssertEqual(declaration.document.uri, libURL.absoluteString)
        XCTAssertEqual(Array(declaration.document.text.utf8), Array(overlay.utf8))
        XCTAssertEqual(declaration.location.range.start.line, 1)
        XCTAssertEqual(declaration.location.range.start.character, 9)
        XCTAssertEqual(declaration.document.version, Int(result.generation))
        XCTAssertEqual(try String(contentsOf: libURL, encoding: .utf8), disk)
        let refreshed = try await service.refreshed(declaration, in: result)
        XCTAssertEqual(refreshed.id, declaration.id)
        try FileManager.default.removeItem(at: libURL)
        service.close(owner: dependencyOwner)
        do {
            _ = try await service.find(owner: entryOwner, sourcePosition: cursor(main, at: "echo"))
            XCTFail("A removed import must not be served from a closed overlay")
        } catch is CherriReferenceFailure { }
    }

    func testClosingOneWindowKeepsTheOtherOriginalServiceDocumentAlive() async throws {
        let service = CherriNativeLanguageDocuments(), first = UUID(), second = UUID()
        let source = "let value=1\nlet other=value\n"
        let reg = registration(source)
        service.update(owner: first, registration: reg)
        service.update(owner: second, registration: reg)
        service.close(owner: first)
        defer { service.close(owner: second) }
        let result = try await service.find(owner: second, sourcePosition: cursor(source, at: "value"))
        XCTAssertEqual(result.targets.count, 2)
        XCTAssertTrue(service.isCurrent(result))
        service.close(owner: second)
        XCTAssertFalse(service.isCurrent(result))
        do {
            _ = try await service.find(owner: second, sourcePosition: cursor(source, at: "value"))
            XCTFail("A closed document must not retain language-service ownership")
        } catch is CherriReferenceFailure { }
    }

    func testConflictingWindowsRefuseLookupBeforeBorrowingEitherSource() async throws {
        let service = CherriNativeLanguageDocuments(), first = UUID(), second = UUID()
        let one = "let value=1\nlet other=value\n", two = "let value=2\nlet other=value\n"
        let sharedURI = "untitled:cherri/" + UUID().uuidString
        // Same real URI in two windows. An empty context URI would allocate separate identities.
        let a = registration(one, uri: sharedURI), b = registration(two, uri: sharedURI)
        service.update(owner: first, registration: a)
        service.update(owner: second, registration: b)
        defer { service.close(owner: first); service.close(owner: second) }
        do {
            _ = try await service.find(owner: first, sourcePosition: cursor(one, at: "value"))
            XCTFail("Conflicting windows cannot authorize an arbitrary overlay")
        } catch let error as CherriReferenceFailure {
            XCTAssertEqual(error.message, CherriReferenceText.value("conflictingWindows",
                "Two windows contain different versions of this source. Save or close one before finding references."))
        }
    }
}
