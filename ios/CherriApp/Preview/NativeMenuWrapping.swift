import Foundation
import CoreFoundation

/// Adds authored Menu delimiters around an authenticated original source region.
/// Only the original compiler supplies native actions; the plist is a proof.
enum NativeMenuWrapping {
    struct Configuration: Equatable, Sendable {
        let prompt: String
        let choices: [String]
        let selectedChoice: Int

        fileprivate func validate() throws {
            guard (1...64).contains(choices.count),
                  choices.indices.contains(selectedChoice),
                  prompt.utf8.count <= 16_384,
                  choices.allSatisfy({ $0.utf8.count <= 4_096 }),
                  Set(choices.map { Data($0.utf8) }).count == choices.count else {
                throw NativeStructureError.unsupported
            }
        }

        fileprivate var openingLines: [String] {
            var lines = ["menu(\(NativeSourceExpressionIndex.quoted(prompt))) {"]
            for index in 0..<selectedChoice {
                lines += ["case \(NativeSourceExpressionIndex.quoted(choices[index])) {",
                          "nothing()", "}"]
            }
            lines.append("case \(NativeSourceExpressionIndex.quoted(choices[selectedChoice])) {")
            return lines
        }

        fileprivate var closingLines: [String] {
            var lines = ["}"]
            for index in (selectedChoice + 1)..<choices.count {
                lines += ["case \(NativeSourceExpressionIndex.quoted(choices[index])) {",
                          "nothing()", "}"]
            }
            lines.append("}")
            return lines
        }

        fileprivate var templateSource: String {
            (openingLines + ["wait(0)"] + closingLines).joined(separator: "\n") + "\n"
        }
    }

    static func prepareSource(original: CompiledShortcut, actionIndices: [Int],
                              configuration: Configuration) throws -> String {
        try configuration.validate()
        return try NativeShortcutStructureEditor(compiled: original).prepareWrappingSource(
            actionIndices, openingLines: configuration.openingLines, closingLines: configuration.closingLines,
            introducesGeneratedNumber: false).source
    }

    static func templateRequest(for original: CompiledShortcut,
                                configuration: Configuration) throws -> CherriEditorBuildRequest {
        try configuration.validate()
        guard original.actualMode == "v2" else { throw NativeStructureError.unsupported }
        _ = try NativeShortcutStructureEditor(compiled: original)
        let replaced = original.sourceRequest.replacingSource(configuration.templateSource)
        return CherriEditorBuildRequest(source: replaced.source, mode: "v2",
                                        name: replaced.name, buildProfile: replaced.buildProfile,
                                        document: replaced.document)
    }

    static func plan(original: CompiledShortcut, actionIndex: Int, actionIndices: [Int]? = nil,
                     configuration: Configuration,
                     compiledTemplate: CompiledShortcut) throws -> NativeShortcutStructureEditor.Plan {
        let request = try templateRequest(for: original, configuration: configuration)
        guard compiledTemplate.sourceRequest == request,
              compiledTemplate.sourceRequest.source.utf8.elementsEqual(request.source.utf8),
              compiledTemplate.actualMode == "v2" else {
            throw NativeStructureError.stale
        }
        _ = try NativeShortcutStructureEditor(compiled: compiledTemplate)
        guard let root = try PropertyListSerialization.propertyList(
            from: compiledTemplate.plist, options: [], format: nil) as? [String: Any],
              let actions = root["WFWorkflowActions"] as? [[String: Any]],
              actions.count == 2 * configuration.choices.count + 3,
              let map = compiledTemplate.previewSourceMap else {
            throw NativeStructureError.invalidGraph
        }

        let payload = 2 * configuration.selectedChoice + 2
        let bytes = Array(request.source.utf8)
        let origins = map.entries.filter {
            $0.actionIndex == payload && $0.callStart >= 0 &&
            $0.callStart < $0.callEnd && $0.callEnd <= bytes.count &&
            bytes[$0.callStart..<$0.callEnd].elementsEqual("wait(0)".utf8)
        }
        guard origins.count == 1,
              identifier(actions[payload]) == "is.workflow.actions.delay",
              identifier(actions.last!) == "is.workflow.actions.nothing",
              let open = actions[0]["WFWorkflowActionParameters"] as? [String: Any],
              let group = open["GroupingIdentifier"] as? String, !group.isEmpty else {
            throw NativeStructureError.invalidGraph
        }

        func requireMarker(_ index: Int, mode: Int) throws {
            guard identifier(actions[index]) == "is.workflow.actions.choosefrommenu",
                  let parameters = actions[index]["WFWorkflowActionParameters"] as? [String: Any],
                  parameters["GroupingIdentifier"] as? String == group,
                  controlMode(parameters) == mode else {
                throw NativeStructureError.invalidGraph
            }
        }
        try requireMarker(0, mode: 0)
        for choice in configuration.choices.indices {
            try requireMarker(2 * choice + 1, mode: 1)
            if choice != configuration.selectedChoice {
                guard identifier(actions[2 * choice + 2]) == "is.workflow.actions.nothing" else {
                    throw NativeStructureError.invalidGraph
                }
            }
        }
        try requireMarker(actions.count - 2, mode: 2)

        return try NativeShortcutStructureEditor(compiled: original).planWrapping(
            actionIndices ?? [actionIndex], openingLines: configuration.openingLines,
            closingLines: configuration.closingLines,
            prefix: Array(actions[..<payload]),
            suffix: Array(actions[(payload + 1)..<(actions.count - 1)]),
            generatedNumberPositions: [])
    }

    private static func identifier(_ action: [String: Any]) -> String? {
        action["WFWorkflowActionIdentifier"] as? String
    }

    private static func controlMode(_ parameters: [String: Any]) -> Int? {
        guard let value = parameters["WFControlFlowMode"] as? NSNumber,
              CFGetTypeID(value) != CFBooleanGetTypeID(),
              [0.0, 1.0, 2.0].contains(value.doubleValue) else { return nil }
        return value.intValue
    }

    /// Preserve original source, document and generation across both real
    /// compiler requests, then publish exactly one fully verified edit.
    @MainActor
    static func apply(_ configuration: Configuration, actionIndex: Int, actionIndices: [Int]? = nil,
                      transaction: CherriPreviewEditTransaction,
                      operations: CherriPreviewEditTransaction.Operations,
                      isCurrent: () -> Bool,
                      prepared: ((NativeShortcutStructureEditor.Plan) -> Void)? = nil,
                      publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        guard !Task.isCancelled, isCurrent() else { return false }
        let original = transaction.original
        let request = try templateRequest(for: original, configuration: configuration)
        guard !Task.isCancelled, isCurrent() else { return false }
        let template = try await operations.compile(request)
        guard !Task.isCancelled, isCurrent() else { return false }
        let proposed = try plan(original: original, actionIndex: actionIndex, actionIndices: actionIndices,
                                configuration: configuration, compiledTemplate: template)
        guard let source = proposed.source else { throw NativeStructureError.unsafeSource }
        guard !Task.isCancelled, isCurrent() else { return false }
        let rebuildRequest = original.sourceRequest.replacingSource(source)
        let rebuilt = try await operations.compile(rebuildRequest)
        guard !Task.isCancelled, isCurrent() else { return false }
        guard rebuilt.sourceRequest == rebuildRequest,
              rebuilt.sourceRequest.source.utf8.elementsEqual(source.utf8),
              rebuilt.actualMode == original.actualMode else {
            throw NativeStructureError.stale
        }
        try proposed.verify(rebuilt.plist)
        guard !Task.isCancelled, isCurrent() else { return false }
        prepared?(proposed)
        try publish(source, rebuilt)
        return true
    }
}
