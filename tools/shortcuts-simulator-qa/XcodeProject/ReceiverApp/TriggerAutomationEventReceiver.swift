import Foundation
import CryptoKit

/// Receives only a pre-armed synthetic notification fixture's authored URL.
/// This receipt intentionally does not assert caller identity or automatic firing.
enum TriggerAutomationEventReceiver {
    private static let queue = DispatchQueue(label: "org.cherrilang.qa.automation-event")
    private static var documents: URL {
        FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0]
    }
    private static var activeContext: URL {
        documents.appendingPathComponent("trigger-automation-event-active-context.json")
    }

    static func armFromLaunchArguments(_ args: [String]) {
        let nonceFlag = "--trigger-event-nonce"
        let shortcutFlag = "--trigger-event-shortcut"
        guard args.contains(nonceFlag) || args.contains(shortcutFlag) else { return }
        do {
            guard args.filter({ $0 == nonceFlag }).count == 1,
                  args.filter({ $0 == shortcutFlag }).count == 1,
                  let nonceIndex = args.firstIndex(of: nonceFlag), nonceIndex + 1 < args.count,
                  let nameIndex = args.firstIndex(of: shortcutFlag), nameIndex + 1 < args.count else {
                throw QATriggerAutomationEventContract.Failure(code: "ARM_ARGUMENTS")
            }
            let context = QATriggerAutomationEventContract.Context(
                nonce: args[nonceIndex + 1], shortcut: args[nameIndex + 1])
            try context.validate()
            try queue.sync {
                let encoder = JSONEncoder()
                encoder.outputFormatting = [.prettyPrinted, .sortedKeys]
                let data = try encoder.encode(context)
                let archive = documents.appendingPathComponent("trigger-automation-event-context-" + context.nonce + ".json")
                if FileManager.default.fileExists(atPath: archive.path) {
                    guard try Data(contentsOf: archive) == data else {
                        throw QATriggerAutomationEventContract.Failure(code: "ARM_CONTEXT_CONFLICT")
                    }
                } else {
                    try data.write(to: archive, options: .withoutOverwriting)
                }
                try data.write(to: activeContext, options: .atomic)
            }
            CallbackEventStore.shared.logTrigger("CHERRI_QA_AUTOMATION_EVENT_ARMED")
        } catch {
            CallbackEventStore.shared.logTrigger("CHERRI_QA_AUTOMATION_EVENT_ARM_REJECTED")
        }
    }

    static func handle(_ url: URL) -> Bool {
        guard url.scheme?.lowercased() == "cherriqa",
              url.host?.lowercased() == "automation-event" else { return false }
        do {
            try queue.sync {
                let contextData = try Data(contentsOf: activeContext)
                let context = try JSONDecoder().decode(QATriggerAutomationEventContract.Context.self, from: contextData)
                let payload = try QATriggerAutomationEventContract.parse(url, context: context)
                let target = documents.appendingPathComponent("trigger-automation-event-" + context.nonce + ".json")
                guard !FileManager.default.fileExists(atPath: target.path) else {
                    throw QATriggerAutomationEventContract.Failure(code: "EVENT_REPLAY")
                }
                let data = try JSONEncoder().encode(payload)
                guard let fields = try JSONSerialization.jsonObject(with: data) as? [String: Any] else {
                    throw QATriggerAutomationEventContract.Failure(code: "EVENT_FIELDS")
                }
                var receipt: [String: Any] = [
                    "schema": "cherri-trigger-automation-event-receipt/1",
                    "receivedUTC": ISO8601DateFormatter().string(from: Date()),
                    "eventSource": "shortcut-authored-automation-event",
                    "transport": "custom-url",
                    "nativeEndpoint": "automation-event",
                    "receiverSelfTest": false,
                    "xCallbackVerified": false,
                    "callerIdentityVerified": false,
                    "automaticTriggerVerified": false,
                    "payloadValidation": "PASS",
                    "contextSHA256": SHA256.hash(data: contextData).map { String(format: "%02x", $0) }.joined(),
                    "expectedAssociatedCount": 1,
                    "associatedCountMatchesExpected": payload.associatedCount == 1,
                    "payload": fields
                ]
                if let hash = payload.associatedSHA256 {
                    let source = documents.appendingPathComponent("trigger-notification-" + context.nonce + ".json")
                    if let raw = try? Data(contentsOf: source),
                       let fixture = try? JSONSerialization.jsonObject(with: raw) as? [String: Any],
                       let expected = fixture["attachmentSHA256"] as? String {
                        receipt["attachmentHashMatchesSource"] = hash == expected
                        receipt["sourceAttachmentSHA256"] = expected
                    }
                }
                try JSONSerialization.data(withJSONObject: receipt, options: [.prettyPrinted, .sortedKeys])
                    .write(to: target, options: .withoutOverwriting)
            }
            CallbackEventStore.shared.logTrigger("CHERRI_QA_AUTOMATION_EVENT_RECEIVED")
        } catch {
            let code = (error as? QATriggerAutomationEventContract.Failure)?.code ?? "EVENT_CONTEXT_OR_STORAGE"
            let receipt: [String: Any] = ["schema": "cherri-trigger-automation-event-rejection/1",
                "receivedUTC": ISO8601DateFormatter().string(from: Date()),
                "error": code, "automaticTriggerVerified": false, "xCallbackVerified": false]
            if let data = try? JSONSerialization.data(withJSONObject: receipt, options: [.prettyPrinted, .sortedKeys]) {
                try? data.write(to: documents.appendingPathComponent(
                    "trigger-automation-event-rejected-" + UUID().uuidString + ".json"), options: .withoutOverwriting)
            }
            CallbackEventStore.shared.logTrigger("CHERRI_QA_AUTOMATION_EVENT_REJECTED_" + code)
        }
        return true
    }
}
