# Native Preview navigation consumer

The native app consumes previewNavigationMap version 1 from the compiler. An
explicit V2 document build requests this sidecar together with source-map version
3. Other compilation modes keep their existing request shape.

## User behavior

A newly presented Preview can start at the compiler-proven first authored action
after a generated function dispatcher. Every generated action remains in the
scroll view and remains reachable. An absent anchor leaves the initial position
at the beginning, including ordinary top-level calls and ambiguous function
prefixes.

The reveal is consumed once per document view lifetime. It waits for a current,
visible, measured snapshot rather than consuming a pending older compilation.
An existing selection, active drag, or user scroll before the current snapshot
preserves the user's position. Reopening Preview or receiving another compile
does not reset it. The enclosing view already uses the document ID as its SwiftUI
identity.

On iOS 18 and later, the public ScrollPhase callback observes user interaction
without adding a competing gesture recognizer. iOS 17 retains the previous
initial-position behavior because this callback is unavailable. This adapter
does not replace a scroll delegate or change any global gesture setting.

## Data validation and authority

CherriPreviewNavigationMap implements the producer's length-prefixed UTF-8
integrity codec. It retains the original document ID spelling for hashing while
the existing UUID identity check remains case-insensitive. Validation binds the
request name, mode, profile, source hash, complete plist hash, document revisions,
action count, index, identifier, function declaration and scalar-aligned UTF-8
call bounds. The generated prefix boundary must equal the actual action index.

A malformed or stale optional hint disables navigation without discarding an
otherwise valid compilation. The hint never enters an edit API and never
creates scalar or structural authority. In particular, a no-argument first
function action can be a navigation target without becoming source-editable.

## Focused native acceptance — 2026-12-14 UTC

The accepted source is the consumer overlay on PR120 base
ebf7c6911de492ce96bae272c33a1a6fd3f85c02. The original Core build script produced
all three slices using Xcode 27.2 and Go 1.27.0. It ran with GOMAXPROCS=1,
GOFLAGS=-p=1 and GOMEMLIMIT=2GiB. All 11,228 input source records matched before
and after the build and both native runs.

- CherriPreviewNavigationTests: 12 passed, zero failures and skips.
- Original testFunctionBodyParameterCardPreservesDeclarationCallAndUndo:
  one passed, zero failures and skips. Its source SHA-256 remains
  c51c5fb28f1a88a3d86cda568da0434b2c28788cbe6a9063654651ce42deecd1.
  The original 10-second parameter-discovery bound and all assertions remain.
  The test found the actual action 21, edited 11 to 23, and verified declaration,
  call, Undo and Redo.
- The unit checks include all three producer integrity vectors, all three actual
  compiler vectors, no-argument origin, ordinary top-level position, stale and
  altered payload rejection, UTF-8 boundaries, delayed readiness, prior scrolling
  and a live call through the compiled native bridge.

The sibling native-consumer-acceptance.json records the frozen input digests,
actual run times, binary digest and complete evidence archive digest. The
archived files include the original failed preparation log, original build/test
logs, both xcresults, the Core binaries and all source manifests.

This is scoped development acceptance. The two broader Live Preview ON recovery
scenarios still fail later at code focus and a UIKit menu automation binding;
they are preserved separately. The other native, physical-device and release
gates are not closed by these results.
