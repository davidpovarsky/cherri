import Foundation
import XCTest
#if !ACTION_PALETTE_STANDALONE
@testable import Cherri
#endif

final class ActionPaletteLocalizationTests: XCTestCase {
    private func resources() throws -> URL {
        #if ACTION_PALETTE_STANDALONE
        return URL(fileURLWithPath: #filePath).deletingLastPathComponent().deletingLastPathComponent()
            .appendingPathComponent("CherriApp/Resources")
        #else
        return try XCTUnwrap(Bundle.main.resourceURL)
        #endif
    }

    private func bundle(_ language: String) throws -> Bundle {
        try XCTUnwrap(Bundle(url: resources().appendingPathComponent(language + ".lproj")))
    }

    private func strings(_ language: String) throws -> [String: String] {
        let data = try Data(contentsOf: resources().appendingPathComponent(language + ".lproj/ActionPalette.strings"))
        return try XCTUnwrap(PropertyListSerialization.propertyList(from: data, format: nil) as? [String: String])
    }

    func testHebrewAndEnglishHaveTheSameCompleteKeys() throws {
        let english = try strings("en")
        let hebrew = try strings("he")
        XCTAssertFalse(english.isEmpty)
        XCTAssertEqual(Set(english.keys), Set(hebrew.keys))
        for key in english.keys {
            XCTAssertEqual(english[key], key, "English selectors and fallback chrome stay unchanged")
            XCTAssertFalse(try XCTUnwrap(hebrew[key]).isEmpty)
            XCTAssertEqual(ActionPaletteText.value(key, bundle: try bundle("he")), hebrew[key])
        }
    }

    func testCountsUseTrustedFormatsAndExactCatalogCounts() throws {
        let english = try bundle("en")
        let hebrew = try bundle("he")
        XCTAssertEqual(ActionPaletteText.compilerCount(matching: 2, total: 505, bundle: english), "Compiler catalog: 2 of 505 actions")
        XCTAssertEqual(ActionPaletteText.providerCount(matching: 0, total: 227, bundle: english), "Provider catalog: 0 of 227 actions")
        // Foundation may add directional isolates while formatting a Hebrew string.
        let hebrewCount = ActionPaletteText.compilerCount(matching: 2, total: 505, bundle: hebrew)
        XCTAssertTrue(hebrewCount.contains("קטלוג המהדר"))
        XCTAssertTrue(hebrewCount.contains("2"))
        XCTAssertTrue(hebrewCount.contains("505"))
        XCTAssertFalse(hebrewCount.contains("%"))
    }

    func testMetadataIsNotInterpretedAsAFormatOrLocalized() throws {
        let metadata = "show(\"שלום %@ %ld 📚\")"
        let text = ActionPaletteText.value(metadata, bundle: try bundle("he"))
        XCTAssertEqual(Array(text.utf8), Array(metadata.utf8))
        XCTAssertEqual(ActionPaletteText.value("Done", bundle: try bundle("en")), "Done")
        XCTAssertEqual(ActionPaletteText.value("Done", bundle: try bundle("he")), "סיום")
    }
}
