# Inspector expected native control hierarchy

The Inspector now includes `expectedNativeStructure` in its comparison JSON.
It records the control regions expected from the original compiled action
sequence, allowing consumers to inspect nested If, Otherwise, Menu and Repeat
regions without dropping their boundary cards or repeated action occurrences.

This is compiled-data structure: `basis` is `COMPILED_PLIST` and `uiEvidence` is
`NOT_OBSERVED`. It does not prove that Apple Shortcuts displayed those regions,
reconstruct Cherri source, or provide a source-editing map.

## Representation and validation

Each original action index appears once in a shallow node array. Roots, parents,
children, group starts and end markers refer to those source indices. Branch
markers and End If, End Menu and End Repeat remain explicit nodes. Nothing and
identical neighboring actions remain present in their original order.

The supported action families are conditional, choose-from-menu, repeat-count
and repeat-each. The existing native integer markers 0/1/2 determine start,
branch and end. Modes must be exact integers, and nonempty group identifiers
are compared exactly. Boolean or floating-point lookalikes are rejected.
The stack requires the same control family and group at each boundary. It
rejects crossed or reused groups, unmatched boundaries, unclosed regions,
repeat branches and a second Otherwise. Menu may contain multiple branches.
Structural-looking parameters on unrelated actions remain opaque.

A malformed supported control sequence produces an unresolved flat list of all
action indices plus explicit issues. It does not publish a partially guessed
hierarchy. Those issues participate in the existing aggregate NEEDS_REVIEW
handling; per-card facts, matching rows, captured AX nodes and original input
data retain their existing logic. The existing global ambiguity summary can
change when new issues are present.

The outer Inspector schema stays at 1.6; this additive nested representation
has its own schemaVersion 1.0. No compiler, Pure source, action semantics,
outputMode, Nothing behavior, native collector, OCR, signing or UI code changed.

## Actual focused qualification

The exact parent with the same twelve new test bodies was run once: fifteen
methods started, three existing controls passed, and twelve new methods failed
because the feature was absent. The original exit code is 1. Its thirty-five
failure events, including subtests, and repeated terminal caption remain in the original stream;
they are not presented as thirty-five different methods or as successful tests.

The candidate was run once: **41 methods passed**, with no failure, error, skip
or timeout, and exit code 0. This combines 21 unchanged Inspector methods,
8 unchanged structural-evidence methods and 12 new feature methods. Both lanes
retained all nine frozen inputs, runner and manifest bytes unchanged.

The new checks cover nested If/Otherwise and both Repeat forms, multi-branch
menus, empty regions, exact group identity, malformed modes and boundaries,
unrelated opaque keys, repeated actions, omitted Nothing parameters, and
separation from independent AX evidence. A 1,100-level synthetic nested case
keeps 2,201 actions and all end markers while JSON serialization remains shallow.

An existing original compiler fixture is reused unchanged: 379 actions,
47 groups, 16 branch markers and maximum control depth 4. No compiler invocation
was performed to obtain it. An independent reviewer checked all interval and
parent expectations against those original bytes. The tests assert returned
trees in memory; no separate captured-tree artifact is claimed.

Source/driver and original-output reviews closed independently without importing
or replaying product tests. All four original stdout/stderr streams, both
execution receipts and their input maps are retained privately. Only source,
synthetic tests and these authored summaries are published.

## Source and remaining work

Source commit: 8b0ba5b5cb3de596f978fb83fe629fe76d0fc51f.
Parent: 7e564538b570b33157d06df791567ec9ba105146 (closed sibling-order component).
Canonical source readback matched all 8,860 leaf identities and all three changed
source bodies. The final documentation commit adds only this README,
verification.json and an appended project-board entry.

The focused proof does not grant observed Apple UI nesting, native XCTest,
physical-device, full Inspector, OCR, compiler, whole-project or release
acceptance. Integration and actual device observations remain with their owners.

Asana: https://app.asana.com/0/1219603572114432/1220655985907047
