import SwiftUI
import UIKit
import UniformTypeIdentifiers

enum CherriLanguageMode: String, CaseIterable, Identifiable {
    case v2 = "v2"
    case legacy = "legacy"
    case auto = "auto"

    var id: Self { self }
}

private enum WorkspacePane: String, CaseIterable, Identifiable {
    case code = "Code"
    case preview = "Preview"

    var id: Self { self }
}

/// Ends input only in the window containing the departing compact pane.
private struct WorkspacePaneInputBoundary: UIViewRepresentable {
    let pane: WorkspacePane

    final class Coordinator {
        var previousPane: WorkspacePane
        init(pane: WorkspacePane) { previousPane = pane }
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
        guard context.coordinator.previousPane != pane else { return }
        _ = view.window?.endEditing(true)
    }
}

struct WorkspaceView: View {
    @Binding var document: CherriDocument
    let fileURL: URL?

    @Environment(\.horizontalSizeClass) private var horizontalSizeClass
    @Environment(\.scenePhase) private var scenePhase
    @StateObject private var projectAssets = CherriProjectAssetObserver()
    @AppStorage("Cherri.livePreview") private var livePreview = true

    @State private var languageMode: CherriLanguageMode = .v2
    @State private var selectedPane: WorkspacePane = .code
    @State private var compiled: CompiledShortcut?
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
    @State private var showDocumentation = false

    var body: some View {
        let _ = CherriStartupLifecycleObserver.shared?.record(.workspaceBody, documentID: document.startupObservationID)
        VStack(spacing: 0) {
            if horizontalSizeClass == .regular {
                HStack(spacing: 0) {
                    editorPane
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                    Divider()
                    previewPane
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                }
            } else {
                Picker("Workspace", selection: $selectedPane) {
                    ForEach(WorkspacePane.allCases) { pane in
                        Text(pane.rawValue).tag(pane)
                    }
                }
                .pickerStyle(.segmented)
                .padding(.horizontal)
                .padding(.vertical, 8)

                // Keep the native editor and any compiled preview alive across
                // compact pane changes, including their selection and render state.
                ZStack {
                    editorPane
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                        .opacity(selectedPane == .code ? 1 : 0)
                        .allowsHitTesting(selectedPane == .code)
                        .accessibilityHidden(selectedPane != .code)

                    previewPane
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                        .opacity(selectedPane == .preview ? 1 : 0)
                        .allowsHitTesting(selectedPane == .preview)
                        .accessibilityHidden(selectedPane != .preview)
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background {
                    WorkspacePaneInputBoundary(pane: selectedPane)
                        .frame(width: 0, height: 0)
                        .allowsHitTesting(false)
                        .accessibilityHidden(true)
                }
            }

            statusBar
        }
        .onAppear {
            CherriStartupLifecycleObserver.shared?.record(.workspaceAppeared, documentID: document.startupObservationID)
            projectAssets.activate(fileURL: fileURL)
        }
        .onDisappear { projectAssets.stop() }
        .onChange(of: fileURL) { _, url in projectAssets.activate(fileURL: url) }
        .onChange(of: scenePhase) { _, phase in
            if phase == .background { projectAssets.stop() }
            if phase == .active { projectAssets.activate(fileURL: fileURL) }
        }
        .toolbar {
            ToolbarItemGroup(placement: .topBarTrailing) {
                Button {
                    Task { await build(signed: false) }
                } label: {
                    Label("Build", systemImage: "hammer.fill")
                }
                .accessibilityIdentifier("buildButton")
                .disabled(isBusy)

                Button {
                    showSigningConfirmation = true
                } label: {
                    Label("Sign", systemImage: "checkmark.seal.fill")
                }
                .accessibilityIdentifier("signButton")
                .disabled(isBusy)

                if let signedURL {
                    ShareLink(item: signedURL) {
                        Label("Share", systemImage: "square.and.arrow.up")
                    }
                    .accessibilityIdentifier("shareSignedShortcutButton")
                }

                Menu {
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

                    if sourceBeforePreviewEdits != nil {
                        Button {
                            restoreSourceBeforePreviewEdits()
                        } label: {
                            Label("Restore Source Before Visual Edits", systemImage: "arrow.uturn.backward")
                        }
                    }

                    Button {
                        Task { await formatSource() }
                    } label: {
                        Label("Format Source", systemImage: "text.alignleft")
                    }
                    .accessibilityIdentifier("formatSourceButton")
                    .disabled(isBusy)

                    Divider()
                    Toggle("Live Preview", isOn: $livePreview)
                        .accessibilityIdentifier("livePreviewToggle")
                } label: {
                    Label("Options", systemImage: "ellipsis.circle")
                }
                .accessibilityIdentifier("workspaceOptionsButton")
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
                diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
            }
        }
        .onChange(of: currentBuildRequest) { _, request in
            // Results describe one exact UTF-16 source, mode and name even when
            // live preview is disabled. A visual edit may already have published
            // a rebuilt result for this new request; preserve that matching result.
            if compiled?.sourceRequest != request {
                compiled = nil
                signedURL = nil
            }
            if publishedBuildRequest != request {
                diagnostic = nil
                diagnostics = []
                lastBuildOutcome = ""
                publishedBuildRequest = nil
            }
        }
        .task(id: CherriLivePreviewRequest(request: currentBuildRequest, isApplyingPreviewEdit: isApplyingPreviewEdit)) {
            guard livePreview, !isImporting, !isApplyingPreviewEdit else { return }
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
            try? await Task.sleep(for: .milliseconds(650))
            guard !Task.isCancelled else { return }
            await build(signed: false, liveBuild: true)
        }
    }

    private var isBusy: Bool {
        isCompiling || isSigning || isImporting || isApplyingPreviewEdit
    }

    private var editorPane: some View {
        CherriEditorView(
            text: $document.text,
            diagnostic: diagnostic,
            diagnostics: diagnostics,
            actions: actionCatalog,
            beginAction: { document.beginEditorAction() },
            acceptsAction: { document.acceptsEditorAction($0) },
            startupObservationID: document.startupObservationID
        )
#if DEBUG
        .environment(\.rp39LivePreview, livePreview)
#endif
    }

    private var previewPane: some View {
        VStack(spacing: 0) {
            if let compiled {
                NativeShortcutPreview(
                    compiled: compiled,
                    catalog: actionCatalog,
                    onEdit: { edit in
                        Task { @MainActor in
                            handlePreviewEdit(edit, rendered: compiled)
                        }
                    },
                    onStructureEdit: { operation in
                        handleStructureEdit(operation, rendered: compiled)
                    },
                    onSourceParameterEdit: { edit in
                        try await handleSourceParameterEdit(edit, rendered: compiled)
                    }
                )
                .allowsHitTesting(!isBusy)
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
            } else if let compiled {
                Image(systemName: "checkmark.circle.fill")
                    .foregroundStyle(.green)
                Text(CherriWorkspaceStatus.compiledTitle(mode: compiled.actualMode, plist: compiled.plist))
                    .accessibilityIdentifier("compiledStatusText")
                    .accessibilityValue(lastBuildOutcome)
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
        do {
            let formatted = try await CherriCompiler.format(source: request.source)
            guard !Task.isCancelled, document.acceptsEditorAction(request) else { return }
            guard !document.text.utf16.elementsEqual(formatted.utf16) else { return }
            document.text = formatted
            compiled = nil
            signedURL = nil
            diagnostic = nil
            diagnostics = []
        } catch let failure as CompilationDiagnostic {
            guard !Task.isCancelled, document.acceptsEditorAction(request) else { return }
            diagnostic = failure
        } catch {
            guard !Task.isCancelled, document.acceptsEditorAction(request) else { return }
            diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
        }
    }

    @MainActor
    private func build(signed: Bool, liveBuild: Bool = false) async {
        guard !Task.isCancelled, !isApplyingPreviewEdit else { return }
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
            guard !Task.isCancelled, generation == buildRequestGeneration else { return }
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
        guard !Task.isCancelled, generation == buildRequestGeneration else { return }
        let request = currentBuildRequest

        do {
            let result = try await CherriCompiler.compile(request: request, signed: signed)

            guard !Task.isCancelled, generation == buildRequestGeneration,
                  request == currentBuildRequest
            else { return }

            compiled = result
            publishedBuildRequest = request
            lastBuildOutcome = signed ? "Signing succeeded" : "Build succeeded"
            diagnostic = nil
            diagnostics = []
            signedURL = nil
            await refreshActionCatalog()

            guard !Task.isCancelled, generation == buildRequestGeneration,
                  request == currentBuildRequest
            else { return }
            if let signedData = result.signedShortcut {
                signedURL = try writeSignedShortcut(signedData, name: result.name)
            }
        } catch let compilerError as CompilationDiagnostic {
            guard !Task.isCancelled, generation == buildRequestGeneration,
                  request == currentBuildRequest
            else { return }
            let analysis = try? await CherriCompiler.analyze(source: request.source)
#if DEBUG
            await CherriEditorDeliveryObservation.shared?.afterRealAnalysis(
                analysis, request: request, generation: generation, liveBuild: liveBuild
            )
#endif
            guard !Task.isCancelled, generation == buildRequestGeneration,
                  request == currentBuildRequest
            else {
#if DEBUG
                CherriEditorDeliveryObservation.shared?.didDiscard(
                    request: request, generation: generation, liveBuild: liveBuild
                )
#endif
                return
            }

            compiled = nil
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
                  request == currentBuildRequest
            else { return }
            let diag = CompilationDiagnostic(
                message: error.localizedDescription,
                line: 1,
                column: 1
            )
            compiled = nil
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
            previewActionMetadataJSON = Self.previewMetadataJSON(from: actions)
        }
    }

    // Compact shared metadata for preview-shortcut's generic fallback path:
    // titles plus catalog-derived parameter label maps (plist key -> name)
    // let unknown/new actions render meaningful cards without a second
    // hand-maintained preview database.
    static func previewMetadataJSON(from actions: [CherriActionInfo]) -> String? {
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
        guard !isBusy, let current = compiled else { return }
        let original = rendered ?? current
        guard original.id == current.id, original.sourceRequest == currentBuildRequest else {
            diagnostic = CompilationDiagnostic(message: "The preview is out of date. Build the current source before editing it.", line: 1, column: 1)
            return
        }

        previewEditGeneration += 1
        buildRequestGeneration += 1
        let transaction = CherriPreviewEditTransaction(
            original: original, buildGeneration: buildRequestGeneration, editGeneration: previewEditGeneration
        )
        // Claim the edit before scheduling work. The old source, plist and
        // signed export remain committed while mapping/rebuilding is in flight.
        isApplyingPreviewEdit = true
        Task { @MainActor in
            await syncPreviewEditToSource(edit, transaction: transaction)
        }
    }

    @MainActor
    private func handleSourceParameterEdit(_ edit: NativeSourceParameterEdit, rendered: CompiledShortcut) async throws -> Bool {
        guard !isBusy, let current = compiled, current.id == rendered.id,
              rendered.sourceRequest == currentBuildRequest else {
            throw NativeSourceExpressionIndex.Failure.stale
        }
        previewEditGeneration += 1
        buildRequestGeneration += 1
        let transaction = CherriPreviewEditTransaction(
            original: rendered, buildGeneration: buildRequestGeneration, editGeneration: previewEditGeneration
        )
        isApplyingPreviewEdit = true
        defer {
            if transaction.editGeneration == previewEditGeneration { isApplyingPreviewEdit = false }
        }
        return try await NativeSourceParameterTransaction.apply(
            edit, transaction: transaction, catalog: actionCatalog,
            compile: { try await CherriCompiler.compile(request: $0) },
            isCurrent: { previewEditIsCurrent(transaction) },
            publish: { source, rebuilt in
                if sourceBeforePreviewEdits == nil { sourceBeforePreviewEdits = rendered.sourceRequest.source }
                document.text = source
                compiled = rebuilt
                diagnostic = nil
                diagnostics = []
                signedURL = nil
                publishedBuildRequest = rebuilt.sourceRequest
                lastBuildOutcome = "Build succeeded"
            }
        )
    }

    @MainActor
    private func handleStructureEdit(_ operation: NativeStructureOperation, rendered: CompiledShortcut) {
        guard !isBusy, let current = compiled else { return }
        guard current.id == rendered.id, rendered.sourceRequest == currentBuildRequest else {
            diagnostic = CompilationDiagnostic(message: NativeStructureError.stale.localizedDescription, line: 1, column: 1)
            return
        }
        previewEditGeneration += 1
        buildRequestGeneration += 1
        let transaction = CherriPreviewEditTransaction(
            original: rendered, buildGeneration: buildRequestGeneration, editGeneration: previewEditGeneration
        )
        isApplyingPreviewEdit = true
        Task { @MainActor in
            defer {
                if transaction.editGeneration == previewEditGeneration {
                    isApplyingPreviewEdit = false
                }
            }
            do {
                let published = try await NativeShortcutStructureEditor.apply(
                    operation, transaction: transaction, operations: .live,
                    isCurrent: { previewEditIsCurrent(transaction) },
                    publish: { source, rebuilt in
                        if sourceBeforePreviewEdits == nil {
                            sourceBeforePreviewEdits = rendered.sourceRequest.source
                        }
                        document.text = source
                        compiled = rebuilt
                        diagnostic = nil
                        diagnostics = []
                        signedURL = nil
                        publishedBuildRequest = rebuilt.sourceRequest
                        lastBuildOutcome = "Build succeeded"
                    }
                )
                if published { await refreshActionCatalog() }
            } catch {
                guard !Task.isCancelled, previewEditIsCurrent(transaction) else { return }
                diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
            }
        }
    }

    @MainActor
    private func previewEditIsCurrent(_ transaction: CherriPreviewEditTransaction) -> Bool {
        !isImporting && transaction.matches(
            compiled: compiled, request: currentBuildRequest,
            buildGeneration: buildRequestGeneration, editGeneration: previewEditGeneration
        )
    }

    @MainActor
    private func syncPreviewEditToSource(_ edit: ShortcutPreviewEdit, transaction: CherriPreviewEditTransaction) async {
        defer {
            if transaction.editGeneration == previewEditGeneration {
                isApplyingPreviewEdit = false
            }
        }

        do {
            let published = try await transaction.perform(
                edit, operations: .live,
                isCurrent: { previewEditIsCurrent(transaction) },
                publish: { source, rebuilt in
                    // This synchronous MainActor block is the only publication.
                    if sourceBeforePreviewEdits == nil {
                        sourceBeforePreviewEdits = transaction.original.sourceRequest.source
                    }
                    document.text = source
                    compiled = rebuilt
                    diagnostic = nil
                    diagnostics = []
                    signedURL = nil
                }
            )
            if published { await refreshActionCatalog() }
        } catch let compilerError as CompilationDiagnostic {
            guard !Task.isCancelled, previewEditIsCurrent(transaction) else { return }
            diagnostic = compilerError
        } catch {
            guard !Task.isCancelled, previewEditIsCurrent(transaction) else { return }
            diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
        }
    }

    @MainActor
    private func restoreSourceBeforePreviewEdits() {
        guard let source = sourceBeforePreviewEdits else { return }
        previewEditGeneration += 1
        isApplyingPreviewEdit = false
        sourceBeforePreviewEdits = nil
        document.text = source
        compiled = nil
        diagnostic = nil
        signedURL = nil
    }

    @MainActor
    private func importShortcutPlist(from url: URL) async {
        isImporting = true
        defer { isImporting = false }

        let accessed = url.startAccessingSecurityScopedResource()
        defer {
            if accessed {
                url.stopAccessingSecurityScopedResource()
            }
        }

        do {
            let data = try Data(contentsOf: url)
            let name = url.deletingPathExtension().lastPathComponent
            let source = try await CherriCompiler.decompile(plist: data, name: name)

            document.text = source
            compiled = nil
            diagnostic = nil
            signedURL = nil
            sourceBeforePreviewEdits = nil
            selectedPane = .code
            await refreshActionCatalog()
        } catch let compilerError as CompilationDiagnostic {
            diagnostic = compilerError
        } catch {
            diagnostic = CompilationDiagnostic(message: error.localizedDescription, line: 1, column: 1)
        }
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
