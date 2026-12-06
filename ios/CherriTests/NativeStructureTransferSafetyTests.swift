import XCTest
@testable import Cherri

final class NativeStructureTransferSafetyTests: XCTestCase {
    private let first = "A1B2C3D4-E5F6-47A8-9B0C-1D2E3F4A5B6C"
    private let second = "22222222-2222-4222-8222-222222222222"
    private func action(_ parameters: [String: Any]) -> [String: Any] {
        var values: [String: Any] = ["WFDelayTime": 1]
        for (key, value) in parameters { values[key] = value }
        return ["WFWorkflowActionIdentifier": "is.workflow.actions.delay",
                "WFWorkflowActionParameters": values]
    }
    private func requireClosed(_ actions: [[String: Any]], range: Range<Int>) throws {
        try NativeStructureTransferSafety.requireClosedRegion(actions + [
            ["WFWorkflowActionIdentifier": "is.workflow.actions.nothing",
             "WFWorkflowActionParameters": [:]]
        ], range: range)
    }
    private func reference(_ id: String) -> [String: Any] {
        ["Type": "ActionOutput", "OutputUUID": id]
    }
    func testLiteralRegionIsClosed() throws {
        try requireClosed(
            [action(["WFDelayTime": 1]), action(["WFDelayTime": 2])], range: 0..<1)
    }
    func testInternalOutputIdentityAndCaseArePreserved() throws {
        let number: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.number",
                                     "WFWorkflowActionParameters": ["UUID": first.uppercased(), "WFNumberActionNumber": 1]]
        let actions = [number, action(["WFDelayTime": reference(first.lowercased())])]
        try requireClosed(actions, range: 0..<2)
    }
    func testIncomingExternalOutputIsRejected() {
        let number: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.number",
                                     "WFWorkflowActionParameters": ["UUID": first, "WFNumberActionNumber": 1]]
        let actions = [number, action(["WFDelayTime": reference(first)])]
        XCTAssertThrowsError(try requireClosed(actions, range: 1..<2))
    }
    func testOutgoingOutputUseIsRejected() {
        let number: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.number",
                                     "WFWorkflowActionParameters": ["UUID": first, "WFNumberActionNumber": 1]]
        let actions = [number, action(["WFDelayTime": reference(first)])]
        XCTAssertThrowsError(try requireClosed(actions, range: 0..<1))
    }
    func testUnknownOrContextBoundDiscriminatorIsNotAssumedIndependent() {
        for type in ["Variable", "UnknownFutureCarrier"] {
            let actions = [action(["WFInput": ["Type": type, "VariableName": "item"]])]
            XCTAssertThrowsError(try requireClosed(actions, range: 0..<1))
        }
    }
    func testNamedWriteCannotBypassUUIDClosure() {
        let actions = [action(["WFVariableName": "answer"])]
        XCTAssertThrowsError(try requireClosed(actions, range: 0..<1))
    }
    func testOrdinaryOutputUUIDKeyWithoutDiscriminatorIsData() throws {
        let actions = [action(["Literal": ["OutputUUID": second]])]
        try requireClosed(actions, range: 0..<1)
    }
    func testExternalContextRemainsConservativelyRejected() throws {
        let actions = [action(["WFDelayTime": 1]), action(["WFInput": ["Type": "Variable", "VariableName": "other"]])]
        XCTAssertThrowsError(try requireClosed(actions, range: 0..<1))
    }
    func testMalformedActualOutputReferenceIsRejected() {
        let actions = [action(["WFInput": ["Type": "ActionOutput", "OutputUUID": "not-a-uuid"]])]
        XCTAssertThrowsError(try requireClosed(actions, range: 0..<1))
    }
    func testDuplicateOwnedUUIDIsRejected() {
        let actions = [action(["UUID": first]), action(["UUID": first])]
        XCTAssertThrowsError(try requireClosed(actions, range: 0..<2))
    }
    func testEmptyAndOutOfBoundsRegionsAreRejected() {
        let actions = [action(["WFDelayTime": 1])]
        for range in [0..<0, 0..<3] {
            XCTAssertThrowsError(try requireClosed(actions, range: range))
        }
    }
    func testAnalysisBudgetIsFailClosed() {
        let actions = [action(["Values": Array(repeating: 0, count: 100_001)])]
        XCTAssertThrowsError(try requireClosed(actions, range: 0..<1))
    }
    func testMissingTerminalNothingIsRejected() {
        XCTAssertThrowsError(try NativeStructureTransferSafety.requireClosedRegion(
            [action(["WFDelayTime": 1]), action(["WFDelayTime": 2])], range: 0..<1))
    }
    func testArbitraryActionWithExplicitLookingInputIsStillRejected() {
        let unknown: [String: Any] = ["WFWorkflowActionIdentifier": "org.example.unknown",
                                     "WFWorkflowActionParameters": ["WFInput": "literal"]]
        XCTAssertThrowsError(try requireClosed([action([:]), unknown], range: 0..<1))
    }
    func testImplicitTextConsumerAnywhereIsRejected() {
        let implicit: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                                      "WFWorkflowActionParameters": [:]]
        XCTAssertThrowsError(try requireClosed([action([:]), implicit], range: 0..<1))
    }
    func testNullAndUnknownNumberCarriersAreRejected() {
        for value in [NSNull(), ["Value": 1], ["WFSerializationType": "UnknownCarrier", "Value": 1]] as [Any] {
            XCTAssertThrowsError(try requireClosed([action(["WFDelayTime": value])], range: 0..<1))
        }
    }
    func testObservedControlResultIsRejectedEvenWithinRegion() {
        let group = "group-for-closure-control"
        let start: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.repeat.count",
                                   "WFWorkflowActionParameters": ["GroupingIdentifier": group, "WFControlFlowMode": 0, "WFRepeatCount": 1]]
        let end: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.repeat.count",
                                 "WFWorkflowActionParameters": ["GroupingIdentifier": group, "WFControlFlowMode": 2, "UUID": first]]
        let consumer: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                                      "WFWorkflowActionParameters": ["WFTextActionText": reference(first)]]
        XCTAssertThrowsError(try requireClosed([start, action([:]), end, consumer], range: 0..<4))
    }


    func testOutsideDelayOutputCannotRelayImplicitPrevious() {
        let actions = [action([:]), action(["UUID": first]),
                       action(["WFDelayTime": reference(first)])]
        XCTAssertThrowsError(try requireClosed(actions, range: 0..<1))
    }

    func testWrappedActualOutputRemainsClosed() throws {
        let number: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.number",
                                     "WFWorkflowActionParameters": ["UUID": first, "WFNumberActionNumber": 1]]
        let wrapper: [String: Any] = ["WFSerializationType": "WFTextTokenAttachment", "Value": reference(first)]
        try requireClosed([number, action(["WFDelayTime": wrapper])], range: 0..<2)
    }

    func testOverDepthLiteralCarrierIsRejected() {
        var value: Any = "literal"
        for _ in 0..<129 { value = ["Nested": value] }
        XCTAssertThrowsError(try requireClosed([action(["Literal": value])], range: 0..<1))
    }

    func testOverDepthReferenceCarrierIsRejected() {
        let number: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.number",
                                     "WFWorkflowActionParameters": ["UUID": first, "WFNumberActionNumber": 1]]
        var value: Any = reference(first)
        for _ in 0..<129 { value = ["WFSerializationType": "WFTextTokenAttachment", "Value": value] }
        XCTAssertThrowsError(try requireClosed([number, action(["WFDelayTime": value])], range: 0..<2))
    }

    private func conditional(_ input: [String: Any]) -> [String: Any] {
        ["WFWorkflowActionIdentifier": "is.workflow.actions.conditional",
         "WFWorkflowActionParameters": ["WFControlFlowMode": 0, "WFCondition": 4,
                                         "WFInput": input, "WFNumberValue": 1]]
    }

    func testExactConditionalInputEnvelopeRecordsOwnedOutput() throws {
        let number: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.number",
                                     "WFWorkflowActionParameters": ["UUID": first, "WFNumberActionNumber": 1]]
        let wrapper: [String: Any] = ["WFSerializationType": "WFTextTokenAttachment", "Value": reference(first)]
        let envelope: [String: Any] = ["Type": "Variable", "Variable": wrapper]
        try requireClosed([number, conditional(envelope)], range: 0..<2)
        XCTAssertThrowsError(try requireClosed([number, conditional(envelope)], range: 1..<2))
    }

    func testConditionalEnvelopeCannotAdmitNamedMalformedOrExtraCarriers() {
        let number: [String: Any] = ["WFWorkflowActionIdentifier": "is.workflow.actions.number",
                                     "WFWorkflowActionParameters": ["UUID": first, "WFNumberActionNumber": 1]]
        let named: [String: Any] = ["WFSerializationType": "WFTextTokenAttachment",
                                    "Value": ["Type": "Variable", "VariableName": "context"]]
        let valid: [String: Any] = ["WFSerializationType": "WFTextTokenAttachment", "Value": reference(first)]
        let malformed: [[String: Any]] = [
            ["Type": "Variable", "Variable": named],
            ["Type": "Variable", "Variable": reference(first)],
            ["Type": "Variable", "Variable": valid, "Extra": "opaque"],
            ["Type": "Variable", "Variable": ["WFSerializationType": "UnknownCarrier", "Value": reference(first)]],
            ["Type": "Variable", "Variable": ["WFSerializationType": "WFTextTokenAttachment", "Value": valid]]
        ]
        for input in malformed {
            XCTAssertThrowsError(try requireClosed([number, conditional(input)], range: 0..<2))
        }
    }
}
