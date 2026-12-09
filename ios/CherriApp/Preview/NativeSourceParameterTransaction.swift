import Foundation
import CryptoKit

struct NativeSourceParameterEdit: Sendable {
    enum Origin: Sendable, Equatable {
        case sourceBrowser
        case nativeCard
    }

    let compilationID: UUID
    let region: NativeSourceExpressionIndex.Region
    let expectedExpression: String
    let replacement: String
    let origin: Origin
    // Explicit raw expression input may temporarily be incomplete. This
    // authorizes only the same original range and exact live revision chain.
    let sourceDraft: Bool
    let undoGroupID: UUID?

    init(compilationID: UUID, region: NativeSourceExpressionIndex.Region,
         expectedExpression: String, replacement: String, origin: Origin = .sourceBrowser,
         sourceDraft: Bool = false, undoGroupID: UUID? = nil) {
        self.compilationID = compilationID
        self.region = region
        self.expectedExpression = expectedExpression
        self.replacement = replacement
        self.origin = origin
        self.sourceDraft = sourceDraft
        self.undoGroupID = undoGroupID
    }
}

enum NativeSourceParameterTransaction {
    /// The source browser owns authored byte ranges. The compiler's sidecar
    /// is used only to identify a mapped call when opened from a native card.
    static func regions(compiled: CompiledShortcut, catalog: [CherriActionInfo]) -> [NativeSourceExpressionIndex.Region] {
        guard compiled.actualMode == "v2",
              let index = try? NativeSourceExpressionIndex(compiled.sourceRequest.source) else { return [] }
        let names = Set(catalog.map(\.name))
        let variants = Dictionary(grouping: catalog, by: \.name)
        var labels: [String: [String]] = [:]
        for (name, actions) in variants {
            let lists = Set(actions.map { ($0.parameters ?? []).map(\.name) })
            if lists.count == 1 { labels[name] = lists.first }
        }
        return index.regions(actionNames: names, labels: labels)
    }

    static func mappedRegions(compiled: CompiledShortcut, all: [NativeSourceExpressionIndex.Region],
                              actions: [NativeShortcutAction]) -> [Int: [NativeSourceExpressionIndex.Region]] {
        guard compiled.actualMode == "v2", let map = compiled.previewSourceMap,
              map.supportsNativeSourceEditing, map.mode == compiled.actualMode,
              CherriPreviewFunctionOrigins.declarationRanges(in: map, source: compiled.sourceRequest.source) != nil,
              map.name == compiled.name,
              map.buildProfile == compiled.sourceRequest.buildProfile.rawValue,
              map.document == compiled.sourceRequest.document,
              map.sourceSHA256 == digest(Data(compiled.sourceRequest.source.utf8)),
              map.plistSHA256 == digest(compiled.plist),
              map.actionCount == actions.count else { return [:] }
        let sourceCount = compiled.sourceRequest.source.utf8.count
        let entries = Dictionary(grouping: map.entries, by: \.actionIndex)
        var byCall: [Range<Int>: [NativeSourceExpressionIndex.Region]] = [:]
        for region in all {
            if case .argument(let call) = region.origin { byCall[call, default: []].append(region) }
        }
        var result: [Int: [NativeSourceExpressionIndex.Region]] = [:]
        for action in actions {
            guard let matches = entries[action.id], matches.count == 1, let entry = matches.first,
                  entry.actionIdentifier == action.identifier,
                  entry.callStart >= 0, entry.callStart < entry.callEnd, entry.callEnd <= sourceCount else { continue }
            let regions = byCall[entry.callStart..<entry.callEnd]
            if entry.function != nil {
                result[action.id] = regions?.filter { region in
                    entry.parameters.contains {
                        $0.argumentStart == region.range.lowerBound
                            && $0.argumentEnd == region.range.upperBound
                    }
                }
            } else {
                result[action.id] = regions
            }
        }
        // Literal collection bindings are not necessarily direct action calls
        // and may therefore be absent from the call sidecar. A narrowly scoped
        // source binding join uses the compiler's emitted CustomOutputName.
        // Do not infer correspondence by native action order or plist values.
        if let index = try? NativeSourceExpressionIndex(compiled.sourceRequest.source) {
            let bindings = index.uniqueTopLevelCollectionBindings(in: all)
            let names = Dictionary(grouping: actions.filter {
                $0.parameters["CustomOutputName"] is String
            }, by: { Data(($0.parameters["CustomOutputName"] as? String ?? "").utf8) })
            for (name, binding) in bindings {
                guard let owners = names[name], owners.count == 1,
                      let action = owners.first,
                      result[action.id] == nil,
                      action.parameters["UUID"] is String,
                      action.parameters["WFItems"] != nil,
                      let collection = NativeSourceCollection(index.text(binding.range)),
                      (collection.kind == .dictionary && action.identifier == "is.workflow.actions.dictionary"
                        || collection.kind == .list && action.identifier == "is.workflow.actions.list") else { continue }
                result[action.id] = [binding]
            }
        }
        return result
    }

    /// A parser-only probe: wrap the expression so even a map literal is
    /// parsed as an expression, not a statement block. This invokes the
    /// existing AST validator, not a second parser or a new compiler API.
    @MainActor
    static func validate(_ expression: String) async throws {
        try Task.checkCancellation()
        let wrapped = "(" + expression + ")"
        let probe = "show(\"NativeSourceExpressionProbe\")"
        let response = try await CherriCompiler.editSourceNode(
            source: probe, actionIndex: 0, paramLabel: "text", newExpr: wrapped
        )
        try Task.checkCancellation()
        guard response.ok, let updated = response.source,
              updated.utf8.elementsEqual(("show(" + wrapped + ")").utf8) else {
            throw NativeSourceExpressionIndex.Failure.invalidExpression
        }
    }

    /// Validate and authorize exactly one original authored expression before
    /// publishing any source bytes. Both live and compile-first callers use
    /// the same map, native-card origin, parser and C-bridge guards.
    struct Authorization {
        let source: String
        let isCompleteExpression: Bool
    }

    static func authorize(_ edit: NativeSourceParameterEdit, original: CompiledShortcut,
                          catalog: [CherriActionInfo]) throws -> Authorization {
        let availableRegions = regions(compiled: original, catalog: catalog)
        guard original.actualMode == "v2", edit.compilationID == original.id,
              availableRegions.contains(edit.region) else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        let index = try NativeSourceExpressionIndex(original.sourceRequest.source)
        guard index.text(edit.region.range).utf8.elementsEqual(edit.expectedExpression.utf8) else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        if edit.origin == .nativeCard {
            let mapped = mappedRegions(compiled: original, all: availableRegions,
                                       actions: try NativeShortcutAction.decode(original.plist))
            guard mapped.values.filter({ $0.contains(edit.region) }).count == 1 else {
                throw NativeSourceExpressionIndex.Failure.stale
            }
        }
        let complete: Bool
        do {
            try validateImmediately(edit.replacement)
            complete = true
        } catch NativeSourceExpressionIndex.Failure.invalidExpression {
            guard edit.sourceDraft else { throw NativeSourceExpressionIndex.Failure.invalidExpression }
            // An incomplete raw draft cannot use the compiler's replacement
            // parser. Prove the immutable original expression instead; the
            // ledger still checks every current byte and document revision.
            try validateImmediately(edit.expectedExpression)
            complete = false
        }
        let source = try NativeSourceExpressionIndex.replacing(
            original.sourceRequest.source, range: edit.region.range, with: edit.replacement
        )
        if let target = try mappedArgument(compiled: original, region: edit.region, origin: edit.origin) {
            let response = try CherriCompiler.editPreviewSourceImmediately(
                compiled: original, actionIndex: target.index,
                parameterKey: target.key,
                newExpression: complete ? edit.replacement : edit.expectedExpression
            )
            guard response.ok, let validated = response.source,
                  validated.utf8.elementsEqual((complete ? source : original.sourceRequest.source).utf8) else {
                throw NativeSourceExpressionIndex.Failure.stale
            }
        }
        return Authorization(source: source, isCompleteExpression: complete)
    }

    static func validateImmediately(_ expression: String) throws {
        let wrapped = "(" + expression + ")"
        let response = try CherriCompiler.editSourceNodeImmediately(
            source: "show(\"NativeSourceExpressionProbe\")", actionIndex: 0,
            paramLabel: "text", newExpr: wrapped
        )
        guard response.ok, let updated = response.source,
              updated.utf8.elementsEqual(("show(" + wrapped + ")").utf8) else {
            throw NativeSourceExpressionIndex.Failure.invalidExpression
        }
    }

    @MainActor
    static func apply(_ edit: NativeSourceParameterEdit,
                      transaction: CherriPreviewEditTransaction,
                      catalog: [CherriActionInfo],
                      compile: (CherriEditorBuildRequest) async throws -> CompiledShortcut,
                      isCurrent: () -> Bool,
                      publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        guard !Task.isCancelled, isCurrent() else { return false }
        let original = transaction.original
        let authorization = try authorize(edit, original: original, catalog: catalog)
        guard authorization.isCompleteExpression else { throw NativeSourceExpressionIndex.Failure.invalidExpression }
        guard !Task.isCancelled, isCurrent() else { return false }
        let source = authorization.source
        if source.utf8.elementsEqual(original.sourceRequest.source.utf8) { return false }
        let request = original.sourceRequest.replacingSource(source)
        let rebuilt = try await compile(request)
        guard !Task.isCancelled, isCurrent() else { return false }
        guard rebuilt.sourceRequest == request, rebuilt.actualMode == original.actualMode else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        try publish(source, rebuilt)
        return true
    }

    /// Only a source-browser argument may be genuinely unmapped. Card intent
    /// survives absent entries, parameters, owners and version downgrades.
    /// Named collection bindings retain their separately verified source join.
    private static func mappedArgument(
        compiled: CompiledShortcut, region: NativeSourceExpressionIndex.Region,
        origin: NativeSourceParameterEdit.Origin
    ) throws -> (index: Int, key: String)? {
        let requiresMapping = origin == .nativeCard
        guard let map = compiled.previewSourceMap else {
            guard !requiresMapping else { throw NativeSourceExpressionIndex.Failure.stale }
            return nil
        }
        // A v3 owner cannot become an unchecked source-browser edit by
        // downgrading its map version or supplying an unsupported version.
        guard map.supportsNativeSourceEditing else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        guard map.version == 3 || requiresMapping else { return nil }
        guard map.supportsNativeSourceEditing, compiled.actualMode == "v2",
              map.mode == compiled.actualMode, map.name == compiled.name,
              map.buildProfile == compiled.sourceRequest.buildProfile.rawValue,
              map.document == compiled.sourceRequest.document,
              map.sourceSHA256 == digest(Data(compiled.sourceRequest.source.utf8)),
              map.plistSHA256 == digest(compiled.plist),
              CherriPreviewFunctionOrigins.declarationRanges(in: map, source: compiled.sourceRequest.source) != nil else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        guard case .argument(let call) = region.origin else { return nil }
        let entries = map.entries.filter { $0.callStart == call.lowerBound && $0.callEnd == call.upperBound }
        guard !entries.isEmpty else {
            guard !requiresMapping else { throw NativeSourceExpressionIndex.Failure.stale }
            return nil
        }
        guard entries.count == 1, let entry = entries.first else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        let parameters = entry.parameters.filter {
            $0.argumentStart == region.range.lowerBound && $0.argumentEnd == region.range.upperBound
        }
        guard !parameters.isEmpty else {
            guard !requiresMapping else { throw NativeSourceExpressionIndex.Failure.stale }
            return nil
        }
        guard parameters.count == 1, let parameter = parameters.first,
              map.entries.filter({ $0.actionIndex == entry.actionIndex }).count == 1 else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        return (entry.actionIndex, parameter.wireKey)
    }

    private static func digest(_ data: Data) -> String {
        SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
    }
}
