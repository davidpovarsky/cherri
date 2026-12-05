# Versioned nested source-map implementation evidence

Owner: `/root/compiler_acceptance`, actual agent `agent-6844e00fc75b47da96c72b778bd890cb`.
Conversation: `conv-4343abda95674a4aa2f067e7634dc8af`.
Asana: [1221195850765116](https://app.asana.com/0/1219603572114432/1221195850765116).
Parent source: `ea1242e099cdc0b52bca5d131579806436a27fc7`.
Branch: `next/compiler-nested-origins-4343abda`.

This directory intentionally versions public synthetic test evidence and source snapshots. It contains no private shortcut corpus, credentials, signing material, caches, or build binaries.

## Executed results

| Run | Exact scope | Result |
| --- | --- | --- |
| Baseline 01 | Original product source plus the new integration test file; root package, `^TestNextNestedPreview` | Exit 1; 9 named passes, 20 named failures; 11.048 seconds |
| Candidate 01 | New integration tests plus unchanged RP41, BRG28 native-document, and RP52 entrypoint source-boundary controls | Exit 1; 160 named passes, 2 named failures, 0 skips; 12.173 seconds |
| Candidate 02 | Final root-package integration tests plus lowerer original-membership controls, `^TestNextNestedPreview` | Exit 0; 34 named passes, 0 failures, 0 skips; 9.149 seconds |

Counts are Go named test and subtest identities, including parent containers. They are not a count of independent Apple executions or specification requirements, and the overlapping runs must not be summed.

All runs used Go 1.24.13 on the verified Mac 1 host. The receipts retain the actual commands and wall durations. The raw Go streams retain their original host timezone offsets.

## Causal progression

The baseline rejected the new document-request field and lacked nested eligibility. Its failures are retained in `baseline-01`; the new integration test source has the same SHA256 across all three runs:
`03ced610e53981129ca708605e676eadb451d3d187ceddbfb028deccac45be34`.

Candidate 01 passed every one of the 133 named pre-existing compatibility controls and 27 new identities. The `copy` exclusion and its parent failed because capture occurred after analysis had expanded copy/paste into the original AST. This was an implementation defect, not a reason to relax the exclusion.

The correction captures opaque original pointer/span membership before module resolution and analysis, then gives the lowerer a private copy. Candidate 02 retained all original integration assertions and added membership controls for cloned pointers, post-capture insertions, changed spans/documents, and cross-consumer mutation.

Candidate 02's eleven production/test files were snapshotted before execution and checked again before independent review. Its receipt binds their sizes and SHA256 hashes. Candidate 01 preserves the two source bodies that changed for the correction; its other production/test files match the corresponding final files.

The 133 unchanged compatibility identities passed on Candidate 01. They were not rerun on the final exact source tree after the version 2 capture-only correction. The final result is the separate 34-name focused run.

## What the final checks prove

The tests compile actual V2 If/Else, Else-If, Menu, Repeat, For-Each, and control-expression binding sources through the original mobile compiler. They assert exact emitted indices and source ranges, apply an exact argument edit, recompile it, and check the changed native Wait value while retaining action count and identifiers. Unicode, CRLF, and an unterminated final line are included.

Other checks preserve version 1 defaults; prove identical native plist bytes for version 1 and 2 under deterministic UUID options; reject stale source/document revision, forged function-body origins, and generated condition headers; keep imports, functions, copy expansions, raw actions, and argument-nested calls unmapped; and validate version and dialect inputs.

## Remaining qualification

No full CI, performance benchmark, 56-gate closure, 179-item acceptance closure, signed artifact, Apple Shortcuts interaction, simulator UI, physical-device result, or release promotion was executed by this lane. Swift adoption belongs to the parent native-editor lane. Existing primary owners retain their integration, full-suite, catalog/report regeneration, performance, and release responsibilities.

The independent read-only review by agent `agent-b677d952fe974b5cb14c8fc5bee2dfc7` accepted the exact eleven-file candidate with no blockers. It also inspected the unchanged version 1 argument validator and lowerer origin helper. It did not rerun tests or independently audit the complete output stream. The original review receipt and its exact reviewed source manifest are retained in `peer-review.json` and `reviewed-source-manifest.json`.
