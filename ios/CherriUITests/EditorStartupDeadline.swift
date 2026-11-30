import Foundation

/// One budget for the existing window, document and editor readiness waits.
/// The budget observes only fixed control state and never opens a second document.
enum CherriEditorStartupControlScope: String {
    case documentAndEditor = "document-and-editor"
    case editorOnly = "editor-only"

    /// Only pre-tap authorization needs a fresh creation-control query.
    /// Keep that query before the editor query so editor absence is observed last.
    func resolve<Control>(creation: () -> [Control], editor: () -> [Control])
        -> (creation: [Control], editors: [Control]) {
        let creationControls = self == .documentAndEditor ? creation() : []
        return (creationControls, editor())
    }
}

struct CherriEditorStartupObservation {
    let windowExists: Bool
    let appRunningForeground: Bool
    let createDocumentExists: Bool
    let createDocumentHittable: Bool
    let editorExists: Bool
    let editorHittable: Bool
    let controlScope: CherriEditorStartupControlScope

    init(windowExists: Bool, appRunningForeground: Bool,
         createDocumentExists: Bool, createDocumentHittable: Bool,
         editorExists: Bool, editorHittable: Bool,
         controlScope: CherriEditorStartupControlScope = .documentAndEditor) {
        self.windowExists = windowExists
        self.appRunningForeground = appRunningForeground
        self.createDocumentExists = createDocumentExists
        self.createDocumentHittable = createDocumentHittable
        self.editorExists = editorExists
        self.editorHittable = editorHittable
        self.controlScope = controlScope
    }

    var interactiveEditor: Bool {
        windowExists && appRunningForeground && editorExists && editorHittable
    }

    /// A completed predicate supplies the full control observation. A fresh
    /// foreground check may invalidate it, but cannot repair a missing field.
    func recheckingForeground(_ foreground: Bool) -> Self {
        Self(windowExists: windowExists,
             appRunningForeground: appRunningForeground && foreground,
             createDocumentExists: createDocumentExists,
             createDocumentHittable: createDocumentHittable,
             editorExists: editorExists, editorHittable: editorHittable, controlScope: controlScope)
    }

    /// Creation controls are deliberately unobserved after our single claimed tap.
    /// A unique editor still requires its current window, foreground and hit test.
    static func matchedEditor(windowExists: Bool, appRunningForeground: Bool,
                              editorCount: Int, editorHittable: () -> Bool) -> Self {
        let canInspect = windowExists && appRunningForeground && editorCount == 1
        return Self(windowExists: windowExists, appRunningForeground: appRunningForeground,
                    createDocumentExists: false, createDocumentHittable: false,
                    editorExists: editorCount > 0, editorHittable: canInspect && editorHittable(),
                    controlScope: .editorOnly)
    }

    /// The caller has already evaluated one query restricted to the two fixed
    /// startup controls. Never resolve a missing element to ask if it is hittable.
    /// Ambiguous controls cannot authorize a tap or an interactive editor.
    static func matchedControls(windowExists: Bool, appRunningForeground: Bool,
                                createDocumentCount: Int, editorCount: Int,
                                unexpectedControlCount: Int = 0,
                                createDocumentHittable: () -> Bool,
                                editorHittable: () -> Bool) -> Self {
        let unambiguous = (0...1).contains(createDocumentCount) && (0...1).contains(editorCount) &&
            unexpectedControlCount == 0
        let canInspect = windowExists && appRunningForeground && unambiguous
        return Self(
            windowExists: windowExists, appRunningForeground: appRunningForeground,
            createDocumentExists: createDocumentCount > 0,
            createDocumentHittable: canInspect && createDocumentCount == 1 && createDocumentHittable(),
            editorExists: editorCount > 0,
            editorHittable: canInspect && editorCount == 1 && editorHittable())
    }
}

/// Retain only the last predicate evaluation in one bounded readiness wait. The
/// successful evaluation already queried every required control; querying the
/// same controls again can consume the remaining startup allowance. This is not
/// a readiness cache across waits: failure clears the candidate and completion
/// consumes it once. Locks protect values only, never accessibility queries.
final class CherriEditorStartupWaitObservation<Value> {
    enum Phase { case document, editor }
    private let phase: Phase
    private let lock = NSLock()
    private var candidate: Value?
    private var finished = false

    init(phase: Phase) { self.phase = phase }

    func record(_ value: Value, state: CherriEditorStartupObservation) -> Bool {
        let ready: Bool
        switch phase {
        case .document:
            ready = state.controlScope == .documentAndEditor && state.windowExists && state.appRunningForeground &&
                (state.editorExists || (state.createDocumentExists && state.createDocumentHittable))
        case .editor:
            ready = state.interactiveEditor
        }
        lock.lock()
        defer { lock.unlock() }
        guard !finished else { return false }
        candidate = ready ? value : nil
        return ready
    }

    func takeCompleted(waitCompleted: Bool) -> Value? {
        lock.lock()
        defer { lock.unlock() }
        guard !finished else { return nil }
        finished = true
        let value = candidate
        candidate = nil
        return waitCompleted ? value : nil
    }
}

struct CherriEditorStartupDeadline {
    // Original staged wait allowance: window10 + initial editor2 + document6 + editor10.
    // This is an acceptance/wait budget; a blocked AX call may finish later and fail.
    static let budgetSeconds: TimeInterval = 28
    private let startedAt: TimeInterval
    var diagnosticStartedAt: TimeInterval { startedAt }
    private let now: () -> TimeInterval
    private(set) var documentCreationIssued = false

    init(now: @escaping () -> TimeInterval = { ProcessInfo.processInfo.systemUptime }) {
        self.now = now
        self.startedAt = now()
    }

    private var elapsed: TimeInterval? {
        let value = now() - startedAt
        return value.isFinite && value >= 0 ? value : nil
    }

    var elapsedMilliseconds: Int {
        guard let elapsed else { return 120_000 }
        return Int(min(120_000, elapsed * 1_000))
    }

    func remaining(maximum: TimeInterval = budgetSeconds) -> TimeInterval {
        guard maximum.isFinite, maximum >= 0, let elapsed else { return 0 }
        return min(maximum, max(0, Self.budgetSeconds - elapsed))
    }

    /// An already interactive creation control needs a fresh pre-tap check,
    /// not another wait for an absent editor or the same ready button.
    func needsDocumentWait(_ state: CherriEditorStartupObservation) -> Bool {
        state.controlScope == .documentAndEditor && !documentCreationIssued && remaining() > 0 && state.windowExists && state.appRunningForeground &&
            !state.editorExists && !(state.createDocumentExists && state.createDocumentHittable)
    }

    mutating func claimDocumentCreation(_ state: CherriEditorStartupObservation) -> Bool {
        guard state.controlScope == .documentAndEditor, !documentCreationIssued, remaining() > 0,
              state.windowExists, state.appRunningForeground,
              state.createDocumentExists, state.createDocumentHittable,
              !state.editorExists else { return false }
        documentCreationIssued = true
        return true
    }

    func accepts(_ state: CherriEditorStartupObservation, waitCompleted: Bool) -> Bool {
        guard let elapsed, elapsed <= Self.budgetSeconds else { return false }
        return waitCompleted && state.interactiveEditor
    }
}


/// Evaluate current UI state before paying the predicate expectation's polling
/// delay. The same absolute deadline includes both this read and any later wait.
enum CherriDeadlinePredicateWait {
    static func evaluate(
        deadline: TimeInterval,
        now: () -> TimeInterval = { ProcessInfo.processInfo.systemUptime },
        predicate: () throws -> Bool,
        waiting: (TimeInterval) throws -> Bool
    ) rethrows -> Bool {
        let started = now()
        guard deadline.isFinite, started.isFinite, started < deadline else { return false }
        let ready = try predicate()
        let observed = now()
        guard observed.isFinite, observed >= started, observed <= deadline else { return false }
        if ready { return true }
        let remaining = deadline - observed
        guard remaining.isFinite, remaining > 0 else { return false }
        let completed = try waiting(remaining)
        let finished = now()
        return completed && finished.isFinite && finished >= observed && finished <= deadline
    }
}

/// Evaluate synchronous startup accessibility observations outside an XCTest
/// predicate waiter. A waiter can cancel an in-flight AX query when its timer
/// expires. This loop never converts that cancellation into a readiness result.
/// It admits only observations completed by the same absolute deadline; an AX
/// call may still block past that deadline and must then fail. The outer test
/// and process timeouts remain responsible for execution bounds.
enum CherriEditorStartupPollingWait {
    /// Keep the native default call nonthrowing when its predicate is nonthrowing.
    /// Passing this literal pause explicitly lets rethrows depend on the predicate;
    /// a default argument typed as throwing would make every omitted-pause call throw.
    static func evaluate(
        deadline: TimeInterval,
        now: () -> TimeInterval = { ProcessInfo.processInfo.systemUptime },
        predicate: () throws -> Bool
    ) rethrows -> Bool {
        try evaluate(deadline: deadline, now: now, pause: {
            RunLoop.current.run(until: Date(timeIntervalSinceNow: $0))
        }, predicate: predicate)
    }

    static func evaluate(
        deadline: TimeInterval,
        now: () -> TimeInterval = { ProcessInfo.processInfo.systemUptime },
        pause: (TimeInterval) throws -> Void,
        predicate: () throws -> Bool
    ) rethrows -> Bool {
        var previous = now()
        guard deadline.isFinite, previous.isFinite, previous < deadline else { return false }
        while previous < deadline {
            let started = now()
            guard started.isFinite, started >= previous, started < deadline else { return false }
            let ready = try predicate()
            let observed = now()
            guard observed.isFinite, observed >= started, observed <= deadline else { return false }
            if ready { return true }
            let remaining = deadline - observed
            guard remaining.isFinite, remaining > 0 else { return false }
            try pause(min(0.1, remaining))
            let resumed = now()
            guard resumed.isFinite, resumed > observed, resumed <= deadline else { return false }
            previous = resumed
        }
        return false
    }
}
