import XCTest
@testable import Cherri

final class NativeShortcutPresentationTests: XCTestCase {
    func testSharedPresentationContainsOriginalDescriptorsAndGroups() throws {
        let presentation = try XCTUnwrap(NativeShortcutPresentation.bundled)
        XCTAssertEqual(presentation.actions.count, 86)
        XCTAssertEqual(presentation.descriptor(for: "is.workflow.actions.getclipboard").icon, "doc_on_clipboard")
        XCTAssertEqual(presentation.descriptor(for: "is.workflow.actions.getcurrentlocation").icon, "location_fill")
        XCTAssertEqual(presentation.descriptor(for: "is.workflow.actions.conditional").layout?.end, "End If")
        XCTAssertEqual(presentation.descriptor(for: "unknown.test.action").icon, presentation.defaultHeader.icon)
    }

    func testNativeRowsPreserveEveryWireActionAndNestedMarkers() throws {
        func action(_ id: String, _ params: [String: Any] = [:]) -> [String: Any] {
            ["WFWorkflowActionIdentifier": id, "WFWorkflowActionParameters": params]
        }
        let actions = [
            action("is.workflow.actions.conditional", ["GroupingIdentifier": "A", "WFControlFlowMode": 0]),
            action("is.workflow.actions.repeat.count", ["GroupingIdentifier": "B", "WFControlFlowMode": 0]),
            action("is.workflow.actions.nothing"),
            action("is.workflow.actions.repeat.count", ["GroupingIdentifier": "B", "WFControlFlowMode": 2]),
            action("is.workflow.actions.conditional", ["GroupingIdentifier": "A", "WFControlFlowMode": 1]),
            action("is.workflow.actions.nothing"),
            action("is.workflow.actions.conditional", ["GroupingIdentifier": "A", "WFControlFlowMode": 2])
        ]
        let data = try PropertyListSerialization.data(fromPropertyList: ["WFWorkflowActions": actions], format: .binary, options: 0)
        let decoded = try NativeShortcutAction.decode(data)
        XCTAssertEqual(decoded.map(\.id), Array(0..<7))
        XCTAssertEqual(decoded.map(\.depth), [0, 1, 2, 1, 0, 1, 0])
        XCTAssertEqual(decoded.map(\.controlMode), [0, 0, nil, 2, 1, nil, 2])
        XCTAssertEqual(decoded[2].identifier, "is.workflow.actions.nothing")
    }
}
