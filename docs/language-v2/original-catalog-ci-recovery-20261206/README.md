# Original catalog CI fixture recovery — 2026-12-06

The two original catalog parents from failed runs [47438230690](https://github.com/davidpovarsky/cherri/actions/runs/47438230690) and [47439640354](https://github.com/davidpovarsky/cherri/actions/runs/47439640354) now pass on the 549-entry compiler source inherited by the editor-service stack. This is a catalog/compiler component result, not complete compiler or Apple runtime acceptance.

## Recovered repair

The existing December 4 source proposal was recovered from its original archive, not rewritten. Its independent source review is 6,293 bytes with SHA-256 `d584d45b776564a12a83ebfee14d9d5a202453411e87369b712721ab05c89145`. The preserved proposal patch has SHA-256 `5179c08365d144e2fa15cb674fb2fc0c790075a0cff12b10b9247060e770e38a`.

The original failure was causal: eight actions needed includes visible only through the existing standard-action adapter, while the test helper scanned upstream bytes directly. The literal-only optional fixture also selected quoted text before Boolean/integer/float type dispatch. Neither failure required changing valid compiler semantics.

This delivery applies exactly those two helper edits, restores the two proposed test parents and formats the new test file with the original Go formatter. All existing assertions, six parameter dimensions and nine original negative controls remain unchanged. The added tests exercise the real compiler, check complete emitted action graphs, require the eight missing-include cases to remain rejected without their includes, and reject six wrong scalar/dynamic/range values.

## Actual execution

The single corrected-source execution completed in 109.058 seconds with exit 0: **28 distinct named PASS identities, 0 FAIL, 0 SKIP**, across five parent tests. Both original full-catalog parents ran once; no successful Books or editor-service evidence was replayed.

The reports contain 549 entries: 541 callable actions and eight language constructs. All 549 pass Legacy compilation, V2 compilation, identifier checks, parameter contracts, decompilation and structural round-trip. The complete six-dimension parameter report has 549 passed and zero failed contracts. Native runtime execution remains zero.

The attached [validation.json](validation.json) pins the exact changed files, original failure artifacts, corrected execution streams and generated catalog reports. Original failure logs and the recovered unformatted proposal remain in the private evidence archive. The corrected source retains the accepted Books receipt [47449730766](https://github.com/davidpovarsky/cherri/actions/runs/47449730766) without a duplicate run.

The 549-entry result must not be attributed to a later 634-entry catalog or another integrated source. Full root gates, 179-requirement acceptance, Apple Native evidence and release checks still require their own source-bound completion.
