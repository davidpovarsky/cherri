import Foundation
import XCTest
@testable import Cherri

final class CherriWorkspaceStatusLocalizationTests: XCTestCase {
    private func bundle(_ language: String) throws -> Bundle {
        try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: language, ofType: "lproj"))))
    }

    private func plist(actionCount: Int) throws -> Data {
        let actions = Array(repeating: ["WFWorkflowActionIdentifier": "is.workflow.actions.nothing"], count: actionCount)
        return try PropertyListSerialization.data(
            fromPropertyList: ["WFWorkflowActions": actions], format: .binary, options: 0
        )
    }

    func testActualEnglishResourceKeepsOriginalCountFormatting() throws {
        let english = try bundle("en")
        for (count, expected) in [
            (0, "Compiled · V2 · 0 actions"),
            (1, "Compiled · V2 · 1 action"),
            (2, "Compiled · V2 · 2 actions"),
            (1000, "Compiled · V2 · 1000 actions"),
        ] {
            XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "v2", plist: try plist(actionCount: count), bundle: english),
                           expected)
        }
    }

    func testActualHebrewResourceUsesRealCountsIncludingNothing() throws {
        let hebrew = try bundle("he")
        for (count, expected) in [
            (0, "ההידור הושלם · LEGACY · 0 פעולות"),
            (1, "ההידור הושלם · LEGACY · 1 פעולה"),
            (2, "ההידור הושלם · LEGACY · 2 פעולות"),
            (1000, "ההידור הושלם · LEGACY · 1000 פעולות"),
        ] {
            let source = try plist(actionCount: count)
            let original = source
            XCTAssertEqual(CherriWorkspaceStatus.actionCount(plist: source), count)
            XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "legacy", plist: source, bundle: hebrew), expected)
            XCTAssertEqual(source, original)
        }
    }

    func testMalformedPlistDoesNotInventLocalizedCount() throws {
        let english = try bundle("en"), hebrew = try bundle("he")
        let missingActions = try PropertyListSerialization.data(fromPropertyList: [:] as [String: Any], format: .binary, options: 0)
        let invalidActions = try PropertyListSerialization.data(fromPropertyList: ["WFWorkflowActions": "not an action array"], format: .binary, options: 0)
        for source in [Data(), Data("not a plist".utf8), missingActions, invalidActions] {
            XCTAssertNil(CherriWorkspaceStatus.actionCount(plist: source))
            XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "legacy", plist: source, bundle: english), "Compiled · LEGACY")
            XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "legacy", plist: source, bundle: hebrew), "ההידור הושלם · LEGACY")
        }
    }

    func testModeTokenRetainsOriginalUppercaseAndExactUnicodeBytes() throws {
        let english = try bundle("en"), hebrew = try bundle("he")
        let source = try plist(actionCount: 1)
        // These synthetic formatting tokens do not assert compiler mode support.
        for (mode, originalUppercase) in [
            ("v2", "V2"), ("Legacy", "LEGACY"),
            ("%@ %ld {count} e\u{301} שלום😀", "%@ %LD {COUNT} E\u{301} שלום😀"),
            ("é", "É"),
        ] {
            XCTAssertEqual(Array(CherriWorkspaceStatus.compiledTitle(mode: mode, plist: source, bundle: english).utf8),
                           Array(("Compiled · " + originalUppercase + " · 1 action").utf8))
            XCTAssertEqual(Array(CherriWorkspaceStatus.compiledTitle(mode: mode, plist: source, bundle: hebrew).utf8),
                           Array(("ההידור הושלם · " + originalUppercase + " · 1 פעולה").utf8))
        }
    }

    func testMissingLocalizedTableRetainsOriginalEnglishFallback() throws {
        let foundation = Bundle(for: NSObject.self)
        XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "v2", plist: try plist(actionCount: 1), bundle: foundation),
                       "Compiled · V2 · 1 action")
        XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "legacy", plist: try plist(actionCount: 1000), bundle: foundation),
                       "Compiled · LEGACY · 1000 actions")
        XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "v2", plist: Data(), bundle: foundation), "Compiled · V2")
    }
}
