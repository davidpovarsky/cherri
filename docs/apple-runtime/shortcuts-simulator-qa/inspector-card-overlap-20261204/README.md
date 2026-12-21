# Inspector: unresolved overlap between observed action cards

Implementation: `cb21a3c9126ba0406b7163839ddc7292bbf78ff8`. Parent: `13f33a3a0cf09aff7dc66e9de29cb86409374fc9`.

## Problem and behavior

The Inspector already checked overlapping AX canvas groups, but two explicit
Cell containers or hinted Other containers could occupy the same region and
still receive a complete visual match. Separate native UUIDs establish action
identity; they do not resolve conflicting same-page geometry.

The existing intersection predicate and one-point vertical tolerance now apply
to every retained same-page card pair. Two canvas groups keep the existing
`AX_GROUP_OVERLAP_PAGE_n` diagnostic; other pairs receive
`AX_CARD_OVERLAP_PAGE_n`. Both cards retain their observations, UUIDs, parameters
and action count. Their existing ambiguity path receives `GEOMETRY_OVERLAP`.
Conflicts from a later page are accumulated, so a subsequent clean capture
cannot erase them. An uninvolved card retains its independent match.

Touching edges, the existing one-point tolerance, horizontally disjoint cards,
separate pages, repeated equal actions and nested parameter rows keep their
existing behavior. No card is dropped or merged to make an expected count fit.

## Actual focused qualification

The same six new methods were applied to the unchanged parent and the candidate.
Each lane froze all 404 QA source inputs. Only the production file differed
between those two input maps. Both maps, the driver and the manifest stayed
byte-exact before and after execution.

| Original execution | Methods | Actual result |
| --- | ---: | --- |
| Parent with six new methods, 2026-12-04 19:07:14 UTC | 6 | 1 PASS, 5 failed methods; 8 assertion subcases; exit 1 |
| Candidate, 2026-12-04 19:07:18–19 UTC | 23 | 23 PASS; zero failures, errors or skips; exit 0 |

The candidate cohort is six new methods plus 17 unchanged selected methods:
ten tests over the retained legacy AX group fixture, three original Inspector
controls, and four capture-consistency controls. This is one focused execution,
not a new run of the previously accepted 38- or 181-method cohorts.

Before the fix, a separate seven-observation synthetic probe recorded three
overlapping-card cases as PASS and four valid controls as PASS. An earlier
probe preparation stopped while mutating a tuple; its source/error record was
retained, and only fixture construction was corrected before the complete
seven-observation intake. That preparation error is not a product test failure.

## Review and source binding

The independent source/driver review closed before qualification. A second
review read the original four streams and both complete input maps without
replaying the tests. The implementation owner's public readback then matched
all 8,853 path/mode/object identities, both changed source bodies, parent and
branch refs to the qualified bytes. These owner readback checks are distinct
from the independent reviews. Compact evidence identities are in
`verification.json`; raw execution and provider records remain private.

## Acceptance boundary

This repairs conservative analysis of observed geometry. It does not establish
that the synthetic overlapping case occurred on a real Apple device, or supply
new human-validated screenshots, Apple Shortcuts, OCR, signing, SwiftUI, Go or
TestFlight acceptance. The existing collector, native output, compiler and
fixture source are unchanged. Full Editor Inspector acceptance remains open.
