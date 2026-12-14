import CryptoKit
import Foundation

/// Compiler provenance for initial navigation only. This sidecar is never
/// passed to source-edit APIs and does not grant scalar or structural authority.
struct CherriPreviewNavigationMap: Decodable, Sendable {
    struct Document: Decodable, Sendable {
        let uri: String
        // Preserve the wire spelling for integrity; UUID decoding normalizes it.
        let documentId: String
        let revision: UInt64
        let assetRevision: UInt64

        func matches(_ current: CherriDocumentCompileContext) -> Bool {
            uri.utf8.elementsEqual(current.uri.utf8)
                && UUID(uuidString: documentId) == current.documentID
                && revision == current.revision && assetRevision == current.assetRevision
        }
    }

    struct InitialAction: Decodable, Sendable {
        struct Function: Decodable, Sendable {
            let name: String
            let declarationStart: Int
            let declarationEnd: Int
        }

        let reason: String
        let actionIndex: Int
        let actionIdentifier: String
        let callStart: Int
        let callEnd: Int
        let generatedPrefixEnd: Int
        let function: Function
    }

    let version: Int
    let name: String
    let mode: String
    let buildProfile: String
    let sourceSHA256: String
    let plistSHA256: String
    let actionCount: Int
    let document: Document?
    let initialAction: InitialAction?
    let integritySHA256: String

    /// The shared v1 codec uses framed UTF-8 fields, independent of JSON key
    /// ordering, escaping or Unicode normalization in either implementation.
    var canonicalIntegrityBytes: Data {
        var data = Data("CherriPreviewNavigation/v1\n".utf8)
        func field(_ value: String) {
            let bytes = Data(value.utf8)
            data.append(contentsOf: String(bytes.count).utf8)
            data.append(0x3a)
            data.append(bytes)
        }
        field(String(version))
        field(name)
        field(mode)
        field(buildProfile)
        field(sourceSHA256)
        field(plistSHA256)
        field(String(actionCount))
        field(document == nil ? "0" : "1")
        if let document {
            field(document.uri)
            field(document.documentId)
            field(String(document.revision))
            field(String(document.assetRevision))
        }
        field(initialAction == nil ? "0" : "1")
        if let initialAction {
            field(initialAction.reason)
            field(String(initialAction.actionIndex))
            field(initialAction.actionIdentifier)
            field(String(initialAction.callStart))
            field(String(initialAction.callEnd))
            field(String(initialAction.generatedPrefixEnd))
            field(initialAction.function.name)
            field(String(initialAction.function.declarationStart))
            field(String(initialAction.function.declarationEnd))
        }
        return data
    }

    var calculatedIntegritySHA256: String { Self.digest(canonicalIntegrityBytes) }

    func validatedInitialAction(in compiled: CompiledShortcut,
                                actions: [NativeShortcutAction]) -> Int? {
        let request = compiled.sourceRequest
        guard version == 1, mode == "v2", compiled.actualMode == "v2", request.mode == "v2",
              name.utf8.elementsEqual(request.name.utf8),
              name.utf8.elementsEqual(compiled.name.utf8),
              buildProfile == request.buildProfile.rawValue,
              sourceSHA256 == Self.digest(Data(request.source.utf8)),
              plistSHA256 == Self.digest(compiled.plist),
              actionCount == actions.count, actionCount > 0,
              integritySHA256 == calculatedIntegritySHA256 else { return nil }
        switch (document, request.document) {
        case (nil, nil): break
        case let (mapped?, current?) where mapped.matches(current): break
        default: return nil
        }
        guard let target = initialAction,
              target.reason == "function-dispatch",
              target.actionIndex > 0, target.actionIndex < actions.count,
              target.generatedPrefixEnd == target.actionIndex,
              actions[target.actionIndex].id == target.actionIndex,
              target.actionIdentifier.utf8.elementsEqual(actions[target.actionIndex].identifier.utf8),
              !target.function.name.isEmpty, !target.function.name.utf8.contains(0) else { return nil }
        let bytes = Array(request.source.utf8)
        func validRange(_ start: Int, _ end: Int) -> Bool {
            guard start >= 0, start < end, end <= bytes.count else { return false }
            return bytes[start] & 0xc0 != 0x80
                && (end == bytes.count || bytes[end] & 0xc0 != 0x80)
        }
        guard validRange(target.callStart, target.callEnd),
              validRange(target.function.declarationStart, target.function.declarationEnd),
              target.function.declarationStart <= target.callStart,
              target.callEnd <= target.function.declarationEnd else { return nil }
        return target.actionIndex
    }

    private static func digest(_ bytes: Data) -> String {
        SHA256.hash(data: bytes).map { String(format: "%02x", $0) }.joined()
    }
}

/// Navigation is optional presentation metadata. Malformed sidecars disable
/// their hint without discarding an otherwise valid compiler result.
struct CherriPreviewNavigationPayload: Decodable, Sendable {
    let value: CherriPreviewNavigationMap?
    init(from decoder: Decoder) throws {
        value = try? CherriPreviewNavigationMap(from: decoder)
    }
}
