import Foundation

/// The visible editor delegates to the same source-bound operations qualified
/// by the original Swift/C bridge suites.
enum NativeStructureWrapRequest: Equatable, Sendable {
    case conditional(Bool)
    case repeatCount(Int)
    case repeatEach([String])
    case menu(NativeMenuWrapping.Configuration)

    enum Kind: String, CaseIterable, Identifiable {
        case conditional = "Wrap in If"
        case repeatCount = "Wrap in Repeat"
        case repeatEach = "Wrap in Repeat Each"
        case menu = "Wrap in Menu"

        var id: String { rawValue }
        var symbol: String {
            switch self {
            case .conditional: return "arrow.triangle.branch"
            case .repeatCount: return "repeat"
            case .repeatEach: return "repeat.circle"
            case .menu: return "list.bullet"
            }
        }
    }

    /// Prepare exact source synchronously. The existing wrapper compiler and
    /// native plan still provide the only authority for adopting the preview.
    @MainActor
    func prepareSource(actionIndex: Int, actionIndices: [Int]? = nil, original: CompiledShortcut,
                       operations: CherriPreviewEditTransaction.Operations? = nil) throws -> NativeStructureWrapPreparation {
        let operations = operations ?? .live
        let indices = actionIndices ?? [actionIndex]
        switch self {
        case .conditional(let value):
            let wrapper = NativeStructureWrapping.Wrapper.conditional(value)
            return NativeStructureWrapPreparation(
                source: try NativeStructureWrapping.prepareSource(original: original, actionIndices: indices, wrapper: wrapper),
                templateRequest: try NativeStructureWrapping.templateRequest(for: original, wrapper: wrapper),
                compile: operations.compile,
                makePlan: { try NativeStructureWrapping.plan(original: original, actionIndex: actionIndex,
                    actionIndices: indices, wrapper: wrapper, compiledTemplate: $0) })
        case .repeatCount(let value):
            let wrapper = NativeStructureWrapping.Wrapper.repeatCount(value)
            return NativeStructureWrapPreparation(
                source: try NativeStructureWrapping.prepareSource(original: original, actionIndices: indices, wrapper: wrapper),
                templateRequest: try NativeStructureWrapping.templateRequest(for: original, wrapper: wrapper),
                compile: operations.compile,
                makePlan: { try NativeStructureWrapping.plan(original: original, actionIndex: actionIndex,
                    actionIndices: indices, wrapper: wrapper, compiledTemplate: $0) })
        case .repeatEach(let items):
            return NativeStructureWrapPreparation(
                source: try NativeRepeatEachWrapping.prepareSource(original: original, actionIndices: indices, items: items),
                templateRequest: try NativeRepeatEachWrapping.templateRequest(for: original, items: items),
                compile: operations.compile,
                makePlan: { try NativeRepeatEachWrapping.plan(original: original, actionIndex: actionIndex,
                    actionIndices: indices, items: items, compiledTemplate: $0) })
        case .menu(let configuration):
            return NativeStructureWrapPreparation(
                source: try NativeMenuWrapping.prepareSource(original: original, actionIndices: indices, configuration: configuration),
                templateRequest: try NativeMenuWrapping.templateRequest(for: original, configuration: configuration),
                compile: operations.compile,
                makePlan: { try NativeMenuWrapping.plan(original: original, actionIndex: actionIndex,
                    actionIndices: indices, configuration: configuration, compiledTemplate: $0) })
        }
    }

    @MainActor
    func apply(actionIndex: Int, actionIndices: [Int]? = nil, transaction: CherriPreviewEditTransaction,
               isCurrent: () -> Bool,
               prepared: ((NativeShortcutStructureEditor.Plan) -> Void)? = nil,
               publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        switch self {
        case .conditional(let value):
            return try await NativeStructureWrapping.apply(
                .conditional(value), actionIndex: actionIndex, actionIndices: actionIndices, transaction: transaction,
                operations: .live, isCurrent: isCurrent, prepared: prepared, publish: publish)
        case .repeatCount(let value):
            return try await NativeStructureWrapping.apply(
                .repeatCount(value), actionIndex: actionIndex, actionIndices: actionIndices, transaction: transaction,
                operations: .live, isCurrent: isCurrent, prepared: prepared, publish: publish)
        case .repeatEach(let items):
            return try await NativeRepeatEachWrapping.apply(
                items, actionIndex: actionIndex, actionIndices: actionIndices, transaction: transaction,
                operations: .live, isCurrent: isCurrent, prepared: prepared, publish: publish)
        case .menu(let configuration):
            return try await NativeMenuWrapping.apply(
                configuration, actionIndex: actionIndex, actionIndices: actionIndices, transaction: transaction,
                operations: .live, isCurrent: isCurrent, prepared: prepared, publish: publish)
        }
    }
}


/// A bounded proof cache for one exact source Undo entry. It owns no document,
/// view state or publication callback. An obsolete waiter can finish only this
/// immutable template proof; Workspace rechecks its live request/generations
/// after awaiting it and again after the actual source compilation.
@MainActor
final class NativeStructureWrapPreparation {
    let source: String
    let templateRequest: CherriEditorBuildRequest
    private let compile: (CherriEditorBuildRequest) async throws -> CompiledShortcut
    private let makePlan: (CompiledShortcut) throws -> NativeShortcutStructureEditor.Plan
    private var plan: NativeShortcutStructureEditor.Plan?
    private var inFlight: (id: UUID, task: Task<Void, Error>)?

    fileprivate init(source: String, templateRequest: CherriEditorBuildRequest,
                     compile: @escaping (CherriEditorBuildRequest) async throws -> CompiledShortcut,
                     makePlan: @escaping (CompiledShortcut) throws -> NativeShortcutStructureEditor.Plan) {
        self.source = source
        self.templateRequest = templateRequest
        self.compile = compile
        self.makePlan = makePlan
    }

    func prepareVerification() async throws {
        if plan != nil { return }
        let active: (id: UUID, task: Task<Void, Error>)
        if let inFlight {
            active = inFlight
        } else {
            let task = Task<Void, Error> { @MainActor in
                let template = try await compile(templateRequest)
                try Task.checkCancellation()
                guard template.sourceRequest == templateRequest, template.actualMode == "v2" else {
                    throw NativeStructureError.stale
                }
                let verified = try makePlan(template)
                guard let verifiedSource = verified.source,
                      verifiedSource.utf8.elementsEqual(source.utf8) else {
                    throw NativeStructureError.unsafeSource
                }
                plan = verified
            }
            active = (UUID(), task)
            inFlight = active
        }
        do {
            try await active.task.value
            if inFlight?.id == active.id { inFlight = nil }
        } catch {
            if inFlight?.id == active.id { inFlight = nil }
            throw error
        }
    }

    func verify(_ plist: Data) throws {
        guard let plan else { throw NativeStructureError.stale }
        try plan.verify(plist)
    }

    func identityOrder(for plist: Data) throws -> [Int?] {
        guard let plan else { throw NativeStructureError.stale }
        // The identity revision verifies this same plist before asking for its
        // order. Keep this method safe for other callers as well.
        try plan.verify(plist)
        return plan.identityOrder
    }
}
