import Foundation
import XCTest
#if !ACTION_PALETTE_STANDALONE
@testable import Cherri
#endif

final class ActionPaletteSearchTests: XCTestCase {
    private typealias Entry = ActionPaletteSearch.Entry

    func testSearchesShortcutIdentifierAndPreservesAliases() {
        let rows = [Entry(name: "show", identifier: "is.workflow.actions.showresult"),
                    Entry(name: "anotherName", identifier: "is.workflow.actions.showresult"),
                    Entry(name: "other", identifier: "is.workflow.actions.text")]
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: "IS.WORKFLOW.ACTIONS.SHOWRESULT"), [0, 1])
        XCTAssertNil(ActionPaletteSearch.uniqueMatchIndex(in: rows, query: "is.workflow.actions.showresult"))
    }

    func testExactNameIdentifierTitleThenPrefixesRankStably() {
        let rows = [Entry(name: "a", description: "use show"),
                    Entry(name: "showMenu"), Entry(name: "b", title: "show"),
                    Entry(name: "c", identifier: "show"), Entry(name: "show"),
                    Entry(name: "showResult"), Entry(name: "d", description: "show something")]
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: " show "), [4, 3, 2, 1, 5, 0, 6])
        XCTAssertNil(ActionPaletteSearch.uniqueMatchIndex(in: rows, query: "show"))
    }

    func testEveryTokenMustMatchAcrossOriginalMetadataFields() {
        let rows = [Entry(name: "show", description: "Display input", category: "basic", subcategory: "Output"),
                    Entry(name: "other", description: "Display another input", category: "web")]
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: " output\nDISPLAY\tbasic "), [0])
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: "display missing"), [])
    }

    func testAppIntentKeywordsAndProviderIdentifierAreSearchable() {
        let rows = [Entry(name: "native", keywords: ["Notes", "CreateQuickNoteIntent"]),
                    Entry(name: "appActionsColor", identifier: "com.sindresorhus.Actions.ColorIntent",
                          keywords: ["ColorIntent"])]
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: "notes quicknote"), [0])
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: "com.sindresorhus.actions.colorintent"), [1])
    }

    func testUnicodeSearchPreservesMetadataBytes() {
        let rows = [Entry(name: "cafe", title: "Café 📚", description: "שָׁלוֹם"),
                    Entry(name: "text", title: "Plain")]
        let original = rows
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: "ＣＡＦＥ"), [0])
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: "שלום 📚"), [0])
        XCTAssertEqual(rows, original)
        XCTAssertEqual(Array(rows[0].description!.utf8), Array("שָׁלוֹם".utf8))
    }

    func testEmptyQueryReturnsEveryOriginalRowInOrder() {
        let rows = [Entry(name: "nothing"), Entry(name: "macOnlyAction"), Entry(name: "syntax"), Entry(name: "")]
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: " \n\t"), [0, 1, 2, 3])
        XCTAssertNil(ActionPaletteSearch.uniqueMatchIndex(in: [rows[0]], query: ""))
        XCTAssertNil(ActionPaletteSearch.uniqueMatchIndex(in: [rows[0]], query: "\u{0301}"))
        XCTAssertNil(ActionPaletteSearch.uniqueMatchIndex(in: [rows[0]], query: "\u{05B0}"))
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: [], query: "show"), [])
    }

    func testHebrewPointingSearchKeepsLettersPunctuationAndOriginalCategories() {
        let rows = [Entry(name: "pointed", title: "שָׁלוֹם", category: "\u{05B0}"),
                    Entry(name: "punctuated", title: "של־ום"),
                    Entry(name: "different", title: "שלומם")]
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: "שלום"), [0])
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: "שָׁלוֹם"), [0])
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: "של־ום"), [1])
        XCTAssertEqual(ActionPaletteSearch.groups(in: rows).first?.category, "\u{05B0}")
    }

    func testGroupingUsesOnlyExactCategoryAndDoesNotLoseRows() {
        let rows = [Entry(name: "a", category: "text"), Entry(name: "b"),
                    Entry(name: "c", category: "text"), Entry(name: "d", category: "Text"),
                    Entry(name: "e", category: "  "), Entry(name: "f", subcategory: "Output")]
        let groups = ActionPaletteSearch.groups(in: rows)
        XCTAssertEqual(groups.map(\.category), ["text", nil, "Text"])
        XCTAssertEqual(groups.map(\.indices), [[0, 2], [1, 4, 5], [3]])
        XCTAssertEqual(groups.flatMap(\.indices).sorted(), Array(rows.indices))
    }

    func testReturnRequiresUniqueMatchAcrossCompilerAndProvider() {
        let compiler = [Entry(name: "show", title: "Show Result")]
        let provider = [Entry(name: "", title: "Unproved result action", keywords: ["ResultIntent"])]
        XCTAssertNil(ActionPaletteSearch.uniqueMatchIndex(in: compiler + provider, query: "result"))
        XCTAssertEqual(ActionPaletteSearch.uniqueMatchIndex(in: compiler + provider, query: "show"), 0)
        // A discovery-only row is not silently dropped to make another row unique.
        // Selection availability is checked by the view's original provider guard.
        XCTAssertEqual(ActionPaletteSearch.uniqueMatchIndex(in: compiler + provider, query: "ResultIntent"), 1)
        XCTAssertNil(ActionPaletteSearch.uniqueMatchIndex(in: compiler + provider, query: "absent"))
    }

    func testRealCompilerCatalogPreservesAllRowsAndSearchesEachIdentifier() async throws {
        #if ACTION_PALETTE_STANDALONE
        let path = try XCTUnwrap(ProcessInfo.processInfo.environment["CHERRI_ACTION_PALETTE_CATALOG"],
                                 "Supply the retained --actions-json output for the bounded real-catalog check")
        let data = try Data(contentsOf: URL(fileURLWithPath: path))
        let envelope = try XCTUnwrap(JSONSerialization.jsonObject(with: data) as? [String: Any])
        XCTAssertEqual(envelope["ok"] as? Bool, true)
        let raw = try XCTUnwrap(envelope["actions"] as? [[String: Any]])
        XCTAssertEqual(envelope["count"] as? Int, raw.count)
        let rows = try raw.map { row -> Entry in
            let name = try XCTUnwrap(row["name"] as? String)
            let intent = row["appIntent"] as? [String: Any]
            return Entry(name: name, identifier: row["shortcutIdentifier"] as? String,
                         title: row["title"] as? String, description: row["description"] as? String,
                         category: row["category"] as? String, subcategory: row["subcategory"] as? String,
                         keywords: [intent?["name"] as? String, intent?["appIntentIdentifier"] as? String].compactMap { $0 })
        }
        #else
        let catalog = try await CherriCompiler.actionCatalog()
        let rows = catalog.map { action in
            Entry(name: action.name, identifier: action.shortcutIdentifier,
                  title: action.title, description: action.description,
                  category: action.category, subcategory: action.subcategory,
                  keywords: [action.appIntent?.name, action.appIntent?.appIntentIdentifier].compactMap { $0 })
        }
        #endif
        XCTAssertFalse(rows.isEmpty)
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: ""), Array(rows.indices))
        XCTAssertEqual(ActionPaletteSearch.groups(in: rows).flatMap(\.indices).sorted(), Array(rows.indices))
        for (index, row) in rows.enumerated() {
            if let identifier = row.identifier, !identifier.isEmpty {
                let matches = ActionPaletteSearch.matchingIndices(in: rows, query: identifier)
                XCTAssertTrue(matches.contains(index), "Lost \(row.name) for \(identifier)")
                let aliases = rows.indices.filter { rows[$0].identifier == identifier }
                XCTAssertTrue(Set(aliases).isSubset(of: Set(matches)), "Lost aliases for \(identifier)")
            }
        }
        let show = try XCTUnwrap(rows.firstIndex { $0.name == "show" })
        XCTAssertEqual(ActionPaletteSearch.matchingIndices(in: rows, query: "show").first, show)
        print("[ACTION_PALETTE_CATALOG] rows=\(rows.count) identifiers=\(rows.compactMap(\.identifier).count) all original indices preserved")
    }
}
