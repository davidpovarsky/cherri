import Foundation

enum NativeStructureDropKind: Equatable {
    case move, catalog
}

enum NativeStructureDropSurface {
    case card, viewport

    var registeredKinds: [NativeStructureDropKind] {
        switch self {
        case .card: return [.catalog]
        case .viewport: return [.move, .catalog]
        }
    }

    func validatedKind(_ active: NativeStructureDropKind?,
                       offers: (NativeStructureDropKind) -> Bool) -> NativeStructureDropKind? {
        guard let active, registeredKinds.contains(active), offers(active) else { return nil }
        return active
    }
}

struct NativeStructureDropClaim {
    private(set) var isPending = false

    mutating func begin() -> Bool {
        guard !isPending else { return false }
        isPending = true
        return true
    }
}

struct NativeStructureDropMarker: Equatable {
    let index: Int
    let after: Bool
}

struct NativeStructureMovePosition {
    private let origin: CGPoint
    private(set) var location: CGPoint
    private(set) var hasMoved = false

    init(_ point: CGPoint) {
        origin = point
        location = point
    }

    mutating func update(_ point: CGPoint) {
        location = point
        if hypot(point.x - origin.x, point.y - origin.y) >= 8 { hasMoved = true }
    }
}

/// Only a measured gap between consecutive rendered rows can extend a row's
/// drop target. Never bridge lazy/unmeasured rows, controls, or indentation.
enum NativeStructureDropGeometry {
    static let rowSpacing: CGFloat = 10

    static func contains(_ point: CGPoint, in viewport: CGSize) -> Bool {
        viewport.width.isFinite && viewport.width > 0
            && isWithinViewportHeight(point, height: viewport.height)
            && point.x >= 0 && point.x <= viewport.width
    }

    static func header(at point: CGPoint, frames: [Int: CGRect], viewportSize: CGSize) -> Int? {
        guard contains(point, in: viewportSize) else { return nil }
        let matches = frames.filter { $0.key >= 0 && isMeasured($0.value) && $0.value.contains(point) }
        return matches.count == 1 ? matches.first?.key : nil
    }

    /// A local move has one drop surface. Both hover and release choose the
    /// measured card half, or one of the same nearest measured gap edges.
    static func moveMarkers(at point: CGPoint, frames: [Int: CGRect],
                            viewportSize: CGSize) -> [NativeStructureDropMarker] {
        guard contains(point, in: viewportSize) else { return [] }
        let cards = frames.filter { index, frame in
            index >= 0 && isMeasured(frame)
                && point.x >= frame.minX && point.x <= frame.maxX
                && point.y >= frame.minY && point.y <= frame.maxY
        }
        if let (index, frame) = cards.first {
            guard cards.count == 1 else { return [] }
            return [.init(index: index, after: point.y >= frame.midY)]
        }
        return gapMarkers(at: point, frames: frames, viewportHeight: viewportSize.height)
    }

    static func gapMarkers(at point: CGPoint, frames: [Int: CGRect],
                           viewportHeight: CGFloat) -> [NativeStructureDropMarker] {
        guard isWithinViewportHeight(point, height: viewportHeight) else { return [] }
        let rows = frames.filter { $0.key >= 0 && isMeasured($0.value) }
        // A gutter inside a card's vertical span is not a gap.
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

    private static func isWithinViewportHeight(_ point: CGPoint, height: CGFloat) -> Bool {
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
