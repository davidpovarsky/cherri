import Foundation
import UniformTypeIdentifiers
import XCTest
@testable import Cherri

@MainActor
final class NativeCatalogDragSessionTests: XCTestCase {
    func testCatalogTypeIsDeclaredAndDistinctFromStructuralPayload() throws {
        let type = NativeCatalogDragPayload.contentType
        let declarations = try XCTUnwrap(Bundle.main.object(forInfoDictionaryKey: "UTExportedTypeDeclarations") as? [[String: Any]])
        let declarationsForType = declarations.filter { ($0["UTTypeIdentifier"] as? String) == type.identifier }
        XCTAssertEqual(declarationsForType.count, 1)
        let declaration = try XCTUnwrap(declarationsForType.first)
        XCTAssertTrue(try XCTUnwrap(declaration["UTTypeConformsTo"] as? [String]).contains(UTType.json.identifier))
        XCTAssertTrue(type.isDeclared)
        XCTAssertTrue(type.conforms(to: .json))
        XCTAssertNotEqual(type, NativeStructureDragPayload.contentType)
    }

    func testOnlyActiveCatalogPayloadAndCompilationCanAuthorizeDrop() {
        let session = NativeStructureDragSession()
        let payload = NativeCatalogDragPayload(compilationID: UUID(), actionID: "show")
        let provider = session.begin(payload)
        withExtendedLifetime(provider) {
            XCTAssertTrue(session.hasPayload)
            XCTAssertNil(session.payload)
            XCTAssertTrue(session.accepts(payload, compilationID: payload.compilationID))
            XCTAssertFalse(session.accepts(payload, compilationID: UUID()))
            XCTAssertFalse(session.accepts(.init(compilationID: payload.compilationID, actionID: "wait"),
                                          compilationID: payload.compilationID))
            XCTAssertFalse(session.accepts(NativeStructureDragPayload(compilationID: payload.compilationID, index: 0),
                                          compilationID: payload.compilationID))
        }
    }

    func testSupersededDropCompletionCannotClearNewGestureWithIdenticalPayload() throws {
        let session = NativeStructureDragSession()
        let payload = NativeCatalogDragPayload(compilationID: UUID(), actionID: "show")
        let first = session.begin(payload)
        XCTAssertTrue(session.beginDrop(payload, compilationID: payload.compilationID))
        let oldID = try XCTUnwrap(session.sessionID)
        let second = session.begin(payload)
        let newID = try XCTUnwrap(session.sessionID)
        withExtendedLifetime((first, second)) {
            XCTAssertNotEqual(oldID, newID)
            session.finishDrop(id: oldID)
            XCTAssertEqual(session.sessionID, newID)
            XCTAssertEqual(session.catalogPayload, payload)
            session.finishDrop(id: newID)
            XCTAssertFalse(session.hasPayload)
        }
    }

    func testStructuralDropCompletionCannotClearNewCatalogGesture() throws {
        let session = NativeStructureDragSession()
        let old = NativeStructureDragPayload(compilationID: UUID(), index: 1)
        let first = session.begin(old)
        XCTAssertTrue(session.beginDrop(old, compilationID: old.compilationID))
        let oldID = try XCTUnwrap(session.sessionID)
        let current = NativeCatalogDragPayload(compilationID: old.compilationID, actionID: "show")
        let second = session.begin(current)
        withExtendedLifetime((first, second)) {
            session.finishDrop(id: oldID)
            XCTAssertTrue(session.accepts(current, compilationID: current.compilationID))
            XCTAssertNil(session.payload)
        }
    }

    func testProviderReleaseDoesNotFinishAnAcceptedPendingDrop() throws {
        let session = NativeStructureDragSession()
        let payload = NativeCatalogDragPayload(compilationID: UUID(), actionID: "show")
        let provider = session.begin(payload)
        let id = try XCTUnwrap(session.sessionID)
        withExtendedLifetime(provider) {
            XCTAssertTrue(session.beginDrop(payload, compilationID: payload.compilationID))
            session.finish(id: id)
            XCTAssertTrue(session.hasPayload)
            session.finishDrop(id: id)
            XCTAssertFalse(session.hasPayload)
        }
    }

    func testCatalogEdgeScrollRespectsAvailableActionAndFooterAnchors() {
        let session = NativeStructureDragSession()
        let provider = session.begin(NativeCatalogDragPayload(compilationID: UUID(), actionID: "show"))
        withExtendedLifetime(provider) {
            session.viewportHeight = 600
            session.frames = [0: CGRect(x: 0, y: 40, width: 200, height: 90),
                              1: CGRect(x: 0, y: 150, width: 200, height: 90),
                              2: CGRect(x: 0, y: 260, width: 200, height: 90),
                              8: CGRect(x: 0, y: 560, width: 200, height: 44)]
            session.updateViewportLocation(590)
            XCTAssertEqual(session.scrollDirection, 1)
            XCTAssertEqual(session.nextScrollTarget(actionCount: 8), 3)
            session.frames = [7: CGRect(x: 0, y: 200, width: 200, height: 90),
                              8: CGRect(x: 0, y: 650, width: 200, height: 44)]
            XCTAssertEqual(session.nextScrollTarget(actionCount: 9), 8, "The real end-drop footer must be reachable")
            session.frames = [3: CGRect(x: 0, y: 20, width: 200, height: 90)]
            session.updateViewportLocation(5)
            XCTAssertEqual(session.nextScrollTarget(actionCount: 8), 2)
            session.finish()
            XCTAssertEqual(session.scrollDirection, 0)
            XCTAssertNil(session.nextScrollTarget(actionCount: 8))
        }
    }
}
