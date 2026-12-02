// Concatenate after EditorStartupDeadline.swift, then execute with Swift.
// These are controls for the actual helper, not Apple UI execution evidence.
final class StartupTestClock { var value: TimeInterval = 0 }
var checked = 0
func check(_ value: Bool, _ label: String) {
    guard value else { fatalError("FAIL: " + label) }
    checked += 1
}
let readyState = CherriEditorStartupObservation(
    windowExists: true, appRunningForeground: true,
    createDocumentExists: false, createDocumentHittable: false,
    editorExists: true, editorHittable: true)
let creationState = CherriEditorStartupObservation(
    windowExists: true, appRunningForeground: true,
    createDocumentExists: true, createDocumentHittable: true,
    editorExists: false, editorHittable: false)
let clock = StartupTestClock()
var budget = CherriEditorStartupDeadline(now: { clock.value })
check(budget.remaining() == 28, "original total budget")
check(budget.remaining(maximum: 10) == 10, "stage remains bounded")
clock.value = 4
check(budget.remaining() == 24, "unused earlier time reaches final transition")
check(budget.claimDocumentCreation(creationState), "first owned creation allowed")
check(!budget.claimDocumentCreation(creationState), "second creation refused")
clock.value = 16
check(budget.accepts(readyState, waitCompleted: true), "real ready state within shared budget")
check(!budget.accepts(readyState, waitCompleted: false), "expired wait cannot claim success")
let states = [
    CherriEditorStartupObservation(windowExists: false, appRunningForeground: true, createDocumentExists: false, createDocumentHittable: false, editorExists: true, editorHittable: true),
    CherriEditorStartupObservation(windowExists: true, appRunningForeground: false, createDocumentExists: false, createDocumentHittable: false, editorExists: true, editorHittable: true),
    CherriEditorStartupObservation(windowExists: true, appRunningForeground: true, createDocumentExists: false, createDocumentHittable: false, editorExists: false, editorHittable: true),
    CherriEditorStartupObservation(windowExists: true, appRunningForeground: true, createDocumentExists: false, createDocumentHittable: false, editorExists: true, editorHittable: false),
]
for (index, state) in states.enumerated() {
    check(!budget.accepts(state, waitCompleted: true), "current required state missing \(index)")
}
clock.value = 28.001
check(!budget.accepts(readyState, waitCompleted: true), "late interactive editor rejected")
check(budget.remaining() == 0, "expired budget cannot authorize another wait")
let expiredClock = StartupTestClock()
var expired = CherriEditorStartupDeadline(now: { expiredClock.value })
expiredClock.value = 29
check(!expired.claimDocumentCreation(creationState), "late creation rejected")
let raceClock = StartupTestClock()
var race = CherriEditorStartupDeadline(now: { raceClock.value })
raceClock.value = 2
let editorAppeared = CherriEditorStartupObservation(
    windowExists: true, appRunningForeground: true,
    createDocumentExists: true, createDocumentHittable: true,
    editorExists: true, editorHittable: true)
check(!race.claimDocumentCreation(editorAppeared), "editor arriving during creation wait forbids a tap")
check(!race.documentCreationIssued, "co-present editor and button issue no creation")
check(race.accepts(editorAppeared, waitCompleted: true), "appeared editor can pass final readiness")
let invalidClock = StartupTestClock()
invalidClock.value = 10
let invalid = CherriEditorStartupDeadline(now: { invalidClock.value })
invalidClock.value = 9
check(invalid.remaining() == 0, "clock reversal fails closed")
check(!invalid.accepts(readyState, waitCompleted: true), "clock reversal cannot authorize readiness")
invalidClock.value = .nan
check(invalid.remaining() == 0, "nonfinite clock fails closed")
clock.value = 20
check(budget.remaining(maximum: -1) == 0, "negative wait refused")
check(budget.remaining(maximum: .nan) == 0, "nonfinite wait refused")
check(budget.elapsedMilliseconds == 20_000, "observed monotonic time retained")
// Actual policy used by ensureEditorReady. These times come from the K run;
// they establish local control flow only, never a repaired Apple UI result.
let fastClock = StartupTestClock()
var fast = CherriEditorStartupDeadline(now: { fastClock.value })
fastClock.value = 4.743
check(!fast.needsDocumentWait(creationState), "ready Create Document must not trigger another wait")
check(!fast.needsDocumentWait(editorAppeared), "existing editor bypasses creation wait")
var waits = 0
if fast.needsDocumentWait(creationState) { waits += 1; fastClock.value += 26 }
check(waits == 0, "ready observation avoids the reproduced redundant waiting path")
check(fast.claimDocumentCreation(creationState), "fresh creation state is actionable before the unchanged deadline")
check(!fast.claimDocumentCreation(creationState), "optimized path still permits only one tap")
let pendingCreation = CherriEditorStartupObservation(
    windowExists: true, appRunningForeground: true,
    createDocumentExists: true, createDocumentHittable: false,
    editorExists: false, editorHittable: false)
var pending = CherriEditorStartupDeadline(now: { fastClock.value })
check(pending.needsDocumentWait(pendingCreation), "non-hittable control still needs real readiness")
check(!fast.needsDocumentWait(pendingCreation), "already-issued creation does not start another document wait")
check(!pending.claimDocumentCreation(pendingCreation), "non-hittable control never authorizes a tap")
check(!pending.needsDocumentWait(states[0]), "missing window does not enter another wait")
check(!pending.needsDocumentWait(states[1]), "background app does not enter another wait")
fastClock.value = 28.001
check(!fast.needsDocumentWait(pendingCreation), "expired total budget cannot start a control wait")
check(!fast.claimDocumentCreation(creationState), "optimized path cannot issue a late tap")
check(!fast.accepts(readyState, waitCompleted: true), "optimized path still rejects late readiness")
check(!pending.claimDocumentCreation(editorAppeared), "editor arriving during wait remains protected")

// The production observer evaluates a filtered query once, then invokes these
// hit-test closures only for unique matches. An absent control has no AX lookup.
var creationHitQueries = 0
var editorHitQueries = 0
func matched(_ creates: Int, _ editors: Int, unexpected: Int = 0,
             window: Bool = true, foreground: Bool = true) -> CherriEditorStartupObservation {
    CherriEditorStartupObservation.matchedControls(
        windowExists: window, appRunningForeground: foreground,
        createDocumentCount: creates, editorCount: editors, unexpectedControlCount: unexpected,
        createDocumentHittable: { creationHitQueries += 1; return true },
        editorHittable: { editorHitQueries += 1; return true })
}
let queryClock = StartupTestClock()
var queryBudget = CherriEditorStartupDeadline(now: { queryClock.value })
let missingControls = matched(0, 0)
check(creationHitQueries == 0 && editorHitQueries == 0, "zero matches never resolve missing controls")
check(!queryBudget.claimDocumentCreation(missingControls), "zero results cannot authorize a tap")
check(!queryBudget.accepts(missingControls, waitCompleted: true), "zero results cannot authorize readiness")
check(queryBudget.needsDocumentWait(missingControls), "no known control requires a real wait")
let soleCreation = matched(1, 0)
check(creationHitQueries == 1 && editorHitQueries == 0, "ready creation never resolves absent editor")
check(!queryBudget.needsDocumentWait(soleCreation), "current ready control does not require another observation wait")
check(queryBudget.claimDocumentCreation(soleCreation), "unique ready creation can be tapped once")
check(!queryBudget.claimDocumentCreation(soleCreation), "same current observation cannot tap twice")
let soleEditor = matched(0, 1)
check(creationHitQueries == 1 && editorHitQueries == 1, "ready editor never resolves absent creation")
check(queryBudget.accepts(soleEditor, waitCompleted: true), "unique editor plus completed wait is valid")
check(!queryBudget.accepts(soleEditor, waitCompleted: false), "query result never substitutes for completed wait")
let coPresent = matched(1, 1)
var coPresentBudget = CherriEditorStartupDeadline(now: { queryClock.value })
check(!coPresentBudget.claimDocumentCreation(coPresent), "same filtered result sees editor and forbids second document")
check(!coPresentBudget.documentCreationIssued, "co-presence leaves creation unissued")
check(coPresentBudget.accepts(coPresent, waitCompleted: true), "co-present unique editor may complete readiness")
for (creates, editors, unexpected) in [(2, 0, 0), (0, 2, 0), (2, 1, 0), (1, 2, 0), (1, 0, 1), (0, 1, 1), (-1, 0, 0), (0, -1, 0)] {
    let before = creationHitQueries + editorHitQueries
    let ambiguous = matched(creates, editors, unexpected: unexpected)
    var ambiguousBudget = CherriEditorStartupDeadline(now: { queryClock.value })
    check(creationHitQueries + editorHitQueries == before, "ambiguous query must not resolve or hit-test a candidate")
    check(!ambiguousBudget.claimDocumentCreation(ambiguous), "ambiguous candidate never authorizes creation")
    check(!ambiguousBudget.accepts(ambiguous, waitCompleted: true), "ambiguous candidate never authorizes readiness")
}
for (window, foreground) in [(false, true), (true, false)] {
    let before = creationHitQueries + editorHitQueries
    let unavailable = matched(1, 1, window: window, foreground: foreground)
    check(creationHitQueries + editorHitQueries == before, "unavailable app does not query candidate hittability")
    check(!coPresentBudget.accepts(unavailable, waitCompleted: true), "current window and foreground remain mandatory")
}
queryClock.value = 28.001
var lateCreationBudget = CherriEditorStartupDeadline(now: { queryClock.value })
queryClock.value += 28.001
check(!lateCreationBudget.claimDocumentCreation(soleCreation), "query completing after deadline cannot authorize tap")
check(!coPresentBudget.accepts(soleEditor, waitCompleted: true), "late resolved editor cannot authorize readiness")

// Consume the actual successful predicate once, without querying the full AX
// tree again. D03's original wait returned at 3.750s; its redundant known-control
// query then took 20.684s. This reproduces the orchestration decision locally,
// not the simulator timing or a repaired feature result.
let observedClock = StartupTestClock()
var observedBudget = CherriEditorStartupDeadline(now: { observedClock.value })
let documentWait = CherriEditorStartupWaitObservation<String>(phase: .document)
var fullQueries = 0
fullQueries += 1
observedClock.value = 3.750
check(documentWait.record("owned-create-element", state: creationState), "actual document predicate observes an actionable control")
let completedDocument = documentWait.takeCompleted(waitCompleted: true)
check(completedDocument == "owned-create-element", "completed wait retains the same element identity")
check(fullQueries == 1, "taking the completed observation performs no second AX query")
check(observedBudget.claimDocumentCreation(creationState.recheckingForeground(true)), "completed observation authorizes one timely owned tap")
check(!observedBudget.claimDocumentCreation(creationState), "completed observation cannot issue a second document")
check(documentWait.takeCompleted(waitCompleted: true) == nil, "completed observation is consumed once")
check(!documentWait.record("late-element", state: creationState), "closed wait rejects a late predicate callback")

let staleWait = CherriEditorStartupWaitObservation<String>(phase: .editor)
check(staleWait.record("ready", state: readyState), "first ready predicate is captured")
check(!staleWait.record("lost-editor", state: states[2]), "later failed predicate invalidates readiness")
check(staleWait.takeCompleted(waitCompleted: true) == nil, "stale earlier success cannot be consumed")
let timedOutWait = CherriEditorStartupWaitObservation<String>(phase: .editor)
check(timedOutWait.record("ready", state: readyState), "timed-out control has a positive observation")
check(timedOutWait.takeCompleted(waitCompleted: false) == nil, "positive observation cannot substitute for actual completed wait")
check(timedOutWait.takeCompleted(waitCompleted: true) == nil, "timeout cannot later be relabeled completed")
let emptyWait = CherriEditorStartupWaitObservation<String>(phase: .editor)
check(emptyWait.takeCompleted(waitCompleted: true) == nil, "completed result with no predicate observation fails closed")
let anotherWait = CherriEditorStartupWaitObservation<String>(phase: .editor)
check(anotherWait.takeCompleted(waitCompleted: true) == nil, "one phase cannot borrow another phase's observed state")

let editorWait = CherriEditorStartupWaitObservation<CherriEditorStartupObservation>(phase: .editor)
observedClock.value = 20
check(editorWait.record(readyState, state: readyState), "full interactive-editor predicate is mandatory")
let completedEditor = editorWait.takeCompleted(waitCompleted: true)!
check(observedBudget.accepts(completedEditor.recheckingForeground(true), waitCompleted: true), "completed predicate and fresh foreground may pass before original deadline")
check(!observedBudget.accepts(completedEditor.recheckingForeground(false), waitCompleted: true), "foreground loss after predicate rejects success")
check(!states[1].recheckingForeground(true).interactiveEditor, "fresh foreground never repairs an earlier unavailable observation")
for (index, state) in states.enumerated() {
    check(!state.recheckingForeground(true).interactiveEditor, "foreground refresh cannot repair missing readiness field \(index)")
}
observedClock.value = 28.001
check(!observedBudget.accepts(completedEditor.recheckingForeground(true), waitCompleted: true), "decision after deadline rejects an earlier timely observation")
check(!observedBudget.claimDocumentCreation(creationState.recheckingForeground(true)), "foreground check finishing late cannot authorize a tap")

let coPresentWait = CherriEditorStartupWaitObservation<CherriEditorStartupObservation>(phase: .document)
var noSecondDocument = CherriEditorStartupDeadline()
check(coPresentWait.record(coPresent, state: coPresent), "editor arriving during document wait is retained")
let coPresentCompleted = coPresentWait.takeCompleted(waitCompleted: true)!
check(!noSecondDocument.claimDocumentCreation(coPresentCompleted), "co-present editor and button still forbid a document tap")
for (creates, editors, unexpected) in [(0, 0, 0), (2, 0, 0), (0, 2, 0), (1, 0, 1), (0, 1, 1)] {
    let rejected = matched(creates, editors, unexpected: unexpected)
    let waiting = CherriEditorStartupWaitObservation<CherriEditorStartupObservation>(phase: .editor)
    check(!waiting.record(rejected, state: rejected), "empty or ambiguous matched controls cannot satisfy editor predicate")
    check(waiting.takeCompleted(waitCompleted: true) == nil, "empty or ambiguous result cannot be borrowed at completion")
    var tapBudget = CherriEditorStartupDeadline()
    check(!tapBudget.claimDocumentCreation(rejected), "empty or ambiguous result cannot authorize a tap")
}

// The production query resolver now uses only the editor after the owned tap.
// Query counts prove the eliminated work; these controlled timings are not iOS evidence.
var phaseQueries: [String] = []
let fullControls = CherriEditorStartupControlScope.documentAndEditor.resolve(
    creation: { phaseQueries.append("creation"); return ["owned-create"] },
    editor: { phaseQueries.append("editor"); return ["owned-editor"] })
check(phaseQueries == ["creation", "editor"], "pre-tap queries preserve full scope and editor-last order")
check(fullControls.creation == ["owned-create"] && fullControls.editors == ["owned-editor"],
      "pre-tap resolver retains exact control identities")
phaseQueries = []
let editorControls = CherriEditorStartupControlScope.editorOnly.resolve(
    creation: { phaseQueries.append("creation"); return ["unexpected-create"] },
    editor: { phaseQueries.append("editor"); return ["owned-editor"] })
check(phaseQueries == ["editor"], "post-tap editor scope never executes the creation query")
check(editorControls.creation.isEmpty && editorControls.editors == ["owned-editor"],
      "editor scope retains only the current editor identity")
var scopedHitQueries = 0
func editorScoped(_ count: Int, window: Bool = true, foreground: Bool = true) -> CherriEditorStartupObservation {
    .matchedEditor(windowExists: window, appRunningForeground: foreground, editorCount: count,
                   editorHittable: { scopedHitQueries += 1; return true })
}
let scopedReady = editorScoped(1)
check(scopedReady.interactiveEditor && scopedHitQueries == 1, "unique editor receives its actual hit test")
check(scopedReady.controlScope == .editorOnly && !scopedReady.createDocumentExists &&
      !scopedReady.createDocumentHittable, "editor-only scope explicitly records unobserved creation controls")
check(scopedReady.recheckingForeground(true).controlScope == .editorOnly, "foreground refresh preserves query scope")
for count in [0, 2, -1] {
    let before = scopedHitQueries
    let unavailable = editorScoped(count)
    check(!unavailable.interactiveEditor && scopedHitQueries == before,
          "missing or ambiguous editor cannot be hit-tested or accepted")
}
for (window, foreground) in [(false, true), (true, false)] {
    let before = scopedHitQueries
    let unavailable = editorScoped(1, window: window, foreground: foreground)
    check(!unavailable.interactiveEditor && scopedHitQueries == before,
          "editor scope retains fresh window and foreground requirements")
}
let scopeClock = StartupTestClock()
var scopeBudget = CherriEditorStartupDeadline(now: { scopeClock.value })
let forgedCreationInEditorScope = CherriEditorStartupObservation(
    windowExists: true, appRunningForeground: true, createDocumentExists: true,
    createDocumentHittable: true, editorExists: false, editorHittable: false, controlScope: .editorOnly)
check(!scopeBudget.claimDocumentCreation(forgedCreationInEditorScope),
      "an editor-only snapshot cannot authorize document creation")
check(!scopeBudget.needsDocumentWait(forgedCreationInEditorScope),
      "an editor-only snapshot cannot start a document wait")
let scopedDocumentWait = CherriEditorStartupWaitObservation<String>(phase: .document)
check(!scopedDocumentWait.record("borrowed", state: scopedReady),
      "document wait cannot borrow editor-only scope")
check(scopedDocumentWait.takeCompleted(waitCompleted: true) == nil,
      "completed document result without full scope cannot be consumed")
let scopedEditorWait = CherriEditorStartupWaitObservation<CherriEditorStartupObservation>(phase: .editor)
check(scopedEditorWait.record(scopedReady, state: scopedReady), "editor predicate accepts its full required observation")
let scopedCompleted = scopedEditorWait.takeCompleted(waitCompleted: true)!
scopeClock.value = 27.999
check(scopeBudget.accepts(scopedCompleted.recheckingForeground(true), waitCompleted: true),
      "scoped completed editor is accepted within the original 28 seconds")
check(!scopeBudget.accepts(scopedCompleted.recheckingForeground(false), waitCompleted: true),
      "foreground lost after the scoped predicate still rejects readiness")
check(!scopeBudget.accepts(scopedCompleted, waitCompleted: false),
      "scoped positive observation cannot replace a completed XCTest wait")
scopeClock.value = 28.001
check(!scopeBudget.accepts(scopedCompleted, waitCompleted: true),
      "late scoped editor still fails the unchanged 28 second deadline")
check(scopedEditorWait.takeCompleted(waitCompleted: true) == nil,
      "scoped observation still permits only one consumption")


// E07 calls the same real bounded helper as these controls. The clock and
// waiter are injected only here; no control supplies an actual UI result.
let paneClock = StartupTestClock()
var paneReads = 0
var paneWaits = 0
check(CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value }, predicate: {
    paneReads += 1
    paneClock.value = 0.4
    return true
}, waiting: { _ in paneWaits += 1; return false }), "current ready state avoids a polling delay")
check(paneReads == 1 && paneWaits == 0, "early readiness uses exactly one real predicate and no waiter")

paneClock.value = 0
var remainingAllowance: TimeInterval?
var laterReady = false
let panePredicate = { () -> Bool in
    paneReads += 1
    paneClock.value += 0.7
    return laterReady
}
check(CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
    predicate: panePredicate, waiting: { remaining in
        paneWaits += 1
        remainingAllowance = remaining
        laterReady = true
        return panePredicate()
    }), "later readiness still requires a completed real predicate wait")
check(remainingAllowance == 2.3 && paneClock.value == 1.4,
      "initial predicate cost is subtracted from the same three second deadline")

paneClock.value = 0
var forbiddenWaits = 0
check(!CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
    predicate: { paneClock.value = 3.001; return true },
    waiting: { _ in forbiddenWaits += 1; return true }),
    "an immediate predicate returning late cannot authorize success")
check(forbiddenWaits == 0, "late immediate result cannot start another wait")

paneClock.value = 0
check(CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
    predicate: { paneClock.value = 3; return true }, waiting: { _ in false }),
    "exact original deadline remains inclusive for a completed observation")

paneClock.value = 3
let readsBeforeExpired = paneReads
check(!CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
    predicate: { paneReads += 1; return true }, waiting: { _ in true }),
    "expired entry cannot query or wait")
check(paneReads == readsBeforeExpired, "expired entry does not issue an extra accessibility read")

paneClock.value = 0
check(!CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
    predicate: { paneClock.value = 0.5; return false },
    waiting: { remaining in
        check(remaining == 2.5, "never-ready wait receives only the remaining allowance")
        paneClock.value = 3
        return false
    }), "never-ready wait remains a failure at the original deadline")

paneClock.value = 0
var falseWaitReads = 0
check(!CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
    predicate: { falseWaitReads += 1; return false }, waiting: { _ in false }),
    "incomplete waiter cannot claim success")
check(falseWaitReads == 1, "failure is not repaired by a post-timeout predicate reread")

paneClock.value = 0
check(!CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
    predicate: { false }, waiting: { _ in paneClock.value = 3.001; return true }),
    "late completed waiter cannot exceed three seconds")
paneClock.value = 1
check(!CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
    predicate: { paneClock.value = 0.5; return true }, waiting: { _ in true }),
    "clock reversal during the immediate read fails closed")
paneClock.value = 1
check(!CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
    predicate: { false }, waiting: { _ in paneClock.value = 0.5; return true }),
    "clock reversal during waiting fails closed")
for invalid in [TimeInterval.nan, TimeInterval.infinity, -TimeInterval.infinity] {
    paneClock.value = 0
    check(!CherriDeadlinePredicateWait.evaluate(deadline: invalid, now: { paneClock.value },
        predicate: { true }, waiting: { _ in true }), "nonfinite deadline cannot authorize readiness")
    paneClock.value = invalid
    check(!CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
        predicate: { true }, waiting: { _ in true }), "nonfinite clock cannot authorize readiness")
}

enum PaneObservationError: Error { case unavailable }
paneClock.value = 0
do {
    _ = try CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
        predicate: { throw PaneObservationError.unavailable }, waiting: { _ in true })
    fatalError("FAIL: immediate observation error was swallowed")
} catch PaneObservationError.unavailable {
    check(true, "immediate observation error propagates without acceptance")
}
do {
    _ = try CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { paneClock.value },
        predicate: { false }, waiting: { _ in throw PaneObservationError.unavailable })
    fatalError("FAIL: waiter error was swallowed")
} catch PaneObservationError.unavailable {
    check(true, "waiter error propagates without acceptance")
}

// The C1 native failure interrupted a synchronous AX enumeration inside the
// document predicate waiter. These synthetic clocks exercise only the new
// startup wait policy; they do not reproduce or claim Apple accessibility speed.
let pollingClock = StartupTestClock()
var pollingReads = 0
var pollingPauses: [TimeInterval] = []
let pollingDocument = CherriEditorStartupWaitObservation<String>(phase: .document)
let pollingCompleted = CherriEditorStartupPollingWait.evaluate(deadline: 6,
    now: { pollingClock.value }, pause: { duration in
        pollingPauses.append(duration)
        pollingClock.value += duration
    }, predicate: {
        pollingReads += 1
        pollingClock.value = 5.5
        return pollingDocument.record("bound-creation", state: creationState)
    })
check(pollingCompleted && pollingReads == 1 && pollingPauses.isEmpty,
      "startup evaluates synchronous observations immediately without a nested waiter")
check(pollingDocument.takeCompleted(waitCompleted: pollingCompleted) == "bound-creation",
      "timely completed polling retains its own observed element")
check(pollingDocument.takeCompleted(waitCompleted: true) == nil,
      "a polled observation remains consumable only once")

pollingClock.value = 0
pollingReads = 0
pollingPauses = []
let laterDocument = CherriEditorStartupWaitObservation<String>(phase: .document)
let laterCompleted = CherriEditorStartupPollingWait.evaluate(deadline: 6,
    now: { pollingClock.value }, pause: { duration in
        pollingPauses.append(duration)
        pollingClock.value += duration
    }, predicate: {
        pollingReads += 1
        pollingClock.value += 0.4
        return laterDocument.record("current-\(pollingReads)",
            state: pollingReads == 2 ? creationState : pendingCreation)
    })
check(laterCompleted && pollingReads == 2 && pollingPauses == [0.1],
      "not-ready polling waits briefly then requires a new actual predicate")
check(laterDocument.takeCompleted(waitCompleted: laterCompleted) == "current-2",
      "polling cannot borrow a failed earlier observation")

pollingClock.value = 0
pollingReads = 0
pollingPauses = []
let lateDocument = CherriEditorStartupWaitObservation<String>(phase: .document)
let lateCompleted = CherriEditorStartupPollingWait.evaluate(deadline: 6,
    now: { pollingClock.value }, pause: { duration in pollingPauses.append(duration) },
    predicate: {
        pollingReads += 1
        pollingClock.value = 6.001
        return lateDocument.record("late-bound-creation", state: creationState)
    })
check(!lateCompleted && pollingReads == 1 && pollingPauses.isEmpty,
      "an AX predicate finishing after the six-second allowance remains a failure")
check(lateDocument.takeCompleted(waitCompleted: lateCompleted) == nil,
      "late positive polling cannot authorize a fallback document tap")
check(lateDocument.takeCompleted(waitCompleted: true) == nil,
      "a rejected late observation cannot be recovered by a later completion flag")

pollingClock.value = 0
check(CherriEditorStartupPollingWait.evaluate(deadline: 6,
    now: { pollingClock.value }, pause: { _ in fatalError("unexpected pause") },
    predicate: { pollingClock.value = 6; return true }),
    "a complete observation exactly at the original deadline remains admissible")
pollingReads = 0
check(!CherriEditorStartupPollingWait.evaluate(deadline: 6,
    now: { pollingClock.value }, pause: { _ in fatalError("expired pause") },
    predicate: { pollingReads += 1; return true }) && pollingReads == 0,
    "expired entry performs no accessibility query")

pollingClock.value = 0
pollingReads = 0
pollingPauses = []
check(!CherriEditorStartupPollingWait.evaluate(deadline: 6,
    now: { pollingClock.value }, pause: { duration in
        pollingPauses.append(duration)
        pollingClock.value = 6
    }, predicate: { pollingReads += 1; pollingClock.value = 5.95; return false }),
    "a never-ready predicate still fails at the original deadline")
check(pollingReads == 1 && pollingPauses.count == 1 &&
      pollingPauses[0] > 0 && pollingPauses[0] <= 0.051,
      "pause is capped to the remaining allowance and expiry prevents another query")

pollingClock.value = 0
pollingReads = 0
check(!CherriEditorStartupPollingWait.evaluate(deadline: 6,
    now: { pollingClock.value }, pause: { _ in pollingClock.value = 6.001 },
    predicate: { pollingReads += 1; return false }) && pollingReads == 1,
    "an overshooting pause cannot admit another predicate")
for invalidTime in [TimeInterval(-1), .nan, .infinity] {
    pollingClock.value = 0
    check(!CherriEditorStartupPollingWait.evaluate(deadline: 6,
        now: { pollingClock.value }, pause: { _ in fatalError("invalid predicate pause") },
        predicate: { pollingClock.value = invalidTime; return true }),
        "reversed or nonfinite predicate clocks fail closed")
    pollingClock.value = 0
    check(!CherriEditorStartupPollingWait.evaluate(deadline: 6,
        now: { pollingClock.value }, pause: { _ in pollingClock.value = invalidTime },
        predicate: { false }), "reversed or nonfinite pause clocks fail closed")
}
pollingClock.value = 0
check(!CherriEditorStartupPollingWait.evaluate(deadline: 6,
    now: { pollingClock.value }, pause: { _ in }, predicate: { false }),
    "a pause with no clock progress cannot spin indefinitely")
for invalidTime in [TimeInterval.nan, .infinity, -.infinity] {
    pollingClock.value = 0
    check(!CherriEditorStartupPollingWait.evaluate(deadline: invalidTime,
        now: { pollingClock.value }, pause: { _ in fatalError("invalid deadline pause") },
        predicate: { fatalError("invalid deadline query") }),
        "a nonfinite polling deadline cannot start observation")
    pollingClock.value = invalidTime
    check(!CherriEditorStartupPollingWait.evaluate(deadline: 6,
        now: { pollingClock.value }, pause: { _ in fatalError("invalid entry pause") },
        predicate: { fatalError("invalid entry query") }),
        "a nonfinite entry clock cannot start observation")
}

pollingClock.value = 0
let pollingBudget = CherriEditorStartupDeadline(now: { pollingClock.value })
pollingClock.value = 27.5
let pollingEnd = pollingClock.value + pollingBudget.remaining(maximum: 6)
check(pollingEnd == 28, "the document allowance cannot reset or extend the original total budget")
check(!CherriEditorStartupPollingWait.evaluate(deadline: pollingEnd,
    now: { pollingClock.value }, pause: { _ in fatalError("late overall pause") },
    predicate: { pollingClock.value = 28.001; return true }),
    "a polling result after the overall startup deadline is rejected")

pollingClock.value = 0
do {
    _ = try CherriEditorStartupPollingWait.evaluate(deadline: 6,
        now: { pollingClock.value }, pause: { _ in fatalError("error pause") },
        predicate: { throw PaneObservationError.unavailable })
    fatalError("FAIL: startup observation error was swallowed")
} catch PaneObservationError.unavailable {
    check(true, "startup observation errors propagate without acceptance")
}
do {
    _ = try CherriEditorStartupPollingWait.evaluate(deadline: 6,
        now: { pollingClock.value }, pause: { _ in throw PaneObservationError.unavailable },
        predicate: { false })
    fatalError("FAIL: startup pause error was swallowed")
} catch PaneObservationError.unavailable {
    check(true, "startup pause errors propagate without acceptance")
}

// Compile the exact omitted-pause native call surface without try. The original
// default-typed throwing pause fails compilation here even for a plain predicate.
let defaultImmediate = CherriEditorStartupPollingWait.evaluate(
    deadline: ProcessInfo.processInfo.systemUptime + 6
) { true }
check(defaultImmediate, "the native default call accepts a current nonthrowing observation")

var defaultExpiredReads = 0
let defaultExpired = CherriEditorStartupPollingWait.evaluate(deadline: -1) {
    defaultExpiredReads += 1
    return true
}
check(!defaultExpired && defaultExpiredReads == 0,
      "the default call cannot evaluate a predicate after its deadline")

var defaultPollingReads = 0
let defaultPolling = CherriEditorStartupPollingWait.evaluate(
    deadline: ProcessInfo.processInfo.systemUptime + 6
) {
    defaultPollingReads += 1
    return defaultPollingReads == 2
}
check(defaultPolling && defaultPollingReads == 2,
      "the default RunLoop pause forwards to the unchanged bounded polling core")

do {
    _ = try CherriEditorStartupPollingWait.evaluate(
        deadline: ProcessInfo.processInfo.systemUptime + 6
    ) { throw PaneObservationError.unavailable }
    fatalError("FAIL: the default call swallowed an observation error")
} catch PaneObservationError.unavailable {
    check(true, "the default call propagates its predicate error without acceptance")
}


// A completed real window wait belongs only to the immediate foreground snapshot.
// These controls model observation consumption, never an actual Apple result.
let completedWindow = CherriCompletedStartupWindowWait(completed: true)
check(completedWindow.take(currentForeground: true) == true,
      "immediate snapshot consumes the actual successful window wait")
check(completedWindow.take(currentForeground: true) == nil,
      "a completed window observation cannot be reused by later polls")
let failedWindow = CherriCompletedStartupWindowWait(completed: false)
check(failedWindow.take(currentForeground: true) == nil,
      "a failed window wait cannot invent window readiness")
let foregroundLostWindow = CherriCompletedStartupWindowWait(completed: true)
check(foregroundLostWindow.take(currentForeground: false) == nil,
      "fresh foreground loss rejects the completed window observation")
check(foregroundLostWindow.take(currentForeground: true) == nil,
      "later foreground recovery cannot revive a consumed window observation")
let windowBudgetClock = StartupTestClock()
let windowBudget = CherriEditorStartupDeadline(now: { windowBudgetClock.value })
let lateWindow = CherriCompletedStartupWindowWait(completed: true)
windowBudgetClock.value = 28.001
check(lateWindow.take(currentForeground: true) == true,
      "a window observation remains only an observed Boolean, not acceptance")
check(!windowBudget.accepts(readyState, waitCompleted: true),
      "the original total deadline rejects late readiness despite the window observation")

// Exercise the exact branch-specific pane resolver used by the UI helper.
// Every supplied control is a synthetic identity and every query is counted.
var paneQueryCalls: [String] = []
func observedPane(_ selectors: [String] = ["selector"], codes: [String] = ["code"],
                  previews: [String] = ["preview"], target: String = "Preview",
                  targetHittable: Bool = true, targetSelected: Bool = false,
                  editorExists: Bool = true, previewExists: Bool = true,
                  editorHittable: Bool = true, previewHittable: Bool = true)
    -> CherriWorkspacePaneObservation<String> {
    CherriWorkspacePaneObservation<String>.observe(
        target: target,
        selectors: { paneQueryCalls.append("selectors"); return selectors },
        buttons: { selector, title in
            paneQueryCalls.append(selector + ":" + title)
            return title == "Code" ? codes : previews
        },
        hittable: { control in paneQueryCalls.append(control + ":hittable"); return targetHittable },
        selected: { control in paneQueryCalls.append(control + ":selected"); return targetSelected },
        editorExists: { paneQueryCalls.append("editor:exists"); return editorExists },
        previewExists: { paneQueryCalls.append("preview:exists"); return previewExists },
        editorHittable: { paneQueryCalls.append("editor:hittable"); return editorHittable },
        previewHittable: { paneQueryCalls.append("preview:hittable"); return previewHittable })
}
let segmentedPane = observedPane(targetSelected: true)
check(segmentedPane.ready && segmentedPane.control == "preview"
      && segmentedPane.targetSelected == true && !segmentedPane.dualPaneVisible,
      "a unique current segmented target binds its exact observed element")
check(paneQueryCalls == ["selectors", "selector:Code", "selector:Preview",
                         "preview:hittable", "preview:selected"],
      "segmented observations never query unrelated editor/WebKit descendants")
check(segmentedPane.editorExists == nil && segmentedPane.previewExists == nil,
      "unqueried pane fields stay nil rather than forged absence")
check(segmentedPane.diagnosticFields["editorExists"] is NSNull
      && segmentedPane.diagnosticFields["previewExists"] is NSNull,
      "JSON diagnostics preserve unobserved fields as null")
let selectedReadsBeforeReuse = paneQueryCalls
check(segmentedPane.targetSelected == true && paneQueryCalls == selectedReadsBeforeReuse,
      "the selection predicate reuses its own observed Boolean without another query")

paneQueryCalls = []
let codePane = observedPane(target: "Code")
check(codePane.control == "code" && codePane.ready && codePane.targetSelected == false,
      "Code binds the corresponding unique button and its actual false selected state")
check(paneQueryCalls.suffix(2) == ["code:hittable", "code:selected"],
      "the non-target segment is never hit-tested or queried for selection")

for selectors in [["one", "two"], ["one", "two", "three"]] {
    paneQueryCalls = []
    let ambiguous = observedPane(selectors)
    check(!ambiguous.ready && ambiguous.control == nil && !ambiguous.dualPaneVisible,
          "multiple selectors cannot authorize a target or a dual-pane fallback")
    check(paneQueryCalls == ["selectors"],
          "ambiguous selectors do not query or resolve any candidate")
    check(ambiguous.codeCount == nil && ambiguous.previewCount == nil
          && ambiguous.targetHittable == nil && ambiguous.targetSelected == nil
          && ambiguous.editorExists == nil && ambiguous.previewExists == nil,
          "ambiguous branch diagnostics expose no invented observations")
}
for (codes, previews) in [([], ["p"]), (["c"], []), (["c", "c2"], ["p"]),
                          (["c"], ["p", "p2"]), ([], [])] {
    paneQueryCalls = []
    let ambiguous = observedPane(codes: codes, previews: previews)
    check(!ambiguous.ready && ambiguous.control == nil
          && ambiguous.codeCount == codes.count && ambiguous.previewCount == previews.count,
          "each current button cardinality remains mandatory")
    check(paneQueryCalls == ["selectors", "selector:Code", "selector:Preview"],
          "missing or duplicate buttons never trigger hit tests or selected-state reads")
    check(ambiguous.targetHittable == nil && ambiguous.targetSelected == nil,
          "unresolved target diagnostics stay explicitly unobserved")
}
paneQueryCalls = []
let foreignPane = observedPane(target: "Other")
check(!foreignPane.ready && foreignPane.control == nil && paneQueryCalls.count == 3,
      "a foreign target name cannot select a different control")

paneQueryCalls = []
let notHittablePane = observedPane(targetHittable: false, targetSelected: true)
check(!notHittablePane.ready && notHittablePane.targetSelected == true,
      "selected state cannot replace current hittability")
check(paneQueryCalls.filter { $0.hasSuffix(":selected") }.count == 1,
      "even failed readiness records at most one real selected-state read")

paneQueryCalls = []
let dualPane = observedPane([])
check(dualPane.ready && dualPane.dualPaneVisible && dualPane.control == nil,
      "no selector requires both actual visible panes")
check(paneQueryCalls == ["selectors", "editor:exists", "preview:exists",
                         "editor:hittable", "preview:hittable"],
      "dual-pane readiness keeps both real existence and hit-test guards")
check(dualPane.codeCount == nil && dualPane.previewCount == nil
      && dualPane.targetHittable == nil && dualPane.targetSelected == nil,
      "dual-pane observations never invent segmented-control evidence")
check(dualPane.diagnosticFields["targetSelected"] is NSNull,
      "dual-pane JSON has an unobserved selected-state field")

for (editorExists, previewExists, editorHittable, previewHittable) in [
    (false, true, true, true), (true, false, true, true),
    (true, true, false, true), (true, true, true, false)] {
    paneQueryCalls = []
    let unavailable = observedPane([], editorExists: editorExists,
        previewExists: previewExists, editorHittable: editorHittable,
        previewHittable: previewHittable)
    check(!unavailable.ready && !unavailable.dualPaneVisible,
          "any missing dual-pane predicate retains failure")
    check(unavailable.editorExists == editorExists && unavailable.previewExists == previewExists,
          "dual-pane failures retain both actual existence observations")
    if !editorExists || !previewExists {
        check(paneQueryCalls == ["selectors", "editor:exists", "preview:exists"],
              "absent panes never receive a hit-test query")
    }
}

paneQueryCalls = []
let formerlySelectedPane = observedPane(targetSelected: true)
let currentlyUnselectedPane = observedPane(targetSelected: false)
check(formerlySelectedPane.targetSelected == true && currentlyUnselectedPane.targetSelected == false,
      "a later pane observation cannot borrow a prior selected state")
check(paneQueryCalls.filter { $0.hasSuffix(":selected") }.count == 2,
      "two observations perform exactly two current selected-state reads")

let scopedPaneClock = StartupTestClock()
var scopedPaneWaits = 0
check(!CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { scopedPaneClock.value },
    predicate: {
        let state = observedPane(targetSelected: true)
        scopedPaneClock.value = 3.001
        return state.ready && !state.dualPaneVisible && state.targetSelected == true
    }, waiting: { _ in scopedPaneWaits += 1; return true }),
    "a valid scoped observation finishing after three seconds remains rejected")
check(scopedPaneWaits == 0, "late scoped readiness cannot trigger a new wait")

scopedPaneClock.value = 0
var actualScopedObservation: CherriWorkspacePaneObservation<String>?
let scopedPaneCompleted = CherriDeadlinePredicateWait.evaluate(deadline: 3,
    now: { scopedPaneClock.value },
    predicate: {
        actualScopedObservation = observedPane(targetSelected: true)
        scopedPaneClock.value = 2.9
        return actualScopedObservation!.ready
            && actualScopedObservation!.targetSelected == true
    }, waiting: { _ in fatalError("unexpected scoped waiter") })
check(scopedPaneCompleted && actualScopedObservation?.control == "preview",
      "timely scoped completion retains its own exact control and selected-state observation")


// A fresh absence probe avoids bound-element enumeration without caching absence
// or replacing the positive full-cardinality/identity requirements.
var knownQueryCalls: [String] = []
func knownControls(_ present: Bool, _ values: [String], _ name: String) -> [String] {
    CherriEditorStartupKnownControlQuery.resolve(
        exists: { knownQueryCalls.append(name + ":exists"); return present },
        matches: { knownQueryCalls.append(name + ":matches"); return values })
}
let missingKnown = knownControls(false, ["not-observed"], "editor")
check(missingKnown.isEmpty && knownQueryCalls == ["editor:exists"],
      "fresh absent editor never enumerates or invents a matching control")
knownQueryCalls = []
let exactKnown = knownControls(true, ["first", "second"], "editor")
check(exactKnown == ["first", "second"] &&
      knownQueryCalls == ["editor:exists", "editor:matches"],
      "positive probe retains all exact matching identities, including ambiguity")
knownQueryCalls = []
let disappearedKnown = knownControls(true, [], "editor")
check(disappearedKnown.isEmpty && knownQueryCalls == ["editor:exists", "editor:matches"],
      "an earlier positive cannot replace the later exact empty enumeration")
knownQueryCalls = []
let fullKnown = CherriEditorStartupControlScope.documentAndEditor.resolve(
    creation: { knownControls(true, ["creation"], "creation") },
    editor: { knownControls(false, [], "editor") })
check(knownQueryCalls == ["creation:exists", "creation:matches", "editor:exists"],
      "pre-tap scope keeps current creation first and fresh editor absence last")
check(fullKnown.creation == ["creation"] && fullKnown.editors.isEmpty,
      "pre-tap scope keeps the actual matched creation identity")
knownQueryCalls = []
_ = knownControls(false, [], "editor")
let newlyPresentKnown = knownControls(true, ["new-editor"], "editor")
check(newlyPresentKnown == ["new-editor"] &&
      knownQueryCalls == ["editor:exists", "editor:exists", "editor:matches"],
      "a later observation cannot reuse an earlier absence")
knownQueryCalls = []
let scopedKnown = CherriEditorStartupControlScope.editorOnly.resolve(
    creation: { fatalError("post-tap creation query") },
    editor: { knownControls(true, ["owned-editor"], "editor") })
check(scopedKnown.creation.isEmpty && scopedKnown.editors == ["owned-editor"] &&
      knownQueryCalls == ["editor:exists", "editor:matches"],
      "post-tap scope remains editor-only with exact positive identity")
let ambiguousKnown = CherriEditorStartupObservation.matchedControls(
    windowExists: true, appRunningForeground: true,
    createDocumentCount: 1, editorCount: exactKnown.count,
    createDocumentHittable: { fatalError("ambiguous creation hit") },
    editorHittable: { fatalError("ambiguous editor hit") })
var ambiguousKnownDeadline = CherriEditorStartupDeadline()
check(!ambiguousKnownDeadline.claimDocumentCreation(ambiguousKnown) &&
      !ambiguousKnown.interactiveEditor,
      "existence fast path never conceals duplicate controls from the actual predicate")

// A completed real tap needs selected-state evidence, not another activation
// point. These controls do not supply an actual native tap or UI result.
var selectionQueryCalls: [String] = []
func selectedPane(selectors: [String] = ["segment"], codes: [String] = ["code"],
                  previews: [String] = ["preview"], selected: Bool = true)
    -> CherriWorkspacePaneObservation<String> {
    CherriWorkspacePaneObservation<String>.observe(
        target: "Code", purpose: .selection,
        selectors: { selectionQueryCalls.append("selectors"); return selectors },
        buttons: { _, title in
            selectionQueryCalls.append(title)
            return title == "Code" ? codes : previews
        },
        hittable: { _ in fatalError("a completed tap has no second activation query") },
        selected: { control in
            selectionQueryCalls.append(control + ":selected")
            return selected
        },
        editorExists: { fatalError("selection cannot use dual-pane fallback") },
        previewExists: { fatalError("selection cannot use dual-pane fallback") },
        editorHittable: { fatalError("selection cannot hit-test the editor") },
        previewHittable: { fatalError("selection cannot hit-test the preview") })
}
let selectedCurrentPane = selectedPane()
check(selectedCurrentPane.selectionObserved && selectedCurrentPane.control == "code",
      "post-tap proof retains the fresh uniquely matched selected target")
check(selectionQueryCalls == ["selectors", "Code", "Preview", "code:selected"],
      "post-tap proof queries exact cardinalities and one actual selected state")
check(!selectedCurrentPane.ready && selectedCurrentPane.targetHittable == nil,
      "selection cannot masquerade as a new interaction-ready observation")
check(selectedCurrentPane.diagnosticFields["targetHittable"] is NSNull &&
      selectedCurrentPane.diagnosticFields["editorExists"] is NSNull &&
      selectedCurrentPane.diagnosticFields["previewExists"] is NSNull,
      "unqueried post-tap hit and pane fields stay explicitly null")
selectionQueryCalls = []
let unselectedCurrentPane = selectedPane(selected: false)
check(!unselectedCurrentPane.selectionObserved &&
      selectionQueryCalls == ["selectors", "Code", "Preview", "code:selected"],
      "a fresh unselected target cannot borrow earlier selected state")
for counts in [(0, 1, 1), (2, 1, 1), (1, 0, 1), (1, 2, 1), (1, 1, 0), (1, 1, 2)] {
    selectionQueryCalls = []
    let current = selectedPane(selectors: Array(repeating: "segment", count: counts.0),
                               codes: Array(repeating: "code", count: counts.1),
                               previews: Array(repeating: "preview", count: counts.2))
    check(!current.selectionObserved && current.control == nil &&
          current.targetHittable == nil && current.targetSelected == nil,
          "missing or ambiguous post-tap controls cannot prove selection")
    check(!selectionQueryCalls.contains("code:selected") &&
          current.editorExists == nil && current.previewExists == nil &&
          !current.dualPaneVisible,
          "ambiguous selection cannot query a candidate or invent dual-pane fallback")
}
let selectionClock = StartupTestClock()
check(!CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { selectionClock.value },
    predicate: {
        let current = selectedPane()
        selectionClock.value = 3.001
        return current.selectionObserved
    }, waiting: { _ in fatalError("late selection cannot extend its budget") }),
    "selected-state evidence after the original three seconds remains rejected")
selectionClock.value = 0
check(CherriDeadlinePredicateWait.evaluate(deadline: 3, now: { selectionClock.value },
    predicate: {
        let current = selectedPane()
        selectionClock.value = 3
        return current.selectionObserved
    }, waiting: { _ in fatalError("completed selection needs no second wait") }),
    "fresh selected-state evidence at the original deadline is accepted")

print("PASS_LOCAL_STARTUP_DEADLINE_CONTROLS: \(checked); Apple UI NOT_RUN")
