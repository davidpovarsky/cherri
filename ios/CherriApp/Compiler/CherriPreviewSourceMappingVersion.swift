import Foundation

extension CherriPreviewSourceMap {
    /// Version 2 is an explicit V2-only compiler capability. Legacy and
    /// Automatic requests retain the original version-1 bridge contract.
    static func requestedVersion(for mode: String) -> Int? {
        mode == "v2" ? 2 : nil
    }

    var supportsNativeSourceEditing: Bool {
        switch (version, mode) {
        case (1, "v2"), (1, "legacy"), (2, "v2"): return true
        default: return false
        }
    }

    /// Omitting version 1 preserves the original JSON request shape.
    var explicitRequestVersion: Int? { version == 1 ? nil : version }
}
