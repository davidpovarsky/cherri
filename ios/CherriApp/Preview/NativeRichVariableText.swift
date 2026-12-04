import Foundation

/// Localizes interface chrome only. Variable names, types, properties and UUIDs
/// remain exact authored/compiler data and never become localization keys.
enum NativeRichVariableText {
    static func text(_ key: String, bundle: Bundle = .main) -> String {
        bundle.localizedString(forKey: key, value: key, table: "RichVariable")
    }

    static func typeValue(_ type: String, bundle: Bundle = .main) -> String {
        // Do not format user data through %@: it can add bidi-isolation marks.
        text("Type", bundle: bundle) + ": " + type
    }
}
