# Inspector capture completion and page inventory

The Inspector now rejects a declared complete capture when its existing collector evidence does not prove AX persistence and a complete page inventory. Implementation: `88e0f07fe67d462e03345081dce00d6436d6f7ea`, based on `13b2afed88dc5651622758fc3cfdb89e827d4c5f`.

## Behavior

The unchanged Swift collector declares schema `1.5`, writes `axTreePersisted`, `captureStatus`, `totalPagesCaptured` and `maxEditorPages`, and gives every flattened AX node a `sourceScreenIndex`. A complete capture must report `axTreePersisted: true` and `EDITOR_CAPTURE_COMPLETE`. Counts must be positive integers, excluding booleans, and the declared total must fit the recorded page limit. The unique observed page indices must cover exactly pages 1 through the declared total. Many nodes from the same page are expected and are not treated as duplicate pages.

Historic unversioned callers that omit all four completion fields retain their existing contract. Explicit incomplete fields cannot bypass verification by omitting the schema version. Unsupported declared schemas and invalid page indices are rejected conservatively. Invalid page types no longer reach the mixed-type sorting path. The Inspector output schema remains `1.6`; existing action identities, parameter evidence and empty-workflow acceptance rules are unchanged. No source data or missing page identities are manufactured.

## Actual qualification

The same 16 new test methods ran once against the original implementation and once as part of the candidate suite. The original baseline executed 16 methods: four positive controls passed and 12 distinct methods had failures or errors, comprising 62 assertion failures and four TypeError subcases. These subcase counts are not additional test methods.

The original baseline recipe counted 19 parent caption lines because unittest repeated three parent captions after failing subtests. Its original receipt still has exit code 1 and `qualificationChecksPassed: false`. A separate readback, independently reviewed against the unchanged raw log and its `Ran 16` summary, reconciles those repeated captions. The baseline was not rerun or relabeled as a passing execution.

The candidate completed on 2026-12-04 at 12:56:51 UTC with **127 unique passing methods, zero failures, zero errors and zero skips**. This comprises all 111 existing methods plus the 16 new methods. All eight existing test files remain byte-identical. The 211 recorded inputs, recipe and manifest matched before and after execution. The source/driver, baseline caption readback and actual execution received separate independent reviews. Exact identities and hashes are listed in `summary.json`.

Coverage includes complete one-page and multi-page captures, repeated real actions, failed or missing persistence, partial and blocked capture statuses, missing fields, invalid counts and page indices, missing middle pages, unversioned compatibility, unsupported schemas, the existing incomplete legacy AX subtree fixture, preserved empty-workflow behavior, and the actual CLI failure path.

## Evidence and limits

This is a local Python component qualification. It does not grant a new Apple Shortcuts capture, signing, OCR, simulator, release or end-to-end Inspector acceptance. The existing partial legacy fixture remains partial. The collector, compiler, existing test bodies and native acceptance infrastructure were not modified.

The implementation owner verified all 8,832 leaf entries of the remote tree, both exact tested source bodies, the parent and the branch reference. The complete original proof is retained in a private, durably saved archive: 244 members, including 243 source/evidence files and their inventory. The owner verified every member's bytes and hash. The private custody and Git publication checks are owner verification, distinct from the independent execution review. Public changes contain only the implementation, its synthetic tests and these bounded summaries; raw AX data, logs, full receipts and peer reports are not added to the branch.
