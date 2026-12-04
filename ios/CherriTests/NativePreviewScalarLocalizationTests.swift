import CoreFoundation
import XCTest
@testable import Cherri

final class NativePreviewScalarLocalizationTests: XCTestCase {
    private func languageBundle(_ language: String) throws -> Bundle {
        let path = try XCTUnwrap(Bundle.main.path(forResource: language, ofType: "lproj"))
        let bundle = try XCTUnwrap(Bundle(path: path))
        _ = try XCTUnwrap(bundle.path(forResource: "PreviewValues", ofType: "strings"))
        return bundle
    }

    func testActualLanguageBundlesTranslateOnlyBooleanPresentation() throws {
        for (language, enabled, disabled) in [("en", "On", "Off"), ("he", "מופעל", "כבוי")] {
            let bundle = try languageBundle(language)
            XCTAssertTrue(NativePreviewScalar.text(.bool(true), bundle: bundle).utf8.elementsEqual(enabled.utf8))
            XCTAssertTrue(NativePreviewScalar.text(.bool(false), bundle: bundle).utf8.elementsEqual(disabled.utf8))
            XCTAssertNotEqual(enabled, disabled)
        }
    }

    func testMissingPresentationTablePreservesOriginalEnglishFallback() throws {
        let bundle = Bundle(for: XCTestCase.self)
        XCTAssertNil(bundle.path(forResource: "PreviewValues", ofType: "strings"))
        XCTAssertEqual(NativePreviewScalar.text(.bool(true), bundle: bundle), "On")
        XCTAssertEqual(NativePreviewScalar.text(.bool(false), bundle: bundle), "Off")
    }

    func testAuthoredStringsAndNumericDraftsRemainByteExact() throws {
        let strings = ["On", "Off", "מופעל", "כבוי", "\u{00E9}", "e\u{0301}",
                       "עברית 🧑🏽‍💻", "%@ %ld", "", "line\nnext", "\u{2067}RTL\u{2069}"]
        for language in ["en", "he"] {
            let bundle = try languageBundle(language)
            for value in strings {
                let text = NativePreviewScalar.text(.string(value), bundle: bundle)
                XCTAssertTrue(text.utf8.elementsEqual(value.utf8), "Authored text is data, including localization keys")
                XCTAssertEqual(NativePreviewScalar.parse(text, as: .string(value)), .string(value))
            }
            for value in [Int.min, -1, 0, 1, 1000, Int.max] {
                let text = NativePreviewScalar.text(.integer(value), bundle: bundle)
                XCTAssertEqual(text, String(value))
                XCTAssertEqual(NativePreviewScalar.parse(text, as: .integer(value)), .integer(value))
            }
            for value in [-1234.5, -0.0, 0.0, 1.0, 1000.25] as [Double] {
                let text = NativePreviewScalar.text(.real(value), bundle: bundle)
                XCTAssertEqual(text, String(value))
                let parsed = try XCTUnwrap(NativePreviewScalar.parse(text, as: .real(value)))
                guard case .real(let exact) = parsed else { return XCTFail("A real draft must remain real") }
                XCTAssertEqual(exact.bitPattern, value.bitPattern)
            }
        }
    }

    func testOriginalPlistBooleansRemainTypedBesideZeroAndOne() throws {
        let original: [String: Any] = ["nested": ["values": [true, false, 0, 1, "On", "Off", 1.25] as [Any]]]
        let source = try PropertyListSerialization.data(fromPropertyList: original, format: .xml, options: 0)
        let object = try XCTUnwrap(PropertyListSerialization.propertyList(from: source, options: [], format: nil) as? [String: Any])
        let nested = try XCTUnwrap(object["nested"] as? [String: Any])
        let values = try XCTUnwrap(nested["values"] as? [Any])
        let expected: [ShortcutPreviewValue] = [.bool(true), .bool(false), .integer(0), .integer(1), .string("On"), .string("Off"), .real(1.25)]
        XCTAssertEqual(values.count, expected.count)
        for (value, expectedValue) in zip(values, expected) {
            let decoded = try XCTUnwrap(NativePreviewScalar.decode(value))
            XCTAssertEqual(decoded, expectedValue)
            for language in ["en", "he"] {
                _ = NativePreviewScalar.text(decoded, bundle: try languageBundle(language))
                XCTAssertEqual(NativePreviewScalar.decode(decoded.propertyListValue), expectedValue)
            }
        }
        for index in [0, 1] {
            let boolean = try XCTUnwrap(expected[index].propertyListValue as? NSNumber)
            XCTAssertEqual(CFGetTypeID(boolean), CFBooleanGetTypeID())
            XCTAssertEqual(boolean.boolValue, index == 0)
        }
        for index in [2, 3] {
            let integer = try XCTUnwrap(expected[index].propertyListValue as? NSNumber)
            XCTAssertNotEqual(CFGetTypeID(integer), CFBooleanGetTypeID())
            XCTAssertEqual(integer.intValue, index - 2)
        }
    }

    func testBooleanLabelsNeverBecomeEditableSourceValues() throws {
        for language in ["en", "he"] {
            let bundle = try languageBundle(language)
            for enabled in [false, true] {
                let value = ShortcutPreviewValue.bool(enabled)
                let label = NativePreviewScalar.text(value, bundle: bundle)
                XCTAssertNil(NativePreviewScalar.parse(label, as: value))
                XCTAssertNil(NativePreviewScalar.parse(enabled ? "true" : "false", as: value))
                XCTAssertFalse(NativePreviewScalar.isChange(value, from: value))
                XCTAssertTrue(NativePreviewScalar.isChange(.bool(!enabled), from: value))
                XCTAssertEqual(value.propertyListValue as? Bool, enabled)
            }
        }
    }
}
