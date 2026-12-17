import Foundation
import CryptoKit

/// Source patches authorized by the existing compiler against one immutable
/// compilation. Only authored argument ranges change; untouched source bytes,
/// comments and formatting are retained while a newer compilation is pending.
struct CherriLiveSourceEdits {
    struct Key: Hashable {
        let actionIndex: Int
        let parameterKey: String
    }

    private struct Patch {
        let range: Range<Int>
        let replacement: Data
        let scalarKey: Key?
        let value: ShortcutPreviewValue?
        let isCompleteExpression: Bool
    }

    private struct AuthorizedSnapshot {
        let request: CherriEditorBuildRequest
        let patches: [Range<Int>: Patch]
    }

    enum Failure: LocalizedError {
        case stale, unsupported, mismatchedResponse, overlappingParameters

        var errorDescription: String? {
            switch self {
            case .stale: return "The source changed outside this parameter edit. The draft has been preserved."
            case .unsupported: return "This parameter has no unique editable source origin."
            case .mismatchedResponse: return "The compiler did not authorize the exact parameter replacement."
            case .overlappingParameters: return "These parameters share source text and cannot be edited independently."
            }
        }
    }

    let original: CompiledShortcut
    private(set) var request: CherriEditorBuildRequest
    private var patches: [Range<Int>: Patch] = [:]
    private var history: [AuthorizedSnapshot]

    // This is a cache of compiler authorization, not another undo stack. UIKit
    // continues to own history. Bound retained whole-source snapshots as well
    // as their count so a large document cannot grow this cache without limit.
    private static let maximumSnapshots = 128
    private static let maximumSourceBytes = 2 * 1024 * 1024

    init(original: CompiledShortcut) {
        self.original = original
        request = original.sourceRequest
        history = [AuthorizedSnapshot(request: original.sourceRequest, patches: [:])]
    }

    var scalarValues: [Key: ShortcutPreviewValue] {
        Dictionary(uniqueKeysWithValues: patches.values.compactMap { patch in
            guard let key = patch.scalarKey, let value = patch.value else { return nil }
            return (key, value)
        })
    }

    var hasIncompleteExpression: Bool { patches.values.contains { !$0.isCompleteExpression } }

    func matches(compiled: CompiledShortcut, request: CherriEditorBuildRequest) -> Bool {
        original.id == compiled.id && self.request == request && !hasIncompleteExpression
    }

    /// Validation still uses the compiler's integrity-checked source-map witness, original
    /// plist, document identity and original revision on *every* input event.
    /// Rebase only the returned exact source replacement over this ledger's own
    /// non-overlapping edits. A keyboard edit or document switch invalidates the
    /// ledger instead of letting an old response overwrite newer source. An
    /// owned, successful undo has its own explicit restoration path below.
    func applying(
        _ edit: ShortcutPreviewEdit,
        current: CherriEditorBuildRequest,
        validate: (CompiledShortcut, Int, String, String) throws -> CherriSourceEditResponse
            = CherriCompiler.editPreviewSourceImmediately
    ) throws -> Self {
        guard request == current,
              source(applying: patches).utf8.elementsEqual(current.source.utf8) else {
            throw Failure.stale
        }
        guard case .actionParameter(let index, let key, let value) = edit else {
            throw Failure.unsupported
        }
        let expression = CherriPreviewEditTransaction.expression(for: value)
        let response = try validate(original, index, key, expression)
        guard response.ok, let authorizedSource = response.source else {
            throw CompilationDiagnostic(message: response.error ?? Failure.unsupported.localizedDescription,
                                        line: 1, column: 1)
        }
        if let folder = try NativeFolderSourceEdit(original, index: index, key: key, value: value) {
            let identifier = try validate(original, index, NativeShortcutFolder.identifierKey, folder.identifierExpression)
            let edit = try folder.combined(expression: expression, nameSource: authorizedSource, identifier: identifier)
            let patch = Patch(range: edit.range, replacement: edit.replacement,
                              scalarKey: Key(actionIndex: index, parameterKey: key), value: value,
                              isCompleteExpression: true)
            return try applying(patch, authorizedSource: edit.source, current: current)
        }
        let entries = original.previewSourceMap?.entries.filter { $0.actionIndex == index } ?? []
        guard entries.count == 1,
              let parameters = entries.first?.parameters.filter({ $0.wireKey == key }),
              parameters.count == 1, let parameter = parameters.first else { throw Failure.unsupported }
        let bytes = Array(original.sourceRequest.source.utf8)
        let lower = parameter.argumentStart, upper = parameter.argumentEnd
        guard lower >= 0, lower < upper, upper <= bytes.count else { throw Failure.unsupported }
        let range = lower..<upper
        let patch = Patch(range: range, replacement: Data(expression.utf8),
                          scalarKey: Key(actionIndex: index, parameterKey: key), value: value,
                          isCompleteExpression: true)
        return try applying(patch, authorizedSource: authorizedSource, current: current)
    }

    /// Complex values and collection bindings share the exact same range
    /// ledger as scalar fields. The original source/card join is revalidated
    /// for every event, including continued typing after a derived rebuild.
    func applying(_ edit: NativeSourceParameterEdit, current: CherriEditorBuildRequest,
                  catalog: [CherriActionInfo]) throws -> Self {
        guard request == current,
              source(applying: patches).utf8.elementsEqual(current.source.utf8) else {
            throw Failure.stale
        }
        let authorization = try NativeSourceParameterTransaction.authorize(
            edit, original: original, catalog: catalog
        )
        let patch = Patch(range: edit.region.range, replacement: Data(edit.replacement.utf8),
                          scalarKey: nil, value: nil, isCompleteExpression: authorization.isCompleteExpression)
        return try applying(patch, authorizedSource: authorization.source, current: current)
    }

    private func applying(_ patch: Patch, authorizedSource: String,
                          current: CherriEditorBuildRequest) throws -> Self {
        guard source(applying: [patch.range: patch]).utf8.elementsEqual(authorizedSource.utf8) else {
            throw Failure.mismatchedResponse
        }
        guard patches.allSatisfy({ range, oldPatch in
            if range == patch.range {
                return oldPatch.scalarKey == nil || patch.scalarKey == nil || oldPatch.scalarKey == patch.scalarKey
            }
            return !oldPatch.range.overlaps(patch.range)
        }) else { throw Failure.overlappingParameters }
        var updated = self
        updated.patches[patch.range] = patch
        let replacement = source(applying: updated.patches)
        updated.request = current.replacingSource(replacement)
        updated.rememberCurrentAuthorization()
        return updated
    }

    private struct SourceIdentity: Hashable {
        struct Function: Hashable {
            let name: Data
            let declaration: Range<Int>
        }
        let call: Range<Int>
        let identifier: String
        let function: Function?
    }

    /// Resolve only compiler-authored origins through this ledger's exact
    /// accepted revisions. This transfers UI identity, never edit authority.
    /// A producer introduced inside a replaced expression has no original
    /// source witness and therefore receives a new identity.
    func identityOrder(from previous: CompiledShortcut, to result: CompiledShortcut) -> [Int?]? {
        guard !hasIncompleteExpression, result.sourceRequest == request,
              original.actualMode == "v2", previous.actualMode == original.actualMode,
              result.actualMode == original.actualMode,
              let previousSnapshot = history.last(where: { $0.request == previous.sourceRequest }),
              previousSnapshot.patches.values.allSatisfy(\.isCompleteExpression),
              let oldEntries = identityEntries(in: previous),
              let newEntries = identityEntries(in: result),
              let origins = identityEntries(in: original) else { return nil }

        let oldBySource = Dictionary(grouping: oldEntries, by: { identity($0, translatedBy: [:]) })
        let newBySource = Dictionary(grouping: newEntries, by: { identity($0, translatedBy: [:]) })
        let byOrigin = Dictionary(grouping: origins, by: { identity($0, translatedBy: [:]) })
        var order = Array<Int?>(repeating: nil, count: result.previewSourceMap!.actionCount)
        var retained = Set<Int>()
        for entries in byOrigin.values {
            guard entries.count == 1, let origin = entries.first,
                  let before = identity(origin, translatedBy: previousSnapshot.patches),
                  let after = identity(origin, translatedBy: patches),
                  let oldMatches = oldBySource[before], oldMatches.count == 1,
                  let newMatches = newBySource[after], newMatches.count == 1,
                  let old = oldMatches.first, let new = newMatches.first,
                  retained.insert(old.actionIndex).inserted else { continue }
            order[new.actionIndex] = old.actionIndex
        }
        return order
    }

    private func identityEntries(in compiled: CompiledShortcut) -> [CherriPreviewSourceMap.Entry]? {
        guard let map = compiled.previewSourceMap, map.supportsNativeSourceEditing,
              compiled.actualMode == original.actualMode,
              map.mode == compiled.actualMode, map.name.utf8.elementsEqual(compiled.name.utf8),
              map.buildProfile == compiled.sourceRequest.buildProfile.rawValue,
              map.document == compiled.sourceRequest.document,
              map.sourceSHA256 == Self.digest(Data(compiled.sourceRequest.source.utf8)),
              map.plistSHA256 == Self.digest(compiled.plist),
              CherriPreviewFunctionOrigins.declarationRanges(in: map, source: compiled.sourceRequest.source) != nil,
              let actions = try? NativeShortcutAction.decode(compiled.plist),
              map.actionCount == actions.count,
              Set(map.entries.map(\.actionIndex)).count == map.entries.count else { return nil }
        let bytes = Array(compiled.sourceRequest.source.utf8)
        guard map.entries.allSatisfy({ entry in
            actions.indices.contains(entry.actionIndex)
                && actions[entry.actionIndex].identifier == entry.actionIdentifier
                && entry.callStart >= 0 && entry.callStart < entry.callEnd && entry.callEnd <= bytes.count
                && bytes[entry.callStart] & 0xc0 != 0x80
                && (entry.callEnd == bytes.count || bytes[entry.callEnd] & 0xc0 != 0x80)
        }) else { return nil }
        return map.entries
    }

    private func identity(_ entry: CherriPreviewSourceMap.Entry,
                          translatedBy changes: [Range<Int>: Patch]) -> SourceIdentity? {
        guard let call = translated(entry.callStart..<entry.callEnd, by: changes) else { return nil }
        let function: SourceIdentity.Function?
        if let owner = entry.function {
            guard let declaration = translated(owner.declarationStart..<owner.declarationEnd, by: changes) else { return nil }
            function = .init(name: Data(owner.name.utf8), declaration: declaration)
        } else { function = nil }
        return SourceIdentity(call: call, identifier: entry.actionIdentifier, function: function)
    }

    private func translated(_ range: Range<Int>, by changes: [Range<Int>: Patch]) -> Range<Int>? {
        var start = range.lowerBound, end = range.upperBound
        for patch in changes.values {
            let delta = patch.replacement.count - patch.range.count
            if patch.range.upperBound <= range.lowerBound {
                start += delta
                end += delta
            } else if patch.range.lowerBound >= range.upperBound {
                continue
            } else if range.lowerBound <= patch.range.lowerBound,
                      patch.range.upperBound <= range.upperBound,
                      range != patch.range {
                // The authored outer call survives an argument replacement;
                // an action fully inside that replacement is not proved.
                end += delta
            } else { return nil }
        }
        guard start >= 0, start < end else { return nil }
        return start..<end
    }

    private static func digest(_ data: Data) -> String {
        SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
    }

    /// Call only after the existing source history has synchronously restored
    /// and verified the actual document and UITextView. An arbitrary source
    /// change never enters this path. Both the cached revision and the exact
    /// restored bytes remain part of the authorization record; a successful
    /// restore creates a new record for the document's new revision.
    func restoringVerifiedHistory(_ restored: CherriEditorBuildRequest) -> Self? {
        guard let before = request.document, let after = restored.document,
              before.documentID == after.documentID,
              before.uri.utf8.elementsEqual(after.uri.utf8),
              before.assetRevision == after.assetRevision,
              after.revision > before.revision,
              request.mode == restored.mode,
              request.name.utf8.elementsEqual(restored.name.utf8),
              request.buildProfile == restored.buildProfile,
              let snapshot = history.last(where: {
                  $0.request.source.utf8.elementsEqual(restored.source.utf8)
              }),
              source(applying: snapshot.patches).utf8.elementsEqual(restored.source.utf8)
        else { return nil }

        var updated = self
        updated.patches = snapshot.patches
        updated.request = restored
        updated.rememberCurrentAuthorization()
        return updated
    }

    private mutating func rememberCurrentAuthorization() {
        history.removeAll { $0.request == request }
        history.append(AuthorizedSnapshot(request: request, patches: patches))
        var sourceBytes = history.reduce(0) { $0 + $1.request.source.utf8.count }
        while history.count > 1,
              history.count > Self.maximumSnapshots || sourceBytes > Self.maximumSourceBytes {
            sourceBytes -= history.removeFirst().request.source.utf8.count
        }
    }

    private func source(applying patches: [Range<Int>: Patch]) -> String {
        var bytes = Array(original.sourceRequest.source.utf8)
        for patch in patches.values.sorted(by: { $0.range.lowerBound > $1.range.lowerBound }) {
            bytes.replaceSubrange(patch.range, with: patch.replacement)
        }
        return String(decoding: bytes, as: UTF8.self)
    }
}
