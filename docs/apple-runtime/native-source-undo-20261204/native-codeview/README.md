# Original CodeEditor native session integration

The new `CherriNativeEditorSession` connects to the existing selectable
`UITextView` for one explicit document UUID and exact UTF-8 source. It uses that
view's existing `UndoManager`, observes its native availability, and exposes the
system find/replace interaction. It never replaces the editor, delegate, text
storage, compiler, or dependency pin.

## Correct publication order

The original dependency updates `UITextView.text` after a SwiftUI Binding change.
An actual integration experiment showed that a Binding-only undo restored the
document but lost the native redo entry on the later `updateUIView` turn. Its
canonical Swift `String` comparison also misses NFC/NFD byte differences.

For an already validated complete-source transaction, the caller must:

1. Obtain the manager from this session using the current document identity and
   exact original source, then register the source transition with
   `CherriSourceUndoHistory`.
2. Call `replaceNativeSource` synchronously with the same original source and
   replacement. Only then assign the replacement to the document Binding.
3. Use that same ordering inside the synchronous history restore callback, so
   UIKit finishes the text update before the history registers its inverse.
4. Invalidate pending compilation/edit generations and stale result objects when
   restoring source. Recompile through the existing full-source pipeline; never
   restore a stale compiled object or reconstruct the script from a plist.

Product integration remains with the primary Apple integration owner. The
Workspace toolbar and publication sites are deliberately outside this commit's
ownership. `showFind` is implemented using public `UIFindInteraction`; product
find/replace UI acceptance remains pending. The containing UI must reveal the
code pane before presenting find and pass identity without incrementing the
document action sequence. Detach only the departing document's session.

## Actual native evidence

The unchanged original CodeEditor dependency, the exact new session, and the
published source-history implementation were exercised on iPhone 18 Pro,
iOS Simulator 27.0, Xcode 27, Mac 2. The run completed at
2026-12-04 06:56:50 UTC with **3 passed, 0 failed, 0 skipped**:

- The two tests added here verify A→B→C and NFC→NFD→NFC transitions, two undos,
  two redos, exactly four restore callbacks, zero rejections, native manager
  identity, correct history endpoints, and exact document/editor UTF-8 bytes
  after an explicit SwiftUI render witness.
- One separate navigation-branch test verifies that the original editor callback
  is redelivered for a changed document UUID even when source text is unchanged,
  and rejects a mismatched source. Its implementation belongs to the navigation
  branch, not this two-test addition.

`integration-result.json` preserves the acquired run metadata, original
XCResult summary, exact command, source hashes, original output hashes and test
events. The source fixture on the borrowed dedicated simulator was byte-identical
before and after the test (80 bytes, SHA-256
`48047a3aa9b1b2b871127890c6f76db6845eb77f281a0dc7dc1a3a1bc9a5b95d`).

| Item | SHA-256 |
| --- | --- |
| Session production source | `1b23b7f3d4a6e751df5c61d9395115707d0fcd0b277547d94ccf972fd888aebe` |
| Original source-history implementation | `5c077fec79a3cd2ff56f2e7c85b1e96faf4d08f252fe31fce1ab02d52ae14c1d` |
| Two native source-history tests | `c5e230544829930e7855b41347bf5b92c92cb31a600db69a9770359b706e8ebf` |
| Acquired integration result | `7b17cbaf2026ec36a7d803aca387a1ae90af204f13a0052ab4a7dabec59ac5dc` |
| Original XCResult summary | `6b973fd659b8daa141e3b06ebca88633c1c7eec44f6169bcfa4d0936b5ecf03a` |
| Original xcodebuild output | `28985285a1ad1ea5a8d92940b9d3d4ce8dc20af06249df69f31fa9d8207ad505` |

Original native results remain at
`/Users/m1/builds/cherri-editor-navigation-67096aab/evidence/native-undo01/`.
The existing compiler framework was reused only for UI/component qualification;
this run does not certify a new compiler build, final native inventory, Apple
Shortcuts execution, physical devices, or TestFlight. The earlier 15 Foundation
tests and their retained failures remain unchanged in the parent evidence.

## Visual mode before first responder

The separate `visual-mode/integration-result.json` records one additional actual
passing XCTest on the same dedicated iPhone Simulator. It hosts the original
CodeEditor in the new workspace layout, changes Code to Visual, ends editing,
and verifies that the editor is not first responder without having typed into it
or called `becomeFirstResponder`. A→B→undo A→redo B preserves exact UTF-8 source
in both the document and native editor, with two restore callbacks, zero
rejections, and matching session/native manager availability.

The exact test source is retained under `visual-mode/` as an adoption artifact,
not enrolled into this branch's test target: it depends on the separate layout
implementation. The primary integrator can enroll it after adopting that layout;
it must not be counted as an additional ordinary-suite test before then. The
previous two first-responder tests and their results remain unchanged.

- Workspace layout SHA-256: `cb7cc80405ec2b58aa69ec795735a078d9d6617892813471ef9e625a1d17c42c`.
- Exact additional test SHA-256: `acb3f02b70bc8e10e11641d8bfcbe2becc1f5c1fc2ad218bc549fb71d7cd305a`.
- Acquired result SHA-256: `ebbf749e72f5ca797ea2a329b9f237fff64564d46a7a3083934073790c8d8be0`.
- Original XCResult summary SHA-256: `264cc3253bdc5dfb935af1c0eae8a970cea562a5af44ffccaff8a722762cb108`.
- Original xcodebuild log SHA-256: `0ee32b0be20ee84cdfcdbf095541ff4d7f8bf2209d2d751657c28b1aafcb2e64`.

The original result bundle is
`/Users/m1/builds/cherri-editor-navigation-67096aab/evidence/native-visual-undo01/native-visual-undo.xcresult`.
This closes the focused non-first-responder lifecycle question, without claiming
the final Workspace publication/toolbar integration or overall product acceptance.
