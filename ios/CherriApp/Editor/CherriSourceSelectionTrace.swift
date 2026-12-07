#if DEBUG
import Foundation
import UIKit

/// Source-free observation for the original UI acceptance tests. The trace is
/// bounded and survives app termination in its own app-cache file. It never
/// supplies authorization, selection, retries or success to the product.
@MainActor
enum CherriSourceSelectionTrace {
    enum Event: String {
        case deliveryCreated, nativeObserved, nativeDetached, observationRejected, nativeReady
        case anchorAttached, anchorDetached, anchorDeliveryChanged, anchorWindowChanged
        case deliveryAdmissionRejected, publicationQueued, queueSuperseded
        case queueAdmissionRejected, layoutAdmissionRejected, nativeRevealed
        case navigationAccepted, completionChanged, publicationRejected, published
        case documentChanged, ownerChanged, editorActionRejected
        case renameSynchronization, renamePresented, renameFieldChanged, renameActionReceived, renameFinished
        case renameCallbackEntered, renamePresentationHost
        case locatorHierarchy
    }

    private static let enabled = ProcessInfo.processInfo.arguments.contains("--uitesting")
        || ProcessInfo.processInfo.arguments.contains("--source-selection-trace")
    private static let sessionID = UUID()
    private static let maximumRecords = 512
    private static let maximumBytes = 131_072
    private static var records = 0
    private static var bytes = 0
    private static var handle: FileHandle?
    private static var unavailable = false

    static var canRecord: Bool {
        enabled && !unavailable && records < maximumRecords && bytes < maximumBytes
    }

    static func record(_ event: Event, navigationID: UUID? = nil, deliveryID: UUID? = nil,
                       previousDeliveryID: UUID? = nil, revision: UInt64? = nil,
                       view: UIView? = nil, anchor: UIView? = nil,
                       owner: CherriSourceNavigation.Owner? = nil,
                       selection: NSRange? = nil, target: NSRange? = nil,
                       flags: [String: Bool] = [:], locator: [String: Any]? = nil) {
        guard enabled, !unavailable, records < maximumRecords else { return }
        var value: [String: Any] = [
            "schemaVersion": 1, "sessionID": sessionID.uuidString,
            "processID": ProcessInfo.processInfo.processIdentifier,
            "event": event.rawValue, "sequence": records,
            "uptime": ProcessInfo.processInfo.systemUptime, "flags": flags
        ]
        if let locator { value["locator"] = locator }
        if let navigationID { value["navigationID"] = navigationID.uuidString }
        if let deliveryID { value["deliveryID"] = deliveryID.uuidString }
        if let previousDeliveryID { value["previousDeliveryID"] = previousDeliveryID.uuidString }
        if let revision { value["revision"] = revision }
        if let view { value["viewID"] = String(describing: ObjectIdentifier(view)) }
        if let anchor { value["anchorID"] = String(describing: ObjectIdentifier(anchor)) }
        if let owner {
            value["documentID"] = owner.documentID.uuidString
            value["languageOwnerID"] = owner.languageOwnerID.uuidString
        }
        if let selection { value["selection"] = [selection.location, selection.length] }
        if let target { value["target"] = [target.location, target.length] }
        do {
            var line = try JSONSerialization.data(withJSONObject: value, options: [.sortedKeys])
            line.append(10)
            guard bytes + line.count <= maximumBytes else { return }
            if handle == nil {
                guard let cache = FileManager.default.urls(for: .cachesDirectory,
                                                           in: .userDomainMask).first else { return }
                let directory = cache.appendingPathComponent("CherriSourceSelectionTrace", isDirectory: true)
                try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true,
                                                        attributes: [.posixPermissions: 0o700])
                let file = directory.appendingPathComponent("trace-\(sessionID.uuidString).jsonl")
                guard !FileManager.default.fileExists(atPath: file.path),
                      FileManager.default.createFile(atPath: file.path, contents: nil,
                                                     attributes: [.posixPermissions: 0o600]) else { return }
                handle = try FileHandle(forWritingTo: file)
            }
            try handle?.write(contentsOf: line)
            try handle?.synchronize()
            bytes += line.count
            records += 1
        } catch {
            unavailable = true
            try? handle?.close()
            handle = nil
        }
    }
}
#endif
