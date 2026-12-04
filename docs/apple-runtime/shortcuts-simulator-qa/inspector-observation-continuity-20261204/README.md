# Inspector continuity across observed AX identifier aliases

Implementation: `6f0bcbdcf8c392044b1518088785705e6d275115`, based on the frozen
`27e570ac08f987904f7f94fda293d31f29177e78` Inspector delivery.
Implementation tree: `0d06fa1752c1d81eaaae468351777713b945a1b0`.
Branch: `supplementary/inspector-observation-continuity-67096aab`.

## Behavior

The original AX collector records a digest of the whole observed identifier
and separate digests of UUIDs contained in that identifier. Previously, two
distinct native UUID occurrences observed on three pages became six cards if
their whole identifier digests changed between pages. The retained initial
synthetic reproduction reports that exact count mismatch.

The Inspector now preserves each capture's observed identifier digest and
recognizes aliases of one UUID occurrence only when the identity is unambiguous:
the current page contains that UUID once, exactly one prior card contains it,
both cards expose one UUID, their native kinds agree, there are no conflicting
kind hints, and every capture retains a nonempty observed identifier. A prior
identifier collision takes precedence over this fallback. Two aliases on the
same page cannot collapse two observed cards.

Every original observation, page, hierarchy and value remains present. Existing
complete-capture content checks and cross-page order checks still reject
contradictory observations. Equal Hebrew/emoji action values with different
UUIDs remain two separate actions. Missing identifiers, missing or multiple
UUIDs, reused identifiers and ambiguous occurrences remain unverified. The
join never consults expected action counts, order, parameter values or labels.

Only the Inspector and a new focused test module changed. The existing AX
collector, native plist, compiler, OCR, signing and other test sources did not
change. The schema remains 1.6; the per-capture identifier digest is additive.

## Executed qualification

The same 12 new unittest methods were executed once against each source:

| Source | Actual result | Input closure |
| --- | --- | --- |
| Unmodified canonical parent | 6 failed methods, 6 passed, no errors or skips | 3 input files unchanged |
| Candidate plus all prior component tests | 111 unique methods passed, no failures or skips | 209 input files unchanged |

The candidate run started at `2026-12-04T10:32:51.302377+00:00` and finished at
`2026-12-04T10:33:08.343122+00:00`. Its 111 identities are exactly the previous
99 plus the 12 new methods; the 98 previously tracked QA test files remain
byte-identical. The previous 99 are included in 111, not an additional cohort.

The four original stdout/stderr streams, exit codes, Python version, source
hashes and timestamps are retained under `baseline-red01` and
`candidate-green01`. The original qualification runner was reused with only
the parent, evidence paths and new test-module additions changed.

- Baseline receipt: `2dadd6d2931eb33c916364f0a66fc38416860630243740c580e14de9dfe142e0`.
- Candidate receipt: `5d2d41b2aceb536a72490ae214a37bf676fa1f1f82c37165f19f538abe24d238`.
- Independent source review: `65582639ad45d787faf2b905bced78cd20c33a555baba507855cd59c20572e23`.
- Independent execution readback: `320ed4c5a97af6455f32160cc8eba3a79540779899fc5f3c775945a37fdcbb75`.

The reviewer checked the original streams, exact test identities, all input
hashes and unchanged earlier tests without rerunning the qualification.
`publication-text-check.json` records checks by the existing text/privacy
helpers on this explicit artifact set; it is not full `stage()` acceptance.
Original log bytes, including unittest whitespace, are retained unchanged.

## Scope of the evidence

These are local Python tests using the existing synthetic AX specimen. They
prove the bounded Inspector behavior and its refusal controls, not an actual
Apple Shortcuts capture, signed execution, simulator acceptance or physical
device result. Structural/output fields and unproven parameter bindings retain
their earlier unverified states. The full Inspector task remains open.

This successor adds no prerequisite to the primary UI integration or its S
publication. All preceding Inspector branches and evidence remain frozen.
The metadata commit follows the implementation so provenance is non-circular.
