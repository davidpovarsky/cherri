import SwiftUI

struct NativeSourceParameterBrowser: View {
    let compiled: CompiledShortcut
    let regions: [NativeSourceExpressionIndex.Region]
    let onSave: (NativeSourceParameterEdit) async throws -> Bool
    var direct: Bool = false

    @Environment(\.dismiss) private var dismiss
    @State private var query = ""
    @State private var active: NativeSourceExpressionIndex.Region?

    private var filtered: [NativeSourceExpressionIndex.Region] {
        regions.filter {
            query.isEmpty || "\($0.context) \($0.label) \($0.line)".localizedCaseInsensitiveContains(query)
        }
    }

    var body: some View {
        NavigationStack {
            if direct, regions.count == 1, let region = regions.first {
                expressionEditor(region)
                    .toolbar {
                        ToolbarItem(placement: .cancellationAction) {
                            Button("Cancel") { dismiss() }
                        }
                    }
            } else {
            List {
                if filtered.isEmpty {
                    ContentUnavailableView.search(text: query)
                }
                ForEach(filtered) { region in
                    Button {
                        active = region
                    } label: {
                        VStack(alignment: .leading, spacing: 5) {
                            Label(region.label, systemImage: icon(expression(region)))
                                .font(.headline)
                            Text("\(region.context) · Line \(region.line)")
                                .font(.caption).foregroundStyle(.secondary)
                            Text(expression(region))
                                .font(.system(.subheadline, design: .monospaced))
                                .foregroundStyle(.secondary).lineLimit(2)
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("nativeSourceRegion_\(region.id)")
                }
            }
            .navigationTitle("Script Parameters")
            .searchable(text: $query)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Done") { dismiss() }
                }
            }
            .navigationDestination(item: $active) { region in
                expressionEditor(region)
            }
            }
        }
    }

    private func expressionEditor(_ region: NativeSourceExpressionIndex.Region) -> some View {
        let original = expression(region)
        return NativeSourceExpressionView(title: region.label, original: original,
                                           context: compiled.sourceRequest.source, offset: region.range.lowerBound) { updated in
            let published = try await onSave(NativeSourceParameterEdit(
                compilationID: compiled.id, region: region, expectedExpression: original, replacement: updated
            ))
            guard published else { throw NativeSourceExpressionIndex.Failure.stale }
            dismiss()
        }
    }

    private func expression(_ region: NativeSourceExpressionIndex.Region) -> String {
        String(decoding: Array(compiled.sourceRequest.source.utf8)[region.range], as: UTF8.self)
    }

    private func icon(_ source: String) -> String {
        if let value = NativeSourceCollection(source) {
            return value.kind == .dictionary ? "book.closed.fill" : "list.bullet"
        }
        return "function"
    }
}

/// A recursive, source-backed draft. Every row operates on byte ranges in
/// the current expression. The parent document is untouched until Done.
struct NativeSourceExpressionView: View {
    let title: String
    let original: String
    let context: String
    let offset: Int
    let onSave: (String) async throws -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var draft: String
    @State private var child: Child?
    @State private var error: String?
    @State private var validating = false
    @State private var showSource = false
    @State private var candidates: [NativeSourceVariableChoice] = []
    @State private var saveTask: Task<Void, Never>?

    private struct Child: Identifiable {
        let id = UUID()
        let title: String
        let range: Range<Int>
        let parent: String
        let completion: NativeSourceExpressionIndex.CompletionContext
    }

    init(title: String, original: String, context: String, offset: Int, onSave: @escaping (String) async throws -> Void) {
        self.title = title
        self.original = original
        self.context = context
        self.offset = offset
        self.onSave = onSave
        _draft = State(initialValue: original)
    }

    private var collection: NativeSourceCollection? { NativeSourceCollection(draft) }
    private var changed: Bool { !draft.utf8.elementsEqual(original.utf8) }

    var body: some View {
        Form {
            if let collection {
                Section(collection.kind == .dictionary ? "Dictionary" : "List") {
                    ForEach(collection.rows) { row in
                        HStack(alignment: .center) {
                            if let key = row.key {
                                field(title: "Key", range: key, value: collection.index.text(key))
                                Divider()
                            }
                            field(title: "Value", range: row.value, value: collection.index.text(row.value))
                            Button(role: .destructive) {
                                attempt { try collection.removing(row) }
                            } label: {
                                Image(systemName: "minus.circle.fill")
                            }
                            .buttonStyle(.borderless)
                            .accessibilityLabel("Remove item")
                        }
                    }
                    Button("Add Item", systemImage: "plus.circle") {
                        attempt { try collection.appending() }
                    }
                    .accessibilityIdentifier("nativeSourceAddItem")
                }
            } else {
                Section("Value") {
                    scalarField
                    if !candidates.isEmpty {
                        Menu("Use Variable", systemImage: "function") {
                            ForEach(candidates) { choice in
                                Button(choice.name) { draft = choice.name }
                            }
                        }
                    }
                    Menu("Change Type", systemImage: "arrow.left.arrow.right") {
                        Button("Text") { draft = "\"\"" }
                        Button("Number") { draft = "0" }
                        Button("Boolean") { draft = "false" }
                        Button("List") { draft = "[]" }
                        Button("Dictionary") { draft = "{}" }
                        Button("Expression") { showSource = true }
                    }
                }
            }
            DisclosureGroup("Source Expression", isExpanded: $showSource) {
                TextEditor(text: $draft)
                    .font(.system(.body, design: .monospaced))
                    .frame(minHeight: 120)
                    .autocorrectionDisabled()
                    .textInputAutocapitalization(.never)
                    .accessibilityIdentifier("nativeSourceExpression")
            }
            if let error {
                Section {
                    Label(error, systemImage: "exclamationmark.circle")
                        .foregroundStyle(.red)
                }
            }
        }
        .disabled(validating)
        .interactiveDismissDisabled(validating)
        .onDisappear { saveTask?.cancel() }
        .navigationTitle(title)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .confirmationAction) {
                Button {
                    save()
                } label: {
                    if validating { ProgressView() }
                    else { Text("Done") }
                }
                .disabled(validating || !changed || draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                .accessibilityIdentifier("nativeSourceSave")
            }
        }
        .sheet(item: $child) { item in
            NavigationStack {
                NativeSourceExpressionView(title: item.title,
                    original: String(decoding: Array(item.parent.utf8)[item.range], as: UTF8.self),
                    context: item.completion.source, offset: item.completion.offset) { value in
                    guard child?.id == item.id, draft.utf8.elementsEqual(item.parent.utf8) else {
                        throw NativeSourceExpressionIndex.Failure.stale
                    }
                    try await NativeSourceParameterTransaction.validate(value)
                    guard child?.id == item.id, draft.utf8.elementsEqual(item.parent.utf8),
                          let current = NativeSourceCollection(draft) else {
                        throw NativeSourceExpressionIndex.Failure.stale
                    }
                    draft = try current.replacing(item.range, with: value)
                    error = nil
                    child = nil
                }
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) {
                        Button("Cancel") { child = nil }
                    }
                }
            }
        }
        .task {
            // Use the compiler's contextual completion service rather than
            // guessing scope or inventing variable names.
            guard offset >= 0, offset <= context.utf8.count,
                  let prefix = String(bytes: Array(context.utf8).prefix(offset), encoding: .utf8) else { return }
            let lines = prefix.components(separatedBy: "\n")
            let line = lines.count
            let col = (lines.last ?? "").utf16.count + 1
            let values = (try? await CherriCompiler.complete(source: context, line: line, column: col)) ?? []
            guard !Task.isCancelled else { return }
            // LSP CompletionItemKind: variable=6, field=5, constant=21.
            candidates = NativeSourceVariableChoice.choices(
                from: values.filter { [5,6,21].contains($0.kind) }.map(\.label)
            )
        }
    }

    private func field(title: String, range: Range<Int>, value: String) -> some View {
        Button {
            do {
                let completion = try NativeSourceExpressionIndex.completionContext(
                    context, offset: offset, original: original, draft: draft, selection: range
                )
                child = Child(title: title, range: range, parent: draft, completion: completion)
                error = nil
            } catch {
                self.error = error.localizedDescription
            }
        } label: {
            Text(value)
                .font(.system(.subheadline, design: .monospaced))
                .lineLimit(2)
                .foregroundStyle(.tint)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
        .buttonStyle(.borderless)
        .accessibilityLabel("\(title): \(value)")
    }

    @ViewBuilder
    private var scalarField: some View {
        if draft == "true" || draft == "false" {
            Toggle("Enabled", isOn: Binding(get: { draft == "true" }, set: { draft = $0 ? "true" : "false" }))
        } else if let text = plainString(draft) {
            TextField("Text", text: Binding(get: { plainString(draft) ?? text },
                                            set: { draft = NativeSourceExpressionIndex.quoted($0) }), axis: .vertical)
                .accessibilityIdentifier("nativeSourceScalarInput")
        } else {
            TextField("Expression", text: $draft, axis: .vertical)
                .accessibilityIdentifier("nativeSourceScalarInput")
                .font(.system(.body, design: .monospaced))
                .autocorrectionDisabled()
                .textInputAutocapitalization(.never)
        }
    }

    private func plainString(_ source: String) -> String? {
        guard source.hasPrefix("\""), source.hasSuffix("\""), !source.hasPrefix("\"\"\""),
              let object = try? JSONSerialization.jsonObject(with: Data(source.utf8), options: .fragmentsAllowed) else { return nil }
        return object as? String
    }

    private func attempt(_ update: () throws -> String) {
        do { draft = try update(); error = nil }
        catch { self.error = error.localizedDescription }
    }

    private func save() {
        let candidate = draft
        validating = true
        error = nil
        saveTask = Task { @MainActor in
            defer { validating = false; saveTask = nil }
            do {
                guard !Task.isCancelled, draft.utf8.elementsEqual(candidate.utf8) else { return }
                try await onSave(candidate)
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}
