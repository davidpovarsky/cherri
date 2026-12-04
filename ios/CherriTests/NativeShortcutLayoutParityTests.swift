import CoreFoundation
import Foundation
import XCTest
#if !NATIVE_LAYOUT_PARITY_STANDALONE
@testable import Cherri
import SwiftShortcuts
#endif

final class NativeShortcutLayoutParityTests: XCTestCase {
    func testOpaqueAndNonGroupFieldsDoNotIndentFollowingActions() throws {
        let opaque = [
            marker("com.example.opaque", 0, "opaque"),
            action("nothing"), action("nothing")
        ]
        XCTAssertEqual(try rows(opaque).map(\.depth), [0, 0, 0])
        let nonGroup = [marker("nothing", 0, "ordinary"), action("nothing")]
        XCTAssertEqual(try rows(nonGroup).map(\.depth), [0, 0])
    }

    func testDifferentActionFamilyCannotCloseOrBranchAnOpenGroup() throws {
        let workflow = [
            marker("conditional", 0, "same-id"),
            marker("repeat.count", 2, "same-id"),
            marker("choosefrommenu", 1, "same-id"),
            action("nothing"),
            marker("conditional", 2, "same-id"), action("nothing")
        ]
        XCTAssertEqual(try rows(workflow).map(\.depth), [0, 1, 1, 1, 0, 0])
    }

    func testUnsupportedBranchesDuplicateAndMissingIdentitiesDoNotInventGroups() throws {
        let workflow = [
            marker("repeat.each", 0, "repeat"),
            marker("repeat.each", 1, "repeat"),
            marker("conditional", 0, "repeat"),
            marker("repeat.each", 2, "repeat"),
            marker("conditional", 0, ""),
            action("conditional", ["WFControlFlowMode": 0]),
            marker("conditional", 9, "bad-mode"), action("nothing")
        ]
        XCTAssertEqual(try rows(workflow).map(\.depth), [0, 1, 1, 0, 0, 0, 0, 0])
    }

    func testBooleanControlModesRemainRawValuesWithoutChangingHierarchy() throws {
        let workflow = [
            action("conditional", ["WFControlFlowMode": false, "GroupingIdentifier": "false-mode"]),
            action("nothing"), marker("conditional", 0, "real"),
            action("conditional", ["WFControlFlowMode": true, "GroupingIdentifier": "real"]),
            marker("conditional", 2, "real"), action("nothing")
        ]
        let decoded = try rows(workflow)
        XCTAssertEqual(decoded.map(\.depth), [0, 0, 0, 1, 0, 0])
        for index in [0, 3] {
            let value = try XCTUnwrap(decoded[index].parameters["WFControlFlowMode"] as? NSNumber)
            XCTAssertEqual(CFGetTypeID(value), CFBooleanGetTypeID())
        }
    }

    func testBooleanTrueUsesOriginalIfTitleInsteadOfOtherwise() throws {
        let modes: [Any] = [true, false, 0, 1, 2]
        let decoded = try rows(modes.map {
            action("conditional", ["WFControlFlowMode": $0, "GroupingIdentifier": "title"])
        })
        let presentation = try XCTUnwrap(NativeShortcutPresentation.bundled)
        let titles = decoded.map { row in
            let model = WorkflowAction(identifier: row.identifier,
                                       controlFlowMode: row.controlMode.flatMap(WorkflowAction.ControlFlowMode.init(rawValue:)))
            let descriptor = presentation.descriptor(for: row.identifier)
            return groupTitle(descriptor, mode: row.controlMode) ?? descriptor.title ?? model.displayName
        }
        XCTAssertEqual(titles, ["If", "If", "If", "Otherwise", "End If"])
        XCTAssertNil(decoded[0].controlMode)
        XCTAssertNil(decoded[1].controlMode)
    }

    func testNestedIfMenuAndBothRepeatsPreserveEveryMarkerAndReference() throws {
        let uuid = "7DD19C0B-A75C-422A-9F8C-13EF774BF0B4"
        let authoredName = "שלום😀 e\u{301}"
        let parameters: [String: Any] = [
            "UUID": uuid, "CustomOutputName": authoredName,
            "Opaque": ["values": [authoredName, "second"], "enabled": true,
                       "bytes": Data([0, 127, 255])],
            "WFInput": ["Value": ["Type": "ActionOutput", "OutputUUID": uuid,
                                  "OutputName": authoredName],
                        "WFSerializationType": "WFTextTokenAttachment"]
        ]
        let workflow = [
            marker("conditional", 0, "if"),
            marker("choosefrommenu", 0, "menu"), marker("choosefrommenu", 1, "menu"),
            marker("repeat.count", 0, "count"), marker("repeat.each", 0, "each"),
            action("nothing", parameters), action("nothing", parameters),
            marker("repeat.each", 2, "each"), marker("repeat.count", 2, "count"),
            marker("choosefrommenu", 1, "menu"), action("nothing"),
            marker("choosefrommenu", 2, "menu"), marker("conditional", 1, "if"),
            action("nothing"), marker("conditional", 2, "if"), action("nothing")
        ]
        let decoded = try rows(workflow)
        XCTAssertEqual(decoded.map(\.depth), [0, 1, 1, 2, 3, 4, 4, 3, 2, 1, 2, 1, 0, 1, 0, 0])
        XCTAssertEqual(decoded.filter { $0.controlMode == 2 }.map(\.id), [7, 8, 11, 14])
        for index in [5, 6] {
            let name = try XCTUnwrap(decoded[index].parameters["CustomOutputName"] as? String)
            XCTAssertEqual(Array(name.utf8), Array(authoredName.utf8))
            XCTAssertEqual(decoded[index].parameters["UUID"] as? String, uuid)
            let input = try XCTUnwrap(decoded[index].parameters["WFInput"] as? [String: Any])
            let value = try XCTUnwrap(input["Value"] as? [String: Any])
            XCTAssertEqual(value["OutputUUID"] as? String, uuid)
            let outputName = try XCTUnwrap(value["OutputName"] as? String)
            XCTAssertEqual(Array(outputName.utf8), Array(authoredName.utf8))
        }
    }

    func testGroupIdentityUsesExactUTF8AndMalformedRowsRemainVisible() throws {
        let composed = "\u{E9}"
        let decomposed = "e\u{301}"
        XCTAssertNotEqual(Array(composed.utf8), Array(decomposed.utf8))
        let workflow = [
            marker("conditional", 2, "orphan"),
            marker("conditional", 0, composed),
            marker("conditional", 2, decomposed), action("nothing"),
            marker("conditional", 2, composed), action("nothing")
        ]
        let decoded = try rows(workflow)
        XCTAssertEqual(decoded.map(\.depth), [0, 0, 1, 1, 0, 0])
        let originalID = try XCTUnwrap(decoded[2].parameters["GroupingIdentifier"] as? String)
        XCTAssertEqual(Array(originalID.utf8), Array(decomposed.utf8))
        XCTAssertEqual(try rows([marker("conditional", 0, "unclosed"), action("nothing")]).map(\.depth), [0, 1])
        XCTAssertEqual(try rows([action("nothing")]).map(\.depth), [0])
    }

    private func action(_ name: String, _ parameters: [String: Any] = [:]) -> [String: Any] {
        ["WFWorkflowActionIdentifier": "is.workflow.actions." + name,
         "WFWorkflowActionParameters": parameters]
    }

    private func marker(_ name: String, _ mode: Int, _ group: String) -> [String: Any] {
        action(name, ["WFControlFlowMode": mode, "GroupingIdentifier": group])
    }

    // Exact projection of the unchanged NativeShortcutPreview.groupTitle method.
    // Together with the original SwiftShortcuts model, this checks the title
    // contract without claiming that a SwiftUI card was rendered by this test.
    private func groupTitle(_ descriptor: NativeShortcutPresentation.Descriptor?, mode: Int?) -> String? {
        guard let group = descriptor?.layout else { return nil }
        switch mode {
        case 0: return group.start
        case 1: return group.middle
        case 2: return group.end
        default: return nil
        }
    }

    private func rows(_ workflow: [[String: Any]], file: StaticString = #filePath,
                      line: UInt = #line) throws -> [NativeShortcutAction] {
        let presentation = try XCTUnwrap(NativeShortcutPresentation.bundled, file: file, line: line)
        XCTAssertEqual(presentation.version, 1, file: file, line: line)
        XCTAssertNotNil(presentation.actions["conditional"]?.layout, file: file, line: line)
        let plist = try PropertyListSerialization.data(fromPropertyList: ["WFWorkflowActions": workflow],
                                                       format: .binary, options: 0)
        let original = plist
        let originalRoot = try XCTUnwrap(
            PropertyListSerialization.propertyList(from: plist, options: [], format: nil) as? [String: Any],
            file: file, line: line
        )
        let originalRows = try XCTUnwrap(originalRoot["WFWorkflowActions"] as? [[String: Any]],
                                         file: file, line: line)
        let result = try NativeShortcutAction.decode(plist)
        XCTAssertEqual(plist, original, file: file, line: line)
        XCTAssertEqual(result.count, workflow.count, file: file, line: line)
        XCTAssertEqual(result.map(\.id), Array(workflow.indices), file: file, line: line)
        for (row, source) in zip(result, originalRows) {
            XCTAssertEqual(row.identifier, source["WFWorkflowActionIdentifier"] as? String,
                           file: file, line: line)
            let parameters = source["WFWorkflowActionParameters"] as? [String: Any] ?? [:]
            XCTAssertEqual(row.parameters as NSDictionary, parameters as NSDictionary, file: file, line: line)
            if let value = parameters["WFControlFlowMode"] as? NSNumber,
               CFGetTypeID(value) == CFBooleanGetTypeID() {
                XCTAssertNil(row.controlMode, file: file, line: line)
            } else {
                XCTAssertEqual(row.controlMode, parameters["WFControlFlowMode"] as? Int, file: file, line: line)
            }
        }
        return result
    }
}
