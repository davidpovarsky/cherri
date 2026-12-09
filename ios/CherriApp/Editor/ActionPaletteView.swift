import SwiftUI
import UniformTypeIdentifiers

struct ActionPaletteView: View {
    let actions: [CherriActionInfo]
    var providerCatalog: ActionsProviderCatalog? = nil
    var providerSession = ActionsProviderSession()
    var providerMode = "v2"
    var providerTargetOS = ""
    var providerNotice: String? = nil
    var providerSourceIsReady = false
    var providerIsBusy = false
    var onProviderImport: ((Data) -> Void)? = nil
    var onProviderActivate: (() -> Void)? = nil
    var onProviderDisable: (() -> Void)? = nil
    var onProviderSelect: ((ActionsProviderCatalog.Action) -> Void)? = nil
    var onDragAction: ((CherriActionInfo) -> NSItemProvider)? = nil
    let onSelect: (CherriActionInfo) -> Void

    @Environment(\.dismiss) private var dismiss
    @Environment(\.dynamicTypeSize) private var dynamicTypeSize
    @State private var query = ""
    @State private var showProviderImporter = false
    @State private var confirmProviderActivation = false
    @State private var importFailure: String?

    var body: some View {
        let compilerEntries = actionEntries
        let compilerRows = ActionPaletteSearch.matchingIndices(in: compilerEntries, query: query).map { actions[$0] }
        let providerRows = filteredProviderActions
        NavigationStack {
            VStack(spacing: 0) {
                Text(verbatim: ActionPaletteText.compilerCount(matching: compilerRows.count, total: actions.count))
                    .font(.caption)
                    .foregroundStyle(.secondary)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal)
                    .padding(.vertical, 8)
                    .accessibilityIdentifier("actionPaletteCompilerCount")
                List {
                    if compilerRows.isEmpty && providerRows.isEmpty {
                        emptyState
                            .listRowBackground(Color.clear)
                    }
                    if ActionPaletteSearch.isEmpty(query) {
                        ForEach(ActionPaletteSearch.groups(in: compilerEntries)) { group in
                            Section {
                                ForEach(group.indices, id: \.self) { index in
                                    compilerRow(actions[index])
                                }
                            } header: {
                                Text(verbatim: group.category ?? ActionPaletteText.value("Without a catalog category"))
                                    .textCase(nil)
                            }
                        }
                    } else {
                        ForEach(compilerRows) { action in compilerRow(action) }
                    }
                    if providerCatalog != nil {
                        providerSection(providerRows)
                    }
                }
                // Reset the row anchor when a query changes. Search focus belongs
                // to the stable enclosing view, not to this result list.
                .id(query)
                .accessibilityIdentifier("actionPaletteList")
                .scrollDismissesKeyboard(.interactively)
            }
            .navigationTitle(ActionPaletteText.value("Cherri Actions"))
            .navigationBarTitleDisplayMode(.inline)
            .searchable(text: $query, placement: .navigationBarDrawer(displayMode: .always),
                        prompt: ActionPaletteText.value("Action name or description"))
            .textInputAutocapitalization(.never)
            .autocorrectionDisabled()
            .onSubmit(of: .search, submitUniqueSearchResult)
            .fileImporter(isPresented: $showProviderImporter, allowedContentTypes: [.json], allowsMultipleSelection: false) { result in
                do {
                    let urls = try result.get()
                    guard let url = urls.first else { return }
                    let accessed = url.startAccessingSecurityScopedResource()
                    defer { if accessed { url.stopAccessingSecurityScopedResource() } }
                    let file = try FileHandle(forReadingFrom: url)
                    defer { try? file.close() }
                    let data = try file.read(upToCount: ActionsProviderInventory.maximumBytes + 1) ?? Data()
                    guard data.count <= ActionsProviderInventory.maximumBytes else {
                        throw ActionsProviderCatalog.failure("The provider inventory is too large.")
                    }
                    importFailure = nil
                    onProviderImport?(data)
                } catch {
                    importFailure = ActionPaletteText.value("The inventory could not be read. Choose a current iOS inventory JSON file.")
                }
            }
            .alert(ActionPaletteText.value("Add Actions Declarations?"), isPresented: $confirmProviderActivation) {
                Button(ActionPaletteText.value("Enable and Add Declarations")) { onProviderActivate?(); dismiss() }
                Button(ActionPaletteText.value("Cancel"), role: .cancel) {}
            } message: {
                Text(verbatim: ActionPaletteText.value("This adds visible declarations for supported Actions calls to the start of this document. The imported inventory is used as supplied; importing it does not check installation on this device."))
            }
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button(ActionPaletteText.value("Done")) { dismiss() }
                        .keyboardShortcut(.cancelAction)
                        .accessibilityIdentifier("actionPaletteDoneButton")
                }
            }
            .modifier(ActionPaletteSearchToolbarVisibility())
        }
    }

    @ViewBuilder
    private var emptyState: some View {
        if ActionPaletteSearch.isEmpty(query) {
            ContentUnavailableView {
                Label(ActionPaletteText.value("No Actions Available"), systemImage: "square.stack.3d.up")
            } description: {
                Text(verbatim: ActionPaletteText.value("No actions are available in the current catalogs."))
            }
            .accessibilityIdentifier("actionPaletteEmptyCatalog")
        } else {
            ContentUnavailableView.search(text: query)
                .accessibilityIdentifier("actionPaletteNoResults")
        }
    }

    private func compilerRow(_ action: CherriActionInfo) -> some View {
        let title = action.title?.isEmpty == false ? action.title! : action.name
        return Button {
            onSelect(action)
            dismiss()
        } label: {
            VStack(alignment: .leading, spacing: 4) {
                HStack(alignment: .center) {
                    NativeActionIcon(identifier: action.shortcutIdentifier ?? action.name)
                    Text(verbatim: title).font(.headline).foregroundStyle(.primary)
                    Spacer()
                    if action.compilerConstruct == true {
                        Text(verbatim: ActionPaletteText.value("Syntax"))
                            .font(.caption2).foregroundStyle(.purple)
                    } else if action.macOnly == true {
                        Text(verbatim: "macOS").font(.caption2).foregroundStyle(.secondary)
                    } else if action.appIntent != nil {
                        Text(verbatim: ActionPaletteText.value("App Intent"))
                            .font(.caption2).foregroundStyle(.blue)
                    }
                }
                Text(verbatim: action.signature)
                    .font(.system(.caption, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .lineLimit(dynamicTypeSize.isAccessibilitySize ? nil : 2)
                    .modifier(ActionPaletteCodeDirection())
                if action.insertionSnippet != "\(action.name)()" {
                    Text(verbatim: ActionPaletteText.value("Insert:") + " " + action.insertionSnippet)
                        .font(.system(.caption2, design: .monospaced))
                        .foregroundStyle(.blue)
                        .lineLimit(dynamicTypeSize.isAccessibilitySize ? nil : 2)
                        .modifier(ActionPaletteCodeDirection())
                }
                if let description = action.description, !description.isEmpty {
                    Text(verbatim: description).font(.caption).foregroundStyle(.secondary)
                        .lineLimit(dynamicTypeSize.isAccessibilitySize ? nil : 2)
                }
                if let category = action.category, !category.isEmpty {
                    Text(verbatim: categoryLabel(action, category: category))
                        .font(.caption2).foregroundStyle(.tertiary)
                }
            }
            .contentShape(Rectangle())
            .padding(.vertical, 3)
        }
        .accessibilityElement(children: .combine)
        .modifier(NativeCatalogRowDragSource(provider: onDragAction.map { makeProvider in
            { makeProvider(action) }
        }))
        .accessibilityHint(Text(verbatim: onDragAction == nil
            ? ActionPaletteText.value("Inserts this action into the document")
            : NativeInteractionText.text("Drag an action into the shortcut, or tap to add it at the end.")))
        .accessibilityIdentifier("paletteAction_\(action.name)")
        .buttonStyle(.plain)
    }

    private func providerSection(_ rows: [ActionsProviderCatalog.Action]) -> some View {
        let enabled = !providerIsBusy && providerSession.enabled && providerSourceIsReady
        let eligible: Set<String>
        if let catalog = providerCatalog, let inventory = providerSession.inventory,
           let rows = try? catalog.eligibleActions(inventory: inventory, now: Date(), targetOS: providerTargetOS) {
            eligible = Set(rows.map(\.id))
        } else {
            eligible = []
        }
        return Section {
            VStack(alignment: .leading, spacing: 8) {
                Text(verbatim: "Actions " + ActionsProviderCatalog.providerVersion)
                    .font(.headline)
                Text(verbatim: ActionPaletteText.value("Import a current iOS provider inventory, then enable supported calls for this document. No installation check is performed by importing a file."))
                    .font(.caption)
                    .foregroundStyle(.secondary)
                Button(ActionPaletteText.value("Import iOS Inventory")) { showProviderImporter = true }
                    .accessibilityIdentifier("actionsProviderImportButton")
                    .disabled(providerIsBusy)
                if providerSession.enabled {
                    Button(ActionPaletteText.value("Disable Actions for This Document")) { onProviderDisable?() }
                        .accessibilityIdentifier("actionsProviderDisableButton")
                } else {
                    Button(ActionPaletteText.value("Enable Actions for This Document")) { confirmProviderActivation = true }
                        .accessibilityIdentifier("actionsProviderEnableButton")
                        .disabled(!canActivateProvider || providerIsBusy)
                }
                if let notice = importFailure ?? providerNotice {
                    Text(verbatim: notice).font(.caption).foregroundStyle(.secondary)
                        .accessibilityIdentifier("actionsProviderStatus")
                }
                if providerSession.inventory != nil {
                    Text(verbatim: ActionPaletteText.value("Imported inventory · activation expires one hour after its observation."))
                        .font(.caption2).foregroundStyle(.secondary)
                }
            }
            .padding(.vertical, 4)
            ForEach(rows) { action in
                let allowed = enabled && eligible.contains(action.id)
                Button {
                    guard providerSelectionAllowed(action) else { return }
                    onProviderSelect?(action)
                    dismiss()
                } label: {
                    VStack(alignment: .leading, spacing: 4) {
                        Text(verbatim: action.title).font(.headline)
                        if let name = action.cherriName {
                            Text(verbatim: name + "()").font(.system(.caption, design: .monospaced))
                                .modifier(ActionPaletteCodeDirection())
                        }
                        if !action.description.isEmpty {
                            Text(verbatim: action.description).font(.caption)
                                .lineLimit(dynamicTypeSize.isAccessibilitySize ? nil : 2)
                        }
                        if !allowed {
                            Text(verbatim: providerExplanation(action)).font(.caption2)
                        }
                    }
                    .foregroundStyle(allowed ? .primary : .secondary)
                    .padding(.vertical, 3)
                }
                .buttonStyle(.plain)
                .disabled(!allowed)
                .accessibilityElement(children: .combine)
                .accessibilityHint(Text(verbatim: allowed
                    ? ActionPaletteText.value("Inserts this action into the document")
                    : providerExplanation(action)))
                .accessibilityIdentifier("actionsProviderRow_" + action.intentIdentifier)
            }
        } header: {
            VStack(alignment: .leading) {
                Text(verbatim: ActionPaletteText.value("Actions provider"))
                Text(verbatim: ActionPaletteText.providerCount(matching: rows.count, total: providerCatalog?.actions.count ?? 0))
                    .accessibilityIdentifier("actionPaletteProviderCount")
            }
            .textCase(nil)
        } footer: {
            Text(verbatim: ActionPaletteText.value("Discovery metadata is visible even when insertion is unavailable. Parameterized and unproved descriptors stay disabled."))
        }
    }

    private var canActivateProvider: Bool {
        guard let inventory = providerSession.inventory,
              providerMode == "v2" || providerMode == "legacy" else { return false }
        return (try? inventory.validate(now: Date(), targetOS: providerTargetOS)) != nil
    }

    private var filteredProviderActions: [ActionsProviderCatalog.Action] {
        let rows = providerCatalog?.actions ?? []
        return ActionPaletteSearch.matchingIndices(in: providerEntries, query: query).map { rows[$0] }
    }

    private func providerSelectionAllowed(_ action: ActionsProviderCatalog.Action) -> Bool {
        guard !providerIsBusy, providerSession.enabled, providerSourceIsReady,
              canActivateProvider, let inventory = providerSession.inventory else { return false }
        return action.hasDeclaration && action.available(on: inventory.osVersion)
    }

    private func providerExplanation(_ action: ActionsProviderCatalog.Action) -> String {
        guard action.hasDeclaration else { return ActionPaletteText.value(action.unavailableExplanation) }
        if let inventory = providerSession.inventory, !action.available(on: inventory.osVersion) {
            return ActionPaletteText.value("This action is unavailable on the inventoried iOS version.")
        }
        return ActionPaletteText.value("Enable Actions with a current iOS inventory and unchanged visible declarations.")
    }

    private var actionEntries: [ActionPaletteSearch.Entry] {
        actions.map { action in
            ActionPaletteSearch.Entry(name: action.name, identifier: action.shortcutIdentifier,
                                      title: action.title, description: action.description,
                                      category: action.category, subcategory: action.subcategory,
                                      keywords: [action.appIntent?.name, action.appIntent?.appIntentIdentifier].compactMap { $0 })
        }
    }

    private var providerEntries: [ActionPaletteSearch.Entry] {
        (providerCatalog?.actions ?? []).map { action in
            ActionPaletteSearch.Entry(name: action.cherriName ?? "", identifier: action.shortcutActionIdentifier,
                                      title: action.title, description: action.description,
                                      keywords: [action.intentIdentifier])
        }
    }

    private func submitUniqueSearchResult() {
        guard let index = ActionPaletteSearch.uniqueMatchIndex(in: actionEntries + providerEntries, query: query)
        else { return }
        if index < actions.count {
            onSelect(actions[index])
            dismiss()
        } else if let rows = providerCatalog?.actions {
            let action = rows[index - actions.count]
            guard providerSelectionAllowed(action) else { return }
            onProviderSelect?(action)
            dismiss()
        }
    }

    private func categoryLabel(_ action: CherriActionInfo, category: String) -> String {
        if let subcategory = action.subcategory, !subcategory.isEmpty {
            return "\(category) · \(subcategory)"
        }
        return category
    }
}

private struct ActionPaletteCodeDirection: ViewModifier {
    func body(content: Content) -> some View {
        content.frame(maxWidth: .infinity, alignment: .leading)
            .environment(\.layoutDirection, .leftToRight)
    }
}

private struct ActionPaletteSearchToolbarVisibility: ViewModifier {
    @ViewBuilder
    func body(content: Content) -> some View {
        if #available(iOS 17.1, *) {
            content.searchPresentationToolbarBehavior(.avoidHidingContent)
        } else {
            content
        }
    }
}
