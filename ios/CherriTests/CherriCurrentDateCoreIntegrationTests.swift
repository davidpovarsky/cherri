import CoreFoundation
import Foundation
import XCTest
@testable import Cherri

/// Linked Swift/C consumer coverage for the PR85/PR95 engine adoption.
/// This file is prepared separately from the frozen Native370 candidate.
/// Running it requires a newly qualified Core and an app built with that Core.
/// It observes serialized compiler output; no Apple Shortcut is executed.
final class CherriCurrentDateCoreIntegrationTests: XCTestCase {
    private let logVariable = "__cherri_debug_log"
    private let eventVariable = "__cherri_debug_log_events"

    func testScopedCurrentDateSourceEventsThroughLinkedCore() async throws {
        for mode in ["legacy", "v2"] {
            let declaration = mode == "legacy" ? "const" : "let"
            // Exact authored fixture from TestP15DebugSourceCurrentDateScopedMeasureBothFrontends.
            let source = "debugClearLogs()\n" + declaration + " flag = true\ndebugLog()\n" +
                declaration + " captured = measure(\"scoped-current-date\") {\nyield CurrentDate\n}\ndebugLog()\n" +
                "getVariable(captured)\ndebugLogPrevious()\ndebugExport(\"json\",true,true,false)\n"
            let actions = try await compileActions(source, mode: mode)
            let observed = try sourceEventShapes(actions)
            let coverage = containsString(actions.map(\.parameters), "SOURCE_EVENT_COVERAGE_VERIFIED")
            XCTAssertEqual(observed, ["Bool", "Number", "Date", "Date"], mode)
            XCTAssertTrue(coverage, mode)
            print("[CHERRI_CURRENTDATE_CORE] mode=\(mode) observed-events=\(observed) coverage-marker=\(coverage)")
        }
    }

    func testKnownScopedCurrentDateDoesNotEnrollUnknownSidecarThroughLinkedCore() async throws {
        for mode in ["legacy", "v2"] {
            let declaration = mode == "legacy" ? "const" : "let"
            let source = declaration + " captured = measure(\"scoped-date-only\") {\nyield CurrentDate\n}\ndebugLog()\ndebugExport()\n"
            let actions = try await compileActions(source, mode: mode)
            let hasSidecar = actions.contains { ($0.parameters["WFVariableName"] as? String) == eventVariable }
            XCTAssertFalse(hasSidecar,
                           "\(mode): a known scalar Date must not enroll an Unknown sidecar")
            XCTAssertTrue(actions.contains { action in
                guard action.identifier == "is.workflow.actions.getvariable",
                      let reference = action.parameters["WFVariable"] as? [String: Any],
                      let value = reference["Value"] as? [String: Any] else { return false }
                return reference["WFSerializationType"] as? String == "WFTextTokenAttachment" &&
                    NSDictionary(dictionary: value).isEqual(to: ["Type": "CurrentDate"])
            }, "The real measured workflow must retain its original CurrentDate input")
            print("[CHERRI_CURRENTDATE_CORE] mode=\(mode) known-date-only-has-sidecar=\(hasSidecar)")
        }
    }

    func testUnprovenCurrentDateReferencesRemainUnknownThroughLinkedCore() async throws {
        // The C ABI accepts authored source, not private Go proof objects.
        // These cases exercise the public raw-native boundary. The
        // retained Go reference-guard tests still own their internal mutations.
        let references: [(String, [String: Any])] = [
            ("mutable-lookalike", ["WFSerializationType": "WFTextTokenAttachment",
                                   "Value": ["Type": "Variable", "VariableName": "CurrentDate"]]),
            ("transformed", ["WFSerializationType": "WFTextTokenAttachment",
                              "Value": ["Type": "CurrentDate", "Aggrandizements": [
                                ["Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem"]]]]),
            ("hidden-payload", ["WFSerializationType": "WFTextTokenAttachment",
                                 "Value": ["Type": "CurrentDate", "Value": "foreign"]])
        ]
        for mode in ["legacy", "v2"] {
            let declaration = mode == "legacy" ? "const" : "let"
            let enrollment = "debugClearLogs()\n" + declaration + " flag = true\ndebugLog()\n"
            for (label, reference) in references {
                let uuid = "CDE00000-0000-0000-0000-000000000001"
                let parameters: [String: Any] = ["UUID": uuid, "WFVariable": reference]
                let json = try XCTUnwrap(String(data: JSONSerialization.data(
                    withJSONObject: parameters, options: [.sortedKeys]), encoding: .utf8))
                let rawAction = mode == "legacy" ? "rawAction" : "native.action"
                let source = enrollment + rawAction + "(\"is.workflow.actions.getvariable\"," + json + ")\n" +
                    "debugLog()\ndebugExport(\"json\",true,true,false)\n"
                let actions = try await compileActions(source, mode: mode)
                let raw = try XCTUnwrap(actions.first { ($0.parameters["UUID"] as? String) == uuid })
                let observed = try XCTUnwrap(raw.parameters["WFVariable"] as? [String: Any])
                XCTAssertTrue(NSDictionary(dictionary: observed).isEqual(to: reference),
                              "\(mode)/\(label): preserve the complete original untrusted reference")
                let rawShapes = try sourceEventShapes(actions)
                XCTAssertEqual(rawShapes, ["Bool", "Unknown"], "\(mode)/\(label)")
                print("[CHERRI_CURRENTDATE_CORE] mode=\(mode) case=\(label) raw-reference-events=\(rawShapes)")
            }
        }
    }

    private func compileActions(_ source: String, mode: String) async throws -> [NativeShortcutAction] {
        let compiled = try await CherriCompiler.compile(
            source: source, name: "CurrentDate Core Consumer", mode: mode, buildProfile: .debug)
        XCTAssertEqual(compiled.actualMode, mode)
        XCTAssertNil(compiled.signedShortcut)
        XCTAssertEqual(compiled.sourceRequest.source, source)
        let actions = try NativeShortcutAction.decode(compiled.plist)
        XCTAssertFalse(actions.isEmpty)
        return actions
    }

    /// Port of the existing p15CheckSourceEventGraph observation predicates.
    /// Counts use Apple's actual `Input` key. Each scalar event must refer to
    /// the exact raw append, its earlier producer, and its own metadata record.
    private func sourceEventShapes(_ actions: [NativeShortcutAction]) throws -> [String] {
        var byID: [String: Int] = [:]
        for (index, action) in actions.enumerated() {
            if let id = action.parameters["UUID"] as? String, !id.isEmpty {
                XCTAssertNil(byID[id], "Duplicate producer UUID")
                byID[id] = index
            }
        }
        var shapes: [String] = []
        var sidecars = 0
        for (index, action) in actions.enumerated() where action.identifier == "is.workflow.actions.appendvariable" {
            let parameters = action.parameters
            if parameters["WFVariableName"] as? String == eventVariable { sidecars += 1; continue }
            guard parameters["WFVariableName"] as? String == logVariable else { continue }
            let producer = try outputUUID(parameters["WFInput"])
            let producerIndex = try XCTUnwrap(byID[producer], "Raw append must have an actual producer")
            XCTAssertLessThan(producerIndex, index)
            guard index > 0, index + 5 < actions.count else {
                XCTFail("Source event graph is incomplete")
                throw EventGraphError.incomplete
            }
            let before = actions[index - 1], after = actions[index + 1], count = actions[index + 2]
            for counter in [before, after, count] {
                XCTAssertEqual(counter.identifier, "is.workflow.actions.count")
                XCTAssertEqual(counter.parameters["WFCountType"] as? String, "Items")
            }
            for counter in [before, after] {
                let token = try XCTUnwrap(counter.parameters["Input"] as? [String: Any])
                XCTAssertEqual(token["WFSerializationType"] as? String, "WFTextTokenAttachment")
                let input = try tokenValue(counter.parameters["Input"])
                XCTAssertEqual(input["Type"] as? String, "Variable")
                XCTAssertEqual(input["VariableName"] as? String, logVariable)
                XCTAssertNil(input["Aggrandizements"])
            }
            let countInput = try XCTUnwrap(count.parameters["Input"] as? [String: Any])
            let rawInput = try XCTUnwrap(parameters["WFInput"] as? [String: Any])
            XCTAssertTrue(NSDictionary(dictionary: countInput).isEqual(to: rawInput), "Count the same original input")
            let dictionary = actions[index + 3], event = actions[index + 4], restore = actions[index + 5]
            XCTAssertEqual(dictionary.identifier, "is.workflow.actions.dictionary")
            XCTAssertEqual(event.identifier, "is.workflow.actions.appendvariable")
            XCTAssertEqual(event.parameters["WFVariableName"] as? String, eventVariable)
            XCTAssertEqual(try outputUUID(event.parameters["WFInput"]), dictionary.parameters["UUID"] as? String)
            XCTAssertEqual(restore.identifier, "is.workflow.actions.getvariable")
            XCTAssertEqual(try outputUUID(restore.parameters["WFVariable"]), parameters["UUID"] as? String)
            let fields = try dictionaryFields(dictionary.parameters["WFItems"])
            XCTAssertEqual(Set(fields.keys), Set(["before", "after", "count", "sourceType", "label", "hasLabel"]))
            for (key, counter) in [("before", before), ("after", after), ("count", count)] {
                let field = try XCTUnwrap(fields[key])
                try requireItemType(field, 3)
                XCTAssertEqual(try outputUUID(field["WFValue"]), counter.parameters["UUID"] as? String)
            }
            for key in ["sourceType", "label"] {
                let field = try XCTUnwrap(fields[key])
                try requireItemType(field, 0)
                XCTAssertNil(try tokenValue(field["WFValue"])["attachmentsByRange"], "Source metadata must be literal")
            }
            let sourceField = try XCTUnwrap(fields["sourceType"])
            let shape = try XCTUnwrap(try tokenValue(sourceField["WFValue"])["string"] as? String)
            XCTAssertFalse(shape.isEmpty)
            XCTAssertFalse(containsOutputReference(dictionary.parameters, producer), "Scalar metadata must not box the original payload")
            shapes.append(shape)
        }
        XCTAssertEqual(sidecars, shapes.count, "Exactly one source event per original raw append")
        return shapes
    }

    private func tokenValue(_ raw: Any?) throws -> [String: Any] {
        let token = try XCTUnwrap(raw as? [String: Any])
        return try XCTUnwrap(token["Value"] as? [String: Any])
    }

    private func requireItemType(_ field: [String: Any], _ expected: Double) throws {
        let itemType = try XCTUnwrap(field["WFItemType"] as? NSNumber)
        XCTAssertNotEqual(CFGetTypeID(itemType), CFBooleanGetTypeID())
        XCTAssertEqual(itemType.doubleValue, expected)
    }

    private func outputUUID(_ raw: Any?) throws -> String {
        let token = try XCTUnwrap(raw as? [String: Any])
        let value = try tokenValue(raw)
        let reference: [String: Any]
        if token["WFSerializationType"] as? String == "WFTextTokenAttachment" {
            reference = value
        } else {
            XCTAssertEqual(token["WFSerializationType"] as? String, "WFTextTokenString")
            let attachments = try XCTUnwrap(value["attachmentsByRange"] as? [String: Any])
            reference = try XCTUnwrap(attachments["{0, 1}"] as? [String: Any])
        }
        XCTAssertEqual(reference["Type"] as? String, "ActionOutput")
        let id = try XCTUnwrap(reference["OutputUUID"] as? String)
        XCTAssertFalse(id.isEmpty)
        return id
    }

    private func dictionaryFields(_ raw: Any?) throws -> [String: [String: Any]] {
        let value = try tokenValue(raw)
        let rows = try XCTUnwrap(value["WFDictionaryFieldValueItems"] as? [[String: Any]])
        var fields: [String: [String: Any]] = [:]
        for row in rows {
            let key = try tokenValue(row["WFKey"])
            let name = try XCTUnwrap((key["string"] ?? key["String"]) as? String)
            XCTAssertFalse(name.isEmpty)
            XCTAssertNil(fields[name], "Duplicate scalar metadata field")
            fields[name] = row
        }
        return fields
    }

    private func containsString(_ raw: Any, _ literal: String) -> Bool {
        if let text = raw as? String { return text.contains(literal) }
        if let map = raw as? [String: Any] { return map.values.contains { containsString($0, literal) } }
        if let array = raw as? [Any] { return array.contains { containsString($0, literal) } }
        return false
    }

    private func containsOutputReference(_ raw: Any, _ id: String) -> Bool {
        if let map = raw as? [String: Any] {
            if map["Type"] as? String == "ActionOutput", map["OutputUUID"] as? String == id { return true }
            return map.values.contains { containsOutputReference($0, id) }
        }
        if let array = raw as? [Any] { return array.contains { containsOutputReference($0, id) } }
        return false
    }

    private enum EventGraphError: Error { case incomplete }
}
