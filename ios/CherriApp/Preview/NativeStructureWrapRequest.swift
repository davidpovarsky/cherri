import Foundation

/// The visible editor delegates to the same source-bound operations qualified
/// by the original Swift/C bridge suites.
enum NativeStructureWrapRequest: Equatable, Sendable {
    case conditional(Bool)
    case repeatCount(Int)
    case repeatEach([String])
    case menu(NativeMenuWrapping.Configuration)

    enum Kind: String, CaseIterable, Identifiable {
        case conditional = "Wrap in If"
        case repeatCount = "Wrap in Repeat"
        case repeatEach = "Wrap in Repeat Each"
        case menu = "Wrap in Menu"

        var id: String { rawValue }
        var symbol: String {
            switch self {
            case .conditional: return "arrow.triangle.branch"
            case .repeatCount: return "repeat"
            case .repeatEach: return "repeat.circle"
            case .menu: return "list.bullet"
            }
        }
    }

    @MainActor
    func apply(actionIndex: Int, actionIndices: [Int]? = nil, transaction: CherriPreviewEditTransaction,
               isCurrent: () -> Bool,
               prepared: ((NativeShortcutStructureEditor.Plan) -> Void)? = nil,
               publish: (String, CompiledShortcut) throws -> Void) async throws -> Bool {
        switch self {
        case .conditional(let value):
            return try await NativeStructureWrapping.apply(
                .conditional(value), actionIndex: actionIndex, actionIndices: actionIndices, transaction: transaction,
                operations: .live, isCurrent: isCurrent, prepared: prepared, publish: publish)
        case .repeatCount(let value):
            return try await NativeStructureWrapping.apply(
                .repeatCount(value), actionIndex: actionIndex, actionIndices: actionIndices, transaction: transaction,
                operations: .live, isCurrent: isCurrent, prepared: prepared, publish: publish)
        case .repeatEach(let items):
            return try await NativeRepeatEachWrapping.apply(
                items, actionIndex: actionIndex, actionIndices: actionIndices, transaction: transaction,
                operations: .live, isCurrent: isCurrent, prepared: prepared, publish: publish)
        case .menu(let configuration):
            return try await NativeMenuWrapping.apply(
                configuration, actionIndex: actionIndex, actionIndices: actionIndices, transaction: transaction,
                operations: .live, isCurrent: isCurrent, prepared: prepared, publish: publish)
        }
    }
}
