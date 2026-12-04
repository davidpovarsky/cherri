import Foundation
import XCTest
@testable import Cherri

final class NativeRichReferenceNameTests: XCTestCase {
    private let names = ["Ask", "CurrentDate", "DeviceDetails", "ShortcutInput", "ExtensionInput"]
    private let producerUUID = "12345678-1234-4abc-8def-1234567890ab"

    private func context(actions: [NativeShortcutAction] = []) throws -> NativeRichValue.Context {
        let metadata = try XCTUnwrap(NativeVariablePresentationMetadata.bundled)
        XCTAssertEqual(metadata.source, "davidpovarsky/preview-shortcut@3c8e19cb2c331d0572394fcbd3a1b385dfaaf3a3")
        return NativeRichValue.Context(actions: actions, metadata: metadata)
    }

    private func producer(name: String, id: Int = 3) -> NativeShortcutAction {
        NativeShortcutAction(id: id, identifier: "is.workflow.actions.gettext",
                             parameters: ["UUID": producerUUID, "CustomOutputName": name],
                             controlMode: nil, depth: 0)
    }

    private func bytes(_ value: Any) throws -> Data {
        try JSONSerialization.data(withJSONObject: value, options: [.sortedKeys])
    }

    private func reference(_ value: [String: Any], context: NativeRichValue.Context,
                           file: StaticString = #filePath, line: UInt = #line) throws -> NativeRichReference {
        let before = try bytes(value)
        let decoded = try XCTUnwrap(NativeRichValue.decode(value, context: context), file: file, line: line)
        XCTAssertEqual(try bytes(value), before, file: file, line: line)
        XCTAssertEqual(decoded.segments.count, 1, file: file, line: line)
        guard case let .reference(result) = try XCTUnwrap(decoded.segments.first, file: file, line: line) else {
            XCTFail("Expected the original rich reference decoder to produce a reference", file: file, line: line)
            throw CocoaError(.coderReadCorrupt)
        }
        return result
    }

    private func assertName(_ reference: NativeRichReference, equals name: String,
                            file: StaticString = #filePath, line: UInt = #line) {
        XCTAssertEqual(Array(reference.label.utf8), Array(name.utf8), file: file, line: line)
    }

    func testNamedVariablesKeepAuthoredGlobalSpellingsAcrossOriginalForms() throws {
        let context = try context()
        for name in names {
            let payload: [String: Any] = ["Type": "Variable", "VariableName": name]
            let attachment: [String: Any] = ["WFSerializationType": "WFTextTokenAttachment", "Value": payload]
            let forms: [[String: Any]] = [payload, attachment,
                ["WFSerializationType": "WFVariableAttachment", "Value": payload],
                ["Type": "Variable", "Variable": attachment]]
            for value in forms {
                let result = try reference(value, context: context)
                assertName(result, equals: name)
                XCTAssertEqual(result.type, "Variable")
                XCTAssertEqual(result.icon, "f_cursive")
                XCTAssertNil(result.outputUUID)
                XCTAssertNil(result.producerIndex)
                XCTAssertNil(result.producerIdentifier)
                XCTAssertEqual(result.modifiers, [])
            }
        }
    }

    func testActionOutputNamesAndProducerFallbackKeepTheirOriginalIdentity() throws {
        for name in names {
            let context = try context(actions: [producer(name: name)])
            for explicitName in [true, false] {
                var value: [String: Any] = ["Type": "ActionOutput", "OutputUUID": producerUUID]
                if explicitName { value["OutputName"] = name }
                let result = try reference(value, context: context)
                assertName(result, equals: name)
                XCTAssertEqual(result.type, "ActionOutput")
                XCTAssertEqual(result.icon, "wand_stars")
                XCTAssertEqual(result.outputUUID, producerUUID)
                XCTAssertEqual(result.producerIndex, 3)
                XCTAssertEqual(result.producerIdentifier, "is.workflow.actions.gettext")
            }
        }
    }

    func testTokenNamesPreserveUTF16PositionsAndSurroundingSourceText() throws {
        let prefix = "עברית 😀 "
        let middle = " / e\u{301} "
        let suffix = " סוף"
        let text = prefix + "\u{FFFC}" + middle + "\u{FFFC}" + suffix
        let first = prefix.utf16.count
        let second = first + 1 + middle.utf16.count
        let value: [String: Any] = ["WFSerializationType": "WFTextTokenString", "Value": [
            "string": text, "attachmentsByRange": [
                "{\(second), 1}": ["Type": "ActionOutput", "OutputName": "CurrentDate", "OutputUUID": producerUUID],
                "{\(first), 1}": ["Type": "Variable", "VariableName": "Ask"]]]]
        let before = try bytes(value)
        let result = try XCTUnwrap(NativeRichValue.decode(value, context: try context(actions: [producer(name: "unused")])))
        XCTAssertEqual(try bytes(value), before)
        XCTAssertEqual(result.segments.count, 5)
        guard result.segments.count == 5,
              case let .text(actualPrefix) = result.segments[0],
              case let .reference(variable) = result.segments[1],
              case let .text(actualMiddle) = result.segments[2],
              case let .reference(output) = result.segments[3],
              case let .text(actualSuffix) = result.segments[4] else {
            return XCTFail("The original UTF16 token boundaries must remain intact")
        }
        XCTAssertEqual(Array(actualPrefix.utf8), Array(prefix.utf8))
        XCTAssertEqual(Array(actualMiddle.utf8), Array(middle.utf8))
        XCTAssertEqual(Array(actualSuffix.utf8), Array(suffix.utf8))
        assertName(variable, equals: "Ask")
        assertName(output, equals: "CurrentDate")
        XCTAssertEqual(output.outputUUID, producerUUID)
        XCTAssertEqual(output.producerIndex, 3)
    }

    func testActualGlobalTypesKeepOriginalLabelsIconsAndPrompt() throws {
        let context = try context()
        let controls = [
            ("Ask", "Ask Each Time", "text_bubble"),
            ("CurrentDate", "Current Date", "calendar"),
            ("DeviceDetails", "Device Details", "desktopcomputer"),
            ("ExtensionInput", "Shortcut Input", "layers_fill"),
            ("Clipboard", "Clipboard", "doc_on_clipboard"),
        ]
        for (type, name, icon) in controls {
            let result = try reference(["Type": type], context: context)
            assertName(result, equals: name)
            XCTAssertEqual(result.type, type)
            XCTAssertEqual(result.icon, icon)
            XCTAssertNil(result.outputUUID)
            XCTAssertNil(result.producerIndex)
        }
        let prompt = "שאלה %@ <x> e\u{301}"
        let ask = try reference(["Type": "Ask", "Prompt": prompt], context: context)
        assertName(ask, equals: "Ask Each Time: \"\(prompt)\"")
        XCTAssertNil(NativeRichValue.decode(["Type": "ShortcutInput"], context: context))
    }

    func testAuthoredUnicodeAndModifierTextRemainByteExact() throws {
        let context = try context()
        for name in ["e\u{301}", "é", "עברית 😀", "<b>Ask</b>", "%@\n\u{200F}שם"] {
            let key = "גיל e\u{301}"
            let property = "מאפיין 😀"
            let result = try reference(["Type": "Variable", "VariableName": name, "Aggrandizements": [
                ["Type": "WFDictionaryValueVariableAggrandizement", "DictionaryKey": key],
                ["Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem"],
                ["Type": "WFPropertyVariableAggrandizement", "PropertyName": property],
            ]], context: context)
            assertName(result, equals: name)
            XCTAssertEqual(result.modifiers.map { Array($0.utf8) }, [key, "Text", property].map { Array($0.utf8) })
            XCTAssertEqual(Array(result.title.utf8), Array("\(name) (\(key)) (Text) (\(property))".utf8))
        }
    }

    func testOpaqueFieldsAndAmbiguousProducersKeepConservativeFallbacks() throws {
        let context = try context(actions: [producer(name: "one", id: 3), producer(name: "two", id: 7)])
        let raw: [String: Any] = ["Type": "ActionOutput", "OutputUUID": producerUUID, "OutputName": "Ask"]
        let result = try reference(raw, context: context)
        assertName(result, equals: "Ask")
        XCTAssertEqual(result.outputUUID, producerUUID)
        XCTAssertNil(result.producerIndex)
        XCTAssertNil(result.producerIdentifier)
        let dangling = try reference(raw, context: try self.context())
        assertName(dangling, equals: "Ask")
        XCTAssertNil(dangling.producerIndex)
        let invalid: [[String: Any]] = [
            ["Type": "Variable", "VariableName": "Ask", "Opaque": ["preserve": "all"]],
            ["Type": "Variable", "VariableName": 42],
            ["Type": "ActionOutput", "OutputUUID": "invalid", "OutputName": "Ask"],
            ["Type": "Variable", "VariableName": "Ask", "Aggrandizements": [["Type": "Unknown", "Value": "keep"]]],
            ["WFSerializationType": "UnknownAttachment", "Value": raw],
        ]
        for value in invalid {
            let before = try bytes(value)
            XCTAssertNil(NativeRichValue.decode(value, context: context))
            XCTAssertEqual(try bytes(value), before)
        }
    }
}
