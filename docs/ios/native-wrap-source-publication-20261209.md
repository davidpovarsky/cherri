# Immediate wrapper source publication

## Scope

The native If, Repeat, Repeat Each and Menu sheets now publish exact authored
source through the same document/UITextView/Undo path used for structural moves
and catalog insertion. The sheet can dismiss as soon as the source transaction
succeeds. The original compiler remains the only authority for the derived
native graph. No compiler, Nothing, language-default, catalog or Core change is
part of this follow-up.

## Source guards and deferred proof

The existing wrapping planner now exposes its source preparation step. That
step requires the original same-build source map, an authored editable origin,
a contiguous sibling selection with group-descendant absorption, a valid source
region, closed references and dominating inputs. It also preserves the original
generated-Number-name guard before adding a conditional. Exact original bytes,
indentation, CRLF and trailing-newline policy pass through the same delimiter
insertion code used by the legacy full plan.

Each wrapper obtains delimiters and validates arguments from its original
implementation. It does not implement another syntax generator or accept a
native plist as source. Asynchronously, the existing template request and plan
validate the actual original-compiler template, group boundaries, retained
actions/references, Number rebasing and complete canonical graph. The prepared
source must equal that original plan's source byte for byte.

A preparation retains at most one full plan and one in-flight template task for
one existing Undo entry. Concurrent or Redo waiters share that exact proof.
Before history revisions require no template. New wrapper identities are
allocated once by the existing entry-bound identity revision and remain stable
on Redo. No global source/proof cache is created.

Workspace checks the complete current request and both transaction generations
after awaiting template preparation, and again after awaiting the actual source
compile. The ordinary Build/history route also checks provider generation.
A stale pure template proof can complete only its immutable entry-local cache;
it has no document, UI or publication callback. It cannot publish an obsolete
source or preview. A failed current proof retains the source draft and original
Undo entry, reports the failure, and leaves the old preview visibly stale and
disabled. It never rolls the authored source back silently.

The old NativeStructureWrapping/NativeRepeatEachWrapping/NativeMenuWrapping
apply APIs and their compile-before-publication callback contracts remain
available. The native sheet uses the source-first route instead.

## Authored verification

Seven new original-Core/source-history test methods cover all four wrappers
with Hebrew/Unicode and missing EOF newline; nested CRLF selections; rejection
of nonadjacent, cross-branch and escaping-reference source before compilation;
invalid wrapper inputs and generated origins; concurrent template waiters;
wrong real template requests; and Undo/Redo during pending template compilation
with late-result refusal and stable wrapper UUIDs.

The separate next-wave full-app class adds a Hebrew Both-mode wrapping test
that taps the real sheet Apply action and immediately reads visible source
before any sheet-dismiss or compilation wait. The catalog case likewise starts
with Both visible, performs a real row lift/drop and observes source before
waiting for compilation. It records actual endpoint frames and requires the
insertion boundary to remain visible. In-flight compact-sheet geometry still
requires synchronized runtime video, because XCTest's press/drag call blocks
the test thread.

## Qualification boundary

These changes have only static review and git diff --check at authoring time.
No updated Swift syntax parse, typecheck, XCTest or UI execution is claimed.
The older parse02 receipt covers only the historical 9dee inputs. The next
candidate needs a real Build for Testing against the unchanged accepted Core,
then the new tests and existing wrapper/session/structure suites. Original
Core13 plus Docs2 remain mandatory and cannot be replaced by these tests.

The independent QA owner is making the small legacy applyWrap UI-helper timing
adaptation: retain exact source assertions, then wait for matching current
compilation. No expected source or timeout is weakened. Real iPhone/iPad,
Hebrew/English, light/dark, pointer, IME, edge-scroll and opened-image acceptance
remains required. No TestFlight readiness follows from this commit alone.
