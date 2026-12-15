import Foundation
import XCTest
@testable import Cherri

final class NativeStructureDropGeometryTests: XCTestCase {
    func testMoveReleaseUsesMeasuredCardHalfAndPreservesMeasuredGaps() {
        // Viewport-local measurements from the original three-action drag.
        let frames = [0: CGRect(x: 16, y: 16.4, width: 370, height: 136),
                      1: CGRect(x: 16, y: 162.4, width: 370, height: 136),
                      2: CGRect(x: 16, y: 308.4, width: 370, height: 136)]
        let originalRelease = CGPoint(x: 201, y: 436.4)
        XCTAssertEqual(NativeStructureDropGeometry.moveReleaseMarkers(at: originalRelease,
            frames: frames, viewportHeight: 584.7), [.init(index: 2, after: true)])
        XCTAssertTrue(NativeStructureDropGeometry.gapMarkers(at: originalRelease,
            frames: frames, viewportHeight: 584.7).isEmpty, "Viewport hover and catalog drops remain gap-only")
        XCTAssertEqual(NativeStructureDropGeometry.moveReleaseMarkers(at: CGPoint(x: 201, y: 316.4),
            frames: frames, viewportHeight: 584.7), [.init(index: 2, after: false)])
        XCTAssertEqual(NativeStructureDropGeometry.moveReleaseMarkers(at: CGPoint(x: 201, y: 301),
            frames: frames, viewportHeight: 584.7), [.init(index: 1, after: true), .init(index: 2, after: false)])
    }

    func testMoveReleaseRejectsClippedIndentationAndOverlappingCards() {
        let child = CGRect(x: 50, y: 70, width: 210, height: 60)
        let point = CGPoint(x: 100, y: 110)
        XCTAssertTrue(NativeStructureDropGeometry.moveReleaseMarkers(at: point,
            frames: [1: child], viewportHeight: 100).isEmpty, "A clipped card cannot receive a release outside the viewport")
        XCTAssertTrue(NativeStructureDropGeometry.moveReleaseMarkers(at: CGPoint(x: 30, y: 110),
            frames: [1: child], viewportHeight: 200).isEmpty, "A nested card cannot claim its indentation")
        XCTAssertTrue(NativeStructureDropGeometry.moveReleaseMarkers(at: point,
            frames: [1: child, 2: child], viewportHeight: 200).isEmpty, "Ambiguous overlap cannot select an action")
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
