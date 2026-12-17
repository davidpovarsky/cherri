import SwiftUI

/// A field survives recompilation. Every valid input event publishes to the
/// shared source document; recompilation never owns the field's focus or draft.
struct NativeScalarField: View {
    let label: String
    let identifier: String
    let value: ShortcutPreviewValue
    let isPresented: Bool
    let options: [String]
    let onCommit: (ShortcutPreviewValue) -> Void
    @State private var text: String
    @State private var boolean: Bool
    @FocusState private var focused: Bool
    @Environment(\.dynamicTypeSize) private var dynamicTypeSize

    init(label: String, identifier: String, value: ShortcutPreviewValue,
         isPresented: Bool, options: [String] = [],
         onCommit: @escaping (ShortcutPreviewValue) -> Void) {
        self.label = label
        self.identifier = identifier
        self.value = value
        self.isPresented = isPresented
        self.options = options
        self.onCommit = onCommit
        _text = State(initialValue: NativePreviewScalar.text(value))
        if case .bool(let enabled) = value { _boolean = State(initialValue: enabled) }
        else { _boolean = State(initialValue: false) }
    }

    var body: some View {
        Group {
            if !options.isEmpty, case .string = value {
                Picker(label, selection: Binding(
                    get: { options.firstIndex { $0.utf8.elementsEqual(text.utf8) } ?? 0 },
                    set: { index in
                        guard options.indices.contains(index) else { return }
                        immediateText.wrappedValue = options[index]
                    }
                )) {
                    ForEach(options.indices, id: \.self) { index in
                        Text(options[index]).tag(index)
                            .accessibilityIdentifier(identifier + "_option_\(index)")
                    }
                }
                .pickerStyle(.menu)
                .accessibilityIdentifier(identifier)
                .accessibilityValue(text)
            } else if case .bool = value {
                Toggle(label, isOn: Binding(get: { boolean }, set: { edited in
                    guard edited != boolean else { return }
                    boolean = edited
                    onCommit(.bool(edited))
                }))
                .accessibilityIdentifier(identifier)
            } else {
                VStack(alignment: .leading, spacing: 4) {
                    let fieldLayout = dynamicTypeSize.isAccessibilitySize
                        ? AnyLayout(VStackLayout(alignment: .leading, spacing: 4))
                        : AnyLayout(HStackLayout(spacing: 12))
                    fieldLayout {
                        Text(label)
                            .foregroundStyle(.secondary)
                            .fixedSize(horizontal: false, vertical: true)
                        TextField(label, text: immediateText, axis: .vertical)
                            .textFieldStyle(.plain)
                            .padding(.horizontal, 8)
                            .frame(maxWidth: .infinity, minHeight: 44, alignment: .leading)
                            .background(Color.accentColor.opacity(0.08), in: RoundedRectangle(cornerRadius: 8))
                            .autocorrectionDisabled()
                            .textInputAutocapitalization(.never)
                            .focused($focused)
                            .accessibilityLabel(label)
                            .accessibilityIdentifier(identifier)
                    }
                    if NativePreviewScalar.parse(text, as: value) == nil {
                        Text(NativePreviewControlText.text("Enter a valid number. Your draft is preserved."))
                            .font(.caption).foregroundStyle(.secondary)
                            .accessibilityIdentifier(identifier + "_draftNotice")
                    }
                }
            }
        }
        .accessibilityHint(NativePreviewControlText.text("Changes are checked against the source; generated values may be rejected."))
        .onChange(of: Data(NativePreviewScalar.text(value).utf8)) { _, _ in
            let updated = NativePreviewScalar.text(value)
            guard !focused || NativePreviewScalar.parse(text, as: value) != nil else { return }
            // Equal bytes require no assignment; in particular, do not replace
            // marked text or move the caret when the compiler catches up.
            if !text.utf8.elementsEqual(updated.utf8) { text = updated }
            if case .bool(let enabled) = value { boolean = enabled }
        }
        .onChange(of: isPresented) { _, visible in
            if !visible { focused = false }
        }
    }

    private var immediateText: Binding<String> {
        Binding(get: { text }, set: { updated in
            guard !text.utf8.elementsEqual(updated.utf8) else { return }
            text = updated
            guard let candidate = NativePreviewScalar.parse(updated, as: value) else { return }
            // Compare with the previous draft, not with a still-rebuilding value.
            // Returning to that value is itself a real source edit.
            onCommit(candidate)
        })
    }
}
