import Foundation
import XCTest
@testable import Cherri

final class CherriActionMetadataTests: XCTestCase {
    private let parameter: [String: Any] = [
        "name": "filter", "key": "WFContentItemFilter",
        "type": "variable", "optional": true
    ]

    func testCanonicalMetadataBooleansAndOmittedFlagDecodeStrictly() throws {
        let flags: [Bool?] = [true, false, nil]
        for flag in flags {
            var object = parameter
            if let flag { object["compileTimeMetadata"] = flag }
            let data = try JSONSerialization.data(withJSONObject: object)
            let decoded = try JSONDecoder().decode(CherriActionParameter.self, from: data)
            XCTAssertEqual(decoded.compileTimeMetadata, flag ?? false)
            XCTAssertEqual(decoded.name, "filter")
            XCTAssertEqual(decoded.key, "WFContentItemFilter")
            XCTAssertEqual(decoded.type, "variable")
            XCTAssertEqual(decoded.optional, true)
            XCTAssertNil(decoded.literal)
            XCTAssertNil(decoded.reference)
        }

        // Preserve the original memberwise call form without the additive flag.
        let oldCall = CherriActionParameter(
            name: "seconds", key: "WFDelayTime", type: "number",
            optional: nil, infinite: nil, reference: nil, literal: nil,
            enum: nil, enumValues: nil, default: nil)
        XCTAssertFalse(oldCall.compileTimeMetadata)
    }

    func testPresentMetadataFlagRejectsNullAndNonBooleanValues() throws {
        let malformed: [Any] = [NSNull(), "true", 1, [true], ["value": true]]
        for flag in malformed {
            var object = parameter
            object["compileTimeMetadata"] = flag
            let data = try JSONSerialization.data(withJSONObject: object)
            XCTAssertThrowsError(try JSONDecoder().decode(CherriActionParameter.self, from: data)) { error in
                switch error {
                case DecodingError.typeMismatch(_, let context),
                     DecodingError.valueNotFound(_, let context):
                    XCTAssertEqual(context.codingPath.last?.stringValue, "compileTimeMetadata")
                default:
                    XCTFail("Unexpected metadata decoding error: \(error)")
                }
            }
        }
    }
}
