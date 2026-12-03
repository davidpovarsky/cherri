import Foundation
import UniformTypeIdentifiers
import XCTest
@testable import Cherri

final class NativeShortcutStructureDragTests: XCTestCase {
    @MainActor
    func testNativeStructuralDragTypeIsDeclaredInBuiltApp() throws {
        let type = NativeStructureDragPayload.contentType
        let declarations = try XCTUnwrap(
            Bundle.main.object(forInfoDictionaryKey: "UTExportedTypeDeclarations") as? [[String: Any]]
        )
        let matches = declarations.filter { ($0["UTTypeIdentifier"] as? String) == type.identifier }
        XCTAssertEqual(matches.count, 1, "The built app must export exactly one native action data type")
        let declaration = try XCTUnwrap(matches.first)
        let conformance = try XCTUnwrap(declaration["UTTypeConformsTo"] as? [String])
        XCTAssertTrue(conformance.contains(UTType.json.identifier))
        XCTAssertTrue(type.isDeclared, "The installed app must register the drag representation")
        XCTAssertTrue(type.conforms(to: .json))
    }
}
