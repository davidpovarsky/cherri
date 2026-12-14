# Inspector occurrence identity mapping — 2026-12-05

## Implemented behavior

Source commit: `f3bfdcd44c444db7d4b62a81dc6790a462e97b73`.
Exact parent: `ccb1fda8664e45e90c14f8f1da83be9db9d30165`
(the expected-native-hierarchy delivery in Cherri PR27).

Inspector previously compared native action N with AX container N. A missing or
extra observed container shifted every later comparison, even when the later
cards independently exposed the correct occurrence UUIDs. The new mapping binds
occurrences first, then applies the existing visibility, value and capture gates
to the independently bound observation.

A unique native UUID digest on both sides takes precedence. An exact native
action identifier can bind only when the action kind is unique on both sides
and the observed card exposes no contradictory UUID or action-kind claims.
Repeated, conflicting or missing identities remain unbound or ambiguous.
Identity is never inferred from labels, parameter text, geometry, sequence
position, expected counts or the compiled control-flow tree.

Every native action and observed card is retained. JSON includes both directions
of the mapping, the binding basis, evidence references, unbound indices and
relative-order conflicts. A uniquely identified reordered action remains a
mismatch. Missing and extra cards preserve the count mismatch without creating
false order mismatches for the remaining sequence. Positional observations may
remain explicitly labelled `UNBOUND_DIAGNOSTIC`; they cannot gain MATCH or reuse
a card already bound to another action.

The Markdown report exposes the native index, AX index and association status.
The CLI still exits 2 for an incomplete comparison and 0 only when all existing
acceptance gates and the complete one-to-one mapping succeed.

## Actual bounded verification

| Execution | Actual result | Meaning |
|---|---|---|
| Original parent with three new controls | 2 failed methods, 1 error; exit 1 | Missing/extra-card controls reproduce shifted comparisons. The third control reports the previously absent mapping field; it is not reported as a measured false PASS. |
| First candidate, affected 65-method set | 63 PASS, 2 FAIL; exit 1 | Original failures retained. One revealed an AX-unexposed classification regression; the other required representing both identities affected by a multi-UUID card. |
| Corrected candidate, same 65-method set | 65 PASS, 0 errors/skips; exit 0 | 18 new identity controls, 21 original Inspector controls, 10 historical AX-group controls, 16 parameter-evidence controls. |
| Final CLI report change | 2 additional subprocess methods PASS; exit 0 | Actual file generation and exit-code controls for a missing-card case and a complete independently bound case. |

The classification regression was fixed in production code; its historical AX
test was unchanged. The original multi-UUID test was strengthened from one to
two ambiguous affected occurrences and now asserts the second occurrence
explicitly. No failing execution was replaced or relabelled.

The 65-method run preceded only the Markdown/CLI presentation change and the
addition of its two subprocess controls. This is two separately recorded
passing executions, not a claim that a final 67-method suite was run. The
mapping helper is byte-identical across those two passing executions.

New controls cover missing/extra observations, reordered actions, uniqueness on
both sides, duplicated or contradictory identities, no text/geometry matching,
partial visibility, stale capture provenance, no reuse of bound observations,
same-count substitutions, Unicode values and the historical real AX fixture
without invented native identities.

Commands, source hashes and receipt hashes are recorded in
[verification.json](verification.json). Original stdout/stderr and receipts,
including failures, remain in private custody. Historical source snapshots
assembled at handoff were accepted only when their SHA-256 exactly matched the
original execution receipt; they are not represented as a pre-run freeze.

## Integration and packaging

The existing runtime entry point,
`scripts/ios27_shortcuts_simulator_qa.sh`, invokes
`tools/shortcuts-simulator-qa/editor_inspector.py` from the repository.
Both actual subprocess CLI controls loaded the new sibling module successfully.
Any source-only transfer or explicit fingerprint manifest must include:

- `tools/shortcuts-simulator-qa/editor_inspector.py`
- `tools/shortcuts-simulator-qa/editor_identity_mapping.py`
- `tools/shortcuts-simulator-qa/editor_native_structure.py`

The parent agent's independent source review checked uniqueness across
conflicting claims, one-to-one assignment, inversion flags, ambiguity and
diagnostic associations. It identified a current primary-branch
`.github/workflows/build-test.yml` input fingerprint list containing the
Inspector entry point but omitting both helper modules. That workflow remains
with its existing owner. Adding these dependencies is a required integration
follow-up, not a change made or verified by this branch.

This successor preserves additive JSON compatibility with schema 1.6.
It does not modify the compiler, AX collector, OCR implementation, native app,
primary workflow or existing source-transfer manifests.

## Acceptance boundary and evidence custody

`expectedNativeStructure` remains explicitly
`COMPILED_PLIST / NOT_OBSERVED`. The identity mapping has scope
`IDENTITY_ONLY_NOT_VALUE_OR_CAPTURE_ACCEPTANCE`; it does not establish
observed UI nesting, hidden values or an Apple execution result.

There was no new Apple/device/live AX run, signing, TestFlight upload, broad
legacy-suite replay or project acceptance in this lane. The full Inspector task
remains open for independent live observations, parameter bindings, scrolling
and the original product gates.

The existing encrypted archive status attempt returned exit 2 after its
40-second remote-list timeout. Original local evidence was retained. This
document does not claim a verified remote archive or restore.
