# Editor Inspector: preserve capture history and reject contradictory observations

Asana task: `1220655985907047`. Conversation: `conv-67096aab4fcf4c208a0587c6f0d9327e`.
Base: `06bc39dd245e7fafb4f641d6eb8035bec01b23cb`.

## Behavior

The Inspector previously merged repeated AX cards into their first observed order and a union of all visible text. This allowed a later capture to reverse the cards or change a displayed parameter while the comparison still returned `PASS`. A value seen only in an earlier partial capture could also satisfy a later complete card whose value had changed.

Schema `1.6` adds per-card `observations` and `observationConflicts`. Every observation retains its page, container, frame, visible text and actual AX control hierarchy. Node parent/child relationships, roles, visibility, finite geometry, readable labels/values and observed enabled state come only from the captured tree. Raw AX identifiers are not copied into this hierarchy. The native plist never supplies missing observed labels, values or controls.

Cross-page deduplication still requires the existing stable container and native identity checks. It preserves actual duplicate actions. Contradictory observed order adds `AX_CARD_ORDER_CHANGED_BETWEEN_PAGES`; different complete visible control trees add `AX_CARD_CONTENT_CHANGED_BETWEEN_PAGES`. Such cards and their parameter comparisons remain `AMBIGUOUS`, with every original observation retained. Transient AX node indices and scrolling coordinates do not by themselves create a content conflict.

Parameter verification now requires the value in every complete capture of its card. The union remains available as observation history, but cannot manufacture evidence for a complete card. Parameter evidence identifies the complete observations that supplied it. Partial observations may be completed by a consistent full view; missing or hidden values remain unverified.

## Executed verification

`execution.json` records the exact command, source hashes, timestamps and hash of the original `focused-tests.log`. The final run completed **58 tests, zero failures, zero skips**: 12 new capture-consistency tests and the 46 unchanged Inspector, AX grouping and OCR tests. The new CLI test actually writes a plist and AX inputs, executes the production CLI, reads the hierarchical JSON and checks exit code `2` for inconsistent captures. The original publication scanner accepts synthetic output and rejects a canary nested in the added observations; no publication rule changed.

`causal-comparison.json` records a separate four-case execution against the unchanged base implementation and this exact candidate. All three corruption cases incorrectly passed on the base and return `NEEDS_REVIEW` on the candidate. The unchanged Unicode/two-card control passes on both. These are synthetic causal checks, not Apple runtime observations.

An earlier 58-test development attempt had two failures in new test expectations: the tests expected `scan_public_privacy` to return a list rather than its existing `{passed, violations}` object. Those test expectations were corrected; the scanner and its gates were unchanged. Earlier test results are not relabelled as final-source runs.

Independent read-only review by `/root/shared_presentation` verified production SHA-256 `66c4c000f55918d9d6db70344e29d8b7957ff768cd0403e57a0be6a6de3619c5` and new test SHA-256 `3d6212619101f19dbd93758242c4342b802ca7196b0023abdf5c956c933ca7a4`. The reviewer additionally executed the partial-expected/full-changed case in both page orders; both remained `NEEDS_REVIEW/HIDDEN`. No blocking defect was found.

Reproduce from `tools/shortcuts-simulator-qa`:

```sh
python3 -m unittest -v test_editor_capture_consistency test_editor_inspector test_editor_ax_groups test_editor_ocr
```

## Acceptance boundary

This change reuses the existing Inspector, OCR supplement and publication scanner. It changes no compiler, language semantics, signer, simulator capture infrastructure, native test inventory or acceptance controller. The source tree is still the original independent AX input, and genuinely unavailable identity/typed values stay unknown. The additional observation history can increase output size; the unchanged publication size gate remains enforced.

New signed Apple execution, physical iPhone/iPad validation, full integration qualification and the Inspector parent task remain open under the existing native and release owners. No historical native success is attributed to this new implementation.
