# R23 review of protected iOS evolution

The owner explicitly requested correction of the historical R23 contradiction
on 2026-11-25 while retaining all tests and the purpose of the protection.

## Exact scope

- Historical baseline: 76d722502e20db977e84a095444d0172442655b8.
- Reviewed source: ab0d767cb0e8231d0791ecb086548eb23e0678a9.
- Protected paths remain ios/CherriUITests/CherriEditorUITests.swift and
  ios/CherriApp/Views/CodeEditorView.swift.
- The editor UI suite retains all nine original XCTest methods and adds four.
  The second protected path is absent at both revisions; creating it without
  another explicit review is still rejected.

The companion JSON records Git blob IDs, SHA-256 digests and independently
checked method inventories. The gate verifies these against Git objects and
requires the reviewed commit to be an ancestor of the current source. It also
requires the exact reviewed protected blobs in HEAD and an unchanged working
tree. Editing, staging, committing, deleting or replacing a protected file after
the review fails. Editing the review without committing it also fails.

## Review of changed test behavior

The initial S6 review covered 584 added and 35 removed lines. No test method was
removed. The removed lines come from shared setup/reset helpers, the E01
completion test, and E05 reset handling.

- Startup now requires actual foreground, unique controls, a completed wait and
  the existing total deadline. Failure records diagnostics; it does not grant a
  successful readiness result.
- Reset requires the clear control and an observed empty editor. Synthetic
  keyboard entry requires exact UTF-16 content.
- E01 removes the fallback that could select an arbitrary palette cell and
  manually append missing syntax. It requires the exact completion, checks
  rejection of an unfilled placeholder, then explicitly fills it and checks
  compilation and cleared diagnostics.
- E05 retains the responsiveness checks and adds exact rapid-typing content
  verification.
- New tests cover documentation search, exact palette selection, generated
  delimiter overtyping, and repeated source/reset fidelity.

This review accepts the intentional source evolution only. It does not establish
that any XCTest passed, and it does not close Apple runtime or physical-device
acceptance.

## Historical result and future protection

The original baseline comparison remains available and returns a historical
failure for the reviewed changes. The new gate reports that historical result
separately while evaluating whether the current source exactly preserves the
reviewed evolution. No old CI result or evidence is relabeled.

Future intentional changes require another review pinned to a real commit and
exact blobs. The baseline remains unchanged; a proposed review that removes an
original test method or protected file is rejected. Real-Git mutation tests
exercise both the unchanged historical mode and the reviewed mode.

## Review of the 2026-11-25 UI repair

Source 0788295f8a1dacb7ba84f14a1dc5d86bc5d5d4b7 adds the reviewed UI repair
on compiler source 627c3e7eb4a54a0364b5a5563db89291fa953b97. The protected
editor suite retains all 13 existing XCTest methods, including every one of the
nine historical methods. Its 17-line diff changes only D03 and E07; startup,
reset helpers, test selection and skip behavior remain unchanged.

- D03 retains the exact first-result predicate and five-second deadline. Its
  assertion now records three boolean observations when the original wait fails.
- E07 retains all original visual-edit, rejection, comment-preservation and
  reopen assertions. It additionally waits for exact UTF-16 source equality at
  each of the three Code-view transitions, using the existing five-second
  predicate helper. The expected synthetic-source receipt is updated to match
  the authored parameter edit; the observed editor still must equal that source.
- The other protected path remains absent. Its creation would still require
  explicit review.

The original encrypted and decrypted XCTest evidence and the corresponding
application/RP40 changes are documented in
docs/apple-runtime/p10r15/ios-ui-original-failure-repair-20261125.md.
This source review does not claim that the repaired XCTest or simulator run
passed. The combined native workflow must provide that separate evidence.

## Review of the exact D03 checkpoint emitter

Source 9329aa79121457fd023be45b58c8f3ad4315120e changes one print literal in
the protected editor suite. The collector requires the exact
[CHECKPOINT:D03_CURRENT_DOCS_SEARCH_VERIFIED] token; the previous emitter
appended descriptive text and the original K workflow correctly retained
INVALID_CHECKPOINT instead of granting D03 evidence.

Independent byte comparison against the previously reviewed source proves that
the print literal is the only protected change. All 13 XCTest methods and every
assertion, readiness wait, test boundary and failure path are byte-for-byte
unchanged. The other protected path remains absent. The original nine baseline
methods remain present, and the immutable baseline itself is unchanged.

The actual-source collector regression failed twice before the repair and its
four controls passed afterward, including rejection of trailing text and a token
outside its owned XCTest. The existing 23 documentation controls also passed.
These controls and the source review do not supply a new native D03 execution.
The original failed evidence is unchanged; a future native run must produce its
own exact checkpoint, complete test outcomes and source-bound artifacts.

Original review and R23 observations are retained on Oracle under
/mnt/development/projects/evidence/cherri-p10r15-ci-release-20261125/r23-d03-reviewed-evolution-01/.
The protected source SHA-256 is
7f79536538fbaaf1dfe4a4a6a375332d43bf8d18f5c9c83ccbd1ac90646cba26.

## Review of the 2026-11-26 E07 pane transitions

Reviewed Swift source: 0471fbfb735ede0ceb291761383ded2e7785fc6e, based on
the integrated diagnostic source f1eaa704d15d21835facb5e12b8cfe3f057274e5.
The protected test blob is 8bc5e6c2c79aeb2fd91bed691f370708fc408841 and
its SHA-256 is 04983a012593f32222e0410592ae80d72a1ad62edbecce0aa911fdcedfc5f3ec.

The original iOS run 45770108822 retains 77 passing tests and one E07 failure.
E07 passed its exact edited-source and rejected-edit preservation assertions,
then failed its final return-to-Code source assertion. Teardown recorded that
the editor was absent; it did not provide a final source value. This does not
establish source corruption or prove whether the final conditional tap occurred.

The reviewed change replaces only six silent, unscoped pane-selection blocks
and adds a helper used only by E07. It requires a unique segmented control with
one Code and one Preview button, waits for the target to be hittable, issues
one tap and observes the selected target. Readiness and selection share the
original three-second allowance. If no selector exists, the alternative
requires both editor and preview to be present and hittable. A missing control
or failed transition records a test failure; no retry, skip, input injection or
application-state override was added.

All 13 existing XCTest methods remain. All 17 original E07 assertions,
synthetic fixture bytes, comments, checkpoint and downstream five/eight-second
deadlines are preserved. Removing the exact added helper and reversing the six
declared substitutions reproduces the complete previous protected file
byte-for-byte. Thirteen source-corruption controls reject changed assertions,
fixture/deadline/checkpoint loss, ambiguous or global selection, an extra tap
and unproved navigation success. The other protected path remains absent,
and both historical baseline snapshots are unchanged.

The bounded transition observations contain only fixed E07 stage/control
metadata, booleans, counts and elapsed time. They contain no document names,
source values, screenshots or broad accessibility tree.

Original source retention receipt:
`/var/cache/cherri-e07-pane-transition-20261126/source-retention-01/result.original.json`,
SHA-256 2b2805e9c1f4e37130ceb95c3819fc3dd0696f26809cf59875d01d0d236dd75a.
Independent CI source review:
`/var/cache/cherri-p10r15-openminis-recovery-20261126/e07-r23-source-review-01/review.original.json`,
SHA-256 3d4335a13c36db99ab9fb7dcdb50680e2d912431ba22e41c8bb3fa89006bd2ad.

Before this successor review, the unchanged R23 gate correctly rejected the
committed Swift change as unreviewed. That failure is retained; its historical
baseline result remains FAIL. This review grants only exact source retention.
Swift compilation and the focused E07 native replay have not yet run; the
complete iOS workflow on the joined candidate remains independently required.

## Review of the 2026-11-26 E07 startup observation

Reviewed Swift source: 57dd62d77f5cc1470d9fecd677efc7ba0ff6f2ae.
The protected source adds only
`CherriEditorUITests/testE07VisualParameterEditingCanvasUI` to the existing
startup-observation allowlist. Removing that one line restores the previously
reviewed protected file byte-for-byte. All 13 current methods, nine immutable
baseline methods, E07 fixture bytes, assertions, checkpoints, pane transitions,
and readiness deadlines remain unchanged. Both baseline snapshots and both
protected paths remain exact; the second path remains absent.

This follows the actual startup failure in full iOS run 45780580372 on 1caf:
the original E07 startup assertion failed before any pane transition or source
reset. The existing trace had completed repeated polls without finding an
editor. This does not establish application source corruption or a functional
navigation defect. The new app-side observation uses the existing nonce,
96-event, 65,536-byte and 120-second bounds, with no additional AX query or
readiness condition.

The same source includes closed observations of already-read Sign properties
and initial WebKit field counts outside the protected test file. Their exact
scope, real Python RED/GREEN and source-preservation receipt are documented in
`docs/apple-runtime/p10r15/ui-readiness-boundary-observations-20261126.md`.
The implementation preserves every original assertion and original 5/8-second
predicate. No workflow selection, skip, retry or acceptance mapping changes.

The unchanged R23 gate rejected this committed protected-source change before
the successor review; its original receipt is
`/var/cache/cherri-e07-pane-transition-20261126/ui-readiness-r23-before-review-01/result.original.json`,
SHA-256 b39f2a1b2544ded82fe89472881a0302e8493f1959017ddf3bc14d76a1999a5a.
The historical baseline result remains FAIL. This review concerns exact source
retention only. Swift compilation and actual observation of these additions
remain requirements of the next complete integrated iOS workflow.

## Review of the 2026-11-30 startup polling source

Reviewed source C2 is `9b70a23f769fde8bbcc2f8d7e93d883f7186786c`, with tree
`7cb510f15ffec3c1e18d84c0c92a7a380abfe3fb` and sole parent C1
`0cb0522870afac40b22daf00ad618a8e7dd66638`. The review metadata is a later child of C2;
it does not name its own future commit. The immutable baseline, both protected
paths, the full gate implementation, and the real-Git adversarial controls remain
unchanged. The protected editor blob is
`88eabbceb7307e327d3af232930a1980eeb71144`, with SHA-256
`e251c6580d325e41deb6e9162401f76677c9ce80fe31f78acfec1ad56c9af6f8`. All thirteen current editor
methods, including all nine immutable baseline methods, remain present. The other
protected path remains absent.

### Complete intervening protected-source change

The previous review pinned `57dd62d77f5cc1470d9fecd677efc7ba0ff6f2ae`. A complete
byte comparison from that source to C1 finds one change inside the existing
private `selectE07Pane` helper: its nested `wait` function calls
`CherriDeadlinePredicateWait.evaluate` to observe readiness immediately before
using the existing XCTest predicate fallback. The same absolute three-second
deadline and all E07 observations, unique-control and hittability checks, tap
conditions, selected-target verification, assertions, fixture bytes and checkpoint
remain exact. Reversing that single helper substitution reproduces the entire
previous protected file. The full 985-byte diff is retained at
`apple_ui_startup_r23_qualification-01/reviewed57dd-to-currentC1.patch`, SHA-256
`7a3d37ba631cd219162c75e93d340eb15e3f41538fcc831941332e30ddec24be`. No earlier R23 result is
relabelled: the stale review's protected blob differs from C1, which the unchanged
gate rejects. This is a source-rule finding, not a newly executed gate result.

### Observed failure and reviewed correction

The original [C1 diagnostic run 46374703365/1](https://github.com/davidpovarsky/cherri/actions/runs/46374703365)
failed its startup document-readiness query before the RP39 rename guard. The
original AX diagnostic says the query was interrupted by the waiter. The retained
native result has one failure, zero passes, zero skips and exit code 65. It ran on
iOS 18.5 Simulator, build 22F77; it is not evidence of a new iOS 27 execution.
The complete failed-run intake is retained under
`apple_rp39_c1_actual_intake-01/final-failed-run-intake-01/result.original.json`,
SHA-256 `63ac8b37baf2c356d0bcfb06a15bdc21bba5947e7fe3bb844b1fe9caaa86d251`.
The original 1,041 private members and 35 source inputs remain preserved. The C1
rename fix has not acquired native success from that failed startup run.

C2 replaces the two nested startup predicate waiters in each of the four UI test
classes with the shared `CherriEditorStartupPollingWait` helper. It performs the
same synchronous, scoped AX observations outside an XCTest predicate waiter,
using monotonic time and checking before and immediately after each observation.
Late, non-finite or reversed observations fail; predicate errors propagate.
Each requested RunLoop pause is capped to the smaller of 0.1 seconds and the
remaining allowance. The helper does not guarantee that a synchronous AX call or
RunLoop call returns within its requested allowance. Original outer XCTest and
owned-process bounds remain necessary; a late result cannot be retained for use.

The original 28-second startup allowance, 10-second window cap, six-second
document cap, E07 three-second pane deadline and RP39 two-second rename guard are
unchanged. Foreground checks, unique/hittable controls, one document-creation tap,
retained control observations and all failure paths remain. All nineteen UI test
method bodies and the remaining seventy-five native method definitions are
unchanged by the startup source delta. There is no new native test, filter, skip,
retry, login action or signed-runtime substitute. The complete six-file source
delta has twelve exact reversible operations. ROOT's independent source review
is `root_apple_startup_review-01/result.original.json`, SHA-256
`5ee25e56492a0fb6bae02bf16dd6d20bab04310f0f915a97ef8e7bc88f10990d`.

### Actual portable qualification and its limits

The existing 169 portable controls are retained and thirty causal controls are
added. One actual controls invocation passed all 199 on Oracle's observed Swift
6.4.3 aarch64 toolchain. It used the exact helper, one LF and exact control source,
with isolated temporary/module-cache directories. The explicit new profile is
120 seconds whole, 60 seconds for controls, 10 seconds for the version command,
eight seconds for cleanup and twenty seconds final reserve. This profile is not
presented as a recovered historical profile. The first attempt stopped after the
version command because the qualification owner incorrectly expected x86_64; it
never invoked the controls. That original failure is preserved. The successor
uses the observed aarch64 target and changes no candidate source or bound.

The successful controls child completed in 3.771553 seconds; the complete owner
completed in 4.754892 seconds. Both original owned groups were reaped and absent,
both stderr streams were empty, and full source/tool before-and-after bytes were
equal. The original terminal receipt is
`/mnt/development/projects/preserved/cherri-ui-startup-portable-20261130-01/attempt-02/result.original.json`,
SHA-256 `2e4f98f4292bc9bab04c53c7d0cd8e73251972f2acb0ea8cd2be3680e5374051`.
The complete forty-original intake is
`apple_ui_startup_r23_qualification-01/portable-original-intake-01/result.original.json`,
SHA-256 `2df1e3bb5b44a53376cf6ba6da5e66cc53480585b85cabc7e062d37ec53036e8`.

These controls qualify the portable helper and preserve actual source provenance.
They do not execute XCTest, Xcode, Apple UI, the compiler core, signing or a
workflow. The reviewed source metadata grants no native or full94 acceptance.
The unchanged R23 gate must still run on the actual committed metadata child,
verify baseline/reviewed/HEAD ancestry and protected snapshots, and require a
clean protected working tree. The historical baseline comparison remains a
separate retained result. The next native diagnostic and complete native suite
must supply their own original outcomes on the actual selected source.

## Review of the 2026-11-30 default-pause overload correction

Actual source C4 is `ab0d767cb0e8231d0791ecb086548eb23e0678a9`, tree
`9937367145f1e98d7738cbf41a596cb688412e31`, with sole parent C3
`d3747fa08036bf80e759d588242297be6f6ed89a`. This review is carried by a later metadata-only
child of C4 and does not refer to its own future commit. The immutable baseline,
both protected paths, their complete baseline/reviewed snapshots, the gate source,
and its real-Git adversarial controls are unchanged. The protected editor remains
blob `88eabbceb7307e327d3af232930a1980eeb71144`, SHA-256
`e251c6580d325e41deb6e9162401f76677c9ce80fe31f78acfec1ad56c9af6f8`.
All thirteen editor methods and all nine historical methods remain present. The
second protected path remains absent. The historical review sections above are
preserved verbatim apart from the current reviewed-source line at the top.

### Original C3 build failure

The single [C3 diagnostic run 46392715342/1](https://github.com/davidpovarsky/cherri/actions/runs/46392715342)
failed while compiling the UI test target. The retained compiler log has four
errors at `CherriPreviewDocumentUITests.swift:85:33` and `:104:25`, and
`CherriRP40UITests.swift:87:33` and `:106:25`: a call could throw but was not marked
with `try`. Each accompanying note identifies a defaulted argument function that
can throw. Source inspection finds eight existing omitted-pause call sites across
the four UI files; this is distinct from the four observed compiler diagnostics.
The default `pause` parameter was typed as throwing, although its RunLoop body is
nonthrowing. The previous portable controls supplied explicit pause closures and
did not compile this omitted-pause call surface.

The complete original intake is
`apple_rp39_c3_actual_intake-01/final-failed-run-intake-01/result.original.json`,
SHA-256 `d8a51441953fbd6c765a3adcf5a37056dff144f1e1803b645fb34caa11197d67`.
It joins the five acquired diagnostic artifacts, all 145 private members, 24
directory metadata rows, 35 source inputs and 20 closed source Git groups. The
unchanged summary verifier confirms the complete six-member summary diagnostic
with exit code 65 and zero XCTest results. No executed test device is inferred
from an empty device inventory. Neither startup nor RP39 rename receives native
validation from this failed build. The earlier C1 failure also remains unchanged.

### Exact source correction and actual portable qualification

C4 changes only `ios/CherriUITests/EditorStartupDeadline.swift` and
`ios/scripts/verify_editor_startup.swift`. A new default-call overload passes the
original nonthrowing RunLoop closure explicitly to the existing injectable
`rethrows` core. That core now requires an explicit `pause` argument; its complete
loop body is unchanged. The overload is nonthrowing when its predicate is
nonthrowing and still propagates a throwing predicate. The existing injectable
throwing-predicate and throwing-pause paths remain covered.

All four UI files, all eight existing call sites, all 94 native method
definitions, original assertions, fixtures and checkpoints are byte-identical.
The 28-second startup allowance, 10-second window cap, six-second document cap,
E07 three-second pane deadline and RP39 two-second rename guard remain unchanged.
This correction adds no retry, skip, timeout extension, login action or native
selection. It does not claim a synchronous AX or RunLoop call always returns
within its requested allowance; unchanged late-observation rejection and outer
XCTest/process limits still apply.

The complete two-file source delta has three reversible operations and independent
review `docs_startup_default_pause_review-01/result.original.json`, SHA-256
`9917514672d0b5abbf340032e06f6b50b85df80da7d1bccd313be3ecd88b128c`.
The original 199 controls are byte-preserved and four causal controls are added:
an omitted-pause call compiled without `try`, an expired deadline that cannot
evaluate its predicate, the actual default pause followed by a second observation,
and propagation of a predicate error through the default overload.

One actual invocation passed all 203 controls on Oracle's observed Swift 6.4.3
aarch64 toolchain. It retained the qualified 120-second whole, 60-second controls,
10-second version, eight-second cleanup and twenty-second final-reserve profile,
with the same resource floors, isolated temporary/module caches and exact
helper-plus-one-LF-plus-controls concatenation. The controls child completed in
5.290528 seconds; the owner completed in 14.014839 seconds. Both original groups
were reaped and absent, stdout/stderr were complete, stderr was empty, and all
source/tool bytes matched before and after. The original receipt is
`/mnt/development/projects/preserved/cherri-ui-startup-default-pause-portable-20261130-01/attempt-01/result.original.json`,
SHA-256 `54bdf77aa1d087b9f71c2dd18f2c115d79f3eec3197d3d656fbd754df1a415e6`.
The complete 25-original intake is
`apple_startup203_actual-01/portable-original-intake-01/result.original.json`,
SHA-256 `a427f44d662c0d0cf3f5b6738e3fdc1d5efd279f6cd237cef71c40d6c4d6984e`.
Its first file-only reader misread sequential patch offsets as offsets in the
initial file and stopped before producing a result; that reader and failure are
retained. The one-line reader correction changed no candidate or executed owner,
and no Swift or native run was repeated.

This source review and portable result grant no Xcode, XCTest, native UI or full94
acceptance. The unchanged R23 gate still must verify actual baseline/reviewed/HEAD
ancestry, committed review bytes, both protected snapshots and a clean protected
working tree on the selected integrated source. The historical baseline result
remains separate. The next diagnostic and complete native suite must retain
their own genuine selected-source, process and outcome originals.


## Review of the 2026-12-02 E02/E07 query-cost correction

The actual reviewed implementation is f43b936ca718180362a85d6020cf053dbc39f98a, tree 73936bb0ad766366f7f7190958e97bd0e8f8c4e9, sole parent 726103a38d407c073e0924b0bf551be8802ab3c0. Branch: agent/cherri-p10r15-ios-query-cost-20261202. Complete public custody: /mnt/development/projects/evidence/cherri-root-native-complete-intake-20261201/ios-E02-E07-query-cost-fix-proposal-01/qualified-source-publication-01/api-publication-01/result.original.json, SHA-256 9b4688ec9958740e4c5902eafebc172666e527ebfcf7f6395e2e746198b26607. This review belongs in a later child retaining that actual implementation ancestry; it does not name its own future commit.

The immutable baseline remains 76d722502e20db977e84a095444d0172442655b8. Both protected paths and the full earlier history remain. All nine baseline methods, thirteen current editor methods, nineteen original UI methods and ninety-four original app XCTest method bodies are preserved. The second protected path, ios/CherriApp/Views/CodeEditorView.swift, remains absent. The authenticated editor Git blob is 949af67b323299ed9c4f7c1ef952a16b4d25b4d3, SHA-256 2be445fa03b3561d912698e22f3e4ee7e8c53659f870c38173ab51aa22f1044a.

### Exact behavior and preserved assertions

Startup consumes a successful window-wait result once, immediately after the wait and without intervening UI action. Foreground, exact control identity and hittability are fresh; later polls observe again. The original twenty-eight-second deadline stays unchanged. E07 avoids editor/WebView queries only where the unique segmented selector and both buttons determine that branch; the dual-pane branch still observes both panes. Selected state is reused only within the same observation. Schema2 reports unobserved fields as null, while historical schema1 remains strict. Unique controls, current hittability, the real tap, selected-target evidence, fixture bytes, checkpoints, the original three-second transition deadline and downstream waits remain.

### Actual focused qualification and its limits

Python22 original custody: /mnt/development/projects/evidence/cherri-root-native-complete-intake-20261201/ios-E02-E07-query-cost-fix-proposal-01/qualification-02/original-intake-01/result.original.json, SHA-256 26c1c520e7d71974b476fddd68a74029cf3ac011ce90e11d98f563df3d1b0386. All twenty-two methods passed. Portable Swift260 original custody: /mnt/development/projects/evidence/cherri-root-native-complete-intake-20261201/ios-E02-E07-query-cost-fix-proposal-01/portable-swift-qualification-02-original-custody-01/result.original.json, SHA-256 d8245fb978a4722ec929393d84ec0d71d32808bc14e6b54495a713997edef1e6. All two hundred sixty assertions passed. The first portable compile naming failure remains failed, with zero control-executable invocations. The preparation-only missing-fixture finding is retained. No original native failure is relabelled.

This review grants no Xcode app, XCTest, simulator, native UI or full-suite acceptance. The unchanged R23 gate must verify actual baseline/reviewed/HEAD ancestry, both complete protected snapshots, committed review bytes and clean protected working tree on the integrated source. The historical baseline result stays separate. The review JSON is a genuine raw/C2 dependency; its update participates in planned canonical regeneration, even though these Swift files themselves are outside those cohorts.


## Review of the 2026-12-02 current-K editor query and selection correction

The reviewed implementation is eb5f1841b1a8b69cce6608a37acacb1040264bf7, tree
1b5cb78c8ae398128d8759216a7139c1dea1d531, sole parent 69af0c7809511e6ef052ecbae7ce653fc21c22e9, published on
agent/cherri-p10r15-editor-ui-k69af-20261202. Its public full-source custody is
editor-ui-query-selection-K69af-proposal-01/publication-01/result.original.json,
4,225 bytes, SHA-256
9d381d3dca6ff2a280d2f22eceb4a0f1ea9e8160cfd5cb636d55d28391ad2b20.
The complete 8,607-row source map is 2,468,003 bytes, SHA-256
675eb31c0b734ae7557478135980793eb288c9a5d508266db45f1a108c1d8049.
Exactly five existing files changed; all other 8,602 source rows are unchanged.
This review is a separate metadata descendant and names the actual published
implementation, never its own future commit.

The immutable baseline remains 76d722502e20db977e84a095444d0172442655b8. The protected editor
blob is 5449021ceb8435bc43cc2d8b6ab141a887ea6414, SHA-256 f518f635d400651d2fabb8a4fac2e83f225d4d459ef909703b348bfd92711915.
All nine baseline method identities and all thirteen current editor XCTest
method bodies remain exact. ios/CherriApp/Views/CodeEditorView.swift remains
absent. The complete historical review above is retained byte-for-byte.

### Startup query cost and unchanged readiness

The startup helper performs a fresh firstMatch.exists on the same typed query
before requesting its full positive match enumeration. A missing Create control
therefore does not require that enumeration before the Editor query. A positive
query still yields all matches for exact cardinality and bound-control identity.
Creation remains observed before the editor, and absence is not cached across
observations. Foreground, completed window-wait semantics, fresh control
readiness and hittability, the single bound real creation tap, and subsequent
polling remain. The six-second document cap and twenty-eight-second overall
startup deadline are unchanged. A late observation still fails; these portable
controls do not prove that synchronous accessibility queries finish promptly or
that a native non-hittable editor has been repaired.

### E07 readiness, real tap and selected-target evidence

The pre-tap readiness observation still requires the fresh unique segmented
selector and both exact button identities, with the actual target hittable.
After the original real tap, the observation requires the fresh unique same
target to be selected. It does not request a second activation point when no
second interaction is being performed. The original shared three-second
transition deadline, actual tap evidence, unique selected target, and all
subsequent editor, source and document assertions remain unchanged. The
selection branch cannot use the dual-pane fallback.

Schema3 explicitly records the unobserved post-tap targetHittable,
editorExists and previewExists fields as null. The collector requires the
matching ready-to-selected schema/stage/target transition, monotonic timing
inside the original three seconds, real tap evidence, and selected true on the
unique target. Historical schema1 and schema2 validation stays strict. No
missing accessibility observation is converted into successful readiness.

### Actual focused qualification and preserved failures

The independent source review is
UI-five-file-independent-review-01/mechanical-review-01/result.original.json,
7,731 bytes, SHA-256
2ae7861f85c7fd0c564e6a9976a3b417e7d3eee331ed323c340c6244895d69b0.
It joins all twenty exact reversible operations, the five published source
bodies, all thirteen unchanged editor methods and the eight unchanged historical
Python test classes. Its separate original Python-result join is 1,700 bytes,
SHA-256 8aff00680dead6f2cf468658dc71de424bf25b949f1c59e0e6b2d2272332e19a.

The actual Python producer is
editor-ui-query-selection-K69af-proposal-01/python-qualification-02/result.original.json,
1,449 bytes, SHA-256
4a42be49583c3e2282b572e3eb67648be57448e92f9e920878862a5d23eff15c.
All thirty selected methods passed: sixteen original pane-observation controls,
six original scoped controls, and eight additive post-tap controls. The earlier
missing-contract attempt remains retained as a failure.

ROOT's actual portable Swift producer is 17,992 bytes, SHA-256
c466f1cd2eb1d6c5430c44348ed8c10cfacff52a216966e5e941918f9735ec15;
its original custody is 19,979 bytes, SHA-256
2f88576c2667d9f5f5170261ece21dea99f55384927f8da26ebc69fc96145e12.
The original 260 assertions are retained and all 287 assertions passed.
The actual operation is job_e4506681b051; ROOT's closure retains 29 originals
and six freshly absent groups. This source review uses ROOT's genuine
qualification/publication authority and does not claim a second Swift execution.

The original current-K native UI failures remain failures. These focused
results grant no Xcode app, XCTest, simulator, native UI or complete-suite
acceptance. The unchanged R23 implementation must still verify actual
baseline/reviewed/HEAD ancestry, both protected snapshots, committed review
bytes and a clean protected working tree on the selected successor. The
historical baseline-diff result remains separate.

The review JSON is an explicit input to the unchanged raw/C2 dependency
fingerprint. Its real new bytes therefore require genuine
raw505 -> C0 -> C1 -> C2 generation before the tracked 56-gate report is refreshed.
All four default --verify-commit artifacts remain required. No previous
report's fingerprint or source SHA is restamped, no historical result is
relabeled, and no verification scope or original gate selection is reduced.


## Native-only implementation review metadata for 9d6cb628f32f054f38d8a6ec18f8823be9935c3c

This append-only entry binds the actual two-parent implementation merge; it does not name its future metadata child as the reviewed implementation or as a feature origin.

- Implementation commit: `9d6cb628f32f054f38d8a6ec18f8823be9935c3c`.
- Implementation tree: `e511cd8e0e09bf8db7b1efd57e326eaaf5063f39`.
- Ordered parents: `dcc34dcb6286d8c524b0bf7f3c8be051b8692e1a`, `32c8a74cec66aeb17b37dce961e56bf4977b2d28`.
- Publication receipt SHA-256: `77c266d777c9cb414b7af9a505716e4f354f951ca9cf0e950a1b2420e6e90242`; complete 8763-file map SHA-256: `cfcc8932b814c1aa98e070eddd67cedc962de9fbf8a1d151892387d6b5c54ea9`.
- Protected file: `ios/CherriUITests/CherriEditorUITests.swift`; Git blob `e1208da1522fa37ee8530171b64da30f76241bd4`; SHA-256 `ba9d148b569710d83addc55b32160fe110eb8da7ce9ed641fe44a17dd6236c69`.
- Fixed baseline: `76d722502e20db977e84a095444d0172442655b8`. The complete baseline object, all nine baseline identities, all thirteen current identities and the second protected record are unchanged.

### Independent source review chain

The native E07 migration was reviewed in `10302dc7f134d406c154b43f627145b7430134baca9a35fa28e79a60b667c936`. It retained the semantic assertions, original timing budgets and negative coverage while requiring actual native preview observations. The local DocumentGroup startup successor was independently reviewed in `dd1cccdf4c2dfac151cf324552f06939c128a23243b897a3a29362b5c4567ea7`; all thirteen protected method bodies remain exact to that native predecessor, and only their common setup uses the real local-folder prerequisite. The complex integration review `2b7f27b7a2d1ac213496f5bb6cd64e371abd60d8d9392bbd6881e48d17bcc856` verifies that the published implementation retains the resulting protected bytes unchanged.

The existing reason and all complete historical Markdown bytes above are preserved. No baseline is reset, no test is removed or skipped, and no historical runtime receipt is relabeled as current.

### Provenance and current validation scope

The fork registry retains all 77 action entries and all 187 earlier infrastructure entries byte-equivalent in their existing order. Eight appended records attribute the exact union of 160 changed implementation paths to the actual introducing commits: `02dde0028e8fc08fb88d5040e036b3fb346b8ce0`, `1cdd232a7c6d7afe07d35bf3e292d4b07a3c3c47`, `8cfa92f2ec8e819dfa78cb84e6ece7ed428741ec`, `3ea4b55eba6cbc44f76dec62aaf0cf04679fb53c`, `18913e572d00a349d7a807d0e595faf63e9b7ebe`, `dcc34dcb6286d8c524b0bf7f3c8be051b8692e1a`, `32c8a74cec66aeb17b37dce961e56bf4977b2d28`, `9d6cb628f32f054f38d8a6ec18f8823be9935c3c`. The metadata child is unbound and contributes no implementation origin.

The separately retained presentation-generation receipt `08aa955f2bbaf55c272ff2eb9ba635cd2d44f98b35cdf2d310e7dde914a85b30` records real byte equality for 106 generated resources. The single startup diagnostic Python control remains separately scoped. The original 56-method run remains a 55-pass/one-failure result with its separately corrected Git-fixture control; neither result is restamped. Thirteen complex unit methods are source-authored and remain unexecuted. Real focused startup UI, the complete native cohort, current canonical/ordinary/full-CI checks and release acceptance remain pending and must use their genuine source identities.

## 2026-12-06 — current native source preservation successor

Reviewed source: `9ae5578db47d9360b06ca46f1bf54b24acee20d3`.
The immutable baseline remains `76d722502e20db977e84a095444d0172442655b8`; the preceding reviewed source was `9d6cb628f32f054f38d8a6ec18f8823be9935c3c`.

Independent source-preservation receipt SHA-256: `4151359d7b4072fe9a2a5947c0e40ef662a33e4acf62d034af248d25342fa268`.
Protected source diff SHA-256: `f5fd9d784ca998ff5fd365a4840ea6787560c2c045b250336583e03a6b302991`.

All thirteen previously reviewed XCTest method bodies are byte-identical, and all nine original baseline identities remain. One additive test, `testE03EnumMemberRenamePreservesWireValueAndNativeHistoryUI`, uses the actual Build/Rename controls, exact complete UTF-8 source equality and original native Undo/Redo. It asserts preservation of the original implicit enum wire value after renaming, qualified/inferred member edits, and unchanged unrelated comment text.

The reset helper permits one real horizontal swipe only when the unique enabled Clear Source control lies entirely outside the actual toolbar/app viewport. Other non-hittability fails. Current enabled and hittable state is still required before the sole Clear tap. The original two-second existence wait, actual confirmation, and shared five-second confirmation/empty-source deadline remain. Toolbar restoration follows exact empty-source proof.

The reviewed UI blob is `ecef50c43ce1540a5096acb51403834b85a279c9` with SHA-256 `9dbe8b6d008975912aaae212199d1d8a79320cbb106d1b137a4d619a91361519`. The second protected path, `ios/CherriApp/Views/CodeEditorView.swift`, is absent in the baseline, preceding review and candidate; its null pins are preserved.

This entry appends to all 35,494 preceding Markdown bytes (SHA-256 `02a1afc3e9257f6a79f26c1921426f46d8c6a89a08de196208530cab0116c96b`). It grants source-preservation review only. Native execution, ordinary CI, the other release gates and actual distribution are separate requirements.


## 2026-12-08 — recovered native Rename source review

Reviewed implementation: `15520f5a7121c5681f36e0fcfdd479fe8e29314b`, an actual ancestor of release source `4d753dbc5badacfa2a194b0d79bbcb12c67b7afa`. The protected editor blob is `510c4af199112f9f80305a22d459938f9df0b780`, SHA-256 `6857e9098f67fb5dfcfb15a74fccb3f81b0945ab0efd378358a77bdcdb3f6092`. The immutable baseline, both protected paths, all fourteen current identities and all nine baseline identities remain unchanged. The second protected path remains absent.

The complete preceding 37497 Markdown bytes, SHA-256 `ab6d96dab9dd02e76e27db50ac0acadfb622fbad51d245cd9dafd6a9798706c6`, are retained verbatim. Independent ROOT source review removes only the 5,243-byte helper (SHA-256 `c25a7a3c083e6252debc76d9f9044a2a1ae24a9e74d4513bf54069e89c6e8b45`) and reverses its two exact callers to recover the entire preceding `9ae5578db47d9360b06ca46f1bf54b24acee20d3` protected file byte-for-byte. No downstream source, original wire-value, Undo/Redo assertion, existing wait or test identity changes.

Current 2026-12-08 reviewed successor 15520f5a7121c5681f36e0fcfdd479fe8e29314b pins the already implemented native Rename geometry-settlement helper and its two callers. Independent exact reverse-source proof restores the whole preceding protected file byte-for-byte after removing only the 5243-byte helper and replacing its two guarded callers with the original taps. All fourteen existing test identities and all nine immutable baseline identities remain; every downstream source, wire-value, Undo/Redo assertion and original existing wait remains unchanged. The helper requires one unique native foreground dialog/action/keyboard, exact text, enabled/hittable state, finite contained geometry stable for 0.35 seconds within five seconds, and one observed action-center touch. Failure calls XCTFail and never guesses a coordinate. Source review only: historical Core4939 runtime evidence remains attributed to its original commits; current722 execution, canonical raw/C2 regeneration and other release gates are independent and not accepted here.

Original provenance recovery receipt: `native-r23-provenance-recovery01/receipt.json`, SHA-256 `ee6b3a9fc82aa51e44aa372a3b2ff24eeec11e52d210dab7d5496af3cc80c6c4`, retained under `/mnt/development/projects/agent-evidence/cherri-release-first-56e4fbd8/`. All nine listed original receipts were independently rehashed during this review. Their original outcomes remain: UI08 Enum PASS on c50f08f3/Core4939; UI09 FAIL before Rename; UI10 FAIL; UI11 zero-test routing FAIL; UI12 original E03 and four selection unit methods PASS on 3a7f4747/Core4939. These are historical results, not current722 runtime evidence.

This metadata review grants source-preservation acceptance only. The unchanged R23 gate must still verify committed review bytes, ancestry, both complete snapshots and a clean protected working tree. Because the review JSON is a genuine raw/C2 dependency, its new bytes require the original raw505 → C0 → C1 → C2 producers before canonical artifact acceptance. No old fingerprint, source SHA, test result or gate report is restamped. Full56/179, native/device execution and release acceptance remain separate.

## 2026-12-27 — D03 migration selectors

The independent technical review in `REPORT-5.md` (SHA-256 `507378710066e8de16667b88cb069a20d7cc516083e3fd0aa5d96954bba2e353`) covers `5ea3303a70b7c83212bbd7e72bd0d138b4c6b00c`. This entry records source preservation only. It makes no claim about simulator execution or release readiness.

In `CherriEditorUITests.swift`, lines 534, 612 and 626 now match `docsResult_docs/language-v2/migration.md:`. The identifier combines the Swift result prefix and the index section ID. The diagnostic observation, default exclusion and explicit migration lookup use the same path. Replacing those three prefixes with `docsResult_fork-language/migration.md:` restores the exact editor blob at `15520f5a7121c5681f36e0fcfdd479fe8e29314b`.

The new blob is `840ddac431ddb344128f189a7331c2dbb67fbe53` (SHA-256 `3fcb9e3aca46cb79f586dbf83d755f0b1c6e104fa73d25bca0a89119601ad9b7`). All nine baseline methods and fourteen reviewed methods remain. The other protected path, `ios/CherriApp/Views/CodeEditorView.swift`, remains absent. The baseline and prior review history are unchanged.
