import SwiftUI

struct DocumentationSearchView: View {
    @Environment(\.dismiss) private var dismiss
    @State private var query = ""
    @State private var includeMigration = false
    @State private var index: DocumentationIndex?
    @State private var loadError: String?

    private var results: [DocumentationSection] {
        index?.search(query, includeMigration: includeMigration) ?? []
    }

    var body: some View {
        NavigationStack {
            Group {
                if let index {
                    VStack(spacing: 0) {
                        HStack {
                            Text(DocumentationText.text("Include migration reference"))
                            Spacer()
                            // Keep the native switch's interaction area separate from the row label.
                            Toggle(DocumentationText.text("Include migration reference"), isOn: $includeMigration)
                                .labelsHidden()
                                .toggleStyle(.switch)
                                .fixedSize()
                                .accessibilityHint(DocumentationText.text("Includes historical examples in search results."))
                                .accessibilityIdentifier("docsMigrationToggle")
                        }
                        .font(.subheadline)
                        .padding(.horizontal)
                        .padding(.vertical, 8)
                        List {
                            Section {
                                ForEach(results) { section in
                                    NavigationLink {
                                        DocumentationSectionView(section: section)
                                    } label: {
                                        VStack(alignment: .leading, spacing: 4) {
                                            Text(section.title)
                                            Text(section.documentTitle)
                                                .font(.caption)
                                                .foregroundStyle(.secondary)
                                        }
                                    }
                                    .accessibilityElement(children: .ignore)
                                    .accessibilityLabel(Text(section.title + ", " + section.documentTitle))
                                    // Grouping the row must retain its actionable navigation role.
                                    .accessibilityAddTraits(.isButton)
                                    .accessibilityHint(DocumentationText.text("Opens this documentation section."))
                                    .accessibilityIdentifier("docsResult_" + section.id)
                                }
                            } footer: {
                                Text(DocumentationText.offlineSummary(version: index.languageVersion))
                            }
                        }
                        // A new query starts at its highest-ranked result, rather
                        // than retaining a row anchor from the previous result set.
                        .id(query)
                        .overlay {
                            if results.isEmpty {
                                ContentUnavailableView.search(text: query)
                                    .accessibilityIdentifier("docsNoResults")
                            }
                        }
                    }
                } else if let loadError {
                    ContentUnavailableView(DocumentationText.text("Documentation Unavailable"),
                                           systemImage: "doc.text.magnifyingglass",
                                           description: Text(loadError))
                        .accessibilityIdentifier("docsLoadError")
                } else {
                    ProgressView(DocumentationText.text("Loading documentation…"))
                }
            }
            .navigationTitle(DocumentationText.text("Documentation"))
            .navigationBarTitleDisplayMode(.inline)
            .searchable(text: $query, placement: .navigationBarDrawer(displayMode: .always),
                        prompt: Text(DocumentationText.text("Search current documentation")))
            .textInputAutocapitalization(.never)
            .autocorrectionDisabled()
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button(DocumentationText.text("Done")) { dismiss() }
                        .accessibilityHint(DocumentationText.text("Closes documentation and returns to the editor."))
                        .accessibilityIdentifier("docsDoneButton")
                }
            }
            // Keep the sheet's dismissal action available while search is active.
            .modifier(DocumentationSearchToolbarVisibility())
            .task {
                guard index == nil && loadError == nil else { return }
                do {
                    let loaded = try await Task.detached(priority: .userInitiated) {
                        try DocumentationIndex.load()
                    }.value
                    try Task.checkCancellation()
                    index = loaded
                } catch is CancellationError {
                    return
                } catch {
                    loadError = DocumentationText.errorDescription(error)
                }
            }
        }
    }
}

private struct DocumentationSearchToolbarVisibility: ViewModifier {
    @ViewBuilder
    func body(content: Content) -> some View {
        if #available(iOS 17.1, *) {
            content.searchPresentationToolbarBehavior(.avoidHidingContent)
        } else {
            content
        }
    }
}

private struct DocumentationSectionView: View {
    let section: DocumentationSection

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                Text(section.documentTitle)
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
                Text(section.title)
                    .font(.title2.bold())
                    .accessibilityIdentifier("docsSectionTitle")
                if section.migrationOnly {
                    Label(DocumentationText.text("Migration reference"), systemImage: "arrow.triangle.branch")
                        .font(.subheadline)
                        .foregroundStyle(.secondary)
                }
                ForEach(Array(section.blocks.enumerated()), id: \.offset) { _, block in
                    if block.kind == "code" {
                        VStack(alignment: .leading, spacing: 6) {
                            if block.language == "cherri-legacy" {
                                Text(DocumentationText.text("Legacy example · Migration only"))
                                    .font(.caption.bold())
                            }
                            ScrollView(.horizontal) {
                                Text(verbatim: block.text)
                                    .font(.system(.body, design: .monospaced))
                                    .fixedSize(horizontal: true, vertical: false)
                                    .textSelection(.enabled)
                                    .padding(12)
                            }
                            .environment(\.layoutDirection, .leftToRight)
                            .background(.quaternary, in: RoundedRectangle(cornerRadius: 10))
                        }
                    } else {
                        Text(prose(block.text))
                            .textSelection(.enabled)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                }
            }
            .padding()
        }
        .navigationTitle(section.title)
        .navigationBarTitleDisplayMode(.inline)
        .accessibilityIdentifier("docsSectionReader")
    }

    private func prose(_ text: String) -> AttributedString {
        (try? AttributedString(markdown: text,
                               options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace)))
            ?? AttributedString(text)
    }
}
