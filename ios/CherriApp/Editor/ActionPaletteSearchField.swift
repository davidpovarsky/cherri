import SwiftUI
import UIKit

/// A standalone system search field owned by this palette. Its key command is
/// on the text responder itself, without another controller or taking focus.
struct ActionPaletteSearchField: UIViewRepresentable {
    @Binding var query: String
    let prompt: String
    let canHandleEscape: () -> Bool
    let onSubmit: () -> Void
    let onEscape: () -> Void

    func makeCoordinator() -> Coordinator { Coordinator(parent: self) }

    func makeUIView(context: Context) -> SearchTextField {
        let field = SearchTextField()
        field.borderStyle = .roundedRect
        field.autocapitalizationType = .none
        field.autocorrectionType = .no
        field.returnKeyType = .search
        field.clearButtonMode = .whileEditing
        field.adjustsFontForContentSizeCategory = true
        field.textAlignment = .natural
        field.accessibilityIdentifier = "actionPaletteSearchField"
        field.accessibilityTraits.insert(.searchField)
        field.delegate = context.coordinator
        field.addTarget(context.coordinator, action: #selector(Coordinator.textChanged(_:)), for: .editingChanged)
#if DEBUG
        field.addTarget(field, action: #selector(SearchTextField.recordKeyboardObservation), for: .editingDidBegin)
#endif
        updateUIView(field, context: context)
        return field
    }

    func updateUIView(_ field: SearchTextField, context: Context) {
        context.coordinator.parent = self
        field.canHandleEscape = canHandleEscape
        field.onEscape = onEscape
        field.placeholder = prompt
        field.accessibilityLabel = prompt
        field.semanticContentAttribute = context.environment.layoutDirection == .rightToLeft
            ? .forceRightToLeft : .forceLeftToRight
        let font = UIFont.preferredFont(forTextStyle: .body, compatibleWith: field.traitCollection)
        if field.font != font { field.font = font }
        // A query update from typing already has these exact bytes. Reassigning
        // text on every result refresh would disturb the native caret/selection.
        if field.text != query { field.text = query }
    }

    func sizeThatFits(_ proposal: ProposedViewSize, uiView: SearchTextField, context: Context) -> CGSize? {
        guard let width = proposal.width else { return nil }
        return CGSize(width: width, height: max(44, uiView.intrinsicContentSize.height + 16))
    }

    static func dismantleUIView(_ field: SearchTextField, coordinator: Coordinator) {
        field.delegate = nil
        field.removeTarget(coordinator, action: #selector(Coordinator.textChanged(_:)), for: .editingChanged)
#if DEBUG
        field.removeTarget(field, action: #selector(SearchTextField.recordKeyboardObservation), for: .editingDidBegin)
#endif
        field.onEscape = nil
        field.canHandleEscape = nil
    }

    final class Coordinator: NSObject, UITextFieldDelegate {
        var parent: ActionPaletteSearchField

        init(parent: ActionPaletteSearchField) { self.parent = parent }

        @objc func textChanged(_ field: UITextField) {
            parent.query = field.text ?? ""
        }

        func textFieldShouldReturn(_ field: UITextField) -> Bool {
            parent.query = field.text ?? ""
            parent.onSubmit()
            // An ambiguous query keeps the current field and caret. Selection
            // still belongs to the palette's original unique-result callback.
            return false
        }
    }

    final class SearchTextField: UISearchTextField {
        var canHandleEscape: (() -> Bool)?
        var onEscape: (() -> Void)?

        override var keyCommands: [UIKeyCommand]? {
            let inherited = super.keyCommands ?? []
            guard onEscape != nil, canHandleEscape?() == true else { return inherited }
            let remaining = inherited.filter {
                !($0.input == UIKeyCommand.inputEscape && $0.modifierFlags.isEmpty)
            }
            let escape = UIKeyCommand(input: UIKeyCommand.inputEscape, modifierFlags: [],
                                      action: #selector(cancelPalette(_:)))
            escape.wantsPriorityOverSystemBehavior = true
            escape.discoverabilityTitle = ActionPaletteText.value("Done")
            return [escape] + remaining
        }

        override func canPerformAction(_ action: Selector, withSender sender: Any?) -> Bool {
            if action == #selector(cancelPalette(_:)) {
                return window != nil && onEscape != nil && canHandleEscape?() == true
            }
            return super.canPerformAction(action, withSender: sender)
        }

        @objc private func cancelPalette(_ command: UIKeyCommand) {
#if DEBUG
            recordKeyboardDelivery(category: "cancelPalette",
                                   escapeMatch: command.input == UIKeyCommand.inputEscape,
                                   eligible: canPerformAction(#selector(cancelPalette(_:)), withSender: command))
#endif
            guard window != nil, canHandleEscape?() == true else { return }
            onEscape?()
        }

#if DEBUG
        private var keyboardDeliveryCount = 0
        private var keyboardDeliveryEvents: [[String: Any]] = []

        override func pressesBegan(_ presses: Set<UIPress>, with event: UIPressesEvent?) {
            recordKeyboardDelivery(category: "pressesBegan",
                                   escapeMatch: presses.contains { $0.key?.keyCode == UIKeyboardHIDUsage.keyboardEscape },
                                   keyCodes: presses.compactMap { $0.key }.filter { $0.keyCode == .keyboardEscape }
                                       .map { Int($0.keyCode.rawValue) },
                                   pressTypes: presses.map { $0.type.rawValue }.sorted())
            super.pressesBegan(presses, with: event)
        }

        override func pressesEnded(_ presses: Set<UIPress>, with event: UIPressesEvent?) {
            recordKeyboardDelivery(category: "pressesEnded",
                                   escapeMatch: presses.contains { $0.key?.keyCode == UIKeyboardHIDUsage.keyboardEscape },
                                   keyCodes: presses.compactMap { $0.key }.filter { $0.keyCode == .keyboardEscape }
                                       .map { Int($0.keyCode.rawValue) },
                                   pressTypes: presses.map { $0.type.rawValue }.sorted())
            super.pressesEnded(presses, with: event)
        }

        override func insertText(_ text: String) {
            recordKeyboardDelivery(category: "insertText", escapeMatch: text == UIKeyCommand.inputEscape)
            super.insertText(text)
        }

        private func recordKeyboardDelivery(category: String, escapeMatch: Bool,
                                            keyCodes: [Int] = [], pressTypes: [Int] = [], eligible: Bool? = nil) {
            guard window != nil else { return }
            keyboardDeliveryCount += 1
            var item: [String: Any] = ["sequence": keyboardDeliveryCount,
                                       "recordedUTC": ISO8601DateFormatter().string(from: Date()),
                                       "category": category, "escapeMatch": escapeMatch,
                                       "keyCodes": keyCodes, "pressTypes": pressTypes]
            if let eligible { item["eligible"] = eligible }
            if keyboardDeliveryEvents.count < 64 { keyboardDeliveryEvents.append(item) }
            let observation: [String: Any] = [
                "schema": "cherri-action-palette-keyboard-delivery/v1",
                "processIdentifier": ProcessInfo.processInfo.processIdentifier,
                "eventCount": keyboardDeliveryCount, "recordedEventLimit": 64,
                "events": keyboardDeliveryEvents,
            ]
            do {
                let caches = try FileManager.default.url(for: .cachesDirectory, in: .userDomainMask,
                                                         appropriateFor: nil, create: true)
                let data = try JSONSerialization.data(withJSONObject: observation, options: [.prettyPrinted, .sortedKeys])
                try data.write(to: caches.appendingPathComponent("NativeActionPaletteKeyboardDelivery.json"), options: .atomic)
            } catch {
                NSLog("Native action palette keyboard delivery observation could not be saved.")
            }
        }

        /// Bounded DEBUG observation, used by the opt-in native acceptance run.
        /// No query or document data is recorded, and no focus/action is changed.
        @objc fileprivate func recordKeyboardObservation() {
            guard window != nil else { return }
            recordKeyboardDelivery(category: "editingDidBegin", escapeMatch: false)
            let selector = #selector(cancelPalette(_:))
            let commands = (keyCommands ?? []).filter {
                $0.input == UIKeyCommand.inputEscape && $0.modifierFlags.isEmpty && $0.action == selector
            }
            let command = commands.first
            let observation: [String: Any] = [
                "schema": "cherri-action-palette-keyboard-observation/v1",
                "recordedUTC": ISO8601DateFormatter().string(from: Date()),
                "processIdentifier": ProcessInfo.processInfo.processIdentifier,
                "responderClass": String(reflecting: type(of: self)),
                "isFirstResponder": isFirstResponder,
                "canBecomeFirstResponder": canBecomeFirstResponder,
                "windowAttached": window != nil,
                "ownEscapeCommandCount": commands.count,
                "ownEscapeHasPriority": command?.wantsPriorityOverSystemBehavior == true,
                "canPerformOwnEscape": canPerformAction(selector, withSender: command),
                "ownEscapeTargetIsSelf": (target(forAction: selector, withSender: command) as? UIResponder) === self,
            ]
            do {
                let caches = try FileManager.default.url(for: .cachesDirectory, in: .userDomainMask,
                                                         appropriateFor: nil, create: true)
                let data = try JSONSerialization.data(withJSONObject: observation, options: [.prettyPrinted, .sortedKeys])
                try data.write(to: caches.appendingPathComponent("NativeActionPaletteKeyboardObservation.json"), options: .atomic)
            } catch {
                NSLog("Native action palette keyboard observation could not be saved.")
            }
        }
#endif
    }
}
