import CodeEditorView
import Foundation
import LanguageSupport
import SwiftUI
import UIKit

struct CherriEditorView: View {
    @Binding var text: String
    let diagnostic: CompilationDiagnostic?
    var diagnostics: [CompilationDiagnostic] = []
    let actions: [CherriActionInfo]
    let beginAction: () -> CherriEditorActionRequest
    let acceptsAction: (CherriEditorActionRequest) -> Bool
    var startupObservationID: String? = nil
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
    var onProviderMessage: ((String) -> Void)? = nil
    var nativeEditorDocumentID: UUID? = nil
    var nativeEditorIsPresented = true
    var languageDocumentOwner: UUID? = nil
    var onNativeEditorResolved: ((UITextView) -> Void)? = nil
    var onNativeEditor: (@MainActor (UITextView, Bool) -> Void)? = nil
    var onSourceEdit: ((String, String) -> Void)? = nil

    @ObservedObject private var languageDocuments = CherriNativeLanguageDocuments.shared
    @Environment(\.colorScheme) private var colorScheme
    @State private var editPosition = CodeEditor.Position()
    @State private var messages: Set<TextLocated<Message>> = []
    @State private var showActionPalette = false
    @State private var pendingPaletteAction: CherriActionInfo?
    @State private var pendingProviderAction: ActionsProviderCatalog.Action?
    @State private var paletteProviderGeneration: UInt64 = 0
    @State private var paletteProviderMode = "v2"
    @State private var completedProviderGeneration: UInt64 = 0
    @State private var paletteInsertionRange: NSRange?
    @State private var paletteCompletionContext: CompletionContext?
    @State private var paletteInsertionSource: String?
    @State private var contextualCompletions: [CherriCompletionItem] = []
    @State private var completedRequest: CherriCompletionRequest?
    @State private var completedLanguageLookup: CherriNativeEditorLookup?
    @State private var importedDefinition: CherriReferenceTarget?
    @State private var languageFailure: String?
    @State private var hoverText: String?
    @State private var signatureText: String?
    @State private var definitionText: String?
    @State private var definitionNavigation: CherriSourceNavigation?
    @State private var definitionAuthorization: DefinitionAuthorization?

    private struct DefinitionAuthorization {
        let navigationID: UUID
        let action: CherriEditorActionRequest
        let lookup: CherriNativeEditorLookup
    }
    @State private var referenceSearch: CherriReferenceSearch?
    @State private var referenceAction: CherriEditorActionRequest?
    @State private var pendingReferenceSelection: (search: CherriReferenceSearch, target: CherriReferenceTarget)?
    @State private var isFindingReferences = false
    @State private var showRenameAlert = false
    @State private var showClearConfirmation = false
    @State private var renameNewName = ""
    @State private var renameCapability: CherriNativeEditorLookup?
    @State private var renameRequest: CherriEditorActionRequest?

    var body: some View {
        let _ = CherriStartupLifecycleObserver.shared?.record(.editorBody, documentID: startupObservationID)
        let navigation = renderedDefinitionNavigation
        let selectionDelivery = CherriSourceSelectionDelivery(
            navigation: navigation, source: text,
            selection: editPosition.selections.first, owner: nativeNavigationOwner)
        VStack(spacing: 0) {
            if !diagnostics.isEmpty {
                diagnosticsBanner
            }
            if let hover = hoverText {
                HStack {
                    Text(hover)
                        .font(.caption)
                        .accessibilityIdentifier("hoverContent")
                    Spacer()
                    Button("Dismiss") { hoverText = nil }
                        .font(.caption2)
                        .accessibilityIdentifier("dismissHoverButton")
                }
                .padding(.horizontal, 10)
                .padding(.vertical, 4)
                .background(Color.blue.opacity(0.12))
            }
            if let sig = signatureText {
                HStack {
                    Text(sig)
                        .font(.caption)
                        .accessibilityIdentifier("signatureContent")
                    Spacer()
                    Button("Dismiss") { signatureText = nil }
                        .font(.caption2)
                        .accessibilityIdentifier("dismissSignatureButton")
                }
                .padding(.horizontal, 10)
                .padding(.vertical, 4)
                .background(Color.purple.opacity(0.12))
            }
            if let def = definitionText {
                HStack {
                    Text(def)
                        .font(.caption)
                        .accessibilityIdentifier("definitionContent")
                    Spacer()
                    Button(CherriEditorNavigationText.dismiss) {
                        definitionText = nil
                        definitionNavigation = nil
                        definitionAuthorization = nil
                    }
                        .font(.caption2)
                        .accessibilityIdentifier("dismissDefinitionButton")
                }
                .padding(.horizontal, 10)
                .padding(.vertical, 4)
                .background(Color.green.opacity(0.12))
            }

            if let languageFailure {
                HStack {
                    Text(languageFailure).font(.caption).foregroundStyle(.red)
                        .accessibilityIdentifier("editorLanguageFailure")
                    Spacer()
                    Button(CherriEditorNavigationText.dismiss) { self.languageFailure = nil }
                        .font(.caption2)
                }
                .padding(.horizontal, 10).padding(.vertical, 4)
            }

            CodeEditor(
                text: $text,
                position: $editPosition,
                messages: $messages,
                language: .cherri(),
                layout: CodeEditor.LayoutConfiguration(showMinimap: false, wrapText: true)
            )
            .accessibilityIdentifier("cherriCodeEditor")
            .environment(\.codeEditorNativeViewObserver, { view, attached in
                // The original UIKit editor remains alive across pane changes.
                // Hide its native hit/AX surface as well as the SwiftUI drawing.
                if attached {
                    view.isHidden = !nativeEditorIsPresented
                    view.isUserInteractionEnabled = nativeEditorIsPresented
                    view.accessibilityElementsHidden = !nativeEditorIsPresented
                }
                onNativeEditor?(view, attached)
                selectionDelivery.observe(view, attached: attached)
            })
            .environment(
                \.codeEditorTheme,
                colorScheme == .dark ? Theme.defaultDark : Theme.defaultLight
            )
            .background {
                CherriSourceNavigationReveal(navigation: navigation, source: text,
                    nativeEditorDocumentID: nativeEditorDocumentID,
                    onNativeEditorResolved: onNativeEditorResolved,
                    selectionDelivery: selectionDelivery, nativeEditorOwner: nativeNavigationOwner) { id, revealed in
                    guard let navigation, definitionNavigation?.id == id, navigation.id == id,
                          navigation.owner == nativeNavigationOwner,
                          navigation.authorizesReveal?() == true,
                          navigation.matches(completionRequest) else {
#if DEBUG
                        CherriSourceSelectionTrace.record(.publicationRejected, navigationID: id,
                            owner: nativeNavigationOwner, selection: completionRequest.selection,
                            target: definitionNavigation?.selection,
                            flags: ["navigationMatches": definitionNavigation?.id == id,
                                    "ownerMatches": definitionNavigation?.owner == nativeNavigationOwner,
                                    "snapshotMatches": definitionNavigation?.matches(completionRequest) == true,
                                    "nativeRevealed": revealed])
#endif
                        return
                    }
                    let message = revealed ? navigation.message : CherriEditorNavigationText.revealFailed
                    definitionText = message
#if DEBUG
                    CherriSourceSelectionTrace.record(.published, navigationID: id,
                        owner: nativeNavigationOwner, selection: completionRequest.selection,
                        target: navigation.selection, flags: ["nativeRevealed": revealed])
#endif
                    CherriSourceNavigation.announce(message)
                }
                .frame(width: 0, height: 0)
                .accessibilityHidden(true)
                if CherriStartupLifecycleObserver.shared != nil {
                    CherriStartupContainerWitness(documentID: startupObservationID)
                        .frame(width: 0, height: 0)
                        .allowsHitTesting(false)
                        .accessibilityHidden(true)
                }
#if DEBUG
                if CherriEditorDeliveryObservation.shared != nil {
                    CherriRP39NativeEditorWitness(source: text)
                        .frame(width: 1, height: 1)
                }
#endif
            }
            .onAppear {
                CherriStartupLifecycleObserver.shared?.record(.editorAppeared, documentID: startupObservationID)
            }

            Divider()
            completionBar
        }
        .task(id: diagnostic?.id) {
            refreshDiagnostic()
        }
        .task(id: diagnostics.map(\.id)) {
            refreshDiagnostic()
        }
        .task(id: providerCompletionIdentity) {
            await refreshContextualCompletions(for: completionRequest)
        }
        .onChange(of: nativeEditorDocumentID) { _, _ in
#if DEBUG
            if let navigation = definitionNavigation {
                CherriSourceSelectionTrace.record(.documentChanged, navigationID: navigation.id,
                    owner: nativeNavigationOwner, selection: completionRequest.selection,
                    target: navigation.selection)
            }
#endif
            definitionText = nil
            definitionNavigation = nil
            definitionAuthorization = nil
            importedDefinition = nil
            completedLanguageLookup = nil
            renameCapability = nil
            languageFailure = nil
        }
        .onChange(of: languageDocumentOwner) { _, _ in
#if DEBUG
            if let navigation = definitionNavigation {
                CherriSourceSelectionTrace.record(.ownerChanged, navigationID: navigation.id,
                    owner: nativeNavigationOwner, selection: completionRequest.selection,
                    target: navigation.selection)
            }
#endif
            definitionText = nil
            definitionNavigation = nil
            definitionAuthorization = nil
        }
        .onChange(of: completionRequest) { _, _ in
#if DEBUG
            if let navigation = definitionNavigation {
                CherriSourceSelectionTrace.record(.completionChanged, navigationID: navigation.id,
                    owner: nativeNavigationOwner, selection: completionRequest.selection,
                    target: navigation.selection,
                    flags: ["snapshotMatches": navigation.matches(completionRequest)])
            }
#endif
            // Already displayed information belongs to the previous source or
            // caret just as an in-flight response does.
            hoverText = nil
            signatureText = nil
            if definitionNavigation?.matches(completionRequest) != true {
                definitionText = nil
                definitionNavigation = nil
                definitionAuthorization = nil
            }
        }
        .sheet(isPresented: $showActionPalette, onDismiss: commitPaletteSelection) {
            ActionPaletteView(
                actions: actions,
                providerCatalog: providerCatalog,
                providerSession: providerSession,
                providerMode: providerMode,
                providerTargetOS: providerTargetOS,
                providerNotice: providerNotice,
                providerSourceIsReady: providerSourceIsReady,
                providerIsBusy: providerIsBusy,
                onProviderImport: onProviderImport,
                onProviderActivate: onProviderActivate,
                onProviderDisable: onProviderDisable,
                onProviderSelect: { pendingProviderAction = $0 },
                onSelect: { pendingPaletteAction = $0 }
            )
        }
        .sheet(item: $referenceSearch, onDismiss: commitReferenceSelection) { search in
            CherriReferenceResultsSheet(search: search) { target in
                pendingReferenceSelection = (search, target)
                referenceSearch = nil
            }
        }
        .sheet(item: $importedDefinition) { target in
            CherriImportedReferenceSourceView(target: target)
        }
        .background {
            CherriRenameAlertPresenter(
                isPresented: $showRenameAlert, name: $renameNewName,
                identity: renamePresentationIdentity, isAuthorized: renamePresentationIsCurrent,
                confirm: commitRename,
                cancel: {
                    renameCapability = nil
                    renameRequest = nil
                })
                .frame(width: 0, height: 0)
        }
    }



    private var renderedDefinitionNavigation: CherriSourceNavigation? {
        guard let navigation = definitionNavigation else { return nil }
        // References already bind their request after the result sheet dismisses.
        guard let authorization = definitionAuthorization else { return navigation }
        guard authorization.navigationID == navigation.id else { return nil }
        // Store only immutable request/proof data. A retained closure can capture
        // a preceding SwiftUI document Binding value during updateUIView.
        return navigation.authorizing {
            let actionIsCurrent = acceptsAction(authorization.action)
            let languageIsCurrent = languageDocuments.isCurrent(authorization.lookup)
#if DEBUG
            if !actionIsCurrent || !languageIsCurrent {
                CherriSourceSelectionTrace.record(.observationRejected,
                    revision: authorization.lookup.generation, owner: navigation.owner,
                    flags: ["authorizationGate": true, "editorActionCurrent": actionIsCurrent,
                            "languageLookupCurrent": languageIsCurrent,
                            "languageGenerationMatches": languageDocuments.revision == authorization.lookup.generation])
            }
#endif
            return actionIsCurrent && languageIsCurrent
        }
    }

    private func languageQuery(_ method: CherriEditorMethod,
                               snapshot: CherriCompletionRequest,
                               position: (line: Int, column: Int)) async throws -> CherriNativeEditorLookup {
        guard let owner = languageDocumentOwner else {
            throw CherriReferenceFailure(message: CherriEditorServiceText.unavailable)
        }
        return try await languageDocuments.query(owner: owner, sourcePosition: snapshot,
                                                  method: method, position: position)
    }

    private func showSymbolInformation() {
        let position = effectivePosition()
        let action = beginAction()
        let snapshot = completionRequest
        languageFailure = nil
        Task {
            do {
                let lookup = try await languageQuery(.hover, snapshot: snapshot, position: position)
                guard !Task.isCancelled, acceptsAction(action), snapshot == completionRequest,
                      lookup.owner == languageDocumentOwner, languageDocuments.isCurrent(lookup) else { return }
                hoverText = lookup.response.hover?.contents
                    ?? "No hover info at line \(position.line):\(position.column)"
            } catch {
                guard !Task.isCancelled, acceptsAction(action), snapshot == completionRequest else { return }
                languageFailure = error.localizedDescription
            }
        }
    }

    private func showCallSignature() {
        let position = effectiveSignaturePosition()
        let action = beginAction()
        let snapshot = completionRequest
        languageFailure = nil
        Task {
            do {
                let lookup = try await languageQuery(.signatureHelp, snapshot: snapshot, position: position)
                guard !Task.isCancelled, acceptsAction(action), snapshot == completionRequest,
                      lookup.owner == languageDocumentOwner, languageDocuments.isCurrent(lookup) else { return }
                signatureText = lookup.response.signatureHelp?.label
                    ?? "No signature at line \(position.line):\(position.column)"
            } catch {
                guard !Task.isCancelled, acceptsAction(action), snapshot == completionRequest else { return }
                languageFailure = error.localizedDescription
            }
        }
    }

    private func goToDefinition() {
        let position = effectivePosition()
        let action = beginAction()
        let snapshot = completionRequest
        definitionNavigation = nil
        definitionAuthorization = nil
        definitionText = nil
        languageFailure = nil
        Task {
            do {
                let lookup = try await languageQuery(.definition, snapshot: snapshot, position: position)
                guard !Task.isCancelled, acceptsAction(action), snapshot == completionRequest,
                      lookup.owner == languageDocumentOwner, languageDocuments.isCurrent(lookup) else { return }
                guard let target = try CherriNativeEditorValidation.definitionTarget(lookup.response) else {
                    definitionText = CherriSourceNavigation.Failure.notFound.message
                    CherriSourceNavigation.announce(CherriSourceNavigation.Failure.notFound.message)
                    return
                }
                if target.document.uri.utf8.elementsEqual(lookup.registration.uri.utf8) {
                    let navigation = CherriSourceNavigation(source: target.document.text,
                        selection: target.selection, line: target.location.range.start.line,
                        column: target.location.range.start.character,
                        owner: .init(documentID: action.documentID, languageOwnerID: lookup.owner))
                    definitionAuthorization = .init(navigationID: navigation.id, action: action, lookup: lookup)
                    definitionNavigation = navigation
                    editPosition.selections = [navigation.selection]
#if DEBUG
                    CherriSourceSelectionTrace.record(.navigationAccepted, navigationID: navigation.id,
                        owner: navigation.owner, selection: completionRequest.selection,
                        target: navigation.selection, flags: ["definition": true])
#endif
                } else {
                    importedDefinition = target
                }
            } catch {
                guard !Task.isCancelled, acceptsAction(action), snapshot == completionRequest else { return }
                languageFailure = error.localizedDescription
                CherriSourceNavigation.announce(error.localizedDescription)
            }
        }
    }

    private func prepareRename() {
        let position = effectivePosition()
        let action = beginAction()
        let snapshot = completionRequest
        renameCapability = nil
        renameRequest = nil
        languageFailure = nil
        Task {
            do {
                let lookup = try await languageQuery(.renameCapability, snapshot: snapshot, position: position)
                guard !Task.isCancelled, acceptsAction(action), snapshot == completionRequest,
                      lookup.owner == languageDocumentOwner, languageDocuments.isCurrent(lookup) else { return }
                guard let rawMethod = lookup.response.symbol?.renameMethod,
                      CherriEditorMethod(rawValue: rawMethod)?.isRename == true else {
                    throw CherriReferenceFailure(message: CherriEditorServiceText.renameUnavailable)
                }
                renameCapability = lookup
                renameRequest = action
                renameNewName = ""
                showRenameAlert = true
            } catch {
                guard !Task.isCancelled, acceptsAction(action), snapshot == completionRequest else { return }
                languageFailure = error.localizedDescription
                CherriSourceNavigation.announce(error.localizedDescription)
            }
        }
    }

    private var renamePresentationIdentity: CherriRenameAlertPresenter.Identity? {
        guard let capability = renameCapability, let action = renameRequest else { return nil }
        return .init(request: action, ownerID: capability.owner)
    }

    private func renamePresentationIsCurrent() -> Bool {
        guard let capability = renameCapability, let action = renameRequest else { return false }
        return acceptsAction(action) && capability.owner == languageDocumentOwner
            && languageDocuments.isCurrent(capability)
    }

    private func commitRename() {
        guard let capability = renameCapability, let action = renameRequest,
              acceptsAction(action), capability.owner == languageDocumentOwner,
              languageDocuments.isCurrent(capability), !renameNewName.isEmpty else { return }
        let newName = renameNewName
        languageFailure = nil
        Task {
            do {
                let lookup = try await languageDocuments.rename(capability, newName: newName)
                guard !Task.isCancelled, acceptsAction(action),
                      lookup.owner == languageDocumentOwner, languageDocuments.isCurrent(lookup) else { return }
                let source = try CherriNativeEditorValidation.renamedSource(
                    lookup.response, requested: lookup.request, original: lookup.registration.source)
                publishSource(source, actionName: "Rename Symbol")
                renameCapability = nil
                renameRequest = nil
            } catch {
                guard !Task.isCancelled, acceptsAction(action) else { return }
                languageFailure = error.localizedDescription
                CherriSourceNavigation.announce(error.localizedDescription)
            }
        }
    }

    private func commitReferenceSelection() {
        defer {
            pendingReferenceSelection = nil
            referenceAction = nil
        }
        guard let pending = pendingReferenceSelection else { return }
        let (search, target) = pending
        guard let action = referenceAction, acceptsAction(action),
              search.sourcePosition == completionRequest,
              CherriNativeLanguageDocuments.shared.isCurrent(search),
              target.document.uri.utf8.elementsEqual(search.registration.uri.utf8),
              target.document.text.utf8.elementsEqual(text.utf8) else {
            definitionText = CherriReferenceText.stale
            CherriSourceNavigation.announce(CherriReferenceText.stale)
            return
        }
        // Reveal only after the native result sheet has left the hierarchy.
        // Revalidate its exact document and caret before selecting original text.
        let navigation = target.navigation.owned(
            by: .init(documentID: action.documentID, languageOwnerID: search.owner),
            authorizesReveal: { acceptsAction(action) && languageDocuments.isCurrent(search) })
        definitionText = nil
        definitionAuthorization = nil
        definitionNavigation = navigation
        editPosition.selections = [navigation.selection]
#if DEBUG
        CherriSourceSelectionTrace.record(.navigationAccepted, navigationID: navigation.id,
            owner: navigation.owner, selection: completionRequest.selection,
            target: navigation.selection, flags: ["references": true])
#endif
    }

    private func findReferences() {
        guard !isFindingReferences, let owner = languageDocumentOwner else { return }
        let action = beginAction()
        let snapshot = CherriCompletionRequest(source: action.source, selection: editPosition.selections.first)
        guard snapshot.position != nil else {
            definitionText = CherriReferenceText.value("cursor",
                "Place the cursor on a symbol to find its references.")
            return
        }
        isFindingReferences = true
        referenceAction = action
        Task { @MainActor in
            defer { isFindingReferences = false }
            do {
                let result = try await CherriNativeLanguageDocuments.shared.find(
                    owner: owner, sourcePosition: snapshot)
                guard !Task.isCancelled, acceptsAction(action), snapshot == completionRequest,
                      owner == languageDocumentOwner else { return }
                referenceSearch = result
            } catch {
                guard !Task.isCancelled, acceptsAction(action), snapshot == completionRequest else { return }
                definitionText = error.localizedDescription
                CherriSourceNavigation.announce(error.localizedDescription)
            }
        }
    }

    private var diagnosticsBanner: some View {
        VStack(alignment: .leading, spacing: 2) {
            ForEach(Array(diagnostics.prefix(4).enumerated()), id: \.offset) { idx, diag in
                HStack {
                    Image(systemName: "exclamationmark.triangle.fill")
                        .foregroundStyle(.red)
                        .font(.caption2)
                    Text("L\(diag.line):C\(diag.column) (len:\(diag.length ?? 1)): \(diag.message)")
                        .font(.caption2)
                        .lineLimit(1)
                        .accessibilityIdentifier("diagnosticItem_\(idx)")
                }
            }
        }
        .padding(.horizontal, 10)
        .padding(.vertical, 4)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Color.red.opacity(0.1))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("diagnosticsBanner")
    }

    private var completionBar: some View {
        VStack(alignment: .leading, spacing: 6) {
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 8) {
                    Button {
                        paletteInsertionRange = editPosition.selections.first
                        paletteCompletionContext = completionContext
                        paletteInsertionSource = text
                        pendingPaletteAction = nil
                        pendingProviderAction = nil
                        paletteProviderGeneration = providerSession.generation
                        paletteProviderMode = providerMode
                        showActionPalette = true
                    } label: {
                        Label("Actions", systemImage: "wand.and.stars")
                            .labelStyle(.titleAndIcon)
                    }
                    .accessibilityIdentifier("actionsButton")
                    .modifier(CherriEditorControlStyle())
                    .disabled(actions.isEmpty && providerCatalog == nil)

                    Divider()
                        .frame(height: 20)

                    Button { showSymbolInformation() } label: {
                        Image(systemName: "info.circle")
                    }
                    .disabled(languageDocumentOwner == nil)
                    .accessibilityIdentifier("hoverButton")
                    .accessibilityLabel(Text("Show Symbol Information", tableName: "EditorAccessibility"))
                    .modifier(CherriEditorControlStyle())

                    Button { showCallSignature() } label: {
                        Image(systemName: "function")
                    }
                    .disabled(languageDocumentOwner == nil)
                    .accessibilityIdentifier("signatureButton")
                    .accessibilityLabel(Text("Show Call Signature", tableName: "EditorAccessibility"))
                    .modifier(CherriEditorControlStyle())

                    Button { goToDefinition() } label: {
                        Image(systemName: "arrow.up.forward.app")
                    }
                    .disabled(languageDocumentOwner == nil)
                    .accessibilityIdentifier("definitionButton")
                    .accessibilityLabel(CherriEditorNavigationText.action)
                    .accessibilityHint(CherriEditorNavigationText.hint)
                    .keyboardShortcut("j", modifiers: [.control, .command])
                    .modifier(CherriEditorControlStyle())

                    Button { findReferences() } label: {
                        if isFindingReferences { ProgressView() }
                        else { Image(systemName: "arrow.triangle.branch") }
                    }
                    .accessibilityIdentifier("findReferencesButton")
                    .accessibilityLabel(CherriReferenceText.action)
                    .accessibilityHint(CherriReferenceText.value("hint",
                        "Find symbol usages in the current source and its authorized imports"))
                    .keyboardShortcut("j", modifiers: [.control, .command, .shift])
                    .modifier(CherriEditorControlStyle())
                    .disabled(languageDocumentOwner == nil || isFindingReferences)

                    Button { prepareRename() } label: {
                        Image(systemName: "pencil.and.outline")
                    }
                    .disabled(languageDocumentOwner == nil)
                    .accessibilityIdentifier("renameButton")
                    .accessibilityLabel(Text("Rename Symbol"))
                    .modifier(CherriEditorControlStyle())

#if DEBUG
                    if CommandLine.arguments.contains("--uitesting") {
                        Button {
                            let request = beginAction()
                            Task {
                                let response = try? await CherriCompiler.editSourceNode(
                                    source: request.source, actionIndex: 0,
                                    paramLabel: "text", newExpr: "\"VisualParamUpdated\""
                                )
                                guard !Task.isCancelled, acceptsAction(request) else { return }
                                if let response, response.ok, let newSource = response.source {
                                    publishSource(newSource, actionName: "Edit Parameter")
                                }
                            }
                        } label: {
                            Image(systemName: "slider.horizontal.3")
                        }
                        .accessibilityIdentifier("visualEditButton")
                        .modifier(CherriEditorControlStyle())
                    }
#endif

                    Button {
                        showClearConfirmation = true
                    } label: {
                        Image(systemName: "trash")
                    }
                    .accessibilityIdentifier("clearEditorButton")
                    .accessibilityLabel(Text("Clear Source", tableName: "EditorAccessibility"))
                    .modifier(CherriEditorControlStyle())
                    .alert("Clear Document?", isPresented: $showClearConfirmation) {
                        Button("Clear Document", role: .destructive) {
                            publishSource("", actionName: "Clear Document")
                        }
                        Button("Cancel", role: .cancel) {}
                    } message: {
                        Text("This removes the source from the current document.")
                    }

                }
            }
            .fixedSize(horizontal: false, vertical: true)

            if !currentContextualCompletions.isEmpty {
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 6) {
                        ForEach(currentContextualCompletions.prefix(8)) { item in
                            Button {
                                insertItem(item)
                            } label: {
                                VStack(alignment: .leading, spacing: 1) {
                                    Text(item.label)
                                        .font(.system(.caption, design: .monospaced, weight: .semibold))
                                    if let detail = item.detail, !detail.isEmpty {
                                        Text(detail)
                                            .font(.caption2)
                                            .foregroundStyle(.secondary)
                                    }
                                }
                                .padding(.horizontal, 8)
                                .padding(.vertical, 5)
                            }
                            .accessibilityIdentifier("completionItem_\(item.label)")
                            .buttonStyle(.bordered)
                        }
                    }
                }
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityIdentifier("contextualCompletionsList")
            }

        }
        .padding(.horizontal, 10)
        .padding(.vertical, 6)
        .background(.bar)
    }

    private struct CompletionContext {
        let range: NSRange
        let prefix: String
    }

    private var completionContext: CompletionContext? {
        guard let selection = editPosition.selections.first, selection.length == 0 else { return nil }

        let source = text as NSString
        let cursor = min(max(selection.location, 0), source.length)
        var start = cursor

        while start > 0 && isIdentifierUnit(source.character(at: start - 1)) {
            start -= 1
        }

        guard start < cursor else { return nil }
        if start > 0 {
            let previous = source.character(at: start - 1)
            if previous == 35 || previous == 64 || previous == 34 || previous == 39 { // # @ " '
                return nil
            }
        }

        let range = NSRange(location: start, length: cursor - start)
        return CompletionContext(range: range, prefix: source.substring(with: range))
    }

    private func isIdentifierUnit(_ value: unichar) -> Bool {
        guard let scalar = UnicodeScalar(value) else { return false }
        return scalar == "_" || CharacterSet.letters.contains(scalar) || CharacterSet.decimalDigits.contains(scalar)
    }

    private func commitPaletteSelection() {
        if let providerAction = pendingProviderAction {
            commitProviderPaletteSelection(providerAction)
            return
        }
        guard let action = pendingPaletteAction else {
            paletteInsertionRange = nil
            paletteCompletionContext = nil
            paletteInsertionSource = nil
            return
        }

        let insertionRange = paletteInsertionRange
        let completion = paletteCompletionContext
        let capturedSource = paletteInsertionSource
        pendingPaletteAction = nil
        paletteInsertionRange = nil
        paletteCompletionContext = nil
        paletteInsertionSource = nil

        // Wait until the sheet has fully left the hierarchy before changing the
        // CodeEditor binding. This avoids updating its underlying UITextView while
        // UIKit is still completing the presentation transition.
        Task { @MainActor in
            try? await Task.sleep(for: .milliseconds(300))
            // The sheet may outlive the source it was opened for. Never apply an
            // old UTF-16 range to a changed document or replace an unrelated word.
            guard let capturedSource, text.utf16.elementsEqual(capturedSource.utf16) else { return }
            let replacementRange: NSRange?
            if let completion, action.name.lowercased().hasPrefix(completion.prefix.lowercased()) {
                replacementRange = completion.range
            } else {
                replacementRange = insertionRange
            }
            insert(action: action, replacing: replacementRange)
        }
    }

    private func commitProviderPaletteSelection(_ action: ActionsProviderCatalog.Action) {
        let captured = paletteInsertionSource
        let selection = paletteInsertionRange
        let completion = paletteCompletionContext
        let generation = paletteProviderGeneration
        let mode = paletteProviderMode
        pendingProviderAction = nil
        pendingPaletteAction = nil
        paletteInsertionRange = nil
        paletteCompletionContext = nil
        paletteInsertionSource = nil
        Task { @MainActor in
            try? await Task.sleep(for: .milliseconds(300))
            guard !Task.isCancelled, let captured, let catalog = providerCatalog else { return }
            let caret = selection ?? NSRange(location: captured.utf16.count, length: 0)
            let replacement: NSRange
            if let completion, let name = action.cherriName,
               name.lowercased().hasPrefix(completion.prefix.lowercased()) {
                replacement = completion.range
            } else {
                replacement = caret
            }
            let request = ActionsProviderInsertionRequest(
                source: captured, selection: caret, replacement: replacement,
                generation: generation, mode: mode
            )
            do {
                let source = try request.applying(
                    actionID: action.id, currentSource: text,
                    currentSelection: editPosition.selections.first ?? NSRange(location: text.utf16.count, length: 0),
                    currentMode: providerMode, catalog: catalog, session: providerSession,
                    now: Date(), targetOS: providerTargetOS
                )
                publishSource(source, actionName: "Insert Action")
            } catch {
                onProviderMessage?(error.localizedDescription)
            }
        }
    }

    private func insert(action: CherriActionInfo, replacing requestedRange: NSRange?) {
        let source = text as NSString
        let selection = editPosition.selections.first ?? NSRange(location: source.length, length: 0)
        let candidate = requestedRange ?? selection
        let range: NSRange

        if candidate.location >= 0 && candidate.location + candidate.length <= source.length {
            range = candidate
        } else {
            range = NSRange(location: source.length, length: 0)
        }

        // Deliberately update only the text binding. CodeEditorView owns its UIKit
        // selection lifecycle on iOS; programmatically replacing CodeEditor.Position
        // immediately after a text mutation can hand UITextView a range from the old
        // storage and crash the host process. The existing selection remains valid
        // because insertion only grows the document.
        publishSource(source.replacingCharacters(in: range, with: action.insertionSnippet),
                      actionName: "Insert Action")
    }

    private func insertItem(_ item: CherriCompletionItem) {
        guard completedProviderGeneration == providerSession.generation,
              let lookup = completedLanguageLookup, lookup.owner == languageDocumentOwner,
              languageDocuments.isCurrent(lookup),
              providerPermitsCompletion(item.label),
              let request = completedRequest,
              let edited = request.applying(item, to: completionRequest) else { return }
        // Keep CodeEditorView's existing UIKit selection lifecycle. The source
        // mutation uses only the shared service's validated full replacement.
        publishSource(edited, actionName: "Complete Source")
    }

    private func publishSource(_ source: String, actionName: String) {
        if let onSourceEdit {
            onSourceEdit(source, actionName)
        } else {
            text = source
        }
    }

    private func effectivePosition() -> (line: Int, column: Int) {
        let ns = text as NSString
        guard ns.length > 0 else { return (1, 1) }

        if let sel = editPosition.selections.first {
            let loc = min(max(sel.location, 0), ns.length)
            if loc < ns.length && isIdentifierUnit(ns.character(at: loc)) {
                return lineAndColumn(at: loc)
            }
            if loc > 0 && isIdentifierUnit(ns.character(at: loc - 1)) {
                return lineAndColumn(at: loc - 1)
            }
            for i in stride(from: min(loc, ns.length - 1), through: 0, by: -1) {
                if isIdentifierUnit(ns.character(at: i)) {
                    return lineAndColumn(at: i)
                }
            }
        }
        for i in stride(from: ns.length - 1, through: 0, by: -1) {
            if isIdentifierUnit(ns.character(at: i)) {
                return lineAndColumn(at: i)
            }
        }
        return (1, 1)
    }

    private func effectiveSignaturePosition() -> (line: Int, column: Int) {
        let ns = text as NSString
        guard ns.length > 0 else { return (1, 1) }

        // Find last '(' in text to target the enclosing action/function call
        for i in stride(from: ns.length - 1, through: 0, by: -1) {
            if ns.character(at: i) == 40 { // '('
                return lineAndColumn(at: min(i + 1, ns.length))
            }
        }
        return effectivePosition()
    }

    private func lineAndColumn(at offset: Int) -> (line: Int, column: Int) {
        let ns = text as NSString
        let bounded = min(max(offset, 0), ns.length)
        var line = 1
        var col = 1
        for i in 0..<bounded {
            if ns.character(at: i) == 10 { // newline
                line += 1
                col = 1
            } else {
                col += 1
            }
        }
        return (line, col)
    }

    private struct ProviderCompletionIdentity: Equatable {
        let request: CherriCompletionRequest
        let generation: UInt64
        let mode: String
        let owner: UUID?
        let documentID: UUID?
        let languageGeneration: UInt64
    }

    private var providerCompletionIdentity: ProviderCompletionIdentity {
        ProviderCompletionIdentity(request: completionRequest, generation: providerSession.generation,
            mode: providerMode, owner: languageDocumentOwner, documentID: nativeEditorDocumentID,
            languageGeneration: languageDocuments.revision)
    }

    private func providerPermitsCompletion(_ name: String) -> Bool {
        guard let catalog = providerCatalog else {
            let managed = providerSession.managedBlock != nil || ActionsProviderCatalog.hasManagedPrefix(text)
            return !managed || !name.hasPrefix("appActions")
        }
        return catalog.permitsCompletion(name, source: text, session: providerSession,
                                         mode: providerMode, now: Date(), targetOS: providerTargetOS)
    }

    private var nativeNavigationOwner: CherriSourceNavigation.Owner? {
        guard let documentID = nativeEditorDocumentID, let languageOwnerID = languageDocumentOwner else { return nil }
        return .init(documentID: documentID, languageOwnerID: languageOwnerID)
    }

    private var completionRequest: CherriCompletionRequest {
        CherriCompletionRequest(source: text, selection: editPosition.selections.first)
    }

    private var currentContextualCompletions: [CherriCompletionItem] {
        guard completedRequest == completionRequest,
              let lookup = completedLanguageLookup, lookup.owner == languageDocumentOwner,
              languageDocuments.isCurrent(lookup),
              completedProviderGeneration == providerSession.generation else { return [] }
        return completionRequest.matchingItems(
            contextualCompletions.filter { $0.textEdit != nil && providerPermitsCompletion($0.label) }, prefix: completionContext?.prefix
        )
    }

    private func refreshContextualCompletions(for request: CherriCompletionRequest) async {
        let identity = providerCompletionIdentity
        guard request.position != nil, let owner = languageDocumentOwner else {
            if request == completionRequest {
                contextualCompletions = []
                completedRequest = request
                completedLanguageLookup = nil
                completedProviderGeneration = identity.generation
            }
            return
        }
        let lookup = try? await languageDocuments.query(owner: owner, sourcePosition: request, method: .completion)
        guard !Task.isCancelled, request == completionRequest,
              identity == providerCompletionIdentity else { return }
        contextualCompletions = (lookup?.response.completion?.items ?? [])
            .filter { providerPermitsCompletion($0.label) }
        completedLanguageLookup = lookup
        completedRequest = request
        completedProviderGeneration = identity.generation
    }

    private func refreshDiagnostic() {
        messages.removeAll()
        let allDiags = diagnostics.isEmpty ? (diagnostic.map { [$0] } ?? []) : diagnostics
        for diag in allDiags {
            let msgLength = max(1, diag.length ?? 1)
            messages.insert(
                TextLocated(
                    location: TextLocation(
                        oneBasedLine: max(diag.line, 1),
                        column: max(diag.column, 1)
                    ),
                    entity: Message(
                        category: .error,
                        length: msgLength,
                        summary: "Error",
                        description: AttributedString(diag.message)
                    )
                )
            )
        }
    }
}
