import CherriCore
import CryptoKit
import Foundation

struct CompilationDiagnostic: Error, Identifiable, Equatable, Sendable {
    let id: UUID
    let message: String
    let line: Int
    let column: Int
    let endLine: Int?
    let endColumn: Int?
    let length: Int?

    init(
        message: String,
        line: Int,
        column: Int,
        endLine: Int? = nil,
        endColumn: Int? = nil,
        length: Int? = nil,
        id: UUID = UUID()
    ) {
        self.id = id
        self.message = message
        self.line = line
        self.column = column
        self.endLine = endLine
        self.endColumn = endColumn
        if let length = length {
            self.length = length
        } else if let endCol = endColumn, (endLine == nil || endLine == line), endCol > column {
            self.length = endCol - column
        } else {
            self.length = 1
        }
    }

    var locationDescription: String {
        if let length = length, length > 1 {
            return "\(line):\(column)-\(column + length)"
        }
        return "\(line):\(column)"
    }
}

struct CompiledShortcut: Sendable {
    let id = UUID()
    let name: String
    let actualMode: String
    let plist: Data
    let signedShortcut: Data?
    let sourceRequest: CherriEditorBuildRequest
    let previewSourceMap: CherriPreviewSourceMap?
    let sourceSymbols: CherriDocumentCallableSymbols?
    let previewNavigationMap: CherriPreviewNavigationMap?

    init(name: String, actualMode: String, plist: Data, signedShortcut: Data?,
         sourceRequest: CherriEditorBuildRequest, previewSourceMap: CherriPreviewSourceMap?,
         sourceSymbols: CherriDocumentCallableSymbols? = nil,
         previewNavigationMap: CherriPreviewNavigationMap? = nil) {
        self.name = name
        self.actualMode = actualMode
        self.plist = plist
        self.signedShortcut = signedShortcut
        self.sourceRequest = sourceRequest
        self.previewSourceMap = previewSourceMap
        self.sourceSymbols = sourceSymbols
        self.previewNavigationMap = previewNavigationMap
    }

    func validatedCallableNames() throws -> Set<String> {
        guard let sourceSymbols else {
            throw CompilationDiagnostic(message: "This compiler did not return source-bound callable names. Actions declarations were not added.", line: 1, column: 1)
        }
        return try sourceSymbols.validatedNames(for: sourceRequest, actualMode: actualMode)
    }
}

/// Optional metadata from the same successful native compilation. It is never
/// replaced with a later read of process-wide mutable compiler state.
struct CherriDocumentCallableSymbols: Decodable, Sendable {
    let schema: String
    let sourceSha256: String
    let mode: String
    let callableNames: [String]

    func validatedNames(for request: CherriEditorBuildRequest, actualMode: String) throws -> Set<String> {
        let digest = SHA256.hash(data: Data(request.source.utf8)).map { String(format: "%02x", $0) }.joined()
        guard schema == "cherri.document-callables/v1", sourceSha256 == digest,
              mode == actualMode, mode == "v2" || mode == "legacy",
              request.mode == "auto" || request.mode == mode else {
            throw CompilationDiagnostic(message: "Compiler callable metadata does not match this source and language mode.", line: 1, column: 1)
        }
        // Go sorts UTF-8 strings by bytes. Swift's locale-independent String
        // comparison still has canonical Unicode equivalence, so compare bytes.
        for (index, name) in callableNames.enumerated() {
            guard !name.isEmpty, !name.utf8.contains(0),
                  index == 0 || callableNames[index - 1].utf8.lexicographicallyPrecedes(name.utf8) else {
                throw CompilationDiagnostic(message: "Compiler callable metadata is not a sorted unique inventory.", line: 1, column: 1)
            }
        }
        return Set(callableNames)
    }
}

/// Compiler-produced UTF-8 spans are opaque to the Swift editor. Only the
/// compiler's explicit preview API validates and applies this same-build map.
struct CherriPreviewSourceMap: Codable, Sendable {
    struct Parameter: Codable, Sendable {
        let wireKey: String
        let argumentStart: Int
        let argumentEnd: Int
    }

    struct Entry: Codable, Sendable {
        let actionIndex: Int
        let actionIdentifier: String
        let callStart: Int
        let callEnd: Int
        let parameters: [Parameter]
        let function: FunctionOwner?
        let statement: StatementOrigin?

        init(actionIndex: Int, actionIdentifier: String, callStart: Int, callEnd: Int,
             parameters: [Parameter], function: FunctionOwner? = nil,
             statement: StatementOrigin? = nil) {
            self.actionIndex = actionIndex
            self.actionIdentifier = actionIdentifier
            self.callStart = callStart
            self.callEnd = callEnd
            self.parameters = parameters
            self.function = function
            self.statement = statement
        }
    }

    let version: Int
    let name: String
    let mode: String
    let buildProfile: String
    let sourceSHA256: String
    let plistSHA256: String
    let actionCount: Int
    let entries: [Entry]
    let integritySHA256: String
    let document: CherriDocumentCompileContext?

    init(version: Int, name: String, mode: String, buildProfile: String,
         sourceSHA256: String, plistSHA256: String, actionCount: Int,
         entries: [Entry], integritySHA256: String,
         document: CherriDocumentCompileContext? = nil) {
        self.version = version
        self.name = name
        self.mode = mode
        self.buildProfile = buildProfile
        self.sourceSHA256 = sourceSHA256
        self.plistSHA256 = plistSHA256
        self.actionCount = actionCount
        self.entries = entries
        self.integritySHA256 = integritySHA256
        self.document = document
    }

    func uniqueParameterIndex(actionIdentifier: String, wireKey: String) -> Int? {
        let matches = entries.filter { $0.actionIdentifier == actionIdentifier }.flatMap { entry in
            entry.parameters.filter { $0.wireKey == wireKey }.map { _ in entry.actionIndex }
        }
        return matches.count == 1 ? matches[0] : nil
    }
}

private struct CherriPreviewSourceEditRequest: Encodable {
    let source: String
    let name: String
    let mode: String
    let buildProfile: String
    let plistBase64: String
    let previewSourceMap: CherriPreviewSourceMap
    let previewSourceMapVersion: Int?
    let document: CherriDocumentCompileContext?
    let actionIndex: Int
    let parameterKey: String
    let newExpression: String
}

struct CherriActionParameter: Decodable, Hashable, Sendable {
    let name: String
    let key: String?
    let type: String
    let optional: Bool?
    let infinite: Bool?
    let reference: Bool?
    let literal: Bool?
    let `enum`: String?
    let enumValues: [String]?
    let `default`: String?

    // Omitted in older catalogs and for ordinary runtime parameters.
    let compileTimeMetadata: Bool

    init(name: String, key: String?, type: String, optional: Bool?,
         infinite: Bool?, reference: Bool?, literal: Bool?, `enum`: String?,
         enumValues: [String]?, `default`: String?, compileTimeMetadata: Bool = false) {
        self.name = name
        self.key = key
        self.type = type
        self.optional = optional
        self.infinite = infinite
        self.reference = reference
        self.literal = literal
        self.`enum` = `enum`
        self.enumValues = enumValues
        self.`default` = `default`
        self.compileTimeMetadata = compileTimeMetadata
    }

    private enum CodingKeys: String, CodingKey {
        case name, key, type, optional, infinite, reference, literal
        case `enum`, enumValues, `default`, compileTimeMetadata
    }

    init(from decoder: Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        self.init(
            name: try values.decode(String.self, forKey: .name),
            key: try values.decodeIfPresent(String.self, forKey: .key),
            type: try values.decode(String.self, forKey: .type),
            optional: try values.decodeIfPresent(Bool.self, forKey: .optional),
            infinite: try values.decodeIfPresent(Bool.self, forKey: .infinite),
            reference: try values.decodeIfPresent(Bool.self, forKey: .reference),
            literal: try values.decodeIfPresent(Bool.self, forKey: .literal),
            enum: try values.decodeIfPresent(String.self, forKey: .enum),
            enumValues: try values.decodeIfPresent([String].self, forKey: .enumValues),
            default: try values.decodeIfPresent(String.self, forKey: .default),
            compileTimeMetadata: values.contains(.compileTimeMetadata)
                ? try values.decode(Bool.self, forKey: .compileTimeMetadata) : false
        )
    }

    var displayType: String {
        let base = (`enum`?.isEmpty == false ? `enum` : nil) ?? type
        return (reference == true ? "&" : "") + base
    }

    var signature: String {
        var result = displayType
        if infinite == true { result += "..." }
        result += " "
        if optional == true { result += "?" }
        result += name
        if let defaultValue = `default`, !defaultValue.isEmpty {
            result += " = \(defaultValue)"
        }
        return result
    }

    var isRequired: Bool {
        optional != true
    }
}

struct CherriAppIntent: Decodable, Hashable, Sendable {
    // The canonical AppIntentDescriptor omits an unavailable display name.
    let name: String?
    let bundleIdentifier: String
    let appIntentIdentifier: String
    let teamIdentifier: String?
    let requiresAppInstallation: Bool?
}

struct CherriActionPlatformVersionBounds: Decodable, Hashable, Sendable {
    let minVersion: String?
    let maxVersion: String?
}

struct CherriActionInfo: Decodable, Identifiable, Hashable, Sendable {
    var id: String { name }

    let name: String
    let shortcutIdentifier: String?
    let title: String?
    let description: String?
    let category: String?
    let subcategory: String?
    let parameters: [CherriActionParameter]?
    let outputType: String?
    let macOnly: Bool?
    let nonMacOnly: Bool?
    let minVersion: Double?
    let maxVersion: Double?
    let compilerConstruct: Bool?
    let appIntent: CherriAppIntent?
    let emittedKeys: [String]?
    let catalogInsertionSnippet: String?
    // A default keeps existing memberwise initializer calls source-compatible.
    var platformVersions: [String: CherriActionPlatformVersionBounds]? = nil

    enum CodingKeys: String, CodingKey {
        case name, shortcutIdentifier, title, description, category, subcategory
        case parameters, outputType, macOnly, nonMacOnly, minVersion, maxVersion
        case compilerConstruct, appIntent, emittedKeys, platformVersions
        case catalogInsertionSnippet = "insertionSnippet"
    }

    var signature: String {
        let arguments = (parameters ?? []).map(\.signature).joined(separator: ", ")
        var value = "\(name)(\(arguments))"
        if let outputType, !outputType.isEmpty {
            value += ": \(outputType)"
        }
        return value
    }

    // Cherri's Ask global is a valid “Ask Each Time” value for any action
    // parameter. Supplying it for required arguments gives the palette a safe,
    // runnable insertion without inventing fake type-specific values. Optional
    // positional parameters before a later required argument are represented by
    // nil so the later required slot keeps its correct position.
    // Prefers the shared catalog-provided insertionSnippet if present.
    var insertionSnippet: String {
        if let catalogInsertionSnippet, !catalogInsertionSnippet.isEmpty {
            return catalogInsertionSnippet
        }
        let parameters = parameters ?? []
        guard let lastRequired = parameters.lastIndex(where: { $0.isRequired }) else {
            return "\(name)()"
        }

        let arguments = parameters[...lastRequired].map { parameter in
            parameter.isRequired ? "Ask" : "nil"
        }
        return "\(name)(\(arguments.joined(separator: ", ")))"
    }
}

private struct CompilerBridgeResponse: Decodable {
    let ok: Bool
    let name: String?
    let mode: String?
    let plistBase64: String?
    let signedBase64: String?
    let previewSourceMap: CherriPreviewSourceMap?
    let previewNavigationMap: CherriPreviewNavigationPayload?
    let sourceSymbols: CherriDocumentCallableSymbols?
    let document: CherriDocumentCompileContext?
    let source: String?
    let error: String?
    let line: Int?
    let column: Int?
}

struct CherriCompletionItem: Decodable, Identifiable, Hashable, Sendable {
    var id: String { "\(label)_\(kind)" }
    let label: String
    let kind: Int
    let detail: String?
    let documentation: String?
    let insertText: String?
    let textEdit: CherriTextEditItem?

    init(label: String, kind: Int, detail: String? = nil,
         documentation: String? = nil, insertText: String? = nil,
         textEdit: CherriTextEditItem? = nil) {
        self.label = label
        self.kind = kind
        self.detail = detail
        self.documentation = documentation
        self.insertText = insertText
        self.textEdit = textEdit
    }
}

struct CherriWirePosition: Decodable, Hashable, Sendable {
    let line: Int
    let character: Int
}

struct CherriWireRange: Decodable, Hashable, Sendable {
    let start: CherriWirePosition
    let end: CherriWirePosition
}

struct CherriWireDiagnostic: Decodable, Identifiable, Hashable, Sendable {
    var id: String { "\(code)_\(range.start.line)_\(range.start.character)_\(message)" }
    let code: String
    let severity: String
    let message: String
    let range: CherriWireRange
}

struct CherriAnalyzeResponse: Decodable, Sendable {
    let uri: String
    let version: Int
    let languageVersion: String
    let schemaFingerprint: String
    let diagnostics: [CherriWireDiagnostic]
    let valid: Bool

    enum CodingKeys: String, CodingKey {
        case uri, version, languageVersion, schemaFingerprint, diagnostics, valid
    }

    init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        uri = try container.decode(String.self, forKey: .uri)
        version = try container.decode(Int.self, forKey: .version)
        languageVersion = try container.decode(String.self, forKey: .languageVersion)
        schemaFingerprint = try container.decode(String.self, forKey: .schemaFingerprint)
        diagnostics = try container.decodeIfPresent([CherriWireDiagnostic].self, forKey: .diagnostics) ?? []
        valid = try container.decode(Bool.self, forKey: .valid)
    }
}

struct CherriHoverResponse: Decodable, Sendable {
    let ok: Bool
    let contents: String?
    let range: CherriWireRange?
}

struct CherriDefinitionResponse: Decodable, Sendable {
    let ok: Bool
    let uri: String?
    let range: CherriWireRange?
}

struct CherriSignatureHelpResponse: Decodable, Sendable {
    let ok: Bool
    let label: String?
    let documentation: String?
    let parameters: [String]?
    let activeParameter: Int?
}

struct CherriTextEditItem: Decodable, Hashable, Sendable {
    let range: CherriWireRange
    let newText: String
}

struct CherriRenameResponse: Decodable, Sendable {
    let ok: Bool
    let source: String?
    let edits: [CherriTextEditItem]?
    let error: String?
}

struct CherriFormatResponse: Decodable, Sendable {
    let ok: Bool
    let source: String?
    let error: String?
}

struct CherriSourceEditResponse: Decodable, Sendable {
    let ok: Bool
    let source: String?
    let error: String?
}

private struct CompleteBridgeResponse: Decodable {
    let uri: String?
    let version: Int?
    let languageVersion: String?
    let schemaFingerprint: String?
    let items: [CherriCompletionItem]?
}

private struct ActionCatalogBridgeResponse: Decodable {
    let ok: Bool
    let actions: [CherriActionInfo]?
    let error: String?
}

enum CherriBuildProfile: String, Sendable {
    case debug
    case release
}

enum CherriCompiler {
    static func compile(source: String, name: String, mode: String = "v2", signed: Bool = false, buildProfile: CherriBuildProfile = .debug) async throws -> CompiledShortcut {
        try await compile(request: CherriEditorBuildRequest(
            source: source, mode: mode, name: name, buildProfile: buildProfile
        ), signed: signed)
    }

    static func compile(request: CherriEditorBuildRequest, signed: Bool = false) async throws -> CompiledShortcut {
        try Task.checkCancellation()
        // The selected file's existing security scope lives across the native
        // call. This neither grants sibling access nor changes the resolver root.
        let fileURL = request.mode == "upstream-2.4" ? nil : request.document?.fileURL
        let accessed = fileURL?.startAccessingSecurityScopedResource() ?? false
        defer { if accessed { fileURL?.stopAccessingSecurityScopedResource() } }
        let result = try await Task.detached(priority: .userInitiated) {
            if request.document != nil || CherriPreviewSourceMap.requestedVersion(for: request.mode) != nil {
                return try callDocumentCompileBridge(request: request, signed: signed)
            }
            return try callCompileBridge(source: request.source, name: request.name,
                                         mode: request.mode, signed: signed,
                                         buildProfile: request.buildProfile)
        }.value
        // The C ABI is synchronous. Cancellation discards its completed result;
        // it does not pretend to interrupt a Go call that is already executing.
        try Task.checkCancellation()
        return result
    }

    static func assetCacheMetrics() async throws -> CherriAssetCacheMetrics {
        try await Task.detached(priority: .utility) {
            try decodeAssetCacheMetrics(CherriAssetCacheState())
        }.value
    }

    static func invalidateAssetCache() async throws -> CherriAssetCacheMetrics {
        try await Task.detached(priority: .utility) {
            try decodeAssetCacheMetrics(CherriInvalidateAssetCache())
        }.value
    }

    static func decompile(plist: Data, name: String, forWorkspaceV2: Bool = false) async throws -> String {
        try await Task.detached(priority: .userInitiated) {
            try callDecompileBridge(plist: plist, name: name, forWorkspaceV2: forWorkspaceV2)
        }.value
    }

    static func actionCatalog() async throws -> [CherriActionInfo] {
        try await Task.detached(priority: .utility) {
            try callActionCatalogBridge()
        }.value
    }

    static func analyze(source: String) async throws -> CherriAnalyzeResponse {
        try await Task.detached(priority: .userInitiated) {
            try callAnalyzeBridge(source: source)
        }.value
    }

    static func analyzeVersioned(uri: String = "file:///mobile.cherri", version: Int, source: String) async throws -> CherriAnalyzeResponse {
        try await Task.detached(priority: .userInitiated) {
            try callAnalyzeVersionedBridge(uri: uri, version: version, source: source)
        }.value
    }

    static func complete(source: String, line: Int, column: Int) async throws -> [CherriCompletionItem] {
        try await Task.detached(priority: .userInitiated) {
            try callCompleteBridge(source: source, line: line, column: column)
        }.value
    }

    static func hover(source: String, line: Int, column: Int) async throws -> CherriHoverResponse {
        try await Task.detached(priority: .userInitiated) {
            try callHoverBridge(source: source, line: line, column: column)
        }.value
    }

    static func definition(source: String, line: Int, column: Int) async throws -> CherriDefinitionResponse {
        try await Task.detached(priority: .userInitiated) {
            try callDefinitionBridge(source: source, line: line, column: column)
        }.value
    }

    static func signatureHelp(source: String, line: Int, column: Int) async throws -> CherriSignatureHelpResponse {
        try await Task.detached(priority: .userInitiated) {
            try callSignatureHelpBridge(source: source, line: line, column: column)
        }.value
    }

    static func rename(source: String, line: Int, column: Int, newName: String) async throws -> CherriRenameResponse {
        try await Task.detached(priority: .userInitiated) {
            try callRenameBridge(source: source, line: line, column: column, newName: newName)
        }.value
    }

    static func requireFormattingMode(_ mode: String) throws {
        guard mode == "v2" else {
            let message = mode == "legacy"
                ? "Source formatting currently supports V2. This Legacy document is unchanged."
                : "Select V2 before formatting. Automatic mode does not choose a formatting dialect."
            throw CompilationDiagnostic(message: message, line: 1, column: 1)
        }
    }

    static func format(source: String, mode: String = "v2") async throws -> String {
        try requireFormattingMode(mode)
        try Task.checkCancellation()
        let formatted = try await Task.detached(priority: .userInitiated) {
            try callFormatBridge(source: source)
        }.value
        try Task.checkCancellation()
        return formatted
    }

    static func editSourceNode(source: String, actionIndex: Int, paramLabel: String, newExpr: String) async throws -> CherriSourceEditResponse {
        try await Task.detached(priority: .userInitiated) {
            try callEditSourceNodeBridge(source: source, actionIndex: actionIndex, paramLabel: paramLabel, newExpr: newExpr)
        }.value
    }

    /// The parser-only source edit bridge is safe for immediate native input.
    /// This shares the existing ABI; it does not compile or publish a shortcut.
    static func editSourceNodeImmediately(source: String, actionIndex: Int,
                                          paramLabel: String, newExpr: String) throws -> CherriSourceEditResponse {
        try callEditSourceNodeBridge(source: source, actionIndex: actionIndex,
                                     paramLabel: paramLabel, newExpr: newExpr)
    }

    /// Native preview indices are not AST statement indices. Preserve the
    /// existing editSourceNode API for callers that actually own AST indices.
    static func editPreviewSource(compiled: CompiledShortcut, actionIndex: Int, parameterKey: String, newExpression: String) async throws -> CherriSourceEditResponse {
        try await Task.detached(priority: .userInitiated) {
            try editPreviewSourceImmediately(compiled: compiled, actionIndex: actionIndex,
                                             parameterKey: parameterKey, newExpression: newExpression)
        }.value
    }

    /// The existing source-edit ABI validates the immutable map and parses one
    /// replacement; it does not compile, sign, or resolve document assets. Native
    /// typing uses it synchronously so source publication precedes recompilation.
    static func editPreviewSourceImmediately(compiled: CompiledShortcut, actionIndex: Int,
                                             parameterKey: String, newExpression: String) throws -> CherriSourceEditResponse {
        guard compiled.actualMode == "v2" || compiled.actualMode == "legacy",
              let map = compiled.previewSourceMap, map.supportsNativeSourceEditing,
              map.mode == compiled.actualMode else {
            throw CompilationDiagnostic(message: "This compiled preview has no editable source map.", line: 1, column: 1)
        }
        let request = CherriPreviewSourceEditRequest(
            source: compiled.sourceRequest.source,
            name: compiled.name,
            mode: compiled.actualMode,
            buildProfile: compiled.sourceRequest.buildProfile.rawValue,
            plistBase64: compiled.plist.base64EncodedString(),
            previewSourceMap: map,
            previewSourceMapVersion: map.explicitRequestVersion,
            document: compiled.sourceRequest.document,
            actionIndex: actionIndex,
            parameterKey: parameterKey,
            newExpression: newExpression
        )
        let json = String(decoding: try JSONEncoder().encode(request), as: UTF8.self)
        let pointer = json.withCString {
            CherriEditPreviewSource(UnsafeMutablePointer(mutating: $0))
        }
        guard let pointer else {
            throw CompilationDiagnostic(message: "Cherri editPreviewSource returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(pointer) }
        return try JSONDecoder().decode(
            CherriSourceEditResponse.self,
            from: Data(String(cString: pointer).utf8)
        )
    }

    private static func callCompileBridge(source: String, name: String, mode: String, signed: Bool, buildProfile: CherriBuildProfile) throws -> CompiledShortcut {
        let resultPointer: UnsafeMutablePointer<CChar>? = source.withCString { sourcePointer in
            name.withCString { namePointer in
                mode.withCString { modePointer in
                    buildProfile.rawValue.withCString { profilePointer in
                        let mutableSource = UnsafeMutablePointer(mutating: sourcePointer)
                        let mutableName = UnsafeMutablePointer(mutating: namePointer)
                        let mutableMode = UnsafeMutablePointer(mutating: modePointer)
                        let mutableProfile = UnsafeMutablePointer(mutating: profilePointer)
                        return signed
                            ? CherriCompileSignedProfile(mutableSource, mutableName, mutableMode, mutableProfile)
                            : CherriCompileProfile(mutableSource, mutableName, mutableMode, mutableProfile)
                    }
                }
            }
        }

        let response = try decodeBridgeResponse(resultPointer)
        return try compiledShortcut(response, request: CherriEditorBuildRequest(
            source: source, mode: mode, name: name, buildProfile: buildProfile
        ))
    }

    private struct DocumentCompileRequest: Encodable {
        let source: String
        let name: String
        let mode: String
        let buildProfile: String
        let signed: Bool
        let document: CherriDocumentCompileContext?
        let previewSourceMapVersion: Int?
        let previewNavigationMapVersion: Int?
        let deriveUUIDs: Bool?
    }

    private static func callDocumentCompileBridge(request: CherriEditorBuildRequest, signed: Bool) throws -> CompiledShortcut {
        // The original JSON bridge accepts nil context for source-only drafts.
        // This enables its versioned map option without inventing file authority.
        let previewVersion = CherriPreviewSourceMap.requestedVersion(for: request.mode)
        // The original compiler's opt-in keeps mapped V2 preview identities
        // stable across the initial build and each source-preserving rebuild.
        let payload = DocumentCompileRequest(source: request.source, name: request.name,
                                             mode: request.mode, buildProfile: request.buildProfile.rawValue,
                                             signed: signed, document: request.document,
                                             previewSourceMapVersion: previewVersion,
                                             previewNavigationMapVersion: request.mode == "v2" && previewVersion == 3 ? 1 : nil,
                                             deriveUUIDs: previewVersion == 3 ? true : nil)
        let json = String(decoding: try JSONEncoder().encode(payload), as: UTF8.self)
        let pointer = json.withCString { CherriCompileDocument(UnsafeMutablePointer(mutating: $0)) }
        return try compiledShortcut(decodeBridgeResponse(pointer), request: request)
    }

    private static func decodeAssetCacheMetrics(_ pointer: UnsafeMutablePointer<CChar>?) throws -> CherriAssetCacheMetrics {
        guard let pointer else {
            throw CompilationDiagnostic(message: "Cherri asset cache returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(pointer) }
        return try JSONDecoder().decode(CherriAssetCacheMetrics.self, from: Data(String(cString: pointer).utf8))
    }

    private static func compiledShortcut(_ response: CompilerBridgeResponse, request: CherriEditorBuildRequest) throws -> CompiledShortcut {
        guard response.document == request.document,
              response.previewSourceMap == nil || response.previewSourceMap?.document == request.document else {
            throw CompilationDiagnostic(message: "Compiler response does not match the document and asset revisions.", line: 1, column: 1)
        }
        guard let plistBase64 = response.plistBase64,
              let plist = Data(base64Encoded: plistBase64) else {
            throw CompilationDiagnostic(message: "Compiler response did not contain plist data.", line: 1, column: 1)
        }

        guard let actualMode = response.mode,
              request.mode == "upstream-2.4"
                ? actualMode == "upstream-2.4"
                : (actualMode == "v2" || actualMode == "legacy") else {
            throw CompilationDiagnostic(message: "Compiler response did not identify its selected language mode.", line: 1, column: 1)
        }
        if let requestedVersion = CherriPreviewSourceMap.requestedVersion(for: request.mode),
           let map = response.previewSourceMap {
            guard map.version == requestedVersion, map.mode == actualMode else {
                throw CompilationDiagnostic(message: "Compiler source-map version does not match this native editing request.", line: 1, column: 1)
            }
        }
        if let sourceSymbols = response.sourceSymbols {
            _ = try sourceSymbols.validatedNames(for: request, actualMode: actualMode)
        }
        let signedData = response.signedBase64.flatMap { Data(base64Encoded: $0) }
        return CompiledShortcut(
            name: response.name ?? request.name,
            actualMode: actualMode,
            plist: plist,
            signedShortcut: signedData,
            sourceRequest: request,
            previewSourceMap: response.previewSourceMap,
            sourceSymbols: response.sourceSymbols,
            previewNavigationMap: response.previewNavigationMap?.value
        )
    }

    private static func callDecompileBridge(plist: Data, name: String, forWorkspaceV2: Bool) throws -> String {
        let base64 = plist.base64EncodedString()
        let decompile = forWorkspaceV2 ? CherriDecompilePlistForWorkspace : CherriDecompilePlist
        let resultPointer: UnsafeMutablePointer<CChar>? = base64.withCString { dataPointer in
            name.withCString { namePointer in
                decompile(
                    UnsafeMutablePointer(mutating: dataPointer),
                    UnsafeMutablePointer(mutating: namePointer)
                )
            }
        }

        let response = try decodeBridgeResponse(resultPointer)
        guard let source = response.source else {
            throw CompilationDiagnostic(message: "Decompiler response did not contain Cherri source.", line: 1, column: 1)
        }
        return source
    }

    private static func callActionCatalogBridge() throws -> [CherriActionInfo] {
        guard let resultPointer = CherriActionCatalog() else {
            throw CompilationDiagnostic(message: "Cherri action catalog returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        let response = try JSONDecoder().decode(ActionCatalogBridgeResponse.self, from: responseData)
        guard response.ok else {
            throw CompilationDiagnostic(
                message: response.error ?? "Unable to load Cherri actions.",
                line: 1,
                column: 1
            )
        }
        return response.actions ?? []
    }

    private static func decodeBridgeResponse(_ resultPointer: UnsafeMutablePointer<CChar>?) throws -> CompilerBridgeResponse {
        guard let resultPointer else {
            throw CompilationDiagnostic(message: "Cherri compiler returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        let response = try JSONDecoder().decode(CompilerBridgeResponse.self, from: responseData)

        guard response.ok else {
            throw CompilationDiagnostic(
                message: response.error ?? "Unknown Cherri compiler error.",
                line: response.line ?? 1,
                column: response.column ?? 1
            )
        }
        return response
    }

    private static func callAnalyzeBridge(source: String) throws -> CherriAnalyzeResponse {
        let resultPointer: UnsafeMutablePointer<CChar>? = source.withCString { sourcePointer in
            CherriAnalyze(UnsafeMutablePointer(mutating: sourcePointer))
        }
        guard let resultPointer else {
            throw CompilationDiagnostic(message: "Cherri analyze returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        return try JSONDecoder().decode(CherriAnalyzeResponse.self, from: responseData)
    }

    private static func callAnalyzeVersionedBridge(uri: String, version: Int, source: String) throws -> CherriAnalyzeResponse {
        let resultPointer: UnsafeMutablePointer<CChar>? = uri.withCString { uriPointer in
            source.withCString { sourcePointer in
                CherriAnalyzeVersioned(
                    UnsafeMutablePointer(mutating: uriPointer),
                    Int32(version),
                    UnsafeMutablePointer(mutating: sourcePointer)
                )
            }
        }
        guard let resultPointer else {
            throw CompilationDiagnostic(message: "Cherri analyzeVersioned returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        return try JSONDecoder().decode(CherriAnalyzeResponse.self, from: responseData)
    }

    private static func callCompleteBridge(source: String, line: Int, column: Int) throws -> [CherriCompletionItem] {
        let resultPointer: UnsafeMutablePointer<CChar>? = source.withCString { sourcePointer in
            CherriComplete(UnsafeMutablePointer(mutating: sourcePointer), Int32(line), Int32(column))
        }
        guard let resultPointer else {
            throw CompilationDiagnostic(message: "Cherri complete returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        let resp = try JSONDecoder().decode(CompleteBridgeResponse.self, from: responseData)
        return resp.items ?? []
    }

    private static func callHoverBridge(source: String, line: Int, column: Int) throws -> CherriHoverResponse {
        let resultPointer: UnsafeMutablePointer<CChar>? = source.withCString { sourcePointer in
            CherriHover(UnsafeMutablePointer(mutating: sourcePointer), Int32(line), Int32(column))
        }
        guard let resultPointer else {
            throw CompilationDiagnostic(message: "Cherri hover returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        return try JSONDecoder().decode(CherriHoverResponse.self, from: responseData)
    }

    private static func callDefinitionBridge(source: String, line: Int, column: Int) throws -> CherriDefinitionResponse {
        let resultPointer: UnsafeMutablePointer<CChar>? = source.withCString { sourcePointer in
            CherriDefinition(UnsafeMutablePointer(mutating: sourcePointer), Int32(line), Int32(column))
        }
        guard let resultPointer else {
            throw CompilationDiagnostic(message: "Cherri definition returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        return try JSONDecoder().decode(CherriDefinitionResponse.self, from: responseData)
    }

    private static func callSignatureHelpBridge(source: String, line: Int, column: Int) throws -> CherriSignatureHelpResponse {
        let resultPointer: UnsafeMutablePointer<CChar>? = source.withCString { sourcePointer in
            CherriSignatureHelp(UnsafeMutablePointer(mutating: sourcePointer), Int32(line), Int32(column))
        }
        guard let resultPointer else {
            throw CompilationDiagnostic(message: "Cherri signatureHelp returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        return try JSONDecoder().decode(CherriSignatureHelpResponse.self, from: responseData)
    }

    private static func callRenameBridge(source: String, line: Int, column: Int, newName: String) throws -> CherriRenameResponse {
        let resultPointer: UnsafeMutablePointer<CChar>? = source.withCString { sourcePointer in
            newName.withCString { namePointer in
                CherriRename(
                    UnsafeMutablePointer(mutating: sourcePointer),
                    Int32(line),
                    Int32(column),
                    UnsafeMutablePointer(mutating: namePointer)
                )
            }
        }
        guard let resultPointer else {
            throw CompilationDiagnostic(message: "Cherri rename returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        return try JSONDecoder().decode(CherriRenameResponse.self, from: responseData)
    }

    private static func callFormatBridge(source: String) throws -> String {
        let resultPointer: UnsafeMutablePointer<CChar>? = source.withCString { sourcePointer in
            CherriFormat(UnsafeMutablePointer(mutating: sourcePointer))
        }
        guard let resultPointer else {
            throw CompilationDiagnostic(message: "Cherri format returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        let resp = try JSONDecoder().decode(CherriFormatResponse.self, from: responseData)
        guard resp.ok, let formatted = resp.source else {
            throw CompilationDiagnostic(message: resp.error ?? "Format failed.", line: 1, column: 1)
        }
        return formatted
    }

    private static func callEditSourceNodeBridge(source: String, actionIndex: Int, paramLabel: String, newExpr: String) throws -> CherriSourceEditResponse {
        let resultPointer: UnsafeMutablePointer<CChar>? = source.withCString { sourcePointer in
            paramLabel.withCString { labelPointer in
                newExpr.withCString { exprPointer in
                    CherriEditSourceNode(
                        UnsafeMutablePointer(mutating: sourcePointer),
                        Int32(actionIndex),
                        UnsafeMutablePointer(mutating: labelPointer),
                        UnsafeMutablePointer(mutating: exprPointer)
                    )
                }
            }
        }
        guard let resultPointer else {
            throw CompilationDiagnostic(message: "Cherri editSourceNode returned no response.", line: 1, column: 1)
        }
        defer { CherriFree(resultPointer) }

        let responseData = Data(String(cString: resultPointer).utf8)
        return try JSONDecoder().decode(CherriSourceEditResponse.self, from: responseData)
    }
}
