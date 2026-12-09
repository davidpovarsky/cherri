import Foundation

/// A narrow source-range adapter for existing literal `shortcut.from` metadata.
/// The compiler still owns the meaning and every resulting native workflow;
/// publication uses the existing full-workflow verification and undo pipeline.
struct NativeWorkflowSourceSettings {
    enum Failure: LocalizedError {
        case format, source, separateSurfaces, duplicate, emptyDefaults, stale
        var errorDescription: String? {
            let key: String
            switch self {
            case .format: key = "Workflow settings are available for Cherri v2 source."
            case .source: key = "Edit these workflow settings in Code to preserve their source."
            case .separateSurfaces: key = "Finder and Services are controlled together in this script format."
            case .duplicate: key = "This setting appears more than once in the source. Edit it in Code."
            case .emptyDefaults: key = "The source format requires at least one destination; otherwise it restores the default destinations."
            case .stale: key = "Workflow settings are unavailable while the preview differs from the source."
            }
            return NativePreviewControlText.text(key)
        }
    }

    struct Change {
        let source: String
        let workflowTypes: [String]
        let changesQuickActionSurfaces: Bool
        let quickActionSurfaces: [String]?
    }

    private struct Header {
        let closeOffset: Int
        let from: Range<Int>?
        let explicitQuickActions: Bool
    }

    let request: CherriEditorBuildRequest
    private let name: String
    private let index: NativeSourceExpressionIndex
    private let header: Header?
    private let collection: NativeSourceCollection?
    private let scalarExpression: String?
    private let workflowTypes: [String]
    private let aliases: [String]
    private let implicitDefaults: Bool
    private let newline: String

    init(compiled: CompiledShortcut, workflow: [String: Any]) throws {
        guard compiled.actualMode == "v2" else { throw Failure.format }
        guard let types = workflow["WFWorkflowTypes"] as? [String] else { throw Failure.source }
        let index = try NativeSourceExpressionIndex(compiled.sourceRequest.source)
        // The current source map has no metadata origin for imports or opaque
        // workflow declarations. Do not infer which declaration owns a setting.
        guard !index.tokens.contains(where: { !$0.quoted && $0.spelling == "import" }),
              !index.tokens.indices.contains(where: { i in
                  i + 2 < index.tokens.count && index.tokens[i].spelling == "native"
                      && index.tokens[i + 1].spelling == "." && index.tokens[i + 2].spelling == "workflow"
              }) else { throw Failure.source }
        let header = try Self.header(in: index)
        var collection: NativeSourceCollection?
        var scalar: String?
        var aliases: [String] = []
        var implicitDefaults = false
        if let range = header?.from {
            let expression = index.text(range)
            if let value = NativeSourceCollection(expression), value.kind == .list {
                collection = value
                if value.rows.isEmpty, types == NativeWorkflowSourceOptions.workflowDefaults {
                    implicitDefaults = true
                    aliases = try types.map { wire in
                        guard let alias = Self.sourceName(for: wire) else { throw Failure.source }
                        return alias
                    }
                } else {
                    guard value.rows.count == types.count else { throw Failure.source }
                    for (row, wire) in zip(value.rows, types) {
                        aliases.append(try Self.alias(in: value.index.text(row.value), wire: wire))
                    }
                }
            } else {
                guard types.count == 1 else { throw Failure.source }
                scalar = expression
                aliases = [try Self.alias(in: expression, wire: types[0])]
            }
        } else {
            // Ordinary implicit compiler defaults are copied exactly.
            aliases = try types.map { wire in
                guard let alias = Self.sourceName(for: wire) else { throw Failure.source }
                return alias
            }
        }
        // In the existing compiler, the canonical quickactions source member
        // introduces both surfaces. Preserve that contract, including defaults.
        let surfaces = workflow["WFQuickActionSurfaces"] as? [String]
        if aliases.contains(where: { $0 == "quickactions" }) || header?.explicitQuickActions == true {
            guard surfaces == NativeWorkflowSourceOptions.quickActionDefaults else { throw Failure.source }
        }
        self.request = compiled.sourceRequest
        self.name = compiled.name
        self.index = index
        self.header = header
        self.collection = collection
        self.scalarExpression = scalar
        self.workflowTypes = types
        self.aliases = aliases
        self.implicitDefaults = implicitDefaults
        self.newline = compiled.sourceRequest.source.contains("\r\n") ? "\r\n" : "\n"
    }

    func unavailability(value: String, surface: Bool) -> String? {
        if surface { return Failure.separateSurfaces.localizedDescription }
        guard Self.sourceName(for: value) != nil else { return Failure.source.localizedDescription }
        if workflowTypes.filter({ Self.exact($0, value) }).count > 1 {
            return Failure.duplicate.localizedDescription
        }
        if workflowTypes.count == 1, workflowTypes.contains(where: { Self.exact($0, value) }) {
            return Failure.emptyDefaults.localizedDescription
        }
        if let collection, !implicitDefaults {
            do {
                if let position = workflowTypes.firstIndex(where: { Self.exact($0, value) }) {
                    _ = try collection.removing(collection.rows[position])
                } else {
                    _ = try collection.appending()
                }
            } catch { return Failure.source.localizedDescription }
        }
        return nil
    }

    func change(_ edit: ShortcutPreviewEdit, current: CherriEditorBuildRequest) throws -> Change {
        guard current == request else { throw Failure.stale }
        guard case .workflowType(let wire, let enabled) = edit,
              let sourceName = Self.sourceName(for: wire) else { throw Failure.separateSurfaces }
        let position = workflowTypes.firstIndex { Self.exact($0, wire) }
        if (position != nil) == enabled {
            return Change(source: request.source, workflowTypes: workflowTypes,
                          changesQuickActionSurfaces: false, quickActionSurfaces: nil)
        }
        if workflowTypes.filter({ Self.exact($0, wire) }).count > 1 { throw Failure.duplicate }
        if !enabled, workflowTypes.count == 1 { throw Failure.emptyDefaults }
        var types = workflowTypes
        var updatedAliases = aliases
        if let position {
            types.remove(at: position)
            updatedAliases.remove(at: position)
        } else {
            types.append(wire)
            updatedAliases.append(sourceName)
        }
        let expression: String
        if let collection, implicitDefaults {
            var amended = collection.index.source
            for alias in updatedAliases {
                guard let current = NativeSourceCollection(amended) else { throw Failure.source }
                let appended = try current.appending()
                guard let updated = NativeSourceCollection(appended), let row = updated.rows.last else { throw Failure.source }
                amended = try updated.replacing(row.value, with: NativeSourceExpressionIndex.quoted(alias))
            }
            expression = amended
        } else if let collection {
            if let position {
                expression = try collection.removing(collection.rows[position])
            } else {
                let appended = try collection.appending()
                guard let updated = NativeSourceCollection(appended),
                      updated.rows.count == collection.rows.count + 1,
                      let row = updated.rows.last else { throw Failure.source }
                expression = try updated.replacing(row.value, with: NativeSourceExpressionIndex.quoted(sourceName))
            }
        } else if let scalarExpression {
            expression = position == nil
                ? "[" + scalarExpression + ", " + NativeSourceExpressionIndex.quoted(sourceName) + "]" : "[]"
        } else {
            expression = "[" + updatedAliases.map(NativeSourceExpressionIndex.quoted).joined(separator: ", ") + "]"
        }
        try NativeSourceParameterTransaction.validateImmediately(expression)
        let source: String
        if let range = header?.from {
            source = try NativeSourceExpressionIndex.replacing(request.source, range: range, with: expression)
        } else if let header {
            source = try NativeSourceExpressionIndex.replacing(request.source,
                range: header.closeOffset..<header.closeOffset,
                with: newline + " from: " + expression + newline)
        } else {
            let offset = index.tokens.first?.range.lowerBound ?? index.bytes.count
            let separator = offset > 0 && ![10, 13].contains(index.bytes[offset - 1]) ? newline : ""
            let text = separator + "shortcut " + NativeSourceExpressionIndex.quoted(name)
                + " {" + newline + " from: " + expression + newline + "}" + newline
            source = try NativeSourceExpressionIndex.replacing(request.source, range: offset..<offset, with: text)
        }
        let changesSurfaces = wire == "QuickActions" && header?.explicitQuickActions != true
        let surfaces = updatedAliases.contains(where: { $0 == "quickactions" })
            ? NativeWorkflowSourceOptions.quickActionDefaults : nil
        return Change(source: source, workflowTypes: types,
                      changesQuickActionSurfaces: changesSurfaces, quickActionSurfaces: surfaces)
    }

    private static func exact(_ a: String, _ b: String) -> Bool { a.utf8.elementsEqual(b.utf8) }

    private static func sourceName(for wire: String) -> String? {
        let matches = NativeWorkflowSourceOptions.workflowTypes.filter { exact($0.value, wire) }
        return matches.count == 1 ? matches.first?.key : nil
    }

    /// Accept original literal spellings only. Computed/escaped expressions keep
    /// their source intact and expose an unavailable control instead of guessing.
    private static func alias(in expression: String, wire: String) throws -> String {
        if let alias = sourceName(for: wire),
           exact(expression, alias) || exact(expression, NativeSourceExpressionIndex.quoted(alias)) {
            return alias
        }
        throw Failure.source
    }

    private static func header(in index: NativeSourceExpressionIndex) throws -> Header? {
        let tokens = index.tokens
        var declarations: [(open: Int, close: Int)] = []
        var i = 0
        while i < tokens.count {
            if !tokens[i].quoted, tokens[i].spelling == "shortcut" {
                guard i + 2 < tokens.count, tokens[i + 1].quoted,
                      tokens[i + 2].spelling == "{", let close = index.pairs[i + 2] else { throw Failure.source }
                declarations.append((i + 2, close))
                i = close + 1
            } else { i = (index.pairs[i] ?? i) + 1 }
        }
        guard declarations.count <= 1 else { throw Failure.source }
        guard let declaration = declarations.first else { return nil }
        var top: [Int] = []
        i = declaration.open + 1
        while i < declaration.close {
            top.append(i)
            i = (index.pairs[i] ?? i) + 1
        }
        let fields = top.filter { i in
            !tokens[i].quoted && NativeSourceExpressionIndex.identifier(tokens[i].spelling)
                && i + 1 < declaration.close && tokens[i + 1].spelling == ":"
        }
        let from = fields.filter { tokens[$0].spelling == "from" }
        guard from.count <= 1 else { throw Failure.source }
        var range: Range<Int>?
        if let field = from.first {
            let first = field + 2
            guard first < declaration.close else { throw Failure.source }
            let end = index.pairs[first] ?? first
            let boundaries = fields.filter { $0 > field }
                + top.filter { $0 > field && tokens[$0].spelling == "trigger" }
            let next = boundaries.min() ?? declaration.close
            guard end + 1 == next else { throw Failure.source }
            range = tokens[first].range.lowerBound..<tokens[end].range.upperBound
        }
        return Header(closeOffset: tokens[declaration.close].range.lowerBound, from: range,
                      explicitQuickActions: fields.contains { ["quickActions", "quickactions"].contains(tokens[$0].spelling) })
    }
}
