# Native structural duplication from original source

Implementation: [25afe2ab27b280fe10fd2fdd577baceaf9a240aa](https://github.com/davidpovarsky/cherri/commit/25afe2ab27b280fe10fd2fdd577baceaf9a240aa).
Base: 16068fa0fb406f565214f87819b51fddab380b86.
Branch: next/native-structure-4343abda.
Conversation: conv-4343abda95674a4aa2f067e7634dc8af.
ROOT agent: agent-4d23f274d98447498018dd5e4b04da69.
Compiler producer / independent reviewer: agent-6844e00fc75b47da96c72b778bd890cb.

## Product behavior

The existing Duplicate command now supports eligible whole authored statements
with output UUIDs and complete mapped If/Else, Menu, Repeat and for regions.
It copies exact UTF-8 source slices, preserving comments, indentation, Hebrew,
CRLF and the original final-newline policy. No source is generated from plist.

The expected graph copies the entire atomic group, including branches, nested
groups, generated Nothing rows and exclusively owned header producers. Only
copied owner UUIDs, group identities and genuine typed ActionOutput references
are remapped. Outside targets, opaque dictionaries, metadata, parameter absence
and exact scalar types remain unchanged. The existing compiler recompiles the
source and the entire graph must match before the existing transaction can
publish an edit. The canonical equality implementation is unchanged.

V2's original lowerer assigns numeric header producers Number, Number1, etc.
The planner follows that exact ordering only when every Number owner in this
sequence is a proved group-header prelude and all original ordinals are present.
Copied and later proved owners receive the expected names, together with their
exact typed references. Unknown, authored or incomplete intervals retain
strict name equality and may refuse the edit. Arbitrary CustomOutputName and
OutputName values are not normalized away.

The lexical scanner recognizes original V2 for syntax. Existing safeguards
still reject assignments, partial statements, ambiguous/unmapped regions,
branch/end markers, generated Nothing targets and legacy graph-only UUID copies.

## Actual validation

Darwin Foundation/CryptoKit and genuine XCTest compiled the production planner
on Mac2 with Xcode 27.0. The harness extracts original model declarations
unchanged and removes only their unused CherriCore import. It supplies no fake
compiler or fake XCTest.

| Execution | Actual result |
| --- | --- |
| Original planner, eight new component methods | 3 PASS / 5 FAIL; nine assertion/error failures |
| First implementation, same eight methods | 8 PASS |
| Two generated-name controls against first implementation | 1 PASS / 1 FAIL |
| Final implementation, all ten methods | 10 PASS; zero failures/skips |

Those are synthetic source/graph controls. Separately, the unchanged
Books-corrected compiler ea1242e099cdc0b52bca5d131579806436a27fc7 produced actual
mobile responses for six original sources and their exact Swift-planned copies.
The app model consumed each original same-build source map and plist; the
original compiler compiled each new source, then the real Swift planner
verified the complete resulting graph.

| Distinct original-compiler fixture | Original actions | Rebuilt actions | Final graph proof |
| --- | ---: | ---: | --- |
| Hebrew/UTF-8, CRLF, no final newline | 3 | 4 | PASS |
| If and generated Boolean Number | 7 | 11 | PASS |
| If/Else with nested Repeat | 11 | 19 | PASS |
| Menu with two branches | 9 | 15 | PASS |
| for with internal and outside references | 12 | 20 | PASS |
| If followed by another numeric header | 12 | 16 | PASS |

The first five graph checks returned 3 PASS / 2 FAIL because copied anonymous
Number names changed. The repaired planner accepted the same five compiled
outputs, without compiler replay. A sixth distinct fixture qualified the later
counter shift. Each original and candidate source compiled once.

Initial setup failures remain retained separately: the Xcode-specific
mac-storage invocation, incorrect XCTest framework/overlay paths, and an
interrupted initial test compilation. They were not reported as test passes.
No existing test assertion or acceptance budget was relaxed.

## Evidence and boundaries

[evidence-manifest.json](evidence-manifest.json) binds all included original
files by path, bytes and SHA256.
[originals.tar.gz](originals.tar.gz) includes exact source snapshots, commands,
stdout/stderr, failure and success receipts, compiler fixtures, and independent
source reviews. Caches, executables and framework binaries are excluded.

This is real original-compiler and Darwin component evidence. It does not
establish a full iOS app build, live toolbar/menu interaction, Undo/Redo UI
execution, Apple Shortcuts execution, physical-device acceptance, signing,
TestFlight, the full native suite, 56 gates or 179 acceptance requirements.
Those parent acceptance tasks remain open.

Component task: [1221195648544006](https://app.asana.com/0/1219603572114432/1221195648544006).

The archive also retains the unchanged producer source, its build receipt,
four exact request files and four execution receipts: 12 compile calls in
four original producer executions (5 + 5 + 1 + 1). No compiler replays.
