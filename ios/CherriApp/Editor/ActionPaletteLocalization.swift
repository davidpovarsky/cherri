import Foundation

/// Localizes palette chrome only. Compiler/provider metadata stays verbatim.
enum ActionPaletteText {
    static func value(_ english: String, bundle: Bundle = .main) -> String {
        bundle.localizedString(forKey: english, value: english, table: "ActionPalette")
    }

    static func compilerCount(matching: Int, total: Int, bundle: Bundle = .main) -> String {
        String.localizedStringWithFormat(
            value("Compiler catalog: %1$ld of %2$ld actions", bundle: bundle), matching, total)
    }

    static func providerCount(matching: Int, total: Int, bundle: Bundle = .main) -> String {
        String.localizedStringWithFormat(
            value("Provider catalog: %1$ld of %2$ld actions", bundle: bundle), matching, total)
    }
}
