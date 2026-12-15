import SwiftUI

struct NativeSourceParameterBrowser: View {
    let compiled: CompiledShortcut
    let regions: [NativeSourceExpressionIndex.Region]
    let onSave: (NativeSourceParameterEdit) throws -> Bool
    var direct: Bool = false

    @Environment(\.dismiss) private var dismiss
    @State private var query = ""
    @State private var undoGroupID = UUID()
    @State private var active: NativeSourceExpressionIndex.Region?
    @State private var publishedExpressions: [String: String] = [:]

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
                            Button(NativeSourceParameterText.text("Close")) { dismiss() }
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
                            Text(NativeSourceParameterText.location(context: region.context, line: region.line))
                                .font(.caption).foregroundStyle(.secondary)
                            Text(verbatim: expression(region))
                                .font(.system(.subheadline, design: .monospaced))
                                .foregroundStyle(.secondary).lineLimit(2)
                                .environment(\.layoutDirection, .leftToRight)
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("nativeSourceRegion_\(region.id)")
                }
            }
            .navigationTitle(NativeSourceParameterText.text("Script Parameters"))
            .searchable(text: $query, prompt: Text(NativeSourceParameterText.text("Search Parameters")))
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(NativeSourceParameterText.text("Done")) { dismiss() }
                }
            }
            .navigationDestination(item: $active) { region in
                expressionEditor(region)
            }
            }
        }
    }

    private func expressionEditor(_ region: NativeSourceExpressionIndex.Region) -> some View {
        let original = originalExpression(region)
        return NativeSourceExpressionView(title: region.label, original: original,
                                           initialDraft: expression(region),
                                           context: compiled.sourceRequest.source, offset: region.range.lowerBound,
                                           onChange: { updated, sourceDraft in
            if try onSave(NativeSourceParameterEdit(
                compilationID: compiled.id, region: region, expectedExpression: original, replacement: updated,
                origin: direct ? .nativeCard : .sourceBrowser, sourceDraft: sourceDraft,
                undoGroupID: undoGroupID
            )) {
                publishedExpressions[region.id] = updated
            }
        }, onFinish: { dismiss() })
    }

    private func expression(_ region: NativeSourceExpressionIndex.Region) -> String {
        publishedExpressions[region.id] ?? originalExpression(region)
    }

    private func originalExpression(_ region: NativeSourceExpressionIndex.Region) -> String {
        // Presentation follows acknowledged publications; edit authorization
        // stays anchored to this sheet's immutable compilation and byte range.
        String(decoding: Array(compiled.sourceRequest.source.utf8)[region.range], as: UTF8.self)
    }

    private func icon(_ source: String) -> String {
        if let value = NativeSourceCollection(source) {
            return value.kind == .dictionary ? "book.closed.fill" : "list.bullet"
        }
        return "function"
    }
}

/// A recursive, source-backed editor. Structured inputs and raw source drafts
/// publish through their original root range without waiting for Done or a
/// compilation. Incomplete raw input remains visible in both the field and code.
struct NativeSourceExpressionView: View {
    let title: String
    let original: String
    let context: String
    let offset: Int
    let onChange: (String, Bool) throws -> Void
    let onFinish: () -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var draft: String
    @State private var child: Child?
    @State private var error: String?
    @State private var showSource = false
    @State private var candidates: [NativeSourceVariableChoice] = []

    private struct Child: Identifiable {
        let id = UUID()
        let title: String
        let range: Range<Int>
        let parent: String
        let completion: NativeSourceExpressionIndex.CompletionContext
        var publishedParent: String?
    }

    init(title: String, original: String, initialDraft: String? = nil, context: String, offset: Int,
         onChange: @escaping (String, Bool) throws -> Void, onFinish: @escaping () -> Void) {
        self.title = title
        self.original = original
        self.context = context
        self.offset = offset
        self.onChange = onChange
        self.onFinish = onFinish
        _draft = State(initialValue: initialDraft ?? original)
    }

    private var collection: NativeSourceCollection? { NativeSourceCollection(draft) }
    private var changed: Bool { !draft.utf8.elementsEqual(original.utf8) }

    var body: some View {
        Form {
            if let collection {
                Section(NativeSourceParameterText.text(collection.kind == .dictionary ? "Dictionary" : "List")) {
                    ForEach(collection.rows) { row in
                        HStack(alignment: .center) {
                            if let key = row.key {
                                field(title: NativeSourceParameterText.text("Key"), range: key, value: collection.index.text(key))
                                Divider()
                            }
                            field(title: NativeSourceParameterText.text("Value"), range: row.value, value: collection.index.text(row.value))
                            Button(role: .destructive) {
                                attempt { try collection.checked(against: draft).removing(row) }
                            } label: {
                                Image(systemName: "minus.circle.fill")
                            }
                            .buttonStyle(.borderless)
                            .accessibilityLabel(NativeSourceParameterText.text("Remove item"))
                            .accessibilityValue(Text(verbatim: collection.index.text(row.key ?? row.value)))
                        }
                    }
                    Button(NativeSourceParameterText.text("Add Item"), systemImage: "plus.circle") {
                        attempt { try collection.checked(against: draft).appending() }
                    }
                    .accessibilityIdentifier("nativeSourceAddItem")
                }
            } else {
                Section(NativeSourceParameterText.text("Value")) {
                    scalarField
                    if !candidates.isEmpty {
                        Menu {
                            ForEach(candidates) { choice in
                                Button(choice.name) { updateDraft(choice.name) }
                            }
                        } label: {
                            Label(NativeSourceParameterText.text("Use Variable"), systemImage: "function")
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .contentShape(Rectangle())
                        }
                        .accessibilityIdentifier("nativeSourceVariables")
                    }
                    Menu {
                        Button(NativeSourceParameterText.text("Text")) { updateDraft("\"\"") }
                        Button(NativeSourceParameterText.text("Number")) { updateDraft("0") }
                        Button(NativeSourceParameterText.text("Boolean")) { updateDraft("false") }
                        Button(NativeSourceParameterText.text("List")) { updateDraft("[]") }
                        Button(NativeSourceParameterText.text("Dictionary")) { updateDraft("{}") }
                        Button(NativeSourceParameterText.text("Expression")) { showSource = true }
                    } label: {
                        Label(NativeSourceParameterText.text("Change Type"), systemImage: "arrow.left.arrow.right")
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .contentShape(Rectangle())
                    }
                    .accessibilityIdentifier("nativeSourceChangeType")
                }
            }
            DisclosureGroup(NativeSourceParameterText.text("Source Expression"), isExpanded: $showSource) {
                TextEditor(text: liveDraft)
                    .font(.system(.body, design: .monospaced))
                    .frame(minHeight: 120)
                    .autocorrectionDisabled()
                    .textInputAutocapitalization(.never)
                    .environment(\.layoutDirection, .leftToRight)
                    .accessibilityLabel(NativeSourceParameterText.text("Source Expression"))
                    .accessibilityHint(NativeSourceParameterText.text("Edit the Cherri expression directly"))
                    .accessibilityIdentifier("nativeSourceExpression")
            }
            if let error {
                Section {
                    Label(error, systemImage: "exclamationmark.circle")
                        .foregroundStyle(.red)
                }
            }
        }
        .navigationTitle(title)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .confirmationAction) {
                Button {
                    save()
                } label: {
                    Text(NativeSourceParameterText.text("Done"))
                }
                .disabled(!changed || draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                .accessibilityLabel(NativeSourceParameterText.text("Done"))
                .accessibilityIdentifier("nativeSourceSave")
            }
        }
        .sheet(item: $child) { item in
            NavigationStack {
                NativeSourceExpressionView(title: item.title,
                    original: String(decoding: Array(item.parent.utf8)[item.range], as: UTF8.self),
                    context: item.completion.source, offset: item.completion.offset,
                    onChange: { value, sourceDraft in
                    guard let active = child, active.id == item.id,
                          draft.utf8.elementsEqual((active.publishedParent ?? item.parent).utf8) else {
                        throw NativeSourceExpressionIndex.Failure.stale
                    }
                    // Each nested value is anchored to the parent's original
                    // range; earlier publications may have changed its length.
                    let updated = try NativeSourceExpressionIndex.replacing(
                        item.parent, range: item.range, with: value
                    )
                    try onChange(updated, sourceDraft)
                    draft = updated
                    error = nil
                    child?.publishedParent = updated
                }, onFinish: { child = nil })
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) {
                        Button(NativeSourceParameterText.text("Close")) { child = nil }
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
            candidates = NativeSourceVariableChoice.choices(from: values)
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
                self.error = message(for: error)
            }
        } label: {
            Text(verbatim: value)
                .font(.system(.subheadline, design: .monospaced))
                .lineLimit(2)
                .foregroundStyle(.tint)
                .frame(maxWidth: .infinity, alignment: .leading)
                .environment(\.layoutDirection, .leftToRight)
        }
        .buttonStyle(.borderless)
        .accessibilityLabel(NativeSourceParameterText.field(title: title, value: value))
        .accessibilityHint(NativeSourceParameterText.text("Opens the value editor"))
    }

    @ViewBuilder
    private var scalarField: some View {
        if draft == "true" || draft == "false" {
            Toggle(NativeSourceParameterText.text("Enabled"), isOn: Binding(get: { draft == "true" }, set: { updateDraft($0 ? "true" : "false") }))
        } else if let text = plainString(draft) {
            TextField(NativeSourceParameterText.text("Text"), text: Binding(get: { plainString(draft) ?? text },
                                            set: { updateDraft(NativeSourceExpressionIndex.quoted($0)) }), axis: .vertical)
                .accessibilityIdentifier("nativeSourceScalarInput")
        } else {
            TextField(NativeSourceParameterText.text("Expression"), text: liveDraft, axis: .vertical)
                .accessibilityIdentifier("nativeSourceScalarInput")
                .font(.system(.body, design: .monospaced))
                .autocorrectionDisabled()
                .textInputAutocapitalization(.never)
                .environment(\.layoutDirection, .leftToRight)
        }
    }

    private func plainString(_ source: String) -> String? {
        guard source.hasPrefix("\""), source.hasSuffix("\""), !source.hasPrefix("\"\"\""),
              let object = try? JSONSerialization.jsonObject(with: Data(source.utf8), options: .fragmentsAllowed) else { return nil }
        return object as? String
    }

    private func attempt(_ update: () throws -> String) {
        do { updateDraft(try update()) }
        catch { self.error = message(for: error) }
    }

    private func message(for error: Error) -> String {
        // Only known editor-interface failures are translated. Preserve full
        // compiler diagnostics and user-authored content without substitution.
        guard error is NativeSourceExpressionIndex.Failure else { return error.localizedDescription }
        return NativeSourceParameterText.text(error.localizedDescription)
    }

    private var liveDraft: Binding<String> {
        Binding(get: { draft }, set: { updateDraft($0, sourceDraft: true) })
    }

    private func updateDraft(_ updated: String, sourceDraft: Bool = false) {
        guard !draft.utf8.elementsEqual(updated.utf8) else { return }
        draft = updated
        do {
            try onChange(updated, sourceDraft)
            // The raw draft has already reached the document. Show the parser
            // issue locally while its derived preview remains unavailable.
            if sourceDraft { try NativeSourceParameterTransaction.validateImmediately(updated) }
            error = nil
        } catch {
            self.error = message(for: error)
        }
    }

    private func save() {
        do {
            try onChange(draft, false)
            error = nil
            onFinish()
        } catch {
            self.error = message(for: error)
        }
    }
}
