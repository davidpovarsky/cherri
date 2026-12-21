# Source-preserving transfers across native control scopes

This component extends the existing native structural-edit transaction so an independently movable action or a complete control group can move into or out of another control scope. It operates on the original authored source and the compiler's authenticated version-2 source map. The original compiler rebuilds the candidate, and the entire rebuilt action graph must match the planned graph before the editor publishes the change.

The production delta is confined to `NativeShortcutStructureEdit.swift` and the new `NativeStructureTransferSafety.swift`. The original source-region scanner, drag/drop UI, document/session history, parser, compiler semantics, collection editors and production project definition are unchanged.

## Authored text and graph identity

A move transfers the complete proven source region as bytes. Existing indentation, comments, Unicode, CRLF, missing final newline and multiline literal contents are preserved; the operation does not reconstruct a script from a property list or automatically reindent it.

Whole If, Menu and Repeat regions remain atomic. Parent/child overlaps, self-drops, stale source mappings and non-atomic regions remain rejected. The original legacy graph-only entry point retains its same-scope guard.

The only graph adjustment beyond the requested permutation is rebasing generated Number header names whose complete global ownership and emission order have already been proved. Ordinary Number/Text data is unchanged. Incomplete ownership retains the strict original proof, rather than guessing a generated header.

## Deliberately bounded admission

The helper proves a finite whole-workflow contract for the original literal/control families: Delay, Number, Text, Nothing, conditional, counted/each Repeat and Menu. It rejects unrecognized action providers anywhere in the workflow. A terminal Nothing outside the moved region is required.

Actual ActionOutput references must remain wholly inside or wholly outside the transferred region. Duplicate owned UUIDs, external input/output edges, contextual and named-variable carriers, named writes, unknown discriminators and malformed native carriers remain rejected. Control-result and Delay-output UUIDs may not be observed anywhere, including within the transferred region: those actions can relay an implicit Previous value whose binding would change after a move.

The original compiler's conditional input envelope is admitted only with its exact two outer keys, exact two attachment keys and a valid ActionOutput identity. It does not authorize arbitrary dictionaries that look like `WFInput`, opaque provider parameters or compound `WFConditions`.

Both carrier walks have a 100,000-node budget and a 128-level depth bound. Failure to complete the proof rejects the edit.

These restrictions define the delivered capability. They do not claim that every provider action, every input carrier or every possible cross-scope move is safe.

## Original implementation and qualification

Base: PR42, `e867b56ed76cc3f625f4120c9b3eb2d7bb3ac98c`.

| Input | SHA-256 |
| --- | --- |
| Planner | `53ecc467bc7342187f881ab7a3ca29db46108e5337eb4454e04904f5051e8576` |
| Transfer safety helper | `32862f4af7ba09eb96b1efa29cb42c3b157ef6ce7028642121837ee67e43346f` |
| Original source-region scanner | `3171df1a8a1117a4dab07b1d9153a5b42355d4913afae7d9dcc8f4de4edc2ca9` |
| Original C compiler archive | `12aeb6f6a7f9b56437c6f9ff94d44c37f335778e51dab706c074dd569ce772c6` |
| Final original-bridge tests | `dd5c73360b4fef6b168db3423106eb4d9a474a371807760dde95ebb5d43242a0` |
| Final safety tests | `0c45ef84045b0afb1e440525529612dbe0e520bfd634b9c6a8623f5535cacc20` |

Actual iOS Simulator XCTest uses the original Swift bridge and original C archive. The optional component scheme is `CherriCrossScopeAcceptance`, generated from `ios/project-cross-scope-acceptance.yml`; it includes the same authored test definitions and original production sources, with no mock compiler.

| Cohort | Actual result | Interpretation |
| --- | --- | --- |
| Baseline 01 | 3 PASS, 10 FAIL; exit 65 | Original same-scope planner. Eight feature failures plus two incorrect new fixture assumptions, all retained. |
| Baseline 02 | 3 PASS, 1 FAIL; exit 65 | Corrected negative fixtures and omitted-input rejection pass; whole Menu transfer still fails on the original planner. |
| Candidate 01 | 28 PASS, 7 FAIL; exit 65 | Conditional positives expose the missing exact original conditional input envelope. Three original generated-Number regressions pass. |
| Causal old-helper cohort 02b | 2 PASS, 4 FAIL; exit 65 | Four actual did-not-throw failures prove the Delay relay and over-depth defects. |
| Final candidate 03 | 39 PASS, 0 FAIL; exit 0 | 16 original-C bridge methods and 23 safety methods, no timeout, 16 producer-pinned inputs unchanged. |

The accepted component union is **42 distinct methods: 39 final plus three original Number regressions retained from candidate 01**. It is not a single 42-method run. Earlier failing cohorts, original assertions and source versions remain preserved. The four causal failures are actual failed Throws assertions, not fixture compilation failures.

Final raw stdout: `f526e503195751be488a7651c5e6e1ed392ea6d44ade6b0681132c1a1453d1e2`.
Independent output review: `8c20d0037e7399592a2c8a8f15dd92952e81307aef479a8d707011bb763c1e9b`.
The independently checked packet contains 41 manifest originals and 42 archive members, SHA-256 `efcc0072817b7fb594ec71559e7326c1c3cc9837e7e29ebbca4a85c303a71175`.

## Actual application gesture acceptance

Two new methods in `NativeCrossScopeSourceEditingUITests.swift` type the authored script through the real editor, build it with the original compiler, drag actual source-backed controls, compare every source UTF-16 unit, use real Undo/Redo menu controls and rebuild the preview. One transfers a root Wait into an If; the other transfers an entire Repeat into an If.

The optional `CherriCrossScopeUIAcceptance` scheme includes the unchanged production application, pinned CodeEditorView and SwiftShortcuts, original resource guards and local document-browser startup helper. The test setup derives from the already qualified PR44 UI helpers (original SHA `a67612454f5b5a1d814c519a002eafa1a80447e3d4cec9ab474c2036c1a749c6`), without modifying that original file. No application-state injection, script injection, runtime WebView or provider operation is used.

The component source is committed as `9093b88da48d28e6a21b08bc60b636cc57cadaa0`. **Both allocated application gesture methods passed in distinct original UI cohorts**. These results qualify the two source/history scenarios below; they are not a full application-suite run:

| Original UI cohort | Actual result | Scope |
| --- | --- | --- |
| UI05 | Whole Repeat transfer PASS, 88.261 seconds | Actual native drag into If, exact source, Undo, Redo and original rebuild. The separate root-action case failed its viewport/hit-point precondition. |
| UI06 | Root-action case FAIL | XCTest accessibility identity failed before the gesture. |
| UI07 | Root-action case FAIL, 67.809 seconds | The gesture was attempted, the viewport scrolled during the edge hold, and the authored source remained unchanged. |
| UI08 | Root-action case FAIL, 81.598 seconds; xcodebuild exit 65 | Faster release kept the viewport stationary, but the authored source remained unchanged. All 189 pinned inputs stayed identical; no timeout occurred. |
| UI09 | Root-action transfer PASS, 85.858 seconds; xcodebuild exit 0 | The same test source and 189 inputs after a fresh boot of the owned simulator: actual root Wait into If, exact source, Undo, Redo and original rebuild. No timeout or skipped test. |

UI08's original UIKit log records the actual drag session entering `Connecting`, then `_UIDruidSourceConnection` timing out and cancelling the drag, followed by `NoDragAllowed`. This observation explains the absence of a completed drag in that run. It does not establish successful root-action UI behavior or diagnose every earlier failure. The source planner and original production drag implementation were unchanged throughout these UI cohorts.

UI09 followed a shutdown and fresh boot of the owned simulator. No production or test source changed between UI08 and UI09. Its original UIKit log records the actual drop request, `performDropWithItemCollection`, the destination entering `Dropped` and the source completing the drag. The successful original XCTest checks the full source/history/rebuild behavior. The earlier connection failure and every failed cohort remain retained.

The latest test source is `014f614c5ea49d4e71209c66170124c006551acc0b73d60b634c26d96ba331e2`. It retains the same authored fixture, action identities and full source/history/rebuild assertions. Its viewport logic uses observed native control geometry and actual gestures; no drag payload or app state is injected. The root case's release timing differs from the retained Repeat case's slow drag and one-second hold.

| Retained original evidence | SHA-256 |
| --- | --- |
| UI05 raw result log | `486507e63063230065f4ba98c988e500556aa99dfd5e11b070780da79389fd55` |
| UI07 raw log | `41430f719b2588886d5878799ef2ade0e4cc3f591cf3b91ac51546f69d0d61af` |
| UI08 raw log | `4d5051efd930e42a6cbec6d2b84964296a9dd88bc9a85b4a17ce4043c5954bbf` |
| UI08 test summary | `15bb2208ead1b320f655c546989e270ba027fadb377aced174b43717ceadba68` |
| UI08 original UIKit drag log | `61475cfb597702220d641b69c231c8ba96958e35c8ecb04638a6e810fdd53687` |
| UI09 raw log | `4a2efc4eabe4b2352a96048ab1f42f51ce978a2cfc0eec8040f666d3ad4be787` |
| UI09 original producer receipt | `39985c6cca21ad9e1352ffe9ec99a8397a852c1a1cc760413a090c59ac9b0ca5` |
| UI09 test summary | `871b0a9f8f35e2b792e869bd3f34d56559c72d2db8f7e0ce36e8c040a0000664` |
| UI09 original UIKit drag log | `0b8f7345fb0ef394e86a3da03155884a190f6fb460c770c866ed1b92c2363416` |
| Fresh owned-device boot receipt | `4d04bcf2afcf8e1cc230ae098d7958a5db612c68614ff69e59bc6b908039f1b0` |

The original failed cohorts, xcresults, screenshots, recordings and source bytes are retained privately. No raw capture, user corpus or build product is committed. The bounded gesture gate is satisfied by the retained Repeat result in UI05 and root-action result in UI09. No accepted scenario was replayed to build a larger passing count. Independent evidence review accepted this scoped qualification. The draft remains available for original-owner integration.

This component does not close the original native330, 56-gate or 179-requirement matrices, Apple Shortcuts runtime acceptance, signing, release or TestFlight distribution.

## Final independent UI evidence review

The independent reviewer accepted `ACCEPT_SCOPED_SOURCE_AND_RETAINED_UI_QUALIFICATION` with no blocking findings. The original review is SHA-256 `3a29f43839d61e45be581360fd27f61c87f959a69795dfd9cc6afe5408a103c7`. It checked 818 retained original entries (198,581,671 bytes), including the actual source versions, receipts, raw logs, xcresults and capture attachments. The private custody manifest is `4c9ef9878c5104b2342c821ccd07de3b97c9bf50b38d8a61b09bd758782c19d5`.

The reviewer verified all 189 UI08/UI09 input pins, original compiler archive/header/module map and the unchanged production code. The entire Repeat test method remained byte-identical from UI05 through UI09 (SHA-256 `e0ccd70a40c21132e237c5e890eb40625001c811ce191d3bda2f33af876b6c9a`). Original source comparison, Undo/Redo, rebuild assertions and test deadlines were preserved. No reviewer test or compiler rerun was used to replace the retained evidence.

A custody limitation remains explicit: the standalone UI05 and UI06 controller script files were not found in the bounded original workspace inventories. Their complete recorded command arguments, producer receipts, source pins, actual test source, logs, xcresults and capture attachments remain available. Controllers for UI07–UI09 are retained. The missing standalone scripts were neither reconstructed nor represented as recovered originals.

This qualification covers the two allocated scenarios on the recorded English iPhone 18 Pro / iOS 27 simulator. It does not establish Hebrew/RTL, hardware, all-provider or whole-product acceptance. UI-test-only setup controls visible in captures were not used to perform the tested source edit. All failed cohorts retain their original outcomes.
