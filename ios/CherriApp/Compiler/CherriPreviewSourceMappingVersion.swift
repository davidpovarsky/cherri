import Foundation

extension CherriPreviewSourceMap {
    /// Version 3 is an explicit V2-only compiler capability. Legacy and
    /// Automatic requests retain the original version-1 bridge contract.
    static func requestedVersion(for mode: String) -> Int? {
        mode == "v2" ? 3 : nil
    }

    var supportsNativeSourceEditing: Bool {
        guard version == 3 || entries.allSatisfy({ $0.function == nil }) else { return false }
        switch (version, mode) {
        case (1, "v2"), (1, "legacy"), (2, "v2"), (3, "v2"): return true
        default: return false
        }
    }

    /// Omitting version 1 preserves the original JSON request shape.
    var explicitRequestVersion: Int? { version == 1 ? nil : version }
}
