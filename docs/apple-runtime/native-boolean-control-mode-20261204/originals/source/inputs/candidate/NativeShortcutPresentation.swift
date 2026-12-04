import Foundation
import CoreFoundation

/// Generated from preview-shortcut's presentation registry, never a parallel
/// hand-maintained action catalog.
struct NativeShortcutPresentation: Decodable, Sendable {
    struct Group: Decodable, Sendable {
        let kind: String
        let start: String
        let middle: String?
        let end: String
    }
    struct Descriptor: Decodable, Sendable {
        let title: String?
        let icon: String?
        let color: String?
        let background: String?
        let parameters: [String: String]?
        let layout: Group?
    }
    let version: Int
    let defaultHeader: Descriptor
    let structuralParameterKeys: [String]
    let actions: [String: Descriptor]

    static func decode(_ data: Data) throws -> Self {
        let result = try JSONDecoder().decode(Self.self, from: data)
        guard result.version == 1 else { throw CocoaError(.fileReadCorruptFile) }
        return result
    }

    static let bundled: Self? = {
        guard let url = Bundle.main.url(forResource: "presentation", withExtension: "json", subdirectory: "ShortcutPresentation"),
              let data = try? Data(contentsOf: url) else { return nil }
        return try? decode(data)
    }()

    func descriptor(for identifier: String) -> Descriptor {
        actions[Self.actionKey(identifier)] ?? defaultHeader
    }

    func group(for identifier: String) -> (identifier: String, layout: Group)? {
        let key = Self.actionKey(identifier)
        guard let layout = actions[key]?.layout, layout.kind == "group" else { return nil }
        return (key, layout)
    }

    private static func actionKey(_ identifier: String) -> String {
        let prefix = "is.workflow.actions."
        return identifier.hasPrefix(prefix) ? String(identifier.dropFirst(prefix.count)) : identifier
    }
}

struct NativeShortcutAction: Identifiable {
    let id: Int
    let identifier: String
    let parameters: [String: Any]
    let controlMode: Int?
    let depth: Int

    static func decode(_ plist: Data) throws -> [Self] {
        guard let root = try PropertyListSerialization.propertyList(from: plist, options: [], format: nil) as? [String: Any],
              let actions = root["WFWorkflowActions"] as? [[String: Any]] else {
            throw CocoaError(.fileReadCorruptFile)
        }
        let presentation = NativeShortcutPresentation.bundled
        var groups: [(identifier: String, id: String)] = []
        return actions.enumerated().map { index, action in
            let identifier = action["WFWorkflowActionIdentifier"] as? String ?? "Unknown Action"
            let parameters = action["WFWorkflowActionParameters"] as? [String: Any] ?? [:]
            let booleanMode = (parameters["WFControlFlowMode"] as? NSNumber)
                .map { CFGetTypeID($0) == CFBooleanGetTypeID() } ?? false
            // This derived value also selects native card titles. A plist Bool
            // remains raw data, never an integer control-flow presentation mode.
            let mode = booleanMode ? nil : parameters["WFControlFlowMode"] as? Int
            var depth = groups.count
            // Opaque actions can own these parameter names without a group contract.
            if !booleanMode, let contract = presentation?.group(for: identifier),
               let group = parameters["GroupingIdentifier"] as? String, !group.isEmpty {
                if mode == 0 {
                    if !groups.contains(where: { $0.id.utf8.elementsEqual(group.utf8) }) {
                        groups.append((contract.identifier, group))
                    }
                } else if mode == 1 || mode == 2,
                          let open = groups.last, open.identifier == contract.identifier,
                          open.id.utf8.elementsEqual(group.utf8),
                          mode == 2 || contract.layout.middle?.isEmpty == false {
                    depth = groups.count - 1
                    if mode == 2 { groups.removeLast() }
                }
            }
            return Self(id: index, identifier: identifier, parameters: parameters, controlMode: mode, depth: depth)
        }
    }
}
