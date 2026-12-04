import Foundation
import CoreFoundation

/// Presentation conversion only. Source changes still belong exclusively to
/// CherriPreviewEditTransaction and the compiler's existing checked source map.
enum NativePreviewScalar {
    static func decode(_ value: Any) -> ShortcutPreviewValue? {
        if let number = value as? NSNumber {
            if CFGetTypeID(number) == CFBooleanGetTypeID() { return .bool(number.boolValue) }
            if ["f", "d"].contains(String(cString: number.objCType)) {
                return number.doubleValue.isFinite ? .real(number.doubleValue) : nil
            }
            // Do not truncate an unsigned or wider value into the host Int.
            return Int(number.stringValue).map(ShortcutPreviewValue.integer)
        }
        if let string = value as? String { return .string(string) }
        return nil
    }

    static func text(_ value: ShortcutPreviewValue, bundle: Bundle = .main) -> String {
        switch value {
        case .string(let value): return value
        case .integer(let value): return String(value)
        case .real(let value): return String(value)
        case .bool(let value):
            // Only the read-only Boolean label is localized. Editable Booleans
            // use Toggle; string and number drafts retain their original bytes.
            let key = value ? "On" : "Off"
            return bundle.localizedString(forKey: key, value: key, table: "PreviewValues")
        }
    }

    /// Swift String equality is Unicode-canonical. Source edits instead preserve
    /// exact UTF-16 content, including canonically equivalent spellings.
    static func isChange(_ candidate: ShortcutPreviewValue, from original: ShortcutPreviewValue) -> Bool {
        if case .string(let candidateText) = candidate,
           case .string(let originalText) = original {
            return !candidateText.utf16.elementsEqual(originalText.utf16)
        }
        return candidate != original
    }

    static func parse(_ text: String, as original: ShortcutPreviewValue) -> ShortcutPreviewValue? {
        switch original {
        case .string:
            return .string(text)
        case .integer:
            return Int(text).map(ShortcutPreviewValue.integer)
        case .real:
            guard let value = Double(text), value.isFinite else { return nil }
            return .real(value)
        case .bool:
            return nil // Booleans use an actual Toggle, never string coercion.
        }
    }
}

/// The shared manifest uses CSS colors. Interpret its exact foreground and
/// background values without inventing per-action native color definitions.
struct NativePresentationRGBA: Equatable {
    let red: Double
    let green: Double
    let blue: Double
    let alpha: Double

    static func decode(_ source: String?) -> Self? {
        guard let source else { return nil }
        switch source.lowercased() {
        case "transparent": return Self(red: 0, green: 0, blue: 0, alpha: 0)
        case "white": return Self(red: 1, green: 1, blue: 1, alpha: 1)
        case "black": return Self(red: 0, green: 0, blue: 0, alpha: 1)
        case "darkgray", "darkgrey":
            return Self(red: 169.0 / 255, green: 169.0 / 255, blue: 169.0 / 255, alpha: 1)
        default:
            guard source.hasPrefix("#"), source.utf8.count == 7,
                  let value = UInt32(source.dropFirst(), radix: 16) else { return nil }
            return Self(red: Double((value >> 16) & 255) / 255,
                        green: Double((value >> 8) & 255) / 255,
                        blue: Double(value & 255) / 255, alpha: 1)
        }
    }
}

/// A token label is derived from the retained wire value. Unrecognized objects
/// remain visible as typed dictionaries instead of being rewritten as strings.
enum NativePreviewToken {
    static func name(_ object: [String: Any]) -> String? {
        let value = (object["Value"] as? [String: Any])
            ?? ((object["Variable"] as? [String: Any])?["Value"] as? [String: Any])
        guard let value, value["attachmentsByRange"] == nil,
              let kind = value["Type"] as? String else { return nil }
        // A typed dictionary must not acquire a variable badge from a name
        // alone. Reuse the complete rich-reference validation before labeling it.
        guard let rich = NativeRichValue.decode(object, context: .init(actions: [])),
              rich.segments.count == 1,
              case .reference = rich.segments[0] else { return nil }
        for key in ["VariableName", "OutputName", "PropertyName"] {
            if let name = value[key] as? String, !name.isEmpty { return name }
        }
        return kind.isEmpty ? nil : kind
    }
}
