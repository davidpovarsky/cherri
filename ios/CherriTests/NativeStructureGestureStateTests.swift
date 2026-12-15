import Foundation
import XCTest
@testable import Cherri

/// These controls cover drag lifecycle races and viewport selection. The app's
/// UI suite separately performs real long-press drags and verifies source bytes.
final class NativeStructureGestureStateTests: XCTestCase {
    @MainActor
    func testForeignOrStalePayloadCannotAuthorizeDrop() {
        let session = NativeStructureDragSession()
        let current = UUID()
        let payload = NativeStructureDragPayload(compilationID: current, index: 2)
        let provider = session.begin(payload)
        XCTAssertTrue(session.accepts(payload, compilationID: current))
        XCTAssertFalse(session.accepts(payload, compilationID: UUID()))
        XCTAssertFalse(session.beginDrop(.init(compilationID: current, index: 3), compilationID: current))
        XCTAssertFalse(session.beginDrop(.init(compilationID: UUID(), index: 2), compilationID: current))
        XCTAssertEqual(session.payload, payload)
        session.finish()
        XCTAssertFalse(session.accepts(payload, compilationID: current))
        withExtendedLifetime(provider) {}
    }

    @MainActor
    func testReleasedPreviousProviderDoesNotCancelNewDrag() async {
        let session = NativeStructureDragSession()
        let compilationID = UUID()
        let first = NativeStructureDragPayload(compilationID: compilationID, index: 0)
        let second = NativeStructureDragPayload(compilationID: compilationID, index: 1)
        var retained: NSItemProvider?
        autoreleasepool {
            let previous = session.begin(first)
            retained = session.begin(second)
            withExtendedLifetime(previous) {}
        }
        await drainMainQueue()
        XCTAssertEqual(session.payload, second)
        XCTAssertTrue(session.accepts(second, compilationID: compilationID))
        session.finish()
        withExtendedLifetime(retained) {}
    }

    @MainActor
    func testAcceptedDropRetainsAuthorizationWhileProviderFinishes() async {
        let session = NativeStructureDragSession()
        let compilationID = UUID()
        let payload = NativeStructureDragPayload(compilationID: compilationID, index: 0)
        autoreleasepool {
            let provider = session.begin(payload)
            XCTAssertTrue(session.beginDrop(payload, compilationID: compilationID))
            withExtendedLifetime(provider) {}
        }
        await drainMainQueue()
        XCTAssertTrue(session.accepts(payload, compilationID: compilationID))
        session.finish()
        XCTAssertNil(session.payload)
        XCTAssertEqual(session.scrollDirection, 0)
    }

    @MainActor
    func testOnlyFirstReceiptCanBeginAnAuthorizedMove() {
        let session = NativeStructureDragSession()
        let compilationID = UUID()
        let payload = NativeStructureDragPayload(compilationID: compilationID, index: 0)
        let first = session.begin(payload)
        XCTAssertFalse(session.beginDrop(payload, compilationID: UUID()))
        XCTAssertTrue(session.beginDrop(payload, compilationID: compilationID))
        XCTAssertFalse(session.beginDrop(payload, compilationID: compilationID))
        let second = session.begin(payload)
        XCTAssertTrue(session.beginDrop(payload, compilationID: compilationID))
        session.finish()
        withExtendedLifetime((first, second)) {}
    }

    @MainActor
    func testAutoscrollUsesVisibleViewportAndStopsAwayFromEdges() {
        let session = NativeStructureDragSession()
        let provider = session.begin(.init(compilationID: UUID(), index: 2))
        session.viewportHeight = 300
        session.frames = [
            0: CGRect(x: 0, y: -100, width: 250, height: 100),
            1: CGRect(x: 0, y: 0, width: 250, height: 100),
            2: CGRect(x: 0, y: 100, width: 250, height: 100),
            3: CGRect(x: 0, y: 200, width: 250, height: 100),
            4: CGRect(x: 0, y: 300, width: 250, height: 100)
        ]
        session.updateViewportLocation(299)
        XCTAssertEqual(session.scrollDirection, 1)
        XCTAssertEqual(session.nextScrollTarget(actionCount: 6), 4)
        session.updateViewportLocation(150)
        XCTAssertEqual(session.scrollDirection, 0)
        XCTAssertNil(session.nextScrollTarget(actionCount: 6))
        session.updateViewportLocation(1)
        XCTAssertEqual(session.scrollDirection, -1)
        XCTAssertEqual(session.nextScrollTarget(actionCount: 6), 0)
        session.leaveViewport()
        XCTAssertEqual(session.scrollDirection, 0)
        session.finish()
        withExtendedLifetime(provider) {}
    }

    @MainActor
    func testCardHoverClearsWhenPointerCrossesIntoUnsupportedHalf() {
        let session = NativeStructureDragSession()
        let compilationID = UUID()
        let payload = NativeCatalogDragPayload(compilationID: compilationID, actionID: "wait")
        let provider = session.begin(payload)
        session.viewportHeight = 300
        session.frames = [2: CGRect(x: 20, y: 100, width: 240, height: 80)]
        // A compact group's exterior can be a target while its interior is not.
        for supportedAfter in [false, true] {
            let target = NativeStructureActionDropDelegate(compilationID: compilationID, index: 2,
                before: supportedAfter ? nil : .before(2), after: supportedAfter ? .after(2) : nil,
                session: session, receiveCatalog: { _, _ in false })
            let valid = CGPoint(x: 100, y: supportedAfter ? 70 : 10)
            let invalid = CGPoint(x: 100, y: supportedAfter ? 10 : 70)
            XCTAssertTrue(target.updateHover(at: valid, acceptsDrop: true))
            XCTAssertEqual(session.hover, .init(index: 2, after: supportedAfter))
            XCTAssertFalse(target.updateHover(at: invalid, acceptsDrop: true))
            XCTAssertNil(session.hover, "An unsupported half must not retain the previous insertion marker")
            XCTAssertTrue(target.updateHover(at: valid, acceptsDrop: true))
            XCTAssertFalse(target.updateHover(at: valid, acceptsDrop: false))
            XCTAssertNil(session.hover, "Losing drop authorization must also clear this card's marker")
        }
        XCTAssertEqual(session.catalogPayload, payload)
        session.finish()
        withExtendedLifetime(provider) {}
    }

    @MainActor
    func testViewportHoverClearsOutsideMeasuredGapWithoutStoppingEdgeScroll() {
        let session = NativeStructureDragSession()
        let compilationID = UUID()
        let provider = session.begin(NativeCatalogDragPayload(compilationID: compilationID, actionID: "wait"))
        session.viewportHeight = 300
        session.frames = [
            4: CGRect(x: 20, y: 0, width: 240, height: 40),
            5: CGRect(x: 20, y: 50, width: 240, height: 60)
        ]
        var acceptsBoundary = true
        let target = NativeStructureViewportDropDelegate(compilationID: compilationID, session: session,
            boundary: { index, after in acceptsBoundary ? (after ? .after(index) : .before(index)) : nil },
            receive: { _ in false }, receiveCatalog: { _, _ in false })
        let gap = CGPoint(x: 100, y: 43)
        target.updateHover(at: gap, acceptsDrop: true)
        XCTAssertEqual(session.hover, .init(index: 4, after: true))
        XCTAssertEqual(session.scrollDirection, -1)
        target.updateHover(at: CGPoint(x: 5, y: 43), acceptsDrop: true)
        XCTAssertNil(session.hover, "Moving into indentation does not leave the viewport")
        XCTAssertEqual(session.scrollDirection, -1, "Invalid insertion space can still drive viewport autoscroll")
        target.updateHover(at: gap, acceptsDrop: true)
        acceptsBoundary = false
        target.updateHover(at: gap, acceptsDrop: true)
        XCTAssertNil(session.hover, "Geometry alone cannot keep a marker without a source boundary")
        acceptsBoundary = true
        target.updateHover(at: gap, acceptsDrop: true)
        target.updateHover(at: gap, acceptsDrop: false)
        XCTAssertNil(session.hover)
        session.finish()
        withExtendedLifetime(provider) {}
    }

    @MainActor
    func testViewportUpdatePreservesMarkerTransferredToCardDelegate() {
        let session = NativeStructureDragSession()
        let compilationID = UUID()
        let provider = session.begin(NativeCatalogDragPayload(compilationID: compilationID, actionID: "wait"))
        session.viewportHeight = 300
        session.frames = [
            4: CGRect(x: 20, y: 100, width: 240, height: 40),
            5: CGRect(x: 20, y: 150, width: 240, height: 60)
        ]
        let viewport = NativeStructureViewportDropDelegate(compilationID: compilationID, session: session,
            boundary: { index, after in after ? .after(index) : .before(index) },
            receive: { _ in false }, receiveCatalog: { _, _ in false })
        let card = NativeStructureActionDropDelegate(compilationID: compilationID, index: 4,
            before: .before(4), after: .after(4), session: session,
            receiveCatalog: { _, _ in false })
        viewport.updateHover(at: CGPoint(x: 100, y: 143), acceptsDrop: true)
        XCTAssertEqual(session.hover, .init(index: 4, after: true))
        XCTAssertTrue(card.updateHover(at: CGPoint(x: 80, y: 30), acceptsDrop: true))
        viewport.updateHover(at: CGPoint(x: 100, y: 130), acceptsDrop: true)
        XCTAssertEqual(session.hover, .init(index: 4, after: true),
            "A parent callback over a card must preserve the child's same-valued marker")
        session.finish()
        withExtendedLifetime(provider) {}
    }

    @MainActor
    func testViewportMoveUsesSameBoundaryForHoverAndRelease() {
        let session = NativeStructureDragSession()
        let compilationID = UUID()
        let provider = session.begin(NativeStructureDragPayload(compilationID: compilationID, index: 0))
        session.viewportWidth = 402
        session.viewportHeight = 584.7
        session.frames = [2: CGRect(x: 16, y: 308.4, width: 370, height: 136),
                          3: CGRect(x: 16, y: 454.4, width: 370, height: 44)]
        let viewport = NativeStructureViewportDropDelegate(compilationID: compilationID, session: session,
            boundary: { index, after in
                if index == 3 { return .end }
                return after ? .after(index) : nil
            }, receive: { _ in false }, receiveCatalog: { _, _ in false })
        let release = CGPoint(x: 201, y: 436.4)
        XCTAssertTrue(viewport.updateHover(at: release, acceptsDrop: true))
        XCTAssertEqual(viewport.target(at: release, kind: session.kind)?.boundary, .after(2))
        XCTAssertEqual(viewport.target(at: release, kind: session.kind)?.marker, session.hover)
        let unsupported = CGPoint(x: 201, y: 322)
        XCTAssertFalse(viewport.updateHover(at: unsupported, acceptsDrop: true))
        XCTAssertNil(session.hover)
        XCTAssertNil(viewport.target(at: unsupported, kind: session.kind))
        let footer = CGPoint(x: 201, y: 476)
        XCTAssertTrue(viewport.updateHover(at: footer, acceptsDrop: true))
        XCTAssertEqual(viewport.target(at: footer, kind: session.kind)?.boundary, .end)
        XCTAssertEqual(viewport.target(at: footer, kind: session.kind)?.marker, session.hover)
        session.finish()
        withExtendedLifetime(provider) {}
    }

    @MainActor
    func testDirectMoveUsesScrolledDestinationAfterSourceRowRecycles() throws {
        let session = NativeStructureDragSession()
        let compilationID = UUID()
        let payload = NativeStructureDragPayload(compilationID: compilationID, index: 0, indices: [0, 1])
        session.viewportWidth = 402
        session.viewportHeight = 300
        session.frames = [0: CGRect(x: 16, y: 60, width: 370, height: 125),
                          1: CGRect(x: 16, y: 195, width: 370, height: 125)]
        var published: [NativeStructureOperation] = []
        let viewport = NativeStructureViewportDropDelegate(compilationID: compilationID, session: session,
            boundary: { index, after in after ? .after(index) : .before(index) },
            receive: {
                published.append($0)
                return true
            }, receiveCatalog: { _, _ in false })
        let start = CGPoint(x: 135, y: 80)
        let id = try XCTUnwrap(session.beginMove(payload, at: start, compilationID: compilationID))
        XCTAssertNil(session.beginMove(payload, at: start, compilationID: compilationID))
        let end = CGPoint(x: 200, y: 280)
        session.updateMove(at: end, id: id)
        viewport.refreshMoveHover()
        XCTAssertEqual(session.hover, .init(index: 1, after: true))
        XCTAssertEqual(session.scrollDirection, 1)
        XCTAssertEqual(session.nextScrollTarget(actionCount: 8), 2)
        session.frames = [5: CGRect(x: 16, y: 50, width: 370, height: 125),
                          6: CGRect(x: 16, y: 185, width: 370, height: 125)]
        viewport.refreshMoveHover()
        XCTAssertEqual(session.hover, .init(index: 6, after: true))
        XCTAssertEqual(session.nextScrollTarget(actionCount: 8), 7)
        XCTAssertTrue(viewport.finishMove(id: id, at: end, acceptsSource: true))
        XCTAssertFalse(viewport.finishMove(id: id, at: end, acceptsSource: true))
        XCTAssertEqual(published, [.moveSelection([0, 1], boundary: .after(6))])
        XCTAssertNil(session.hover)
        XCTAssertNil(session.payload)
        XCTAssertEqual(session.scrollDirection, 0)
    }

    @MainActor
    func testDirectMoveRejectsStationaryCancelledStaleAndOutOfViewportRelease() throws {
        let session = NativeStructureDragSession()
        let compilationID = UUID()
        let payload = NativeStructureDragPayload(compilationID: compilationID, index: 0)
        session.viewportWidth = 402
        session.viewportHeight = 300
        session.frames = [0: CGRect(x: 16, y: 60, width: 370, height: 125),
                          1: CGRect(x: 16, y: 195, width: 370, height: 125)]
        let viewport = NativeStructureViewportDropDelegate(compilationID: compilationID, session: session,
            boundary: { index, after in after ? .after(index) : .before(index) },
            receive: { _ in
                XCTFail("A rejected hold must never publish")
                return false
            },
            receiveCatalog: { _, _ in false })
        let start = CGPoint(x: 135, y: 80)
        let target = CGPoint(x: 200, y: 280)
        let first = try XCTUnwrap(session.beginMove(payload, at: start, compilationID: compilationID))
        XCTAssertFalse(viewport.finishMove(id: first, at: start, acceptsSource: true))
        let second = try XCTUnwrap(session.beginMove(payload, at: start, compilationID: compilationID))
        session.finish(id: second)
        let third = try XCTUnwrap(session.beginMove(payload, at: start, compilationID: compilationID))
        XCTAssertFalse(viewport.finishMove(id: second, at: target, acceptsSource: true))
        XCTAssertEqual(session.sessionID, third)
        XCTAssertFalse(viewport.finishMove(id: third, at: target, acceptsSource: false))
        let fourth = try XCTUnwrap(session.beginMove(payload, at: start, compilationID: compilationID))
        XCTAssertFalse(viewport.finishMove(id: fourth, at: CGPoint(x: 200, y: 305), acceptsSource: true))
        XCTAssertNil(session.movePosition)
        XCTAssertNil(session.payload)
        XCTAssertNil(session.beginMove(payload, at: start, compilationID: UUID()))
    }

    @MainActor
    private func drainMainQueue() async {
        await withCheckedContinuation { continuation in
            DispatchQueue.main.async { continuation.resume() }
        }
    }
}
