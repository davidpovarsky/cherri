import Foundation
import XCTest
@testable import Cherri

final class NativePreviewTokenTests: XCTestCase {
    private let uuid = "12345678-1234-4abc-8def-1234567890ab"

    override func setUpWithError() throws {
        try super.setUpWithError()
        let metadata = try XCTUnwrap(NativeVariablePresentationMetadata.bundled)
        XCTAssertEqual(metadata.version, 1)
        XCTAssertEqual(metadata.source,
                       "davidpovarsky/preview-shortcut@3c8e19cb2c331d0572394fcbd3a1b385dfaaf3a3")
        XCTAssertEqual(metadata.globalIcons["ExtensionInput"], "layers_fill")
    }

    private func envelope(_ value: [String: Any],
                          serialization: String = "WFTextTokenAttachment") -> [String: Any] {
        ["WFSerializationType": serialization, "Value": value]
    }

    private func assertBadge(_ object: [String: Any], equals expected: String?,
                             file: StaticString = #filePath, line: UInt = #line) throws {
        let before = try JSONSerialization.data(withJSONObject: object, options: [.sortedKeys])
        let actual = NativePreviewToken.name(object)
        if let expected {
            let name = try XCTUnwrap(actual, file: file, line: line)
            XCTAssertTrue(name.utf8.elementsEqual(expected.utf8),
                          "The original label is authored data, not a localized or normalized name",
                          file: file, line: line)
        } else {
            XCTAssertNil(actual, "An opaque value must remain a dictionary without a variable badge",
                         file: file, line: line)
        }
        XCTAssertEqual(try JSONSerialization.data(withJSONObject: object, options: [.sortedKeys]), before,
                       "Badge inspection must preserve every original field and value", file: file, line: line)
    }

    func testOpaqueUnwrappedValueDoesNotAcquireVariableBadge() throws {
        let value: [String: Any] = ["Type": "Variable", "VariableName": "ordinary user data שלום"]
        try assertBadge(["Value": value], equals: nil)
        try assertBadge(["Variable": ["Value": value]], equals: nil)
        try assertBadge(["Value": value, "Owner": "opaque %@ e\u{301}"], equals: nil)
    }

    func testUnknownOrContradictorySerializationDoesNotAcquireVariableBadge() throws {
        let value: [String: Any] = ["Type": "Variable", "VariableName": "retained name"]
        for serialization in ["FutureSerialization", "WFDictionaryFieldValue", "WFTextTokenString"] {
            try assertBadge(envelope(value, serialization: serialization), equals: nil)
        }
        try assertBadge(["WFSerializationType": true, "Value": value], equals: nil)
        try assertBadge(envelope(["Type": "FutureVariableType", "OutputName": "opaque name"]), equals: nil)
    }

    func testUnprovenActionOutputDoesNotAcquireVariableBadge() throws {
        let invalidIdentifiers: [Any?] = [nil, "not-a-uuid", 7, true]
        for identifier in invalidIdentifiers {
            var value: [String: Any] = ["Type": "ActionOutput", "OutputName": "not a proven output"]
            if let identifier { value["OutputUUID"] = identifier }
            try assertBadge(envelope(value), equals: nil)
        }
    }

    func testUnknownReferenceFieldsAndModifiersRemainOpaque() throws {
        let reference: [String: Any] = ["Type": "ActionOutput", "OutputUUID": uuid, "OutputName": "result"]
        var unknownField = reference
        unknownField["FutureField"] = ["original": "שלום", "enabled": true]
        try assertBadge(envelope(unknownField), equals: nil)
        var unknownModifier = reference
        unknownModifier["Aggrandizements"] = [["Type": "FutureAggrandizement", "Keep": "original"]]
        try assertBadge(envelope(unknownModifier), equals: nil)
        var opaqueEnvelope = envelope(reference)
        opaqueEnvelope["Extra"] = ["all": [1, 2, 3]]
        try assertBadge(opaqueEnvelope, equals: nil)
    }

    func testConditionalWrapperRequiresCompleteKnownEnvelope() throws {
        let reference = envelope(["Type": "ActionOutput", "OutputUUID": uuid, "OutputName": "source"])
        try assertBadge(["Type": "FutureConditionalType", "Variable": reference], equals: nil)
        try assertBadge(["Type": "Variable", "Variable": reference, "Unknown": "retain me"], equals: nil)
        var opaqueReference = reference
        opaqueReference["WFSerializationType"] = "FutureSerialization"
        try assertBadge(["Type": "Variable", "Variable": opaqueReference], equals: nil)
    }

    func testKnownNamedAttachmentsKeepExactOriginalLabel() throws {
        let names = ["Ask", "CurrentDate", "DeviceDetails", "ShortcutInput", "שלום 😀 %@ e\u{301}", "é"]
        for name in names {
            for serialization in ["WFTextTokenAttachment", "WFVariableAttachment"] {
                let variable = envelope(["Type": "Variable", "VariableName": name], serialization: serialization)
                try assertBadge(variable, equals: name)
                let output = envelope(["Type": "ActionOutput", "OutputUUID": uuid.lowercased(),
                                       "OutputName": name], serialization: serialization)
                try assertBadge(output, equals: name)
            }
        }
        let value: [String: Any] = ["Type": "ActionOutput", "OutputUUID": uuid,
                                   "OutputName": "original", "VariableName": "first selected name",
                                   "PropertyName": "property", "Prompt": "prompt %@ שלום",
                                   "Aggrandizements": [["Type": "WFDictionaryValueVariableAggrandizement",
                                                        "DictionaryKey": "age"]]]
        try assertBadge(envelope(value), equals: "first selected name")
    }

    func testKnownConditionalAndTypeFallbackKeepOriginalLabel() throws {
        let reference = envelope(["Type": "ActionOutput", "OutputUUID": uuid, "OutputName": "result שלום"])
        try assertBadge(["Type": "Variable", "Variable": reference], equals: "result שלום")
        try assertBadge(envelope(["Type": "ActionOutput", "OutputUUID": uuid]), equals: "ActionOutput")
        for type in ["Ask", "CurrentDate", "DeviceDetails", "ExtensionInput", "Clipboard"] {
            try assertBadge(envelope(["Type": type, "Prompt": "question e\u{301} %@"]), equals: type)
        }
        try assertBadge(envelope(["Type": "Variable", "VariableName": "", "OutputName": "fallback name"]),
                        equals: "fallback name")
    }

    func testTokenStringsAndOrdinaryDictionariesKeepOriginalNoBadgeResult() throws {
        try assertBadge(["ordinary": ["Name": "value", "Type": "user data"]], equals: nil)
        let plain: [String: Any] = ["WFSerializationType": "WFTextTokenString", "Value": ["string": "literal"]]
        try assertBadge(plain, equals: nil)
        let token: [String: Any] = ["WFSerializationType": "WFTextTokenString", "Value": [
            "string": "\u{FFFC}", "attachmentsByRange": ["{0, 1}": [
                "Type": "ActionOutput", "OutputUUID": uuid, "OutputName": "original"]]]]
        try assertBadge(token, equals: nil)
        try assertBadge(["Value": ["Type": "Variable", "VariableName": "original", "attachmentsByRange": [:]]],
                        equals: nil)
    }
}
