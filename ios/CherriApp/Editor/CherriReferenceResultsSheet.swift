import CodeEditorView
import LanguageSupport
import SwiftUI

struct CherriReferenceResultsSheet: View {
    let search: CherriReferenceSearch
    let onCurrentSelection: (CherriReferenceTarget) -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var query = ""
    @State private var includeDeclarations = true
    @State private var importedTarget: CherriReferenceTarget?
    @State private var failure: String?
    @State private var selectionTask: Task<Void, Never>?
    @State private var isSelecting = false

    private func visibleTargets(in document: CherriReferenceDocument) -> [CherriReferenceTarget] {
        search.targets.filter {
            $0.document.uri == document.uri && (includeDeclarations || !$0.location.declaration)
                && (query.isEmpty || $0.location.name.localizedCaseInsensitiveContains(query)
                    || $0.linePreview.localizedCaseInsensitiveContains(query)
                    || document.displayPath.localizedCaseInsensitiveContains(query))
        }
    }

    var body: some View {
        NavigationStack {
            List {
                Section {
                    Toggle(CherriReferenceText.value("declarations", "Include declarations"),
                           isOn: $includeDeclarations)
                        .accessibilityIdentifier("referenceIncludeDeclarations")
                    Text(CherriReferenceText.value("scope",
                        "Searches this source and its authorized imports."))
                        .font(.caption).foregroundStyle(.secondary)
                    if isSelecting { ProgressView() }
                    if let failure {
                        Text(failure).foregroundStyle(.red)
                            .accessibilityIdentifier("referenceFailure")
                    }
                    if search.targets.isEmpty {
                        Text(CherriReferenceText.value("empty", "No references found."))
                            .accessibilityIdentifier("referenceEmpty")
                    }
                }
                ForEach(search.documents) { document in
                    let targets = visibleTargets(in: document)
                    if !targets.isEmpty {
                        Section {
                            ForEach(targets) { target in
                                Button { select(target) } label: {
                                    CherriReferenceRow(target: target)
                                }
                                .disabled(isSelecting)
                                .accessibilityIdentifier("referenceResult_\(search.targets.firstIndex(where: { $0.id == target.id }) ?? -1)")
                            }
                        } header: {
                            Text(document.displayName)
                        } footer: {
                            Text(document.displayPath).textSelection(.enabled)
                        }
                    }
                }
            }
            .navigationTitle(CherriReferenceText.action)
            .searchable(text: $query,
                        prompt: Text(CherriReferenceText.value("filter", "Filter references")))
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(CherriReferenceText.value("done", "Done")) { dismiss() }
                        .accessibilityIdentifier("referenceDismiss")
                }
            }
            .sheet(item: $importedTarget) { target in
                CherriImportedReferenceSourceView(target: target)
            }
        }
        .onDisappear { selectionTask?.cancel() }
    }

    private func select(_ target: CherriReferenceTarget) {
        guard !isSelecting else { return }
        failure = nil
        isSelecting = true
        selectionTask = Task { @MainActor in
            defer { isSelecting = false }
            do {
                let verified = try await CherriNativeLanguageDocuments.shared.refreshed(target, in: search)
                guard !Task.isCancelled else { return }
                if verified.document.uri.utf8.elementsEqual(search.registration.uri.utf8) {
                    onCurrentSelection(verified)
                } else {
                    importedTarget = verified
                }
            } catch {
                guard !Task.isCancelled else { return }
                failure = error.localizedDescription
                CherriSourceNavigation.announce(error.localizedDescription)
            }
        }
    }
}

private struct CherriReferenceRow: View {
    let target: CherriReferenceTarget
    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack {
                Text(target.location.name).font(.headline)
                Spacer()
                Text(target.location.declaration
                    ? CherriReferenceText.value("declaration", "Declaration")
                    : CherriReferenceText.value("usage", "Usage"))
                    .font(.caption).foregroundStyle(.secondary)
                Text("\(target.location.range.start.line + 1):\(target.location.range.start.character + 1)")
                    .font(.caption.monospacedDigit()).foregroundStyle(.secondary)
            }
            Text(target.linePreview).font(.system(.caption, design: .monospaced))
                .lineLimit(3).foregroundStyle(.secondary)
        }
        .accessibilityElement(children: .combine)
    }
}

/// Displays the resolver's exact imported source using the same pinned native
/// CodeEditor as the workspace. Only editing is disabled; selection, VoiceOver,
/// keyboard navigation and native source-range revealing remain available.
private struct CherriImportedReferenceSourceView: View {
    let target: CherriReferenceTarget
    @Environment(\.dismiss) private var dismiss
    @Environment(\.colorScheme) private var colorScheme
    @State private var position = CodeEditor.Position()
    @State private var navigation: CherriSourceNavigation?
    @State private var revealFailure: String?

    var body: some View {
        NavigationStack {
            VStack(spacing: 0) {
                Text(CherriReferenceText.value("importedSource", "Imported source · Read only"))
                    .font(.caption).foregroundStyle(.secondary).padding(8)
                if let revealFailure {
                    Text(revealFailure).font(.caption).foregroundStyle(.red)
                }
                CodeEditor(text: .constant(target.document.text), position: $position,
                    messages: .constant([]), language: .cherri(),
                    layout: CodeEditor.LayoutConfiguration(showMinimap: false, wrapText: true))
                    .environment(\.codeEditorTheme,
                                 colorScheme == .dark ? Theme.defaultDark : Theme.defaultLight)
                    .environment(\.codeEditorNativeViewObserver, { view, attached in
                        if attached { view.isEditable = false }
                    })
                    .accessibilityIdentifier("referenceSourceEditor")
                    .background {
                        CherriSourceNavigationReveal(navigation: navigation,
                                                     source: target.document.text) { _, revealed in
                            if !revealed { revealFailure = CherriEditorNavigationText.revealFailed }
                        }
                        .frame(width: 0, height: 0).accessibilityHidden(true)
                    }
            }
            .navigationTitle(target.document.displayName)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(CherriReferenceText.value("done", "Done")) { dismiss() }
                        .accessibilityIdentifier("referenceSourceDismiss")
                }
            }
            .onAppear {
                guard navigation == nil else { return }
                navigation = target.navigation
                position.selections = [target.selection]
            }
        }
    }
}
