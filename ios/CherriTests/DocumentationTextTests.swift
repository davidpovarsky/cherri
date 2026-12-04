import Foundation
import XCTest
@testable import Cherri

final class DocumentationTextTests: XCTestCase {
    private func bundle(_ language: String) throws -> Bundle {
        try XCTUnwrap(Bundle(path: try XCTUnwrap(Bundle.main.path(forResource: language, ofType: "lproj"))))
    }

    func testActualResourcesPreserveEnglishAndTranslateHebrewChrome() throws {
        let english = try bundle("en"), hebrew = try bundle("he")
        let labels = [
            "Documentation": "תיעוד",
            "Include migration reference": "הצגת תיעוד מעבר",
            "Search current documentation": "חיפוש בתיעוד העדכני",
            "Documentation Unavailable": "התיעוד אינו זמין",
            "Loading documentation…": "טעינת התיעוד…",
            "Done": "סיום",
            "Migration reference": "תיעוד מעבר",
            "Legacy example · Migration only": "דוגמה מהגרסה הישנה · למעבר בלבד",
            "Includes historical examples in search results.": "כולל דוגמאות מגרסאות קודמות בתוצאות החיפוש.",
            "Opens this documentation section.": "פותח את סעיף התיעוד הזה.",
            "Closes documentation and returns to the editor.": "סוגר את התיעוד וחוזר לעורך.",
        ]
        for (key, translation) in labels {
            XCTAssertEqual(DocumentationText.text(key, bundle: english), key)
            XCTAssertEqual(DocumentationText.text(key, bundle: hebrew), translation)
        }
    }

    func testOfflineVersionRemainsExactInBothLanguages() throws {
        let english = try bundle("en"), hebrew = try bundle("he")
        for version in ["2.0", "שלום %@ %ld", "e\u{301}", "é", "🦋", "2.0{version}"] {
            XCTAssertEqual(Array(DocumentationText.offlineSummary(version: version, bundle: english).utf8),
                           Array(("Cherri " + version + " documentation · Available offline").utf8))
            XCTAssertEqual(Array(DocumentationText.offlineSummary(version: version, bundle: hebrew).utf8),
                           Array(("תיעוד Cherri " + version + " · זמין ללא חיבור לרשת").utf8))
        }
    }

    func testOnlyKnownDocumentationErrorsAreLocalized() throws {
        let english = try bundle("en"), hebrew = try bundle("he")
        XCTAssertEqual(DocumentationText.errorDescription(DocumentationError.unavailable, bundle: english),
                       "The bundled documentation is unavailable.")
        XCTAssertEqual(DocumentationText.errorDescription(DocumentationError.invalid, bundle: english),
                       "The bundled documentation could not be verified.")
        XCTAssertEqual(DocumentationText.errorDescription(DocumentationError.unavailable, bundle: hebrew),
                       "התיעוד הכלול באפליקציה אינו זמין.")
        XCTAssertEqual(DocumentationText.errorDescription(DocumentationError.invalid, bundle: hebrew),
                       "לא ניתן היה לאמת את התיעוד הכלול באפליקציה.")

        for message in ["Documentation", "שלום %@ %ld", "e\u{301}", "é", "🦋"] {
            let error = NSError(domain: "DocumentationTextTests", code: 1,
                                userInfo: [NSLocalizedDescriptionKey: message])
            XCTAssertEqual(Array(DocumentationText.errorDescription(error, bundle: hebrew).utf8),
                           Array(message.utf8))
        }
    }

    func testMissingTableFallsBackToReadableEnglish() {
        let foundation = Bundle(for: NSObject.self)
        XCTAssertEqual(DocumentationText.text("Done", bundle: foundation), "Done")
        XCTAssertEqual(DocumentationText.offlineSummary(version: "2.0", bundle: foundation),
                       "Cherri 2.0 documentation · Available offline")
        XCTAssertEqual(DocumentationText.errorDescription(DocumentationError.invalid, bundle: foundation),
                       "The bundled documentation could not be verified.")
    }
}
