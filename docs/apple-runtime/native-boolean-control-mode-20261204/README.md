# Boolean control modes — native title contract

Implementation [`5175d7fb890b93b56af49b4cc0dffa833812f582`](https://github.com/davidpovarsky/cherri/commit/5175d7fb890b93b56af49b4cc0dffa833812f582)
makes the derived native `controlMode` nil when the original plist parameter
is a Core Foundation Boolean. The raw parameter remains a Boolean with its
original value. Other integer values, the group-depth algorithm, action count,
identifiers, UUID references and source-edit behavior are unchanged.

The prior model excluded Booleans from its group stack but still returned
`true` as integer mode 1 to its other consumers. The unchanged native preview
uses that property both for `WorkflowAction` and for `groupTitle`; mode 1 can
therefore select Otherwise. This successor fixes that remaining derived value
without changing the frozen `NativeShortcutPreview.swift` file.

Branch: `supplementary/native-control-mode-67096aab`.
Parent: `6c1ba33294c95990f588c3e0c8c651bb7cb01f4a`.
Implementation tree: `51b17f93c1b27ff8186ab2c9a5cd425b485e2fbd`.
The previous `7bf3eff1` implementation and `6c1ba332` evidence remain intact.

## Actual causal result

Mac1 executed a bounded Darwin Foundation/XCTest comparison on 2026-12-04
at 09:51:33–09:51:44 UTC. Both Swift compilations exited 0. The same seven
methods, generated resource, original library sources and compiler flags were
used for both phases; only the production decoder source changed.

| Method in `NativeShortcutLayoutParityTests` | Baseline `6c1` | Candidate |
| --- | --- | --- |
| `testOpaqueAndNonGroupFieldsDoNotIndentFollowingActions` | PASS | PASS |
| `testDifferentActionFamilyCannotCloseOrBranchAnOpenGroup` | PASS | PASS |
| `testUnsupportedBranchesDuplicateAndMissingIdentitiesDoNotInventGroups` | PASS | PASS |
| `testBooleanControlModesRemainRawValuesWithoutChangingHierarchy` | FAIL | PASS |
| `testBooleanTrueUsesOriginalIfTitleInsteadOfOtherwise` | FAIL | PASS |
| `testNestedIfMenuAndBothRepeatsPreserveEveryMarkerAndReference` | PASS | PASS |
| `testGroupIdentityUsesExactUTF8AndMalformedRowsRemainVisible` | PASS | PASS |

The baseline test process exited 1: two failed methods, five passed methods
and seven assertion failures. Its title projection actually returned
`[Otherwise, If, If, Otherwise, End If]` for `[true, false, 0, 1, 2]`.
The candidate exited 0 with seven passing methods and zero skips, including
the expected `[If, If, If, Otherwise, End If]` title sequence. Both complete
sets of terminal XCTest lines are preserved in the original streams.

The [original result receipt](originals/evidence/attempt01/result.original.json)
has SHA256 `bcdc58df4c2b14f1aa75cd441398e620454349c14f90137e6edd966c87e068af`.
No failed result was rewritten or promoted to a pass.

There are seven distinct method identities in this component after the
successor: the existing six plus one new method. The two historical runs must
not be counted as thirteen distinct tests. The old six-method proof remains
valid for its historical source and narrower depth/stack contract.

## What the title case actually executes

The production `NativeShortcutAction.decode` and Foundation binary-plist
parser execute directly. All returned raw parameter dictionaries are compared
to the separately deserialized original plist, and the original input bytes,
row count and indices remain checked. The prior test helper changes only its
Boolean-derived-mode expectation to explicit nil; it still checks raw
preservation and unchanged non-Boolean mode values.

The additional case combines the exact, unchanged private `groupTitle`
function body with the original `WorkflowAction.displayName` implementation
from Aeastr/SwiftShortcuts at
`d95c0d5b6efaa5bbab7fc3ab5a8794f897ef384e`. The actual library
`WorkflowAction.swift`, `ActionMappings.swift` and `CommonWords.swift` are
compiled without replacement code. Their original MIT license and
[Git blob binding](swift-shortcuts-source-binding.json) are retained.

This is a **title projection plus original library model**, not a rendered
SwiftUI card. The test does not execute the full card's intermediate
compiler-metadata or catalog-title fallback branches. The driver compares the
projected method byte-for-byte with the untouched preview source before any
compilation. That method's SHA256 is
`161bddcaaf412c7a6c4f1a5dafec18ae812c83af2835dbde5d19df2ddeadf0d8`.

Both executables load the original generated presentation resource through
real `Bundle.main` at
`Contents/Resources/ShortcutPresentation/presentation.json`. No stub loader,
alternate catalog, source-map reconstruction, compiler or JavaScript editor
is introduced. The native source and shared presentation pin remain unchanged.

## Source binding

| Input | SHA256 |
| --- | --- |
| Baseline decoder | `b7189e5fc1681f9a0d775c032e1d57cb30b4551cf050f8bb673ecf3d08c73e1b` |
| Candidate decoder | `79def06bcb543e8054cf2d4e264ed131deffe409bc331091b8f3d8f1f7968ea4` |
| Same seven-method test source | `8750037c39954047209c9b9256505706cd6d3533c0c303513d2242743087de05` |
| Same generated resource | `e5d7c9b0350feff5af8524fdd9f82f7be8e88f59cb566c62b3e885093410c1bf` |
| Input manifest | `af28166e0a68fe314f8012ef6c5c24f48027b8049550909f90b567801e8f31a8` |
| Driver | `b1a9a51e592bd4a5b52d463140723df17eaa3dd915d728ee92d53cd307270f90` |

All eleven declared inputs were unchanged before and after the actual run.
The [input manifest](originals/source/input-manifest.json), driver, complete
source copies, original command streams and result are archived byte-for-byte.
The [source binding](source-binding.json) identifies all seven method names and
their exact source qualification. The local implementation commit
`c02b2f7d9d5138f1835dd7ac0d03ff4659f10fc7` has the same complete tree as the
canonical commit; the canonical parent, tree and both source files were read
back before this metadata child was prepared.

## Web comparison and retained setup failures

Source inspection of preview-shortcut `d6b4dae19ce7ec5c9bddf2f55beab3196d5ec5d0`
shows strict numeric comparisons in `layoutActions` and a strict `switch` in
the conditional renderer. A Boolean is an invalid layout mode; `true` follows
the conditional renderer's ordinary If path rather than its numeric Otherwise
case. This is a source-level comparison, not new web runtime acceptance.

Two attempts to run a small real web-renderer probe executed **zero cases**.
The first stopped on a CommonJS/ES-module Playwright import mismatch. After
correcting only that setup, the second stopped because the installed Chromium
launcher had no executable binary. Both failed receipts, source inventories
and probe versions remain under `web-attempt01/` and `web-attempt02/`.
The 118 tracked preview inputs remained unchanged. No browser was downloaded
and no website source or deployed site was changed to obtain a result.

The first Foundation outer launch also stopped before starting its driver or
Swift: an invalid `Popen` keyword caused a TypeError. Its original provider
record is retained in
[foundation-launch01.provider-record.json](foundation-launch01.provider-record.json).
Correcting that outer invocation left the frozen eleven proof inputs unchanged.
The next launch produced the actual comparison described above.

The successful invocation used the task's own workspace lock and module cache,
with a 1 GiB budget plus 2 GiB disk margin. Its immediate admission snapshot
recorded 51,216,269,312 free disk bytes, 4,352,442,368 free/inactive/speculative
memory bytes, and no process using the task workspace. No other process,
simulator, cache or source checkout was modified. This is resource admission
evidence, not a speed or memory-performance benchmark.

## Review, custody and integration boundary

The unchanged independent
[source review](native-boolean-control-mode-source-review.json), SHA256
`a9b04a65684e3f7b6840bc6088b5ddc1a9077d1394984692523c25b11125c445`,
confirms the two-file scope, raw-value preservation and exact title projection.
Its historical execution-pending status is preserved.

The independent [execution review](native-boolean-control-mode-execution-review.json),
SHA256 `8cba018870ebff99dd1e9c721688aa115d64c1c01a4f4550a5c2dacfb98930d5`,
checked the live Mac1 originals without rerunning: all eleven input bindings,
both executables/resources, sixteen command streams, both seven-method sets
and their original outcomes. The library Git-blob acquisition and initial
outer-launch provider record are separately documented owner checks; the
reviewer did not claim an independent read of those two records.

[Public text inventory](public-text-inventory.json) identifies the exact
copied originals. The retained inventory additionally binds both compiled
executables and both bundle-resource copies on Mac1 under
`/Users/m1/builds/cherri-native-control-mode-67096aab`. The full receipt's
`cherriCompilerExecution: false` and `swiftCompilation: true` fields distinguish
the compiler being qualified from the Swift compilation that actually ran.

This successor is outside the four frozen supplementary UI scopes and does
not delay primary S. It changes no compiler semantics, source text, source
mapping, outputMode, Nothing behavior, action catalog, source pin, main branch,
website deployment or TestFlight release. Matching-source iOS qualification
and final integration remain with the existing owners.
