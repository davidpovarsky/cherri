import Foundation

struct NativeStructureDropMarker: Equatable {
    let index: Int
    let after: Bool
}

/// Only a measured gap between consecutive rendered rows can extend a row's
/// drop target. Never bridge lazy/unmeasured rows, controls, or indentation.
enum NativeStructureDropGeometry {
    static let rowSpacing: CGFloat = 10

    static func gapMarkers(at point: CGPoint, frames: [Int: CGRect],
                           viewportHeight: CGFloat) -> [NativeStructureDropMarker] {
        guard point.x.isFinite, point.y.isFinite, viewportHeight.isFinite,
              viewportHeight > 0, point.y >= 0, point.y <= viewportHeight else { return [] }
        let rows = frames.filter {
            $0.key >= 0 && $0.value.minX.isFinite && $0.value.minY.isFinite
                && $0.value.maxX.isFinite && $0.value.maxY.isFinite
                && $0.value.width > 0 && $0.value.height > 0
        }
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
}
