import Foundation
import CoreFoundation

/// A cross-scope move is admitted only for a self-contained native region.
/// This is a conservative dependency proof, not a model of runtime values.
/// The existing editor still verifies the complete rebuilt original graph.
enum NativeStructureTransferSafety {
    private static let maximumNesting = 128

    static func requireClosedRegion(_ actions: [[String: Any]], range: Range<Int>,
                                    dominatingInputs: Set<String> = []) throws {
        guard !range.isEmpty, range.lowerBound >= 0, range.upperBound <= actions.count else {
            throw NativeStructureError.invalidGraph
        }
        func parameters(_ action: [String: Any]) throws -> [String: Any] {
            guard let raw = action["WFWorkflowActionParameters"] else { return [:] }
            guard let result = raw as? [String: Any] else { throw NativeStructureError.invalidGraph }
            return result
        }
        // Unknown implicit Previous readers cannot be recognized from UUIDs.
        // Admit only the finite original literal/control contract throughout
        // the workflow, including actions outside the moved region.
        guard actions.last?["WFWorkflowActionIdentifier"] as? String == "is.workflow.actions.nothing",
              range.upperBound < actions.count else { throw NativeStructureError.unsupported }
        var implicitOutputs = Set<String>()
        for action in actions {
            let values = try parameters(action)
            guard values["WFVariableName"] == nil,
                  let identifier = action["WFWorkflowActionIdentifier"] as? String,
                  knownInputContract(identifier, values) else { throw NativeStructureError.unsupported }
            if values["WFControlFlowMode"] != nil || identifier == "is.workflow.actions.delay"
                || identifier == "is.workflow.actions.showresult",
               let id = values["UUID"] as? String {
                implicitOutputs.insert(id.lowercased())
            }
        }
        var owned = Set<String>()
        for index in range {
            let values = try parameters(actions[index])
            if let raw = values["UUID"] {
                guard let id = raw as? String, UUID(uuidString: id) != nil,
                      owned.insert(id.lowercased()).inserted else {
                    throw NativeStructureError.invalidGraph
                }
            }
            // Named writes can be consumed without an ActionOutput UUID.
            // Their external effects cannot be proved closed by this contract.
            guard values["WFVariableName"] == nil else { throw NativeStructureError.unsupported }
        }
        // The source planner may prove an existing authored definition
        // dominates the destination. No missing/internal producer can be
        // introduced by this set, and outgoing dependencies remain closed.
        if !dominatingInputs.isEmpty {
            var externalCounts: [String: Int] = [:]
            for index in actions.indices where !range.contains(index) {
                if let id = try parameters(actions[index])["UUID"] as? String {
                    externalCounts[id.lowercased(), default: 0] += 1
                }
            }
            guard dominatingInputs.allSatisfy({ UUID(uuidString: $0) != nil && externalCounts[$0] == 1 }),
                  dominatingInputs.isDisjoint(with: owned),
                  dominatingInputs.isDisjoint(with: implicitOutputs) else {
                throw NativeStructureError.unsupported
            }
        }
        var visited = 0
        func references(_ value: Any, depth: Int = 0,
                        isActionParameters: Bool = false) throws -> Set<String> {
            visited += 1
            guard visited <= 100_000, depth <= maximumNesting else { throw NativeStructureError.unsupported }
            if let dictionary = value as? [String: Any] {
                var result = Set<String>()
                if !isActionParameters, let rawType = dictionary["Type"] {
                    if let type = rawType as? String, type == "ActionOutput" {
                        guard let raw = dictionary["OutputUUID"] as? String,
                              UUID(uuidString: raw) != nil else {
                            throw NativeStructureError.invalidGraph
                        }
                        result.insert(raw.lowercased())
                    } else if rawType as? String == "Variable", knownInputEnvelope(dictionary) {
                        // The native input envelope has a fixed Variable key
                        // containing an explicit ActionOutput attachment. It
                        // is distinct from a named/context-bound variable.
                        // The recursive walk below records the actual UUID.
                    } else {
                        // The original wire also has context-bound variable
                        // carriers. Do not guess their scope from a name or
                        // treat an unfamiliar discriminator as independent.
                        // Even literal dictionaries with such a Type key are
                        // conservatively outside this closed-region contract.
                        throw NativeStructureError.unsupported
                    }
                }
                for item in dictionary.values {
                    result.formUnion(try references(item, depth: depth + 1))
                }
                return result
            }
            if let array = value as? [Any] {
                var result = Set<String>()
                for item in array {
                    result.formUnion(try references(item, depth: depth + 1))
                }
                return result
            }
            return []
        }
        for (index, action) in actions.enumerated() {
            let inside = range.contains(index)
            let refs = try references(parameters(action), isActionParameters: true)
            // Controls, Delay and Show Result can relay implicit Previous through their
            // own UUIDs even outside the moved region. No such result may be
            // observed anywhere, including inside the moved region.
            guard refs.isDisjoint(with: implicitOutputs) else { throw NativeStructureError.unsupported }
            if inside {
                guard refs.isSubset(of: owned.union(dominatingInputs)) else { throw NativeStructureError.unsupported }
            } else {
                guard refs.isDisjoint(with: owned) else { throw NativeStructureError.unsupported }
            }
        }
    }

    /// Deliberately finite. InputPassthrough on Wait/Menu/If is not an input
    /// reset. With contextual carriers/control results globally unobserved and
    /// terminal Nothing, that implicit stream has no admitted observer.
    /// Source: retained macOS-27 builtin-actions.json SHA8fb30359 and original
    /// backend/control.go de80a0e0, lower/literal_text_carriers.go dd66d79a.
    private static func knownInputContract(_ id: String, _ p: [String: Any]) -> Bool {
        if let raw = p["WFControlFlowMode"] {
            guard let mode = raw as? NSNumber, CFGetTypeID(mode) != CFBooleanGetTypeID(),
                  [0.0, 1.0, 2.0].contains(mode.doubleValue),
                  NativeStructureSourceRegion.Kind(identifier: id) != nil else { return false }
            if mode.intValue == 2 { return true }
            if mode.intValue == 1 {
                return id == "is.workflow.actions.conditional" || id == "is.workflow.actions.choosefrommenu"
            }
            switch id {
            case "is.workflow.actions.conditional":
                // Compound/opaque predicate wrappers remain outside this
                // first contract. A complete original rebuild is still needed.
                guard p["WFConditions"] == nil,
                      let condition = p["WFCondition"] as? NSNumber,
                      CFGetTypeID(condition) != CFBooleanGetTypeID(),
                      condition.doubleValue.isFinite,
                      condition.doubleValue.rounded() == condition.doubleValue else { return false }
                return knownExplicitValue(p["WFInput"])
            case "is.workflow.actions.repeat.count":
                return knownNumber(p["WFRepeatCount"])
            case "is.workflow.actions.repeat.each":
                return knownExplicitValue(p["WFInput"])
            case "is.workflow.actions.choosefrommenu":
                guard knownText(p["WFMenuPrompt"]), let items = p["WFMenuItems"] as? [Any],
                      !items.isEmpty else { return false }
                return items.allSatisfy { item in
                    if item is String { return true }
                    guard let row = item as? [String: Any],
                          let type = row["WFItemType"] as? NSNumber,
                          CFGetTypeID(type) != CFBooleanGetTypeID(), type.doubleValue == 0 else { return false }
                    return knownText(row["WFValue"])
                }
            default: return false
            }
        }
        switch id {
        case "is.workflow.actions.delay": return knownNumber(p["WFDelayTime"])
        case "is.workflow.actions.number": return knownNumber(p["WFNumberActionNumber"])
        case "is.workflow.actions.gettext": return knownText(p["WFTextActionText"])
        // Retained Apple builtin metadata declares Show Result's Text as its
        // explicit input and InputPassthrough=true. Its implicit output is
        // separately protected above, just like controls and Delay.
        case "is.workflow.actions.showresult":
            if let number = p["Text"] as? NSNumber, CFGetTypeID(number) == CFBooleanGetTypeID() { return true }
            return knownExplicitValue(p["Text"])
        // Get Clipboard has no workflow input in the same original metadata.
        case "is.workflow.actions.getclipboard": return true
        // Original List metadata has no workflow input and returns its explicit
        // literal items. Admit only the retained text-item writer contract.
        case "is.workflow.actions.list":
            guard let items = p["WFItems"] as? [Any] else { return false }
            return items.allSatisfy { item in
                if item is String { return true }
                guard let row = item as? [String: Any],
                      Set(row.keys) == Set(["WFItemType", "WFValue"]),
                      let type = row["WFItemType"] as? NSNumber,
                      CFGetTypeID(type) != CFBooleanGetTypeID(), type.doubleValue == 0 else { return false }
                return knownText(row["WFValue"])
            }
        case "is.workflow.actions.nothing": return true
        default:
            // Even a field named WFInput cannot establish the input contract
            // of an arbitrary provider or native escape.
            return false
        }
    }

    private static func knownNumber(_ value: Any?) -> Bool {
        guard let value else { return false }
        if let n = value as? NSNumber {
            return CFGetTypeID(n) != CFBooleanGetTypeID() && n.doubleValue.isFinite
        }
        if let text = value as? String, let n = Double(text) { return n.isFinite }
        return knownReference(value)
    }

    private static func knownText(_ value: Any?) -> Bool {
        guard let value else { return false }
        if value is String { return true }
        if knownReference(value) { return true }
        guard let wrapper = value as? [String: Any],
              Set(wrapper.keys) == Set(["WFSerializationType", "Value"]),
              wrapper["WFSerializationType"] as? String == "WFTextTokenString",
              let content = wrapper["Value"] as? [String: Any],
              Set(content.keys) == Set(["string", "attachmentsByRange"]),
              content["string"] is String,
              let attachments = content["attachmentsByRange"] as? [String: Any] else { return false }
        return attachments.values.allSatisfy { knownReference($0) }
    }

    private static func knownExplicitValue(_ value: Any?) -> Bool {
        guard let value else { return false }
        return knownText(value) || knownNumber(value) || knownInputEnvelope(value)
    }

    /// Exact envelope emitted by original language_backend_adapter.go emitRaw
    /// (SHA70ec9145), independently present in original C bridge fixtures.
    /// Named variables, Repeat Item and unknown carriers do not satisfy it.
    private static func knownInputEnvelope(_ value: Any?) -> Bool {
        guard let dictionary = value as? [String: Any],
              Set(dictionary.keys) == Set(["Type", "Variable"]),
              dictionary["Type"] as? String == "Variable",
              let attachment = dictionary["Variable"] as? [String: Any],
              Set(attachment.keys) == Set(["WFSerializationType", "Value"]),
              attachment["WFSerializationType"] as? String == "WFTextTokenAttachment",
              let reference = attachment["Value"] as? [String: Any],
              reference["Type"] as? String == "ActionOutput" else { return false }
        return knownReference(reference)
    }

    private static func knownReference(_ value: Any, depth: Int = 0) -> Bool {
        guard depth <= maximumNesting,
              let dictionary = value as? [String: Any] else { return false }
        if dictionary["WFSerializationType"] as? String == "WFTextTokenAttachment" {
            guard Set(dictionary.keys) == Set(["WFSerializationType", "Value"]),
                  let inner = dictionary["Value"] else { return false }
            return knownReference(inner, depth: depth + 1)
        }
        guard dictionary["Type"] as? String == "ActionOutput",
              Set(dictionary.keys).isSubset(of: Set(["Type", "OutputUUID", "OutputName"])),
              let id = dictionary["OutputUUID"] as? String, UUID(uuidString: id) != nil else { return false }
        if let name = dictionary["OutputName"], !(name is String) { return false }
        return true
    }

}
