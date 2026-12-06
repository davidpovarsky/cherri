import CryptoKit
import Foundation

enum CherriReferenceText {
    static func value(_ key: String, _ fallback: String) -> String {
        Bundle.main.localizedString(forKey: key, value: fallback, table: "SymbolReferences")
    }
    static var action: String { value("action", "Find References") }
    static var stale: String { value("stale", "The source changed. Find references again.") }
    static var unavailable: String { value("unavailable", "References are not available for this document yet.") }
    static var invalid: String { value("invalid", "The returned source locations could not be verified.") }
}

struct CherriReferenceFailure: LocalizedError, Sendable {
    let message: String
    var errorDescription: String? { message }
}

struct CherriReferenceRequest: Encodable, Sendable {
    struct Document: Codable, Sendable {
        let uri: String
        let version: Int
    }
    struct Position: Encodable, Sendable {
        let line: Int
        let character: Int
    }
    struct Context: Encodable, Sendable {
        let includeDeclaration: Bool
    }
    let textDocument: Document
    let position: Position
    let context = Context(includeDeclaration: true)
}

struct CherriReferenceDocument: Decodable, Identifiable, Sendable {
    let uri: String
    let version: Int?
    let text: String
    let sha256: String
    var id: String { uri }

    var displayName: String {
        guard let url = URL(string: uri), url.isFileURL else {
            return CherriReferenceText.value("untitled", "Untitled")
        }
        return url.lastPathComponent
    }

    var displayPath: String {
        guard let url = URL(string: uri), url.isFileURL else { return displayName }
        return url.path
    }
}

struct CherriReferenceLocation: Decodable, Hashable, Sendable {
    let uri: String
    let range: CherriWireRange
    let name: String
    let declaration: Bool
}

struct CherriReferenceResponse: Decodable, Sendable {
    let ok: Bool
    let error: String?
    let textDocument: CherriReferenceRequest.Document?
    let coverage: String?
    let documents: [CherriReferenceDocument]?
    let locations: [CherriReferenceLocation]?
}

struct CherriReferenceTarget: Identifiable, Sendable {
    let document: CherriReferenceDocument
    let location: CherriReferenceLocation
    let selection: NSRange

    var id: String {
        "\(document.uri)|\(location.range.start.line):\(location.range.start.character)"
            + "|\(location.range.end.line):\(location.range.end.character)|\(location.declaration)"
    }

    var linePreview: String {
        let lines = document.text.components(separatedBy: "\n")
        guard lines.indices.contains(location.range.start.line) else { return "" }
        return lines[location.range.start.line].trimmingCharacters(in: .whitespacesAndNewlines)
    }

    var navigation: CherriSourceNavigation {
        CherriSourceNavigation(source: document.text, selection: selection,
                               line: location.range.start.line,
                               column: location.range.start.character,
                               messageOverride: String.localizedStringWithFormat(
                                CherriReferenceText.value("location", "%1$@ at %2$ld:%3$ld"),
                                location.name, location.range.start.line + 1,
                                location.range.start.character + 1))
    }
}

struct CherriReferenceSearch: Identifiable {
    let id = UUID()
    let owner: UUID
    let generation: UInt64
    let registration: CherriLanguageDocumentRegistration
    let sourcePosition: CherriCompletionRequest
    let targets: [CherriReferenceTarget]
    let documents: [CherriReferenceDocument]
}

enum CherriReferenceValidation {
    static func targets(_ response: CherriReferenceResponse,
                        requested: CherriReferenceRequest,
                        source: String,
                        overlays: [String: String]) throws -> [CherriReferenceTarget] {
        guard response.ok else {
            throw CherriReferenceFailure(message: response.error ?? CherriReferenceText.unavailable)
        }
        guard let identity = response.textDocument,
              identity.uri.utf8.elementsEqual(requested.textDocument.uri.utf8),
              identity.version == requested.textDocument.version,
              response.coverage == "authorized-import-closure",
              let documents = response.documents, let locations = response.locations
        else { throw CherriReferenceFailure(message: CherriReferenceText.invalid) }

        var byURI: [String: CherriReferenceDocument] = [:]
        for document in documents {
            let digest = SHA256.hash(data: Data(document.text.utf8))
                .map { String(format: "%02x", $0) }.joined()
            guard !document.uri.isEmpty, byURI[document.uri] == nil,
                  digest == document.sha256 else {
                throw CherriReferenceFailure(message: CherriReferenceText.invalid)
            }
            if let overlay = overlays[document.uri] {
                guard overlay.utf8.elementsEqual(document.text.utf8),
                      document.version == requested.textDocument.version else {
                    throw CherriReferenceFailure(message: CherriReferenceText.stale)
                }
            }
            byURI[document.uri] = document
        }
        guard let entry = byURI[requested.textDocument.uri],
              entry.text.utf8.elementsEqual(source.utf8),
              entry.version == requested.textDocument.version else {
            throw CherriReferenceFailure(message: CherriReferenceText.stale)
        }

        var seen: Set<CherriReferenceLocation> = []
        return try locations.map { location in
            guard seen.insert(location).inserted,
                  let document = byURI[location.uri],
                  let selection = CherriSourceNavigation.selection(
                    for: location.range, in: document.text),
                  (document.text as NSString).substring(with: selection).utf8
                    .elementsEqual(location.name.utf8) else {
                throw CherriReferenceFailure(message: CherriReferenceText.invalid)
            }
            return CherriReferenceTarget(document: document, location: location, selection: selection)
        }
    }
}
