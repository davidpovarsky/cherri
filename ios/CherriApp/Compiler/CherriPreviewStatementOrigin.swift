import Foundation

extension CherriPreviewSourceMap {
    /// Original compiler provenance for one authored call statement, including
    /// a binding prefix. UTF-8 offsets never authorize parameter inversion.
    struct StatementOrigin: Codable, Sendable {
        let start: Int
        let end: Int
    }
}
