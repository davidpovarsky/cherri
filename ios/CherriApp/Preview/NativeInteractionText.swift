import Foundation

/// Interaction chrome only; authored source and catalog metadata stay verbatim.
enum NativeInteractionText {
    static func text(_ key: String, bundle: Bundle = .main) -> String {
        bundle.localizedString(forKey: key, value: key, table: "NativeInteractions")
    }

    static func selected(_ count: Int, bundle: Bundle = .main) -> String {
        String(format: text("%d selected", bundle: bundle), count)
    }
}
