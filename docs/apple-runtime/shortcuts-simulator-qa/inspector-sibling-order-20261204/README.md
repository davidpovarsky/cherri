# Inspector: explicit AX sibling-order validation

Implementation: `3bece736216c5273a92cb33c393d5dde6591fceb`.
Parent: `631b218cd2c2a0b93927a52155508ade981a4feb`.

## Problem and behavior

Malformed `siblingOrder` values could either produce a complete Inspector PASS
or raise a Python sorting error before a comparison was returned. A single
child often escaped comparison entirely, so even a list or dictionary could be
accepted as its order. The existing Swift collector declares this field as an
`Int`, assigns child indices through `enumerated()`, and assigns zero to a root.

The six-line change checks explicitly present sibling orders before either
hierarchy sort. An order must be an exact nonnegative integer. Booleans,
floating-point values, strings, nulls, lists, dictionaries and negative integers
cannot establish the page's hierarchy. Such a page receives
`AX_SIBLING_ORDER_INVALID_PAGE_n` and cannot supply observed cards. Independent
valid pages still retain their observations; the overall comparison remains
`NEEDS_REVIEW` because the invalid page is unresolved.

Historic callers that omit the field retain the original node-index fallback.
Zero and sparse nonnegative orders remain valid; no maximum, contiguity or new
duplicate-order requirement is inferred. Real repeated actions, expected
native actions, source indices, UUIDs and input values remain intact. The
existing collector, ordering rules for valid input and native output are
unchanged.

## Actual focused qualification

The same seven new test methods ran once on the unchanged parent and once with
the candidate. Each lane used six exact QA input files, including the unchanged
collector source, original Inspector/group test bodies and retained group
fixture. Only `editor_inspector.py` differed between the two lane input maps.
Both input maps, the reused driver and its manifest stayed byte-exact.

| Original execution on 2026-12-04 | Methods | Actual result |
| --- | ---: | --- |
| Parent with new methods, 21:44:41 UTC | 7 | 3 PASS and 4 distinct nonpass methods; exit 1 |
| Candidate, 21:44:53 UTC | 38 | 38 PASS; zero failures, errors or skips; exit 0 |

The baseline contains three method IDs with assertion failures and two with
errors. One method belongs to both sets, so their union is four, not five.
Its original streams retain 13 assertion-failure subcases and five sorting
TypeErrors. The failed baseline was not relabelled as a successful test run.

The candidate cohort contains the 21 existing Inspector methods, ten existing
AX group methods and seven new methods. It covers omitted and mixed optional
fields, zero/sparse orders, identical action occurrences, three-page continuity,
malformed card and child orders, negative orders on different node roles, and
retention of a valid later page. Existing methods and assertions were unchanged.
No broad Inspector, OCR, compiler or integrated acceptance suite was replayed.

A separate original-only intake recorded 19 synthetic observations: three valid
controls returned PASS, 12 malformed-order cases also returned PASS, and four
malformed-card cases raised TypeError. All 404 original QA source inputs and
all observation arguments remained unchanged. This discovery observation and
the seven regression methods cover overlapping behavior and are not additive
acceptance coverage.

## Review and source binding

An independent source/driver review closed before execution. A second review
read all four original streams and the two complete input maps without importing
the component or replaying tests. The source publication readback matched all
8,856 path/mode/object identities, both changed bodies and the canonical parent.
The exact canonical commit object was then imported into the isolated local
branch, which was clean. These owner readback checks are distinct from the
independent reviews. Compact identities are in `verification.json`; raw
execution and provider records remain private.

The source preparation initially stopped because Git inherited a sparse pattern
file when it created the new empty worktree. A separate continuation retained
that original pattern and changed only the new worktree's pattern before
materializing 13 selected tracked files. This was a preparation error, not an
Inspector test failure. It did not alter the closed parent or common Git config.

## Acceptance boundary

This is a qualified correction to the Inspector's interpretation of AX receipts.
It does not establish that malformed sibling orders occurred in a new Apple
capture or grant human-reviewed screenshot, Apple Shortcuts, OCR, signing,
SwiftUI, Go, physical-device or TestFlight acceptance. The complete Inspector
and final integrated acceptance obligations remain open.
