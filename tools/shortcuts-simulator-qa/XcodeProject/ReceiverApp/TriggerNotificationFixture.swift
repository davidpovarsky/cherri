import Foundation
import UserNotifications
import UIKit
import CryptoKit

/// Synthetic local-notification source for real Shortcuts trigger tests.
/// Requests normal Apple authorization; never changes authorization state itself.
enum TriggerNotificationFixture {
    private static let prefix = "CHERRI_QA_TRIGGER_"
    private static let receiptQueue = DispatchQueue(label: "org.cherrilang.qa.notification-receipts")

    static func handle(_ url: URL) -> Bool {
        guard url.scheme?.lowercased() == "cherriqa",
              let host = url.host?.lowercased(),
              ["notification-fixture", "notification-status"].contains(host) else { return false }
        guard let parts = URLComponents(url: url, resolvingAgainstBaseURL: false),
              let items = parts.queryItems, items.count == 1, items[0].name == "nonce",
              let nonce = items[0].value,
              nonce.range(of: "^[a-f0-9]{32}$", options: .regularExpression) != nil else {
            CallbackEventStore.shared.logTrigger("CHERRI_QA_NOTIFICATION_INVALID_REQUEST")
            return true
        }
        if host == "notification-status" { observeDelivery(nonce) }
        else { schedule(nonce) }
        return true
    }

    private static func receiptURL(_ nonce: String) -> URL {
        FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0]
            .appendingPathComponent("trigger-notification-" + nonce + ".json")
    }

    private static func update(_ nonce: String, fields: [String: Any]) {
        receiptQueue.sync {
        let file = receiptURL(nonce)
        var value = ((try? Data(contentsOf: file)).flatMap {
            try? JSONSerialization.jsonObject(with: $0) as? [String: Any]
        }) ?? [:]
        value["schema"] = "cherri-native-notification-fixture/1"
        value["nonce"] = nonce
        value["requestIdentifier"] = prefix + nonce
        value["sourceBundle"] = Bundle.main.bundleIdentifier ?? ""
        value["updatedUTC"] = ISO8601DateFormatter().string(from: Date())
        value["shortcutsEventVerified"] = false
        for (key, field) in fields { value[key] = field }
        if let data = try? JSONSerialization.data(withJSONObject: value, options: [.prettyPrinted, .sortedKeys]) {
            try? data.write(to: file, options: .atomic)
        }
        }
        if let state = fields["state"] as? String {
            CallbackEventStore.shared.logTrigger("CHERRI_QA_NOTIFICATION_" + state)
        }
    }

    static func schedule(_ nonce: String) {
        guard nonce.range(of: "^[a-f0-9]{32}$", options: .regularExpression) != nil,
              !FileManager.default.fileExists(atPath: receiptURL(nonce).path) else { return }
        update(nonce, fields: ["state": "AUTHORIZATION_REQUESTED", "notificationScheduled": false,
                              "notificationDelivered": false])
        let center = UNUserNotificationCenter.current()
        center.requestAuthorization(options: [.alert, .sound]) { granted, error in
            center.getNotificationSettings { settings in
                update(nonce, fields: ["authorizationGranted": granted,
                    "authorizationStatus": settings.authorizationStatus.rawValue])
                guard granted, error == nil else {
                    update(nonce, fields: ["state": "AUTHORIZATION_DENIED_OR_FAILED",
                        "errorDomain": (error as NSError?)?.domain ?? "",
                        "errorCode": (error as NSError?)?.code ?? 0])
                    return
                }
                DispatchQueue.main.async {
                    do {
                        let content = UNMutableNotificationContent()
                        content.title = prefix + "TITLE_" + nonce
                        content.subtitle = prefix + "SUBTITLE_" + nonce
                        content.body = prefix + "BODY_" + nonce
                        content.userInfo = ["CherriQANonce": nonce]
                        let renderer = UIGraphicsImageRenderer(size: CGSize(width: 32, height: 32))
                        let png = renderer.pngData { context in
                            UIColor.systemBlue.setFill()
                            context.fill(CGRect(x: 0, y: 0, width: 32, height: 32))
                            UIColor.white.setFill()
                            context.fill(CGRect(x: 8, y: 8, width: 16, height: 16))
                        }
                        let attachmentURL = receiptURL(nonce).deletingLastPathComponent()
                            .appendingPathComponent("CHERRI_QA_ATTACHMENT_" + nonce + ".png")
                        try png.write(to: attachmentURL, options: .withoutOverwriting)
                        content.attachments = [try UNNotificationAttachment(identifier: prefix + "ATTACHMENT_" + nonce,
                            url: attachmentURL, options: nil)]
                        let trigger = UNTimeIntervalNotificationTrigger(timeInterval: 30, repeats: false)
                        let request = UNNotificationRequest(identifier: prefix + nonce, content: content, trigger: trigger)
                        update(nonce, fields: ["title": content.title, "subtitle": content.subtitle,
                            "body": content.body, "attachmentCount": content.attachments.count,
                            "attachmentSHA256": SHA256.hash(data: png).map { String(format: "%02x", $0) }.joined(),
                            "attachmentBytes": png.count, "deliveryDelaySeconds": 30])
                        center.add(request) { error in
                            update(nonce, fields: ["state": error == nil ? "SCHEDULED" : "SCHEDULE_FAILED",
                                "notificationScheduled": error == nil,
                                "errorDomain": (error as NSError?)?.domain ?? "",
                                "errorCode": (error as NSError?)?.code ?? 0])
                        }
                    } catch {
                        update(nonce, fields: ["state": "FIXTURE_FAILED",
                            "errorDomain": (error as NSError).domain, "errorCode": (error as NSError).code])
                    }
                }
            }
        }
    }

    private static func observeDelivery(_ nonce: String) {
        guard FileManager.default.fileExists(atPath: receiptURL(nonce).path) else { return }
        UNUserNotificationCenter.current().getDeliveredNotifications { notifications in
            let matches = notifications.filter { $0.request.identifier == prefix + nonce }
            update(nonce, fields: ["state": "DELIVERY_OBSERVED", "notificationDelivered": matches.count == 1,
                "deliveredMatches": matches.count,
                "delivered": matches.map { notification in
                    ["identifier": notification.request.identifier,
                     "date": ISO8601DateFormatter().string(from: notification.date),
                     "title": notification.request.content.title,
                     "body": notification.request.content.body,
                     "attachmentCount": notification.request.content.attachments.count] as [String: Any]
                }])
        }
    }
}
