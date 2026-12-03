import Foundation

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
        let prefix = "is.workflow.actions."
        let key = identifier.hasPrefix(prefix) ? String(identifier.dropFirst(prefix.count)) : identifier
        return actions[key] ?? defaultHeader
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
        var groups: [String] = []
        return actions.enumerated().map { index, action in
            let identifier = action["WFWorkflowActionIdentifier"] as? String ?? "Unknown Action"
            let parameters = action["WFWorkflowActionParameters"] as? [String: Any] ?? [:]
            let mode = parameters["WFControlFlowMode"] as? Int
            let group = parameters["GroupingIdentifier"] as? String
            let isBoundary = group != nil && group == groups.last
            let depth = mode == 1 || mode == 2
                ? max(0, groups.count - (isBoundary ? 1 : 0))
                : groups.count
            if mode == 0, let group { groups.append(group) }
            if mode == 2, isBoundary { groups.removeLast() }
            return Self(id: index, identifier: identifier, parameters: parameters, controlMode: mode, depth: depth)
        }
    }
}
