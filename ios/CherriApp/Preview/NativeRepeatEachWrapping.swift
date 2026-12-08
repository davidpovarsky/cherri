import Foundation
import CoreFoundation

/// A literal list wrapper built by the original compiler, including its real
/// generated loop binding. No native action or language behavior is invented.
enum NativeRepeatEachWrapping {
    private static func header(original: CompiledShortcut, items: [String]) throws -> (source: String, name: String) {
        guard (1...64).contains(items.count), items.allSatisfy({ $0.utf8.count <= 4_096 }) else {
            throw NativeStructureError.unsupported
        }
        var name = "cherriRepeatItem"
        var suffix = 2
        while original.sourceRequest.source.contains(name) {
            name = "cherriRepeatItem" + String(suffix)
            suffix += 1
        }
        let values = items.map(NativeSourceExpressionIndex.quoted).joined(separator: ", ")
        return ("for \(name) in [\(values)] {", name)
    }

    static func templateRequest(for original: CompiledShortcut, items: [String]) throws -> CherriEditorBuildRequest {
        guard original.actualMode == "v2" else { throw NativeStructureError.unsupported }
        _ = try NativeShortcutStructureEditor(compiled: original)
        let authored = try header(original: original, items: items)
        let replaced = original.sourceRequest.replacingSource(authored.source + "\nwait(0)\n}\n")
        return CherriEditorBuildRequest(source: replaced.source, mode: "v2", name: replaced.name,
                                        buildProfile: replaced.buildProfile, document: replaced.document)
    }

    static func plan(original: CompiledShortcut, actionIndex: Int, items: [String],
                     compiledTemplate: CompiledShortcut) throws -> NativeShortcutStructureEditor.Plan {
        let request = try templateRequest(for: original, items: items)
        let authored = try header(original: original, items: items)
        guard compiledTemplate.sourceRequest == request, compiledTemplate.actualMode == "v2" else {
            throw NativeStructureError.stale
        }
        _ = try NativeShortcutStructureEditor(compiled: compiledTemplate)
        guard let root = try PropertyListSerialization.propertyList(
            from: compiledTemplate.plist, options: [], format: nil) as? [String: Any],
              let actions = root["WFWorkflowActions"] as? [[String: Any]], actions.count == 6,
              let map = compiledTemplate.previewSourceMap else { throw NativeStructureError.invalidGraph }
        func identifier(_ index: Int) -> String? { actions[index]["WFWorkflowActionIdentifier"] as? String }
        func parameters(_ index: Int) -> [String: Any]? { actions[index]["WFWorkflowActionParameters"] as? [String: Any] }
        let bytes = Array(request.source.utf8)
        let payload = map.entries.filter {
            $0.actionIndex == 3 && $0.callStart >= 0 && $0.callStart < $0.callEnd && $0.callEnd <= bytes.count &&
                bytes[$0.callStart..<$0.callEnd].elementsEqual("wait(0)".utf8)
        }
        guard payload.count == 1,
              identifier(0) == "is.workflow.actions.list",
              identifier(1) == "is.workflow.actions.repeat.each",
              identifier(2) == "is.workflow.actions.setvariable",
              identifier(3) == "is.workflow.actions.delay",
              identifier(4) == "is.workflow.actions.repeat.each",
              identifier(5) == "is.workflow.actions.nothing",
              let opener = parameters(1), let closer = parameters(4),
              let group = opener["GroupingIdentifier"] as? String, !group.isEmpty,
              closer["GroupingIdentifier"] as? String == group,
              controlMode(opener) == 0, controlMode(closer) == 2,
              parameters(2)?["WFVariableName"] as? String == authored.name else {
            throw NativeStructureError.invalidGraph
        }
        return try NativeShortcutStructureEditor(compiled: original).planWrapping(
            actionIndex, header: authored.source, prefix: Array(actions[0..<3]),
            suffix: [actions[4]], generatedNumberPositions: [])
    }

    private static func controlMode(_ p: [String: Any]) -> Int? {
        guard let value = p["WFControlFlowMode"] as? NSNumber,
              CFGetTypeID(value) != CFBooleanGetTypeID(), [0.0, 2.0].contains(value.doubleValue) else { return nil }
        return value.intValue
    }

    @MainActor
    static func apply(_ items: [String], actionIndex: Int, transaction: CherriPreviewEditTransaction,
                      operations: CherriPreviewEditTransaction.Operations,
                      isCurrent: () -> Bool,
                      prepared: ((NativeShortcutStructureEditor.Plan) -> Void)? = nil,
                      publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        guard !Task.isCancelled, isCurrent() else { return false }
        let original = transaction.original
        let request = try templateRequest(for: original, items: items)
        let template = try await operations.compile(request)
        guard !Task.isCancelled, isCurrent() else { return false }
        let proposed = try plan(original: original, actionIndex: actionIndex, items: items, compiledTemplate: template)
        guard let source = proposed.source else { throw NativeStructureError.unsafeSource }
        let rebuildRequest = original.sourceRequest.replacingSource(source)
        let rebuilt = try await operations.compile(rebuildRequest)
        guard !Task.isCancelled, isCurrent() else { return false }
        guard rebuilt.sourceRequest == rebuildRequest, rebuilt.actualMode == original.actualMode else {
            throw NativeStructureError.stale
        }
        try proposed.verify(rebuilt.plist)
        guard !Task.isCancelled, isCurrent() else { return false }
        prepared?(proposed)
        try publish(source, rebuilt)
        return true
    }
}
