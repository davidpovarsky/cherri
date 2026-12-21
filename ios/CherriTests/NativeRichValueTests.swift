import Foundation
import XCTest
@testable import Cherri

final class NativeRichValueTests: XCTestCase {
    private let uuid = "B84A889A-8E4B-4070-9475-6E37A7CF17DC"
    private let uuid2 = "62F6C2D8-F609-42BB-B26C-E85935481C2B"

    private func action(_ i: Int, uuid: String, name: String) -> NativeShortcutAction {
        NativeShortcutAction(id: i, identifier: "is.workflow.actions.dictionary",
                             parameters: ["UUID": uuid, "CustomOutputName": name],
                             controlMode: nil, depth: 0)
    }

    private func attachment(_ uuid: String, _ name: String, key: String? = nil) -> [String: Any] {
        var value: [String: Any] = ["Type": "ActionOutput", "OutputUUID": uuid, "OutputName": name]
        if let key {
            value["Aggrandizements"] = [
                ["Type": "WFDictionaryValueVariableAggrandizement", "DictionaryKey": key],
                ["Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem"]
            ]
        }
        return value
    }

    private func token(_ string: String, attachments: [String: Any]) -> [String: Any] {
        ["WFSerializationType": "WFTextTokenString", "Value": ["string": string, "attachmentsByRange": attachments]]
    }

    private func reference(_ segment: NativeRichValue.Segment) throws -> NativeRichReference {
        guard case .reference(let ref) = segment else {
            throw CocoaError(.fileReadCorruptFile)
        }
        return ref
    }

    func testMetadataUsesSharedPreviewSource() throws {
        let metadata = try XCTUnwrap(NativeVariablePresentationMetadata.bundled)
        XCTAssertEqual(metadata.version, 1)
        XCTAssertEqual(metadata.coercions.count, 21)
        XCTAssertEqual(metadata.coercions["WFAppContentItem"], "Installed app")
        XCTAssertEqual(metadata.globalIcons["Clipboard"], "doc_on_clipboard")
        XCTAssertEqual(metadata.globalLabels["ExtensionInput"], "Shortcut Input")
        XCTAssertEqual(metadata.source, "davidpovarsky/preview-shortcut@692c5938261b72a18617f02165b6d878407a8cba")
    }

    func testUTF16RangesPreserveUnicodeAndNativeReferenceOrder() throws {
        let prefix = "\u{1F352}\u{05E9}\u{05DC} "
        let middle = " / "
        let suffix = " \u{05D5}\u{05DD}"
        let text = prefix + "\u{FFFC}" + middle + "\u{FFFC}" + suffix
        let first = prefix.utf16.count
        let second = first + 1 + middle.utf16.count
        let context = NativeRichValue.Context(actions: [action(3, uuid: uuid, name: "settings"), action(7, uuid: uuid2, name: "other")])
        let value = token(text, attachments: [
            "{\(second), 1}": attachment(uuid2, "other"),
            "{\(first), 1}": attachment(uuid.lowercased(), "settings", key: "age")
        ])
        let result = try XCTUnwrap(NativeRichValue.decode(value, context: context))
        XCTAssertEqual(result.segments.count, 5)
        XCTAssertEqual(result.segments[0], .text(prefix))
        XCTAssertEqual(result.segments[2], .text(middle))
        XCTAssertEqual(result.segments[4], .text(suffix))
        let a = try reference(result.segments[1])
        let b = try reference(result.segments[3])
        XCTAssertEqual(a.title, "settings (age) (Text)")
        XCTAssertEqual(a.producerIndex, 3)
        XCTAssertEqual(a.producerIdentifier, "is.workflow.actions.dictionary")
        XCTAssertEqual(b.producerIndex, 7)
    }

    func testConditionalWrapperAndGlobalVariable() throws {
        let context = NativeRichValue.Context(actions: [action(1, uuid: uuid, name: "settings")])
        let value: [String: Any] = ["Type": "Variable", "Variable": [
            "WFSerializationType": "WFTextTokenAttachment", "Value": attachment(uuid, "settings")
        ]]
        let result = try XCTUnwrap(NativeRichValue.decode(value, context: context))
        XCTAssertEqual(try reference(result.segments[0]).producerIndex, 1)
        let global: [String: Any] = ["WFSerializationType": "WFTextTokenAttachment", "Value": ["Type": "ExtensionInput"]]
        let input = try reference(XCTUnwrap(NativeRichValue.decode(global, context: context)).segments[0])
        XCTAssertEqual(input.label, "Shortcut Input")
        XCTAssertEqual(input.icon, "layers_fill")
        XCTAssertNil(input.producerIndex)
    }

    func testDuplicateAndDanglingUUIDNeverNavigate() throws {
        let context = NativeRichValue.Context(actions: [action(0, uuid: uuid, name: "a"), action(1, uuid: uuid, name: "b")])
        let duplicate = try reference(XCTUnwrap(NativeRichValue.decode(attachment(uuid, "duplicate"), context: context)).segments[0])
        let dangling = try reference(XCTUnwrap(NativeRichValue.decode(attachment(uuid2, "dangling"), context: context)).segments[0])
        XCTAssertNil(duplicate.producerIndex)
        XCTAssertNil(dangling.producerIndex)
    }

    func testMalformedRangesAndUnknownOpaqueObjectsRemainRaw() {
        let context = NativeRichValue.Context(actions: [])
        let value = attachment(uuid, "output")
        XCTAssertNil(NativeRichValue.decode(token("a\u{FFFC}", attachments: ["{0, 1}": value]), context: context))
        XCTAssertNil(NativeRichValue.decode(token("\u{FFFC}", attachments: ["{0, 2}": value]), context: context))
        XCTAssertNil(NativeRichValue.decode(token("\u{FFFC}", attachments: ["{0, 1}": value, "{00, 1}": value]), context: context))
        XCTAssertNil(NativeRichValue.decode(token("\u{FFFC}", attachments: ["{9223372036854775807, 1}": value]), context: context))
        XCTAssertNil(NativeRichValue.decode(["Type": "ActionOutput", "OutputUUID": uuid, "UserData": "keep"], context: context))
        XCTAssertNil(NativeRichValue.decode(["WFSerializationType": "Unknown", "Value": "keep"], context: context))
        XCTAssertNil(NativeRichValue.decode(["WFSerializationType": "WFTextTokenAttachment", "Value": value, "UserData": "keep"], context: context))
        XCTAssertNil(NativeRichValue.decode(["WFSerializationType": "WFTextTokenString", "Value": ["string": "\u{FFFC}", "attachmentsByRange": ["{0, 1}": value], "UserData": "keep"]], context: context))
        XCTAssertNil(NativeRichValue.decode(["Type": "Variable", "Variable": ["WFSerializationType": "WFTextTokenAttachment", "Value": value], "UserData": "keep"], context: context))
        XCTAssertNil(NativeRichValue.decode(["Type": "Variable", "Variable": ["WFSerializationType": "WFTextTokenAttachment", "Value": value, "UserData": "keep"]], context: context))
        for key in ["OutputUUID", "OutputName", "VariableName", "Variable", "PropertyName", "Prompt", "UUID"] {
            var malformed = value
            malformed[key] = ["opaque": "keep"]
            XCTAssertNil(NativeRichValue.decode(malformed, context: context), "Wrong-typed optional field: \(key)")
        }
        let unsupportedModifiers: [[String: Any]] = [
            ["Type": "WFDictionaryValueVariableAggrandizement", "DictionaryKey": "age", "UserData": "keep"],
            ["Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem", "UserData": "keep"],
            ["Type": "WFPropertyVariableAggrandizement", "PropertyName": "Name", "UserData": "keep"],
            ["Type": "UnknownModifier", "Payload": ["opaque": "keep"]],
            ["Type": "WFDictionaryValueVariableAggrandizement", "DictionaryKey": 17],
            ["Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": 17],
            ["Type": "WFPropertyVariableAggrandizement", "PropertyName": 17],
        ]
        for modifier in unsupportedModifiers {
            var malformed = value
            malformed["Aggrandizements"] = [modifier]
            XCTAssertNil(NativeRichValue.decode(malformed, context: context))
        }
        var property = value
        property["Aggrandizements"] = [["Type": "WFPropertyVariableAggrandizement", "PropertyName": "Name"]]
        if case .reference(let reference)? = NativeRichValue.decode(property, context: context)?.segments.first {
            XCTAssertEqual(reference.modifiers, ["Name"])
        } else {
            XCTFail("A complete supported property modifier must remain a rich reference")
        }
    }

    @MainActor
    func testRealCompilerDictionaryReferenceDecodesWithoutChangingPlist() async throws {
        let compiled = try await CherriCompiler.compile(source: "let settings = {\"age\": 25}\nshow(settings[\"age\"])\n",
                                                        name: "NativeRichReference", mode: "v2")
        let original = compiled.plist
        let actions = try NativeShortcutAction.decode(compiled.plist)
        let context = NativeRichValue.Context(actions: actions)
        let show = try XCTUnwrap(actions.first { $0.identifier == "is.workflow.actions.showresult" })
        let refs = show.parameters.values.compactMap { NativeRichValue.decode($0, context: context) }
            .flatMap(\.segments).compactMap { segment -> NativeRichReference? in
                if case .reference(let ref) = segment { return ref }
                return nil
            }
        let ref = try XCTUnwrap(refs.first { $0.label == "settings" && $0.modifiers.contains("age") })
        let producer = try XCTUnwrap(actions.first { $0.identifier == "is.workflow.actions.dictionary" })
        XCTAssertEqual(ref.producerIndex, producer.id)
        XCTAssertEqual(compiled.plist, original)
    }
}
