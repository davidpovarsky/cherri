import Foundation

/// Read-only presentation adapter for the existing preview-shortcut wire model.
/// Never reconstructs a native parameter or rewrites the authored script.
struct NativeVariablePresentationMetadata: Decodable {
    let version: Int
    let source: String
    let coercions: [String: String]
    let globalIcons: [String: String]
    let globalLabels: [String: String]
    static let bundled: Self? = {
        guard let url = Bundle.main.url(forResource: "variable-presentation", withExtension: "json", subdirectory: "ShortcutPresentation"),
              let data = try? Data(contentsOf: url),
              let result = try? JSONDecoder().decode(Self.self, from: data), result.version == 1 else { return nil }
        return result
    }()
}

struct NativeRichReference: Equatable {
    let label: String
    let type: String
    let outputUUID: String?
    let modifiers: [String]
    let producerIndex: Int?
    let producerIdentifier: String?
    let icon: String
    var title: String { ([label] + modifiers.map { "(\($0))" }).joined(separator: " ") }
}

struct NativeRichValue {
    enum Segment: Equatable {
        case text(String)
        case reference(NativeRichReference)
    }
    let segments: [Segment]

    /// UUID ownership is unique; ambiguous or dangling references never jump.
    struct Context {
        let producers: [String: NativeShortcutAction]
        let metadata: NativeVariablePresentationMetadata?
        init(actions: [NativeShortcutAction], metadata: NativeVariablePresentationMetadata? = .bundled) {
            let pairs = actions.compactMap { action -> (String, NativeShortcutAction)? in
                guard let raw = action.parameters["UUID"] as? String, let uuid = UUID(uuidString: raw) else { return nil }
                return (uuid.uuidString, action)
            }
            let grouped = Dictionary(grouping: pairs, by: { $0.0 })
            producers = grouped.compactMapValues { $0.count == 1 ? $0.first?.1 : nil }
            self.metadata = metadata
        }
    }

    static func decode(_ value: Any, context: Context) -> Self? {
        guard let dict = value as? [String: Any] else { return nil }
        let serialization = dict["WFSerializationType"] as? String
        if serialization == "WFTextTokenString" {
            guard Set(dict.keys) == ["WFSerializationType", "Value"],
                  let payload = dict["Value"] as? [String: Any],
                  Set(payload.keys).isSubset(of: ["string", "attachmentsByRange"]),
                  let string = payload["string"] as? String else { return nil }
            if payload["attachmentsByRange"] == nil {
                return Self(segments: [.text(string)])
            }
            guard let attachments = payload["attachmentsByRange"] as? [String: Any] else { return nil }
            let units = string as NSString
            var ranges: [(NSRange, NativeRichReference)] = []
            for (key, raw) in attachments {
                guard let range = parseRange(key), range.length == 1,
                      range.location < units.length, units.character(at: range.location) == 0xFFFC,
                      let item = raw as? [String: Any],
                      let reference = decodeAttachment(item, context: context) else { return nil }
                ranges.append((range, reference))
            }
            ranges.sort { $0.0.location < $1.0.location }
            var segments: [Segment] = [], end = 0
            for (range, reference) in ranges {
                guard range.location >= end else { return nil }
                if range.location > end {
                    segments.append(.text(units.substring(with: NSRange(location: end, length: range.location - end))))
                }
                segments.append(.reference(reference))
                end = range.location + 1
            }
            if end < units.length {
                segments.append(.text(units.substring(from: end)))
            }
            return Self(segments: segments)
        }
        if serialization == "WFTextTokenAttachment" || serialization == "WFVariableAttachment" {
            guard Set(dict.keys) == ["WFSerializationType", "Value"],
                  let ref = decodeAttachment(dict, context: context) else { return nil }
            return Self(segments: [.reference(ref)])
        }
        if dict["Type"] as? String == "Variable", let variable = dict["Variable"] as? [String: Any] {
            guard Set(dict.keys) == ["Type", "Variable"],
                  let ref = decodeAttachment(variable, context: context) else { return nil }
            return Self(segments: [.reference(ref)])
        }
        // Unwrapped attachments are accepted only if their complete field
        // set is recognized. Never interpret an arbitrary user dictionary
        // with a Type or OutputUUID key as a magic variable.
        if let ref = decodeReference(dict, context: context) {
            return Self(segments: [.reference(ref)])
        }
        return nil
    }

    private static func parseRange(_ value: String) -> NSRange? {
        guard let regex = try? NSRegularExpression(pattern: #"^\{\s*([0-9]+),\s*([0-9]+)\s*\}$"#),
              let match = regex.firstMatch(in: value, range: NSRange(value.startIndex..., in: value)),
              let a = Range(match.range(at: 1), in: value),
              let b = Range(match.range(at: 2), in: value),
              let location = Int(value[a]), let length = Int(value[b]),
              location >= 0, length >= 0, location <= Int.max - length else { return nil }
        return NSRange(location: location, length: length)
    }

    private static func decodeAttachment(_ raw: [String: Any], context: Context) -> NativeRichReference? {
        if let serialization = raw["WFSerializationType"] as? String,
           ["WFTextTokenAttachment", "WFVariableAttachment"].contains(serialization),
           let payload = raw["Value"] as? [String: Any] {
            guard Set(raw.keys) == ["WFSerializationType", "Value"] else { return nil }
            return decodeReference(payload, context: context)
        }
        return decodeReference(raw, context: context)
    }

    private static func decodeReference(_ raw: [String: Any], context: Context) -> NativeRichReference? {
        let knownKeys: Set<String> = ["Type", "OutputUUID", "OutputName", "VariableName", "Variable", "PropertyName",
                                      "Aggrandizements", "Prompt", "UUID"]
        guard Set(raw.keys).isSubset(of: knownKeys),
              let type = raw["Type"] as? String else { return nil }
        for key in ["OutputUUID", "OutputName", "VariableName", "Variable", "PropertyName", "Prompt", "UUID"] {
            if let value = raw[key], !(value is String) { return nil }
        }
        let global = context.metadata?.globalIcons[type]
        let known = type == "ActionOutput" || type == "Variable" || global != nil
        guard known else { return nil }
        let outputUUID = raw["OutputUUID"] as? String ?? raw["UUID"] as? String
        let normalizedUUID = outputUUID.flatMap { UUID(uuidString: $0)?.uuidString }
        let producer = type == "ActionOutput" ? normalizedUUID.flatMap { context.producers[$0] } : nil
        if type == "ActionOutput", normalizedUUID == nil { return nil }
        var name = raw["OutputName"] as? String ?? raw["VariableName"] as? String
            ?? raw["Variable"] as? String ?? raw["PropertyName"] as? String
        if type == "ActionOutput", name == nil {
            name = producer?.parameters["CustomOutputName"] as? String
        }
        if type == "Variable", name?.isEmpty != false { return nil }
        if let label = context.metadata?.globalLabels[type] { name = label }
        if let label = name.flatMap({ context.metadata?.globalLabels[$0] }) { name = label }
        var label = name ?? type
        if let prompt = raw["Prompt"] as? String, !prompt.isEmpty { label += ": \"\(prompt)\"" }
        var modifiers: [String] = []
        if let aggrandizements = raw["Aggrandizements"] {
            guard let items = aggrandizements as? [[String: Any]] else { return nil }
            for item in items {
                guard let kind = item["Type"] as? String else { return nil }
                switch kind {
                case "WFDictionaryValueVariableAggrandizement":
                    guard Set(item.keys) == ["Type", "DictionaryKey"],
                          let key = item["DictionaryKey"] as? String else { return nil }
                    modifiers.append(key)
                case "WFCoercionVariableAggrandizement":
                    guard Set(item.keys) == ["Type", "CoercionItemClass"],
                          let value = item["CoercionItemClass"] as? String else { return nil }
                    modifiers.append(context.metadata?.coercions[value] ?? value)
                case "WFPropertyVariableAggrandizement":
                    guard Set(item.keys) == ["Type", "PropertyName"],
                          let property = item["PropertyName"] as? String else { return nil }
                    modifiers.append(property)
                default:
                    // Preserve every unknown modifier field through the full
                    // typed fallback instead of displaying only its kind.
                    return nil
                }
            }
        }
        return NativeRichReference(label: label, type: type, outputUUID: outputUUID,
                                   modifiers: modifiers, producerIndex: producer?.id,
                                   producerIdentifier: producer?.identifier,
                                   icon: global ?? (type == "ActionOutput" ? "wand_stars" : "f_cursive"))
    }
}
