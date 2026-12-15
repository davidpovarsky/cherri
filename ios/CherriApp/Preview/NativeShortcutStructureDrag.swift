import SwiftUI
import UniformTypeIdentifiers
import CoreTransferable

/// The payload authorizes only a source-mapped action from this compilation.
struct NativeStructureDragPayload: Codable, Transferable, Sendable, Equatable {
    let compilationID: UUID
    let index: Int
    var indices: [Int]? = nil
    var actionIndices: [Int] { indices ?? [index] }
    static let contentType = UTType(exportedAs: "org.cherrilang.native-structure-action", conformingTo: .json)
    static var transferRepresentation: some TransferRepresentation {
        CodableRepresentation(contentType: contentType)
    }
}

/// Shared by the native header, insertion targets and viewport. This is transient
/// gesture state, not a second workflow/document model.
@MainActor
final class NativeStructureDragSession: ObservableObject {
    @Published private(set) var payload: NativeStructureDragPayload?
    @Published private(set) var catalogPayload: NativeCatalogDragPayload?
    var hasPayload: Bool { payload != nil || catalogPayload != nil }
    @Published private(set) var hover: NativeStructureDropMarker?
    private var hoverFromViewport = false
    @Published private(set) var scrollDirection = 0
    private(set) var sessionID: UUID?
    private var dropPending = false
    var frames: [Int: CGRect] = [:]
    var viewportHeight: CGFloat = 0

    func begin(_ value: NativeStructureDragPayload) -> NSItemProvider {
        let provider = beginProvider(data: try? JSONEncoder().encode(value),
                                     contentType: NativeStructureDragPayload.contentType)
        payload = value
        catalogPayload = nil
        return provider
    }

    func begin(_ value: NativeCatalogDragPayload) -> NSItemProvider {
        let provider = beginProvider(data: try? JSONEncoder().encode(value),
                                     contentType: NativeCatalogDragPayload.contentType)
        payload = nil
        catalogPayload = value
        return provider
    }

    private func beginProvider(data: Data?, contentType: UTType) -> NSItemProvider {
        let id = UUID()
        sessionID = id
        dropPending = false
        hover = nil
        hoverFromViewport = false
        scrollDirection = 0
        let provider = NativeStructureItemProvider()
        provider.registerDataRepresentation(forTypeIdentifier: contentType.identifier, visibility: .ownProcess) { completion in
            completion(data, nil)
            return nil
        }
        provider.onRelease = { [weak self] in
            DispatchQueue.main.async { self?.finish(id: id) }
        }
        return provider
    }

    func finish(id: UUID? = nil) {
        guard id == nil || (id == sessionID && !dropPending) else { return }
        sessionID = nil
        dropPending = false
        payload = nil
        catalogPayload = nil
        hover = nil
        hoverFromViewport = false
        scrollDirection = 0
    }

    func finishDrop(id: UUID) {
        guard id == sessionID else { return }
        finish()
    }

    func setHover(index: Int, after: Bool, location: CGPoint, fromViewport: Bool = false) {
        hover = .init(index: index, after: after)
        hoverFromViewport = fromViewport
        if let frame = frames[index] { updateViewportLocation(frame.minY + location.y) }
    }

    func clearHover(index: Int) {
        if hover?.index == index { hover = nil; hoverFromViewport = false }
    }

    func clearViewportHover() {
        guard hoverFromViewport else { return }
        hover = nil
        hoverFromViewport = false
    }

    func updateViewportLocation(_ y: CGFloat) {
        guard hasPayload, viewportHeight > 0 else {
            scrollDirection = 0
            return
        }
        let edge = min(72, viewportHeight / 4)
        let next = y < edge ? -1 : (y > viewportHeight - edge ? 1 : 0)
        if next != scrollDirection { scrollDirection = next }
    }

    func leaveViewport() { scrollDirection = 0; hover = nil; hoverFromViewport = false }

    func nextScrollTarget(actionCount: Int) -> Int? {
        NativeStructureDropGeometry.nextScrollTarget(direction: scrollDirection, actionCount: actionCount,
                                                      frames: frames, viewportHeight: viewportHeight)
    }

    func beginDrop(_ value: NativeStructureDragPayload, compilationID: UUID) -> Bool {
        guard accepts(value, compilationID: compilationID) else { return false }
        dropPending = true
        return true
    }

    func beginDrop(_ value: NativeCatalogDragPayload, compilationID: UUID) -> Bool {
        guard accepts(value, compilationID: compilationID) else { return false }
        dropPending = true
        return true
    }

    func accepts(_ value: NativeCatalogDragPayload, compilationID: UUID) -> Bool {
        value.compilationID == compilationID && catalogPayload == value
    }

    func accepts(_ value: NativeStructureDragPayload, compilationID: UUID) -> Bool {
        value.compilationID == compilationID && payload == value
    }
}

/// NSItemProvider is retained by the system throughout a drag, including a
/// cancelled drag outside all targets. Its release closes only its own session.
private final class NativeStructureItemProvider: NSItemProvider {
    var onRelease: (() -> Void)?
    deinit { onRelease?() }
}

struct NativeStructureRowFrames: PreferenceKey {
    static var defaultValue: [Int: CGRect] = [:]
    static func reduce(value: inout [Int: CGRect], nextValue: () -> [Int: CGRect]) {
        value.merge(nextValue(), uniquingKeysWith: { _, latest in latest })
    }
}

struct NativeStructureDragSource: ViewModifier {
    let payload: NativeStructureDragPayload
    let enabled: Bool
    @ObservedObject var session: NativeStructureDragSession

    @ViewBuilder
    func body(content: Content) -> some View {
        if enabled {
            content
                .frame(minHeight: 44)
                .contentShape(Rectangle())
                .onDrag { session.begin(payload) } preview: {
                    VStack(alignment: .leading, spacing: 6) {
                        content
                        if payload.actionIndices.count > 1 {
                            Text(NativeInteractionText.selected(payload.actionIndices.count)).font(.caption)
                        }
                    }
                    .padding(10).background(.regularMaterial, in: RoundedRectangle(cornerRadius: 16))
                }
                .accessibilityElement(children: .contain)
                .accessibilityHint(NativePreviewControlText.text("Drag to another action, or use Action options to move it."))
                .accessibilityIdentifier("nativeActionDrag_\(payload.index)")
        } else {
            content
        }
    }
}

struct NativeStructureDropTarget: ViewModifier {
    let compilationID: UUID
    let index: Int
    let before: NativeStructureInsertionBoundary?
    let after: NativeStructureInsertionBoundary?
    @ObservedObject var session: NativeStructureDragSession
    let receive: (NativeStructureOperation) -> Bool
    var receiveCatalog: (NativeCatalogDragPayload, NativeStructureInsertionBoundary) -> Bool = { _, _ in false }

    func body(content: Content) -> some View {
        content
            .background {
                GeometryReader { geometry in
                    Color.clear.preference(key: NativeStructureRowFrames.self,
                        value: [index: geometry.frame(in: .named("nativeShortcutViewport"))])
                }
                .accessibilityHidden(true)
            }
            .overlay(alignment: session.hover?.after == true ? .bottom : .top) {
                if session.hover?.index == index {
                    Capsule()
                        .fill(Color.accentColor)
                        .frame(height: 4)
                        .padding(.horizontal, 3)
                        .offset(y: session.hover?.after == true ? 5 : -5)
                        .allowsHitTesting(false)
                        .accessibilityHidden(true)
                }
            }
            .opacity(session.payload?.actionIndices.contains(index) == true ? 0.55 : 1)
            .animation(.easeInOut(duration: 0.15), value: session.hover)
            .onDrop(of: [NativeStructureDragPayload.contentType, NativeCatalogDragPayload.contentType], delegate:
                NativeStructureActionDropDelegate(compilationID: compilationID, index: index,
                    before: before, after: after, session: session, receive: receive, receiveCatalog: receiveCatalog))
    }
}

@MainActor
struct NativeStructureActionDropDelegate: DropDelegate {
    let compilationID: UUID
    let index: Int
    let before: NativeStructureInsertionBoundary?
    let after: NativeStructureInsertionBoundary?
    let session: NativeStructureDragSession
    let receive: (NativeStructureOperation) -> Bool
    let receiveCatalog: (NativeCatalogDragPayload, NativeStructureInsertionBoundary) -> Bool

    private var receiver: NativeStructureDropReceiver {
        .init(compilationID: compilationID, session: session,
              receive: receive, receiveCatalog: receiveCatalog)
    }

    func validateDrop(info: DropInfo) -> Bool {
        (before != nil || after != nil) && receiver.validateDrop(info: info)
    }

    func dropEntered(info: DropInfo) {
        updateHover(at: info.location, acceptsDrop: validateDrop(info: info))
    }
    func dropExited(info: DropInfo) { session.clearHover(index: index) }

    func dropUpdated(info: DropInfo) -> DropProposal? {
        guard updateHover(at: info.location, acceptsDrop: validateDrop(info: info)) else {
            return DropProposal(operation: .cancel)
        }
        return DropProposal(operation: session.catalogPayload == nil ? .move : .copy)
    }

    func performDrop(info: DropInfo) -> Bool {
        guard let boundary = boundary(at: info.location) else { return false }
        return receiver.performDrop(info: info, boundary: boundary)
    }

    private func isAfter(_ location: CGPoint) -> Bool {
        NativeStructureDropGeometry.isAfterCardMidpoint(location.y, height: session.frames[index]?.height ?? 44)
    }

    private func boundary(at location: CGPoint) -> NativeStructureInsertionBoundary? {
        isAfter(location) ? after : before
    }

    @discardableResult
    func updateHover(at location: CGPoint, acceptsDrop: Bool) -> Bool {
        // A source-proved group can allow only one half of its marker card.
        // Crossing its midpoint does not produce dropExited.
        guard acceptsDrop, boundary(at: location) != nil else {
            session.clearHover(index: index)
            return false
        }
        session.setHover(index: index, after: isAfter(location), location: location)
        return true
    }
}

/// Card and measured-gap targets share the exact provider/session checks and
/// existing source publication closures. Geometry never authorizes an edit.
@MainActor
private struct NativeStructureDropReceiver {
    let compilationID: UUID
    let session: NativeStructureDragSession
    let receive: (NativeStructureOperation) -> Bool
    let receiveCatalog: (NativeCatalogDragPayload, NativeStructureInsertionBoundary) -> Bool

    func validateDrop(info: DropInfo) -> Bool {
        if let payload = session.payload {
            return payload.compilationID == compilationID
                && info.hasItemsConforming(to: [NativeStructureDragPayload.contentType])
        }
        if let payload = session.catalogPayload {
            return payload.compilationID == compilationID
                && info.hasItemsConforming(to: [NativeCatalogDragPayload.contentType])
        }
        return false
    }

    func performDrop(info: DropInfo, boundary: NativeStructureInsertionBoundary) -> Bool {
        guard validateDrop(info: info) else { return false }
        if let expected = session.catalogPayload {
            return performCatalogDrop(info: info, expected: expected, boundary: boundary)
        }
        guard let expected = session.payload else { return false }
        let providers = info.itemProviders(for: [NativeStructureDragPayload.contentType])
        guard providers.count == 1, let provider = providers.first,
              session.beginDrop(expected, compilationID: compilationID), let dropID = session.sessionID else { return false }
        provider.loadDataRepresentation(forTypeIdentifier: NativeStructureDragPayload.contentType.identifier) { data, _ in
            DispatchQueue.main.async {
                defer { session.finishDrop(id: dropID) }
                guard session.sessionID == dropID,
                      let data, let payload = try? JSONDecoder().decode(NativeStructureDragPayload.self, from: data),
                      payload == expected, session.accepts(payload, compilationID: compilationID) else { return }
                _ = receive(payload.actionIndices.count == 1
                    ? .moveTo(payload.index, boundary: boundary)
                    : .moveSelection(payload.actionIndices, boundary: boundary))
            }
        }
        return true
    }

    private func performCatalogDrop(info: DropInfo, expected: NativeCatalogDragPayload,
                                    boundary: NativeStructureInsertionBoundary) -> Bool {
        let providers = info.itemProviders(for: [NativeCatalogDragPayload.contentType])
        guard providers.count == 1, let provider = providers.first,
              session.beginDrop(expected, compilationID: compilationID), let dropID = session.sessionID else { return false }
        provider.loadDataRepresentation(forTypeIdentifier: NativeCatalogDragPayload.contentType.identifier) { data, _ in
            DispatchQueue.main.async {
                defer { session.finishDrop(id: dropID) }
                guard session.sessionID == dropID,
                      let data, let payload = try? JSONDecoder().decode(NativeCatalogDragPayload.self, from: data),
                      payload == expected, session.accepts(payload, compilationID: compilationID) else { return }
                _ = receiveCatalog(payload, boundary)
            }
        }
        return true
    }
}

@MainActor
struct NativeStructureViewportDropDelegate: DropDelegate {
    let compilationID: UUID
    let session: NativeStructureDragSession
    let boundary: (Int, Bool) -> NativeStructureInsertionBoundary?
    let receive: (NativeStructureOperation) -> Bool
    let receiveCatalog: (NativeCatalogDragPayload, NativeStructureInsertionBoundary) -> Bool

    private var receiver: NativeStructureDropReceiver {
        .init(compilationID: compilationID, session: session,
              receive: receive, receiveCatalog: receiveCatalog)
    }

    func validateDrop(info: DropInfo) -> Bool { receiver.validateDrop(info: info) }
    func dropEntered(info: DropInfo) {
        updateHover(at: info.location, acceptsDrop: validateDrop(info: info))
    }
    func dropUpdated(info: DropInfo) -> DropProposal? {
        updateHover(at: info.location, acceptsDrop: validateDrop(info: info))
        guard validateDrop(info: info) else { return DropProposal(operation: .cancel) }
        // Card delegates still own interior hover. Resolve the measured card
        // half only when the viewport itself receives a move release.
        return DropProposal(operation: session.catalogPayload == nil ? .move : .copy)
    }
    func dropExited(info: DropInfo) { session.leaveViewport() }
    func performDrop(info: DropInfo) -> Bool {
        let target = target(at: info.location, includeMoveCard: session.payload != nil)
        session.leaveViewport()
        guard let target else { return false }
        return receiver.performDrop(info: info, boundary: target.boundary)
    }

    private func target(at location: CGPoint, includeMoveCard: Bool = false)
        -> (marker: NativeStructureDropMarker, boundary: NativeStructureInsertionBoundary)? {
        let markers = includeMoveCard
            ? NativeStructureDropGeometry.moveReleaseMarkers(at: location, frames: session.frames,
                                                             viewportHeight: session.viewportHeight)
            : NativeStructureDropGeometry.gapMarkers(at: location, frames: session.frames,
                                                     viewportHeight: session.viewportHeight)
        for marker in markers {
            if let resolved = boundary(marker.index, marker.after) { return (marker, resolved) }
        }
        return nil
    }

    func updateHover(at location: CGPoint, acceptsDrop: Bool) {
        session.updateViewportLocation(location.y)
        guard acceptsDrop, let target = target(at: location),
              let frame = session.frames[target.marker.index] else {
            // Parent updates also occur over child cards. Retire only a marker
            // created by the viewport, leaving the card delegate's marker intact.
            session.clearViewportHover()
            return
        }
        session.setHover(index: target.marker.index, after: target.marker.after,
                         location: CGPoint(x: location.x - frame.minX, y: location.y - frame.minY),
                         fromViewport: true)
    }
}
