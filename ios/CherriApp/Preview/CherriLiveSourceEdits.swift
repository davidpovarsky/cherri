import Foundation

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
        let value: ShortcutPreviewValue
    }

    private struct AuthorizedSnapshot {
        let request: CherriEditorBuildRequest
        let patches: [Key: Patch]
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
    private var patches: [Key: Patch] = [:]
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

    var scalarValues: [Key: ShortcutPreviewValue] { patches.mapValues(\.value) }

    func matches(compiled: CompiledShortcut, request: CherriEditorBuildRequest) -> Bool {
        original.id == compiled.id && self.request == request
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
        let entries = original.previewSourceMap?.entries.filter { $0.actionIndex == index } ?? []
        guard entries.count == 1,
              let parameters = entries.first?.parameters.filter({ $0.wireKey == key }),
              parameters.count == 1, let parameter = parameters.first else { throw Failure.unsupported }
        let bytes = Array(original.sourceRequest.source.utf8)
        let lower = parameter.argumentStart, upper = parameter.argumentEnd
        guard lower >= 0, lower < upper, upper <= bytes.count else { throw Failure.unsupported }
        let range = lower..<upper
        let patch = Patch(range: range, replacement: Data(expression.utf8), value: value)
        let identity = Key(actionIndex: index, parameterKey: key)
        guard source(applying: [identity: patch]).utf8.elementsEqual(authorizedSource.utf8) else {
            throw Failure.mismatchedResponse
        }
        guard patches.allSatisfy({ oldKey, oldPatch in
            oldKey == identity || !oldPatch.range.overlaps(range)
        }) else { throw Failure.overlappingParameters }
        var updated = self
        updated.patches[identity] = patch
        let replacement = source(applying: updated.patches)
        updated.request = current.replacingSource(replacement)
        updated.rememberCurrentAuthorization()
        return updated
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

    private func source(applying patches: [Key: Patch]) -> String {
        var bytes = Array(original.sourceRequest.source.utf8)
        for patch in patches.values.sorted(by: { $0.range.lowerBound > $1.range.lowerBound }) {
            bytes.replaceSubrange(patch.range, with: patch.replacement)
        }
        return String(decoding: bytes, as: UTF8.self)
    }
}
