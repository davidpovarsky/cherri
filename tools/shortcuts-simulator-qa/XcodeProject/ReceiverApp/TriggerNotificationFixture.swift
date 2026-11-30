import Foundation
import UserNotifications
import UIKit
import CryptoKit
import AppIntents
import CoreTransferable
import UniformTypeIdentifiers

/// Synthetic local-notification source for real Shortcuts trigger tests.
/// Requests normal Apple authorization; never changes authorization state itself.
enum TriggerNotificationFixture {
    private static let prefix = "CHERRI_QA_TRIGGER_"
    private static let receiptQueue = DispatchQueue(label: "org.cherrilang.qa.notification-receipts")

    static func handle(_ url: URL) -> Bool {
        guard url.scheme?.lowercased() == "cherriqa",
              let host = url.host?.lowercased(),
              ["notification-fixture", "notification-status"].contains(host) else { return false }
        guard let request = try? QANotificationFixtureRequest.parse(url) else {
            CallbackEventStore.shared.logTrigger("CHERRI_QA_NOTIFICATION_INVALID_REQUEST")
            return true
        }
        if request.operation == "notification-status" { observeDelivery(request.nonce) }
        else { schedule(request.nonce) }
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

    static func schedule(_ nonce: String, annotateEntity: Bool = false) {
        guard QATriggerAutomationEventContract.isValidNonce(nonce),
              !FileManager.default.fileExists(atPath: receiptURL(nonce).path) else { return }
        update(nonce, fields: ["state": "AUTHORIZATION_REQUESTED", "notificationScheduled": false,
                              "notificationDelivered": false, "entityAnnotationRequested": annotateEntity])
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
                        if annotateEntity {
                            if #available(iOS 27.0, *) {
                                try CherriQAPNGEntityStore.prepare(png: png)
                                content.appEntityIdentifiers = [
                                    EntityIdentifier(for: CherriQAPNGEntity.self,
                                                     identifier: CherriQAPNGEntityStore.identifier)
                                ]
                                update(nonce, fields: [
                                    "associatedEntityIdentifier": CherriQAPNGEntityStore.identifier,
                                    "associatedEntityDisplayMarker": CherriQAPNGEntityStore.displayMarker,
                                    "associatedEntityTypeDisplay": CherriQAPNGEntityStore.typeDisplay,
                                    "appEntityIdentifiers": content.appEntityIdentifiers.map(\.description),
                                    "expectedAssociatedEntityCount": 1,
                                    "expectedEntityExportContentType": UTType.png.identifier,
                                    "expectedEntityExportSHA256": CherriQAPNGEntityStore.pngSHA256,
                                    "expectedEntityExportBytes": CherriQAPNGEntityStore.pngBytes
                                ])
                            } else {
                                throw QATriggerAutomationEventContract.Failure(code: "ENTITY_ANNOTATION_UNAVAILABLE")
                            }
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


/// The single owned immutable entity used by the annotated-notification test.
/// Media attachment and entity annotation are intentionally distinct native APIs.
@available(iOS 27.0, *)
enum CherriQAPNGEntityStore {
    static let identifier = "cherri-qa-notification-content-v1"
    static let displayMarker = "CHERRI_QA_ENTITY_PNG_V1"
    static let typeDisplay = "Cherri QA PNG Content"
    static let pngBytes = 781
    static let pngSHA256 = "d8c55e88690d6d4fe54f23a4b818129064c2075051a56b98aa069daa1891dfa8"
    private static let queue = DispatchQueue(label: "org.cherrilang.qa.entity-fixture")

    private static var documents: URL {
        FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0]
    }
    private static var imageURL: URL {
        documents.appendingPathComponent("CHERRI_QA_ENTITY_PNG_V1.png")
    }

    private static func validate(_ data: Data) throws {
        guard data.count == pngBytes,
              SHA256.hash(data: data).map({ String(format: "%02x", $0) }).joined() == pngSHA256 else {
            throw QATriggerAutomationEventContract.Failure(code: "ENTITY_PNG_IDENTITY")
        }
    }

    static func prepare(png: Data) throws {
        try queue.sync {
            try validate(png)
            if FileManager.default.fileExists(atPath: imageURL.path) {
                try validate(Data(contentsOf: imageURL))
            } else {
                try png.write(to: imageURL, options: .withoutOverwriting)
            }
            let record: [String: Any] = ["schema": "cherri-owned-persistent-entity/1",
                "identifier": identifier, "displayMarker": displayMarker, "typeDisplay": typeDisplay,
                "contentType": UTType.png.identifier, "bytes": pngBytes, "sha256": pngSHA256]
            let data = try JSONSerialization.data(withJSONObject: record, options: [.prettyPrinted, .sortedKeys])
            let url = documents.appendingPathComponent("CHERRI_QA_ENTITY_PNG_V1.json")
            if FileManager.default.fileExists(atPath: url.path) {
                guard try Data(contentsOf: url) == data else {
                    throw QATriggerAutomationEventContract.Failure(code: "ENTITY_RECORD_IMMUTABLE")
                }
            } else {
                try data.write(to: url, options: .withoutOverwriting)
            }
        }
    }

    static func image(for identifier: String) throws -> Data {
        guard identifier == self.identifier else {
            throw QATriggerAutomationEventContract.Failure(code: "ENTITY_IDENTIFIER")
        }
        return try queue.sync {
            let data = try Data(contentsOf: imageURL)
            try validate(data)
            return data
        }
    }

    static func witness(_ operation: String, knownIdentifiers: [String], unknownCount: Int = 0) throws {
        let receipt: [String: Any] = ["schema": "cherri-native-entity-operation/1",
            "operation": operation, "requestedOwnedIdentifiers": knownIdentifiers,
            "unknownIdentifierCount": unknownCount, "entityIdentifier": identifier,
            "sourceBundle": Bundle.main.bundleIdentifier ?? "",
            "pngSHA256": pngSHA256, "pngBytes": pngBytes,
            "observedUTC": ISO8601DateFormatter().string(from: Date()),
            "automaticTriggerVerified": false, "formalAcceptanceGranted": false]
        let data = try JSONSerialization.data(withJSONObject: receipt, options: [.prettyPrinted, .sortedKeys])
        try data.write(to: documents.appendingPathComponent(
            "trigger-entity-" + operation + "-" + UUID().uuidString + ".json"), options: .withoutOverwriting)
    }
}

@available(iOS 27.0, *)
struct CherriQAPNGEntity: AppEntity, Transferable {
    let id: String
    static var typeDisplayRepresentation: TypeDisplayRepresentation {
        TypeDisplayRepresentation(name: "Cherri QA PNG Content")
    }
    static var defaultQuery: CherriQAPNGEntityQuery { CherriQAPNGEntityQuery() }
    var displayRepresentation: DisplayRepresentation {
        DisplayRepresentation(title: "CHERRI_QA_ENTITY_PNG_V1")
    }
    static var transferRepresentation: some TransferRepresentation {
        DataRepresentation(exportedContentType: .png) { entity in
            let data = try CherriQAPNGEntityStore.image(for: entity.id)
            try CherriQAPNGEntityStore.witness("export", knownIdentifiers: [entity.id])
            return data
        }
    }
}

@available(iOS 27.0, *)
struct CherriQAPNGEntityQuery: EntityQuery {
    func entities(for identifiers: [String]) async throws -> [CherriQAPNGEntity] {
        guard identifiers.count <= 16 else {
            throw QATriggerAutomationEventContract.Failure(code: "ENTITY_QUERY_BOUND")
        }
        let known = identifiers.filter { $0 == CherriQAPNGEntityStore.identifier }
        try CherriQAPNGEntityStore.witness("query", knownIdentifiers: known,
            unknownCount: identifiers.count - known.count)
        guard !known.isEmpty else { return [] }
        _ = try CherriQAPNGEntityStore.image(for: CherriQAPNGEntityStore.identifier)
        return [CherriQAPNGEntity(id: CherriQAPNGEntityStore.identifier)]
    }
}
