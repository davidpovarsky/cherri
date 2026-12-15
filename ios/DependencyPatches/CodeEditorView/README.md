# Pinned editor input patch

The upstream dependency and revision in `ios/project.yml` are unchanged:
`mchakravarty/CodeEditorView@5386056ab53d43363083cb96069715a9608aa048`.
The original upstream license accompanies this small patch.

## Observed defect

Actual iOS run [44234466807](https://github.com/davidpovarsky/cherri/actions/runs/44234466807),
source `d2406cf1fc9443cb862a18042ffff4b19a66e7c4`, recorded six real keyboard
fixtures whose final UTF-16 source was exactly the requested source plus `)`.
Verified-empty resets and declarations without parentheses were exact. The
minimal reproducer typed `text("x")` followed by newline; the recorded source
was `text("x")` followed by newline and an extra closing parenthesis.

The pinned upstream storage delegate inserts a completion suffix after an opening
delimiter. Its UIKit input path has no handler for typing the generated closer.
The patch records only the exact suffix that this existing routine inserted and
allows a matching single-character keyboard input to move past that known unit.
It includes the generated newline before a multiline closing brace and generated
comment delimiter units. This preserves existing completion and exact full-block
input. Authored equal text is never marked. Offsets shift with ordinary UTF-16
insertions; deletion, replacement, navigation, composition and paste invalidate
provenance. A consumed unit cannot be consumed again.

## Reproducible application

`ios/scripts/bootstrap.sh` and `.github/workflows/ios-build.yml` resolve packages
with `-clonedSourcePackagesDirPath .build/SourcePackages`. The preparation script
checks the exact revision, every original Git blob and full original or patched
SHA-256 before writing any file. Unique replacement anchors and final hashes are
also required. An unrecognized revision, local edit, changed patch or missing
application fails closed. `--check-only` cannot apply a missing patch or claim
success for original files. Repeated application is idempotent.

Every configured native build/test keeps the shared checkout, disables automatic
package resolution and checks the patched hashes immediately before xcodebuild.
Use the local commands in `ios/README.md`. A direct GUI build using another
SwiftPM cache is outside this prepared path; it is not proof of the patched app.

## Native controls

`CherriEditorInputTests` exercises the actual pinned CodeView: generated closer
presence, one-time consumption, nesting, list/dictionary delimiters, multiline
blocks and comments, Hebrew/combining marks/emoji, authored closers, movement,
deletion, multicharacter input and paste. UI tests retain actual keyboard typing
and exact UTF-16 receipts; no fixture paste replaces this path. Existing compile,
diagnostics, rename, Unicode and visual edit assertions remain.

Local Python/source verification is not UIKit evidence. The new Swift tests and
full UI suite must pass on an immutable iOS CI commit before this defect is
accepted as closed. The initial diagnostic run remains failed, with zero
acceptance records.


## Native source undo integration

The same immutable revision also receives the explicit CodeEditor.swift entry
in generated-closers.json. Its original Git blob and full original/patched SHA256
remain required by the existing preparer. The existing generated-closer replacements
remain unchanged. The additive iOS callback reports the actual UITextView at
update/dismantle; it neither replaces the editor nor intercepts its delegate.
Two iOS String comparisons use exact UTF8 so canonically equivalent source bytes
cannot disappear between the native editor and document binding. The callback
allows validated app edits and source restoration to use the existing native
UndoManager and current text storage with a valid selection. Keyboard input and
the existing token-completion patch remain active. Product tests exercise this
same callback and editor; standalone history tests do not establish app delivery.

## Shared source storage and native history

The original iOS minimap is a second `UITextView` attached to the same TextKit 2
content storage, even when hidden. It previously retained UIKit's default text
traits while the main editor explicitly disabled smart punctuation and
correction. The patch now configures those same code traits before attaching
the minimap's layout manager. It keeps the original minimap and shared storage;
macOS initialization and all generated-closer replacements are unchanged.

The source session uses the original `UITextInput.replace` path with its
validated UTF-16 range. Direct storage replacement was observed to reenable
the same disabled UndoManager inside `replaceCharacters`, before notifications
or selection changes, causing the later balanced enable to throw. The native
input transaction retains UIKit's history bookkeeping. Its balanced registration
suppression covers only native replacement, not document-writer or rollback
callbacks, which may themselves edit storage. Exact source checks,
document identity, literal replacement spans, rollback, coalescing and the
original manager remain required. No exception is hidden or history replaced.

The unchanged `CherriSourceEditorSessionTests` Find/Replace and coalesced-session
methods are the first runtime regressions to verify. The original native Unicode
and adapter Undo/Redo methods, keyboard interleaving, and generated-closer input
controls also require source-impact review. Manifest/static checks alone do not
establish UIKit acceptance.

## Persistent literal input policy

Native2 on `37020c4315cf2284ba0efb4fd3abc65cd218910f` returned an ASCII
quote as U+201C during native Find/Replace and rejected the third coalesced
source publication before rollback. One-time initialization of text traits did
not establish the required literal-input behavior for those operations.

The iOS/visionOS CodeView and its original shared-storage MinimapView now derive
from a small internal `LiteralCodeTextView`. Its six public input-trait getters
always report the existing code settings, and its setters forward only those
settings to UIKit. The original initialization assignments remain. Subsequent
configuration cannot re-enable automatic capitalization, correction, spelling,
smart quotes, smart dashes, or smart insertion/deletion on either source view.

The trait policy does not intercept keyboard insertion or Undo. It changes
no source characters, does not normalize authored quotes, and keeps the original
views, TextKit storage, delegates, manager, native transactions and macOS code.
It adds the original MinimapView.swift blob to the same strict pinned preparer;
all existing generated-closer and binding replacements remain byte-for-byte.

`CherriEditorInputTests/testLiteralCodeTraitsSurviveConfigurationUpdatesInSharedViews`
exercises public trait updates on both actual views, then performs a real UIKit
replacement while unfocused and retains authored ASCII and curly punctuation,
decomposed Unicode, Hebrew, emoji and CRLF. This control
covers the new invariant; it does not replace the two failed Session methods.
The original Find/Replace and coalesced methods, PR104 observations, Session9,
Native Undo2 and affected keyboard/paste/generated-closer controls remain
required on the exact candidate. The prior UIKit failure cause is not proven
solely by this source invariant, and runtime acceptance remains open until the
original methods pass.


## Literal replacement authorization

The original Native2 pair still failed on PR107 `22c06744` with both source
views reporting disabled smart punctuation. A bounded call-stack observation
identified UIKit's `checkSmartPunctuationForWordInRange:` during native
Find/Replace. The requested source landed first and then punctuation outside the
caller-provided replacement was changed.

A literal range transaction records only the current caller's range and exact
replacement string. The existing CodeView delegate admits that intended change
and rejects additional substitutions during the same synchronous transaction.
The scope ends when UIKit returns, and nested callers restore the prior scope.
Authored curly punctuation remains valid input; no character normalization is
performed. Outside a literal range transaction, the delegate retains its normal
permissive behavior. The original UIKit storage, input, selection and Undo paths
remain in use. Original Native2, Session9, Native Undo2 and input controls are
required before this repair is accepted.


## Shared minimap storage

The original literal-input control also exposed an independent UIKit storage
mismatch: the minimap's layout manager saw the shared source while its
`UITextView.text` remained empty before and after a native replacement.
The minimap now receives a text container already connected to the shared
TextKit 2 content storage when its original `UITextView` is initialized.
The main editor remains the primary layout manager; the minimap retains its
separate layout, rendering, read-only policy and original class. No source
copy, text getter override or synchronization of duplicate documents is added.
The unchanged literal-input control requires the same authored punctuation,
combining characters, emoji and CRLF bytes through both original views.


## Main gutter touch routing

The original Code-pane tap after native Redo still failed its five-second
keyboard assertion on the accepted editor source. A bounded observation of
that exact synthetic UI sequence found the real hit at local `(5, 0)`
(window `(5, 116)`) was the main `GutterView`, and its actual touches retained
that target while the editor stayed unfocused. The pinned gutter only draws
line numbers and selection highlights; it has no touch, drag or folding
handlers. All gutter uses and the background-view insertion helpers were read.

The main UIKit gutter is now noninteractive, allowing UIKit to route hits
through the decorative overlay. The existing drawing, geometry, input
gestures, minimap and AppKit paths remain in place. The product adds no
observation code or explicit first-responder request. The original UI tap,
keyboard deadline and complete edit/Undo/persistence assertions are the
acceptance gate on the exact candidate with diagnostics disabled.

An additional isolated hit-target experiment expected the deepest returned
view to equal the editor. Its text-area positive control instead hit a UIView,
so that expectation was invalid as an acceptance contract. Its original 0/3
result, unchanged source and Git commit are retained as diagnostic evidence;
the three tests are outside this product candidate. No assertion was changed
to manufacture a passing result. Original UI acceptance is pending.
