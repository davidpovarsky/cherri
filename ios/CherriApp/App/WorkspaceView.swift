import SwiftUI
import UIKit
import UniformTypeIdentifiers

enum CherriLanguageMode: String, CaseIterable, Identifiable {
    case v2 = "v2"
    case legacy = "legacy"
    case upstream24 = "upstream-2.4"
    case auto = "auto"

    var id: Self { self }
}

private enum WorkspacePane: String, CaseIterable, Identifiable {
    case code = "Code"
    case preview = "Preview"

    var id: Self { self }
}

/// Ends input only in the window containing a pane that is being hidden.
private struct WorkspacePaneInputBoundary: UIViewRepresentable {
    let pane: CherriWorkspaceDisplayMode

    final class Coordinator {
        var previousPane: CherriWorkspaceDisplayMode
        init(pane: CherriWorkspaceDisplayMode) { previousPane = pane }
    }

    func makeCoordinator() -> Coordinator { Coordinator(pane: pane) }

    func makeUIView(context: Context) -> UIView {
        let view = UIView()
        view.isUserInteractionEnabled = false
        view.accessibilityElementsHidden = true
        return view
    }

    func updateUIView(_ view: UIView, context: Context) {
        defer { context.coordinator.previousPane = pane }
        let previous = context.coordinator.previousPane
        guard (previous.showsCode && !pane.showsCode)
                || (previous.showsPreview && !pane.showsPreview) else { return }
        _ = view.window?.endEditing(true)
    }
}

private struct ShortcutImportFailure: Equatable {
    let message: String
    var details: String?
}

private struct ShortcutImportErrorBanner: View {
    let failure: ShortcutImportFailure
    let chooseAnotherFile: () -> Void
    let dismiss: () -> Void

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            Image(systemName: "exclamationmark.circle.fill")
                .font(.title3.weight(.semibold))
                .foregroundStyle(.red)
                .accessibilityHidden(true)
                .padding(.top, 2)

            VStack(alignment: .leading, spacing: 6) {
                Text("Couldn’t import shortcut", tableName: "PreviewControls")
                    .font(.headline)
                    .accessibilityAddTraits(.isHeader)
                Text(failure.message)
                    .font(.subheadline)
                    .fixedSize(horizontal: false, vertical: true)

                Button(action: chooseAnotherFile) {
                    Text("Choose another file", tableName: "PreviewControls")
                        .font(.subheadline.weight(.semibold))
                        .frame(minHeight: 44)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .foregroundStyle(Color.accentColor)
                .accessibilityIdentifier("chooseAnotherShortcutFile")

                if let details = failure.details {
                    DisclosureGroup {
                        Text(details)
                            .font(.footnote.monospaced())
                            .textSelection(.enabled)
                            .environment(\.layoutDirection, .leftToRight)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(.top, 4)
                    } label: {
                        Text("Technical details", tableName: "PreviewControls")
                            .font(.subheadline)
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)

            Button(action: dismiss) {
                Image(systemName: "xmark")
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.secondary)
                    .frame(width: 44, height: 44)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(Text("Dismiss import error", tableName: "PreviewControls"))
            .accessibilityIdentifier("dismissShortcutImportError")
        }
        .padding(12)
        .background {
            RoundedRectangle(cornerRadius: 16)
                .fill(Color.red.opacity(0.08))
        }
        .overlay {
            RoundedRectangle(cornerRadius: 16)
                .strokeBorder(Color.red.opacity(0.25))
                .allowsHitTesting(false)
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("shortcutImportErrorBanner")
    }
}

struct WorkspaceView: View {
    @Binding var document: CherriDocument
    let fileURL: URL?

    @Environment(\.horizontalSizeClass) private var horizontalSizeClass
    @Environment(\.scenePhase) private var scenePhase
    @StateObject private var projectAssets = CherriProjectAssetObserver()
    @StateObject private var sourceEditor = CherriSourceEditorSession()
    @State private var languageDocumentOwner = UUID()
    @State private var languageDocumentIsPresented = false
    @AppStorage("Cherri.livePreview") private var livePreview = true

    @State private var languageMode: CherriLanguageMode = .v2
    @State private var selectedPane: WorkspacePane = .code
    @State private var preferredDisplayMode: CherriWorkspaceDisplayMode?
    @AppStorage("Cherri.workspaceCodeFraction") private var codeFraction = 0.5
    @State private var compiled: CompiledShortcut?
    @State private var actionIdentities: [Int: UUID] = [:]
    @State private var selectedActionIDs = Set<String>()
    @State private var liveSourceEdits: CherriLiveSourceEdits?
    @State private var sourceEditAuthorizations: [CherriLiveSourceEdits] = []
    // Restored edit authority is reusable, but it is not a new visual edit
    // requesting an automatic compilation while Live Preview is disabled.
    @State private var historyRestoredRequest: CherriEditorBuildRequest?
    @State private var structuralValidation: CherriActionIdentityRevision?
    @State private var restoredActionIdentityRevision: CherriActionIdentityRevision?
    @State private var diagnostic: CompilationDiagnostic?
    @State private var diagnostics: [CompilationDiagnostic] = []
    @State private var actionCatalog: [CherriActionInfo] = []
    @State private var previewActionMetadataJSON: String?
    @State private var isCompiling = false
    @State private var buildRequestGeneration: UInt64 = 0
    @State private var isSigning = false
    @State private var lastBuildOutcome = ""
    @State private var publishedBuildRequest: CherriEditorBuildRequest?
    @State private var isImporting = false
    @State private var isApplyingPreviewEdit = false
    @State private var previewEditGeneration = 0
    @State private var sourceBeforePreviewEdits: String?
    @State private var signedURL: URL?
    @State private var showSigningConfirmation = false
    @State private var showShortcutImporter = false
    @State private var shortcutImportError: ShortcutImportFailure?
    @State private var showDocumentation = false
    @State private var actionsProviderCatalog: ActionsProviderCatalog?
    @State private var actionsProviderSession = ActionsProviderSession()
    @State private var actionsProviderNotice: String?
    @State private var isActivatingActionsProvider = false

    var body: some View {
        let _ = CherriStartupLifecycleObserver.shared?.record(.workspaceBody, documentID: document.startupObservationID)
        VStack(spacing: 0) {
            if let shortcutImportError {
                ShortcutImportErrorBanner(
                    failure: shortcutImportError,
                    chooseAnotherFile: { showShortcutImporter = true },
                    dismiss: { self.shortcutImportError = nil }
                )
                .padding(.horizontal, 12)
                .padding(.vertical, 8)
            }

            if horizontalSizeClass != .regular && displayMode != .both {
                Picker("Workspace", selection: compactPaneSelection) {
                    ForEach(WorkspacePane.allCases) { pane in
                        Text(LocalizedStringKey(pane.rawValue), tableName: "WorkspaceLayout").tag(pane)
                    }
                }
                .pickerStyle(.segmented)
                .padding(.horizontal)
                .padding(.vertical, 8)

            }

            CherriWorkspaceLayout(
                mode: displayMode, horizontal: horizontalSizeClass == .regular, fraction: $codeFraction,
                code: { editorPane }, preview: { previewPane }
            )
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background {
                WorkspacePaneInputBoundary(pane: displayMode)
                    .frame(width: 0, height: 0)
                    .allowsHitTesting(false)
                    .accessibilityHidden(true)
            }

            statusBar
        }
        .onAppear {
            languageDocumentIsPresented = true
            CherriStartupLifecycleObserver.shared?.record(.workspaceAppeared, documentID: document.startupObservationID)
            projectAssets.activate(fileURL: fileURL)
            CherriNativeLanguageDocuments.shared.update(
                owner: languageDocumentOwner, registration: languageDocumentRegistration)
        }
        .onDisappear {
            languageDocumentIsPresented = false
            projectAssets.stop()
            CherriNativeLanguageDocuments.shared.close(owner: languageDocumentOwner)
        }
        .onChange(of: languageDocumentRegistration) { _, registration in
            guard languageDocumentIsPresented else { return }
            CherriNativeLanguageDocuments.shared.update(owner: languageDocumentOwner, registration: registration)
        }
        .onChange(of: fileURL) { _, url in projectAssets.activate(fileURL: url) }
        .onChange(of: sourceEditor.notice) { _, notice in
            if let notice { diagnostic = CompilationDiagnostic(message: notice, line: 1, column: 1) }
        }
        .onChange(of: scenePhase) { _, phase in
            if phase == .background { projectAssets.stop() }
            if phase == .active {
                projectAssets.activate(fileURL: fileURL)
                expireActionsProviderIfNeeded()
            }
        }
        .task {
            do {
                actionsProviderCatalog = try ActionsProviderCatalog.load()
                previewActionMetadataJSON = Self.previewMetadataJSON(from: actionCatalog, provider: actionsProviderCatalog)
            } catch {
                actionsProviderNotice = "The Actions provider resource is unavailable. Built-in actions remain available."
            }
        }
        .task(id: actionsProviderSession.generation) {
            guard actionsProviderSession.enabled,
                  let inventory = actionsProviderSession.inventory,
                  let expiry = inventory.expiresAt else { return }
            guard (try? inventory.validate(now: Date(), targetOS: actionsProviderTargetOS)) != nil else {
                expireActionsProviderIfNeeded()
                return
            }
            let wait = min(3600, max(0, expiry.timeIntervalSinceNow)) + 0.01
            try? await Task.sleep(for: .seconds(wait))
            guard !Task.isCancelled else { return }
            expireActionsProviderIfNeeded()
        }
        .onChange(of: currentBuildRequest.document?.documentID) { _, _ in
            historyRestoredRequest = nil
            actionsProviderSession.resetForDocument()
            actionsProviderNotice = nil
            shortcutImportError = nil
        }
        .onChange(of: languageMode) { _, _ in
            actionsProviderSession.disable()
            actionsProviderNotice = "Reactivate Actions for the selected language mode."
        }
        .onChange(of: actionsProviderSession.generation) { _, _ in
            invalidateProviderResults()
        }
        .toolbar {
            // Keep layout with the stable native controls: a separate leading
            // item disappeared after returning from a collection editor in
            // DocumentGroup, leaving Preview without its Code navigation.
            ToolbarItem(id: "workspace.primary", placement: pinnedTrailingPlacement) {
                HStack(spacing: 0) {
                    workspaceDisplayModeMenu.labelStyle(.iconOnly).frame(minWidth: 44, minHeight: 44)
                    buildToolbarButton.labelStyle(.iconOnly).frame(minWidth: 44, minHeight: 44)
                    signToolbarButton.labelStyle(.iconOnly).frame(minWidth: 44, minHeight: 44)
                    workspaceOptionsMenu.frame(minWidth: 44, minHeight: 44)
                }
                .fixedSize(horizontal: true, vertical: false)
            }

            if let signedURL {
                ToolbarItem(id: "workspace.share", placement: .topBarTrailing) {
                    ShareLink(item: signedURL) {
                        Label("Share", systemImage: "square.and.arrow.up")
                    }
                    .accessibilityIdentifier("shareSignedShortcutButton")
                }
            }
        }
        .alert("Sign Shortcut with HubSign?", isPresented: $showSigningConfirmation) {
            Button("Cancel", role: .cancel) {}
            Button("Send and Sign") {
                Task { await build(signed: true) }
            }
        } message: {
            Text("Signing sends the generated Shortcut plist to Cherri's existing HubSign service. Editing, Build, and live Preview stay on this device.")
        }
        .onChange(of: shortcutImportError) { _, failure in
            guard let failure, UIAccessibility.isVoiceOverRunning else { return }
            let title = NativePreviewControlText.text("Couldn’t import shortcut")
            UIAccessibility.post(notification: .announcement, argument: "\(title). \(failure.message)")
        }
        .sheet(isPresented: $showDocumentation) {
            DocumentationSearchView()
        }
        .fileImporter(
            isPresented: $showShortcutImporter,
            allowedContentTypes: [.data],
            allowsMultipleSelection: false
        ) { result in
            switch result {
            case .success(let urls):
                guard let url = urls.first else { return }
                Task { await importShortcutPlist(from: url) }
            case .failure(let error):
                showShortcutReadError(error)
            }
        }
        .onChange(of: currentBuildRequest) { _, request in
            // Retain the mounted preview while this document is being rebuilt.
            // Its explicit pending state must never present stale output as a
            // current compilation or remove a field that is receiving input.
            if compiled?.sourceRequest != request {
                signedURL = nil
                if compiled?.sourceRequest.document?.documentID != request.document?.documentID
                    || compiled?.sourceRequest.mode != request.mode {
                    compiled = nil
                    actionIdentities = [:]
                    selectedActionIDs.removeAll()
                    sourceEditAuthorizations = []
                }
            }
            if liveSourceEdits?.request != request { liveSourceEdits = nil }
            if structuralValidation?.request != request { structuralValidation = nil }
            if publishedBuildRequest != request {
                diagnostic = nil
                diagnostics = []
                lastBuildOutcome = ""
                publishedBuildRequest = nil
            }
        }
        .task(id: ProviderLivePreviewIdentity(
            request: CherriLivePreviewRequest(request: currentBuildRequest, isApplyingPreviewEdit: isApplyingPreviewEdit),
            generation: actionsProviderSession.generation
        )) {
            guard shouldBuildLivePreview, !isImporting, !isApplyingPreviewEdit else { return }
            // An empty document has no preview to render. Keep editor metadata
            // available without starting the compiler or WebKit during opening.
            guard !document.text.isEmpty else {
                compiled = nil
                diagnostic = nil
                diagnostics = []
                signedURL = nil
                if actionCatalog.isEmpty {
                    await refreshActionCatalog()
                }
                return
            }
            // A committed visual edit already rebuilt this exact request.
            // A changed source paused by that edit still resumes through task identity.
            guard compiled?.sourceRequest != currentBuildRequest else { return }
            // A failed structural graph check remains authoritative for this
            // exact draft; ending its task must not retry through a weaker path.
            guard publishedBuildRequest != currentBuildRequest || diagnostic == nil else { return }
            try? await Task.sleep(for: .milliseconds(650))
            guard !Task.isCancelled else { return }
            await build(signed: false, liveBuild: true)
        }
    }

    private var buildToolbarButton: some View {
        Button {
            Task { await build(signed: false) }
        } label: {
            Label("Build", systemImage: "hammer.fill")
        }
        .accessibilityIdentifier("buildButton")
        .disabled(isBusy || currentProviderBuildIssue != nil)
    }

    private var signToolbarButton: some View {
        Button {
            showSigningConfirmation = true
        } label: {
            Label("Sign", systemImage: "checkmark.seal.fill")
        }
        .accessibilityIdentifier("signButton")
        .disabled(isBusy || languageMode == .upstream24 || currentProviderBuildIssue != nil || structuralValidation != nil)
    }

    private var workspaceDisplayModeMenu: some View {
        Menu {
            ForEach(CherriWorkspaceDisplayMode.allCases) { mode in
                Button {
                    selectDisplayMode(mode)
                } label: {
                    Label {
                        Text(mode.title, tableName: "WorkspaceLayout")
                    } icon: {
                        Image(systemName: mode == displayMode ? "checkmark" : mode.symbol)
                    }
                }
                .keyboardShortcut(mode.shortcut, modifiers: .command)
                .accessibilityIdentifier("workspaceMode_\(mode.rawValue)")
            }
            if displayMode == .both {
                Divider()
                Button { codeFraction = 0.5 } label: {
                    Text("Equal Split", tableName: "WorkspaceLayout")
                }
                .accessibilityIdentifier("workspaceEqualSplit")
            }
        } label: {
            Label {
                Text("Workspace View", tableName: "WorkspaceLayout")
            } icon: {
                Image(systemName: displayMode.symbol)
            }
        }
        .accessibilityIdentifier("workspaceDisplayModeMenu")
        .accessibilityValue(Text(displayMode.title, tableName: "WorkspaceLayout"))
    }

    private var workspaceOptionsMenu: some View {
        Menu {
            Button { sourceEditor.undo() } label: {
                Label("Undo Source Edit", systemImage: "arrow.uturn.backward")
            }
            .accessibilityIdentifier("undoSourceButton")
            .keyboardShortcut("z", modifiers: .command)
            .disabled(isSourceHistoryBlocked || !sourceEditor.canUndo)
            Button { sourceEditor.redo() } label: {
                Label("Redo Source Edit", systemImage: "arrow.uturn.forward")
            }
            .accessibilityIdentifier("redoSourceButton")
            .keyboardShortcut("z", modifiers: [.command, .shift])
            .disabled(isSourceHistoryBlocked || !sourceEditor.canRedo)
            Divider()
            Button { presentEditorFind(replacing: false) } label: {
                Label { Text("Find", tableName: "EditorNavigation") } icon: {
                    Image(systemName: "magnifyingglass")
                }
            }
            .accessibilityIdentifier("findSourceButton")
            .keyboardShortcut("f", modifiers: .command)
            .disabled(isBusy || !sourceEditor.canFind)
            Button { presentEditorFind(replacing: true) } label: {
                Label { Text("Find and Replace", tableName: "EditorNavigation") } icon: {
                    Image(systemName: "text.magnifyingglass")
                }
            }
            .accessibilityIdentifier("replaceSourceButton")
            .keyboardShortcut("f", modifiers: [.command, .option])
            .disabled(isBusy || !sourceEditor.canFind)
            Divider()

            Button {
                showDocumentation = true
            } label: {
                Label("Documentation", systemImage: "doc.text.magnifyingglass")
            }
            .accessibilityIdentifier("documentationButton")

            Button {
                showShortcutImporter = true
            } label: {
                Label("Import Shortcut Plist", systemImage: "square.and.arrow.down")
            }
            .accessibilityIdentifier("importShortcutButton")
            .disabled(isImporting)

            if sourceBeforePreviewEdits != nil {
                Button {
                    restoreSourceBeforePreviewEdits()
                } label: {
                    Label("Restore Source Before Visual Edits", systemImage: "arrow.uturn.backward")
                }
            }

            Picker("Language", selection: $languageMode) {
                Text("V2").tag(CherriLanguageMode.v2)
                Text("Legacy").tag(CherriLanguageMode.legacy)
                Text("Cherri 2.4 (unsigned)").tag(CherriLanguageMode.upstream24)
                Text("Automatic").tag(CherriLanguageMode.auto)
            }
            .accessibilityIdentifier("languageModePicker")
            .disabled(isBusy)

            Button {
                Task { await formatSource() }
            } label: {
                Label("Format Source", systemImage: "text.alignleft")
            }
            .accessibilityIdentifier("formatSourceButton")
            .disabled(isBusy || languageMode == .upstream24)

            Divider()
            Toggle("Live Preview", isOn: $livePreview)
                .accessibilityIdentifier("livePreviewToggle")
        } label: {
            Label("Options", systemImage: "ellipsis.circle")
                .labelStyle(.iconOnly)
        }
        .accessibilityIdentifier("workspaceOptionsButton")
    }

    private var pinnedTrailingPlacement: ToolbarItemPlacement {
        // Keep layout and editor actions in one native toolbar item;
        // independent pinned items lost identity during compact-width reflow.
        if #available(iOS 27.0, *) {
            return .topBarPinnedTrailing
        }
        return .topBarTrailing
    }

    private var displayMode: CherriWorkspaceDisplayMode {
        preferredDisplayMode ?? (horizontalSizeClass == .regular ? .both
            : selectedPane == .code ? .code : .preview)
    }

    private var compactPaneSelection: Binding<WorkspacePane> {
        Binding(
            get: { displayMode == .preview ? .preview : .code },
            set: { selectDisplayMode($0 == .code ? .code : .preview) }
        )
    }

    private func selectDisplayMode(_ mode: CherriWorkspaceDisplayMode) {
        if !mode.showsCode { sourceEditor.dismissFind() }
        preferredDisplayMode = mode
        if mode != .both { selectedPane = mode == .code ? .code : .preview }
    }

    private func presentEditorFind(replacing: Bool) {
        let documentID = document.sourceUndoSnapshot.documentID
        selectDisplayMode(.code)
        // Let the real pane boundary finish hiding the preview and ending its
        // input before presenting the original editor's native Find panel.
        DispatchQueue.main.async {
            guard document.sourceUndoSnapshot.documentID == documentID, displayMode.showsCode else { return }
            if !sourceEditor.showFind(replacing: replacing, documentID: documentID) {
                diagnostic = CompilationDiagnostic(
                    message: CherriEditorNavigationText.localized("find.notReady",
                        "The current document editor is not ready for Find. Try again."), line: 1, column: 1)
            }
        }
    }

    private var isSourceHistoryBlocked: Bool {
        // Structural verification follows source and history publication. Undo
        // can restore that source and invalidate verification while it is pending.
        isSigning || isImporting || isActivatingActionsProvider
    }

    private var isBusy: Bool {
        isSourceHistoryBlocked || isApplyingPreviewEdit
    }

    private var previewCanEdit: Bool {
        guard !isBusy, let compiled else { return false }
        return compiled.sourceRequest == currentBuildRequest
            || liveSourceEdits?.matches(compiled: compiled, request: currentBuildRequest) == true
    }

    private var sourceParameterDraftIssue: CompilationDiagnostic? {
        guard let edits = liveSourceEdits, edits.request == currentBuildRequest,
              edits.hasIncompleteExpression else { return nil }
        return CompilationDiagnostic(message: NativeSourceExpressionIndex.Failure.invalidExpression.localizedDescription,
                                     line: 1, column: 1)
    }

    @MainActor
    private func adoptCompilation(_ result: CompiledShortcut, identityOrder: [Int?]? = nil,
                                  restoredIdentities: [Int: UUID]? = nil,
                                  restoredSelection: Set<String>? = nil) {
        if let edits = liveSourceEdits, edits.request == result.sourceRequest {
            rememberSourceAuthorization(edits)
        }
        let actions = (try? NativeShortcutAction.decode(result.plist)) ?? []
        let previous = compiled.flatMap { try? NativeShortcutAction.decode($0.plist) }
        let sameLayout = previous?.map(\.identifier) == actions.map(\.identifier)
        let sourceOrder: [Int?]?
        if !sameLayout, identityOrder == nil, let previous = compiled,
           let edits = liveSourceEdits, edits.request == result.sourceRequest {
            sourceOrder = edits.identityOrder(from: previous, to: result)
                ?? Array(repeating: nil, count: actions.count)
        } else { sourceOrder = nil }
        let acceptedOrder = identityOrder ?? sourceOrder
        var identities: [Int: UUID] = [:]
        for action in actions {
            if let restored = restoredIdentities {
                identities[action.id] = restored[action.id]
            } else if let order = acceptedOrder, order.count == actions.count,
               action.id < order.count, let oldIndex = order[action.id] {
                identities[action.id] = actionIdentities[oldIndex] ?? UUID()
            } else if acceptedOrder == nil, sameLayout {
                identities[action.id] = actionIdentities[action.id] ?? UUID()
            } else {
                identities[action.id] = UUID()
            }
        }
        actionIdentities = identities
        selectedActionIDs = (restoredSelection ?? selectedActionIDs)
            .intersection(identities.values.map(\.uuidString))
        compiled = result
    }

    @MainActor
    private func rememberSourceAuthorization(_ edits: CherriLiveSourceEdits) {
        sourceEditAuthorizations.removeAll { $0.original.id == edits.original.id }
        sourceEditAuthorizations.append(edits)
        if sourceEditAuthorizations.count > 8 {
            sourceEditAuthorizations.removeFirst(sourceEditAuthorizations.count - 8)
        }
    }

    private var languageDocumentRegistration: CherriLanguageDocumentRegistration {
        .init(context: document.compileContext(fileURL: fileURL, assetRevision: projectAssets.revision),
              source: document.text)
    }

    private var editorPane: some View {
        CherriEditorView(
            text: $document.text,
            diagnostic: diagnostic,
            diagnostics: diagnostics,
            actions: actionCatalog,
            beginAction: { document.beginEditorAction() },
            acceptsAction: { request in
                let accepted = document.acceptsEditorAction(request)
#if DEBUG
                if !accepted {
                    CherriSourceSelectionTrace.record(.editorActionRejected,
                        flags: document.editorActionValidity(request))
                }
#endif
                return accepted
            },
            startupObservationID: document.startupObservationID,
            providerCatalog: actionsProviderCatalog,
            providerSession: actionsProviderSession,
            providerMode: languageMode.rawValue,
            providerTargetOS: actionsProviderTargetOS,
            providerNotice: currentProviderBuildIssue ?? actionsProviderNotice,
            providerSourceIsReady: actionsProviderSession.enabled && currentProviderBuildIssue == nil,
            providerIsBusy: isBusy,
            onProviderImport: importActionsProvider,
            onProviderActivate: { Task { await activateActionsProvider() } },
            onProviderDisable: {
                actionsProviderSession.disable()
                actionsProviderNotice = "Actions is disabled. The visible source has been preserved."
            },
            onProviderMessage: { actionsProviderNotice = $0 },
            nativeEditorDocumentID: document.sourceUndoSnapshot.documentID,
            nativeEditorIsPresented: displayMode.showsCode,
            languageDocumentOwner: languageDocumentOwner,
            onNativeEditor: { view, attached in
                sourceEditor.bind(view, attached: attached,
                    current: { document.sourceUndoSnapshot },
                    write: { document.text = $0 },
                    restored: invalidateRestoredSource)
            },
            onSourceEdit: { source, actionName in
                do { try sourceEditor.publish(source, actionName: actionName) }
                catch { diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1) }
            }
        )
#if DEBUG
        .environment(\.rp39LivePreview, livePreview)
#endif
    }

    private var previewPane: some View {
        VStack(spacing: 0) {
            if let compiled {
                // Keep the status row mounted at one height. Finishing a
                // compilation must not move the focused field or its scroll view.
                let pending = compiled.sourceRequest != currentBuildRequest
                Label(pending ? pendingPreviewText : NativePreviewControlText.text("Preview matches code"),
                      systemImage: pending
                        ? pendingPreviewIcon
                        : "checkmark.circle")
                    .font(.caption)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 12).padding(.vertical, 6)
                    .accessibilityIdentifier(pending ? "nativePreviewPendingSource" : "nativePreviewSynchronizedSource")
                NativeShortcutPreview(
                    compiled: compiled,
                    catalog: actionCatalog,
                    actionMetadataJSON: previewActionMetadataJSON,
                    isPresented: displayMode.showsPreview,
                    onEdit: { edit in
                        handlePreviewEdit(edit, rendered: compiled)
                    },
                    selectedActionIDs: $selectedActionIDs,
                    canEdit: previewCanEdit,
                    isCurrentSource: !pending && !isCompiling,
                    actionIdentities: actionIdentities,
                    scalarValues: liveSourceEdits?.scalarValues ?? [:],
                    onStructureEdit: { operation in
                        handleStructureEdit(operation, rendered: compiled)
                    },
                    onStructureWrap: { index, request in
                        try await handleStructureWrap(request, actionIndex: index, rendered: compiled)
                    },
                    onStructureSelectionWrap: { indices, request in
                        guard let first = indices.first else { throw NativeStructureError.unsupported }
                        return try await handleStructureWrap(request, actionIndex: first,
                                                             actionIndices: indices, rendered: compiled)
                    },
                    onCatalogInsert: { actionID, boundary in
                        try handleCatalogInsertion(actionID: actionID, boundary: boundary, rendered: compiled)
                    },
                    onSourceParameterEdit: { edit in
                        try handleSourceParameterEdit(edit, rendered: compiled)
                    }
                )
                // The document owns focus and draft identity. A compilation is
                // replaceable derived data, not a new editor instance.
                .id(document.sourceUndoSnapshot.documentID)
            } else {
                // A placeholder must not instantiate an invisible WKWebView.
                // The editor remains the same sibling when compiled data arrives.
                ContentUnavailableView(
                    "No Preview Yet",
                    systemImage: "wand.and.stars",
                    description: Text("Build the Cherri source to render the Shortcut preview.")
                )
                .allowsHitTesting(false)
            }

#if DEBUG
            // Explicit UI-test hooks, never part of the shipping workspace.
            if compiled != nil && CommandLine.arguments.contains("--uitesting") {
                HStack(spacing: 8) {
                    Button("Edit Preview Param") {
                        handleShowResultPreviewEdit()
                    }
                    .font(.caption)
                    .buttonStyle(.borderedProminent)
                    .accessibilityIdentifier("previewParamEditButton")

                    Button("Edit Invalid Param") {
                        handlePreviewEdit(.actionParameter(actionIndex: 99, key: "invalid", value: .string("ShouldReject")))
                    }
                    .font(.caption)
                    .buttonStyle(.bordered)
                    .accessibilityIdentifier("previewParamInvalidEditButton")
                }
                .padding(.horizontal, 10)
                .padding(.vertical, 4)
                .background(.bar)
            }
#endif
        }
    }

    private var shouldBuildLivePreview: Bool {
        livePreview || (historyRestoredRequest != currentBuildRequest
                        && (liveSourceEdits != nil || structuralValidation != nil))
    }

    private var pendingPreviewText: String {
        if diagnostic != nil {
            return NativePreviewControlText.text("Preview is from the last valid source")
        }
        return NativePreviewControlText.text(shouldBuildLivePreview || isCompiling
            ? "Updating preview…" : "Build to update preview")
    }

    private var pendingPreviewIcon: String {
        if diagnostic != nil { return "exclamationmark.triangle" }
        return shouldBuildLivePreview || isCompiling ? "arrow.triangle.2.circlepath" : "hammer"
    }

    @ViewBuilder
    private var statusBar: some View {
        HStack(spacing: 8) {
            if isApplyingPreviewEdit {
                ProgressView()
                    .controlSize(.small)
                Text("Syncing visual edit to Cherri…")
            } else if isImporting {
                ProgressView()
                    .controlSize(.small)
                Text("Decompiling Shortcut…")
            } else if isSigning {
                ProgressView()
                    .controlSize(.small)
                Text("Signing Shortcut…")
            } else if isCompiling {
                ProgressView()
                    .controlSize(.small)
                Text("Compiling…")
            } else if let diagnostic {
                Image(systemName: "xmark.circle.fill")
                    .foregroundStyle(.red)
                Text("\(diagnostic.message) (\(diagnostic.locationDescription))")
                    .accessibilityIdentifier("diagnosticStatusText")
                    .accessibilityValue(lastBuildOutcome)
                    .lineLimit(2)
            } else if let compiled, compiled.sourceRequest != currentBuildRequest {
                Image(systemName: pendingPreviewIcon)
                Text(pendingPreviewText)
                    .accessibilityIdentifier("pendingPreviewStatusText")
            } else if let compiled {
                Image(systemName: "checkmark.circle.fill")
                    .foregroundStyle(.green)
                Text(CherriWorkspaceStatus.compiledTitle(mode: compiled.actualMode, plist: compiled.plist))
                    .accessibilityIdentifier("compiledStatusText")
                    .accessibilityValue(lastBuildOutcome)
            } else if let issue = currentProviderBuildIssue {
                Text(issue).lineLimit(2)
                    .accessibilityIdentifier("actionsProviderBuildStatus")
            } else {
                Text("Ready")
                    .accessibilityIdentifier("readyStatusText")
            }

            Spacer()
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("statusBar")
        .font(.footnote)
        .padding(.horizontal, 12)
        .padding(.vertical, 7)
        .background(.bar)
    }

    private var fileDisplayName: String {
        fileURL?.deletingPathExtension().lastPathComponent ?? "Shortcut"
    }

    private struct ProviderLivePreviewIdentity: Equatable {
        let request: CherriLivePreviewRequest
        let generation: UInt64
    }

    private var actionsProviderTargetOS: String {
        let version = ProcessInfo.processInfo.operatingSystemVersion
        return "\(version.majorVersion).\(version.minorVersion).\(version.patchVersion)"
    }

    private var currentProviderBuildIssue: String? { providerBuildIssue(source: document.text) }

    private func providerBuildIssue(source: String) -> String? {
        guard actionsProviderSession.managedBlock != nil || ActionsProviderCatalog.hasManagedPrefix(source) else { return nil }
        guard let catalog = actionsProviderCatalog else { return "The Actions resource is required for this document's managed declarations." }
        return catalog.buildIssue(source: source, session: actionsProviderSession, mode: languageMode.rawValue,
                                  now: Date(), targetOS: actionsProviderTargetOS)
    }

    @MainActor
    private func importActionsProvider(_ data: Data) {
        do {
            let inventory = try ActionsProviderInventory.decode(data, now: Date(), targetOS: actionsProviderTargetOS)
            actionsProviderSession.importInventory(inventory)
            actionsProviderNotice = "Inventory imported. Explicitly enable Actions to add visible declarations."
        } catch {
            // Do not keep an earlier enabled record after a failed replacement.
            actionsProviderSession.rejectInventory()
            actionsProviderNotice = "The inventory is invalid, stale, or does not match this iOS target and Actions 4.0.1."
        }
    }

    @MainActor
    private func activateActionsProvider() async {
        guard !isBusy, !Task.isCancelled,
              let catalog = actionsProviderCatalog,
              let inventory = actionsProviderSession.inventory else { return }
        let request = document.beginEditorAction()
        let providerGeneration = actionsProviderSession.generation
        let mode = languageMode.rawValue
        let selectedFileURL = fileURL
        isActivatingActionsProvider = true
        defer { isActivatingActionsProvider = false }
        do {
            let installed = try await ActionsProviderActivation.prepare(
                catalog: catalog, inventory: inventory, source: request.source,
                mode: mode, targetOS: actionsProviderTargetOS, now: { Date() },
                prepareAssets: { try await projectAssets.prepare(fileURL: selectedFileURL) },
                currentRequest: { currentBuildRequest },
                isCurrent: {
                    document.acceptsEditorAction(request)
                        && providerGeneration == actionsProviderSession.generation
                        && mode == languageMode.rawValue && selectedFileURL == fileURL
                },
                compile: { buildRequest, signed in
                    try await CherriCompiler.compile(request: buildRequest, signed: signed)
                }
            )
            guard !Task.isCancelled, document.acceptsEditorAction(request),
                  providerGeneration == actionsProviderSession.generation,
                  mode == languageMode.rawValue, selectedFileURL == fileURL,
                  installed.request == currentBuildRequest else { return }
            try inventory.validate(now: Date(), targetOS: actionsProviderTargetOS)
            try sourceEditor.publish(installed.source, actionName: "Enable Actions")
            actionsProviderSession.activate(block: installed.block)
            actionsProviderNotice = "Actions is enabled. Place the caret after the visible declaration block to insert a supported call."
        } catch is CancellationError {
            return
        } catch {
            guard !Task.isCancelled, document.acceptsEditorAction(request),
                  providerGeneration == actionsProviderSession.generation,
                  mode == languageMode.rawValue, selectedFileURL == fileURL else { return }
            actionsProviderNotice = (error as? ActionsProviderFailure)?.message
                ?? (error as? CompilationDiagnostic)?.message
                ?? "The existing source could not be checked. No Actions declarations were inserted."
        }
    }

    @MainActor
    private func expireActionsProviderIfNeeded() {
        if actionsProviderSession.expireIfNeeded(now: Date(), targetOS: actionsProviderTargetOS) {
            actionsProviderNotice = "The Actions inventory expired. Import a fresh record and reactivate; source text is unchanged."
        }
    }

    @MainActor
    private func invalidateProviderResults() {
        guard actionsProviderSession.managedBlock != nil || ActionsProviderCatalog.hasManagedPrefix(document.text) else { return }
        buildRequestGeneration &+= 1
        previewEditGeneration += 1
        isApplyingPreviewEdit = false
        isCompiling = false
        isSigning = false
        compiled = nil
        signedURL = nil
        publishedBuildRequest = nil
        diagnostics = []
        diagnostic = nil
        lastBuildOutcome = ""
    }

    private var currentBuildRequest: CherriEditorBuildRequest {
        CherriEditorBuildRequest(
            source: document.text, mode: languageMode.rawValue, name: fileDisplayName,
            document: document.compileContext(fileURL: fileURL, assetRevision: projectAssets.revision)
        )
    }

    @MainActor
    private func formatSource() async {
        guard !isBusy, !Task.isCancelled else { return }
        let request = document.beginEditorAction()
        let providerGeneration = actionsProviderSession.generation
        let mode = languageMode.rawValue
        do {
            // The native formatter is canonical V2. Never reinterpret valid
            // Legacy source or rewrite it while leaving Legacy mode selected.
            try CherriCompiler.requireFormattingMode(mode)
            if let issue = providerBuildIssue(source: request.source) {
                throw ActionsProviderCatalog.failure(issue)
            }
            let parts = try actionsProviderCatalog?.formattingParts(
                source: request.source, session: actionsProviderSession, mode: mode,
                now: Date(), targetOS: actionsProviderTargetOS
            ) ?? (prefix: "", body: request.source)
            let formatted = parts.prefix + (try await CherriCompiler.format(source: parts.body, mode: mode))
            guard !Task.isCancelled, document.acceptsEditorAction(request),
                  providerGeneration == actionsProviderSession.generation,
                  mode == languageMode.rawValue,
                  providerBuildIssue(source: request.source) == nil else { return }
            guard !document.text.utf16.elementsEqual(formatted.utf16) else { return }
            try sourceEditor.publish(formatted, actionName: "Format Source")
            compiled = nil
            signedURL = nil
            diagnostic = nil
            diagnostics = []
        } catch let failure as CompilationDiagnostic {
            guard !Task.isCancelled, document.acceptsEditorAction(request),
                  providerGeneration == actionsProviderSession.generation,
                  mode == languageMode.rawValue else { return }
            diagnostic = failure
        } catch {
            guard !Task.isCancelled, document.acceptsEditorAction(request),
                  providerGeneration == actionsProviderSession.generation,
                  mode == languageMode.rawValue else { return }
            diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
        }
    }

    @MainActor
    private func build(signed: Bool, liveBuild: Bool = false) async {
        guard !Task.isCancelled, !isApplyingPreviewEdit, !isActivatingActionsProvider else { return }
        // A structural draft whose verification has not finished cannot be
        // submitted to signing. A successful ordinary Build clears this gate.
        guard !signed || structuralValidation == nil else { return }
        if let issue = sourceParameterDraftIssue {
            signedURL = nil
            diagnostic = issue
            diagnostics = [issue]
            publishedBuildRequest = currentBuildRequest
            return
        }
        if let issue = currentProviderBuildIssue {
            compiled = nil
            signedURL = nil
            diagnostic = CompilationDiagnostic(message: issue, line: 1, column: 1)
            return
        }
        historyRestoredRequest = nil
        let providerGeneration = actionsProviderSession.generation
        buildRequestGeneration += 1
        let generation = buildRequestGeneration
        // The same generation owns busy state during project preparation and
        // native compilation; an older operation cannot clear a newer one.
        isSigning = signed
        isCompiling = !signed
        lastBuildOutcome = ""
        defer {
            if generation == buildRequestGeneration {
                isSigning = false
                isCompiling = false
            }
        }

        // Capture after the actual observer/cache boundary is ready. A document
        // switch or cancellation during registration must not start an old build.
        do {
            try await projectAssets.prepare(fileURL: fileURL)
        } catch is CancellationError {
            // A changed document/observer generation is stale work, not a
            // compiler failure for whichever document is now selected.
            return
        } catch {
            guard !Task.isCancelled, generation == buildRequestGeneration,
                  providerGeneration == actionsProviderSession.generation,
                  currentProviderBuildIssue == nil else { return }
            let failure = error as? CompilationDiagnostic
                ?? CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
            compiled = nil
            signedURL = nil
            publishedBuildRequest = currentBuildRequest
            lastBuildOutcome = signed ? "Signing failed" : "Build failed"
            diagnostic = failure
            diagnostics = [failure]
            return
        }
        guard !Task.isCancelled, generation == buildRequestGeneration,
                  providerGeneration == actionsProviderSession.generation,
                  currentProviderBuildIssue == nil else { return }
        let request = currentBuildRequest

        do {
            let validation = structuralValidation.flatMap { $0.request == request ? $0 : nil }
            if let validation { try await validation.prepareVerification() }
            guard !Task.isCancelled, generation == buildRequestGeneration,
                  request == currentBuildRequest,
                  providerGeneration == actionsProviderSession.generation,
                  providerBuildIssue(source: request.source) == nil else { return }
            let result = try await CherriCompiler.compile(request: request, signed: signed)

            guard !Task.isCancelled, generation == buildRequestGeneration,
                  request == currentBuildRequest,
                  providerGeneration == actionsProviderSession.generation,
                  providerBuildIssue(source: request.source) == nil
            else { return }

            let restoredIdentities: [Int: UUID]?
            let restoredSelection: Set<String>?
            if let validation {
                let identities = try validation.identities(for: result,
                    documentID: document.sourceUndoSnapshot.documentID)
                restoredIdentities = identities
                restoredSelection = validation.selection(for: identities)
            } else {
                restoredIdentities = nil
                restoredSelection = nil
            }
            adoptCompilation(result, restoredIdentities: restoredIdentities, restoredSelection: restoredSelection)
            structuralValidation = nil
            liveSourceEdits = nil
            publishedBuildRequest = request
            lastBuildOutcome = signed ? "Signing succeeded" : "Build succeeded"
            diagnostic = nil
            diagnostics = []
            signedURL = nil
            await refreshActionCatalog()

            guard !Task.isCancelled, generation == buildRequestGeneration,
                  request == currentBuildRequest,
                  providerGeneration == actionsProviderSession.generation,
                  providerBuildIssue(source: request.source) == nil
            else { return }
            if let signedData = result.signedShortcut {
                signedURL = try writeSignedShortcut(signedData, name: result.name)
            }
        } catch let compilerError as CompilationDiagnostic {
            guard !Task.isCancelled, generation == buildRequestGeneration,
                  request == currentBuildRequest,
                  providerGeneration == actionsProviderSession.generation,
                  providerBuildIssue(source: request.source) == nil
            else { return }
            let analysis = try? await CherriNativeLanguageDocuments.shared.analyze(
                owner: languageDocumentOwner, source: request.source)
#if DEBUG
            await CherriEditorDeliveryObservation.shared?.afterRealAnalysis(
                analysis, request: request, generation: generation, liveBuild: liveBuild
            )
#endif
            guard !Task.isCancelled, generation == buildRequestGeneration,
                  request == currentBuildRequest,
                  providerGeneration == actionsProviderSession.generation,
                  providerBuildIssue(source: request.source) == nil
            else {
#if DEBUG
                CherriEditorDeliveryObservation.shared?.didDiscard(
                    request: request, generation: generation, liveBuild: liveBuild
                )
#endif
                return
            }

            publishedBuildRequest = request
            lastBuildOutcome = signed ? "Signing failed" : "Build failed"
            diagnostic = compilerError
            if let analysis, !analysis.valid && !analysis.diagnostics.isEmpty {
                diagnostics = analysis.diagnostics.map {
                    let startLine = $0.range.start.line + 1
                    let startCol = $0.range.start.character + 1
                    let endLine = $0.range.end.line + 1
                    let endCol = $0.range.end.character + 1
                    let len = (endLine == startLine && endCol > startCol) ? (endCol - startCol) : max(1, endCol - startCol)
                    return CompilationDiagnostic(
                        message: $0.message,
                        line: startLine,
                        column: startCol,
                        endLine: endLine,
                        endColumn: endCol,
                        length: len
                    )
                }
            } else {
                diagnostics = [compilerError]
            }
            signedURL = nil
#if DEBUG
            CherriEditorDeliveryObservation.shared?.didPublish(
                analysis, request: request, generation: generation, liveBuild: liveBuild
            )
#endif
        } catch {
            guard !Task.isCancelled, generation == buildRequestGeneration,
                  request == currentBuildRequest,
                  providerGeneration == actionsProviderSession.generation,
                  providerBuildIssue(source: request.source) == nil
            else { return }
            let diag = CompilationDiagnostic(
                message: error.localizedDescription,
                line: 1,
                column: 1
            )
            publishedBuildRequest = request
            lastBuildOutcome = signed ? "Signing failed" : "Build failed"
            diagnostic = diag
            diagnostics = [diag]
            signedURL = nil
        }
    }

    @MainActor
    private func refreshActionCatalog() async {
        if let actions = try? await CherriCompiler.actionCatalog() {
            actionCatalog = actions
            previewActionMetadataJSON = Self.previewMetadataJSON(from: actions, provider: actionsProviderCatalog)
        }
    }

    // Compact shared metadata for preview-shortcut's generic fallback path:
    // titles plus catalog-derived parameter label maps (plist key -> name)
    // let unknown/new actions render meaningful cards without a second
    // hand-maintained preview database.
    static func previewMetadataJSON(from actions: [CherriActionInfo], provider: ActionsProviderCatalog? = nil) -> String? {
        var metadata: [String: [String: Any]] = [:]
        for action in actions {
            guard let identifier = action.shortcutIdentifier,
                  let title = action.title,
                  !title.isEmpty else { continue }

            var parameterLabels: [String: String] = [:]
            for parameter in action.parameters ?? [] {
                if let key = parameter.key, !key.isEmpty {
                    parameterLabels[key] = parameter.name
                }
            }

            var entry: [String: Any] = ["title": title]
            if !parameterLabels.isEmpty {
                entry["params"] = parameterLabels
            }
            metadata[identifier] = entry
        }
        for action in provider?.actions ?? [] {
            if let identifier = action.shortcutActionIdentifier, metadata[identifier] == nil {
                // Provider titles are metadata only. No native parameter map is inferred.
                metadata[identifier] = ["title": action.title]
            }
        }
        guard !metadata.isEmpty,
              let data = try? JSONSerialization.data(withJSONObject: metadata) else { return nil }
        return String(data: data, encoding: .utf8)
    }

    @MainActor
    private func handleShowResultPreviewEdit() {
        guard let current = compiled,
              let index = current.previewSourceMap?.uniqueParameterIndex(
                actionIdentifier: "is.workflow.actions.showresult", wireKey: "Text"
              ) else {
            diagnostic = CompilationDiagnostic(message: "This preview has no unique editable Show Result parameter.", line: 1, column: 1)
            return
        }
        handlePreviewEdit(
            .actionParameter(actionIndex: index, key: "Text", value: .string("VisualParamUpdated")),
            rendered: current
        )
    }

    @MainActor
    private func handlePreviewEdit(_ edit: ShortcutPreviewEdit, rendered: CompiledShortcut? = nil) {
        guard !isBusy, currentProviderBuildIssue == nil, let current = compiled else { return }
        let original = rendered ?? current
        guard original.id == current.id else { return }
        do {
            let edits: CherriLiveSourceEdits
            if let pending = liveSourceEdits,
               pending.matches(compiled: original, request: currentBuildRequest) {
                edits = pending
            } else {
                guard original.sourceRequest == currentBuildRequest else {
                    throw CherriLiveSourceEdits.Failure.stale
                }
                edits = CherriLiveSourceEdits(original: original)
            }
            let updated = try edits.applying(edit, current: currentBuildRequest)
            guard updated.request != currentBuildRequest else { return }
            // No await separates validation, the document write, and the actual
            // CodeEditor text-storage update. Recompilation is derived work.
            try sourceEditor.publish(updated.request.source, actionName: "Edit Parameter")
            guard updated.request == currentBuildRequest else {
                throw CherriLiveSourceEdits.Failure.stale
            }
            previewEditGeneration += 1
            buildRequestGeneration += 1
            isCompiling = false
            historyRestoredRequest = nil
            liveSourceEdits = updated
            if sourceBeforePreviewEdits == nil { sourceBeforePreviewEdits = original.sourceRequest.source }
            signedURL = nil
            diagnostic = nil
            diagnostics = []
            publishedBuildRequest = nil
            lastBuildOutcome = ""
        } catch {
            diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
        }
    }

    @MainActor
    private func handleSourceParameterEdit(_ edit: NativeSourceParameterEdit, rendered: CompiledShortcut) throws -> Bool {
        guard !isBusy, currentProviderBuildIssue == nil, compiled != nil else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        let edits: CherriLiveSourceEdits
        if let pending = liveSourceEdits, pending.original.id == edit.compilationID,
           pending.request == currentBuildRequest {
            edits = pending
        } else if edit.compilationID == rendered.id, rendered.sourceRequest == currentBuildRequest {
            edits = CherriLiveSourceEdits(original: rendered)
        } else if let authorized = sourceEditAuthorizations.last(where: {
            $0.original.id == edit.compilationID && $0.request == currentBuildRequest
        }) {
            // An open sheet retains its original source ranges across derived
            // rebuilds. Only this exact accepted source revision may resume it.
            edits = authorized
        } else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        let updated = try edits.applying(edit, current: currentBuildRequest, catalog: actionCatalog)
        guard updated.request != currentBuildRequest else { return false }
        try sourceEditor.publish(updated.request.source, actionName: "Edit Parameter",
                                 coalescingID: edit.undoGroupID)
        guard updated.request == currentBuildRequest else {
            throw CherriLiveSourceEdits.Failure.stale
        }
        previewEditGeneration += 1
        buildRequestGeneration += 1
        isCompiling = false
        historyRestoredRequest = nil
        liveSourceEdits = updated
        if sourceBeforePreviewEdits == nil { sourceBeforePreviewEdits = edits.original.sourceRequest.source }
        signedURL = nil
        diagnostic = sourceParameterDraftIssue
        diagnostics = diagnostic.map { [$0] } ?? []
        publishedBuildRequest = diagnostic == nil ? nil : currentBuildRequest
        lastBuildOutcome = ""
        return true
    }

    @MainActor
    private func handleStructureEdit(_ operation: NativeStructureOperation, rendered: CompiledShortcut) {
        guard !isBusy, currentProviderBuildIssue == nil, let current = compiled else { return }
        guard current.id == rendered.id, rendered.sourceRequest == currentBuildRequest else {
            diagnostic = CompilationDiagnostic(message: NativeStructureError.stale.localizedDescription, line: 1, column: 1)
            return
        }
        do {
            let plan = try NativeShortcutStructureEditor(compiled: rendered).plan(operation)
            guard let source = plan.source else { throw NativeStructureError.unsafeSource }
            _ = try publishStructureEdit(source, rendered: rendered, actionName: "Edit Actions",
                identityOrder: { _ in plan.identityOrder }, verify: plan.verify)
        } catch {
            diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
        }
    }

    @MainActor
    private func handleCatalogInsertion(actionID: String, boundary: NativeStructureInsertionBoundary,
                                        rendered: CompiledShortcut) throws -> Bool {
        guard !isBusy, currentProviderBuildIssue == nil, let current = compiled,
              current.id == rendered.id, rendered.sourceRequest == currentBuildRequest else {
            throw NativeStructureError.stale
        }
        // Resolve the payload against this document's full current catalog. The
        // drag provider never supplies source or substitutes a library catalog.
        let matches = actionCatalog.filter { $0.id == actionID }
        guard matches.count == 1, let action = matches.first else { throw NativeStructureError.unsupported }
        let plan = try NativeShortcutStructureEditor(compiled: rendered)
            .planInsertion(action.insertionSnippet, boundary: boundary)
        return try publishStructureEdit(plan.source, rendered: rendered,
            actionName: NativeInteractionText.text("Add Action"),
            identityOrder: plan.identityOrder(for:), verify: plan.verify)
    }

    /// One publication/history path for existing source-mapped edits and shared
    /// catalog insertion. Source is visible immediately; derived graph adoption
    /// still requires the original compiler and a current, verified transaction.
    @MainActor
    @discardableResult
    private func publishStructureEdit(_ source: String, rendered: CompiledShortcut, actionName: String,
                                      prepareVerification: @escaping @MainActor () async throws -> Void = {},
                                      identityOrder: @escaping (Data) throws -> [Int?],
                                      verify: @escaping (Data) throws -> Void) throws -> Bool {
        guard let revision = try publishSourceWithIdentityHistory(source, rendered: rendered,
            actionName: actionName, prepareVerification: prepareVerification,
            identityOrder: identityOrder, verify: verify) else { return false }
        historyRestoredRequest = nil
        let request = currentBuildRequest
        structuralValidation = revision
        previewEditGeneration += 1
        buildRequestGeneration += 1
        let generation = previewEditGeneration
        let buildGeneration = buildRequestGeneration
        liveSourceEdits = nil
        isApplyingPreviewEdit = true
        isCompiling = false
        signedURL = nil
        diagnostic = nil
        diagnostics = []
        publishedBuildRequest = nil
        if sourceBeforePreviewEdits == nil { sourceBeforePreviewEdits = rendered.sourceRequest.source }
        Task { @MainActor in
            defer {
                if generation == previewEditGeneration { isApplyingPreviewEdit = false }
            }
            func isCurrent() -> Bool {
                !Task.isCancelled && generation == previewEditGeneration
                    && buildGeneration == buildRequestGeneration
                    && request == currentBuildRequest && currentProviderBuildIssue == nil
            }
            do {
                try await revision.prepareVerification()
                guard isCurrent() else { return }
                let rebuilt = try await CherriCompiler.compile(request: request)
                guard isCurrent() else { return }
                guard rebuilt.sourceRequest == request, rebuilt.actualMode == rendered.actualMode else {
                    throw NativeStructureError.stale
                }
                let identities = try revision.identities(for: rebuilt,
                    documentID: document.sourceUndoSnapshot.documentID)
                guard isCurrent() else { return }
                adoptCompilation(rebuilt, restoredIdentities: identities,
                    restoredSelection: revision.selection(for: identities))
                structuralValidation = nil
                publishedBuildRequest = request
                lastBuildOutcome = "Build succeeded"
                await refreshActionCatalog()
            } catch {
                guard isCurrent() else { return }
                // Retain an invalid authored draft and its undo transaction.
                diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
                diagnostics = [diagnostic!]
                publishedBuildRequest = request
                lastBuildOutcome = "Build failed"
            }
        }
        return true
    }

    @MainActor
    private func publishSourceWithIdentityHistory(_ source: String, rendered: CompiledShortcut,
                                                 actionName: String,
                                                 prepareVerification: @escaping @MainActor () async throws -> Void = {},
                                                 identityOrder: @escaping (Data) throws -> [Int?],
                                                 verify: @escaping (Data) throws -> Void) throws -> CherriActionIdentityRevision? {
        let snapshot = document.sourceUndoSnapshot
        guard snapshot.source.utf8.elementsEqual(rendered.sourceRequest.source.utf8),
              rendered.sourceRequest == currentBuildRequest else { throw NativeStructureError.stale }
        let change = try CherriActionIdentityChange(documentID: snapshot.documentID,
            original: rendered, identities: actionIdentities, selectedActionIDs: selectedActionIDs,
            updatedRequest: rendered.sourceRequest.replacingSource(source),
            prepareVerification: prepareVerification, identityOrder: identityOrder, verify: verify)
        let published = try sourceEditor.publish(source, actionName: actionName, historyRestored: { restored in
            guard document.sourceUndoSnapshot.matches(restored) else { return }
            restoredActionIdentityRevision = change.revision(restoring: restored)
        })
        return published ? change.after : nil
    }

    @MainActor
    private func handleStructureWrap(_ request: NativeStructureWrapRequest, actionIndex: Int,
                                     actionIndices: [Int]? = nil, rendered: CompiledShortcut) async throws -> Bool {
        guard !isBusy, currentProviderBuildIssue == nil, let current = compiled,
              current.id == rendered.id, rendered.sourceRequest == currentBuildRequest else {
            throw NativeStructureError.stale
        }
        let prepared = try request.prepareSource(actionIndex: actionIndex, actionIndices: actionIndices,
                                                 original: rendered)
        return try publishStructureEdit(prepared.source, rendered: rendered,
            actionName: NativeStructureWrapText.text("Wrap"),
            prepareVerification: prepared.prepareVerification,
            identityOrder: prepared.identityOrder(for:), verify: prepared.verify)
    }

    @MainActor
    private func previewEditIsCurrent(_ transaction: CherriPreviewEditTransaction) -> Bool {
        !isImporting && currentProviderBuildIssue == nil && transaction.matches(
            compiled: compiled, request: currentBuildRequest,
            buildGeneration: buildRequestGeneration, editGeneration: previewEditGeneration
        )
    }

    @MainActor
    private func restoreSourceBeforePreviewEdits() {
        guard let source = sourceBeforePreviewEdits else { return }
        do {
            try sourceEditor.publish(source, actionName: "Restore Source")
            invalidateRestoredSource()
        } catch {
            diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
        }
    }

    @MainActor
    private func invalidateRestoredSource() {
        historyRestoredRequest = currentBuildRequest
        previewEditGeneration += 1
        buildRequestGeneration += 1
        isApplyingPreviewEdit = false
        isCompiling = false
        isSigning = false
        sourceBeforePreviewEdits = nil
        // Only this callback follows a completed, verified source-history
        // restoration. Ordinary code edits never reactivate an older map.
        // Restore authorization synchronously so Undo followed by immediate
        // typing does not wait for a compiler result or lose the next character.
        let identityRevision = restoredActionIdentityRevision
        restoredActionIdentityRevision = nil
        if let identityRevision {
            structuralValidation = identityRevision.restoringVerifiedHistory(currentBuildRequest,
                documentID: document.sourceUndoSnapshot.documentID)
            liveSourceEdits = nil
            if structuralValidation == nil {
                // Source Undo remains valid when mode/assets/URI changed, but
                // an unverified old identity must never select a positional peer.
                actionIdentities = [:]
            }
        } else {
            if let edits = liveSourceEdits { rememberSourceAuthorization(edits) }
            let restored = sourceEditAuthorizations.reversed().lazy.compactMap {
                $0.restoringVerifiedHistory(currentBuildRequest)
            }.first
            if let restored {
                adoptCompilation(restored.original)
                liveSourceEdits = restored
            } else {
                liveSourceEdits = nil
            }
            structuralValidation = nil
        }
        diagnostic = nil
        diagnostics = []
        signedURL = nil
        publishedBuildRequest = nil
        lastBuildOutcome = ""
    }

    @MainActor
    private func importShortcutPlist(from url: URL) async {
        guard !isImporting else { return }
        let request = document.beginEditorAction()
        let previousMode = languageMode
        let importedMode: CherriLanguageMode = previousMode == .upstream24 ? .v2 : previousMode
        shortcutImportError = nil
        isImporting = true
        defer { isImporting = false }

        let accessed = url.startAccessingSecurityScopedResource()
        defer {
            if accessed {
                url.stopAccessingSecurityScopedResource()
            }
        }

        let data: Data
        do {
            data = try Data(contentsOf: url)
        } catch {
            showShortcutReadError(error)
            return
        }

        if data.starts(with: "AEA1".utf8) {
            shortcutImportError = ShortcutImportFailure(message: NativePreviewControlText.text(
                "This Apple Shortcut is signed. Choose an unsigned Shortcut plist or JSON file."))
            return
        }

        let source: String
        do {
            let name = url.deletingPathExtension().lastPathComponent
            source = try await CherriCompiler.decompile(
                plist: data, name: name, forWorkspaceV2: importedMode != .legacy)
        } catch {
            guard !Task.isCancelled, document.acceptsEditorAction(request) else { return }
            let detail = (error as? CompilationDiagnostic)?.message ?? error.localizedDescription
            let help = detail == "This property list does not contain an Apple Shortcuts workflow."
                ? "This plist has no Shortcut actions list. Choose an unsigned Shortcut plist or JSON file."
                : "Choose an unsigned Shortcut plist or JSON file."
            shortcutImportError = ShortcutImportFailure(message: NativePreviewControlText.text(help), details: detail)
            return
        }

        guard !Task.isCancelled, document.acceptsEditorAction(request), languageMode == previousMode else { return }
        do {
            let before = document.sourceUndoSnapshot
            try sourceEditor.publish(source, actionName: "Import Shortcut", historyRestored: { restored in
                guard previousMode != importedMode else { return }
                languageMode = restored.matches(before) ? previousMode : importedMode
            })
            languageMode = importedMode
            compiled = nil
            diagnostic = nil
            signedURL = nil
            sourceBeforePreviewEdits = nil
            selectDisplayMode(.code)
            await refreshActionCatalog()
        } catch {
            let help = NativePreviewControlText.text("Couldn’t add the imported shortcut to this document.")
            shortcutImportError = ShortcutImportFailure(message: help, details: error.localizedDescription)
        }
    }

    private func showShortcutReadError(_ error: Error) {
        let cocoaError = error as NSError
        guard !(cocoaError.domain == NSCocoaErrorDomain && cocoaError.code == NSUserCancelledError) else { return }
        let help = NativePreviewControlText.text("Choose a readable Shortcut file in Files and try again.")
        shortcutImportError = ShortcutImportFailure(message: help, details: error.localizedDescription)
    }

    private func writeSignedShortcut(_ data: Data, name: String) throws -> URL {
        let directory = FileManager.default.temporaryDirectory
            .appendingPathComponent("CherriExports", isDirectory: true)
        try FileManager.default.createDirectory(
            at: directory,
            withIntermediateDirectories: true
        )

        let safeName = name
            .replacingOccurrences(of: "/", with: "-")
            .replacingOccurrences(of: ":", with: "-")
        let url = directory.appendingPathComponent(safeName).appendingPathExtension("shortcut")
        try data.write(to: url, options: .atomic)
        return url
    }
}
