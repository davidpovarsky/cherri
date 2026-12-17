import SwiftUI
import SwiftShortcuts
import Foundation
import UIKit

/// The retained SwiftUI pane can be hidden while its UIKit text inputs remain
/// exposed. Hide their own scroll container without replacing the live fields.
private struct PreviewScrollAccessibility: UIViewRepresentable {
    let isPresented: Bool

    final class Anchor: UIView {
        private weak var hiddenByPreview: UIScrollView?
        var isPresented = true

        override func didMoveToWindow() {
            super.didMoveToWindow()
            synchronize()
        }

        func synchronize() {
            guard window != nil, !isPresented else {
                restore()
                return
            }
            var ancestor = superview
            while let view = ancestor, !(view is UIScrollView) {
                ancestor = view.superview
            }
            let scroll = ancestor as? UIScrollView
            if scroll !== hiddenByPreview { restore() }
            guard let scroll, !scroll.accessibilityElementsHidden else { return }
            scroll.accessibilityElementsHidden = true
            hiddenByPreview = scroll
        }

        func restore() {
            hiddenByPreview?.accessibilityElementsHidden = false
            hiddenByPreview = nil
        }
    }

    func makeUIView(context: Context) -> Anchor {
        let anchor = Anchor()
        anchor.isUserInteractionEnabled = false
        anchor.isPresented = isPresented
        return anchor
    }

    func updateUIView(_ view: Anchor, context: Context) {
        view.isPresented = isPresented
        view.synchronize()
    }

    static func dismantleUIView(_ view: Anchor, coordinator: ()) {
        view.restore()
    }
}

/// Every original wire action, including generated Nothing and group markers,
/// remains visible. Native fields submit only the existing checked edit events.
struct NativeShortcutPreview: View {
    let compiled: CompiledShortcut
    let catalog: [CherriActionInfo]
    let actionMetadataJSON: String?
    let isPresented: Bool
    let onEdit: (ShortcutPreviewEdit) -> Void
    @Binding var selectedActionIDs: Set<String>
    var canEdit = true
    var isCurrentSource = true
    var actionIdentities: [Int: UUID] = [:]
    var scalarValues: [CherriLiveSourceEdits.Key: ShortcutPreviewValue] = [:]
    var onStructureEdit: (NativeStructureOperation) -> Void = { _ in }
    var onStructureWrap: (Int, NativeStructureWrapRequest) async throws -> Bool = { _, _ in false }
    var onStructureSelectionWrap: ([Int], NativeStructureWrapRequest) async throws -> Bool = { _, _ in false }

    var onCatalogInsert: (String, NativeStructureInsertionBoundary) throws -> Bool = { _, _ in false }
    var onSourceParameterEdit: (NativeSourceParameterEdit) throws -> Bool = { _ in false }

    private struct IdentifiedAction: Identifiable {
        let id: String
        let action: NativeShortcutAction
    }

    private func actionIdentity(_ index: Int) -> String {
        actionIdentities[index]?.uuidString ?? "index:\(index)"
    }

    private struct SourceSelection: Identifiable {
        let id = UUID()
        let compiled: CompiledShortcut
        let regions: [NativeSourceExpressionIndex.Region]
        var direct = false
    }
    private struct CatalogSelection: Identifiable {
        let id = UUID()
        let compilationID: UUID
    }
    @State private var catalogSelection: CatalogSelection?
    @State private var catalogDetent: PresentationDetent = .medium
    @State private var isSelectingActions = false
    @State private var sourceSelection: SourceSelection?
    @State private var wrapSelection: NativeStructureWrapSheet.Selection?

    @State private var pendingStructureEdit: NativeStructureOperation?
    @State private var pendingStructureCompilationID: UUID?
    @State private var showStructureConfirmation = false
    @State private var structureError: String?
    @StateObject private var dragSession = NativeStructureDragSession()
    @StateObject private var renderCache = NativeShortcutRenderCache()
    @State private var initialNavigation = NativePreviewInitialNavigation()
    @Environment(\.dynamicTypeSize) private var dynamicTypeSize

    private let presentation = NativeShortcutPresentation.bundled

    var body: some View {
        if let snapshot = renderCache.value(compiled: compiled, catalog: catalog,
                                            metadataJSON: actionMetadataJSON) {
            let actions = snapshot.actions
            let workflow = snapshot.workflow
            let planner = snapshot.planner
            let sourceRegions = snapshot.sourceRegions
            let mapped = snapshot.mapped
            let referenceContext = snapshot.referenceContext
            let selected = actions.filter { selectedActionIDs.contains(actionIdentity($0.id)) }.map(\.id)
            let viewportDrop = NativeStructureViewportDropDelegate(
                compilationID: compiled.id, session: dragSession,
                boundary: { index, after in
                    if index == actions.count, planner != nil { return .end }
                    return planner?.insertionBoundary(at: index, after: after)
                }, receive: { requestStructureEdit($0, planner: planner) },
                receiveCatalog: requestCatalogInsert)
            ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(spacing: NativeStructureDropGeometry.rowSpacing) {
                    selectionToolbar(planner: planner, selected: selected, sourceRegions: sourceRegions)
                    NativeWorkflowSettings(workflow: workflow, onEdit: onEdit)
                        .disabled(catalogSelection != nil)
                    ForEach(actions.map { IdentifiedAction(id: actionIdentity($0.id), action: $0) }) { item in
                        let action = item.action
                        card(action, planner: planner, selected: selected, mapped: mapped[action.id] ?? [],
                             actionMetadata: snapshot.metadata[action.identifier],
                             entries: snapshot.catalogByIdentifier[action.identifier] ?? [],
                             referenceContext: referenceContext, onJump: { index in
                                withAnimation { proxy.scrollTo(actionIdentity(index), anchor: .center) }
                             })
                            .id(item.id)
                            .modifier(NativeStructureDropTarget(
                                compilationID: compiled.id, index: action.id,
                                before: planner?.insertionBoundary(at: action.id, after: false),
                                after: planner?.insertionBoundary(at: action.id, after: true),
                                session: dragSession,
                                receiveCatalog: requestCatalogInsert
                            ))
                            .padding(.leading, CGFloat(min(action.depth, 5)) * 15)
                    }
                    if planner != nil {
                        Label(NativeInteractionText.text("Drop to add at the end"), systemImage: "plus.circle")
                            .font(.subheadline).foregroundStyle(.secondary)
                            .frame(maxWidth: .infinity, minHeight: 44)
                            .contentShape(Rectangle())
                            .modifier(NativeStructureDropTarget(
                                compilationID: compiled.id, index: actions.count, before: .end, after: .end,
                                session: dragSession, receiveCatalog: requestCatalogInsert))
                            .id("nativeCatalogEndDrop")
                            .accessibilityIdentifier("nativeCatalogEndDrop")
                    }
                }
                .padding(16)
                .background {
                    PreviewScrollAccessibility(isPresented: isPresented)
                        .allowsHitTesting(false)
                }
            }
            .modifier(NativeStructureViewportGestures(drop: viewportDrop, moveSource: { index in
                guard canEdit, isCurrentSource else { return nil }
                return movePayload(for: index, planner: planner, selected: selected)
            }))
            .coordinateSpace(name: "nativeShortcutViewport")
            .modifier(NativePreviewScrollInteractionObserver { initialNavigation.userDidScroll() })
            .onPreferenceChange(NativeStructureHeaderFrames.self) { dragSession.headerFrames = $0 }
            .onPreferenceChange(NativeStructureRowFrames.self) {
                dragSession.frames = $0
                viewportDrop.refreshMoveHover()
            }
            .onGeometryChange(for: CGSize.self) { geometry in
                geometry.size
            } action: { size in
                dragSession.viewportWidth = size.width
                dragSession.viewportHeight = size.height
            }
            .task(id: dragSession.scrollDirection) {
                while !Task.isCancelled, dragSession.hasPayload, dragSession.scrollDirection != 0 {
                    let scrollableCount = actions.count + (planner == nil ? 0 : 1)
                    guard let target = dragSession.nextScrollTarget(actionCount: scrollableCount) else { break }
                    let anchor: UnitPoint = dragSession.scrollDirection < 0 ? .top : .bottom
                    let targetID = target == actions.count ? "nativeCatalogEndDrop" : actionIdentity(target)
                    withAnimation(.linear(duration: 0.12)) { proxy.scrollTo(targetID, anchor: anchor) }
                    try? await Task.sleep(for: .milliseconds(140))
                }
            }
            .onAppear { revealInitialAction(snapshot, proxy: proxy) }
            .onChange(of: canEdit && isCurrentSource && catalogSelection == nil) { _, enabled in
                if !enabled, dragSession.movePosition != nil { dragSession.finish() }
            }
            .onChange(of: isCurrentSource) { _, _ in revealInitialAction(snapshot, proxy: proxy) }
            .onChange(of: dragSession.viewportHeight) { _, _ in revealInitialAction(snapshot, proxy: proxy) }
            .onChange(of: compiled.id) { _, _ in
                dragSession.finish()
                // Historical selection is owned by the exact source Undo entry.
                // The current view never accumulates deleted-ID tombstones.
                selectedActionIDs.formIntersection(actionIdentities.values.map(\.uuidString))
                revealInitialAction(snapshot, proxy: proxy)
            }
            .onChange(of: isPresented) { _, visible in
                if visible { revealInitialAction(snapshot, proxy: proxy) }
                else { dragSession.finish() }
            }
            .onDisappear { dragSession.finish() }
            .background(.quaternary.opacity(0.15))
            .accessibilityIdentifier("nativeShortcutPreview")
            }
            // Derived preview rows may be stale while an expression sheet
            // continues authorized edits against its immutable source anchor.
            .allowsHitTesting(canEdit)
            .sheet(item: $catalogSelection) { item in
                catalogSheet(item)
            }
            .sheet(item: $sourceSelection) { item in
                NativeSourceParameterBrowser(compiled: item.compiled, regions: item.regions,
                                             onSave: onSourceParameterEdit, direct: item.direct)
            }
            .sheet(item: $wrapSelection, onDismiss: {
                NativeStructureWrapTrace.record("presentation-dismissed", selection: wrapSelection)
            }) { item in
                NativeStructureWrapSheet(selection: item) { request in
                    guard item.compilationID == compiled.id else { throw NativeStructureError.stale }
                    if let indices = item.actionIndices {
                        return try await onStructureSelectionWrap(indices, request)
                    }
                    return try await onStructureWrap(item.actionIndex, request)
                }
                .onAppear { NativeStructureWrapTrace.record("sheet-appeared", selection: item) }
                .onDisappear { NativeStructureWrapTrace.record("sheet-disappeared", selection: item) }
            }
            .onChange(of: wrapSelection?.id) { _, _ in
                NativeStructureWrapTrace.record("selection-changed", selection: wrapSelection)
            }
            .alert(NativePreviewControlText.text("Confirm shortcut edit"), isPresented: $showStructureConfirmation) {
                Button(NativePreviewControlText.text("Cancel"), role: .cancel) {
                    pendingStructureEdit = nil
                    pendingStructureCompilationID = nil
                }
                Button(NativePreviewControlText.text("Apply"), role: .destructive) {
                    if pendingStructureCompilationID == compiled.id, let operation = pendingStructureEdit {
                        onStructureEdit(operation)
                    } else {
                        structureError = NativeStructureError.stale.localizedDescription
                    }
                    pendingStructureEdit = nil
                    pendingStructureCompilationID = nil
                }
            } message: {
                Text(NativeInteractionText.text("Remove the selected authored actions from the source?"))
            }
            .alert(NativePreviewControlText.text("Cannot edit shortcut"), isPresented: Binding(
                get: { structureError != nil },
                set: { if !$0 { structureError = nil } }
            )) {
                Button(NativePreviewControlText.text("OK"), role: .cancel) { structureError = nil }
            } message: {
                Text(structureError ?? "")
            }
        } else {
            ContentUnavailableView(NativePreviewControlText.text("Preview Unavailable"), systemImage: "exclamationmark.triangle")
        }
    }

    @MainActor
    private func revealInitialAction(_ snapshot: NativeShortcutRenderSnapshot, proxy: ScrollViewProxy) {
        guard let target = initialNavigation.takeTarget(
            isPresented: isPresented, isCurrentSource: isCurrentSource,
            viewportHeight: dragSession.viewportHeight,
            initialActionIndex: NativePreviewScrollInteractionObserver.isSupported
                ? snapshot.initialNavigationActionIndex : nil,
            hasSelection: !selectedActionIDs.isEmpty, isDragging: dragSession.hasPayload
        ) else { return }
        proxy.scrollTo(actionIdentity(target), anchor: .top)
    }

    private func catalogSheet(_ item: CatalogSelection) -> some View {
        ActionPaletteView(actions: catalog, onDragAction: { action in
            // A stale lifted row must neither start a drag nor change browsing
            // geometry. The host repeats current document/catalog guards at drop.
            guard item.compilationID == compiled.id,
                  catalog.filter({ $0.id == action.id }).count == 1 else { return NSItemProvider() }
            let provider = dragSession.begin(NativeCatalogDragPayload(compilationID: item.compilationID,
                                                                       actionID: action.id))
            catalogDetent = .height(160)
            return provider
        }, onSelect: { action in
            _ = requestCatalogInsert(.init(compilationID: item.compilationID, actionID: action.id), .end)
        })
        .presentationDetents(catalogPresentationDetents, selection: $catalogDetent)
        .presentationBackgroundInteraction(.enabled(upThrough: .medium))
        .presentationDragIndicator(.visible)
        .onChange(of: dragSession.catalogPayload) { _, payload in
            if payload == nil { catalogDetent = .medium }
        }
    }

    private var catalogPresentationDetents: Set<PresentationDetent> {
        // Keep the selected compact detent admitted for the one render in which
        // cancellation clears its payload; onChange then restores normal browse.
        if dragSession.catalogPayload != nil || catalogDetent == .height(160) {
            return [.height(160), .medium, .large]
        }
        return [.medium, .large]
    }

    @discardableResult
    private func requestCatalogInsert(_ payload: NativeCatalogDragPayload,
                                      _ boundary: NativeStructureInsertionBoundary) -> Bool {
        do {
            guard payload.compilationID == compiled.id else { throw NativeStructureError.stale }
            let published = try onCatalogInsert(payload.actionID, boundary)
            if published { catalogSelection = nil }
            return published
        } catch {
            // Dismiss the catalog before showing the host's edit diagnostic.
            catalogSelection = nil
            structureError = error.localizedDescription
            return false
        }
    }

    @discardableResult
    private func requestStructureEdit(_ operation: NativeStructureOperation, planner: NativeShortcutStructureEditor?) -> Bool {
        do {
            guard let planner else { throw NativeStructureError.unsupported }
            _ = try planner.plan(operation)
            if operation.isRemoval {
                pendingStructureEdit = operation
                pendingStructureCompilationID = compiled.id
                showStructureConfirmation = true
            } else {
                onStructureEdit(operation)
            }
            return true
        } catch {
            structureError = error.localizedDescription
            return false
        }
    }

    private func card(_ action: NativeShortcutAction, planner: NativeShortcutStructureEditor?, selected: [Int],
                      mapped: [NativeSourceExpressionIndex.Region],
                      actionMetadata: NativePreviewActionMetadata?, entries: [CherriActionInfo],
                      referenceContext: NativeRichValue.Context, onJump: @escaping (Int) -> Void) -> some View {
        let model = WorkflowAction(identifier: action.identifier,
                                   controlFlowMode: action.controlMode.flatMap(WorkflowAction.ControlFlowMode.init(rawValue:)))
        let definition = presentation?.descriptor(for: action.identifier)
        let title = groupTitle(definition, mode: action.controlMode)
            ?? definition?.title
            ?? actionMetadata?.title
            ?? entries.compactMap(\.title).first
            ?? model.displayName
        let hidden = Set(presentation?.structuralParameterKeys ?? ["UUID", "GroupingIdentifier", "WFControlFlowMode", "CustomOutputName"])
        let keys = action.parameters.keys.filter { !hidden.contains($0) }.sorted()
        return ActionBlockView(
            action: model,
            title: title,
            headerMinimumHeight: 44,
            icon: AnyView(NativeActionIcon(identifier: action.identifier, size: 28)),
            accessory: AnyView(actionControls(action, planner: planner, selected: selected, mapped: mapped)
                .disabled(catalogSelection != nil)),
            content: keys.isEmpty && mapped.isEmpty ? nil : AnyView(
                actionParameters(action, keys: keys, definition: definition,
                                 actionMetadata: actionMetadata, entries: entries,
                                 mapped: mapped, referenceContext: referenceContext, onJump: onJump)
                    .disabled(catalogSelection != nil)
            ),
            transformHeader: { header in
                if let payload = movePayload(for: action.id, planner: planner, selected: selected) {
                    AnyView(header.modifier(NativeStructureDragSource(payload: payload, session: dragSession)))
                } else {
                    header
                }
            }
        )
        .frame(maxWidth: .infinity, alignment: .leading)
        .overlay {
            if selectedActionIDs.contains(actionIdentity(action.id)) {
                RoundedRectangle(cornerRadius: 16).stroke(Color.accentColor, lineWidth: 2)
                    .allowsHitTesting(false).accessibilityHidden(true)
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityAddTraits(selectedActionIDs.contains(actionIdentity(action.id)) ? .isSelected : [])
        .accessibilityIdentifier("nativeAction_\(action.id)")
    }

    private func movePayload(for index: Int, planner: NativeShortcutStructureEditor?,
                             selected: [Int]) -> NativeStructureDragPayload? {
        let indices = selected.contains(index) ? selected : [index]
        guard catalogSelection == nil, planner?.canEditSelection(indices) == true else { return nil }
        return .init(compilationID: compiled.id, index: index, indices: indices.count > 1 ? indices : nil)
    }

    private func actionControls(_ action: NativeShortcutAction,
                                planner: NativeShortcutStructureEditor?, selected: [Int],
                                mapped: [NativeSourceExpressionIndex.Region]) -> some View {
        HStack(spacing: 0) {
            if isSelectingActions, planner?.canEdit(action.id) == true {
                selectionButton(index: action.id)
            }
            if !mapped.isEmpty {
                Button {
                    sourceSelection = .init(compiled: compiled, regions: mapped, direct: true)
                } label: {
                    actionControlIcon("curlybraces")
                }
                .buttonStyle(.plain)
                .accessibilityLabel(NativePreviewControlText.text("Edit script parameters"))
                .accessibilityHint(NativePreviewControlText.text("Open the original source parameters for this action."))
                .accessibilityIdentifier("nativeSourceAction_\(action.id)")
            }
            if let planner, planner.canEdit(action.id) {
                Menu {
                    structureMenu(indices: selected.contains(action.id) ? selected : [action.id],
                                  planner: planner, actionIndex: action.id)
                    Button(NativeInteractionText.text("Select Actions"), systemImage: "checkmark.circle") {
                        isSelectingActions = true
                        selectedActionIDs.insert(actionIdentity(action.id))
                    }
                } label: {
                    actionControlIcon("ellipsis")
                }
                .buttonStyle(.plain)
                .accessibilityLabel(NativePreviewControlText.text("Action options"))
                .accessibilityHint(NativePreviewControlText.text("Move, duplicate, or delete this action when its source allows editing."))
                .accessibilityIdentifier("nativeActionOptions_\(action.id)")
            }
        }
    }

    private func actionControlIcon(_ symbol: String) -> some View {
        Image(systemName: symbol)
            .font(.subheadline.weight(.semibold))
            .frame(minWidth: 44, minHeight: 44)
            .contentShape(Rectangle())
    }

    private func selectionButton(index: Int) -> some View {
        let selected = selectedActionIDs.contains(actionIdentity(index))
        return Button {
            let id = actionIdentity(index)
            if !selectedActionIDs.insert(id).inserted { selectedActionIDs.remove(id) }
        } label: {
            actionControlIcon(selected ? "checkmark.circle.fill" : "circle")
                .foregroundStyle(.tint)
        }
        .buttonStyle(.plain)
        .accessibilityLabel(NativeInteractionText.text(selected ? "Deselect action" : "Select action"))
        .accessibilityValue(NativeInteractionText.text(selected ? "Selected" : "Not selected"))
        .accessibilityIdentifier("nativeActionSelect_\(index)")
    }

    private func selectionToolbar(planner: NativeShortcutStructureEditor?, selected: [Int],
                                  sourceRegions: [NativeSourceExpressionIndex.Region]) -> some View {
        let controlsLayout = dynamicTypeSize.isAccessibilitySize
            ? AnyLayout(VStackLayout(alignment: .leading, spacing: 0))
            : AnyLayout(HStackLayout(spacing: 12))
        return VStack(alignment: .leading, spacing: 6) {
            controlsLayout {
                Button {
                    catalogDetent = .medium
                    catalogSelection = .init(compilationID: compiled.id)
                } label: {
                    Label(NativeInteractionText.text("Add Action"), systemImage: "plus")
                        .frame(minHeight: 44)
                        .contentShape(Rectangle())
                }
                .disabled(planner == nil || catalog.isEmpty || catalogSelection != nil)
                .accessibilityIdentifier("nativeCatalogOpen")
                if !dynamicTypeSize.isAccessibilitySize { Spacer(minLength: 0) }
                if !sourceRegions.isEmpty {
                    Button {
                        sourceSelection = .init(compiled: compiled, regions: sourceRegions)
                    } label: {
                        Label(NativePreviewControlText.text("Script Parameters"), systemImage: "slider.horizontal.3")
                            .labelStyle(.iconOnly)
                            .frame(minWidth: 44, minHeight: 44)
                            .contentShape(Rectangle())
                    }
                    .accessibilityLabel(NativePreviewControlText.text("Script Parameters"))
                    .accessibilityHint(NativePreviewControlText.text("Open the parameters found in the original script."))
                    .accessibilityIdentifier("nativeSourceParameters")
                    .disabled(catalogSelection != nil)
                }
                Button {
                    isSelectingActions.toggle()
                    if !isSelectingActions { selectedActionIDs.removeAll() }
                } label: {
                    Text(NativeInteractionText.text(isSelectingActions ? "Done Selecting" : "Select Actions"))
                        .frame(minHeight: 44)
                        .contentShape(Rectangle())
                }
                .accessibilityIdentifier("nativeSelectionToggle")
                .disabled(catalogSelection != nil)
            }
            .font(.subheadline.weight(.semibold))
            .buttonStyle(.borderless)
            .padding(.horizontal, 6)
            .frame(maxWidth: .infinity, alignment: .leading)
            if isSelectingActions {
                HStack {
                    Text(NativeInteractionText.selected(selected.count)).font(.subheadline)
                        .accessibilityIdentifier("nativeSelectionCount")
                    Spacer()
                    if let planner {
                        Menu(NativeInteractionText.text("Selected Actions"), systemImage: "ellipsis.circle") {
                            if let first = selected.first {
                                structureMenu(indices: selected, planner: planner, actionIndex: first)
                            }
                            Button(NativeInteractionText.text("Clear Selection")) { selectedActionIDs.removeAll() }
                        }
                        .disabled(selected.isEmpty || catalogSelection != nil)
                        .accessibilityIdentifier("nativeSelectionOptions")
                    }
                }
                .frame(minHeight: 44)
                if !selected.isEmpty, planner?.canEditSelection(selected) != true {
                    Text(NativeInteractionText.text("Select adjacent actions in the same group. A selected group includes its actions."))
                        .font(.caption).foregroundStyle(.secondary)
                        .accessibilityIdentifier("nativeSelectionScopeHint")
                }
            }
        }
    }

    @ViewBuilder
    private func structureMenu(indices: [Int], planner: NativeShortcutStructureEditor, actionIndex: Int) -> some View {
        if planner.canEditSelection(indices) {
            if let previous = planner.neighbor(ofSelection: indices, after: false) {
                Button(NativePreviewControlText.text("Move Up"), systemImage: "arrow.up") {
                    requestStructureEdit(.moveSelection(indices, boundary: .before(previous)), planner: planner)
                }
            }
            if let next = planner.neighbor(ofSelection: indices, after: true) {
                Button(NativePreviewControlText.text("Move Down"), systemImage: "arrow.down") {
                    requestStructureEdit(.moveSelection(indices, boundary: .after(next)), planner: planner)
                }
            }
            if planner.canDuplicateSelection(indices) {
                Button(NativePreviewControlText.text("Duplicate"), systemImage: "plus.square.on.square") {
                    requestStructureEdit(.duplicateSelection(indices), planner: planner)
                }
            }
            if compiled.actualMode == "v2" {
                Section {
                    ForEach(NativeStructureWrapRequest.Kind.allCases) { kind in
                        Button(NativeStructureWrapText.text(kind.rawValue), systemImage: kind.symbol) {
                            let selection = NativeStructureWrapSheet.Selection(
                                compilationID: compiled.id, actionIndex: actionIndex, kind: kind,
                                actionIndices: indices.count > 1 ? indices : nil)
                            NativeStructureWrapTrace.record("menu-action", selection: selection)
                            wrapSelection = selection
                        }
                        .accessibilityIdentifier("nativeWrap_\(kind.id)_\(actionIndex)")
                    }
                }
            }
            Button(NativePreviewControlText.text("Delete"), systemImage: "trash", role: .destructive) {
                requestStructureEdit(.removeSelection(indices), planner: planner)
            }
        } else {
            Text(NativeInteractionText.text("Select adjacent actions in the same group. A selected group includes its actions."))
        }
    }

    private func actionParameters(_ action: NativeShortcutAction, keys: [String],
                                  definition: NativeShortcutPresentation.Descriptor?,
                                  actionMetadata: NativePreviewActionMetadata?, entries: [CherriActionInfo],
                                  mapped: [NativeSourceExpressionIndex.Region],
                                  referenceContext: NativeRichValue.Context,
                                  onJump: @escaping (Int) -> Void) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            if let binding = mapped.first, mapped.count == 1, binding.origin == .binding,
               let collection = NativeSourceCollection(String(decoding: Array(compiled.sourceRequest.source.utf8)[binding.range], as: UTF8.self)) {
                Button {
                    sourceSelection = .init(compiled: compiled, regions: [binding], direct: true)
                } label: {
                    VStack(alignment: .leading, spacing: 5) {
                        ForEach(collection.rows.prefix(5)) { row in
                            HStack(alignment: .top) {
                                if let key = row.key {
                                    Text(collection.index.text(key))
                                        .foregroundStyle(.secondary)
                                    Spacer(minLength: 8)
                                }
                                Text(collection.index.text(row.value))
                                    .font(.system(.subheadline, design: .monospaced))
                                    .foregroundStyle(.tint)
                                    .lineLimit(2)
                            }
                        }
                        if collection.rows.count > 5 {
                            Text(NativePreviewControlText.count("+%ld items", collection.rows.count - 5))
                                .font(.caption).foregroundStyle(.secondary)
                        }
                        if collection.rows.isEmpty {
                            Label(NativePreviewControlText.text("Add Item"), systemImage: "plus.circle")
                                .foregroundStyle(.tint)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(NativePreviewControlText.edit(label: binding.label))
                .accessibilityHint(NativePreviewControlText.text("Open this collection in the source parameter editor."))
                .accessibilityIdentifier("nativeSourceCollection_\(action.id)")
            }
            ForEach(keys.filter { key in
                !(key == "WFItems" && mapped.count == 1 && mapped.first?.origin == .binding)
            }, id: \.self) { key in
                let label = parameterTitle(key, descriptor: definition, metadata: actionMetadata, entries: entries)
                if let value = action.parameters[key] {
                    let isFolder = action.identifier == NativeShortcutFolder.action && key == NativeShortcutFolder.key
                    let scalar = isFolder ? NativeShortcutFolder(value).map { ShortcutPreviewValue.string($0.name) }
                                          : NativePreviewScalar.decode(value)
                    if let scalar {
                        NativeScalarField(label: label,
                                          identifier: "nativeParameter_\(action.id)_\(key)",
                                          value: scalarValues[.init(actionIndex: action.id, parameterKey: key)] ?? scalar,
                                          isPresented: isPresented,
                                          options: NativeParameterOptions.values(
                                            action: action, key: key,
                                            value: scalarValues[.init(actionIndex: action.id, parameterKey: key)] ?? scalar,
                                            entries: entries, mapped: mapped, sourceMap: compiled.previewSourceMap)) { edited in
                            onEdit(.actionParameter(actionIndex: action.id, key: key, value: edited))
                        }
                    } else if !isFolder, key != "WFItems", let rich = NativeRichValue.decode(value, context: referenceContext) {
                        VStack(alignment: .leading, spacing: 4) {
                            Text(label).foregroundStyle(.secondary)
                            NativeRichValueView(value: rich, onJump: onJump,
                                                onEdit: richEdit(action: action, key: key, mapped: mapped))
                        }
                        .accessibilityElement(children: .contain)
                        .accessibilityIdentifier("nativeStructuredParameter_\(action.id)_\(key)")
                    } else {
                        VStack(alignment: .leading, spacing: 4) {
                            Text(label).foregroundStyle(.secondary)
                            NativeReadOnlyValue(value: value)
                            if !isFolder {
                                Text(NativePreviewControlText.text("Edit this structured value in Code; its source is preserved."))
                                    .font(.caption2)
                                    .foregroundStyle(.secondary)
                            }
                        }
                        .accessibilityIdentifier("nativeStructuredParameter_\(action.id)_\(key)")
                    }
                }
            }
            .font(.subheadline)
        }
    }

    private func richEdit(action: NativeShortcutAction, key: String,
                          mapped: [NativeSourceExpressionIndex.Region]) -> (() -> Void)? {
        // mapped already passed the exact source/plist snapshot validation.
        // A token may be edited only through an exact compiler argument range.
        let parameters = compiled.previewSourceMap?.entries.filter {
            $0.actionIndex == action.id && $0.actionIdentifier == action.identifier
        }.flatMap(\.parameters).filter { $0.wireKey == key } ?? []
        guard parameters.count == 1, let parameter = parameters.first else { return nil }
        let matches = mapped.filter {
            $0.range.lowerBound == parameter.argumentStart && $0.range.upperBound == parameter.argumentEnd
        }
        guard matches.count == 1, let region = matches.first,
              case .argument = region.origin else { return nil }
        return {
            sourceSelection = .init(compiled: compiled, regions: [region], direct: true)
        }
    }

    private func groupTitle(_ descriptor: NativeShortcutPresentation.Descriptor?, mode: Int?) -> String? {
        guard let group = descriptor?.layout else { return nil }
        switch mode {
        case 0: return group.start
        case 1: return group.middle
        case 2: return group.end
        default: return nil
        }
    }

    private func parameterTitle(_ key: String, descriptor: NativeShortcutPresentation.Descriptor?,
                                metadata: NativePreviewActionMetadata?, entries: [CherriActionInfo]) -> String {
        if let label = descriptor?.parameters?[key] { return label }
        if let label = metadata?.params?[key] { return label }
        let labels = Set(entries.flatMap { $0.parameters ?? [] }.filter { $0.key == key }.map(\.name))
        return labels.count == 1 ? labels.first! : key
    }
}

/// These are the existing nine workflow edit events from the Web consumer.
/// The transaction preserves source when a metadata edit has no safe mapping.
private struct NativeWorkflowSettings: View {
    let workflow: [String: Any]
    let onEdit: (ShortcutPreviewEdit) -> Void

    private struct Option: Identifiable {
        let value: String
        let title: String
        let surface: Bool
        var id: String { (surface ? "surface:" : "type:") + value }
    }

    private let options = [
        Option(value: "ActionExtension", title: "Show in Share Sheet", surface: false),
        Option(value: "WFWorkflowTypeShowInSearch", title: "Show in Search", surface: false),
        Option(value: "MenuBar", title: "Pin in Menu Bar", surface: false),
        Option(value: "ReceivesOnScreenContent", title: "Receive On-Screen Content", surface: false),
        Option(value: "QuickActions", title: "Use as Quick Action", surface: false),
        Option(value: "Finder", title: "Finder", surface: true),
        Option(value: "Services", title: "Services", surface: true),
        Option(value: "WFWorkflowTypeReceivesInputFromSearch", title: "Receive Search Input", surface: false),
        Option(value: "Watch", title: "Show on Apple Watch", surface: false),
    ]

    var body: some View {
        DisclosureGroup {
            ForEach(options) { option in
                let values = workflow[option.surface ? "WFQuickActionSurfaces" : "WFWorkflowTypes"] as? [String] ?? []
                Toggle(NativePreviewControlText.text(option.title), isOn: Binding(get: { values.contains(option.value) }, set: { enabled in
                    guard enabled != values.contains(option.value) else { return }
                    onEdit(option.surface
                        ? .quickActionSurface(value: option.value, enabled: enabled)
                        : .workflowType(value: option.value, enabled: enabled))
                }))
                .accessibilityIdentifier("nativeWorkflow_\(option.id)")
            }
        } label: {
            Text(NativePreviewControlText.text("Workflow Settings"))
                .frame(minHeight: 44)
        }
        .font(.subheadline)
        .padding(.horizontal, 6)
        .accessibilityIdentifier("nativeWorkflowSettings")
    }
}

/// Structured values are rendered as native typed collections. No list,
/// dictionary, variable or structural rewrite is inferred from scalar APIs.
private struct NativeReadOnlyValue: View {
    let value: Any

    var body: some View {
        if let scalar = NativePreviewScalar.decode(value) {
            Text(NativePreviewScalar.text(scalar)).textSelection(.enabled)
        } else if let object = value as? [String: Any] {
            if let token = NativePreviewToken.name(object) {
                Label(token, systemImage: "curlybraces")
                    .font(.subheadline.monospaced())
                    .foregroundStyle(.tint)
                    .padding(.horizontal, 7)
                    .padding(.vertical, 3)
                    .background(Color.accentColor.opacity(0.12), in: Capsule())
            }
            DisclosureGroup(NativePreviewControlText.count("Dictionary · %ld entries", object.count)) {
                ForEach(object.keys.sorted(), id: \.self) { key in
                    VStack(alignment: .leading, spacing: 3) {
                        Text(key).font(.caption).foregroundStyle(.secondary)
                        if let child = object[key] { NativeReadOnlyValue(value: child) }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
        } else if let array = value as? [Any] {
            DisclosureGroup(NativePreviewControlText.count("List · %ld items", array.count)) {
                ForEach(array.indices, id: \.self) { index in
                    HStack(alignment: .top, spacing: 8) {
                        Text("\(index + 1)").font(.caption).foregroundStyle(.secondary)
                        NativeReadOnlyValue(value: array[index])
                    }
                }
            }
        } else if let data = value as? Data {
            Text(NativePreviewControlText.count("Data · %ld bytes", data.count)).foregroundStyle(.secondary)
        } else if let date = value as? Date {
            Text(date, format: .dateTime).textSelection(.enabled)
        } else {
            Text(String(describing: value)).textSelection(.enabled)
        }
    }
}

struct NativeActionIcon: View {
    let identifier: String
    var size: CGFloat = 34

    static func hasExportedIcon(_ icon: String) -> Bool { exportedIcons.contains(icon) }
    private static let exportedIcons: Set<String> = {
        guard let url = Bundle.main.url(forResource: "icons", withExtension: "json", subdirectory: "ShortcutPresentation"),
              let data = try? Data(contentsOf: url),
              let value = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
              let icons = value["generated"] as? [String] else { return [] }
        return Set(icons)
    }()

    var body: some View {
        let descriptor = NativeShortcutPresentation.bundled?.descriptor(for: identifier)
        let foreground = Self.color(descriptor?.color, fallback: .primary)
        let background = Self.color(descriptor?.background, fallback: .secondary)
        ZStack {
            RoundedRectangle(cornerRadius: 8).fill(background)
            if let icon = descriptor?.icon, Self.exportedIcons.contains(icon) {
                Image("cherri-icon-\(icon)")
                    .renderingMode(.template)
                    .resizable()
                    .scaledToFit()
                    .padding(size * 7 / 34)
                    .foregroundStyle(foreground)
            } else {
                Image(systemName: WorkflowAction(identifier: identifier).systemImage)
                    .font(.system(size: size / 2, weight: .semibold))
                    .foregroundStyle(foreground)
            }
        }
        .frame(width: size, height: size)
        .accessibilityHidden(true)
    }

    private static func color(_ source: String?, fallback: Color) -> Color {
        guard let value = NativePresentationRGBA.decode(source) else { return fallback }
        return Color(red: value.red, green: value.green, blue: value.blue, opacity: value.alpha)
    }
}
