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
    let onSelect: (CherriActionInfo) -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var query = ""
    @State private var showProviderImporter = false
    @State private var confirmProviderActivation = false
    @State private var importFailure: String?

    var body: some View {
        NavigationStack {
            List {
                ForEach(filteredActions) { action in
                Button {
                    onSelect(action)
                    dismiss()
                } label: {
                    VStack(alignment: .leading, spacing: 4) {
                        HStack(alignment: .center) {
                            NativeActionIcon(identifier: action.shortcutIdentifier ?? action.name)
                            Text(action.title?.isEmpty == false ? action.title! : action.name)
                                .font(.headline)
                                .foregroundStyle(.primary)
                            Spacer()
                            if action.compilerConstruct == true {
                                Text("Syntax")
                                    .font(.caption2)
                                    .foregroundStyle(.purple)
                            } else if action.macOnly == true {
                                Text("macOS")
                                    .font(.caption2)
                                    .foregroundStyle(.secondary)
                            } else if action.appIntent != nil {
                                Text("App Intent")
                                    .font(.caption2)
                                    .foregroundStyle(.blue)
                            }
                        }

                        Text(action.signature)
                            .font(.system(.caption, design: .monospaced))
                            .foregroundStyle(.secondary)
                            .lineLimit(2)

                        if action.insertionSnippet != "\(action.name)()" {
                            Text("Insert: \(action.insertionSnippet)")
                                .font(.system(.caption2, design: .monospaced))
                                .foregroundStyle(.blue)
                                .lineLimit(2)
                        }

                        if let description = action.description, !description.isEmpty {
                            Text(description)
                                .font(.caption)
                                .foregroundStyle(.secondary)
                                .lineLimit(2)
                        }

                        if let category = action.category, !category.isEmpty {
                            Text(categoryLabel(action, category: category))
                                .font(.caption2)
                                .foregroundStyle(.tertiary)
                        }
                    }
                    .contentShape(Rectangle())
                    .padding(.vertical, 3)
                }
                .accessibilityIdentifier("paletteAction_\(action.name)")
                .buttonStyle(.plain)
                }
                if providerCatalog != nil {
                    providerSection
                }
            }
            .accessibilityIdentifier("actionPaletteList")
            .overlay {
                if filteredActions.isEmpty && filteredProviderActions.isEmpty {
                    ContentUnavailableView.search(text: query)
                }
            }
            .navigationTitle("Cherri Actions")
            .navigationBarTitleDisplayMode(.inline)
            .searchable(text: $query, placement: .navigationBarDrawer(displayMode: .always), prompt: "Action name or description")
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
                    importFailure = "The inventory could not be read. Choose a current iOS inventory JSON file."
                }
            }
            .alert("Add Actions Declarations?", isPresented: $confirmProviderActivation) {
                Button("Enable and Add Declarations") { onProviderActivate?(); dismiss() }
                Button("Cancel", role: .cancel) {}
            } message: {
                Text("This adds visible declarations for supported Actions calls to the start of this document. The imported inventory is used as supplied; importing it does not check installation on this device.")
            }
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button("Done") { dismiss() }
                }
            }
        }
    }

    private var providerSection: some View {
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
                Text("Actions 4.0.1")
                    .font(.headline)
                Text("Import a current iOS provider inventory, then enable supported calls for this document. No installation check is performed by importing a file.")
                    .font(.caption)
                    .foregroundStyle(.secondary)
                Button("Import iOS Inventory") { showProviderImporter = true }
                    .accessibilityIdentifier("actionsProviderImportButton")
                    .disabled(providerIsBusy)
                if providerSession.enabled {
                    Button("Disable Actions for This Document") { onProviderDisable?() }
                        .accessibilityIdentifier("actionsProviderDisableButton")
                } else {
                    Button("Enable Actions for This Document") { confirmProviderActivation = true }
                        .accessibilityIdentifier("actionsProviderEnableButton")
                        .disabled(!canActivateProvider || providerIsBusy)
                }
                if let notice = importFailure ?? providerNotice {
                    Text(notice).font(.caption).foregroundStyle(.secondary)
                        .accessibilityIdentifier("actionsProviderStatus")
                }
                if providerSession.inventory != nil {
                    Text("Imported inventory · activation expires one hour after its observation.")
                        .font(.caption2).foregroundStyle(.secondary)
                }
            }
            .padding(.vertical, 4)
            ForEach(filteredProviderActions) { action in
                let allowed = enabled && eligible.contains(action.id)
                Button {
                    guard providerSelectionAllowed(action) else { return }
                    onProviderSelect?(action)
                    dismiss()
                } label: {
                    VStack(alignment: .leading, spacing: 4) {
                        Text(action.title).font(.headline)
                        if let name = action.cherriName {
                            Text(name + "()").font(.system(.caption, design: .monospaced))
                        }
                        if !action.description.isEmpty {
                            Text(action.description).font(.caption).lineLimit(2)
                        }
                        if !allowed {
                            Text(providerExplanation(action)).font(.caption2)
                        }
                    }
                    .foregroundStyle(allowed ? .primary : .secondary)
                    .padding(.vertical, 3)
                }
                .buttonStyle(.plain)
                .disabled(!allowed)
                .accessibilityIdentifier("actionsProviderRow_" + action.intentIdentifier)
            }
        } header: {
            Text("Actions provider")
        } footer: {
            Text("Discovery metadata is visible even when insertion is unavailable. Parameterized and unproved descriptors stay disabled.")
        }
    }

    private var canActivateProvider: Bool {
        guard let inventory = providerSession.inventory,
              providerMode == "v2" || providerMode == "legacy" else { return false }
        return (try? inventory.validate(now: Date(), targetOS: providerTargetOS)) != nil
    }

    private var filteredProviderActions: [ActionsProviderCatalog.Action] {
        let rows = providerCatalog?.actions ?? []
        let needle = query.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        guard !needle.isEmpty else { return rows }
        let matches = rows.filter {
            $0.title.lowercased().contains(needle) || $0.description.lowercased().contains(needle)
                || $0.cherriName?.lowercased().contains(needle) == true
                || $0.intentIdentifier.lowercased().contains(needle)
        }
        return matches.filter { $0.cherriName?.lowercased() == needle }
            + matches.filter { $0.cherriName?.lowercased() != needle }
    }

    private func providerSelectionAllowed(_ action: ActionsProviderCatalog.Action) -> Bool {
        guard !providerIsBusy, providerSession.enabled, providerSourceIsReady,
              canActivateProvider, let inventory = providerSession.inventory else { return false }
        return action.hasDeclaration && action.available(on: inventory.osVersion)
    }

    private func providerExplanation(_ action: ActionsProviderCatalog.Action) -> String {
        guard action.hasDeclaration else { return action.unavailableExplanation }
        if let inventory = providerSession.inventory, !action.available(on: inventory.osVersion) {
            return "This action is unavailable on the inventoried iOS version."
        }
        return "Enable Actions with a current iOS inventory and unchanged visible declarations."
    }

    private var filteredActions: [CherriActionInfo] {
        let trimmed = query.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmed.isEmpty else { return actions }
        let needle = trimmed.lowercased()

        let matches = actions.filter { action in
            action.name.lowercased().contains(needle)
                || action.title?.lowercased().contains(needle) == true
                || action.description?.lowercased().contains(needle) == true
                || action.category?.lowercased().contains(needle) == true
                || action.subcategory?.lowercased().contains(needle) == true
                || action.appIntent?.name.lowercased().contains(needle) == true
                || action.appIntent?.appIntentIdentifier.lowercased().contains(needle) == true
        }
        // Exact action names stay first even when many descriptions match.
        return matches.filter { $0.name.lowercased() == needle }
            + matches.filter { $0.name.lowercased() != needle }
    }

    private func categoryLabel(_ action: CherriActionInfo, category: String) -> String {
        if let subcategory = action.subcategory, !subcategory.isEmpty {
            return "\(category) · \(subcategory)"
        }
        return category
    }
}
