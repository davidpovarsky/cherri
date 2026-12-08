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
    private func drainMainQueue() async {
        await withCheckedContinuation { continuation in
            DispatchQueue.main.async { continuation.resume() }
        }
    }
}
