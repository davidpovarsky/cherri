import Foundation
import XCTest
@testable import Cherri

@MainActor
final class CherriSourceStorageReplacementTests: XCTestCase {
    private typealias Replacement = CherriSourceEditorSession.SourceReplacement

    private func assertExactReplacement(_ before: String, _ after: String,
                                        file: StaticString = #filePath, line: UInt = #line) -> Replacement {
        let change = Replacement(from: before, to: after)
        let actual = (before as NSString).replacingCharacters(in: change.range, with: change.text)
        XCTAssertEqual(Array(actual.utf16), Array(after.utf16), file: file, line: line)
        let oldBoundaries = Set(before.indices.map { $0.utf16Offset(in: before) } + [before.utf16.count])
        let newBoundaries = Set(after.indices.map { $0.utf16Offset(in: after) } + [after.utf16.count])
        XCTAssertTrue(oldBoundaries.contains(change.range.location), file: file, line: line)
        XCTAssertTrue(oldBoundaries.contains(NSMaxRange(change.range)), file: file, line: line)
        XCTAssertTrue(newBoundaries.contains(change.range.location), file: file, line: line)
        XCTAssertTrue(newBoundaries.contains(change.range.location + change.text.utf16.count), file: file, line: line)
        return change
    }

    func testOneCharacterEditTouchesOnlyTheChangedFieldInALongDocument() {
        let tail = String(repeating: "show(\"unchanged 👩‍💻 שלום\")\n", count: 300)
        let change = assertExactReplacement("show(\"one\")\n" + tail, "show(\"ones\")\n" + tail)
        XCTAssertEqual(change.range, NSRange(location: 8, length: 1))
        XCTAssertEqual(change.text, "es")
    }

    func testProgrammaticEditsDoNotLookLikeKeyboardCompletionOrPairDeletion() {
        let cases = [("f([])", "f(])"), ("f()", "f(())"), ("show(\"a\")", "show(\"a(\")"),
                     ("show(\"ab\")", "show(\"a\")"), ("xy", "(xy"), ("[x]", "x]")]
        for (before, after) in cases {
            let change = assertExactReplacement(before, after)
            let delta = change.text.utf16.count - change.range.length
            XCTAssertFalse(delta == 1 && change.text.utf16.count == 1,
                           "The pinned CodeStorageDelegate treats this shape as keyboard input")
            XCTAssertFalse(change.range.length == 1 && change.text.isEmpty,
                           "The pinned CodeStorage may delete an adjacent matching bracket for this shape")
        }
    }

    func testReplacementKeepsSurrogatesCombiningMarksAndJoinedEmojiWhole() {
        let values = [("👩‍💻", "👨‍💻"), ("שלום", "שָׁלוֹם"), ("🇮🇱", "🇺🇸"),
                      ("a", "a\u{301}"), ("e\u{301}", "é"), ("❤️", "❤"),
                      ("line 1\r\nline 2", "line 1\nline 2"), ("👨‍👩‍👧", "👨‍👩‍👧‍👦")]
        for (before, after) in values {
            let change = assertExactReplacement("show(\"" + before + "\")", "show(\"" + after + "\")")
            XCTAssertGreaterThan(change.range.location, 0)
            XCTAssertLessThan(NSMaxRange(change.range), ("show(\"" + before + "\")").utf16.count)
        }
    }

    func testSelectionTracksTheOriginalChangeAndPreservesUnchangedSuffix() {
        let before = "show(\"x\")\nshow(\"tail\")"
        let after = "show(\"שָׁלוֹם 👩‍💻\")\nshow(\"tail\")"
        let change = assertExactReplacement(before, after)
        XCTAssertEqual(change.adjusting((before as NSString).range(of: "tail")),
                       (after as NSString).range(of: "tail"))
        XCTAssertEqual(change.adjusting(NSRange(location: 0, length: 0)), NSRange(location: 0, length: 0))

        let combining = assertExactReplacement("ab", "a\u{301}b")
        XCTAssertEqual(combining.adjusting(NSRange(location: 1, length: 0)), NSRange(location: 2, length: 0))
        let insertion = assertExactReplacement("show(\"one\")", "show(\"ones\")")
        XCTAssertEqual(insertion.adjusting(NSRange(location: 8, length: 0)), NSRange(location: 8, length: 0),
                       "Including an unchanged context grapheme must not move selection inside that context")
    }

    func testEmptyAndWholeDocumentChangesPreserveExactSource() {
        for (before, after) in [("", ""), ("", "x"), ("x", ""), ("שלום 👩‍💻", ""), ("same", "same")] {
            let change = assertExactReplacement(before, after)
            XCTAssertEqual(change.adjusting(NSRange(location: before.utf16.count, length: 0)).location,
                           before.isEmpty ? 0 : after.utf16.count)
        }
        let same = Replacement(from: "same", to: "same")
        XCTAssertEqual(same.range.length, 0)
        XCTAssertTrue(same.text.isEmpty)
    }
}
