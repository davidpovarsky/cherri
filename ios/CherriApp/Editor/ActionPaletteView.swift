import SwiftUI

struct ActionPaletteView: View {
    let actions: [CherriActionInfo]
    let onSelect: (CherriActionInfo) -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var query = ""

    var body: some View {
        NavigationStack {
            List(filteredActions) { action in
                Button {
                    onSelect(action)
                    dismiss()
                } label: {
                    VStack(alignment: .leading, spacing: 4) {
                        HStack(alignment: .center) {
                            NativeActionIcon(identifier: action.shortcutIdentifier ?? action.name)
                            Text(action.title?.isEmpty == false ? action.title! : action.name)
                                .font(.headline)
                                .foregroundStyle(.primary)
                            Spacer()
                            if action.compilerConstruct == true {
                                Text("Syntax")
                                    .font(.caption2)
                                    .foregroundStyle(.purple)
                            } else if action.macOnly == true {
                                Text("macOS")
                                    .font(.caption2)
                                    .foregroundStyle(.secondary)
                            } else if action.appIntent != nil {
                                Text("App Intent")
                                    .font(.caption2)
                                    .foregroundStyle(.blue)
                            }
                        }

                        Text(action.signature)
                            .font(.system(.caption, design: .monospaced))
                            .foregroundStyle(.secondary)
                            .lineLimit(2)

                        if action.insertionSnippet != "\(action.name)()" {
                            Text("Insert: \(action.insertionSnippet)")
                                .font(.system(.caption2, design: .monospaced))
                                .foregroundStyle(.blue)
                                .lineLimit(2)
                        }

                        if let description = action.description, !description.isEmpty {
                            Text(description)
                                .font(.caption)
                                .foregroundStyle(.secondary)
                                .lineLimit(2)
                        }

                        if let category = action.category, !category.isEmpty {
                            Text(categoryLabel(action, category: category))
                                .font(.caption2)
                                .foregroundStyle(.tertiary)
                        }
                    }
                    .contentShape(Rectangle())
                    .padding(.vertical, 3)
                }
                .accessibilityIdentifier("paletteAction_\(action.name)")
                .buttonStyle(.plain)
            }
            .accessibilityIdentifier("actionPaletteList")
            .overlay {
                if filteredActions.isEmpty {
                    ContentUnavailableView.search(text: query)
                }
            }
            .navigationTitle("Cherri Actions")
            .navigationBarTitleDisplayMode(.inline)
            .searchable(text: $query, placement: .navigationBarDrawer(displayMode: .always), prompt: "Action name or description")
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button("Done") { dismiss() }
                }
            }
        }
    }

    private var filteredActions: [CherriActionInfo] {
        let trimmed = query.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmed.isEmpty else { return actions }
        let needle = trimmed.lowercased()

        let matches = actions.filter { action in
            action.name.lowercased().contains(needle)
                || action.title?.lowercased().contains(needle) == true
                || action.description?.lowercased().contains(needle) == true
                || action.category?.lowercased().contains(needle) == true
                || action.subcategory?.lowercased().contains(needle) == true
                || action.appIntent?.name.lowercased().contains(needle) == true
                || action.appIntent?.appIntentIdentifier.lowercased().contains(needle) == true
        }
        // Exact action names stay first even when many descriptions match.
        return matches.filter { $0.name.lowercased() == needle }
            + matches.filter { $0.name.lowercased() != needle }
    }

    private func categoryLabel(_ action: CherriActionInfo, category: String) -> String {
        if let subcategory = action.subcategory, !subcategory.isEmpty {
            return "\(category) · \(subcategory)"
        }
        return category
    }
}
