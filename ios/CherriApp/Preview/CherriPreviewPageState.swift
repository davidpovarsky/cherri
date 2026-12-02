import Foundation

/// Readiness and metadata belong to one preview document, not merely its payload.
/// Error HTML never becomes a preview document when its navigation finishes.
struct CherriPreviewPageState {
    struct Navigation: Equatable {
        fileprivate let generation: UUID
    }

    struct Registration: Equatable {
        let text: String
        fileprivate let generation: UUID
        fileprivate let requestID: UUID
    }

    private enum PageKind {
        case unloaded
        case preview
        case error(compilationID: UUID)
    }

    private var pageKind = PageKind.unloaded
    private var generation = UUID()
    private var pendingNavigation: Navigation?
    private var pendingRegistration: Registration?
    private var registeredMetadata: String?

    private(set) var isReady = false

    var hasPendingMetadataRegistration: Bool {
        pendingRegistration != nil
    }

    /// Call before loading the real bundled preview, including recovery from error HTML.
    mutating func beginPreviewLoad() {
        pageKind = .preview
        invalidateDocument()
    }

    /// Associate this token with the actual WKNavigation, then pass it at didFinish.
    /// Navigation changes the document even when the intended page kind is unchanged.
    mutating func navigationStarted() -> Navigation {
        invalidateDocument()
        let navigation = Navigation(generation: generation)
        pendingNavigation = navigation
        return navigation
    }

    /// A finish is consumed once and only the current real preview can become ready.
    mutating func navigationFinished(_ navigation: Navigation) -> Bool {
        guard navigation.generation == generation,
              pendingNavigation == navigation else { return false }
        pendingNavigation = nil
        guard case .preview = pageKind else { return false }
        isReady = true
        return true
    }

    mutating func showError(compilationID: UUID) {
        pageKind = .error(compilationID: compilationID)
        invalidateDocument()
    }

    /// Repeated updates for the failed compilation must not reload and fail in a loop.
    func needsPreviewReload(for compilationID: UUID) -> Bool {
        guard case let .error(failedCompilationID) = pageKind else { return false }
        return compilationID != failedCompilationID
    }

    /// Use for content-process termination or dismantling; retain the intended page kind.
    mutating func invalidateDocument() {
        generation = UUID()
        isReady = false
        pendingNavigation = nil
        pendingRegistration = nil
        registeredMetadata = nil
    }

    mutating func beginMetadataRegistration(_ text: String?) -> Registration? {
        guard isReady, case .preview = pageKind,
              let text, !text.isEmpty else { return nil }

        if let pendingRegistration {
            // A different request supersedes the pending one, including A -> B -> A.
            guard pendingRegistration.text != text else { return nil }
        } else if registeredMetadata == text {
            return nil
        }

        let registration = Registration(
            text: text,
            generation: generation,
            requestID: UUID()
        )
        pendingRegistration = registration
        return registration
    }

    /// True means this current completion was consumed, including a current failure.
    /// The caller derives succeeded from an actual JavaScript Boolean true and no error.
    mutating func completeMetadataRegistration(
        _ registration: Registration,
        succeeded: Bool
    ) -> Bool {
        guard isReady, case .preview = pageKind,
              registration.generation == generation,
              pendingRegistration == registration else { return false }

        pendingRegistration = nil
        // A failed script cannot certify either its payload or an earlier payload.
        // A later actual update can retry; this completion does not start another call.
        registeredMetadata = succeeded ? registration.text : nil
        return true
    }
}
