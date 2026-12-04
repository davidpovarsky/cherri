import Foundation

/// Localizes interface chrome only. Documentation titles, prose, code examples
/// and search queries remain the original content, never localization keys.
enum DocumentationText {
    static func text(_ key: String, bundle: Bundle = .main) -> String {
        bundle.localizedString(forKey: key, value: key, table: "Documentation")
    }

    static func offlineSummary(version: String, bundle: Bundle = .main) -> String {
        // A literal replacement preserves the version's exact bytes, including
        // percent signs and Unicode, without locale-dependent format rewriting.
        text("Cherri {version} documentation · Available offline", bundle: bundle)
            .replacingOccurrences(of: "{version}", with: version)
    }

    static func errorDescription(_ error: Error, bundle: Bundle = .main) -> String {
        guard let documentationError = error as? DocumentationError else {
            return error.localizedDescription
        }
        switch documentationError {
        case .unavailable:
            return text("The bundled documentation is unavailable.", bundle: bundle)
        case .invalid:
            return text("The bundled documentation could not be verified.", bundle: bundle)
        }
    }
}
