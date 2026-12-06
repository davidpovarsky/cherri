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

At this source checkpoint the two new gesture methods are **not yet accepted**. Their actual run and any failures will be recorded separately; component qualification is not rendered-UI evidence.

This component does not close the original native330, 56-gate or 179-requirement matrices, Apple Shortcuts runtime acceptance, signing, release or TestFlight distribution.
