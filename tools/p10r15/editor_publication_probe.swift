import Foundation

// Controlled backend payloads for exercising the exact extracted production
// publication methods. These are not compiler, SwiftUI or Apple runtime results.
enum CherriBuildProfile: String, Sendable {
    case debug
    case release
}

struct CompilationDiagnostic: Error, Sendable {
    let message: String
    let line: Int
    let column: Int
    var endLine: Int? = nil
    var endColumn: Int? = nil
    var length: Int? = nil
}
struct CompiledShortcut: Sendable {
    let name: String
    let plist: Data
    let signedShortcut: Data?
}
struct ProbePosition: Sendable { let line: Int; let character: Int }
struct ProbeRange: Sendable { let start: ProbePosition; let end: ProbePosition }
struct ProbeDiagnostic: Sendable { let message: String; let range: ProbeRange }
struct ProbeAnalysis: Sendable { let valid: Bool; let diagnostics: [ProbeDiagnostic] }
struct ProbeError: Error, Sendable {}

actor ProbeGate {
    private var opened = false
    private var waiting: [CheckedContinuation<Void, Never>] = []
    func wait() async {
        if opened { return }
        await withCheckedContinuation { waiting.append($0) }
    }
    func release() {
        opened = true
        let pending = waiting
        waiting.removeAll()
        for continuation in pending { continuation.resume() }
    }
}

enum ProbeOutcome: Sendable { case success(String), diagnostic(String), generic }
struct ProbeCompilePlan: Sendable {
    let source: String
    let outcome: ProbeOutcome
    var mode = "v2"
    var signed = false
    var signedPayload: Data? = nil
    let started = ProbeGate()
    let release = ProbeGate()
}
struct ProbeAnalyzePlan: Sendable {
    let source: String
    let message: String
    let started = ProbeGate()
    let release = ProbeGate()
}
struct ProbeCompletionPlan: Sendable {
    let source: String
    let label: String
    let started = ProbeGate()
    let release = ProbeGate()
}

@MainActor enum CherriCompiler {
    static var compilePlans: [ProbeCompilePlan] = []
    static var analysisPlans: [ProbeAnalyzePlan] = []
    static var completionPlans: [ProbeCompletionPlan] = []
    static var compileCalls = 0
    static var receivedBuildRequests: [CherriEditorBuildRequest] = []
    static func compile(request: CherriEditorBuildRequest, signed: Bool) async throws -> CompiledShortcut {
        receivedBuildRequests.append(request)
        return try await compile(source: request.source, name: request.name, mode: request.mode, signed: signed)
    }
    static func compile(source: String, name: String, mode: String, signed: Bool) async throws -> CompiledShortcut {
        precondition(!compilePlans.isEmpty, "unexpected controlled compile")
        let plan = compilePlans.removeFirst()
        compileCalls += 1
        precondition(plan.source.utf16.elementsEqual(source.utf16), "wrong actual compile input")
        precondition(mode == plan.mode && signed == plan.signed, "wrong actual mode/signing input")
        await plan.started.release()
        await plan.release.wait()
        switch plan.outcome {
        case .success(let marker): return CompiledShortcut(name: marker, plist: Data(marker.utf8), signedShortcut: plan.signedPayload)
        case .diagnostic(let message): throw CompilationDiagnostic(message: message, line: 1, column: 1)
        case .generic: throw ProbeError()
        }
    }
    static func analyze(source: String) async throws -> ProbeAnalysis {
        precondition(!analysisPlans.isEmpty, "unexpected controlled analysis")
        let plan = analysisPlans.removeFirst()
        precondition(plan.source.utf16.elementsEqual(source.utf16), "wrong actual analysis input")
        await plan.started.release()
        await plan.release.wait()
        return ProbeAnalysis(valid: false, diagnostics: [ProbeDiagnostic(message: plan.message, range: ProbeRange(start: ProbePosition(line: 0, character: 1), end: ProbePosition(line: 0, character: 3)))])
    }
    static func complete(source: String, line: Int, column: Int) async throws -> [CherriCompletionItem] {
        precondition(!completionPlans.isEmpty, "unexpected controlled completion")
        let plan = completionPlans.removeFirst()
        precondition(plan.source.utf16.elementsEqual(source.utf16), "wrong actual completion input")
        precondition(line > 0 && column > 0, "invalid actual position")
        await plan.started.release()
        await plan.release.wait()
        return [CherriCompletionItem(label: plan.label, kind: 0, detail: nil, documentation: nil, insertText: nil)]
    }
}


// Controlled adapter for the current native-language document seam. The exact
// production publication methods and completion identity are extracted below.
// These registrations contain only in-memory fixtures; no filesystem, C ABI,
// real language service, SwiftUI or native editor runs in this probe.
struct ProbeLanguageSnapshot: Equatable {
    let source: String
    let documentID: UUID?
    let context: CherriDocumentCompileContext?

    static func == (lhs: Self, rhs: Self) -> Bool {
        lhs.source.utf8.elementsEqual(rhs.source.utf8)
            && lhs.documentID == rhs.documentID && lhs.context == rhs.context
    }
}
enum ProbeLanguageMethod { case completion }
struct ProbeLanguageCompletion { let items: [CherriCompletionItem] }
struct ProbeLanguageResponse { let completion: ProbeLanguageCompletion? }
struct ProbeLanguageLookup {
    let owner: UUID
    let generation: UInt64
    let sourcePosition: CherriCompletionRequest
    let response: ProbeLanguageResponse
}
@MainActor final class CherriNativeLanguageDocuments {
    static let shared = CherriNativeLanguageDocuments()
    private(set) var revision: UInt64 = 0
    private var registrations: [UUID: () -> ProbeLanguageSnapshot?] = [:]
    var analysisOwners: [UUID] = []
    var completionOwners: [UUID] = []

    func register(owner: UUID, snapshot: @escaping () -> ProbeLanguageSnapshot?) {
        registrations[owner] = snapshot
        revision += 1
    }
    func close(owner: UUID) {
        registrations.removeValue(forKey: owner)
        revision += 1
    }
    func invalidate() { revision += 1 }
    private func snapshot(owner: UUID, source: String) throws -> ProbeLanguageSnapshot {
        guard let current = registrations[owner]?(),
              current.source.utf8.elementsEqual(source.utf8),
              revision > 0, revision < UInt64(Int32.max) else { throw ProbeError() }
        return current
    }
    private func validate(owner: UUID, snapshot: ProbeLanguageSnapshot,
                          generation: UInt64) throws {
        try Task.checkCancellation()
        guard revision == generation, registrations[owner]?() == snapshot else { throw ProbeError() }
    }
    func analyze(owner: UUID, source: String) async throws -> ProbeAnalysis {
        let original = try snapshot(owner: owner, source: source)
        let generation = revision
        analysisOwners.append(owner)
        let result = try await CherriCompiler.analyze(source: source)
        try validate(owner: owner, snapshot: original, generation: generation)
        return result
    }
    func query(owner: UUID, sourcePosition: CherriCompletionRequest,
               method: ProbeLanguageMethod) async throws -> ProbeLanguageLookup {
        let original = try snapshot(owner: owner, source: sourcePosition.source)
        guard let position = sourcePosition.position else { throw ProbeError() }
        let generation = revision
        completionOwners.append(owner)
        let items = try await CherriCompiler.complete(
            source: sourcePosition.source, line: position.line, column: position.column)
        try validate(owner: owner, snapshot: original, generation: generation)
        return ProbeLanguageLookup(owner: owner, generation: generation,
            sourcePosition: sourcePosition,
            response: ProbeLanguageResponse(completion: ProbeLanguageCompletion(items: items)))
    }
    func resetObservations() {
        analysisOwners.removeAll()
        completionOwners.removeAll()
    }
}

enum ProbePreparationOutcome: Sendable { case ready, diagnostic, cancelled }
struct ProbePreparationPlan: Sendable {
    var outcome: ProbePreparationOutcome = .ready
    var revisionAfter: UInt64? = nil
    let started = ProbeGate()
    let release = ProbeGate()
}
@MainActor final class ProbeProjectAssets {
    var revision: UInt64 = 0
    var plans: [ProbePreparationPlan] = []
    var calls = 0
    func prepare(fileURL: URL?) async throws {
        calls += 1
        guard !plans.isEmpty else { return }
        let plan = plans.removeFirst()
        await plan.started.release()
        await plan.release.wait()
        if let revisionAfter = plan.revisionAfter { revision = revisionAfter }
        switch plan.outcome {
        case .ready: return
        case .diagnostic: throw CompilationDiagnostic(message: "PROJECT_PREPARATION_FAILED", line: 1, column: 1)
        case .cancelled: throw CancellationError()
        }
    }
}

struct ProbeProviderSession {
    var generation: UInt64 = 0
}

// Controlled identity and draft inputs for the extracted publication path.
// Native identity matching and parameter parsing remain app responsibilities.
@MainActor final class CherriSourceUndoHistory {
    struct Snapshot: Sendable {
        let documentID: UUID
        let source: String
    }
}

struct CherriLiveSourceEdits {
    let request: CherriEditorBuildRequest
    let hasIncompleteExpression: Bool
}

@MainActor final class CherriActionIdentityRevision {
    let request: CherriEditorBuildRequest
    let actionID = UUID()
    private(set) var prepared = false

    init(request: CherriEditorBuildRequest) { self.request = request }

    func prepareVerification() async throws { prepared = true }

    func identities(for result: CompiledShortcut, documentID: UUID) throws -> [Int: UUID] {
        guard prepared, documentID == request.document?.documentID, !result.plist.isEmpty else {
            throw ProbeError()
        }
        return [0: actionID]
    }

    func selection(for identities: [Int: UUID]) -> Set<String> {
        Set(identities.values.map(\.uuidString))
    }
}

@MainActor final class WorkspaceHarness {
    // Controlled document state only. The build request/context value types and
    // current request getter are production source; no file adapter runs here.
    struct Document {
        var text: String {
            didSet { if !text.utf16.elementsEqual(oldValue.utf16) { revision &+= 1 } }
        }
        var identity = UUID()
        @MainActor var sourceUndoSnapshot: CherriSourceUndoHistory.Snapshot {
            .init(documentID: identity, source: text)
        }
        var revision: UInt64 = 0
        func compileContext(fileURL: URL?, assetRevision: UInt64) -> CherriDocumentCompileContext {
            CherriDocumentCompileContext(uri: fileURL?.absoluteString ?? "",
                                         documentID: identity, revision: revision,
                                         assetRevision: assetRevision)
        }
    }
    enum Mode: String { case v2, legacy }
    var document = Document(text: "")
    let languageDocumentOwner = UUID()
    init() {
        CherriNativeLanguageDocuments.shared.register(owner: languageDocumentOwner) { [weak self] in
            guard let self else { return nil }
            return ProbeLanguageSnapshot(source: self.document.text,
                documentID: self.document.identity, context: self.currentBuildRequest.document)
        }
    }
    var fileDisplayName = "Controlled"
    var fileURL: URL? = nil
    let projectAssets = ProbeProjectAssets()
    var lastBuildOutcome = ""
    var publishedBuildRequest: CherriEditorBuildRequest?
    __ACTUAL_BUILD_REQUEST__
    var languageMode = Mode.v2
    var isSigning = false
    var isCompiling = false
    var isApplyingPreviewEdit = false
    var isActivatingActionsProvider = false
    var actionsProviderSession = ProbeProviderSession()
    var providerBuildIssues: [String: String] = [:]
    var currentProviderBuildIssue: String? { providerBuildIssue(source: document.text) }
    var structuralValidation: CherriActionIdentityRevision?
    var historyRestoredRequest: CherriEditorBuildRequest?
    var liveSourceEdits: CherriLiveSourceEdits?
    var sourceParameterDraftIssue: CompilationDiagnostic? {
        guard let edits = liveSourceEdits, edits.request == currentBuildRequest,
              edits.hasIncompleteExpression else { return nil }
        return CompilationDiagnostic(message: "Controlled draft issue", line: 1, column: 1)
    }
    var restoredIDs: [Int: UUID]?
    var restoredIDsSelection: Set<String>?
    func adoptCompilation(_ result: CompiledShortcut, identityOrder: [Int?]? = nil,
                          restoredIdentities: [Int: UUID]? = nil,
                          restoredSelection: Set<String>? = nil) {
        restoredIDs = restoredIdentities
        restoredIDsSelection = restoredSelection
        compiled = result
    }
    var compiled: CompiledShortcut?
    var diagnostic: CompilationDiagnostic?
    var diagnostics: [CompilationDiagnostic] = []
    var signedURL: URL?
    var buildRequestGeneration: UInt64 = 0
    var catalogStarted: ProbeGate?
    var catalogRelease: ProbeGate?
    var signedWrites = 0
    func providerBuildIssue(source: String) -> String? { providerBuildIssues[source] }
    func refreshActionCatalog() async {
        if let started = catalogStarted, let release = catalogRelease {
            catalogStarted = nil; catalogRelease = nil
            await started.release(); await release.wait()
        }
    }
    func writeSignedShortcut(_ data: Data, name: String) throws -> URL {
        signedWrites += 1
        return URL(fileURLWithPath: "/controlled-no-file-write/" + name)
    }
    __ACTUAL_BUILD_METHOD__
}
@MainActor final class CompletionHarness {
    var completionRequest: CherriCompletionRequest
    var contextualCompletions: [CherriCompletionItem] = []
    var completedRequest: CherriCompletionRequest?
    var providerSession = ProbeProviderSession()
    var completedProviderGeneration: UInt64 = 0
    var deniedProviderCompletions: Set<String> = []
    let languageDocuments = CherriNativeLanguageDocuments.shared
    var languageDocumentOwner: UUID? = UUID()
    var nativeEditorDocumentID: UUID? = UUID()
    var providerMode = "v2"
    var completedLanguageLookup: ProbeLanguageLookup?
    init(_ request: CherriCompletionRequest) {
        completionRequest = request
        languageDocuments.register(owner: languageDocumentOwner!) { [weak self] in
            guard let self else { return nil }
            return ProbeLanguageSnapshot(source: self.completionRequest.source,
                documentID: self.nativeEditorDocumentID, context: nil)
        }
    }
    __ACTUAL_COMPLETION_IDENTITY__
    func providerPermitsCompletion(_ name: String) -> Bool { !deniedProviderCompletions.contains(name) }
    __ACTUAL_COMPLETION_METHOD__
}

@main @MainActor struct EditorPublicationProbe {
    static var failures = 0
    static var controls = 0
    static func emit(_ name: String, _ passed: Bool, _ observation: [String: Any]) {
        controls += 1
        if !passed { failures += 1 }
        let row: [String: Any] = ["event": "control", "name": name, "result": passed ? "PASS" : "FAIL", "scope": "controlled adapter; actual production method body", "observation": observation]
        let data = try! JSONSerialization.data(withJSONObject: row, options: [.sortedKeys])
        print(String(data: data, encoding: .utf8)!)
    }
    static func observe(_ harness: WorkspaceHarness) -> [String: Any] {
        ["compiled": harness.compiled?.name ?? "", "diagnostic": harness.diagnostic?.message ?? "", "diagnostics": harness.diagnostics.map(\.message), "isCompiling": harness.isCompiling, "isSigning": harness.isSigning, "signedWrites": harness.signedWrites]
    }
    static func reset() {
        precondition(CherriCompiler.compilePlans.isEmpty && CherriCompiler.analysisPlans.isEmpty && CherriCompiler.completionPlans.isEmpty, "unconsumed actual adapter operation")
        CherriCompiler.receivedBuildRequests.removeAll()
        CherriNativeLanguageDocuments.shared.resetObservations()
    }
    static func healthy(_ harness: WorkspaceHarness, source: String, marker: String) async {
        harness.document.text = source
        let plan = ProbeCompilePlan(source: source, outcome: .success(marker))
        await plan.release.release()
        CherriCompiler.compilePlans.append(plan)
        await harness.build(signed: false, liveBuild: true)
    }
    static func workspaceControls() async {
        do {
            let harness = WorkspaceHarness()
            await healthy(harness, source: "current", marker: "CURRENT")
            emit("current_success", harness.compiled?.name == "CURRENT" && harness.diagnostics.isEmpty && !harness.isCompiling, observe(harness))
            reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "old"
            let old = ProbeCompilePlan(source: "old", outcome: .success("OLD"))
            CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await old.started.wait()
            await healthy(harness, source: "new", marker: "NEW")
            await old.release.release(); await task.value
            emit("late_success_after_newer", harness.compiled?.name == "NEW" && harness.diagnostics.isEmpty, observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "old"
            let compile = ProbeCompilePlan(source: "old", outcome: .diagnostic("OLD_COMPILE"))
            let analysis = ProbeAnalyzePlan(source: "old", message: "OLD_ANALYSIS")
            await compile.release.release()
            CherriCompiler.compilePlans.append(compile); CherriCompiler.analysisPlans.append(analysis)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await analysis.started.wait()
            await healthy(harness, source: "new", marker: "NEW")
            await analysis.release.release(); await task.value
            emit("late_analysis_after_newer", harness.compiled?.name == "NEW" && harness.diagnostic == nil && harness.diagnostics.isEmpty, observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "old"
            let old = ProbeCompilePlan(source: "old", outcome: .generic)
            CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await old.started.wait()
            await healthy(harness, source: "new", marker: "NEW")
            await old.release.release(); await task.value
            emit("late_generic_error_after_newer", harness.compiled?.name == "NEW" && harness.diagnostic == nil && harness.diagnostics.isEmpty, observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness()
            let oldSource = "\u{00e9}", newSource = "e\u{0301}"
            precondition(oldSource == newSource && !oldSource.utf16.elementsEqual(newSource.utf16))
            harness.document.text = oldSource
            let old = ProbeCompilePlan(source: oldSource, outcome: .success("OLD_UTF16"))
            CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await old.started.wait()
            await healthy(harness, source: newSource, marker: "NEW_UTF16")
            await old.release.release(); await task.value
            emit("canonical_unicode_is_not_same_snapshot", harness.compiled?.name == "NEW_UTF16", observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "same"
            harness.compiled = CompiledShortcut(name: "HELD", plist: Data(), signedShortcut: nil)
            let old = ProbeCompilePlan(source: "same", outcome: .success("CANCELLED"))
            CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await old.started.wait(); task.cancel()
            await old.release.release(); await task.value
            emit("cancelled_same_source_does_not_publish", harness.compiled?.name == "HELD", observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "old"
            let old = ProbeCompilePlan(source: "old", outcome: .success("OLD"))
            CherriCompiler.compilePlans.append(old)
            let oldTask = Task { await harness.build(signed: false, liveBuild: true) }
            await old.started.wait()
            harness.document.text = "new"
            let newer = ProbeCompilePlan(source: "new", outcome: .success("NEW"))
            CherriCompiler.compilePlans.append(newer)
            let newTask = Task { await harness.build(signed: false, liveBuild: true) }
            await newer.started.wait()
            await old.release.release(); await oldTask.value
            let busyAfterOld = harness.isCompiling
            await newer.release.release(); await newTask.value
            var observation = observe(harness); observation["busyWhileNewerPending"] = busyAfterOld
            emit("old_completion_cannot_clear_new_busy", busyAfterOld && harness.compiled?.name == "NEW" && !harness.isCompiling, observation); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "invalid"
            let compile = ProbeCompilePlan(source: "invalid", outcome: .diagnostic("CURRENT_COMPILE"))
            let analysis = ProbeAnalyzePlan(source: "invalid", message: "CURRENT_ANALYSIS")
            await compile.release.release(); await analysis.release.release()
            CherriCompiler.compilePlans.append(compile); CherriCompiler.analysisPlans.append(analysis)
            await harness.build(signed: false, liveBuild: true)
            emit("current_error_is_not_suppressed", harness.diagnostic?.message == "CURRENT_COMPILE" && harness.diagnostics.map(\.message) == ["CURRENT_ANALYSIS"], observe(harness)); reset()
        }
    }

    static func additionalWorkspaceControls() async {

        do {
            let harness = WorkspaceHarness(); harness.document.text = "\u{00e9}"
            let old = ProbeCompilePlan(source: "\u{00e9}", outcome: .success("STALE_UNICODE"))
            CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await old.started.wait(); harness.document.text = "e\u{0301}"
            await old.release.release(); await task.value
            emit("unicode_snapshot_without_replacement", harness.compiled == nil, observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness()
            harness.signedURL = URL(fileURLWithPath: "/controlled-no-file-write/PREVIOUS_SIGNED")
            await healthy(harness, source: "new", marker: "NEW_UNSIGNED")
            emit("unsigned_success_clears_previous_signed_url", harness.compiled?.name == "NEW_UNSIGNED" && harness.signedURL == nil, observe(harness)); reset()
        }

        do {
            let harness = WorkspaceHarness(); harness.document.text = "old"
            let old = ProbeCompilePlan(source: "old", outcome: .success("OLD_MANUAL"))
            CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: false) }
            await old.started.wait(); harness.document.text = "new"
            await old.release.release(); await task.value
            emit("manual_stale_success", harness.compiled == nil, observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "same"
            let old = ProbeCompilePlan(source: "same", outcome: .success("OLD_SAME"))
            CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await old.started.wait()
            await healthy(harness, source: "same", marker: "NEW_SAME")
            await old.release.release(); await task.value
            emit("same_source_replacement", harness.compiled?.name == "NEW_SAME", observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "A"
            let old = ProbeCompilePlan(source: "A", outcome: .success("OLD_A"))
            CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await old.started.wait()
            await healthy(harness, source: "B", marker: "NEW_B")
            await healthy(harness, source: "A", marker: "NEW_A")
            await old.release.release(); await task.value
            emit("source_aba_replacement", harness.compiled?.name == "NEW_A", observe(harness)); reset()
        }
        for name in ["changed_mode_without_new_request", "changed_name_without_new_request"] {
            let harness = WorkspaceHarness(); harness.document.text = "same"
            let old = ProbeCompilePlan(source: "same", outcome: .success("OLD_CONTEXT"))
            CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await old.started.wait()
            if name == "changed_mode_without_new_request" { harness.languageMode = .legacy }
            else { harness.fileDisplayName = "Renamed" }
            await old.release.release(); await task.value
            emit(name, harness.compiled == nil, observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "cancelled"
            let launch = ProbeGate()
            let old = ProbeCompilePlan(source: "cancelled", outcome: .success("CANCELLED_BEFORE_START"))
            await old.release.release()
            CherriCompiler.compilePlans.append(old)
            let before = CherriCompiler.compileCalls
            let task = Task { await launch.wait(); await harness.build(signed: false, liveBuild: true) }
            task.cancel(); await launch.release(); await task.value
            let calls = CherriCompiler.compileCalls - before
            // The queued controlled response is intentionally unused only when
            // the actual production method rejects cancellation before dispatch.
            CherriCompiler.compilePlans.removeAll()
            emit("pre_cancelled_request_does_not_compile", calls == 0 && harness.compiled == nil && !harness.isCompiling, ["actualCompileCalls": calls]); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "invalid"
            let plan = ProbeCompilePlan(source: "invalid", outcome: .generic)
            await plan.release.release(); CherriCompiler.compilePlans.append(plan)
            await harness.build(signed: false)
            emit("current_generic_error", harness.diagnostic != nil && harness.diagnostics.count == 1 && harness.compiled == nil, observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "old"
            let started = ProbeGate(), release = ProbeGate()
            harness.catalogStarted = started; harness.catalogRelease = release
            var old = ProbeCompilePlan(source: "old", outcome: .success("OLD_SIGNED"))
            old.signed = true; old.signedPayload = Data([1, 2, 3])
            await old.release.release(); CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: true) }
            await started.wait()
            await healthy(harness, source: "new", marker: "NEW_UNSIGNED")
            await release.release(); await task.value
            emit("stale_after_catalog_await_cannot_write", harness.compiled?.name == "NEW_UNSIGNED" && harness.signedURL == nil && harness.signedWrites == 0 && !harness.isSigning && !harness.isCompiling, observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "invalid"
            let held = CompilationDiagnostic(message: "HELD", line: 1, column: 1)
            harness.diagnostic = held; harness.diagnostics = [held]
            let compile = ProbeCompilePlan(source: "invalid", outcome: .diagnostic("CANCELLED_COMPILE"))
            let analysis = ProbeAnalyzePlan(source: "invalid", message: "CANCELLED_ANALYSIS")
            await compile.release.release()
            CherriCompiler.compilePlans.append(compile); CherriCompiler.analysisPlans.append(analysis)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await analysis.started.wait(); task.cancel()
            await analysis.release.release(); await task.value
            emit("cancelled_analysis_does_not_publish", harness.diagnostic?.message == "HELD" && harness.diagnostics.map(\.message) == ["HELD"], observe(harness)); reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "same"
            var plan = ProbeCompilePlan(source: "same", outcome: .success("CURRENT_SIGNED"))
            plan.signed = true; plan.signedPayload = Data([4, 5, 6])
            await plan.release.release(); CherriCompiler.compilePlans.append(plan)
            await harness.build(signed: true)
            emit("current_signed_adapter_publication", harness.compiled?.name == "CURRENT_SIGNED" && harness.signedWrites == 1 && harness.signedURL?.lastPathComponent == "CURRENT_SIGNED" && !harness.isSigning, observe(harness)); reset()
        }
    }

    static func completionControls() async {
        let original = CherriCompletionRequest(source: "sho", selection: NSRange(location: 3, length: 0))
        for name in ["current_completion", "different_source", "different_caret", "canonical_unicode", "cancelled_completion"] {
            let requested = name == "canonical_unicode" ? CherriCompletionRequest(source: "\u{00e9}", selection: NSRange(location: 1, length: 0)) : original
            let harness = CompletionHarness(requested)
            let plan = ProbeCompletionPlan(source: requested.source, label: "CONTROLLED_ITEM")
            CherriCompiler.completionPlans.append(plan)
            let task = Task { await harness.refreshContextualCompletions(for: requested) }
            await plan.started.wait()
            switch name {
            case "different_source": harness.completionRequest = CherriCompletionRequest(source: "tex", selection: NSRange(location: 3, length: 0))
            case "different_caret": harness.completionRequest = CherriCompletionRequest(source: "sho", selection: NSRange(location: 2, length: 0))
            case "canonical_unicode": harness.completionRequest = CherriCompletionRequest(source: "e\u{0301}", selection: NSRange(location: 1, length: 0))
            case "cancelled_completion": task.cancel()
            default: break
            }
            await plan.release.release(); await task.value
            let published = harness.contextualCompletions.map(\.label)
            let expected = name == "current_completion" ? ["CONTROLLED_ITEM"] : []
            emit(name, published == expected && (name == "current_completion" ? harness.completedRequest == requested : harness.completedRequest == nil), ["items": published, "completed": harness.completedRequest != nil]); reset()
        }
        let invalid = CherriCompletionRequest(source: "sho", selection: NSRange(location: 1, length: 1))
        let harness = CompletionHarness(invalid)
        await harness.refreshContextualCompletions(for: invalid)
        emit("selection_range_does_not_call_completion", harness.completedRequest == invalid && harness.contextualCompletions.isEmpty, ["completed": harness.completedRequest != nil]); reset()
    }

    static func documentContextControls() async {
        do {
            let harness = WorkspaceHarness()
            harness.fileURL = URL(fileURLWithPath: "/controlled-no-file-read/project/entry.cherri")
            harness.projectAssets.revision = 7
            harness.document.revision = 9
            let identity = harness.document.identity
            await healthy(harness, source: "context", marker: "CONTEXT")
            let observed = CherriCompiler.receivedBuildRequests.last
            let okay = observed?.document?.uri == harness.fileURL?.absoluteString
                && observed?.document?.documentID == identity
                && observed?.document?.revision == harness.document.revision
                && observed?.document?.assetRevision == 7
                && observed?.source == "context" && observed?.mode == "v2"
                && observed?.buildProfile == .debug
            var observation = observe(harness)
            observation["exactContextForwarded"] = okay
            emit("document_context_forwarded", okay && harness.compiled?.name == "CONTEXT", observation)
            reset()
        }
        for name in ["document_uri_change_drops_result", "document_identity_change_drops_result",
                     "document_revision_aba_drops_result", "asset_revision_change_drops_result"] {
            let harness = WorkspaceHarness()
            harness.fileURL = URL(fileURLWithPath: "/controlled-no-file-read/a/entry.cherri")
            harness.document.text = "same"
            let old = ProbeCompilePlan(source: "same", outcome: .success("STALE_CONTEXT"))
            CherriCompiler.compilePlans.append(old)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await old.started.wait()
            switch name {
            case "document_uri_change_drops_result":
                harness.fileURL = URL(fileURLWithPath: "/controlled-no-file-read/b/entry.cherri")
            case "document_identity_change_drops_result":
                harness.document.identity = UUID()
            case "document_revision_aba_drops_result":
                harness.document.text = "other"; harness.document.text = "same"
            default:
                harness.projectAssets.revision &+= 1
            }
            await old.release.release(); await task.value
            emit(name, harness.compiled == nil && harness.signedURL == nil && !harness.isCompiling,
                 observe(harness))
            reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "prepared"
            let preparation = ProbePreparationPlan()
            harness.projectAssets.plans.append(preparation)
            let plan = ProbeCompilePlan(source: "prepared", outcome: .success("PREPARED"))
            await plan.release.release(); CherriCompiler.compilePlans.append(plan)
            let before = CherriCompiler.compileCalls
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await preparation.started.wait()
            let busy = harness.isCompiling && !harness.isSigning
            let noEarlyCall = CherriCompiler.compileCalls == before
            await preparation.release.release(); await task.value
            var observation = observe(harness)
            observation["busyDuringPreparation"] = busy
            observation["noCompileBeforePreparation"] = noEarlyCall
            emit("preparation_owns_busy_indicator", busy && noEarlyCall
                 && harness.compiled?.name == "PREPARED" && !harness.isCompiling, observation)
            reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "failed"
            harness.compiled = CompiledShortcut(name: "OLD_ARTIFACT", plist: Data(), signedShortcut: Data())
            harness.signedURL = URL(fileURLWithPath: "/controlled-no-file-write/OLD_SIGNED")
            let preparation = ProbePreparationPlan(outcome: .diagnostic)
            await preparation.release.release(); harness.projectAssets.plans.append(preparation)
            let before = CherriCompiler.compileCalls
            await harness.build(signed: true, liveBuild: false)
            var observation = observe(harness)
            observation["compiledCallsDelta"] = CherriCompiler.compileCalls - before
            observation["hasSignedURL"] = harness.signedURL != nil
            observation["lastBuildOutcome"] = harness.lastBuildOutcome
            emit("preparation_failure_clears_old_artifacts",
                 CherriCompiler.compileCalls == before && harness.compiled == nil
                 && harness.signedURL == nil && !harness.isSigning && !harness.isCompiling
                 && harness.diagnostic?.message == "PROJECT_PREPARATION_FAILED"
                 && harness.diagnostics.map(\.message) == ["PROJECT_PREPARATION_FAILED"]
                 && harness.lastBuildOutcome == "Signing failed", observation)
            reset()
        }
        do {
            let harness = WorkspaceHarness(); harness.document.text = "cancelled"
            let preparation = ProbePreparationPlan()
            harness.projectAssets.plans.append(preparation)
            let before = CherriCompiler.compileCalls
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await preparation.started.wait(); task.cancel()
            await preparation.release.release(); await task.value
            emit("cancelled_preparation_does_not_publish",
                 CherriCompiler.compileCalls == before && harness.compiled == nil
                 && harness.diagnostic == nil && !harness.isCompiling, observe(harness))
            reset()
        }
        for failure in [false, true] {
            let harness = WorkspaceHarness(); harness.document.text = "old"
            let preparation = ProbePreparationPlan(outcome: failure ? .diagnostic : .ready)
            harness.projectAssets.plans.append(preparation)
            let oldTask = Task { await harness.build(signed: false, liveBuild: true) }
            await preparation.started.wait()
            harness.document.text = "new"
            let newer = ProbeCompilePlan(source: "new", outcome: .success("NEW_CONTEXT"))
            CherriCompiler.compilePlans.append(newer)
            let newTask = Task { await harness.build(signed: false, liveBuild: true) }
            await newer.started.wait()
            if failure {
                await newer.release.release(); await newTask.value
                await preparation.release.release(); await oldTask.value
                emit("old_preparation_failure_cannot_replace_new_result",
                     harness.compiled?.name == "NEW_CONTEXT" && harness.diagnostic == nil, observe(harness))
            } else {
                await preparation.release.release(); await oldTask.value
                let busy = harness.isCompiling
                await newer.release.release(); await newTask.value
                var observation = observe(harness); observation["busyWhileNewerPending"] = busy
                emit("old_preparation_cannot_clear_new_busy", busy
                     && harness.compiled?.name == "NEW_CONTEXT" && !harness.isCompiling, observation)
            }
            reset()
        }
        do {
            let harness = WorkspaceHarness()
            let preparation = ProbePreparationPlan(outcome: .cancelled)
            await preparation.release.release(); harness.projectAssets.plans.append(preparation)
            let before = CherriCompiler.compileCalls
            await harness.build(signed: false, liveBuild: false)
            emit("observer_cancellation_does_not_publish_diagnostic",
                 CherriCompiler.compileCalls == before && harness.compiled == nil
                 && harness.diagnostic == nil && harness.diagnostics.isEmpty
                 && !harness.isCompiling && !harness.isSigning, observe(harness))
            reset()
        }
        do {
            let harness = WorkspaceHarness()
            let preparation = ProbePreparationPlan(revisionAfter: 19)
            await preparation.release.release(); harness.projectAssets.plans.append(preparation)
            await healthy(harness, source: "after-observation", marker: "AFTER_OBSERVATION")
            let observed = CherriCompiler.receivedBuildRequests.last
            emit("observer_revision_captured_after_preparation",
                 observed?.document?.assetRevision == 19 && harness.compiled?.name == "AFTER_OBSERVATION",
                 observe(harness))
            reset()
        }
    }

    static func providerControls() async {
        do {
            let harness = WorkspaceHarness()
            harness.isActivatingActionsProvider = true
            let before = CherriCompiler.compileCalls
            await harness.build(signed: false, liveBuild: true)
            emit("provider_activation_blocks_build",
                 CherriCompiler.compileCalls == before && harness.projectAssets.calls == 0
                 && harness.diagnostic == nil && !harness.isCompiling, observe(harness))
            reset()
        }
        do {
            let harness = WorkspaceHarness()
            harness.document.text = "provider-source"
            harness.providerBuildIssues["provider-source"] = "PROVIDER_REQUIRES_ACTIVATION"
            harness.compiled = CompiledShortcut(name: "OLD", plist: Data(), signedShortcut: Data())
            harness.signedURL = URL(fileURLWithPath: "/controlled-no-file-write/OLD")
            let before = CherriCompiler.compileCalls
            await harness.build(signed: true)
            var observation = observe(harness)
            observation["hasSignedURL"] = harness.signedURL != nil
            emit("provider_issue_blocks_build",
                 CherriCompiler.compileCalls == before && harness.projectAssets.calls == 0
                 && harness.compiled == nil && harness.signedURL == nil
                 && harness.diagnostic?.message == "PROVIDER_REQUIRES_ACTIVATION"
                 && !harness.isSigning, observation)
            reset()
        }
        for changeGeneration in [true, false] {
            let harness = WorkspaceHarness()
            harness.document.text = "provider-source"
            let plan = ProbeCompilePlan(source: "provider-source", outcome: .success("STALE"))
            CherriCompiler.compilePlans.append(plan)
            let task = Task { await harness.build(signed: false, liveBuild: true) }
            await plan.started.wait()
            if changeGeneration {
                harness.actionsProviderSession.generation += 1
            } else {
                harness.providerBuildIssues["provider-source"] = "PROVIDER_BECAME_UNAVAILABLE"
            }
            await plan.release.release()
            await task.value
            var observation = observe(harness)
            observation["providerGeneration"] = harness.actionsProviderSession.generation
            observation["providerBuildIssue"] = harness.currentProviderBuildIssue ?? ""
            emit(changeGeneration ? "provider_generation_discards_build" : "provider_issue_discards_build",
                 harness.compiled == nil && harness.publishedBuildRequest == nil
                 && harness.diagnostic == nil && !harness.isCompiling, observation)
            reset()
        }
        let request = CherriCompletionRequest(source: "sho", selection: NSRange(location: 3, length: 0))
        for changeGeneration in [true, false] {
            let harness = CompletionHarness(request)
            harness.providerSession.generation = 1
            let label = "CONTROLLED_PROVIDER_ITEM"
            if !changeGeneration { harness.deniedProviderCompletions.insert(label) }
            let plan = ProbeCompletionPlan(source: request.source, label: label)
            CherriCompiler.completionPlans.append(plan)
            let task = Task { await harness.refreshContextualCompletions(for: request) }
            await plan.started.wait()
            if changeGeneration { harness.providerSession.generation += 1 }
            await plan.release.release()
            await task.value
            let published = harness.completedRequest == request
            let expectedGeneration: UInt64 = changeGeneration ? 0 : 1
            emit(changeGeneration ? "provider_generation_discards_completion" : "provider_filters_completion",
                 harness.contextualCompletions.isEmpty && published == !changeGeneration
                 && harness.completedProviderGeneration == expectedGeneration,
                 ["items": harness.contextualCompletions.map(\.label), "completed": published,
                  "completedGeneration": harness.completedProviderGeneration,
                  "providerGeneration": harness.providerSession.generation])
            reset()
        }
    }

    static func languageDocumentControls() async {
        do {
            let harness = WorkspaceHarness(); harness.document.text = "owned-invalid"
            let compile = ProbeCompilePlan(source: "owned-invalid", outcome: .diagnostic("CURRENT"))
            let analysis = ProbeAnalyzePlan(source: "owned-invalid", message: "OWNED_ANALYSIS")
            await compile.release.release(); await analysis.release.release()
            CherriCompiler.compilePlans.append(compile); CherriCompiler.analysisPlans.append(analysis)
            await harness.build(signed: false)
            let owners = CherriNativeLanguageDocuments.shared.analysisOwners
            emit("language_analysis_owner_forwarded",
                 owners == [harness.languageDocumentOwner]
                 && harness.diagnostics.map(\.message) == ["OWNED_ANALYSIS"],
                 ["exactOwner": owners == [harness.languageDocumentOwner],
                  "diagnostics": harness.diagnostics.map(\.message)])
            reset()
        }
        let request = CherriCompletionRequest(source: "sho", selection: NSRange(location: 3, length: 0))
        for name in ["language_completion_owner_forwarded",
                     "language_completion_owner_changed_drops_result",
                     "language_completion_document_changed_drops_result",
                     "language_completion_generation_changed_drops_result",
                     "language_completion_closed_owner_drops_result"] {
            let harness = CompletionHarness(request)
            let owner = harness.languageDocumentOwner!
            let plan = ProbeCompletionPlan(source: request.source, label: "OWNED_ITEM")
            CherriCompiler.completionPlans.append(plan)
            let task = Task { await harness.refreshContextualCompletions(for: request) }
            await plan.started.wait()
            switch name {
            case "language_completion_owner_changed_drops_result":
                harness.languageDocumentOwner = UUID()
            case "language_completion_document_changed_drops_result":
                harness.nativeEditorDocumentID = UUID()
            case "language_completion_generation_changed_drops_result":
                harness.languageDocuments.invalidate()
            case "language_completion_closed_owner_drops_result":
                harness.languageDocuments.close(owner: owner)
            default: break
            }
            await plan.release.release(); await task.value
            let accepted = name == "language_completion_owner_forwarded"
            let lookup = harness.completedLanguageLookup
            let exactLookup = lookup?.owner == owner && lookup?.sourcePosition == request
            let okay = accepted
                ? harness.contextualCompletions.map(\.label) == ["OWNED_ITEM"]
                    && harness.completedRequest == request && exactLookup
                : harness.contextualCompletions.isEmpty && harness.completedRequest == nil && lookup == nil
            emit(name, okay && harness.languageDocuments.completionOwners == [owner],
                 ["exactDispatchedOwner": harness.languageDocuments.completionOwners == [owner],
                  "items": harness.contextualCompletions.map(\.label),
                  "completed": harness.completedRequest != nil, "exactLookup": exactLookup])
            reset()
        }
        for missing in [true, false] {
            let harness = CompletionHarness(request)
            harness.languageDocumentOwner = missing ? nil : UUID()
            await harness.refreshContextualCompletions(for: request)
            emit(missing ? "language_completion_missing_owner_does_not_dispatch"
                         : "language_completion_unregistered_owner_does_not_dispatch",
                 harness.languageDocuments.completionOwners.isEmpty
                 && harness.contextualCompletions.isEmpty
                 && harness.completedLanguageLookup == nil && harness.completedRequest == request,
                 ["controlledBackendCalls": harness.languageDocuments.completionOwners.count,
                  "items": harness.contextualCompletions.map(\.label),
                  "completed": harness.completedRequest != nil])
            reset()
        }
    }

    static func checkDraftPublication() async {
        let harness = WorkspaceHarness()
        harness.document.text = "draft"
        let request = harness.currentBuildRequest
        let validation = CherriActionIdentityRevision(request: request)
        harness.structuralValidation = validation
        harness.historyRestoredRequest = request
        let before = CherriCompiler.compileCalls
        await harness.build(signed: true)
        precondition(!validation.prepared && CherriCompiler.compileCalls == before)
        harness.liveSourceEdits = CherriLiveSourceEdits(request: request, hasIncompleteExpression: true)
        await harness.build(signed: false)
        precondition(harness.diagnostic?.message == "Controlled draft issue" && harness.compiled == nil)
        precondition(harness.historyRestoredRequest == request && CherriCompiler.compileCalls == before)
        harness.liveSourceEdits = CherriLiveSourceEdits(request: request, hasIncompleteExpression: false)
        await healthy(harness, source: request.source, marker: "ADOPTED")
        precondition(validation.prepared && harness.compiled?.name == "ADOPTED")
        precondition(harness.restoredIDs == [0: validation.actionID])
        precondition(harness.restoredIDsSelection == Set([validation.actionID.uuidString]))
        precondition(harness.historyRestoredRequest == nil && harness.structuralValidation == nil)
        precondition(harness.liveSourceEdits == nil && harness.diagnostics.isEmpty)
        reset()
    }

    static func main() async {
        await workspaceControls()
        await additionalWorkspaceControls()
        await documentContextControls()
        await completionControls()
        await providerControls()
        await languageDocumentControls()
        await checkDraftPublication()
        precondition(controls == 52)
        print("{\"event\":\"summary\",\"controls\":\(controls),\"failed\":\(failures),\"uiExecuted\":false,\"realCompilerExecuted\":false}")
        if failures != 0 { exit(1) }
    }
}
