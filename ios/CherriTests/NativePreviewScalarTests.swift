import XCTest
@testable import Cherri

final class NativePreviewScalarTests: XCTestCase {
    func testCanonicalEquivalentStringsRemainDistinctSourceEdits() throws {
        let composed = "\u{00E9}"
        let decomposed = "e\u{0301}"
        // This is the concrete language-equality trap from the peer finding.
        XCTAssertEqual(composed, decomposed)
        XCTAssertFalse(composed.utf16.elementsEqual(decomposed.utf16))
        let candidate = try XCTUnwrap(NativePreviewScalar.parse(decomposed, as: .string(composed)))
        guard case .string(let exact) = candidate else {
            XCTFail("A native string field must preserve its string candidate")
            return
        }
        XCTAssertTrue(exact.utf16.elementsEqual(decomposed.utf16))
        XCTAssertTrue(NativePreviewScalar.isChange(candidate, from: .string(composed)),
                      "A UTF-16-distinct native edit must reach the checked source transaction")
        XCTAssertTrue(NativePreviewScalar.isChange(.string(composed), from: candidate))
        XCTAssertFalse(NativePreviewScalar.isChange(.string(composed), from: .string(composed)))
        XCTAssertFalse(NativePreviewScalar.isChange(.real(2.0), from: .real(2)))
        XCTAssertFalse(NativePreviewScalar.isChange(.bool(true), from: .bool(true)))
        XCTAssertTrue(NativePreviewScalar.isChange(.integer(3), from: .integer(2)))
        XCTAssertNil(NativePreviewScalar.parse("invalid-number", as: .integer(2)))
    }
}
