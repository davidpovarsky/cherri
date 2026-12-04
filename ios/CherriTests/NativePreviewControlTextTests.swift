import Foundation
import XCTest
@testable import Cherri

/// Original thirteen Foundation controls against the real app resources.
final class NativePreviewControlTextTests: XCTestCase {
    func testPackagedPreviewControlTextPreservesInterfaceAndAuthoredUTF8() throws {
        let english = try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: "en", ofType: "lproj"))))
        let hebrew = try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: "he", ofType: "lproj"))))
        func table(_ bundle: Bundle) throws -> [String: String] {
            let url = try XCTUnwrap(bundle.url(forResource: "PreviewControls", withExtension: "strings"))
            return try XCTUnwrap(try PropertyListSerialization.propertyList(from: Data(contentsOf: url),
                                                                           options: [], format: nil) as? [String: String])
        }
        let en = try table(english)
        let he = try table(hebrew)
        XCTAssertTrue(en.count == 39 && Set(en.keys) == Set(he.keys), "both native resource tables have all 39 interface keys")
        XCTAssertTrue(en.allSatisfy { $0.key.utf8.elementsEqual($0.value.utf8) }, "all original English labels remain byte exact")
        XCTAssertTrue(NativePreviewControlText.text("Workflow Settings", bundle: hebrew) == "הגדרות הקיצור", "actual Hebrew workflow title")
        XCTAssertTrue(NativePreviewControlText.text("Show in Share Sheet", bundle: hebrew) == "הצגה בגיליון השיתוף", "actual Hebrew workflow option")
        XCTAssertTrue(NativePreviewControlText.text("Move Down", bundle: english) == "Move Down", "existing structure UI selector remains exact")
        XCTAssertTrue(NativePreviewControlText.text("Move Down", bundle: hebrew) == "הזזה למטה", "actual Hebrew action menu")
        XCTAssertTrue(NativePreviewControlText.count("Dictionary · %ld entries", 0, bundle: english) == "Dictionary · 0 entries", "empty dictionary English count is unchanged")
        XCTAssertTrue(NativePreviewControlText.count("List · %ld items", 1234, bundle: english) == "List · 1234 items", "large English list count preserves original formatting")
        XCTAssertTrue(NativePreviewControlText.count("Data · %ld bytes", 4096, bundle: hebrew) == "נתונים · 4096 בתים", "Hebrew byte count")
        XCTAssertTrue(NativePreviewControlText.count("+%ld items", 7, bundle: hebrew) == "+7 פריטים", "Hebrew remaining-items count")
        XCTAssertTrue(NativePreviewControlText.edit(label: "settings", bundle: english) == "Edit settings", "existing collection accessibility label remains exact")
        let authored = "cafe\u{301} שלום 🌍 %2$@"
        XCTAssertTrue(NativePreviewControlText.edit(label: authored, bundle: hebrew).utf8.elementsEqual(("עריכת " + authored).utf8), "authored decomposed Unicode and percent tokens stay byte exact")
        XCTAssertTrue(NativePreviewControlText.text("Untranslated interface", bundle: hebrew) == "Untranslated interface", "missing interface key has readable fallback")
    }
}
