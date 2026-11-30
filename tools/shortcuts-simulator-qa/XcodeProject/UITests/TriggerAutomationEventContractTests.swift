import XCTest

/// Pure contract tests only: no URL is opened and no native event receipt is written.
final class TriggerAutomationEventContractTests: XCTestCase {
    private let context = QATriggerAutomationEventContract.Context(
        nonce: "11111111111111111111111111111111", shortcut: "cherri-native-contract-test")

    private func url(_ changes: [String: String?] = [:],
                     appended: [URLQueryItem] = []) throws -> URL {
        var values: [String: String] = ["nonce": context.nonce, "shortcut": context.shortcut,
            "title": context.expectedTitle, "body": context.expectedBody,
            "associatedType": "Image", "associatedCount": "1"]
        for (key, value) in changes { values[key] = value }
        var parts = URLComponents()
        parts.scheme = "cherriqa"; parts.host = "automation-event"
        parts.queryItems = values.keys.sorted().map { URLQueryItem(name: $0, value: values[$0]) } + appended
        return try XCTUnwrap(parts.url)
    }

    func testAcceptsOnlyExpectedSyntheticPayloadWithoutClaimingExecution() throws {
        let parsed = try QATriggerAutomationEventContract.parse(url(), context: context)
        XCTAssertEqual(parsed.title, context.expectedTitle)
        XCTAssertEqual(parsed.body, context.expectedBody)
        XCTAssertEqual(parsed.associatedCount, 1)
        XCTAssertNil(parsed.associatedSHA256)
        let hash = String(repeating: "a", count: 64)
        XCTAssertEqual(try QATriggerAutomationEventContract.parse(
            url(["associatedSHA256": hash]), context: context).associatedSHA256, hash)
    }

    func testRejectsAmbiguousWrongIdentityAndMalformedPayloads() throws {
        let cases: [[String: String?]] = [
            ["nonce": "22222222222222222222222222222222"],
            ["shortcut": "cherri-wrong-control"],
            ["title": "CHERRI_QA_TRIGGER_TITLE_other"],
            ["body": "CHERRI_QA_TRIGGER_BODY_other"],
            ["associatedType": ""], ["associatedType": "Image\nspoof"],
            ["associatedType": String(repeating: "x", count: 257)],
            ["associatedCount": "1\n"], ["associatedCount": "-1"], ["associatedCount": "01"],
            ["associatedCount": "1.0"], ["associatedCount": "129"],
            ["associatedCount": "99999999999999999999"],
            ["associatedSHA256": String(repeating: "A", count: 64)],
            ["associatedSHA256": "bad"],
            ["associatedSHA256": String(repeating: "a", count: 64) + "\n"],
            ["unexpected": "extra"], ["nonce": nil]
        ]
        for change in cases {
            XCTAssertThrowsError(try QATriggerAutomationEventContract.parse(url(change), context: context), "\(change)")
        }
        XCTAssertThrowsError(try QATriggerAutomationEventContract.parse(
            url(appended: [URLQueryItem(name: "nonce", value: context.nonce)]), context: context))
        XCTAssertThrowsError(try QATriggerAutomationEventContract.parse(
            url(appended: [URLQueryItem(name: "associatedSHA256", value: nil)]), context: context))
        for suffix in ["/wrong", "#fragment", ":1234"] {
            let bad = try XCTUnwrap(URL(string: try url().absoluteString.replacingOccurrences(
                of: "automation-event?", with: "automation-event" + suffix + "?")))
            XCTAssertThrowsError(try QATriggerAutomationEventContract.parse(bad, context: context))
        }
    }
    func testNotificationSourceRejectsNewlinesAndDecoratedEndpoints() throws {
        let nonce = String(repeating: "a", count: 32)
        for operation in ["notification-fixture", "notification-status"] {
            let valid = try XCTUnwrap(URL(string: "cherriqa://" + operation + "?nonce=" + nonce))
            XCTAssertEqual(try QANotificationFixtureRequest.parse(valid).nonce, nonce)
            for invalid in [
                "cherriqa://" + operation + "?nonce=" + nonce + "%0A",
                "cherriqa://" + operation + "?nonce=" + nonce + "%0D",
                "cherriqa://" + operation + "/?nonce=" + nonce,
                "cherriqa://" + operation + ":443?nonce=" + nonce,
                "cherriqa://user@" + operation + "?nonce=" + nonce,
                "cherriqa://" + operation + "?nonce=" + nonce + "#fragment",
                "cherriqa://" + operation + "?nonce=" + nonce + "&extra=1",
                "cherriqa://" + operation + "?nonce=" + nonce + "&nonce=" + nonce,
                "cherriqa://" + operation + "?nonce",
                "cherriqa://" + operation + "?nonce=" + nonce.uppercased()
            ] {
                XCTAssertThrowsError(try QANotificationFixtureRequest.parse(
                    try XCTUnwrap(URL(string: invalid))), invalid)
            }
        }
        XCTAssertFalse(QATriggerAutomationEventContract.isValidNonce(nonce + "\n"))
        XCTAssertFalse(QATriggerAutomationEventContract.isValidNonce(nonce + "\r"))
    }

}
