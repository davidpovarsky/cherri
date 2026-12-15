import SwiftUI

/// Observe the native scroll phase without adding another gesture recognizer.
/// Older systems keep their original initial position because they cannot
/// report intervening user scrolling through this public SwiftUI API.
struct NativePreviewScrollInteractionObserver: ViewModifier {
    let onInteraction: () -> Void

    static var isSupported: Bool {
        if #available(iOS 18.0, *) { return true }
        return false
    }

    func body(content: Content) -> some View {
        if #available(iOS 18.0, *) {
            content.onScrollPhaseChange { _, phase in
                if phase == .interacting { onInteraction() }
            }
        } else {
            content
        }
    }
}
