import SwiftUI
import SwiftShortcuts
import Foundation

/// Every original wire action, including generated Nothing and group markers,
/// remains visible. Native fields submit only the existing checked edit events.
struct NativeShortcutPreview: View {
    let compiled: CompiledShortcut
    let catalog: [CherriActionInfo]
    let actionMetadataJSON: String?
    let isPresented: Bool
    let onEdit: (ShortcutPreviewEdit) -> Void
    var onStructureEdit: (NativeStructureOperation) -> Void = { _ in }
    var onStructureWrap: (Int, NativeStructureWrapRequest) async throws -> Bool = { _, _ in false }

    var onSourceParameterEdit: (NativeSourceParameterEdit) async throws -> Bool = { _ in false }

    private struct SourceSelection: Identifiable {
        let id = UUID()
        let compiled: CompiledShortcut
        let regions: [NativeSourceExpressionIndex.Region]
        var direct = false
    }
    @State private var sourceSelection: SourceSelection?
    @State private var wrapSelection: NativeStructureWrapSheet.Selection?

    @State private var pendingStructureEdit: NativeStructureOperation?
    @State private var pendingStructureCompilationID: UUID?
    @State private var showStructureConfirmation = false
    @State private var structureError: String?

    private let presentation = NativeShortcutPresentation.bundled

    private struct ActionMetadata: Decodable {
        let title: String?
        let params: [String: String]?
    }

    private var metadata: [String: ActionMetadata] {
        guard let data = actionMetadataJSON?.data(using: .utf8) else { return [:] }
        return (try? JSONDecoder().decode([String: ActionMetadata].self, from: data)) ?? [:]
    }

    var body: some View {
        if let actions = try? NativeShortcutAction.decode(compiled.plist),
           let root = try? PropertyListSerialization.propertyList(from: compiled.plist, options: [], format: nil),
           let workflow = root as? [String: Any] {
            let planner = try? NativeShortcutStructureEditor(compiled: compiled)
            let sourceRegions = NativeSourceParameterTransaction.regions(compiled: compiled, catalog: catalog)
            let mapped = NativeSourceParameterTransaction.mappedRegions(compiled: compiled, all: sourceRegions, actions: actions)
            let referenceContext = NativeRichValue.Context(actions: actions)
            ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(spacing: 10) {
                    NativeWorkflowSettings(workflow: workflow, onEdit: onEdit)
                    if !sourceRegions.isEmpty {
                        Button {
                            sourceSelection = .init(compiled: compiled, regions: sourceRegions)
                        } label: {
                            Label(NativePreviewControlText.text("Script Parameters"), systemImage: "slider.horizontal.3")
                                .frame(maxWidth: .infinity)
                        }
                        .modifier(CherriEditorControlStyle())
                        .accessibilityHint(NativePreviewControlText.text("Open the parameters found in the original script."))
                        .accessibilityIdentifier("nativeSourceParameters")
                    }
                    ForEach(actions) { action in
                        card(action, planner: planner, mapped: mapped[action.id] ?? [],
                             referenceContext: referenceContext, onJump: { index in
                                withAnimation { proxy.scrollTo(index, anchor: .center) }
                             })
                            .id(action.id)
                            .modifier(NativeStructureDropTarget(
                                compilationID: compiled.id, index: action.id,
                                enabled: planner?.canEdit(action.id) == true,
                                receive: { requestStructureEdit($0, planner: planner) }
                            ))
                            .padding(.leading, CGFloat(min(action.depth, 5)) * 15)
                    }
                }
                .padding(16)
            }
            .background(.quaternary.opacity(0.15))
            .accessibilityIdentifier("nativeShortcutPreview")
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
                Text(NativePreviewControlText.text("Remove the selected authored action from the source?"))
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

    @discardableResult
    private func requestStructureEdit(_ operation: NativeStructureOperation, planner: NativeShortcutStructureEditor?) -> Bool {
        do {
            guard let planner else { throw NativeStructureError.unsupported }
            _ = try planner.plan(operation)
            if case .remove = operation {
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

    private func card(_ action: NativeShortcutAction, planner: NativeShortcutStructureEditor?,
                      mapped: [NativeSourceExpressionIndex.Region],
                      referenceContext: NativeRichValue.Context, onJump: @escaping (Int) -> Void) -> some View {
        let model = WorkflowAction(identifier: action.identifier,
                                   controlFlowMode: action.controlMode.flatMap(WorkflowAction.ControlFlowMode.init(rawValue:)))
        let definition = presentation?.descriptor(for: action.identifier)
        let entries = catalog.filter { $0.shortcutIdentifier == action.identifier }
        let actionMetadata = metadata[action.identifier]
        let title = groupTitle(definition, mode: action.controlMode)
            ?? definition?.title
            ?? actionMetadata?.title
            ?? entries.compactMap(\.title).first
            ?? model.displayName
        let hidden = Set(presentation?.structuralParameterKeys ?? ["UUID", "GroupingIdentifier", "WFControlFlowMode", "CustomOutputName"])
        let keys = action.parameters.keys.filter { !hidden.contains($0) }.sorted()
        return VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 10) {
                NativeActionIcon(identifier: action.identifier)
                Text(title).font(.headline)
                Spacer(minLength: 0)
                if !mapped.isEmpty {
                    Button {
                        sourceSelection = .init(compiled: compiled, regions: mapped, direct: true)
                    } label: {
                        Image(systemName: "curlybraces")
                    }
                    .modifier(CherriEditorControlStyle())
                    .accessibilityLabel(NativePreviewControlText.text("Edit script parameters"))
                    .accessibilityHint(NativePreviewControlText.text("Open the original source parameters for this action."))
                    .accessibilityIdentifier("nativeSourceAction_\(action.id)")
                }
                if let planner, planner.canEdit(action.id) {
                    Image(systemName: "line.3.horizontal")
                        .font(.body.weight(.semibold))
                        .foregroundStyle(.secondary)
                        .padding(8)
                        .contentShape(Rectangle())
                        .draggable(NativeStructureDragPayload(compilationID: compiled.id, index: action.id))
                        .accessibilityLabel(NativePreviewControlText.text("Drag action"))
                        .accessibilityHint(NativePreviewControlText.text("Drag to another action, or use Action options to move it."))
                        .accessibilityIdentifier("nativeActionDrag_\(action.id)")
                    Menu {
                        if let previous = planner.neighbor(of: action.id, after: false) {
                            Button(NativePreviewControlText.text("Move Up"), systemImage: "arrow.up") {
                                requestStructureEdit(.move(action.id, relativeTo: previous, after: false), planner: planner)
                            }
                        }
                        if let next = planner.neighbor(of: action.id, after: true) {
                            Button(NativePreviewControlText.text("Move Down"), systemImage: "arrow.down") {
                                requestStructureEdit(.move(action.id, relativeTo: next, after: true), planner: planner)
                            }
                        }
                        if planner.canDuplicate(action.id) {
                            Button(NativePreviewControlText.text("Duplicate"), systemImage: "plus.square.on.square") {
                                requestStructureEdit(.duplicate(action.id), planner: planner)
                            }
                        }
                        if compiled.actualMode == "v2" {
                            Section {
                                ForEach(NativeStructureWrapRequest.Kind.allCases) { kind in
                                    Button(NativeStructureWrapText.text(kind.rawValue), systemImage: kind.symbol) {
                                        let selection = NativeStructureWrapSheet.Selection(
                                            compilationID: compiled.id, actionIndex: action.id, kind: kind)
                                        NativeStructureWrapTrace.record("menu-action", selection: selection)
                                        wrapSelection = selection
                                    }
                                    .accessibilityIdentifier("nativeWrap_\(kind.id)_\(action.id)")
                                }
                            }
                        }
                        Button(NativePreviewControlText.text("Delete"), systemImage: "trash", role: .destructive) {
                            requestStructureEdit(.remove(action.id), planner: planner)
                        }
                    } label: {
                        Image(systemName: "ellipsis")
                            .font(.body.weight(.semibold))
                            .padding(6)
                    }
                    .modifier(CherriEditorControlStyle())
                    .accessibilityLabel(NativePreviewControlText.text("Action options"))
                    .accessibilityHint(NativePreviewControlText.text("Move, duplicate, or delete this action when its source allows editing."))
                    .accessibilityIdentifier("nativeActionOptions_\(action.id)")
                }
            }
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
                    if let scalar = NativePreviewScalar.decode(value) {
                        NativeScalarField(label: label,
                                          identifier: "nativeParameter_\(action.id)_\(key)",
                                          value: scalar, isPresented: isPresented) { edited in
                            onEdit(.actionParameter(actionIndex: action.id, key: key, value: edited))
                        }
                    } else if key != "WFItems", let rich = NativeRichValue.decode(value, context: referenceContext) {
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
                            Text(NativePreviewControlText.text("Edit this structured value in Code; its source is preserved."))
                                .font(.caption2)
                                .foregroundStyle(.secondary)
                        }
                        .accessibilityIdentifier("nativeStructuredParameter_\(action.id)_\(key)")
                    }
                }
            }
            .font(.subheadline)
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(.background, in: RoundedRectangle(cornerRadius: 15))
        .overlay { RoundedRectangle(cornerRadius: 15).strokeBorder(.quaternary, lineWidth: 1) }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("nativeAction_\(action.id)")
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
                                metadata: ActionMetadata?, entries: [CherriActionInfo]) -> String {
        if let label = descriptor?.parameters?[key] { return label }
        if let label = metadata?.params?[key] { return label }
        let labels = Set(entries.flatMap { $0.parameters ?? [] }.filter { $0.key == key }.map(\.name))
        return labels.count == 1 ? labels.first! : key
    }
}

/// The value is a draft for one immutable compilation. Its parent is keyed by
/// compiled.id. A blur or submit resets the draft before requesting publication,
/// so a rejected edit never leaves an optimistic value in the visible graph.
private struct NativeScalarField: View {
    let label: String
    let identifier: String
    let value: ShortcutPreviewValue
    let isPresented: Bool
    let onCommit: (ShortcutPreviewValue) -> Void
    @State private var text: String
    @FocusState private var focused: Bool

    init(label: String, identifier: String, value: ShortcutPreviewValue,
         isPresented: Bool, onCommit: @escaping (ShortcutPreviewValue) -> Void) {
        self.label = label
        self.identifier = identifier
        self.value = value
        self.isPresented = isPresented
        self.onCommit = onCommit
        _text = State(initialValue: NativePreviewScalar.text(value))
    }

    var body: some View {
        if case .bool(let enabled) = value {
            Toggle(label, isOn: Binding(get: { enabled }, set: { edited in
                if edited != enabled { onCommit(.bool(edited)) }
            }))
            .accessibilityIdentifier(identifier)
            .accessibilityHint(NativePreviewControlText.text("Changes are checked against the source; generated values may be rejected."))
        } else {
            VStack(alignment: .leading, spacing: 4) {
                Text(label).foregroundStyle(.secondary)
                TextField(label, text: $text, axis: .vertical)
                    .textFieldStyle(.roundedBorder)
                    .autocorrectionDisabled()
                    .textInputAutocapitalization(.never)
                    .focused($focused)
                    .accessibilityLabel(label)
                    .accessibilityIdentifier(identifier)
                    .accessibilityHint(NativePreviewControlText.text("Changes are checked against the source; generated values may be rejected."))
                    .onSubmit { commit() }
                    .onChange(of: focused) { wasFocused, isFocused in
                        if wasFocused && !isFocused { commit() }
                    }
                    .onChange(of: isPresented) { _, visible in
                        if !visible { focused = false }
                    }
            }
        }
    }

    private func commit() {
        let original = NativePreviewScalar.text(value)
        guard !text.utf16.elementsEqual(original.utf16) else { return }
        let candidate = NativePreviewScalar.parse(text, as: value)
        text = original
        guard let candidate, NativePreviewScalar.isChange(candidate, from: value) else { return }
        // Generated/unmapped scalar attempts deliberately reach the same checked
        // transaction as mapped edits, which explains rejection without mutation.
        onCommit(candidate)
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
        DisclosureGroup(NativePreviewControlText.text("Workflow Settings")) {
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
        }
        .padding(14)
        .background(.background, in: RoundedRectangle(cornerRadius: 15))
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
