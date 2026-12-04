import Foundation
import XCTest
@testable import Cherri

final class CherriWorkspaceStatusTests: XCTestCase {
    func testCountsActualNativeActionsIncludingGeneratedNothing() throws {
        let english = try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: "en", ofType: "lproj"))))
        let plist = try PropertyListSerialization.data(
            fromPropertyList: ["WFWorkflowActions": [
                ["WFWorkflowActionIdentifier": "is.workflow.actions.showresult"],
                ["WFWorkflowActionIdentifier": "is.workflow.actions.nothing"]
            ]], format: .binary, options: 0
        )
        XCTAssertEqual(CherriWorkspaceStatus.actionCount(plist: plist), 2)
        XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "v2", plist: plist, bundle: english), "Compiled · V2 · 2 actions")
    }

    func testMalformedPlistDoesNotInventCount() throws {
        let english = try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: "en", ofType: "lproj"))))
        let malformed = Data("not a plist".utf8)
        XCTAssertNil(CherriWorkspaceStatus.actionCount(plist: malformed))
        XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "legacy", plist: malformed, bundle: english), "Compiled · LEGACY")
    }
}
