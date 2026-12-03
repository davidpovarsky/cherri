import SwiftUI

/// Use the SDK's native Liquid Glass button treatment, not custom blur.
struct CherriEditorControlStyle: ViewModifier {
    @ViewBuilder
    func body(content: Content) -> some View {
        if #available(iOS 26.0, *) {
            content.buttonStyle(.glass)
        } else {
            content.buttonStyle(.borderless)
        }
    }
}
