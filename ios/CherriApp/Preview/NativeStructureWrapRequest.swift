import Foundation

/// The visible editor delegates to the same source-bound operations qualified
/// by the original Swift/C bridge suites.
enum NativeStructureWrapRequest: Equatable, Sendable {
    case conditional(Bool)
    case repeatCount(Int)
    case menu(NativeMenuWrapping.Configuration)

    enum Kind: String, CaseIterable, Identifiable {
        case conditional = "Wrap in If"
        case repeatCount = "Wrap in Repeat"
        case menu = "Wrap in Menu"

        var id: String { rawValue }
        var symbol: String {
            switch self {
            case .conditional: return "arrow.triangle.branch"
            case .repeatCount: return "repeat"
            case .menu: return "list.bullet"
            }
        }
    }

    @MainActor
    func apply(actionIndex: Int, transaction: CherriPreviewEditTransaction,
               isCurrent: () -> Bool,
               publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        switch self {
        case .conditional(let value):
            return try await NativeStructureWrapping.apply(
                .conditional(value), actionIndex: actionIndex, transaction: transaction,
                operations: .live, isCurrent: isCurrent, publish: publish)
        case .repeatCount(let value):
            return try await NativeStructureWrapping.apply(
                .repeatCount(value), actionIndex: actionIndex, transaction: transaction,
                operations: .live, isCurrent: isCurrent, publish: publish)
        case .menu(let configuration):
            return try await NativeMenuWrapping.apply(
                configuration, actionIndex: actionIndex, transaction: transaction,
                operations: .live, isCurrent: isCurrent, publish: publish)
        }
    }
}
