import Foundation

/// Localizes interface text only. Authored labels, expressions, and compiler
/// diagnostics remain verbatim and never become localization lookup keys.
enum NativeSourceParameterText {
    static func text(_ key: String, bundle: Bundle = .main) -> String {
        bundle.localizedString(forKey: key, value: key, table: "SourceParameters")
    }

    static func location(context: String, line: Int, bundle: Bundle = .main) -> String {
        String.localizedStringWithFormat(text("%1$@ · Line %2$ld", bundle: bundle), context, line)
    }

    static func field(title: String, value: String) -> String {
        // Preserve the original accessibility label, including exact authored
        // bytes. Foundation's formatted %@ values can add bidi-isolation marks.
        "\(title): \(value)"
    }
}
