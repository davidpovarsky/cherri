import Foundation

/// Owns one immutable compilation and both publication generations. It never
/// updates visible state until the source edit and its rebuild have succeeded.
struct CherriPreviewEditTransaction {
    let original: CompiledShortcut
    let buildGeneration: UInt64
    let editGeneration: Int

    func matches(compiled: CompiledShortcut?, request: CherriEditorBuildRequest,
                 buildGeneration: UInt64, editGeneration: Int) -> Bool {
        compiled?.id == original.id
            && request == original.sourceRequest
            && buildGeneration == self.buildGeneration
            && editGeneration == self.editGeneration
    }

    @MainActor
    struct Operations {
        let editSource: (CompiledShortcut, Int, String, String) async throws -> CherriSourceEditResponse
        let decompile: (Data, String) async throws -> String
        let compile: (CherriEditorBuildRequest) async throws -> CompiledShortcut

        static var live: Self {
            Self(
                editSource: { try await CherriCompiler.editPreviewSource(compiled: $0, actionIndex: $1, parameterKey: $2, newExpression: $3) },
                decompile: { try await CherriCompiler.decompile(plist: $0, name: $1) },
                compile: {
                    try await CherriCompiler.compile(request: $0)
                }
            )
        }
    }

    /// The current-state check and publication are synchronous on MainActor.
    /// Every suspension is followed by a fresh check; there is no await between
    /// the final check and the caller's single source/preview/signature commit.
    @MainActor
    func perform(_ edit: ShortcutPreviewEdit, operations: Operations,
                 isCurrent: () -> Bool,
                 publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        guard !Task.isCancelled, isCurrent() else { return false }
        guard case .actionParameter(let index, let key, let value) = edit else {
            throw CompilationDiagnostic(
                message: "Visual metadata edit has no safe source mapping. Source preserved.",
                line: 1, column: 1
            )
        }
        // Both dialects edit the original source through the compiler's
        // same-build spans. Reconstructing it from a plist loses authored text.
        let expression = Self.expression(for: value)
        let response = try await operations.editSource(original, index, key, expression)
        guard !Task.isCancelled, isCurrent() else { return false }
        guard response.ok, var source = response.source else {
            throw CompilationDiagnostic(
                message: "Visual edit cannot safely update this source (\(response.error ?? "unsupported parameter")). Source preserved.",
                line: 1, column: 1
            )
        }
        if let folder = try NativeFolderSourceEdit(original, index: index, key: key, value: value) {
            let identifier = try await operations.editSource(original, index, NativeShortcutFolder.identifierKey,
                                                              folder.identifierExpression)
            guard !Task.isCancelled, isCurrent() else { return false }
            source = try folder.combined(expression: expression, nameSource: source, identifier: identifier).source
        }
        guard !Task.isCancelled, isCurrent() else { return false }
        let request = original.sourceRequest.replacingSource(source)
        let rebuilt = try await operations.compile(request)
        guard !Task.isCancelled, isCurrent() else { return false }
        guard rebuilt.sourceRequest == request, rebuilt.actualMode == original.actualMode else {
            throw CompilationDiagnostic(message: "Rebuilt preview does not match the edited source request.", line: 1, column: 1)
        }
        try publish(source, rebuilt)
        return true
    }

    static func expression(for value: ShortcutPreviewValue) -> String {
        switch value {
        case .string(let value):
            // Match syntax/format_literals.go's Cherri vocabulary. JSON and
            // Go %q can emit \b, \f, \x etc. which this lexer does not decode.
            var literal = "\""
            for scalar in value.unicodeScalars {
                switch scalar.value {
                case 0x5c: literal += "\\\\"
                case 0x22: literal += "\\\""
                case 0x0a: literal += "\\n"
                case 0x0d: literal += "\\r"
                case 0x09: literal += "\\t"
                case 0..<0x20, 0x7f: literal += String(format: "\\u%04x", scalar.value)
                default: literal.unicodeScalars.append(scalar)
                }
            }
            return literal + "\""
        case .integer(let i):
            return "\(i)"
        case .real(let r):
            return "\(r)"
        case .bool(let b):
            return b ? "true" : "false"
        }
    }
}

/// Both arguments must be authorized against the same original compilation.
/// Keep the exact bytes between them, including dialect-specific labels and comments.
struct NativeFolderSourceEdit {
    let bytes: Data
    let nameRange: Range<Int>
    let identifierRange: Range<Int>
    let identifierExpression: String

    init?(_ original: CompiledShortcut, index: Int, key: String, value: ShortcutPreviewValue) throws {
        guard key == NativeShortcutFolder.key,
              let entries = original.previewSourceMap?.entries.filter({ $0.actionIndex == index }),
              entries.count == 1, let entry = entries.first,
              entry.actionIdentifier == NativeShortcutFolder.action else { return nil }
        guard let root = try PropertyListSerialization.propertyList(from: original.plist, format: nil) as? [String: Any],
              let actions = root["WFWorkflowActions"] as? [[String: Any]], actions.indices.contains(index),
              actions[index]["WFWorkflowActionIdentifier"] as? String == entry.actionIdentifier,
              let parameters = actions[index]["WFWorkflowActionParameters"] as? [String: Any],
              let folder = NativeShortcutFolder(parameters[key]),
              case .string(let name) = value else { throw ShortcutPlistEditor.EditError.invalidShortcut }
        guard folder.identifier != nil else { return nil }
        let source = Data(original.sourceRequest.source.utf8)
        func range(for wireKey: String) throws -> Range<Int> {
            let matches = entry.parameters.filter { $0.wireKey == wireKey }
            guard matches.count == 1, let argument = matches.first,
                  0 <= entry.callStart, entry.callStart <= argument.argumentStart,
                  argument.argumentStart < argument.argumentEnd, argument.argumentEnd <= entry.callEnd,
                  entry.callEnd <= source.count else { throw ShortcutPlistEditor.EditError.invalidShortcut }
            return argument.argumentStart..<argument.argumentEnd
        }
        bytes = source
        nameRange = try range(for: key)
        identifierRange = try range(for: NativeShortcutFolder.identifierKey)
        guard !nameRange.overlaps(identifierRange) else { throw ShortcutPlistEditor.EditError.invalidShortcut }
        // An empty identifier literal explicitly omits the ID in both dialects.
        identifierExpression = folder.name.utf8.elementsEqual(name.utf8)
            ? String(decoding: source[identifierRange], as: UTF8.self) : "\"\""
    }

    func combined(expression: String, nameSource: String, identifier: CherriSourceEditResponse) throws
        -> (range: Range<Int>, replacement: Data, source: String) {
        var named = bytes
        named.replaceSubrange(nameRange, with: expression.utf8)
        var identified = bytes
        identified.replaceSubrange(identifierRange, with: identifierExpression.utf8)
        guard named.elementsEqual(nameSource.utf8), identifier.ok,
              let idSource = identifier.source, identified.elementsEqual(idSource.utf8) else {
            throw ShortcutPlistEditor.EditError.invalidShortcut
        }
        let start = min(nameRange.lowerBound, identifierRange.lowerBound)
        let end = max(nameRange.upperBound, identifierRange.upperBound)
        if nameRange.lowerBound < identifierRange.lowerBound {
            identified.replaceSubrange(nameRange, with: expression.utf8)
            named = identified
        } else {
            named.replaceSubrange(identifierRange, with: identifierExpression.utf8)
        }
        let replacement = named.subdata(in: start..<(named.count - (bytes.count - end)))
        return (start..<end, replacement, String(decoding: named, as: UTF8.self))
    }
}
