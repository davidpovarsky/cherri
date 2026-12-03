import Foundation
import XCTest
@testable import Cherri

final class CherriWorkspaceStatusTests: XCTestCase {
    func testCountsActualNativeActionsIncludingGeneratedNothing() throws {
        let plist = try PropertyListSerialization.data(
            fromPropertyList: ["WFWorkflowActions": [
                ["WFWorkflowActionIdentifier": "is.workflow.actions.showresult"],
                ["WFWorkflowActionIdentifier": "is.workflow.actions.nothing"]
            ]], format: .binary, options: 0
        )
        XCTAssertEqual(CherriWorkspaceStatus.actionCount(plist: plist), 2)
        XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "v2", plist: plist), "Compiled · V2 · 2 actions")
    }

    func testMalformedPlistDoesNotInventCount() {
        let malformed = Data("not a plist".utf8)
        XCTAssertNil(CherriWorkspaceStatus.actionCount(plist: malformed))
        XCTAssertEqual(CherriWorkspaceStatus.compiledTitle(mode: "legacy", plist: malformed), "Compiled · LEGACY")
    }
}
