import SwiftUI

enum NativeStructureWrapText {
    static func text(_ key: String) -> String {
        NSLocalizedString(key, tableName: "StructureWrapping", comment: "")
    }
}

/// Drafts belong to the immutable preview selection. The existing actions move
/// with their selected choice when choices are reordered.
struct NativeStructureWrapSheet: View {
    struct Selection: Identifiable {
        let id = UUID()
        let compilationID: UUID
        let actionIndex: Int
        let kind: NativeStructureWrapRequest.Kind
        var actionIndices: [Int]? = nil
    }

    private struct Choice: Identifiable {
        let id: UUID
        var title: String
    }

    let selection: Selection
    let onApply: (NativeStructureWrapRequest) async throws -> Bool
    @Environment(\.dismiss) private var dismiss
    @State private var condition = true
    @State private var repeatCount = 2
    @State private var repeatItems: [Choice]
    @State private var prompt: String
    @State private var choices: [Choice]
    @State private var selectedChoice: UUID
    @State private var isApplying = false
    @State private var error: String?

    init(selection: Selection,
         onApply: @escaping (NativeStructureWrapRequest) async throws -> Bool) {
        self.selection = selection
        self.onApply = onApply
        let first = Choice(id: UUID(), title: NativeStructureWrapText.text("Option 1"))
        let second = Choice(id: UUID(), title: NativeStructureWrapText.text("Option 2"))
        _repeatItems = State(initialValue: [Choice(id: UUID(), title: NativeStructureWrapText.text("Item 1"))])
        _prompt = State(initialValue: NativeStructureWrapText.text("Choose an option"))
        _choices = State(initialValue: [first, second])
        _selectedChoice = State(initialValue: first.id)
    }

    private var request: NativeStructureWrapRequest? {
        switch selection.kind {
        case .conditional:
            return .conditional(condition)
        case .repeatCount:
            guard (1...1_000_000).contains(repeatCount) else { return nil }
            return .repeatCount(repeatCount)
        case .repeatEach:
            guard (1...64).contains(repeatItems.count),
                  repeatItems.allSatisfy({ $0.title.utf8.count <= 4_096 }) else { return nil }
            return .repeatEach(repeatItems.map(\.title))
        case .menu:
            guard (1...64).contains(choices.count),
                  let selected = choices.firstIndex(where: { $0.id == selectedChoice }),
                  prompt.utf8.count <= 16_384,
                  choices.allSatisfy({ $0.title.utf8.count <= 4_096 }),
                  Set(choices.map { Data($0.title.utf8) }).count == choices.count else { return nil }
            return .menu(.init(prompt: prompt, choices: choices.map(\.title), selectedChoice: selected))
        }
    }

    var body: some View {
        NavigationStack {
            Form {
                switch selection.kind {
                case .conditional:
                    Section {
                        Toggle(NativeStructureWrapText.text("Condition"), isOn: $condition)
                            .accessibilityIdentifier("nativeWrapCondition")
                    } footer: {
                        Text(NativeStructureWrapText.text("The selected actions run when the condition is true."))
                    }
                case .repeatCount:
                    Section {
                        TextField(NativeStructureWrapText.text("Repeat count"), value: $repeatCount, format: .number)
                            .keyboardType(.numberPad)
                            .accessibilityIdentifier("nativeWrapRepeatCount")
                        Stepper(NativeStructureWrapText.text("Repetitions"), value: $repeatCount, in: 1...1_000_000)
                            .accessibilityIdentifier("nativeWrapRepeatStepper")
                    } footer: {
                        Text(NativeStructureWrapText.text("Enter a whole number from 1 to 1,000,000."))
                    }
                case .repeatEach:
                    Section {
                        ForEach($repeatItems) { $item in
                            HStack(alignment: .top) {
                                TextField(NativeStructureWrapText.text("Item"), text: $item.title, axis: .vertical)
                                    .accessibilityIdentifier("nativeWrapRepeatEachItem_\(item.id.uuidString)")
                                Button(role: .destructive) {
                                    let id = item.id
                                    repeatItems.removeAll { $0.id == id }
                                } label: {
                                    Image(systemName: "minus.circle")
                                }
                                .buttonStyle(.borderless)
                                .accessibilityLabel(NativeStructureWrapText.text("Remove item"))
                                .disabled(repeatItems.count <= 1)
                            }
                        }
                        .onMove { offsets, destination in
                            repeatItems.move(fromOffsets: offsets, toOffset: destination)
                        }
                        Button(NativeStructureWrapText.text("Add item"), systemImage: "plus") {
                            repeatItems.append(Choice(id: UUID(), title: ""))
                        }
                        .disabled(repeatItems.count >= 64)
                        .accessibilityIdentifier("nativeWrapRepeatEachAddItem")
                    } header: {
                        Text(NativeStructureWrapText.text("Items"))
                    } footer: {
                        Text(NativeStructureWrapText.text("The selected actions run once for each item, in list order."))
                    }
                case .menu:
                    Section(NativeStructureWrapText.text("Prompt")) {
                        TextField(NativeStructureWrapText.text("Choose an option"), text: $prompt, axis: .vertical)
                            .accessibilityIdentifier("nativeWrapMenuPrompt")
                    }
                    Section(NativeStructureWrapText.text("Choices")) {
                        ForEach($choices) { $choice in
                            HStack {
                                TextField(NativeStructureWrapText.text("Choice"), text: $choice.title)
                                    .accessibilityIdentifier("nativeWrapChoice_\(choice.id.uuidString)")
                                Button(role: .destructive) {
                                    removeChoice(choice.id)
                                } label: {
                                    Image(systemName: "minus.circle")
                                }
                                .buttonStyle(.borderless)
                                .accessibilityLabel(NativeStructureWrapText.text("Remove choice"))
                                .disabled(choices.count <= 1)
                            }
                        }
                        .onMove { offsets, destination in
                            choices.move(fromOffsets: offsets, toOffset: destination)
                        }
                        Button(NativeStructureWrapText.text("Add choice"), systemImage: "plus") {
                            let title = uniqueChoiceTitle()
                            choices.append(Choice(id: UUID(), title: title))
                        }
                        .disabled(choices.count >= 64)
                        .accessibilityIdentifier("nativeWrapAddChoice")
                    }
                    Section {
                        Picker(NativeStructureWrapText.text("Existing actions go in"), selection: $selectedChoice) {
                            ForEach(choices) { choice in
                                Text(choice.title).tag(choice.id)
                            }
                        }
                        .accessibilityIdentifier("nativeWrapPayloadChoice")
                    } footer: {
                        Text(NativeStructureWrapText.text("The other choices start empty. Each choice needs a different name."))
                    }
                }
                if let error {
                    Section {
                        Text(error).foregroundStyle(.red)
                            .accessibilityIdentifier("nativeWrapError")
                    }
                }
            }
            .disabled(isApplying)
            .navigationTitle(NativeStructureWrapText.text(selection.kind.rawValue))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(NativeStructureWrapText.text("Cancel"), systemImage: "xmark") { dismiss() }
                        .labelStyle(.iconOnly)
                        .disabled(isApplying)
                        .accessibilityIdentifier("nativeWrapCancel")
                }
                if selection.kind == .menu || selection.kind == .repeatEach {
                    ToolbarItem(placement: .secondaryAction) {
                        EditButton().disabled(isApplying)
                    }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(NativeStructureWrapText.text("Wrap"), systemImage: "checkmark") {
                        guard let request, !isApplying else { return }
                        isApplying = true
                        error = nil
                        Task { @MainActor in
                            defer { isApplying = false }
                            do {
                                if try await onApply(request) {
                                    dismiss()
                                } else {
                                    error = NativeStructureError.stale.localizedDescription
                                }
                            } catch {
                                self.error = error.localizedDescription
                            }
                        }
                    }
                    .disabled(request == nil || isApplying)
                    .accessibilityIdentifier("nativeWrapApply")
                }
            }
            .overlay {
                if isApplying {
                    ProgressView().padding().background(.regularMaterial, in: Capsule())
                }
            }
        }
        .interactiveDismissDisabled(isApplying)
    }

    private func removeChoice(_ id: UUID) {
        guard choices.count > 1 else { return }
        choices.removeAll { $0.id == id }
        if selectedChoice == id, let first = choices.first { selectedChoice = first.id }
    }

    private func uniqueChoiceTitle() -> String {
        var number = choices.count + 1
        var title = ""
        repeat {
            title = String(format: NativeStructureWrapText.text("Option %ld"), number)
            number += 1
        } while choices.contains(where: { $0.title == title })
        return title
    }
}
