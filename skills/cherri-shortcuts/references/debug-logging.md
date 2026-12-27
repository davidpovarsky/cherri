# Cherri native object debugging & QA structured tracing

## Checking a Shortcut without running it

`cherri debug FILE.cherri` (or an unsigned `.shortcut` from any compiler) prints
one JSON report. `scripts/build.sh` runs it on every build. Exit codes: 0 no
errors, 1 errors, 2 unusable input.

- `findings`: each fault with its action number, source line and code.
- `runs`: a simulated run per scenario, and one for each branch the others did
  not take. `steps` holds what went into and came out of each action.
- `coverage.notRun`: actions no run reached.
- `needsRealDevice`: results only a device, an app or the network can give. In
  the steps they appear in ‹marks›, and they were not checked.

If an If action reports “Please choose a value for each parameter”, inspect
the input type at that action. On one iPad, comparing an untyped dictionary
read with 1 left the comparison value blank. On macOS 27.3.1, Apple’s engine
stopped on untyped dictionary and list comparisons. Text and Number coercions
worked there and still need iPad verification. The compiler applies them to
similar inputs such as If Result by inference. Use `number(value)` for numeric
comparisons with known Text. For dates use a Date action or a `.date` reference
in V2 or Legacy. For V2 predicates such as `isTrue(value.boolean)`, use a
Boolean input. Imported native actions keep their original fields. Check
the warning before editing the source.

`--scenarios=FILE.json` takes one scenario or a list. Unknown fields and unused
samples are errors:

```json
[{
  "name": "hot day",
  "input": "text given to the Shortcut",
  "answers": {"Name?": "Dana"},
  "choices": {"Pick one": "Coffee"},
  "samples": [{"action": "downloadURL", "output": {"temp": 35}}],
  "expect": {"output": "DANA: 35", "shown": ["hot"], "values": {"temp": 35}}
}]
```

Other fields: `clipboard`, `now`, `timeZone`, `stored`; `outputs` or `fail` in a
sample; `outputContains` or `fails` in `expect`. A sample's `action` is a name,
`line:7`, or the action's number in the report.

`--release` checks the build the user receives, and rejects debugging actions
that are still in it. The rest of this page is about recording values on a real
device, for what the simulation cannot answer.

## Source of truth
The user-provided iPadOS native Shortcut export (`משתני לוג-2`) demonstrates
the exact dated native display chain:
1. `Repeat with Each` on the `__cherri_debug_log` native object list.
2. `Set Name` (`is.workflow.actions.setitemname`) with
   `WFInput=WFTextTokenAttachment(Type=Variable, VariableName=Repeat Item)`.
3. `WFName=WFTextTokenString` with `string=U+FFFC` and attachment
   `attachmentsByRange` at `{0, 1}` = the same `Repeat Item` with
   `WFPropertyVariableAggrandizement`:
   `PropertyName=Creation Date`, `PropertyUserInfo=WFFileCreationDate`;
   and `WFDateFormatVariableAggrandizement`:
   `WFDateFormatStyle=Medium`, `WFTimeFormatStyle=Long`,
   `WFISO8601IncludeTime=false`.
4. `End Repeat`, then `Quick Look` of `Repeat Results`.

The original `__cherri_debug_log` list is NOT overwritten or coerced into
a combined text. Only the display-loop results are named for preview.
Apple object classes may differ in support for editable names or native
`Creation Date`; test on the physical iPad. The signed file and plist
structure are verified independently from native runtime behavior on every type.

## Independent flags
- `withDates`: Capture each original producer's `Creation Date` immediately
  after its output, even without any preview, with `detect.date`.
- `showLogs`: Preview native objects; with `withDates` use the native
  `Set Name` loop above, otherwise directly `Quick Look` the original list.
- `showLogsAsText`: Explicit opt-in to text only; without dates use
  `Combine Text` with `New Lines`; with dates use `Repeat with Each` creating
  `Repeat Item - Creation Date` rows and `Quick Look` of repeat results.
- When both `showLogs` and `showLogsAsText` are true, compilation rejects
  ambiguous requests.
- Without preview flags `debugLog` remains exactly one native `appendvariable`
  bound to the previous real `ActionOutput`.
- `debugShowLogs(withDates:...)` and `debugFinish(withDates:...)` use
  the native mode by default; they also accept `showLogsAsText: true`.
  Legacy supports positional arguments, V2 supports named arguments.

## Illustrative V2 calls
- `debugLog()`
- `debugLog(withDates: true)`
- `debugLog(showLogs: true)`
- `debugLog(withDates: true, showLogs: true)`
- `debugLog(showLogsAsText: true)`
- `debugLog(withDates: true, showLogsAsText: true)`

## Legacy calls
- `debugLog()`
- `debugLog(true)`
- `debugLog(false, true)`
- `debugLog(true, true)`
- `debugLog(false, false, true)`
- `debugLog(true, false, true)`

## Opt-in QA structured tracing (`debugTraceEvent` / `debugExportTrace`)
- `debugTraceEvent(stage: "before|after|error|end", label: "step-id")` appends a
  structured JSONL trace line (with `schemaVersion`, `kind: "INLINE_DEBUG_ACTION"`,
  `stage`, `label`, `stepSequence`, `actionIdentifier`, and live `CurrentDate`
  timestamp token) to `__cherri_qa_trace` without mutating `__cherri_debug_log`.
- `debugExportTrace(runId: "qa-run-id")` combines `__cherri_qa_trace` into a
  deterministic JSON snapshot envelope (`kind: "COLLECTOR_EVENT"`) suitable for
  `Stop and Output` or `cherriqa://` callback verification.

## Apple's engine
With `CHERRI_APPLE_RUNNER` set, every scenario also runs in the real Shortcuts engine of a Mac, and
`runs[].appleEngine` holds the result. Where it differs from the simulated run, trust Apple's.
- `E_APPLE_FAILED`: Apple's engine stopped at this step. Fix it.
- `W_APPLE_DIFFERS`: the step returned something else. Read both values and correct the Shortcut if its result changes.
- `skipped`: names the action that needs a sample. Add it to the scenario and run again.
Actions that send, change or delete something never reach the Mac; they return the sample value.

## Integration
- Shared compiler macro builder: `debug_stdlib.go`
- Frontends: `action.go` and `language_backend_adapter.go`
- V2 compiler macro schemas: `internal/language/schema/schema.go` (preserving the 505 canonical Apple action catalog and fingerprint)
- Unit tests: `TestDebugStdlibSixDisplayModes`,
  `TestDebugStdlibExplicitDisplayHelpers`,
  `TestDebugStdlibRejectsConflictingDisplayModes`,
  `TestDebugStdlibQAStructuredTracingDoesNotPerturbDebugLogOrSourceGraph`,
  plus timer and idempotency cases in both Legacy and V2.
