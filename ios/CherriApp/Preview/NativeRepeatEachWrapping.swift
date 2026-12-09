import Foundation
import CoreFoundation

/// A literal list wrapper built by the original compiler, including its real
/// discard binding. No native action or language behavior is invented.
enum NativeRepeatEachWrapping {
    private static func header(items: [String]) throws -> String {
        guard (1...64).contains(items.count), items.allSatisfy({ $0.utf8.count <= 4_096 }) else {
            throw NativeStructureError.unsupported
        }
        // The existing payload has no use of a new loop variable. Original
        // Cherri's discard binding emits the loop without an unused named write.
        let values = items.map(NativeSourceExpressionIndex.quoted).joined(separator: ", ")
        return "for _ in [\(values)] {"
    }

    static func prepareSource(original: CompiledShortcut, actionIndices: [Int], items: [String]) throws -> String {
        try NativeShortcutStructureEditor(compiled: original).prepareWrappingSource(
            actionIndices, openingLines: [header(items: items)], closingLines: ["}"],
            introducesGeneratedNumber: false).source
    }

    static func templateRequest(for original: CompiledShortcut, items: [String]) throws -> CherriEditorBuildRequest {
        guard original.actualMode == "v2" else { throw NativeStructureError.unsupported }
        _ = try NativeShortcutStructureEditor(compiled: original)
        let authored = try header(items: items)
        let replaced = original.sourceRequest.replacingSource(authored + "\nwait(0)\n}\n")
        return CherriEditorBuildRequest(source: replaced.source, mode: "v2", name: replaced.name,
                                        buildProfile: replaced.buildProfile, document: replaced.document)
    }

    static func plan(original: CompiledShortcut, actionIndex: Int, actionIndices: [Int]? = nil, items: [String],
                     compiledTemplate: CompiledShortcut) throws -> NativeShortcutStructureEditor.Plan {
        let request = try templateRequest(for: original, items: items)
        let authored = try header(items: items)
        guard compiledTemplate.sourceRequest == request, compiledTemplate.actualMode == "v2" else {
            throw NativeStructureError.stale
        }
        _ = try NativeShortcutStructureEditor(compiled: compiledTemplate)
        guard let root = try PropertyListSerialization.propertyList(
            from: compiledTemplate.plist, options: [], format: nil) as? [String: Any],
              let actions = root["WFWorkflowActions"] as? [[String: Any]], actions.count == 5,
              let map = compiledTemplate.previewSourceMap else { throw NativeStructureError.invalidGraph }
        func identifier(_ index: Int) -> String? { actions[index]["WFWorkflowActionIdentifier"] as? String }
        func parameters(_ index: Int) -> [String: Any]? { actions[index]["WFWorkflowActionParameters"] as? [String: Any] }
        let bytes = Array(request.source.utf8)
        let payload = map.entries.filter {
            $0.actionIndex == 2 && $0.callStart >= 0 && $0.callStart < $0.callEnd && $0.callEnd <= bytes.count &&
                bytes[$0.callStart..<$0.callEnd].elementsEqual("wait(0)".utf8)
        }
        guard payload.count == 1,
              identifier(0) == "is.workflow.actions.list",
              identifier(1) == "is.workflow.actions.repeat.each",
              identifier(2) == "is.workflow.actions.delay",
              identifier(3) == "is.workflow.actions.repeat.each",
              identifier(4) == "is.workflow.actions.nothing",
              let opener = parameters(1), let closer = parameters(3),
              let group = opener["GroupingIdentifier"] as? String, !group.isEmpty,
              closer["GroupingIdentifier"] as? String == group,
              controlMode(opener) == 0, controlMode(closer) == 2 else {
            throw NativeStructureError.invalidGraph
        }
        return try NativeShortcutStructureEditor(compiled: original).planWrapping(
            actionIndices ?? [actionIndex], header: authored, prefix: Array(actions[0..<2]),
            suffix: [actions[3]], generatedNumberPositions: [])
    }

    private static func controlMode(_ p: [String: Any]) -> Int? {
        guard let value = p["WFControlFlowMode"] as? NSNumber,
              CFGetTypeID(value) != CFBooleanGetTypeID(), [0.0, 2.0].contains(value.doubleValue) else { return nil }
        return value.intValue
    }

    @MainActor
    static func apply(_ items: [String], actionIndex: Int, actionIndices: [Int]? = nil, transaction: CherriPreviewEditTransaction,
                      operations: CherriPreviewEditTransaction.Operations,
                      isCurrent: () -> Bool,
                      prepared: ((NativeShortcutStructureEditor.Plan) -> Void)? = nil,
                      publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        guard !Task.isCancelled, isCurrent() else { return false }
        let original = transaction.original
        let request = try templateRequest(for: original, items: items)
        let template = try await operations.compile(request)
        guard !Task.isCancelled, isCurrent() else { return false }
        let proposed = try plan(original: original, actionIndex: actionIndex, actionIndices: actionIndices, items: items, compiledTemplate: template)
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
