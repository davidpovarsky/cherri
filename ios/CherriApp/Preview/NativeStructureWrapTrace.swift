import Foundation
#if DEBUG
import OSLog
#endif

/// Diagnostic lifecycle only: no source text, parameter value or file path is logged.
enum NativeStructureWrapTrace {
    static func record(_ event: String, selection: NativeStructureWrapSheet.Selection?) {
#if DEBUG
        let logger = Logger(subsystem: "org.cherrilang.Cherri", category: "NativeStructureWrap")
        let identity = selection?.id.uuidString ?? "none"
        let kind = selection?.kind.rawValue ?? "none"
        let action = selection?.actionIndex ?? -1
        logger.notice("\(event, privacy: .public) selection=\(identity, privacy: .public) kind=\(kind, privacy: .public) action=\(action)")
#endif
    }
}
