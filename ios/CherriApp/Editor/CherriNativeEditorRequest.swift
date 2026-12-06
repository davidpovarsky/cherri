import CryptoKit
import Foundation

enum CherriEditorServiceText {
    static func value(_ key: String, _ fallback: String) -> String {
        Bundle.main.localizedString(forKey: key, value: fallback, table: "EditorLanguageServices")
    }
    static var stale: String { value("stale", "The document changed. Try the command again.") }
    static var unavailable: String { value("unavailable", "Language services are not available for this document yet.") }
    static var invalid: String { value("invalid", "The language service response could not be verified.") }
    static var renameUnavailable: String { value("renameUnavailable", "This symbol cannot be renamed safely in the current document.") }
}

enum CherriEditorMethod: String, Encodable, Sendable {
    case completion, hover, definition, signatureHelp, renameCapability
    case rename, renameTypeSymbol, renameModuleAlias, renameEnumMember

    var isRename: Bool {
        self == .rename || self == .renameTypeSymbol || self == .renameModuleAlias || self == .renameEnumMember
    }
}

struct CherriEditorDocumentIdentity: Codable, Equatable, Sendable {
    let uri: String
    let version: Int
    let sha256: String

    static func == (lhs: Self, rhs: Self) -> Bool {
        lhs.uri.utf8.elementsEqual(rhs.uri.utf8)
            && lhs.version == rhs.version && lhs.sha256 == rhs.sha256
    }
}

struct CherriNativeEditorRequest: Encodable, Sendable {
    let method: CherriEditorMethod
    let textDocument: CherriEditorDocumentIdentity
    let position: CherriReferenceRequest.Position
    let newName: String?
}

struct CherriNativeEditorCompletion: Decodable, Sendable {
    let uri: String
    let version: Int
    let languageVersion: String
    let schemaFingerprint: String
    let items: [CherriCompletionItem]
}

struct CherriNativeEditorSymbol: Decodable, Sendable {
    let uri: String
    let name: String
    let declaredName: String
    let kind: String
    let range: CherriWireRange
    let declaration: CherriDefinitionResponse?
    let renameMethod: String?
    let reason: String?
}

struct CherriNativeEditorDocumentEdit: Decodable, Sendable {
    let textDocument: CherriEditorDocumentIdentity
    let source: String
    let sha256: String
    let edits: [CherriTextEditItem]
}

struct CherriNativeEditorResponse: Decodable, Sendable {
    let ok: Bool
    let error: String?
    let errorCode: String?
    let method: String?
    let textDocument: CherriEditorDocumentIdentity?
    let documents: [CherriReferenceDocument]
    let completion: CherriNativeEditorCompletion?
    let hover: CherriHoverResponse?
    let definition: CherriDefinitionResponse?
    let signatureHelp: CherriSignatureHelpResponse?
    let symbol: CherriNativeEditorSymbol?
    let documentEdits: [CherriNativeEditorDocumentEdit]?
}

/// An operation is bound to the same actual document owner, exact bytes and
/// generation used by References. A response never grants a new file authority.
struct CherriNativeEditorLookup: Sendable {
    let owner: UUID
    let generation: UInt64
    let registration: CherriLanguageDocumentRegistration
    let sourcePosition: CherriCompletionRequest
    let request: CherriNativeEditorRequest
    let response: CherriNativeEditorResponse
}

enum CherriNativeEditorValidation {
    static func sha256(_ source: String) -> String {
        SHA256.hash(data: Data(source.utf8)).map { String(format: "%02x", $0) }.joined()
    }

    static func validate(_ response: CherriNativeEditorResponse,
                         requested: CherriNativeEditorRequest,
                         sourcePosition: CherriCompletionRequest,
                         overlays: [String: String]) throws {
        guard response.ok else {
            throw CherriReferenceFailure(message: response.error ?? CherriEditorServiceText.unavailable)
        }
        guard response.method == requested.method.rawValue,
              response.textDocument == requested.textDocument,
              sha256(sourcePosition.source) == requested.textDocument.sha256 else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
        }
        var byURI: [String: CherriReferenceDocument] = [:]
        for document in response.documents {
            guard !document.uri.isEmpty, byURI[document.uri] == nil,
                  sha256(document.text) == document.sha256 else {
                throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
            }
            if let source = overlays[document.uri] {
                guard source.utf8.elementsEqual(document.text.utf8),
                      document.version == requested.textDocument.version else {
                    throw CherriReferenceFailure(message: CherriEditorServiceText.stale)
                }
            }
            byURI[document.uri] = document
        }
        guard let entry = byURI[requested.textDocument.uri],
              entry.uri.utf8.elementsEqual(requested.textDocument.uri.utf8),
              entry.text.utf8.elementsEqual(sourcePosition.source.utf8),
              entry.version == requested.textDocument.version,
              entry.sha256 == requested.textDocument.sha256 else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.stale)
        }
        switch requested.method {
        case .completion:
            guard let completion = response.completion,
                  completion.uri.utf8.elementsEqual(entry.uri.utf8),
                  completion.version == requested.textDocument.version,
                  !completion.languageVersion.isEmpty, !completion.schemaFingerprint.isEmpty,
                  completion.items.allSatisfy({
                      $0.textEdit == nil || sourcePosition.applying($0, to: sourcePosition) != nil
                  }) else {
                throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
            }
        case .hover:
            guard let hover = response.hover else {
                throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
            }
            if let range = hover.range,
               CherriSourceNavigation.selection(for: range, in: entry.text) == nil {
                throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
            }
        case .definition:
            guard response.definition != nil else {
                throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
            }
            _ = try definitionTarget(response)
        case .signatureHelp:
            guard response.signatureHelp != nil else {
                throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
            }
        case .renameCapability:
            if let symbol = response.symbol {
                guard symbol.uri.utf8.elementsEqual(entry.uri.utf8),
                      let selection = CherriSourceNavigation.selection(for: symbol.range, in: entry.text),
                      (entry.text as NSString).substring(with: selection).utf8.elementsEqual(symbol.name.utf8),
                      symbol.renameMethod == nil
                        || CherriEditorMethod(rawValue: symbol.renameMethod ?? "")?.isRename == true else {
                    throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
                }
            }
        case .rename, .renameTypeSymbol, .renameModuleAlias, .renameEnumMember:
            _ = try renamedSource(response, requested: requested, original: entry.text)
        }
    }

    /// The definition is resolved within its own authenticated document, never
    /// projected onto whichever source happens to be visible in another window.
    static func definitionTarget(_ response: CherriNativeEditorResponse) throws -> CherriReferenceTarget? {
        guard let definition = response.definition, definition.ok else { return nil }
        guard let uri = definition.uri, let range = definition.range,
              let document = response.documents.first(where: { $0.uri.utf8.elementsEqual(uri.utf8) }),
              let selection = CherriSourceNavigation.selection(for: range, in: document.text) else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
        }
        let name = (document.text as NSString).substring(with: selection)
        return CherriReferenceTarget(document: document,
            location: CherriReferenceLocation(uri: uri, range: range, name: name, declaration: true),
            selection: selection)
    }

    /// The original service proposes edits. Verify every original UTF-16 range,
    /// their non-overlap, the resulting exact bytes and digest before one native
    /// UndoManager transaction. Imported documents are never written implicitly.
    static func renamedSource(_ response: CherriNativeEditorResponse,
                              requested: CherriNativeEditorRequest,
                              original: String) throws -> String {
        guard requested.method.isRename, let changes = response.documentEdits,
              changes.count == 1, let change = changes.first,
              change.textDocument == requested.textDocument,
              sha256(original) == change.textDocument.sha256,
              !change.edits.isEmpty,
              sha256(change.source) == change.sha256 else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
        }
        var edits: [(NSRange, String)] = []
        for edit in change.edits {
            guard let selection = CherriSourceNavigation.selection(
                for: edit.range, in: original, allowEmpty: true) else {
                throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
            }
            edits.append((selection, edit.newText))
        }
        edits.sort { $0.0.location < $1.0.location }
        var previousEnd = 0
        var previousStart: Int?
        for (selection, _) in edits {
            guard selection.location >= previousEnd, selection.location != previousStart else {
                throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
            }
            previousEnd = selection.location + selection.length
            previousStart = selection.location
        }
        var applied = original
        for (selection, replacement) in edits.reversed() {
            applied = (applied as NSString).replacingCharacters(in: selection, with: replacement)
        }
        guard applied.utf8.elementsEqual(change.source.utf8) else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.invalid)
        }
        return applied
    }
}
