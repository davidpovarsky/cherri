import SwiftUI

/// SwiftUI layout wraps literal text and magic-variable chips, with no WebView.
struct NativeReferenceFlow: Layout {
    var spacing: CGFloat = 5

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let width = proposal.width ?? .infinity
        let result = positions(width: width, subviews: subviews)
        return CGSize(width: width.isFinite ? width : result.size.width, height: result.size.height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let result = positions(width: bounds.width, subviews: subviews)
        for (i, point) in result.points.enumerated() {
            subviews[i].place(at: CGPoint(x: bounds.minX + point.x, y: bounds.minY + point.y),
                              anchor: .topLeading, proposal: ProposedViewSize(result.sizes[i]))
        }
    }

    private func positions(width: CGFloat, subviews: Subviews) -> (points: [CGPoint], sizes: [CGSize], size: CGSize) {
        var points: [CGPoint] = [], sizes: [CGSize] = []
        var x: CGFloat = 0, y: CGFloat = 0, row: CGFloat = 0, maxX: CGFloat = 0
        for child in subviews {
            let ideal = child.sizeThatFits(.unspecified)
            let size = ideal.width > width ? child.sizeThatFits(ProposedViewSize(width: width, height: nil)) : ideal
            if x > 0, x + size.width > width { x = 0; y += row + spacing; row = 0 }
            points.append(CGPoint(x: x, y: y))
            sizes.append(size)
            maxX = max(maxX, x + size.width)
            row = max(row, size.height)
            x += size.width + spacing
        }
        return (points, sizes, CGSize(width: maxX, height: y + row))
    }
}

struct NativeRichValueView: View {
    let value: NativeRichValue
    let onJump: (Int) -> Void
    var onEdit: (() -> Void)?
    @State private var selected: Selection?

    private struct Selection: Identifiable {
        let id = UUID()
        let reference: NativeRichReference
    }

    var body: some View {
        NativeReferenceFlow() {
            ForEach(Array(value.segments.enumerated()), id: \.offset) { _, segment in
                switch segment {
                case .text(let string):
                    Text(string).textSelection(.enabled)
                case .reference(let reference):
                    Button {
                        selected = Selection(reference: reference)
                    } label: {
                        HStack(spacing: 4) {
                            if let identifier = reference.producerIdentifier {
                                NativeActionIcon(identifier: identifier, size: 18)
                            } else {
                                NativeReferenceGlyph(icon: reference.icon)
                            }
                            Text(reference.title)
                                .foregroundStyle(.tint)
                                .font(.subheadline)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                        .padding(.horizontal, 6)
                        .padding(.vertical, 4)
                        .background(Color.accentColor.opacity(0.09), in: RoundedRectangle(cornerRadius: 6))
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(reference.title)
                    .accessibilityValue(NativeRichVariableText.typeValue(reference.type))
                    .accessibilityHint(NativeRichVariableText.text("Shows details, properties, and available actions for this variable."))
                    .accessibilityIdentifier("nativeVariableReference")
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .popover(item: $selected) { item in
            NavigationStack {
                Form {
                    if item.reference.producerIndex != nil || onEdit != nil {
                        Section {
                            if let index = item.reference.producerIndex {
                                Button(NativeRichVariableText.text("Show Producing Action"), systemImage: "arrow.turn.down.right") {
                                    selected = nil
                                    onJump(index)
                                }
                                .accessibilityIdentifier("nativeVariableJump")
                                .accessibilityHint(NativeRichVariableText.text("Moves to the action that produced this value."))
                            }
                            if let onEdit {
                                Button(NativeRichVariableText.text("Edit Source Expression"), systemImage: "curlybraces") {
                                    selected = nil
                                    onEdit()
                                }
                                .accessibilityIdentifier("nativeVariableEditSource")
                                .accessibilityHint(NativeRichVariableText.text("Opens the corresponding source expression for editing."))
                            }
                        }
                    }
                    Section {
                        Label(item.reference.title, systemImage: "function")
                        LabeledContent(NativeRichVariableText.text("Type"), value: item.reference.type)
                        if let uuid = item.reference.outputUUID {
                            DisclosureGroup(NativeRichVariableText.text("Reference Details")) {
                                Text(uuid).font(.caption.monospaced()).textSelection(.enabled)
                                    .environment(\.layoutDirection, .leftToRight)
                                    .accessibilityHint(NativeRichVariableText.text("The exact identifier stored in this reference."))
                                    .accessibilityIdentifier("nativeVariableUUID")
                            }
                        }
                    }
                    if !item.reference.modifiers.isEmpty {
                        Section(NativeRichVariableText.text("Properties")) {
                            ForEach(Array(item.reference.modifiers.enumerated()), id: \.offset) { _, value in
                                Text(value)
                            }
                        }
                    }

                }
                .navigationTitle(NativeRichVariableText.text("Variable"))
                .navigationBarTitleDisplayMode(.inline)
                .toolbar {
                    ToolbarItem(placement: .confirmationAction) {
                        Button(NativeRichVariableText.text("Done")) { selected = nil }
                            .accessibilityIdentifier("nativeVariableDone")
                    }
                }
            }
            .frame(minWidth: 300, idealWidth: 340, minHeight: 220, idealHeight: 370)
            .presentationCompactAdaptation(.sheet)
        }
    }
}

private struct NativeReferenceGlyph: View {
    let icon: String
    var body: some View {
        Group {
            if NativeActionIcon.hasExportedIcon(icon) {
                Image("cherri-icon-\(icon)")
                    .renderingMode(.template).resizable().scaledToFit()
            } else {
                Image(systemName: systemSymbol)
                    .resizable().scaledToFit()
            }
        }
        .frame(width: 12, height: 12)
        .foregroundStyle(.tint)
        .accessibilityHidden(true)
    }

    // Drawing fallback for glyphs absent from the existing asset export;
    // names, labels and selected icons still come from shared metadata.
    private var systemSymbol: String {
        switch icon {
        case "layers_fill": return "square.3.layers.3d"
        case "doc_on_clipboard": return "clipboard"
        case "text_bubble": return "text.bubble"
        case "wand_stars": return "wand.and.stars"
        case "f_cursive": return "function"
        default: return icon.replacingOccurrences(of: "_", with: ".")
        }
    }
}
