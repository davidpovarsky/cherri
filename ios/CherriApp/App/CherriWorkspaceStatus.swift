import Foundation

/// Counts the actual native action array, never the catalog of available actions.
/// No change to the compiler, plist or generated action sequence is made here.
enum CherriWorkspaceStatus {
    static func actionCount(plist: Data) -> Int? {
        guard let root = try? PropertyListSerialization.propertyList(from: plist, options: [], format: nil),
              let workflow = root as? [String: Any],
              let actions = workflow["WFWorkflowActions"] as? [[String: Any]] else {
            return nil
        }
        return actions.count
    }

    static func compiledTitle(mode: String, plist: Data) -> String {
        let prefix = "Compiled · \(mode.uppercased())"
        guard let count = actionCount(plist: plist) else { return prefix }
        return "\(prefix) · \(count) \(count == 1 ? "action" : "actions")"
    }
}
