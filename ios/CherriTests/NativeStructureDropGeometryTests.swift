import Foundation
import XCTest
@testable import Cherri

final class NativeStructureDropGeometryTests: XCTestCase {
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
}
