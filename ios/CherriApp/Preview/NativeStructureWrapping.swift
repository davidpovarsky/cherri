import Foundation
import CoreFoundation

/// Authored control syntax and original-compiler templates. This never
/// decompiles a plist into replacement source.
enum NativeStructureWrapping {
    enum Wrapper: Equatable, Sendable {
        case conditional(Bool)
        case repeatCount(Int)

        var header: String {
            get throws {
                switch self {
                case .conditional(let condition):
                    return condition ? "if true {" : "if false {"
                case .repeatCount(let count):
                    guard (1...1_000_000).contains(count) else {
                        throw NativeStructureError.unsupported
                    }
                    return "repeat \(count) {"
                }
            }
        }

        var templateSource: String {
            get throws { try header + "\nwait(0)\n}\n" }
        }

        fileprivate var identifier: String {
            switch self {
            case .conditional: return "is.workflow.actions.conditional"
            case .repeatCount: return "is.workflow.actions.repeat.count"
            }
        }

        fileprivate var prefixCount: Int {
            switch self {
            case .conditional: return 2
            case .repeatCount: return 1
            }
        }
    }

    /// Only this file can construct a template, from a bound original compile.
    /// The planner does not accept caller-authored native control parameters.
    struct Template {
        let header: String
        let prefix: [[String: Any]]
        let suffix: [[String: Any]]
        let generatedNumberPositions: [Int]

        fileprivate init(header: String, prefix: [[String: Any]],
                         suffix: [[String: Any]], generatedNumberPositions: [Int]) {
            self.header = header
            self.prefix = prefix
            self.suffix = suffix
            self.generatedNumberPositions = generatedNumberPositions
        }
    }

    static func prepareSource(original: CompiledShortcut, actionIndices: [Int],
                              wrapper: Wrapper) throws -> String {
        let introducesNumber: Bool
        if case .conditional = wrapper { introducesNumber = true } else { introducesNumber = false }
        return try NativeShortcutStructureEditor(compiled: original).prepareWrappingSource(
            actionIndices, openingLines: [wrapper.header], closingLines: ["}"],
            introducesGeneratedNumber: introducesNumber).source
    }

    static func templateRequest(for original: CompiledShortcut,
                                wrapper: Wrapper) throws -> CherriEditorBuildRequest {
        guard original.actualMode == "v2" else { throw NativeStructureError.unsupported }
        _ = try NativeShortcutStructureEditor(compiled: original)
        let replaced = original.sourceRequest.replacingSource(try wrapper.templateSource)
        // The original document may have selected V2 with a directive under
        // auto mode. The closed template has no document directives.
        return CherriEditorBuildRequest(source: replaced.source, mode: "v2",
                                        name: replaced.name, buildProfile: replaced.buildProfile,
                                        document: replaced.document)
    }

    static func plan(original: CompiledShortcut, actionIndex: Int, actionIndices: [Int]? = nil,
                     wrapper: Wrapper, compiledTemplate: CompiledShortcut) throws
        -> NativeShortcutStructureEditor.Plan {
        let expectedRequest = try templateRequest(for: original, wrapper: wrapper)
        guard compiledTemplate.sourceRequest == expectedRequest,
              compiledTemplate.actualMode == "v2" else { throw NativeStructureError.stale }
        _ = try NativeShortcutStructureEditor(compiled: compiledTemplate)
        guard let root = try PropertyListSerialization.propertyList(
            from: compiledTemplate.plist, options: [], format: nil) as? [String: Any],
              let actions = root["WFWorkflowActions"] as? [[String: Any]],
              actions.count == wrapper.prefixCount + 3,
              let map = compiledTemplate.previewSourceMap else {
            throw NativeStructureError.invalidGraph
        }
        let bytes = Array(expectedRequest.source.utf8)
        let payloadIndex = wrapper.prefixCount
        let payloadOrigins = map.entries.filter {
            $0.actionIndex == payloadIndex && $0.callStart >= 0 &&
            $0.callStart < $0.callEnd && $0.callEnd <= bytes.count &&
            bytes[$0.callStart..<$0.callEnd].elementsEqual("wait(0)".utf8)
        }
        guard payloadOrigins.count == 1,
              actions[payloadIndex]["WFWorkflowActionIdentifier"] as? String == "is.workflow.actions.delay",
              actions.last?["WFWorkflowActionIdentifier"] as? String == "is.workflow.actions.nothing",
              let opener = actions[payloadIndex - 1]["WFWorkflowActionParameters"] as? [String: Any],
              let closer = actions[payloadIndex + 1]["WFWorkflowActionParameters"] as? [String: Any],
              actions[payloadIndex - 1]["WFWorkflowActionIdentifier"] as? String == wrapper.identifier,
              actions[payloadIndex + 1]["WFWorkflowActionIdentifier"] as? String == wrapper.identifier,
              let group = opener["GroupingIdentifier"] as? String, !group.isEmpty,
              closer["GroupingIdentifier"] as? String == group,
              controlMode(opener) == 0, controlMode(closer) == 2 else {
            throw NativeStructureError.invalidGraph
        }
        var generatedNumbers: [Int] = []
        if case .conditional = wrapper {
            guard actions[0]["WFWorkflowActionIdentifier"] as? String == "is.workflow.actions.number",
                  let number = actions[0]["WFWorkflowActionParameters"] as? [String: Any],
                  number["CustomOutputName"] as? String == "Number" else {
                throw NativeStructureError.invalidGraph
            }
            generatedNumbers = [0]
        }
        let template = Template(header: try wrapper.header,
                                prefix: Array(actions[..<payloadIndex]),
                                suffix: [actions[payloadIndex + 1]],
                                generatedNumberPositions: generatedNumbers)
        return try NativeShortcutStructureEditor(compiled: original)
            .planWrapping(actionIndices ?? [actionIndex], header: template.header, prefix: template.prefix,
                          suffix: template.suffix,
                          generatedNumberPositions: template.generatedNumberPositions)
    }

    private static func controlMode(_ parameters: [String: Any]) -> Int? {
        guard let value = parameters["WFControlFlowMode"] as? NSNumber,
              CFGetTypeID(value) != CFBooleanGetTypeID(),
              [0.0, 2.0].contains(value.doubleValue) else { return nil }
        return value.intValue
    }

    /// A successful edit has one publication after two original compiles.
    /// Every suspension rechecks the exact transaction generation.
    @MainActor
    static func apply(_ wrapper: Wrapper, actionIndex: Int, actionIndices: [Int]? = nil,
                      transaction: CherriPreviewEditTransaction,
                      operations: CherriPreviewEditTransaction.Operations,
                      isCurrent: () -> Bool,
                      prepared: ((NativeShortcutStructureEditor.Plan) -> Void)? = nil,
                      publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        guard !Task.isCancelled, isCurrent() else { return false }
        let original = transaction.original
        let request = try templateRequest(for: original, wrapper: wrapper)
        guard !Task.isCancelled, isCurrent() else { return false }
        let template = try await operations.compile(request)
        guard !Task.isCancelled, isCurrent() else { return false }
        let plan = try Self.plan(original: original, actionIndex: actionIndex, actionIndices: actionIndices,
                            wrapper: wrapper, compiledTemplate: template)
        guard let source = plan.source else { throw NativeStructureError.unsafeSource }
        guard !Task.isCancelled, isCurrent() else { return false }
        let rebuildRequest = original.sourceRequest.replacingSource(source)
        let rebuilt = try await operations.compile(rebuildRequest)
        guard !Task.isCancelled, isCurrent() else { return false }
        guard rebuilt.sourceRequest == rebuildRequest,
              rebuilt.actualMode == original.actualMode else {
            throw NativeStructureError.stale
        }
        try plan.verify(rebuilt.plist)
        guard !Task.isCancelled, isCurrent() else { return false }
        prepared?(plan)
        try publish(source, rebuilt)
        return true
    }
}
