import SwiftUI

enum CherriWorkspaceDisplayMode: String, CaseIterable, Identifiable {
    case code, preview, both

    var id: Self { self }
    var showsCode: Bool { self != .preview }
    var showsPreview: Bool { self != .code }

    var title: LocalizedStringKey {
        switch self {
        case .code: return "Code"
        case .preview: return "Visual"
        case .both: return "Both"
        }
    }

    var symbol: String {
        switch self {
        case .code: return "chevron.left.forwardslash.chevron.right"
        case .preview: return "rectangle.stack"
        case .both: return "rectangle.split.2x1"
        }
    }

    var shortcut: KeyEquivalent {
        switch self {
        case .code: return "1"
        case .preview: return "2"
        case .both: return "3"
        }
    }
}

/// Geometry is shared by layout, dragging and accessibility adjustments so a
/// resized window cannot leave an invisible or unreachable panel.
struct CherriWorkspaceSplitMetrics {
    static let dividerExtent: CGFloat = 16

    let availableExtent: CGFloat
    let fraction: Double
    let minimumFraction: Double

    init(extent: CGFloat, fraction: Double, horizontal: Bool) {
        availableExtent = max(0, extent.isFinite ? extent - Self.dividerExtent : 0)
        let minimum: CGFloat = horizontal ? 240 : 144
        minimumFraction = availableExtent > 0
            ? min(0.4, Double(minimum / availableExtent)) : 0.4
        let requested = fraction.isFinite ? fraction : 0.5
        self.fraction = min(1 - minimumFraction, max(minimumFraction, requested))
    }

    var codeExtent: CGFloat { availableExtent * fraction }
    var previewExtent: CGFloat { availableExtent - codeExtent }

    func resizedFraction(translation: CGFloat, rightToLeft: Bool, horizontal: Bool) -> Double {
        guard availableExtent > 0, translation.isFinite else { return fraction }
        let direction = horizontal && rightToLeft ? -1.0 : 1.0
        return clamped(fraction + direction * Double(translation / availableExtent))
    }

    func clamped(_ proposed: Double) -> Double {
        guard proposed.isFinite else { return fraction }
        return min(1 - minimumFraction, max(minimumFraction, proposed))
    }
}

/// The children keep their structural identities across single/split modes and
/// size-class changes. In particular, the original CodeEditor is never rebuilt
/// just because the user changes the workspace arrangement.
struct CherriWorkspaceLayout<Code: View, Preview: View>: View {
    let mode: CherriWorkspaceDisplayMode
    let horizontal: Bool
    @Binding var fraction: Double
    @ViewBuilder let code: () -> Code
    @ViewBuilder let preview: () -> Preview

    @Environment(\.layoutDirection) private var layoutDirection
    @State private var dragStartFraction: Double?
    @Namespace private var dragSpace

    var body: some View {
        GeometryReader { geometry in
            let extent = horizontal ? geometry.size.width : geometry.size.height
            let metrics = CherriWorkspaceSplitMetrics(extent: extent, fraction: fraction, horizontal: horizontal)
            CherriWorkspacePaneLayout(mode: mode, horizontal: horizontal, fraction: metrics.fraction) {
                code()
                    .opacity(mode.showsCode ? 1 : 0)
                    .allowsHitTesting(mode.showsCode)
                    .accessibilityElement(children: .contain)
                    .accessibilityHidden(!mode.showsCode)
                preview()
                    .opacity(mode.showsPreview ? 1 : 0)
                    .allowsHitTesting(mode.showsPreview)
                    .accessibilityElement(children: .contain)
                    .accessibilityHidden(!mode.showsPreview)
                resizeControl(metrics: metrics, extent: extent)
                    .frame(width: horizontal ? CherriWorkspaceSplitMetrics.dividerExtent : nil,
                           height: horizontal ? nil : CherriWorkspaceSplitMetrics.dividerExtent)
                    .opacity(mode == .both ? 1 : 0)
                    .allowsHitTesting(mode == .both)
                    .accessibilityHidden(mode != .both)
            }
            .coordinateSpace(name: dragSpace)
            .accessibilityElement(children: .contain)
        }
        .onChange(of: horizontal) { _, _ in dragStartFraction = nil }
        .onChange(of: mode) { _, _ in dragStartFraction = nil }
    }

    private func resizeControl(metrics: CherriWorkspaceSplitMetrics, extent: CGFloat) -> some View {
        ZStack {
            Rectangle()
                .fill(.separator)
                .frame(width: horizontal ? 1 : nil, height: horizontal ? nil : 1)
            Capsule()
                .fill(.secondary)
                .frame(width: horizontal ? 4 : 30, height: horizontal ? 30 : 4)
                .frame(width: 44, height: 44)
                .background(.bar, in: RoundedRectangle(cornerRadius: 10))
                .contentShape(Rectangle())
                .gesture(DragGesture(minimumDistance: 0, coordinateSpace: .named(dragSpace))
                    .onChanged { value in
                        if dragStartFraction == nil { dragStartFraction = metrics.fraction }
                        let start = CherriWorkspaceSplitMetrics(
                            extent: extent, fraction: dragStartFraction ?? metrics.fraction, horizontal: horizontal
                        )
                        fraction = start.resizedFraction(
                            translation: horizontal ? value.translation.width : value.translation.height,
                            rightToLeft: layoutDirection == .rightToLeft, horizontal: horizontal
                        )
                    }
                    .onEnded { _ in dragStartFraction = nil })
                .onTapGesture(count: 2) { fraction = 0.5 }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityIdentifier("workspacePanelDivider")
        .accessibilityLabel(Text("Code Panel Size", tableName: "WorkspaceLayout"))
        .accessibilityValue(Text("\(Int((metrics.fraction * 100).rounded()))%"))
        .accessibilityHint(Text("Swipe up or down to resize the code panel.", tableName: "WorkspaceLayout"))
        .accessibilityAdjustableAction { direction in
            switch direction {
            case .increment: fraction = metrics.clamped(metrics.fraction + 0.05)
            case .decrement: fraction = metrics.clamped(metrics.fraction - 0.05)
            @unknown default: break
            }
        }
        .accessibilityAction(named: Text("Equal Split", tableName: "WorkspaceLayout")) { fraction = 0.5 }
    }
}

private struct CherriWorkspacePaneLayout: Layout {
    let mode: CherriWorkspaceDisplayMode
    let horizontal: Bool
    let fraction: Double

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        proposal.replacingUnspecifiedDimensions()
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard subviews.count == 3 else { return }
        guard mode == .both else {
            let full = ProposedViewSize(bounds.size)
            subviews[0].place(at: bounds.origin, anchor: .topLeading, proposal: full)
            subviews[1].place(at: bounds.origin, anchor: .topLeading, proposal: full)
            subviews[2].place(at: bounds.origin, anchor: .topLeading, proposal: .zero)
            return
        }

        let metrics = CherriWorkspaceSplitMetrics(
            extent: horizontal ? bounds.width : bounds.height, fraction: fraction, horizontal: horizontal
        )
        let divider = min(CherriWorkspaceSplitMetrics.dividerExtent, horizontal ? bounds.width : bounds.height)
        let codeSize = horizontal
            ? CGSize(width: metrics.codeExtent, height: bounds.height)
            : CGSize(width: bounds.width, height: metrics.codeExtent)
        let previewSize = horizontal
            ? CGSize(width: metrics.previewExtent, height: bounds.height)
            : CGSize(width: bounds.width, height: metrics.previewExtent)
        let dividerSize = horizontal
            ? CGSize(width: divider, height: bounds.height)
            : CGSize(width: bounds.width, height: divider)
        let previewOrigin = horizontal
            ? CGPoint(x: bounds.minX + metrics.codeExtent + divider, y: bounds.minY)
            : CGPoint(x: bounds.minX, y: bounds.minY + metrics.codeExtent + divider)
        let dividerOrigin = horizontal
            ? CGPoint(x: bounds.minX + metrics.codeExtent, y: bounds.minY)
            : CGPoint(x: bounds.minX, y: bounds.minY + metrics.codeExtent)

        subviews[0].place(at: bounds.origin, anchor: .topLeading, proposal: ProposedViewSize(codeSize))
        subviews[1].place(at: previewOrigin, anchor: .topLeading, proposal: ProposedViewSize(previewSize))
        subviews[2].place(at: dividerOrigin, anchor: .topLeading, proposal: ProposedViewSize(dividerSize))
    }
}
