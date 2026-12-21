import Foundation
import CryptoKit

struct NativeSourceParameterEdit: Sendable {
    let compilationID: UUID
    let region: NativeSourceExpressionIndex.Region
    let expectedExpression: String
    let replacement: String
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
            result[action.id] = byCall[entry.callStart..<entry.callEnd]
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

    @MainActor
    static func apply(_ edit: NativeSourceParameterEdit,
                      transaction: CherriPreviewEditTransaction,
                      catalog: [CherriActionInfo],
                      compile: (CherriEditorBuildRequest) async throws -> CompiledShortcut,
                      isCurrent: () -> Bool,
                      publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        guard !Task.isCancelled, isCurrent() else { return false }
        let original = transaction.original
        guard original.actualMode == "v2", edit.compilationID == original.id,
              regions(compiled: original, catalog: catalog).contains(edit.region) else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        let index = try NativeSourceExpressionIndex(original.sourceRequest.source)
        guard index.text(edit.region.range).utf8.elementsEqual(edit.expectedExpression.utf8) else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        if edit.replacement.utf8.elementsEqual(edit.expectedExpression.utf8) { return false }
        try await validate(edit.replacement)
        guard !Task.isCancelled, isCurrent() else { return false }
        let source = try NativeSourceExpressionIndex.replacing(
            original.sourceRequest.source, range: edit.region.range, with: edit.replacement
        )
        let request = original.sourceRequest.replacingSource(source)
        let rebuilt = try await compile(request)
        guard !Task.isCancelled, isCurrent() else { return false }
        guard rebuilt.sourceRequest == request, rebuilt.actualMode == original.actualMode else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        try publish(source, rebuilt)
        return true
    }

    private static func digest(_ data: Data) -> String {
        SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
    }
}
