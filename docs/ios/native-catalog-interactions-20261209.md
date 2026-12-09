# Native selection and catalog interaction follow-up

## Isolation and acceptance boundary

This wave lives on `fix/cherri-native-interactions-870a6508` in the separate
`visual-next` worktree. It is not part of the immediate release candidate until
explicitly integrated and qualified. No Go or C sources, compiler semantics,
Core manifest, build number, signing settings, full catalog, or upstream
SwiftShortcuts source were changed.

The prior selection commit is `dca6d6f6c347ae6f3fa8b1a48d05f3a61a697b9b`.
Its callee signature repair is `6a0c2ea7905fe3a4d9b4e82218c6cdc20c457fce`.
The root's prepared/publish argument-order fix was cherry-picked as
`dd4040bf6ab34c270b6c4765f9599a6c72f876f5`; the release branch already has the
original `5d3a759e32e4b389fe8307c61e9c175046a30ea4` and must not apply it twice.

## Source-backed catalog insertion

The native editor presents the existing full `ActionPaletteView` with its
shared `CherriActionInfo.insertionSnippet` values. Its catalog drag payload
contains only the action identity and the originating compilation identity;
it never contains arbitrary source. A custom JSON-conforming UTI is declared
alongside the existing structural UTI. Providers have own-process visibility.
A drop requires an active local drag, exact payload equality, the originating
session ID, the same compilation, the current document request, and one exact
entry in the current catalog.

Insertion uses authenticated UTF-8 source boundaries from the existing
structural planner. It preserves old source bytes and snippet contents, adds
only the required separator newline and first-line indentation, and retains
the document's trailing-newline policy. A mapped authored Nothing remains in
its original identity position; only an unmapped empty V2 fallthrough boundary
stays after appended code. Neither plist serialization nor a substitute
catalog generates source.

The Workspace's existing structural publication path now accepts a late
identity resolver. Both old structural edits and catalog insertion publish
source synchronously through the shared UITextView/Undo session. The original
compiler runs asynchronously under the existing request/generation checks.
A rebuilt catalog result is adopted only when removing its exact inserted
native interval recovers every old action, group, output reference, parameter,
and identity in the original order. Only already-proven generated Number
ordinals may be rebased. Catalog syntax may legitimately change workflow
metadata; retained-action proof does not erase that authored metadata change.
A failed compilation keeps the source draft and diagnostic. The changed-graph
diagnostic now accurately says the preview was not updated instead of falsely
claiming no source edit occurred.

## Native interaction details

The existing whole-header structural drag remains in use. Selection controls
are separate accessibility children, so they are not merged into a single
header drag element. Selection controls and catalog entry occupy separate
rows to reduce compact-width crowding. Long-pressing an actual catalog row
starts a copy drag. Normal native-sheet browsing uses medium and large detents.
Only a validated current catalog-row lift admits and selects a 160-point compact
detent and dismisses catalog search. Stale rows return an empty provider without
altering search or geometry; cancelling restores normal medium browsing. The
sheet allows background interaction through its medium detent.
The same transient drag owner, drop targets and edge-scroll task handle both
structural and catalog payloads. The visible end-of-document target is a real
scroll anchor, including during stationary-edge drags.

An asynchronous drop completion now closes only its exact session ID. A late
callback from an old gesture cannot clear a newer gesture, including when its
encoded payload happens to be identical. Provider-release cleanup continues
to preserve an accepted pending drop.

## Authored regression cases

There are nine new original-Core catalog insertion cases: Unicode with both
EOF policies, authored Nothing identity, CRLF/comment preservation, insertion
inside an existing branch, empty-branch insertion, multiline snippet bytes,
proved generated-name rebasing, rejection of a changed retained graph, and
rejection of unmapped or unauthenticated source boundaries.

Six focused drag/session cases cover the declared UTI, exact local payload
and compilation authorization, two superseded-completion races, pending-drop
provider cleanup, and bounded action/footer edge-scroll anchors.

Five new full-app UI cases exercise actual gestures and exact complete source:
selected-header movement plus shared Undo/Redo; Hebrew selection deletion;
a catalog-row long-press drop with Both already visible; sustained edge
autoscroll through eighteen actions; and Hebrew wrapping with visible source
observation before any sheet-dismiss or compilation wait. The existing frozen QA file is unchanged. Its real browser/navigation
helpers were copied privately into this new class to preserve isolation rather
than altering visibility or setup in the active candidate. Screenshots, AX
state and source observations are retained by the new tests. No app-state or
compiler-result injection is used.

## Results and remaining gates

Static source checks passed: no diff whitespace errors, no Go/C/header changes,
and exactly one declared catalog UTI with public.json conformance. The English
and Hebrew interaction tables have matching keys and format placeholders.
These are not Swift typechecking or interaction results.

Selection parse01 was syntax-only and its exact receipt is retained under
`agent-evidence/cherri-native-recovery-870a6508/native-interactions-next/parse01`.
It did not detect the subsequently repaired callee-argument defect and does
not qualify later source. Catalog parse02 is separately bounded and must be
credited only if its exact receipt reports completion.

The new Core bridge tests, session tests and UI cases have NOT been executed.
An actual Build for Testing, XCTest, iPhone/iPad light/dark execution, screenshot
inspection and video where possible remain required. The compact drag sheet,
search-keyboard collapse, actual visible drop canvas and edge geometry must be
observed on both device classes. The catalog test now establishes Both before
opening the sheet and observes exact visible source immediately after the real
drop, before a compilation wait or pane/focus change. It records actual endpoint
geometry; synchronized runtime video is still needed to inspect the sheet
during the blocking XCTest drag gesture. IME source review found the existing
code-editor markedTextRange guard and equal-byte scalar no-replacement guard;
real composing-keyboard behavior remains unproven. Native wrapping now uses
guarded immediate source publication; legacy apply adapters preserve their
existing contracts. No runtime, performance or release PASS is claimed.
