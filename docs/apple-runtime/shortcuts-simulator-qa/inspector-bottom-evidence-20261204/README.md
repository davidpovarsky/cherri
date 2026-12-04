# Inspector bottom evidence consistency — 4 December 2026

Implementation: `89e5e22da3c2a72876e8b92d84c2968a7ab1f125` on `supplementary/inspector-bottom-evidence-67096aab`, based on `82d8a40136f1e55ed899c89e18a25650a71b564d`.

## Problem and behavior

The current capture contract could pass a truthy bottom marker that contradicted the unchanged collector: a foreground-unavailable marker, an unknown marker, a different final page, or signals that do not satisfy its stall rule. A bounded synthetic intake reproduced one valid control and nine contradictory false PASS results. Its earlier import-path failure executed no Inspector code and remains retained separately.

The change adds fifteen lines to `capture_coverage_issues`. For current or explicitly declared completion metadata, a single-page terminal must be `SINGLE_PAGE_NO_SCROLL_CONTAINER` with exactly one recorded page. A multi-page terminal must identify the recorded final page after page one. It must contain unique signals from the three actual collector spellings, with either two distinct signals or `IDENTICAL_VISIBLE_LABEL_FRAME_DIGEST` by itself. These are the collector's existing rules; the collector source and capture schema are unchanged.

Invalid or contradictory declarations produce `EDITOR_BOTTOM_UNVERIFIED` and `NEEDS_REVIEW`. Existing cards, repeated actions, values and raw observations remain available. The historical unversioned caller path with none of the explicit completion fields remains unchanged, as does Inspector output schema 1.6. The existing partial legacy AX fixture still remains partial.

This checks the consistency of reported metadata. It does not independently recompute the original AX digest, observe a scroll gesture, or prove that UIKit reached the end of the editor.

## Actual bounded qualification

The same fourteen new methods ran against the previous implementation and the candidate. The original 127 methods across nine whole test files remained byte-identical. Both lanes retained their complete 212-input before/after maps and original stdout/stderr.

| Lane | Unique methods | Pass | Fail | Error / skip | Original exit |
| --- | ---: | ---: | ---: | ---: | ---: |
| Previous implementation, new regression methods | 14 | 5 | 9 | 0 / 0 | 1 |
| Candidate, all existing and new methods | 141 | 141 | 0 | 0 / 0 | 0 |

The baseline ran at 13:23:27 UTC and the candidate finished at 13:23:51 UTC. The baseline's original nonzero result remains intact. The candidate ran once; neither independent reviewer replayed it.

Source/driver review `34c0809e…` and execution review `b257d8ee…` found no blocker. The execution peer read 441 files, the four original formal streams, both complete input maps, and the original 127 method bodies/identities. Full hashes and the fourteen exact new test identities are in `summary.json`.

## Publication and custody

Only implementation, synthetic regression tests and these bounded summaries are published. The owner read back both source bodies, the canonical ref/parent/tree and all 8,835 Git tree leaves. These Git checks are separate from the execution peer.

The original intake failure, formal baseline failure, candidate result, raw streams, source snapshots, actual unchanged collector and partial fixture, coordination records and both complete private review artifacts are retained in a 242-member private archive. Every member was checked byte-for-byte before a confirmed durable save. The archive's SHA256 is `43cbcd468fdce69a766032923a4704e818ce449d5a546e95f7e7010087e00bff`. Custody and Git publication verification are owner checks; the execution peer did not independently download the archive or replay publication.

There was no new Apple capture, simulator run, signing, OCR, compiler change, app acceptance, TestFlight release or full Inspector acceptance. No empty-workflow acceptance or new source/group/UUID mapping is granted by this component result.
