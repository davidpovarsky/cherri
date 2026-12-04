import SwiftUI
import SwiftShortcuts
import CoreFoundation

/// Native preview stage: all compiled action indices and markers are preserved.
/// Scalar edits are sent through the existing source-edit transaction.
struct NativeShortcutPreview: View {
    let compiled: CompiledShortcut
    let catalog: [CherriActionInfo]
    let onEdit: (ShortcutPreviewEdit) -> Void
    var onStructureEdit: (NativeStructureOperation) -> Void = { _ in }
    var onSourceParameterEdit: (NativeSourceParameterEdit) async throws -> Bool = { _ in false }

    private struct SourceSelection: Identifiable {
        let id = UUID()
        let compiled: CompiledShortcut
        let regions: [NativeSourceExpressionIndex.Region]
        var direct = false
    }
    @State private var sourceSelection: SourceSelection?

    @State private var selection: ParameterSelection?
    @State private var pendingStructureEdit: NativeStructureOperation?
    @State private var pendingStructureCompilationID: UUID?
    @State private var showStructureConfirmation = false
    @State private var structureError: String?
    private let presentation = NativeShortcutPresentation.bundled

    private struct ParameterSelection: Identifiable {
        let id = UUID()
        let actionIndex: Int
        let key: String
        let label: String
        let value: ShortcutPreviewValue
    }

    var body: some View {
        if let actions = try? NativeShortcutAction.decode(compiled.plist) {
            let planner = try? NativeShortcutStructureEditor(compiled: compiled)
            let sourceRegions = NativeSourceParameterTransaction.regions(compiled: compiled, catalog: catalog)
            let mapped = NativeSourceParameterTransaction.mappedRegions(compiled: compiled, all: sourceRegions, actions: actions)
            let referenceContext = NativeRichValue.Context(actions: actions)
            ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(spacing: 10) {
                    if !sourceRegions.isEmpty {
                        Button {
                            sourceSelection = .init(compiled: compiled, regions: sourceRegions)
                        } label: {
                            Label("Script Parameters", systemImage: "slider.horizontal.3")
                                .frame(maxWidth: .infinity)
                        }
                        .modifier(CherriEditorControlStyle())
                        .accessibilityIdentifier("nativeSourceParameters")
                    }
                    ForEach(actions) { action in
                        card(action, planner: planner, mapped: mapped[action.id] ?? [],
                             referenceContext: referenceContext, onJump: { index in
                                withAnimation { proxy.scrollTo(index, anchor: .center) }
                             })
                            .id(action.id)
                            .modifier(NativeStructureDropTarget(
                                compilationID: compiled.id, index: action.id,
                                enabled: planner?.canEdit(action.id) == true,
                                receive: { requestStructureEdit($0, planner: planner) }
                            ))
                            .padding(.leading, CGFloat(min(action.depth, 5)) * 15)
                    }
                }
                .padding(16)
            }
            .background(.quaternary.opacity(0.15))
            .accessibilityIdentifier("nativeShortcutPreview")
            }
            .sheet(item: $sourceSelection) { item in
                NativeSourceParameterBrowser(compiled: item.compiled, regions: item.regions,
                                             onSave: onSourceParameterEdit, direct: item.direct)
            }
            .sheet(item: $selection) { item in
                NativeParameterEditor(label: item.label, value: item.value) { value in
                    onEdit(.actionParameter(actionIndex: item.actionIndex, key: item.key, value: value))
                }
            }
            .alert("Confirm shortcut edit", isPresented: $showStructureConfirmation) {
                Button("Cancel", role: .cancel) {
                    pendingStructureEdit = nil
                    pendingStructureCompilationID = nil
                }
                Button("Apply", role: .destructive) {
                    if pendingStructureCompilationID == compiled.id, let operation = pendingStructureEdit {
                        onStructureEdit(operation)
                    } else {
                        structureError = NativeStructureError.stale.localizedDescription
                    }
                    pendingStructureEdit = nil
                    pendingStructureCompilationID = nil
                }
            } message: {
                Text(compiled.actualMode == "legacy"
                     ? "Legacy source will be regenerated. Formatting and comments may change. The rebuilt action graph must match."
                     : "Remove the selected authored action from the source?")
            }
            .alert("Cannot edit shortcut", isPresented: Binding(
                get: { structureError != nil },
                set: { if !$0 { structureError = nil } }
            )) {
                Button("OK", role: .cancel) { structureError = nil }
            } message: {
                Text(structureError ?? "")
            }
        } else {
            ContentUnavailableView("Preview Unavailable", systemImage: "exclamationmark.triangle")
        }
    }

    @discardableResult
    private func requestStructureEdit(_ operation: NativeStructureOperation, planner: NativeShortcutStructureEditor?) -> Bool {
        do {
            guard let planner else { throw NativeStructureError.unsupported }
            _ = try planner.plan(operation)
            if compiled.actualMode == "legacy" {
                pendingStructureEdit = operation
                pendingStructureCompilationID = compiled.id
                showStructureConfirmation = true
            } else if case .remove = operation {
                pendingStructureEdit = operation
                pendingStructureCompilationID = compiled.id
                showStructureConfirmation = true
            } else {
                onStructureEdit(operation)
            }
            return true
        } catch {
            structureError = error.localizedDescription
            return false
        }
    }

    private func card(_ action: NativeShortcutAction, planner: NativeShortcutStructureEditor?,
                      mapped: [NativeSourceExpressionIndex.Region],
                      referenceContext: NativeRichValue.Context, onJump: @escaping (Int) -> Void) -> some View {
        let model = WorkflowAction(identifier: action.identifier, controlFlowMode: action.controlMode.flatMap(WorkflowAction.ControlFlowMode.init(rawValue:)))
        let definition = presentation?.descriptor(for: action.identifier)
        let entries = catalog.filter { $0.shortcutIdentifier == action.identifier }
        let title = groupTitle(definition, mode: action.controlMode)
            ?? definition?.title
            ?? entries.compactMap(\.title).first
            ?? model.displayName
        let hidden = Set(presentation?.structuralParameterKeys ?? ["UUID", "GroupingIdentifier", "WFControlFlowMode", "CustomOutputName"])
        let keys = action.parameters.keys.filter { !hidden.contains($0) }.sorted()
        return VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 10) {
                NativeActionIcon(identifier: action.identifier)
                Text(title).font(.headline)
                Spacer(minLength: 0)
                if !mapped.isEmpty {
                    Button {
                        sourceSelection = .init(compiled: compiled, regions: mapped, direct: true)
                    } label: {
                        Image(systemName: "curlybraces")
                    }
                    .modifier(CherriEditorControlStyle())
                    .accessibilityLabel("Edit script parameters")
                    .accessibilityIdentifier("nativeSourceAction_\(action.id)")
                }
                if let planner, planner.canEdit(action.id) {
                    Image(systemName: "line.3.horizontal")
                        .font(.body.weight(.semibold))
                        .foregroundStyle(.secondary)
                        .padding(8)
                        .contentShape(Rectangle())
                        .draggable(NativeStructureDragPayload(compilationID: compiled.id, index: action.id))
                        .accessibilityLabel("Drag action")
                        .accessibilityIdentifier("nativeActionDrag_\(action.id)")
                    Menu {
                        if let previous = planner.neighbor(of: action.id, after: false) {
                            Button("Move Up", systemImage: "arrow.up") {
                                requestStructureEdit(.move(action.id, relativeTo: previous, after: false), planner: planner)
                            }
                        }
                        if let next = planner.neighbor(of: action.id, after: true) {
                            Button("Move Down", systemImage: "arrow.down") {
                                requestStructureEdit(.move(action.id, relativeTo: next, after: true), planner: planner)
                            }
                        }
                        if planner.canDuplicate(action.id) {
                            Button("Duplicate", systemImage: "plus.square.on.square") {
                                requestStructureEdit(.duplicate(action.id), planner: planner)
                            }
                        }
                        Button("Delete", systemImage: "trash", role: .destructive) {
                            requestStructureEdit(.remove(action.id), planner: planner)
                        }
                    } label: {
                        Image(systemName: "ellipsis")
                            .font(.body.weight(.semibold))
                            .padding(6)
                    }
                    .modifier(CherriEditorControlStyle())
                    .accessibilityLabel("Action options")
                    .accessibilityIdentifier("nativeActionOptions_\(action.id)")
                }
            }
            if let binding = mapped.first, mapped.count == 1, binding.origin == .binding,
               let collection = NativeSourceCollection(String(decoding: Array(compiled.sourceRequest.source.utf8)[binding.range], as: UTF8.self)) {
                Button {
                    sourceSelection = .init(compiled: compiled, regions: [binding], direct: true)
                } label: {
                    VStack(alignment: .leading, spacing: 5) {
                        ForEach(collection.rows.prefix(5)) { row in
                            HStack(alignment: .top) {
                                if let key = row.key {
                                    Text(collection.index.text(key))
                                        .foregroundStyle(.secondary)
                                    Spacer(minLength: 8)
                                }
                                Text(collection.index.text(row.value))
                                    .font(.system(.subheadline, design: .monospaced))
                                    .foregroundStyle(.tint)
                                    .lineLimit(2)
                            }
                        }
                        if collection.rows.count > 5 {
                            Text("+\(collection.rows.count - 5) items")
                                .font(.caption).foregroundStyle(.secondary)
                        }
                        if collection.rows.isEmpty {
                            Label("Add Item", systemImage: "plus.circle")
                                .foregroundStyle(.tint)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Edit \(binding.label)")
                .accessibilityIdentifier("nativeSourceCollection_\(action.id)")
            }
            ForEach(keys.filter { key in
                !(key == "WFItems" && mapped.count == 1 && mapped.first?.origin == .binding)
            }, id: \.self) { key in
                let label = parameterTitle(key, descriptor: definition, entries: entries)
                if let value = action.parameters[key] {
                    HStack(alignment: .top, spacing: 8) {
                        Text(label).foregroundStyle(.secondary)
                        Spacer(minLength: 8)
                        if let scalar = scalarValue(value), isEditable(action.id, key: key) {
                            Button {
                                selection = .init(actionIndex: action.id, key: key, label: label, value: scalar)
                            } label: {
                                Text(Self.display(value))
                                    .multilineTextAlignment(.trailing)
                                    .foregroundStyle(.tint)
                            }
                            .buttonStyle(.plain)
                            .accessibilityIdentifier("nativeParameter_\(action.id)_\(key)")
                        } else if key != "WFItems", let rich = NativeRichValue.decode(value, context: referenceContext) {
                            NativeRichValueView(value: rich, onJump: onJump,
                                                onEdit: richEdit(action: action, key: key, mapped: mapped))
                        } else {
                            Text(Self.display(value))
                                .multilineTextAlignment(.trailing)
                                .textSelection(.enabled)
                        }
                    }
                    .font(.subheadline)
                }
            }
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(.background, in: RoundedRectangle(cornerRadius: 15))
        .overlay { RoundedRectangle(cornerRadius: 15).strokeBorder(.quaternary, lineWidth: 1) }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("nativeAction_\(action.id)")
    }

    private func richEdit(action: NativeShortcutAction, key: String,
                          mapped: [NativeSourceExpressionIndex.Region]) -> (() -> Void)? {
        // mapped already passed the exact source/plist snapshot validation.
        // A token may be edited only through an exact compiler argument range.
        let parameters = compiled.previewSourceMap?.entries.filter {
            $0.actionIndex == action.id && $0.actionIdentifier == action.identifier
        }.flatMap(\.parameters).filter { $0.wireKey == key } ?? []
        guard parameters.count == 1, let parameter = parameters.first else { return nil }
        let matches = mapped.filter {
            $0.range.lowerBound == parameter.argumentStart && $0.range.upperBound == parameter.argumentEnd
        }
        guard matches.count == 1, let region = matches.first,
              case .argument = region.origin else { return nil }
        return {
            sourceSelection = .init(compiled: compiled, regions: [region], direct: true)
        }
    }

    private func groupTitle(_ descriptor: NativeShortcutPresentation.Descriptor?, mode: Int?) -> String? {
        guard let group = descriptor?.layout else { return nil }
        switch mode {
        case 0: return group.start
        case 1: return group.middle
        case 2: return group.end
        default: return nil
        }
    }

    private func parameterTitle(_ key: String, descriptor: NativeShortcutPresentation.Descriptor?, entries: [CherriActionInfo]) -> String {
        if let label = descriptor?.parameters?[key] { return label }
        let labels = Set(entries.flatMap { $0.parameters ?? [] }.filter { $0.key == key }.map(\.name))
        return labels.count == 1 ? labels.first! : key
    }

    private func isEditable(_ index: Int, key: String) -> Bool {
        // Preserve v2 comments, generated steps and unmapped expressions.
        // Legacy edits already have a checked decompile/recompile transaction.
        if compiled.actualMode == "legacy" { return true }
        guard let map = compiled.previewSourceMap else { return false }
        return map.entries.contains { entry in
            entry.actionIndex == index && entry.parameters.contains { $0.wireKey == key }
        }
    }

    private func scalarValue(_ value: Any) -> ShortcutPreviewValue? {
        if let number = value as? NSNumber {
            if CFGetTypeID(number) == CFBooleanGetTypeID() { return .bool(number.boolValue) }
            let kind = String(cString: number.objCType)
            if ["f", "d"].contains(kind) { return .real(number.doubleValue) }
            return .integer(number.intValue)
        }
        if let string = value as? String { return .string(string) }
        return nil
    }

    private static func display(_ value: Any) -> String {
        if let text = value as? String { return text }
        if let number = value as? NSNumber {
            if CFGetTypeID(number) == CFBooleanGetTypeID() { return number.boolValue ? "On" : "Off" }
            return number.stringValue
        }
        if let dict = value as? [String: Any],
           let data = try? JSONSerialization.data(withJSONObject: dict, options: [.sortedKeys]),
           let text = String(data: data, encoding: .utf8) { return text }
        if let array = value as? [Any] {
            return array.map { display($0) }.joined(separator: ", ")
        }
        if let data = value as? Data { return "\(data.count) bytes" }
        return String(describing: value)
    }
}

struct NativeActionIcon: View {
    let identifier: String
    var size: CGFloat = 34

    static func hasExportedIcon(_ icon: String) -> Bool { exportedIcons.contains(icon) }
    private static let exportedIcons: Set<String> = {
        guard let url = Bundle.main.url(forResource: "icons", withExtension: "json", subdirectory: "ShortcutPresentation"),
              let data = try? Data(contentsOf: url),
              let value = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
              let icons = value["generated"] as? [String] else { return [] }
        return Set(icons)
    }()

    var body: some View {
        let descriptor = NativeShortcutPresentation.bundled?.descriptor(for: identifier)
        ZStack {
            RoundedRectangle(cornerRadius: 8)
                .fill(Self.color(descriptor?.background))
            if let icon = descriptor?.icon, Self.exportedIcons.contains(icon) {
                Image("cherri-icon-\(icon)")
                    .renderingMode(.template)
                    .resizable()
                    .scaledToFit()
                    .padding(size * 7 / 34)
                    .foregroundStyle(.white)
            } else {
                Image(systemName: WorkflowAction(identifier: identifier).systemImage)
                    .font(.system(size: size / 2, weight: .semibold))
                    .foregroundStyle(.white)
            }
        }
        .frame(width: size, height: size)
        .accessibilityHidden(true)
    }

    private static func color(_ hex: String?) -> Color {
        guard let hex, hex.hasPrefix("#"), hex.count == 7,
              let value = UInt32(hex.dropFirst(), radix: 16) else { return .gray }
        return Color(red: Double((value >> 16) & 255) / 255,
                     green: Double((value >> 8) & 255) / 255,
                     blue: Double(value & 255) / 255)
    }
}

private struct NativeParameterEditor: View {
    let label: String
    let value: ShortcutPreviewValue
    let onSave: (ShortcutPreviewValue) -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var text: String
    @State private var enabled: Bool

    init(label: String, value: ShortcutPreviewValue, onSave: @escaping (ShortcutPreviewValue) -> Void) {
        self.label = label
        self.value = value
        self.onSave = onSave
        _text = State(initialValue: String(describing: value.propertyListValue))
        _enabled = State(initialValue: value == .bool(true))
    }

    private var edited: ShortcutPreviewValue? {
        switch value {
        case .string: return .string(text)
        case .integer: return Int(text).map(ShortcutPreviewValue.integer)
        case .real: return Double(text).flatMap { $0.isFinite ? .real($0) : nil }
        case .bool: return .bool(enabled)
        }
    }

    var body: some View {
        NavigationStack {
            Form {
                if case .bool = value {
                    Toggle(label, isOn: $enabled)
                } else {
                    TextField(label, text: $text, axis: .vertical)
                }
            }
            .navigationTitle(label)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cancel", role: .cancel) { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Done") {
                        if let edited { onSave(edited) }
                        dismiss()
                    }
                    .disabled(edited == nil)
                }
            }
        }
    }
}
