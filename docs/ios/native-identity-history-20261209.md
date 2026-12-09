# Native action identity through source Undo and Redo

## Defect and ownership

The independent review of `9dee97ad` found that a structural move correctly
permuted UUIDs, but Undo recompiled the restored source using the same-identifier
layout fallback. Three Wait actions could therefore retain `[C,A,B]` identities
after source returned to `[wait(1),wait(2),wait(3)]`. Selection followed the wrong
same-kind payloads. The old source-only UI assertions could not detect it.

This focused follow-up is isolated on the existing next-wave branch. It changes
no compiler sources, Core artifacts or ordinary UIKit history semantics.

## Exact-entry identity metadata

`CherriSourceEditorSession.publish` gains one optional defaulted restoration
callback owned by that particular existing Undo entry. It fires only after the
original source, document identity, native text storage and caret replacement
have succeeded, immediately before the existing global restoration callback.
`CherriSourceUndoHistory` and its one native UndoManager are unchanged.

A structural publication captures before/after identity revisions. The before
revision is bound to the original full canonical graph and complete UUID map.
The after revision verifies the original structural plan and resolves its old
indices against the captured before map. Copies, inserts and wrappers allocate
new UUIDs once for that entry; verified Redo shares those exact allocations.
No source-string registry, identifier matching, value matching or second Undo
stack is introduced.

A successful source Undo increments CherriDocument.sourceRevision. The exact
entry may therefore rebind its metadata to that newly observed request only
when document ID, source bytes, URI, asset revision, language mode, name and
build profile still match and the source revision advanced. The rebound request
is immutable. Existing generation/current-request guards prevent old compiler
results from installing IDs into a newer revision. Changed context retains the
source Undo result and refuses the historical map; it never selects a positional
neighbor using unverified identities.

The existing pending structural validation slot carries this revision into the
original compiler. Structural history also schedules validation when optional
live preview is off. Native wrapping now publishes its guarded source through
this same entry binding before asynchronously preparing the original template
proof. Its after revision owns that one preparation; before revisions require
no wrapper template. Legacy apply adapters retain their existing contract.

The selection lives beside the current UUID map in Workspace and is bound to
the native view. Each existing Undo entry captures its own before/after
selection. Current UI state contains only IDs of currently visible actions;
deleting a selected action removes its current selection, and that exact
historical entry restores it on Undo. Clear/Done clears current selection.
Document identity changes clear current selection.

Historical source, canonical graph, selection and UUID allocations are retained
only by the existing native Undo entry, plus at most the active pending
transaction. Each revision has one allocation map; rebinding shares it rather
than adding per-source or per-revision cache entries. Native entry eviction or
history invalidation releases this metadata. No deleted-ID tombstone set remains
in the mounted view.

## Authored verification and remaining gates

Eleven new tests combine actual Core compilation with Foundation UndoManager:
repeated-identifier move, delete, duplicate, whole-group move, group duplicate,
multiple successive entries, Undo/Redo before a late compilation, rejection of
changed document context, and canonically equivalent but different Unicode
source bytes, selection restoration, native history eviction, and history\ninvalidation. Two actual UITextView tests check callback ordering/source/caret
integrity and refusal after stale source. Existing session/history tests remain
unchanged.

The real selected-header UI test now inspects each Wait payload and checkbox
after move, Undo and Redo. The Hebrew deletion test checks that the original
Hebrew payloads regain selection after Undo and that the surviving Wait remains
unselected after Redo. The frozen root QA file is unchanged.

These tests are authored, NOT RUN. The older parse02 receipt applies only to
`9dee97ad` inputs and does not qualify this follow-up. Actual Swift typechecking,
Core/UITextView XCTest and UI execution with opened screenshots are mandatory
before accepting the fix. The historical independent review and all old
receipts remain unchanged.
