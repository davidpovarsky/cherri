# Inspector: validate AX node and parent identities

## Result and scope

The Inspector now rejects malformed `nodeIndex` and `parentIndex` values before using them as set or dictionary keys. The published implementation is [`8a8006e6fb83dfd11982c951df46f95fc1cd21ed`](https://github.com/davidpovarsky/cherri/commit/8a8006e6fb83dfd11982c951df46f95fc1cd21ed), a child of `e489be5f0fe1b787540d409ad469f4841b3a72b7` on `supplementary/inspector-node-identities-67096aab`.

Only two admission guards in `editor_inspector.py::extract_cards` and a new seven-method regression file change product behavior or test coverage. The native collector already emits `Int` node identities from `nodes.count` and optional `Int` parents. Its full 85,607-byte source is identical in the existing baseline and public integration commit `eea0dc214206204fd8efaa25e9a5641b4c4b0043` (SHA-256 `41b8e50d57ffee16bd7d60f5dc19d67f770ff5080f03c41cdd78fa289b25b274`).

A node identity must be an exact nonnegative integer. A parent identity may additionally be null or omitted, preserving the existing root behavior. Python booleans and floats must not alias an integer identity; negative values, strings, lists and dictionaries cannot establish an AX relationship. Invalid pages receive `AX_NODE_INDEX_INVALID_PAGE_<page>` or `AX_PARENT_INDEX_INVALID_PAGE_<page>` and cannot supply observations. Other valid pages remain available, while the issue prevents an overall PASS.

Existing missing-node, duplicate-node and orphan-parent diagnostics remain. Zero and sparse integer identities, repeated identical actions, distinct UUID bindings and scroll observations remain supported. No contiguous numbering, arbitrary maximum, or new source mapping is imposed. No collector, compiler, OCR engine, privacy, signing or Apple execution behavior changes.

## Original evidence and focused qualification

The original-only synthetic probe contained 20 observations: three valid controls passed; ten malformed identity receipts incorrectly produced overall PASS; four list/dictionary cases raised TypeError; three existing missing/duplicate/orphan controls remained NEEDS_REVIEW. These are synthetic AX receipt cases, not newly observed device failures.

One baseline and one candidate qualification ran on 2026-12-04 at 18:27 UTC:

| Lane | Executed methods | Actual result |
| --- | ---: | --- |
| Original implementation plus the new regression file | 7 | Exit 1; two controls passed, five distinct methods did not pass |
| Candidate: existing Inspector, existing AX groups and new regressions | 38 | Exit 0; 38 passed, zero failures, errors or skips |

The baseline contains four FAIL method identities and three ERROR identities, with two shared identities: their union is five. Its 15 assertion-failure subcases and seven TypeError subcases remain original failures. The 38 candidate methods comprise 21 unchanged Inspector methods, ten unchanged AX-group methods and seven new methods. Both lanes retained all 403 input files byte-for-byte; the manifest and reused direct-unittest driver also remained unchanged. Recorded receipts retain their historical base commit and working-tree overlay; they were not rewritten after publication.

The new cases cover invalid node and parent types, consistently remapped negative/string graphs, exclusion of invalid pages without losing other pages, zero/sparse identities with an omitted root parent, existing diagnostics, and invalid identities on non-action nodes. Existing action identity, grouping and overlap controls run in the affected candidate suite. The broad 181-method Inspector result and the closed 22-method OCR result were not replayed.

## Review and limits

Independent source/driver review and independent review of the original execution streams completed with no findings. Exact hashes and scope are in [verification.json](verification.json). Owner publication verification read back all 8,850 source-tree leaf identities, modes, both source bodies, parent and branch after publication.

This delivers a focused Inspector source correction and Python qualification. It does not grant device, simulator, OCR-engine, signed-shortcut, native UI, combined integration, release or TestFlight acceptance. The larger Inspector task remains open. Raw observations, process/provider records and full review evidence are retained privately; they are not published in this directory.
