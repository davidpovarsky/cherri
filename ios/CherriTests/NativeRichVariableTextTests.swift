import Foundation
import XCTest
@testable import Cherri

final class NativeRichVariableTextTests: XCTestCase {
    private func bundle(_ language: String) throws -> Bundle {
        try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: language, ofType: "lproj"))))
    }

    func testActualBundleResourcesTranslateChromeAndPreserveEnglishLabels() throws {
        let english = try bundle("en"), hebrew = try bundle("he")
        let labels = [
            "Show Producing Action": "הצגת הפעולה שיצרה את הערך",
            "Edit Source Expression": "עריכת ביטוי המקור",
            "Type": "סוג", "Reference Details": "פרטי ההפניה",
            "Properties": "מאפיינים", "Variable": "משתנה", "Done": "סיום",
        ]
        for (key, translation) in labels {
            XCTAssertEqual(NativeRichVariableText.text(key, bundle: english), key)
            XCTAssertEqual(NativeRichVariableText.text(key, bundle: hebrew), translation)
        }
        for key in ["Shows details, properties, and available actions for this variable.",
                    "Moves to the action that produced this value.",
                    "Opens the corresponding source expression for editing.",
                    "The exact identifier stored in this reference."] {
            XCTAssertEqual(NativeRichVariableText.text(key, bundle: english), key)
            let translated = NativeRichVariableText.text(key, bundle: hebrew)
            XCTAssertFalse(translated.isEmpty)
            XCTAssertNotEqual(translated, key)
        }
    }

    func testReferenceTypeNamesAreNeverTranslatedNormalizedOrFormatted() throws {
        let hebrew = try bundle("he")
        for type in ["Variable", "Type", "ActionOutput", "שלום %@ %ld", "e\u{301}", "é", "🦋"] {
            let actual = NativeRichVariableText.typeValue(type, bundle: hebrew)
            XCTAssertEqual(Array(actual.utf8), Array(("סוג: " + type).utf8))
        }
    }
}
