# Native selection delivery before navigation acknowledgement

The original E03 application acceptance reached Hover and Signature Help, then
reported that its definition could not be shown. The previous reveal anchor
queued one check and consumed the navigation identifier before it knew whether
the original UIKit selection had arrived. A correct SwiftUI position binding
alone did not prove that the native editor had applied it.

The main editor now joins the existing CodeEditor native-view observer with the
reveal anchor through one immutable render-local delivery object. The pinned
original observer runs after CodeEditor applies its Position selection. Either
the observer or the anchor may arrive first; neither order consumes a missing
delivery. A replaced render cannot authorize the new anchor.

A delivery retains the navigation identifier, original source and caret,
document identity, language owner and the original action authorization.
Acknowledgement requires the same live UIKit view and window, the original
nearest-unambiguous-editor lookup, exact UTF-16 source and actual selected range.
The queued main-thread publication rechecks these conditions, then invokes the
same native layout and scroll operations. It never assigns selection, replaces
a delegate, estimates layout, delays for an assumed frame, or retries a timer.

Definition and current-document reference coordinates are published only after
that acknowledgement. Their original document revision/action sequence and
language registration must still be current. A closed owner, changed source or
caret, dismantled view, replacement native identity or conflicting window cannot
produce a successful banner. Imported read-only source keeps its original path.

## Additive qualification

Twelve new XCTest methods cover both delivery orders, a replaced render,
document/language-owner/source/caret changes, original action authorization,
dismantling, window changes, ambiguous editors, equivalent replacement views,
exact Unicode source identity, and two actual original CodeEditor journeys for
definition and reference revealing. The latter verify real selection, native
viewport movement, unchanged source, and banner publication after native
delivery. All pre-existing test bodies and their original timeouts are retained.

The original native-context acceptance target explicitly includes the new test
file and the same pinned CodeEditorView package product used by CherriTests.
No package revision, Go compiler, Pure source, C ABI or unrelated native feature
is changed.

At this source checkpoint the new native build and tests are NOT RUN. The
coordinating root agent owns the Apple execution slot and must qualify this
candidate against the retained original E03 failure and the new controls before
runtime acceptance. Source preservation and a clean diff are not runtime proof.
