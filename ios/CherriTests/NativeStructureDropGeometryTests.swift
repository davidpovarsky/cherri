import Foundation
import XCTest
@testable import Cherri

final class NativeStructureDropGeometryTests: XCTestCase {
    func testMoveHasOnlyOneRegisteredSurfaceAndCatalogKeepsBoth() {
        XCTAssertEqual(NativeStructureDropSurface.card.registeredKinds, [.catalog])
        XCTAssertEqual(NativeStructureDropSurface.viewport.registeredKinds, [.move, .catalog])
        XCTAssertNil(NativeStructureDropSurface.card.validatedKind(.move) { _ in true })
        XCTAssertNil(NativeStructureDropSurface.viewport.validatedKind(nil) { _ in true })
        XCTAssertNil(NativeStructureDropSurface.viewport.validatedKind(.move) { $0 == .catalog })
        XCTAssertNil(NativeStructureDropSurface.viewport.validatedKind(.catalog) { $0 == .move })
        XCTAssertEqual(NativeStructureDropSurface.viewport.validatedKind(.move) { $0 == .move }, .move)
        XCTAssertEqual(NativeStructureDropSurface.card.validatedKind(.catalog) { $0 == .catalog }, .catalog)
    }

    func testDropDeliveryCanBeClaimedOnlyOnce() {
        var claim = NativeStructureDropClaim()
        XCTAssertFalse(claim.isPending)
        XCTAssertTrue(claim.begin())
        XCTAssertTrue(claim.isPending)
        XCTAssertFalse(claim.begin())
        claim = NativeStructureDropClaim()
        XCTAssertTrue(claim.begin(), "A new gesture receives its own claim")
    }

    func testHeaderHitExcludesAccessoryGutterOffscreenAndOverlappingFrames() {
        let header = CGRect(x: 16, y: 10, width: 300, height: 44)
        let viewport = CGSize(width: 402, height: 50)
        let headers = [0: header]
        XCTAssertEqual(NativeStructureDropGeometry.header(at: CGPoint(x: 132, y: 28),
            frames: headers, viewportSize: viewport), 0)
        for point in [CGPoint(x: 352, y: 28), CGPoint(x: 1, y: 28), CGPoint(x: 132, y: 52)] {
            XCTAssertNil(NativeStructureDropGeometry.header(at: point, frames: headers, viewportSize: viewport))
        }
        XCTAssertNil(NativeStructureDropGeometry.header(at: CGPoint(x: 132, y: 28),
            frames: [0: header, 1: header], viewportSize: viewport))
    }

    func testMovePositionIgnoresStationaryHoldAndKeepsLatestViewportPoint() {
        let start = CGPoint(x: 100, y: 100)
        var position = NativeStructureMovePosition(start)
        position.update(CGPoint(x: 103, y: 104))
        XCTAssertFalse(position.hasMoved)
        position.update(CGPoint(x: 109, y: 100))
        XCTAssertTrue(position.hasMoved)
        position.update(start)
        XCTAssertEqual(position.location, start)
        XCTAssertTrue(position.hasMoved)
    }

    func testViewportMoveFindsOriginalCardHalfAndKeepsNearestGapOrder() {
        let frames = [0: CGRect(x: 16, y: 16.4, width: 370, height: 136),
                      1: CGRect(x: 16, y: 162.4, width: 370, height: 136),
                      2: CGRect(x: 16, y: 308.4, width: 370, height: 136)]
        let size = CGSize(width: 402, height: 584.7)
        let originalRelease = CGPoint(x: 201, y: 436.4)
        XCTAssertEqual(NativeStructureDropGeometry.moveMarkers(at: originalRelease,
            frames: frames, viewportSize: size), [.init(index: 2, after: true)])
        XCTAssertEqual(NativeStructureDropGeometry.moveMarkers(at: CGPoint(x: 201, y: 316.4),
            frames: frames, viewportSize: size), [.init(index: 2, after: false)])
        XCTAssertEqual(NativeStructureDropGeometry.moveMarkers(at: CGPoint(x: 201, y: 305),
            frames: frames, viewportSize: size), [.init(index: 2, after: false), .init(index: 1, after: true)])
        XCTAssertTrue(NativeStructureDropGeometry.gapMarkers(at: originalRelease,
            frames: frames, viewportHeight: size.height).isEmpty, "Catalog card interiors remain owned by the card")
    }

    func testViewportMoveRespectsGutterClippingAndMeasuredFooter() {
        let card = CGRect(x: 30, y: 0, width: 230, height: 100)
        let footer = CGRect(x: 16, y: 110, width: 244, height: 44)
        let frames = [0: card, 1: footer]
        let size = CGSize(width: 250, height: 145)
        for point in [CGPoint(x: 10, y: 90), CGPoint(x: 255, y: 125),
                      CGPoint(x: 120, y: 150), CGPoint(x: 120, y: -1)] {
            XCTAssertTrue(NativeStructureDropGeometry.moveMarkers(at: point,
                frames: frames, viewportSize: size).isEmpty)
        }
        XCTAssertEqual(NativeStructureDropGeometry.moveMarkers(at: CGPoint(x: 120, y: 141),
            frames: frames, viewportSize: size), [.init(index: 1, after: true)])
        XCTAssertEqual(NativeStructureDropGeometry.moveMarkers(at: CGPoint(x: 120, y: 100),
            frames: frames, viewportSize: size), [.init(index: 0, after: true)])
        XCTAssertTrue(NativeStructureDropGeometry.moveMarkers(at: CGPoint(x: 120, y: 125),
            frames: [0: card], viewportSize: size).isEmpty, "Unmeasured end space is not a drop target")
        XCTAssertTrue(NativeStructureDropGeometry.moveMarkers(at: CGPoint(x: 120, y: 85),
            frames: [0: card, 1: card], viewportSize: size).isEmpty, "Overlapping frames are ambiguous")
    }

    func testNestedGapKeepsIndentationAndChoosesNearestMeasuredEdge() {
        let parent = CGRect(x: 20, y: 100, width: 240, height: 40)
        let child = CGRect(x: 50, y: 150, width: 210, height: 60)
        let frames = [4: parent, 5: child]
        XCTAssertEqual(NativeStructureDropGeometry.gapMarkers(at: CGPoint(x: 100, y: 143),
            frames: frames, viewportHeight: 300), [.init(index: 4, after: true), .init(index: 5, after: false)])
        XCTAssertEqual(NativeStructureDropGeometry.gapMarkers(at: CGPoint(x: 100, y: 148),
            frames: frames, viewportHeight: 300), [.init(index: 5, after: false), .init(index: 4, after: true)])
        XCTAssertEqual(NativeStructureDropGeometry.gapMarkers(at: CGPoint(x: 30, y: 148),
            frames: frames, viewportHeight: 300), [.init(index: 4, after: true)],
            "The parent's edge may extend into the gap; a child's indentation may not become its target")
        let rtl = [4: parent, 5: CGRect(x: 20, y: 150, width: 210, height: 60)]
        XCTAssertEqual(NativeStructureDropGeometry.gapMarkers(at: CGPoint(x: 250, y: 148),
            frames: rtl, viewportHeight: 300), [.init(index: 4, after: true)])
    }

    func testGapCannotClaimCardControlsUnmeasuredRowsOrOffscreenSpace() {
        let top = CGRect(x: 20, y: 100, width: 240, height: 40)
        let bottom = CGRect(x: 20, y: 150, width: 240, height: 60)
        let rows = [4: top, 5: bottom]
        for point in [CGPoint(x: 100, y: 120), CGPoint(x: 5, y: 145),
                      CGPoint(x: 100, y: -1), CGPoint(x: 100, y: 301)] {
            XCTAssertTrue(NativeStructureDropGeometry.gapMarkers(at: point,
                frames: rows, viewportHeight: 300).isEmpty)
        }
        XCTAssertTrue(NativeStructureDropGeometry.gapMarkers(at: CGPoint(x: 100, y: 145),
            frames: [4: top, 6: bottom], viewportHeight: 300).isEmpty,
            "Lazy rows without measured geometry must not be skipped")
        XCTAssertTrue(NativeStructureDropGeometry.gapMarkers(at: CGPoint(x: 100, y: 145),
            frames: [4: top, 5: bottom.offsetBy(dx: 0, dy: 30)], viewportHeight: 300).isEmpty,
            "Large blank or control regions are not row spacing")
        XCTAssertTrue(NativeStructureDropGeometry.gapMarkers(at: CGPoint(x: 100, y: 145),
            frames: [3: top, 4: top, 5: bottom], viewportHeight: 300).isEmpty,
            "Ambiguous overlapping geometry cannot select an action")
        XCTAssertTrue(NativeStructureDropGeometry.gapMarkers(at: CGPoint(x: 100, y: 145),
            frames: rows, viewportHeight: 140).isEmpty)
    }

    func testPartiallyVisibleTerminalFooterScrollsOnceThenStops() {
        var frames = [0: CGRect(x: 0, y: 150, width: 250, height: 60),
                      1: CGRect(x: 0, y: 220, width: 250, height: 60),
                      2: CGRect(x: 0, y: 290, width: 250, height: 44)]
        XCTAssertEqual(NativeStructureDropGeometry.nextScrollTarget(direction: 1, actionCount: 3,
            frames: frames, viewportHeight: 300), 2,
            "A footer intersecting the viewport is not yet a fully reachable end-drop target")
        frames = frames.mapValues { $0.offsetBy(dx: 0, dy: -34) }
        XCTAssertNil(NativeStructureDropGeometry.nextScrollTarget(direction: 1, actionCount: 3,
            frames: frames, viewportHeight: 300), "Alignment must stop at the exact viewport edge")
        frames = frames.mapValues { $0.offsetBy(dx: 0, dy: -6) }
        XCTAssertNil(NativeStructureDropGeometry.nextScrollTarget(direction: 1, actionCount: 3,
            frames: frames, viewportHeight: 300), "A fully visible footer must not restart scrollTo")
    }

    func testPartiallyVisibleFirstRowScrollsOnceThenStops() {
        var frames = [0: CGRect(x: 0, y: -30, width: 250, height: 80),
                      1: CGRect(x: 0, y: 60, width: 250, height: 80)]
        XCTAssertEqual(NativeStructureDropGeometry.nextScrollTarget(direction: -1, actionCount: 3,
            frames: frames, viewportHeight: 300), 0)
        frames = frames.mapValues { $0.offsetBy(dx: 0, dy: 30) }
        XCTAssertNil(NativeStructureDropGeometry.nextScrollTarget(direction: -1, actionCount: 3,
            frames: frames, viewportHeight: 300), "The first row is already aligned")
        frames = frames.mapValues { $0.offsetBy(dx: 0, dy: 10) }
        XCTAssertNil(NativeStructureDropGeometry.nextScrollTarget(direction: -1, actionCount: 3,
            frames: frames, viewportHeight: 300), "A visible first row must not repeat scrollTo")
        frames = frames.mapValues { $0.offsetBy(dx: 0, dy: -90) }
        XCTAssertEqual(NativeStructureDropGeometry.nextScrollTarget(direction: -1, actionCount: 3,
            frames: frames, viewportHeight: 300), 0, "Existing ordinary row-to-row progression is unchanged")
    }

    func testScrollIgnoresUnmeasuredAndNonFiniteRows() {
        let invalid = [
            CGRect(x: 0, y: 150, width: 250, height: 0),
            CGRect(x: 0, y: 150, width: 0, height: 50),
            CGRect(x: 0, y: 150, width: -1, height: 50),
            CGRect(x: 0, y: 150, width: 250, height: -1),
            CGRect(x: 0, y: 150, width: 250, height: CGFloat.infinity),
            CGRect(x: CGFloat.infinity, y: 150, width: 250, height: 50)
        ]
        for frame in invalid {
            for direction in [-1, 1] {
                XCTAssertNil(NativeStructureDropGeometry.nextScrollTarget(
                    direction: direction, actionCount: 3, frames: [1: frame], viewportHeight: 300),
                    "An unmeasured or non-finite row cannot select a scroll target")
            }
        }
        let valid = CGRect(x: 20, y: 100, width: 240, height: 40)
        for frame in invalid {
            XCTAssertEqual(NativeStructureDropGeometry.nextScrollTarget(direction: 1, actionCount: 4,
                frames: [1: valid, 3: frame], viewportHeight: 300), 2,
                "Invalid terminal geometry must not hide the next measured-row progression")
            XCTAssertEqual(NativeStructureDropGeometry.nextScrollTarget(direction: -1, actionCount: 4,
                frames: [0: frame, 2: valid], viewportHeight: 300), 1)
        }
    }

    func testScrollRejectsUnmeasuredViewport() {
        let rows = [1: CGRect(x: 20, y: 100, width: 240, height: 40)]
        for height in [CGFloat.zero, -1, .nan, .infinity, -.infinity] {
            for direction in [-1, 1] {
                XCTAssertNil(NativeStructureDropGeometry.nextScrollTarget(
                    direction: direction, actionCount: 3, frames: rows, viewportHeight: height))
            }
        }
    }

    func testGapRejectsInvertedMeasuredFrames() {
        let lower = CGRect(x: 20, y: 150, width: 240, height: 60)
        let inverted = [
            CGRect(x: 260, y: 100, width: -240, height: 40),
            CGRect(x: 20, y: 140, width: 240, height: -40)
        ]
        for frame in inverted {
            XCTAssertTrue(NativeStructureDropGeometry.gapMarkers(at: CGPoint(x: 100, y: 145),
                frames: [4: frame, 5: lower], viewportHeight: 300).isEmpty,
                "Standardized CGRect bounds do not make an inverted layout frame measured")
        }
    }
}
