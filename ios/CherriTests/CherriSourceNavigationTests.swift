import CodeEditorView
import Foundation
import LanguageSupport
import SwiftUI
import UIKit
import XCTest
@testable import Cherri

final class CherriSourceNavigationTests: XCTestCase {
    private func response(_ start: CherriWirePosition, _ end: CherriWirePosition,
                          uri: String? = "file:///mobile.cherri", ok: Bool = true) -> CherriDefinitionResponse {
        CherriDefinitionResponse(ok: ok, uri: uri, range: CherriWireRange(start: start, end: end))
    }

    private func snapshot(_ source: String, selection: NSRange? = nil) -> CherriCompletionRequest {
        CherriCompletionRequest(source: source, selection: selection ?? NSRange(location: source.utf16.count, length: 0))
    }

    private func failure(_ result: Result<CherriSourceNavigation, CherriSourceNavigation.Failure>,
                         _ expected: CherriSourceNavigation.Failure,
                         file: StaticString = #filePath, line: UInt = #line) {
        switch result {
        case .failure(let actual): XCTAssertEqual(actual, expected, file: file, line: line)
        case .success: XCTFail("An unsupported location must not produce a selection", file: file, line: line)
        }
    }

    func testHebrewEmojiCombiningMarksAndCRLFMapToExactOriginalSelection() throws {
        let source = "// שָׁלוֹם 🌍\r\nlet שלום = \"ערך\"\r\nshow(שלום)\r\n"
        let original = Array(source.utf16)
        let request = snapshot(source)
        let target = try CherriSourceNavigation.resolve(
            response(.init(line: 1, character: 4), .init(line: 1, character: 8)),
            requested: request, current: request).get()
        XCTAssertEqual(target.selection, (source as NSString).range(of: "שלום"))
        XCTAssertEqual((source as NSString).substring(with: target.selection), "שלום")
        XCTAssertEqual(Array(target.source.utf16), original)
        XCTAssertEqual(Array(request.source.utf16), original)
        XCTAssertEqual(target.message, "Definition at 2:5")
        XCTAssertTrue(target.matches(snapshot(source, selection: target.selection)))
    }

    func testInvalidBoundsReversedEmptyAndLineBreakRangesAreRejected() {
        let request = snapshot("let x = 1\r\nshow(x)")
        let invalid: [(CherriWirePosition, CherriWirePosition)] = [
            (.init(line: -1, character: 0), .init(line: 0, character: 1)),
            (.init(line: Int.max, character: 0), .init(line: Int.max, character: 1)),
            (.init(line: 0, character: -1), .init(line: 0, character: 1)),
            (.init(line: 0, character: 4), .init(line: 0, character: Int.max)),
            (.init(line: 0, character: 5), .init(line: 0, character: 4)),
            (.init(line: 0, character: 4), .init(line: 0, character: 4)),
            (.init(line: 0, character: 9), .init(line: 0, character: 10)),
            (.init(line: 1, character: 4), .init(line: 2, character: 0)),
        ]
        for (start, end) in invalid {
            failure(CherriSourceNavigation.resolve(response(start, end), requested: request, current: request), .invalidRange)
        }
    }

    func testNeitherTargetBoundaryMaySplitASurrogatePair() {
        let request = snapshot("🌍 name")
        for (start, end) in [(1, 2), (0, 1)] {
            failure(CherriSourceNavigation.resolve(
                response(.init(line: 0, character: start), .init(line: 0, character: end)),
                requested: request, current: request), .invalidRange)
        }
    }

    func testMovedCaretSourceEditAndCanonicalUnicodeChangeInvalidateResponse() {
        let source = "// e\u{301}\nlet name = 1\nshow(name)"
        let request = snapshot(source, selection: NSRange(location: 0, length: 0))
        let result = response(.init(line: 1, character: 4), .init(line: 1, character: 8))
        let normalized = "// \u{e9}\nlet name = 1\nshow(name)"
        XCTAssertEqual(source, normalized, "Swift equality alone cannot establish UTF-16 identity")
        for current in [snapshot(source, selection: NSRange(location: 1, length: 0)),
                        snapshot(source + "\n", selection: request.selection),
                        snapshot(normalized, selection: request.selection)] {
            failure(CherriSourceNavigation.resolve(result, requested: request, current: current), .stale)
        }
    }

    func testMissingInvalidAndOverflowingCurrentSelectionsAreRejected() {
        let source = "🌍 name"
        let result = response(.init(line: 0, character: 3), .init(line: 0, character: 7))
        let selections: [NSRange?] = [nil, NSRange(location: NSNotFound, length: 0),
            NSRange(location: -1, length: 0), NSRange(location: 1, length: 0),
            NSRange(location: 8, length: 0), NSRange(location: 0, length: Int.max)]
        for selection in selections {
            let request = CherriCompletionRequest(source: source, selection: selection)
            failure(CherriSourceNavigation.resolve(result, requested: request, current: request), .invalidSelection)
        }
    }

    func testExternalMissingAndDecoratedURIsCannotSelectTheCurrentDocument() {
        let request = snapshot("name")
        for uri in [nil, "", "file:///include.cherri", "https://example.invalid/mobile.cherri",
                    "file://localhost/mobile.cherri", "file:///mobile.cherri?x=1", "file:///mobile.cherri#name"] as [String?] {
            failure(CherriSourceNavigation.resolve(
                response(.init(line: 0, character: 0), .init(line: 0, character: 4), uri: uri),
                requested: request, current: request), .unsupportedTarget)
        }
    }

    func testNotFoundAndMalformedSuccessRemainDistinct() {
        let request = snapshot("name")
        failure(CherriSourceNavigation.resolve(
            response(.init(line: 0, character: 0), .init(line: 0, character: 4), ok: false),
            requested: request, current: request), .notFound)
        failure(CherriSourceNavigation.resolve(CherriDefinitionResponse(ok: true, uri: "file:///mobile.cherri", range: nil),
            requested: request, current: request), .invalidRange)
    }

    func testActualCompilerDefinitionUsesTheSameUTF16SnapshotWithoutEditingIt() async throws {
        let source = "let title = \"שלום 🌍\"\r\nlet greeting = \"Cherri\"\r\nshow(greeting)\r\n"
        let request = snapshot(source)
        let result = try await CherriCompiler.definition(source: source, line: 3, column: 7)
        let target = try CherriSourceNavigation.resolve(result, requested: request, current: request).get()
        XCTAssertEqual(target.selection, (source as NSString).range(of: "greeting"))
        XCTAssertEqual(Array(target.source.utf16), Array(source.utf16))
    }

    func testPackagedEnglishAndHebrewNavigationResourcesPreserveCoordinatesAndMessages() throws {
        let english = try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: "en", ofType: "lproj"))))
        let hebrew = try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: "he", ofType: "lproj"))))
        XCTAssertEqual(CherriEditorNavigationText.location(line: 1, column: 4, bundle: english), "Definition at 2:5")
        XCTAssertEqual(CherriEditorNavigationText.location(line: 1, column: 4, bundle: hebrew), "ההגדרה בשורה 2, עמודה 5")
        for key in ["action", "hint", "dismiss", "lookupFailed", "revealFailed", "stale", "invalidSelection",
                    "notFound", "unsupportedTarget", "invalidRange"] {
            let en = CherriEditorNavigationText.localized("definition." + key, "MISSING", bundle: english)
            let he = CherriEditorNavigationText.localized("definition." + key, "MISSING", bundle: hebrew)
            XCTAssertNotEqual(en, "MISSING", key)
            XCTAssertNotEqual(he, "MISSING", key)
            XCTAssertNotEqual(en, he, key)
            XCTAssertTrue(he.unicodeScalars.contains { (0x0590...0x05FF).contains($0.value) }, key)
        }
        for key in ["Find", "Find and Replace", "find.notReady"] {
            let en = CherriEditorNavigationText.localized(key, "MISSING", bundle: english)
            let he = CherriEditorNavigationText.localized(key, "MISSING", bundle: hebrew)
            XCTAssertNotEqual(en, "MISSING", key)
            XCTAssertNotEqual(he, "MISSING", key)
            XCTAssertNotEqual(en, he, key)
            XCTAssertTrue(he.unicodeScalars.contains { (0x0590...0x05FF).contains($0.value) }, key)
        }
        for key in ["Code", "Preview", "Visual"] {
            let en = english.localizedString(forKey: key, value: "MISSING", table: "WorkspaceLayout")
            let he = hebrew.localizedString(forKey: key, value: "MISSING", table: "WorkspaceLayout")
            XCTAssertEqual(en, key)
            XCTAssertNotEqual(he, "MISSING", key)
            XCTAssertNotEqual(en, he, key)
            XCTAssertTrue(he.unicodeScalars.contains { (0x0590...0x05FF).contains($0.value) }, key)
        }
    }
}

