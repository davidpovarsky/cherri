import SwiftUI
import UniformTypeIdentifiers
import CoreTransferable

/// A drag carries a catalog identity, not executable source supplied by a provider.
/// The current document and its current catalog resolve the snippet at publication.
struct NativeCatalogDragPayload: Codable, Transferable, Equatable, Sendable {
    let compilationID: UUID
    let actionID: String
    static let contentType = UTType(exportedAs: "org.cherrilang.native-catalog-action", conformingTo: .json)
    static var transferRepresentation: some TransferRepresentation {
        CodableRepresentation(contentType: contentType)
    }
}

struct NativeCatalogRowDragSource: ViewModifier {
    let provider: (() -> NSItemProvider)?
    @Environment(\.dismissSearch) private var dismissSearch

    @ViewBuilder
    func body(content: Content) -> some View {
        if let provider {
            content
                .contentShape(Rectangle())
                .onDrag {
                    let item = provider()
                    if item.hasItemConformingToTypeIdentifier(NativeCatalogDragPayload.contentType.identifier) {
                        dismissSearch()
                    }
                    return item
                }
        } else {
            content
        }
    }
}
