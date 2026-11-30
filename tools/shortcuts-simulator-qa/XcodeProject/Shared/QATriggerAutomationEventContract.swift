import Foundation

/// Strict payload validation only. A URL cannot establish its caller or prove
/// that Apple fired an automation; those are separate native timeline gates.
struct QATriggerAutomationEventContract {
    struct Context: Codable, Equatable {
        let nonce: String
        let shortcut: String

        func validate() throws {
            try require(isValidNonce(nonce), "CONTEXT_NONCE")
            try require(shortcut.range(of: "^cherri-[a-z0-9-]{1,120}$", options: .regularExpression) == (shortcut.startIndex..<shortcut.endIndex), "CONTEXT_SHORTCUT")
        }

        var expectedTitle: String { "CHERRI_QA_TRIGGER_TITLE_" + nonce }
        var expectedBody: String { "CHERRI_QA_TRIGGER_BODY_" + nonce }
    }

    struct Payload: Codable, Equatable {
        let nonce: String
        let shortcut: String
        let title: String
        let body: String
        let associatedType: String
        let associatedCount: Int
        let associatedSHA256: String?
    }

    struct Failure: Error, CustomStringConvertible {
        let code: String
        var description: String { code }
    }

    static func isValidNonce(_ value: String) -> Bool {
        value.range(of: "^[a-f0-9]{32}$", options: .regularExpression) == (value.startIndex..<value.endIndex)
    }

    private static func require(_ condition: Bool, _ code: String) throws {
        if !condition { throw Failure(code: code) }
    }

    static func parse(_ url: URL, context: Context) throws -> Payload {
        try context.validate()
        try require(url.absoluteString.utf8.count <= 8192, "URL_BOUND")
        guard let parts = URLComponents(url: url, resolvingAgainstBaseURL: false) else {
            throw Failure(code: "URL_COMPONENTS")
        }
        try require(parts.scheme?.lowercased() == "cherriqa" &&
                    parts.host?.lowercased() == "automation-event" &&
                    parts.port == nil && parts.user == nil && parts.password == nil &&
                    parts.path.isEmpty && parts.fragment == nil, "URL_ENDPOINT")
        guard let items = parts.queryItems else { throw Failure(code: "QUERY_MISSING") }
        let required = Set(["nonce", "shortcut", "title", "body", "associatedType", "associatedCount"])
        let allowed = required.union(["associatedSHA256"])
        try require(items.count == 6 || items.count == 7, "QUERY_COUNT")
        var values: [String: String] = [:]
        for item in items {
            try require(allowed.contains(item.name), "QUERY_UNKNOWN")
            try require(values[item.name] == nil, "QUERY_DUPLICATE")
            guard let value = item.value else { throw Failure(code: "QUERY_VALUE") }
            values[item.name] = value
        }
        try require(required.isSubset(of: Set(values.keys)), "QUERY_REQUIRED")
        try require(values["nonce"] == context.nonce, "EVENT_NONCE")
        try require(values["shortcut"] == context.shortcut, "EVENT_SHORTCUT")
        try require(values["title"] == context.expectedTitle, "EVENT_TITLE")
        try require(values["body"] == context.expectedBody, "EVENT_BODY")
        let type = values["associatedType"] ?? ""
        try require(!type.isEmpty && type.utf8.count <= 256 &&
                    type.rangeOfCharacter(from: .controlCharacters) == nil, "EVENT_TYPE")
        let countString = values["associatedCount"] ?? ""
        try require(countString.range(of: "^(0|[1-9][0-9]{0,2})$", options: .regularExpression) == (countString.startIndex..<countString.endIndex),
                    "EVENT_COUNT_SYNTAX")
        guard let count = Int(countString), count <= 128 else { throw Failure(code: "EVENT_COUNT_BOUND") }
        if let hash = values["associatedSHA256"] {
            try require(hash.range(of: "^[a-f0-9]{64}$", options: .regularExpression) == (hash.startIndex..<hash.endIndex), "EVENT_HASH")
        }
        return Payload(nonce: context.nonce, shortcut: context.shortcut,
                       title: context.expectedTitle, body: context.expectedBody,
                       associatedType: type, associatedCount: count,
                       associatedSHA256: values["associatedSHA256"])
    }
}


/// One synthetic source operation, with no decorated authority or extra query data.
struct QANotificationFixtureRequest {
    let operation: String
    let nonce: String

    static func parse(_ url: URL) throws -> QANotificationFixtureRequest {
        guard url.absoluteString.utf8.count <= 8192,
              let parts = URLComponents(url: url, resolvingAgainstBaseURL: false),
              parts.scheme?.lowercased() == "cherriqa",
              let operation = parts.host?.lowercased(),
              ["notification-fixture", "notification-status"].contains(operation),
              parts.user == nil, parts.password == nil, parts.port == nil,
              parts.path.isEmpty, parts.fragment == nil else {
            throw QATriggerAutomationEventContract.Failure(code: "NOTIFICATION_ENDPOINT")
        }
        guard let items = parts.queryItems, items.count == 1, items[0].name == "nonce",
              let nonce = items[0].value, QATriggerAutomationEventContract.isValidNonce(nonce) else {
            throw QATriggerAutomationEventContract.Failure(code: "NOTIFICATION_QUERY")
        }
        return QANotificationFixtureRequest(operation: operation, nonce: nonce)
    }
}
