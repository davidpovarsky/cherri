import SwiftUI
import SwiftShortcuts
import CoreFoundation

/// Native preview stage: all compiled action indices and markers are preserved.
/// Scalar edits are sent through the existing source-edit transaction.
struct NativeShortcutPreview: View {
    let compiled: CompiledShortcut
    let catalog: [CherriActionInfo]
    let onEdit: (ShortcutPreviewEdit) -> Void

    @State private var selection: ParameterSelection?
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
            ScrollView {
                LazyVStack(spacing: 10) {
                    ForEach(actions) { action in
                        card(action)
                            .padding(.leading, CGFloat(min(action.depth, 5)) * 15)
                    }
                }
                .padding(16)
            }
            .background(.quaternary.opacity(0.15))
            .accessibilityIdentifier("nativeShortcutPreview")
            .sheet(item: $selection) { item in
                NativeParameterEditor(label: item.label, value: item.value) { value in
                    onEdit(.actionParameter(actionIndex: item.actionIndex, key: item.key, value: value))
                }
            }
        } else {
            ContentUnavailableView("Preview Unavailable", systemImage: "exclamationmark.triangle")
        }
    }

    private func card(_ action: NativeShortcutAction) -> some View {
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
            }
            ForEach(keys, id: \.self) { key in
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
                    .padding(7)
                    .foregroundStyle(.white)
            } else {
                Image(systemName: WorkflowAction(identifier: identifier).systemImage)
                    .font(.system(size: 17, weight: .semibold))
                    .foregroundStyle(.white)
            }
        }
        .frame(width: 34, height: 34)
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
