import Foundation

/// The document-scoped preview consumes its initial position only when a
/// current snapshot is actually presented. Later builds and pane reentry keep
/// the user's viewport and selection.
struct NativePreviewInitialNavigation {
    private(set) var hasPresented = false
    private var preservesUserPosition = false

    mutating func userDidScroll() { preservesUserPosition = true }

    mutating func takeTarget(isPresented: Bool, isCurrentSource: Bool,
                             viewportHeight: CGFloat, initialActionIndex: Int?,
                             hasSelection: Bool, isDragging: Bool) -> Int? {
        guard !hasPresented, isPresented, isCurrentSource,
              viewportHeight.isFinite, viewportHeight > 0 else { return nil }
        hasPresented = true
        guard !preservesUserPosition, !hasSelection, !isDragging,
              let target = initialActionIndex, target > 0 else { return nil }
        return target
    }
}
