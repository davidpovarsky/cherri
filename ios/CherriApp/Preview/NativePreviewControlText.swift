import Foundation

/// Interface text only. Catalog titles, authored values, wire keys and compiler
/// diagnostics are displayed verbatim, without using them as localization keys.
enum NativePreviewControlText {
    static func text(_ key: String, bundle: Bundle = .main) -> String {
        bundle.localizedString(forKey: key, value: key, table: "PreviewControls")
    }

    static func count(_ key: String, _ count: Int, bundle: Bundle = .main) -> String {
        // Keep the original decimal count (including large values) unchanged;
        // localizedStringWithFormat would insert locale-specific separators.
        String(format: text(key, bundle: bundle), count)
    }

    static func edit(label: String, bundle: Bundle = .main) -> String {
        // Concatenation retains authored UTF-8 and the existing English AX
        // label; a formatted %@ value may add bidi-isolation characters.
        "\(text("Edit", bundle: bundle)) \(label)"
    }
}
