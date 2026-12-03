import SwiftUI
import UniformTypeIdentifiers
import CoreTransferable

/// Only a drag from the current compilation can mutate the source.
struct NativeStructureDragPayload: Codable, Transferable, Sendable {
    let compilationID: UUID
    let index: Int
    static let contentType = UTType(exportedAs: "org.cherrilang.native-structure-action", conformingTo: .json)
    static var transferRepresentation: some TransferRepresentation {
        CodableRepresentation(contentType: contentType)
    }
}

struct NativeStructureDropTarget: ViewModifier {
    let compilationID: UUID
    let index: Int
    let enabled: Bool
    let receive: (NativeStructureOperation) -> Bool
    @State private var targeted = false

    @ViewBuilder
    func body(content: Content) -> some View {
        if enabled {
            content
                .overlay {
                    RoundedRectangle(cornerRadius: 15)
                        .strokeBorder(targeted ? Color.accentColor : .clear, lineWidth: 2)
                        .allowsHitTesting(false)
                }
                .dropDestination(for: NativeStructureDragPayload.self) { items, _ in
                    guard items.count == 1, let item = items.first,
                          item.compilationID == compilationID, item.index != index else { return false }
                    return receive(.move(item.index, relativeTo: index, after: item.index < index))
                } isTargeted: { targeted = $0 }
        } else {
            content
        }
    }
}
