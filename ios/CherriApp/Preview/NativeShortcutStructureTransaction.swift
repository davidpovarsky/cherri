import Foundation

extension NativeShortcutStructureEditor {
    @MainActor
    static func apply(_ operation: NativeStructureOperation,
                      transaction: CherriPreviewEditTransaction,
                      operations: CherriPreviewEditTransaction.Operations,
                      isCurrent: () -> Bool,
                      publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        guard !Task.isCancelled, isCurrent() else { return false }
        let original = transaction.original
        let plan = try NativeShortcutStructureEditor(compiled: original).plan(operation)
        let source: String
        if let proposed = plan.source {
            source = proposed
        } else {
            guard original.actualMode == "legacy" else { throw NativeStructureError.unsupported }
            let decompiled = try await operations.decompile(plan.candidatePlist, original.name)
            source = original.sourceRequest.mode == "auto"
                ? "// cherri: legacy\n" + decompiled : decompiled
        }
        guard !Task.isCancelled, isCurrent() else { return false }
        let request = original.sourceRequest.replacingSource(source)
        let rebuilt = try await operations.compile(request)
        guard !Task.isCancelled, isCurrent() else { return false }
        guard rebuilt.sourceRequest == request, rebuilt.actualMode == original.actualMode else {
            throw NativeStructureError.stale
        }
        try plan.verify(rebuilt.plist)
        guard !Task.isCancelled, isCurrent() else { return false }
        try publish(source, rebuilt)
        return true
    }
}
