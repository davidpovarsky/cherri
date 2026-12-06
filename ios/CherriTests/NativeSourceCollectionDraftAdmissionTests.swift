import Foundation
import XCTest
@testable import Cherri

/// Newly authored recovery controls. The seven unpublished supplementary
/// controls were not recovered and are not represented by this suite.
final class NativeSourceCollectionDraftAdmissionTests: XCTestCase {
    func testAddRejectsAnEditedListWithoutDiscardingTheCurrentDraft() throws {
        let rendered = try XCTUnwrap(NativeSourceCollection("[\"old\", 0]"))
        var draft = "[\"חדש🍒\", 0]"
        let expected = Array(draft.utf8)

        expectStale {
            draft = try rendered.checked(against: draft).appending()
        }

        XCTAssertEqual(Array(draft.utf8), expected)
    }

    func testRemoveRejectsShiftedRowsInsteadOfRestoringAnOlderList() throws {
        let rendered = try XCTUnwrap(NativeSourceCollection("[10, 20]"))
        let selected = rendered.rows[1]
        var draft = "[0, 10, 20]"

        expectStale {
            draft = try rendered.checked(against: draft).removing(selected)
        }

        XCTAssertEqual(Array(draft.utf8), Array("[0, 10, 20]".utf8))
    }

    func testASecondAddFromTheOldSnapshotWaitsForTheRefreshedCollection() throws {
        var draft = "[\"first\"]"
        let rendered = try XCTUnwrap(NativeSourceCollection(draft))
        draft = try rendered.checked(against: draft).appending()
        XCTAssertEqual(Array(draft.utf8), Array("[\"first\", \"\"]".utf8))

        expectStale {
            draft = try rendered.checked(against: draft).appending()
        }
        XCTAssertEqual(Array(draft.utf8), Array("[\"first\", \"\"]".utf8))

        let refreshed = try XCTUnwrap(NativeSourceCollection(draft))
        draft = try refreshed.checked(against: draft).appending()
        XCTAssertEqual(Array(draft.utf8), Array("[\"first\", \"\", \"\"]".utf8))
    }

    func testASecondRemoveFromTheOldSnapshotPreservesTheFirstEdit() throws {
        var draft = "[\"a\", \"b\", \"c\"]"
        let rendered = try XCTUnwrap(NativeSourceCollection(draft))
        let selected = rendered.rows[0]
        draft = try rendered.checked(against: draft).removing(selected)
        XCTAssertEqual(Array(draft.utf8), Array("[ \"b\", \"c\"]".utf8))

        expectStale {
            draft = try rendered.checked(against: draft).removing(selected)
        }
        XCTAssertEqual(Array(draft.utf8), Array("[ \"b\", \"c\"]".utf8))

        let refreshed = try XCTUnwrap(NativeSourceCollection(draft))
        draft = try refreshed.checked(against: draft).removing(refreshed.rows[0])
        XCTAssertEqual(Array(draft.utf8), Array("[  \"c\"]".utf8))
    }

    func testCanonicallyEquivalentStringsStillRequireTheExactUTF8Snapshot() throws {
        let composed = "{\"caf\u{00e9}\": \"אב🍒\"}"
        let decomposed = "{\"cafe\u{0301}\": \"אב🍒\"}"
        XCTAssertEqual(composed, decomposed, "The fixture exposes Swift canonical String equality.")
        XCTAssertNotEqual(Array(composed.utf8), Array(decomposed.utf8))
        let rendered = try XCTUnwrap(NativeSourceCollection(composed))
        var draft = decomposed

        expectStale {
            draft = try rendered.checked(against: draft).appending()
        }
        expectStale {
            draft = try rendered.checked(against: draft).removing(rendered.rows[0])
        }

        XCTAssertEqual(Array(draft.utf8), Array(decomposed.utf8))
    }

    func testWhitespaceCommentsAndLineEndingsArePartOfTheDraftIdentity() throws {
        let cases = [
            ("[1,2]", "[1, 2]"),
            ("[1, 2]", "[1, /* retained */ 2]"),
            ("[\n1,\n2\n]", "[\r\n1,\r\n2\r\n]")
        ]
        for (old, current) in cases {
            let rendered = try XCTUnwrap(NativeSourceCollection(old))
            var draft = current
            expectStale {
                draft = try rendered.checked(against: draft).appending()
            }
            expectStale {
                draft = try rendered.checked(against: draft).removing(rendered.rows[0])
            }
            XCTAssertEqual(Array(draft.utf8), Array(current.utf8))
        }
    }

    func testChangedKindVariableOrIncompleteExpressionCannotUseOldCollectionControls() throws {
        let rendered = try XCTUnwrap(NativeSourceCollection("[0]"))
        for current in ["{\"key\": 0}", "selectedValues", "[0"] {
            var draft = current
            expectStale {
                draft = try rendered.checked(against: draft).appending()
            }
            expectStale {
                draft = try rendered.checked(against: draft).removing(rendered.rows[0])
            }
            XCTAssertEqual(Array(draft.utf8), Array(current.utf8))
        }
    }

    func testCurrentSnapshotsKeepOriginalNestedValuesAndLiteralEditFormatting() throws {
        let list = "[\"שלום🍒\", [1, 2]]"
        let renderedList = try XCTUnwrap(NativeSourceCollection(list))
        let currentList = try renderedList.checked(against: String(decoding: Array(list.utf8), as: UTF8.self))
        XCTAssertEqual(Array(try currentList.appending().utf8),
                       Array("[\"שלום🍒\", [1, 2], \"\"]".utf8))
        XCTAssertEqual(Array(try currentList.removing(currentList.rows[1]).utf8),
                       Array("[\"שלום🍒\" ]".utf8))

        let dictionary = "{\"key\": [false, 0], \"עברית\": \"🍒\"}"
        let renderedDictionary = try XCTUnwrap(NativeSourceCollection(dictionary))
        let currentDictionary = try renderedDictionary.checked(against: dictionary)
        XCTAssertEqual(Array(try currentDictionary.appending().utf8),
                       Array("{\"key\": [false, 0], \"עברית\": \"🍒\", \"key2\": \"\"}".utf8))
        XCTAssertEqual(Array(try currentDictionary.removing(currentDictionary.rows[0]).utf8),
                       Array("{ \"עברית\": \"🍒\"}".utf8))
        XCTAssertEqual(currentList.rows.map(\.entry), renderedList.rows.map(\.entry))
        XCTAssertEqual(currentDictionary.rows.map(\.entry), renderedDictionary.rows.map(\.entry))
    }

    private func expectStale(
        file: StaticString = #filePath,
        line: UInt = #line,
        _ action: () throws -> Void
    ) {
        XCTAssertThrowsError(try action(), file: file, line: line) { error in
            guard let failure = error as? NativeSourceExpressionIndex.Failure,
                  case .stale = failure else {
                return XCTFail("Expected the exact original stale-source failure, got \(error).",
                               file: file, line: line)
            }
        }
    }
}
