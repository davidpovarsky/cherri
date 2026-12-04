import Foundation
import XCTest
@testable import Cherri

/// The eight original standalone Foundation checks run against the actual
/// app-bundled production helper and resources in the ordinary Cherri scheme.
final class NativeSourceParameterTextTests: XCTestCase {
    func testPackagedEnglishAndHebrewTextPreservesAuthoredUTF8() throws {
        let english = try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: "en", ofType: "lproj"))))
        let hebrew = try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: "he", ofType: "lproj"))))
        XCTAssertEqual(NativeSourceParameterText.text("Done", bundle: english), "Done", "original English button")
        XCTAssertEqual(NativeSourceParameterText.text("Done", bundle: hebrew), "סיום", "actual Hebrew table")
        XCTAssertEqual(NativeSourceParameterText.text("Source Expression", bundle: hebrew), "ביטוי בקוד המקור", "Hebrew expression title")
        let location = NativeSourceParameterText.location(context: "let %ld שלום", line: 87, bundle: hebrew)
        XCTAssertTrue(location == "let %ld שלום · שורה 87"
                      || location == "\u{2068}let %ld שלום\u{2069} · שורה 87",
                      "format preserves literal argument with only optional system bidi isolation")
        XCTAssertEqual(NativeSourceParameterText.field(title: "Value", value: "[\"first\", \"second\"]"),
                       "Value: [\"first\", \"second\"]", "existing native UI selector remains exact")
        let composed = "café שלום 🌍 %2$@"
        let decomposed = "cafe\u{301} שלום 🌍 %2$@"
        XCTAssertFalse(composed.utf8.elementsEqual(decomposed.utf8), "Unicode control has distinct source bytes")
        XCTAssertTrue(NativeSourceParameterText.field(title: "ערך", value: decomposed).utf8
                      .elementsEqual(("ערך: " + decomposed).utf8), "formatted Unicode value stays byte exact")
        XCTAssertEqual(NativeSourceParameterText.text("Untranslated fallback", bundle: hebrew), "Untranslated fallback",
                       "unavailable interface key has readable fallback")
    }
}
