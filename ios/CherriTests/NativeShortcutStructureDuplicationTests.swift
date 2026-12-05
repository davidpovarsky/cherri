import Foundation
import XCTest
@testable import Cherri

final class NativeShortcutStructureDuplicationTests: XCTestCase {
    private let text = "is.workflow.actions.gettext"
    private let show = "is.workflow.actions.showresult"
    private let conditional = "is.workflow.actions.conditional"
    private let repeatCount = "is.workflow.actions.repeat.count"
    private let nothing = "is.workflow.actions.nothing"
    private let external = "11111111-1111-4111-8111-111111111111"
    private let internalID = "22222222-2222-4222-8222-222222222222"
    private let resultID = "33333333-3333-4333-8333-333333333333"
    private let copiedInternal = "44444444-4444-4444-8444-444444444444"
    private let copiedResult = "55555555-5555-4555-8555-555555555555"

    private func action(_ identifier: String, _ parameters: [String: Any] = [:]) -> [String: Any] {
        ["WFWorkflowActionIdentifier": identifier, "WFWorkflowActionParameters": parameters]
    }

    private func plist(_ actions: [[String: Any]]) throws -> Data {
        try PropertyListSerialization.data(fromPropertyList: [
            "WFWorkflowName": "Duplication", "WFWorkflowActions": actions,
            "OpaqueMetadata": ["Type": "ActionOutput", "OutputUUID": external]
        ], format: .binary, options: 0)
    }

    private func origin(_ index: Int, _ call: String, _ source: String, _ identifier: String) throws -> NativeShortcutStructureEditor.Origin {
        let range = try XCTUnwrap(Data(source.utf8).range(of: Data(call.utf8)))
        return .init(index: index, identifier: identifier, start: range.lowerBound, end: range.upperBound)
    }

    private func token(_ id: String) -> [String: Any] {
        ["WFSerializationType": "WFTextTokenAttachment",
         "Value": ["Type": "ActionOutput", "OutputUUID": id]]
    }

    private func rows(_ data: Data) throws -> [[String: Any]] {
        let root = try XCTUnwrap(PropertyListSerialization.propertyList(from: data, options: [], format: nil) as? [String: Any])
        return try XCTUnwrap(root["WFWorkflowActions"] as? [[String: Any]])
    }

    func testDuplicateMappedUUIDStatementPreservesDownstreamTargetAndEOF() throws {
        let source = "// שלום café\r\ntext(\"value\") // keep\r\nshow(\"after\")"
        let first = action(text, ["UUID": internalID, "WFTextActionText": "value"])
        let last = action(show, ["Text": token(internalID)])
        let editor = try NativeShortcutStructureEditor(plist: plist([first, last]), source: source, mode: "v2", origins: [
            origin(0, "text(\"value\")", source, text), origin(1, "show(\"after\")", source, show)
        ])
        XCTAssertTrue(editor.canDuplicate(0))
        let plan = try editor.plan(.duplicate(0))
        XCTAssertEqual(Array(try XCTUnwrap(plan.source).utf8),
                       Array("// שלום café\r\ntext(\"value\") // keep\r\ntext(\"value\") // keep\r\nshow(\"after\")".utf8))
        try plan.verify(plist([first, action(text, ["UUID": copiedInternal, "WFTextActionText": "value"]), last]))
        XCTAssertThrowsError(try plan.verify(plist([
            first, action(text, ["UUID": copiedInternal, "WFTextActionText": "value"]),
            action(show, ["Text": token(copiedInternal)])
        ])))
        let candidate = try rows(plan.candidatePlist)
        let copied = try XCTUnwrap(candidate[1]["WFWorkflowActionParameters"] as? [String: Any])
        XCTAssertNotEqual(copied["UUID"] as? String, internalID)
    }

    func testDuplicateNestedIfGroupRemapsInternalOutputsAndGroupsOnly() throws {
        let block = "if (input) { // preserved {\n\ttext(\"inside\")\n\trepeat 2 {\n\t\tshow(\"both\")\n\t}\n} else {\n\tshow(\"else\")\n}\n"
        let source = "text(\"outside\")\n" + block + "show(\"after\")\n"
        func group(_ outer: String, _ inner: String, _ value: String, _ result: String) -> [[String: Any]] {
            [
                action(conditional, ["GroupingIdentifier": outer, "WFControlFlowMode": 0, "Condition": token(external)]),
                action(text, ["UUID": value, "WFTextActionText": "inside"]),
                action(repeatCount, ["GroupingIdentifier": inner, "WFControlFlowMode": 0, "WFRepeatCount": 2]),
                action(show, ["Internal": token(value), "External": token(external)]),
                action(repeatCount, ["GroupingIdentifier": inner, "WFControlFlowMode": 2]),
                action(conditional, ["GroupingIdentifier": outer, "WFControlFlowMode": 1]),
                action(show, ["Text": "else"]),
                action(conditional, ["GroupingIdentifier": outer, "WFControlFlowMode": 2, "UUID": result])
            ]
        }
        let first = action(text, ["UUID": external, "WFTextActionText": "outside"])
        let last = action(show, ["Text": token(resultID)])
        let original = group("outer", "inner", internalID, resultID)
        let editor = try NativeShortcutStructureEditor(plist: plist([first] + original + [last]), source: source, mode: "v2", origins: [
            origin(0, "text(\"outside\")", source, text), origin(2, "text(\"inside\")", source, text),
            origin(4, "show(\"both\")", source, show), origin(7, "show(\"else\")", source, show),
            origin(9, "show(\"after\")", source, show)
        ])
        XCTAssertTrue(editor.canDuplicate(1))
        let plan = try editor.plan(.duplicate(1))
        XCTAssertEqual(plan.source, "text(\"outside\")\n" + block + block + "show(\"after\")\n")
        let copy = group("copy-outer", "copy-inner", copiedInternal, copiedResult)
        try plan.verify(plist([first] + original + copy + [last]))
        var wrongCopy = copy
        wrongCopy[3] = action(show, ["Internal": token(internalID), "External": token(external)])
        XCTAssertThrowsError(try plan.verify(plist([first] + original + wrongCopy + [last])))
        let wrongOutside = action(show, ["Text": token(copiedResult)])
        XCTAssertThrowsError(try plan.verify(plist([first] + original + copy + [wrongOutside])))
        let candidate = try rows(plan.candidatePlist)
        let groups = candidate.compactMap { ($0["WFWorkflowActionParameters"] as? [String: Any])?["GroupingIdentifier"] as? String }
        XCTAssertEqual(Set(groups).count, 4)
        XCTAssertEqual(candidate.count, 18)
    }

    func testDuplicateGroupIncludesItsGeneratedPreludeAndNothing() throws {
        let block = "if true {\n\tshow(\"inside\")\n}\n"
        let source = "show(\"before\")\n" + block + "show(\"after\")\n"
        let first = action(show, ["Text": "before"]), last = action(show, ["Text": "after"])
        func group(_ id: String, _ value: String) -> [[String: Any]] {
            [
                action("is.workflow.actions.number", ["UUID": value, "WFNumberActionNumber": 1]),
                action(conditional, ["GroupingIdentifier": id, "WFControlFlowMode": 0, "Condition": token(value)]),
                action(show, ["Text": "inside"]), action(nothing),
                action(conditional, ["GroupingIdentifier": id, "WFControlFlowMode": 2])
            ]
        }
        let original = group("g", internalID)
        let editor = try NativeShortcutStructureEditor(plist: plist([first] + original + [last]), source: source, mode: "v2", origins: [
            origin(0, "show(\"before\")", source, show), origin(3, "show(\"inside\")", source, show),
            origin(6, "show(\"after\")", source, show)
        ])
        XCTAssertTrue(editor.canDuplicate(2))
        let plan = try editor.plan(.duplicate(2))
        XCTAssertEqual(plan.source, "show(\"before\")\n" + block + block + "show(\"after\")\n")
        try plan.verify(plist([first] + original + group("copy", copiedInternal) + [last]))
        let withoutNothing = group("copy", copiedInternal).filter { $0["WFWorkflowActionIdentifier"] as? String != nothing }
        XCTAssertThrowsError(try plan.verify(plist([first] + original + withoutNothing + [last])))
        XCTAssertFalse(editor.canDuplicate(4))
    }

    func testDuplicateMenuAndRepeatGroupsPreservesEveryControlMarker() throws {
        let cases = [
            ("menu \"choice\"", "is.workflow.actions.choosefrommenu", true),
            ("repeat 2", repeatCount, false),
            ("repeat item in items", "is.workflow.actions.repeat.each", false)
        ]
        for (header, identifier, hasBranch) in cases {
            let block = header + " {\n\tshow(\"inside\")\n}\n"
            let source = "show(\"before\")\n" + block + "show(\"after\")\n"
            func group(_ id: String) -> [[String: Any]] {
                var result = [action(identifier, ["GroupingIdentifier": id, "WFControlFlowMode": 0])]
                if hasBranch { result.append(action(identifier, ["GroupingIdentifier": id, "WFControlFlowMode": 1, "WFMenuItemTitle": "choice"])) }
                result.append(action(show, ["Text": "inside"]))
                result.append(action(identifier, ["GroupingIdentifier": id, "WFControlFlowMode": 2]))
                return result
            }
            let original = group("g"), first = action(show, ["Text": "before"]), last = action(show, ["Text": "after"])
            let editor = try NativeShortcutStructureEditor(plist: plist([first] + original + [last]), source: source, mode: "v2", origins: [
                origin(0, "show(\"before\")", source, show),
                origin(hasBranch ? 3 : 2, "show(\"inside\")", source, show),
                origin(original.count + 1, "show(\"after\")", source, show)
            ])
            XCTAssertTrue(editor.canDuplicate(1), header)
            let plan = try editor.plan(.duplicate(1))
            XCTAssertEqual(plan.source, "show(\"before\")\n" + block + block + "show(\"after\")\n")
            try plan.verify(plist([first] + original + group("copy") + [last]))
        }
    }

    func testDuplicatePreservesOpaqueIdentityNamesAndExactScalarTypes() throws {
        let source = "text(\"value\")\n"
        let opaque: [String: Any] = ["UUID": internalID, "OutputUUID": internalID, "GroupingIdentifier": "literal",
                                    "Type": "ordinary", "False": false, "Zero": 0, "Real": 0.0, "Bytes": Data([0, 255])]
        func producer(_ id: String, _ payload: [String: Any]) -> [String: Any] {
            action(text, ["UUID": id, "Type": "ActionOutput", "OutputUUID": internalID, "Opaque": payload])
        }
        let first = producer(internalID, opaque)
        let editor = try NativeShortcutStructureEditor(plist: plist([first]), source: source, mode: "v2", origins: [
            origin(0, "text(\"value\")", source, text)
        ])
        let plan = try editor.plan(.duplicate(0))
        try plan.verify(plist([first, producer(copiedInternal, opaque)]))
        var renamed = opaque
        renamed["UUID"] = copiedInternal
        XCTAssertThrowsError(try plan.verify(plist([first, producer(copiedInternal, renamed)])))
        var conflated = opaque
        conflated["False"] = 0
        XCTAssertThrowsError(try plan.verify(plist([first, producer(copiedInternal, conflated)])))
    }

    func testDuplicateRenumbersProvenNumberPreludeAndLaterOwner() throws {
        let a = "if true {\n\tshow(\"first\")\n}\n"
        let b = "if false {\n\tshow(\"second\")\n}\n"
        let source = "show(\"before\")\n" + a + "show(\"between\")\n" + b + "show(\"after\")\n"
        func group(_ id: String, _ uuid: String, _ name: String, _ value: Int, _ title: String) -> [[String: Any]] {
            [
                action("is.workflow.actions.number", ["UUID": uuid, "CustomOutputName": name, "WFNumberActionNumber": value]),
                action(conditional, ["GroupingIdentifier": id, "WFControlFlowMode": 0,
                    "Condition": ["Type": "ActionOutput", "OutputUUID": uuid, "OutputName": name]]),
                action(show, ["Text": title, "Opaque": ["CustomOutputName": "Number", "OutputName": "Number", "OutputUUID": uuid]]),
                action(conditional, ["GroupingIdentifier": id, "WFControlFlowMode": 2])
            ]
        }
        let first = action(show, ["Text": "before"]), middle = action(show, ["Text": "between"]), last = action(show, ["Text": "after"])
        let originalA = group("a", internalID, "Number", 1, "first")
        let originalB = group("b", external, "Number1", 0, "second")
        let editor = try NativeShortcutStructureEditor(plist: plist([first] + originalA + [middle] + originalB + [last]),
            source: source, mode: "v2", origins: [
                origin(0, "show(\"before\")", source, show), origin(3, "show(\"first\")", source, show),
                origin(5, "show(\"between\")", source, show), origin(8, "show(\"second\")", source, show),
                origin(10, "show(\"after\")", source, show)
            ])
        let plan = try editor.plan(.duplicate(2))
        XCTAssertEqual(plan.source, "show(\"before\")\n" + a + a + "show(\"between\")\n" + b + "show(\"after\")\n")
        var copy = group("copy", copiedInternal, "Number1", 1, "first")
        // An untyped dictionary is literal data, including its old UUID.
        copy[2] = originalA[2]
        let expected = [first] + originalA + copy + [middle] + group("b", external, "Number2", 0, "second") + [last]
        try plan.verify(plist(expected))
        var wrongName = expected
        var params = try XCTUnwrap(wrongName[5]["WFWorkflowActionParameters"] as? [String: Any])
        params["CustomOutputName"] = "Number999"
        wrongName[5]["WFWorkflowActionParameters"] = params
        XCTAssertThrowsError(try plan.verify(plist(wrongName)))
        var wrongReference = expected
        params = try XCTUnwrap(wrongReference[6]["WFWorkflowActionParameters"] as? [String: Any])
        params["Condition"] = ["Type": "ActionOutput", "OutputUUID": copiedInternal, "OutputName": "Number"]
        wrongReference[6]["WFWorkflowActionParameters"] = params
        XCTAssertThrowsError(try plan.verify(plist(wrongReference)))
    }

    func testIncompleteOrAuthoredNumberCounterKeepsStrictNames() throws {
        for hasAuthored in [false, true] {
            let block = "if true {\n\tshow(\"inside\")\n}\n"
            let source = "number(9)\n" + block + "show(\"after\")\n"
            let oldName = hasAuthored ? "Number" : "Number7"
            func group(_ id: String, _ uuid: String, _ name: String) -> [[String: Any]] {
                [
                    action("is.workflow.actions.number", ["UUID": uuid, "CustomOutputName": name, "WFNumberActionNumber": 1]),
                    action(conditional, ["GroupingIdentifier": id, "WFControlFlowMode": 0,
                        "Condition": ["Type": "ActionOutput", "OutputUUID": uuid, "OutputName": name]]),
                    action(show, ["Text": "inside"]),
                    action(conditional, ["GroupingIdentifier": id, "WFControlFlowMode": 2])
                ]
            }
            let first = action("is.workflow.actions.number", ["UUID": external,
                "CustomOutputName": hasAuthored ? "Number9" : "authored", "WFNumberActionNumber": 9])
            let last = action(show, ["Text": "after"]), original = group("g", internalID, oldName)
            let editor = try NativeShortcutStructureEditor(plist: plist([first] + original + [last]),
                source: source, mode: "v2", origins: [
                    origin(0, "number(9)", source, "is.workflow.actions.number"),
                    origin(3, "show(\"inside\")", source, show), origin(5, "show(\"after\")", source, show)
                ])
            let plan = try editor.plan(.duplicate(2))
            try plan.verify(plist([first] + original + group("copy", copiedInternal, oldName) + [last]))
            XCTAssertThrowsError(try plan.verify(plist([first] + original + group("copy", copiedInternal, "Number1") + [last])))
        }
    }

    func testAssignmentsAndPartialStatementsRemainIneligible() throws {
        for source in ["let result = text(\"A\")\n", "text(\"A\"); show(\"B\")\n"] {
            let editor = try NativeShortcutStructureEditor(plist: plist([action(text, ["UUID": internalID])]), source: source, mode: "v2", origins: [
                origin(0, "text(\"A\")", source, text)
            ])
            XCTAssertFalse(editor.canDuplicate(0))
            XCTAssertThrowsError(try editor.plan(.duplicate(0)))
        }
    }

    func testAmbiguousNestedSameKindAndUnmappedGroupsRemainIneligible() throws {
        let source = "if true {\n\tif true {\n\t\tshow(\"A\")\n\t}\n}\n"
        let actions = [
            action(conditional, ["GroupingIdentifier": "outer", "WFControlFlowMode": 0]),
            action(conditional, ["GroupingIdentifier": "inner", "WFControlFlowMode": 0]),
            action(show, ["Text": "A"]),
            action(conditional, ["GroupingIdentifier": "inner", "WFControlFlowMode": 2]),
            action(conditional, ["GroupingIdentifier": "outer", "WFControlFlowMode": 2])
        ]
        let editor = try NativeShortcutStructureEditor(plist: plist(actions), source: source, mode: "v2", origins: [
            origin(2, "show(\"A\")", source, show)
        ])
        for index in [0, 1, 3, 4] {
            XCTAssertFalse(editor.canDuplicate(index))
            XCTAssertThrowsError(try editor.plan(.duplicate(index)))
        }
    }

    func testLegacyGraphOnlyAndGeneratedNothingKeepExistingGuards() throws {
        let data = try plist([action(text, ["UUID": internalID]), action(nothing)])
        let legacy = try NativeShortcutStructureEditor(plist: data, source: "", mode: "legacy", origins: [])
        XCTAssertFalse(legacy.canDuplicate(0))
        XCTAssertFalse(legacy.canDuplicate(1))
        XCTAssertThrowsError(try legacy.plan(.duplicate(0)))
        let source = "text(\"value\")\n"
        let v2 = try NativeShortcutStructureEditor(plist: data, source: source, mode: "v2", origins: [])
        XCTAssertFalse(v2.canDuplicate(0))
        XCTAssertThrowsError(try v2.plan(.duplicate(0)))
    }
}
