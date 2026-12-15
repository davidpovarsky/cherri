import Foundation

struct NativeStructureDropMarker: Equatable {
    let index: Int
    let after: Bool
}

/// Only a measured gap between consecutive rendered rows can extend a row's
/// drop target. Never bridge lazy/unmeasured rows, controls, or indentation.
enum NativeStructureDropGeometry {
    static let rowSpacing: CGFloat = 10

    static func isAfterCardMidpoint(_ y: CGFloat, height: CGFloat) -> Bool {
        y >= height / 2
    }

    /// When the viewport receives a move release, resolve the same measured
    /// half as the card delegate. Only use gap routing outside card interiors.
    static func moveReleaseMarkers(at point: CGPoint, frames: [Int: CGRect],
                                   viewportHeight: CGFloat) -> [NativeStructureDropMarker] {
        guard isWithinViewport(point, height: viewportHeight) else { return [] }
        let cards = frames.filter { index, frame in
            index >= 0 && isMeasured(frame) && frame.contains(point)
        }
        if let (index, frame) = cards.first {
            guard cards.count == 1 else { return [] }
            return [.init(index: index, after: isAfterCardMidpoint(point.y - frame.minY, height: frame.height))]
        }
        return gapMarkers(at: point, frames: frames, viewportHeight: viewportHeight)
    }

    static func gapMarkers(at point: CGPoint, frames: [Int: CGRect],
                           viewportHeight: CGFloat) -> [NativeStructureDropMarker] {
        guard isWithinViewport(point, height: viewportHeight) else { return [] }
        let rows = frames.filter { $0.key >= 0 && isMeasured($0.value) }
        // Existing card delegates own card interiors, including group markers.
        guard !rows.values.contains(where: { point.y >= $0.minY && point.y <= $0.maxY }),
              let upperY = rows.values.filter({ $0.maxY < point.y }).map(\.maxY).max(),
              let lowerY = rows.values.filter({ $0.minY > point.y }).map(\.minY).min(),
              lowerY - upperY <= rowSpacing + 1 else { return [] }
        let above = rows.filter { $0.value.maxY == upperY }
        let below = rows.filter { $0.value.minY == lowerY }
        guard above.count == 1, below.count == 1,
              let previous = above.first, let next = below.first,
              next.key == previous.key + 1 else { return [] }
        let candidates = point.y - upperY <= lowerY - point.y
            ? [(previous, true), (next, false)] : [(next, false), (previous, true)]
        return candidates.compactMap { row, after in
            guard point.x >= row.value.minX, point.x <= row.value.maxX else { return nil }
            return NativeStructureDropMarker(index: row.key, after: after)
        }
    }

    /// At either terminal row there is no further index to reveal. Align that
    /// same row once while its relevant edge is clipped, then stop when visible.
    static func nextScrollTarget(direction: Int, actionCount: Int, frames: [Int: CGRect],
                                 viewportHeight: CGFloat) -> Int? {
        guard direction != 0, actionCount > 0, viewportHeight.isFinite,
              viewportHeight > 0 else { return nil }
        let visible = frames.filter {
            (0..<actionCount).contains($0.key) && isMeasured($0.value)
                && $0.value.maxY > 0 && $0.value.minY < viewportHeight
        }.keys.sorted()
        if direction < 0, let first = visible.first {
            if first > 0 { return first - 1 }
            if let frame = frames[first], frame.minY < 0 { return first }
        }
        if direction > 0, let last = visible.last {
            if last + 1 < actionCount { return last + 1 }
            if let frame = frames[last], frame.maxY > viewportHeight { return last }
        }
        return nil
    }

    private static func isWithinViewport(_ point: CGPoint, height: CGFloat) -> Bool {
        point.x.isFinite && point.y.isFinite && height.isFinite
            && height > 0 && point.y >= 0 && point.y <= height
    }

    /// Scrolling and drop targets must agree on whether layout measured a row.
    private static func isMeasured(_ frame: CGRect) -> Bool {
        frame.minX.isFinite && frame.minY.isFinite
            && frame.maxX.isFinite && frame.maxY.isFinite
            && frame.size.width > 0 && frame.size.height > 0
    }
}
