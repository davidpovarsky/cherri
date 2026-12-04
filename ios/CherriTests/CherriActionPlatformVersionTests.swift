import Foundation
import XCTest
@testable import Cherri

final class CherriActionPlatformVersionTests: XCTestCase {
    func testOriginalCatalogNotesRowsPreservePlatformFactsAndExistingMetadata() throws {
        let folder = try decode(CatalogPayload.notesFolderView)
        let emphasis = try decode(CatalogPayload.notesEmphasis)

        for (action, ios, macOS, visionOS) in [
            (folder, "16.0", "13.0", "1.0"),
            (emphasis, "18.0", "15.0", "2.0")
        ] {
            let platforms = try XCTUnwrap(action.platformVersions)
            XCTAssertEqual(Set(platforms.keys), Set(["ios", "macos", "visionos"]))
            XCTAssertEqual(platforms["ios"]?.minVersion, ios)
            XCTAssertEqual(platforms["macos"]?.minVersion, macOS)
            XCTAssertEqual(platforms["visionos"]?.minVersion, visionOS)
            XCTAssertTrue(platforms.values.allSatisfy { $0.maxVersion == nil })
            XCTAssertNil(action.maxVersion)
            XCTAssertEqual(action.appIntent?.bundleIdentifier, "com.apple.Notes")
            XCTAssertEqual(action.emittedKeys, ["UUID"])
        }
        XCTAssertEqual(folder.name, "changeNotesFolderView")
        XCTAssertEqual(folder.shortcutIdentifier, "com.apple.Notes.ChangeFolderSettingLinkAction")
        XCTAssertEqual(folder.title, "Change Notes Folder View")
        XCTAssertEqual(folder.minVersion, 16)
        XCTAssertEqual(folder.parameters?.map(\.name), ["changeOperation", "setting"])
        XCTAssertEqual(folder.parameters?.first?.enumValues, ["disable", "enable", "toggle"])
        XCTAssertEqual(folder.insertionSnippet, "changeNotesFolderView(<#changeOperation#>, <#setting#>)")
        XCTAssertEqual(emphasis.name, "emphasizeNotesSelection")
        XCTAssertEqual(emphasis.minVersion, 18)
        XCTAssertEqual(emphasis.parameters?.first?.key, "emphasisColor")
        XCTAssertEqual(emphasis.insertionSnippet, "emphasizeNotesSelection(<#color#>)")
    }

    func testOriginalCatalogRowWithoutFacetsDoesNotAcquirePlatformBounds() throws {
        let action = try decode(CatalogPayload.notesSetting)

        XCTAssertEqual(action.name, "changeNotesSetting")
        XCTAssertEqual(action.shortcutIdentifier, "com.apple.Notes.ChangeSettingLinkAction")
        XCTAssertNil(action.platformVersions)
        XCTAssertNil(action.minVersion)
        XCTAssertNil(action.maxVersion)
        XCTAssertEqual(action.parameters?.map(\.name), ["changeOperation", "setting"])
        XCTAssertEqual(action.appIntent?.appIntentIdentifier, "ChangeSettingLinkAction")
        XCTAssertEqual(action.insertionSnippet, "changeNotesSetting(<#changeOperation#>, <#setting#>)")
    }

    func testMissingNullAndEmptyPlatformMapsRemainDistinct() throws {
        let missing = try decode(#"{"name":"missing"}"#)
        let null = try decode(#"{"name":"null","platformVersions":null}"#)
        let empty = try decode(#"{"name":"empty","platformVersions":{}}"#)

        XCTAssertNil(missing.platformVersions)
        XCTAssertNil(null.platformVersions)
        XCTAssertEqual(try XCTUnwrap(empty.platformVersions).count, 0)
    }

    func testPerPlatformBoundsPreserveExactStringsAndLegacyNumericBounds() throws {
        // Authored decoding controls; these version strings are not availability claims.
        let action = try decode(#"""
        {"name":"bounds","minVersion":16.4,"maxVersion":27.1,
         "platformVersions":{
           "ios":{"minVersion":"017.04.001","maxVersion":"27.10.003"},
           "macos":{"maxVersion":"015.10.000"},
           "visionos":{"minVersion":"2.0"},
           "future-platform":{"minVersion":"12345678901234567890.001"}}}
        """#)
        let platforms = try XCTUnwrap(action.platformVersions)

        XCTAssertEqual(Set(platforms.keys), Set(["ios", "macos", "visionos", "future-platform"]))
        XCTAssertEqual(Array(try XCTUnwrap(platforms["ios"]?.minVersion).utf8), Array("017.04.001".utf8))
        XCTAssertEqual(platforms["ios"]?.maxVersion, "27.10.003")
        XCTAssertNil(platforms["macos"]?.minVersion)
        XCTAssertEqual(platforms["macos"]?.maxVersion, "015.10.000")
        XCTAssertEqual(platforms["visionos"]?.minVersion, "2.0")
        XCTAssertNil(platforms["visionos"]?.maxVersion)
        XCTAssertEqual(platforms["future-platform"]?.minVersion, "12345678901234567890.001")
        XCTAssertEqual(action.minVersion, 16.4)
        XCTAssertEqual(action.maxVersion, 27.1)
    }

    func testMissingFacetAndBoundsDoNotInheritOtherVersionFields() throws {
        let action = try decode(#"""
        {"name":"unknown","minVersion":17,"maxVersion":27,
         "platformVersions":{"ios":{},"visionos":{"minVersion":null,"maxVersion":"2.5.0"}}}
        """#)
        let platforms = try XCTUnwrap(action.platformVersions)

        XCTAssertEqual(Set(platforms.keys), Set(["ios", "visionos"]))
        XCTAssertNil(platforms["macos"])
        let ios = try XCTUnwrap(platforms["ios"])
        XCTAssertNil(ios.minVersion)
        XCTAssertNil(ios.maxVersion)
        let visionOS = try XCTUnwrap(platforms["visionos"])
        XCTAssertNil(visionOS.minVersion)
        XCTAssertEqual(visionOS.maxVersion, "2.5.0")
        XCTAssertEqual(action.minVersion, 17)
        XCTAssertEqual(action.maxVersion, 27)
    }

    func testNonStringPlatformBoundsAreRejectedWithoutNumericCoercion() throws {
        let invalidValues: [Any] = [17, 17.4, true, ["17.4"], ["value": "17.4"]]
        for bound in ["minVersion", "maxVersion"] {
            for invalid in invalidValues {
                let payload: [String: Any] = [
                    "name": "invalid",
                    "platformVersions": ["ios": [bound: invalid]]
                ]
                let data = try JSONSerialization.data(withJSONObject: payload)
                XCTAssertThrowsError(try JSONDecoder().decode(CherriActionInfo.self, from: data)) { error in
                    guard case DecodingError.typeMismatch(_, let context) = error else {
                        return XCTFail("Expected a string type mismatch for \(bound), got \(error)")
                    }
                    XCTAssertEqual(context.codingPath.map(\.stringValue), ["platformVersions", "ios", bound])
                }
            }
        }
    }

    func testOriginalMemberwiseInitializerDoesNotRequirePlatformVersions() {
        let action = CherriActionInfo(
            name: "legacyInitializer",
            shortcutIdentifier: nil,
            title: nil,
            description: nil,
            category: nil,
            subcategory: nil,
            parameters: nil,
            outputType: nil,
            macOnly: nil,
            nonMacOnly: nil,
            minVersion: 17.4,
            maxVersion: 27.1,
            compilerConstruct: nil,
            appIntent: nil,
            emittedKeys: nil,
            catalogInsertionSnippet: nil
        )

        XCTAssertNil(action.platformVersions)
        XCTAssertEqual(action.minVersion, 17.4)
        XCTAssertEqual(action.maxVersion, 27.1)
        XCTAssertEqual(action.id, "legacyInitializer")
        XCTAssertEqual(action.signature, "legacyInitializer()")
        XCTAssertEqual(action.insertionSnippet, "legacyInitializer()")
    }

    func testPlatformBoundsParticipateInValueEqualityAndRemainIndependent() throws {
        let original = try decode(#"{"name":"value","platformVersions":{"ios":{"minVersion":"17.0"}}}"#)
        let equal = try decode(#"{"platformVersions":{"ios":{"minVersion":"17.0"}},"name":"value"}"#)
        var changed = original
        changed.platformVersions?["ios"] = CherriActionPlatformVersionBounds(minVersion: "17.1", maxVersion: nil)

        XCTAssertEqual(original, equal)
        XCTAssertNotEqual(original, changed)
        XCTAssertEqual(Set([original, equal, changed]).count, 2)
        XCTAssertEqual(original.platformVersions?["ios"]?.minVersion, "17.0")
        XCTAssertEqual(changed.platformVersions?["ios"]?.minVersion, "17.1")
    }

    private func decode(_ json: String) throws -> CherriActionInfo {
        try JSONDecoder().decode(CherriActionInfo.self, from: Data(json.utf8))
    }
}

// Exact complete action-object slices from the existing --actions-json output at
// source 59f630b8af3aa8974ef821b3237773171f1c165a. Catalog SHA-256:
// ae688ec325c5e61d24f6917d59d3cc6dd3c1d5d43c781ca1894084d77f2ce7f3.
// The catalog command succeeded; the later producer attempt remained INCOMPLETE.
private enum CatalogPayload {
    // Original row SHA-256: e54f768ee2fa95767531266548041ac008d4596c88dcc8e5e2e4803c74e6651b
    static let notesFolderView = #"""
    {"name":"changeNotesFolderView","shortcutIdentifier":"com.apple.Notes.ChangeFolderSettingLinkAction","title":"Change Notes Folder View","description":"Enables, disables, or toggles a Notes folder view setting.","category":"documents","subcategory":"Notes","parameters":[{"name":"changeOperation","key":"changeOperation","type":"text","enum":"appleAppIntentChangeOperation","enumValues":["disable","enable","toggle"]},{"name":"setting","key":"setting","type":"text","enum":"appleNotesFolderView","enumValues":["galleryView","listView"]}],"emittedKeys":["UUID"],"minVersion":16,"platformVersions":{"ios":{"minVersion":"16.0"},"macos":{"minVersion":"13.0"},"visionos":{"minVersion":"1.0"}},"builtin":true,"insertionSnippet":"changeNotesFolderView(\u003c#changeOperation#\u003e, \u003c#setting#\u003e)","appIntent":{"name":"Notes","bundleIdentifier":"com.apple.Notes","appIntentIdentifier":"ChangeFolderSettingLinkAction","teamIdentifier":"0000000000"}}
    """#
    // Original row SHA-256: 068720e0b7870bddb91ed59f273e86bb362ddc0e8eb5a601d4b963f0677c20d0
    static let notesSetting = #"""
    {"name":"changeNotesSetting","shortcutIdentifier":"com.apple.Notes.ChangeSettingLinkAction","title":"Change Notes Setting","description":"Enables, disables, or toggles a Notes setting.","category":"documents","subcategory":"Notes","parameters":[{"name":"changeOperation","key":"changeOperation","type":"text","enum":"appleAppIntentChangeOperation","enumValues":["disable","enable","toggle"]},{"name":"setting","key":"setting","type":"text","enum":"appleNotesSetting","enumValues":["autoConvertToTag","autoSortCheckedItems","localAccount","mentionNotifications","resumeLastQuickNote"]}],"emittedKeys":["UUID"],"builtin":true,"insertionSnippet":"changeNotesSetting(\u003c#changeOperation#\u003e, \u003c#setting#\u003e)","appIntent":{"name":"Notes","bundleIdentifier":"com.apple.Notes","appIntentIdentifier":"ChangeSettingLinkAction","teamIdentifier":"0000000000"}}
    """#
    // Original row SHA-256: db9fcb8aa61e783973964f684b58b9ce3be85066527b94b74e73ff764018cc65
    static let notesEmphasis = #"""
    {"name":"emphasizeNotesSelection","shortcutIdentifier":"com.apple.Notes.EmphasisLinkAction","title":"Emphasize Notes Selection","description":"Applies an emphasis color to selected text in Notes.","category":"documents","subcategory":"Notes","parameters":[{"name":"color","key":"emphasisColor","type":"text","enum":"appleNotesEmphasisColor","enumValues":["body","purple","pink","orange","mint","blue"]}],"emittedKeys":["UUID"],"minVersion":18,"platformVersions":{"ios":{"minVersion":"18.0"},"macos":{"minVersion":"15.0"},"visionos":{"minVersion":"2.0"}},"builtin":true,"insertionSnippet":"emphasizeNotesSelection(\u003c#color#\u003e)","appIntent":{"name":"Notes","bundleIdentifier":"com.apple.Notes","appIntentIdentifier":"EmphasisLinkAction","teamIdentifier":"0000000000"}}
    """#
}
