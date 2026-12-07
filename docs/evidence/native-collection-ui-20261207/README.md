# Native collection Add/Remove UI coverage

Task: [1221204688178310](https://app.asana.com/0/0/1221204688178310).
Source base: `b892b6987e9d1c960c510cfd0b570badbd70898f`.

The existing eight Foundation controls qualify exact current-draft admission, including stale captures. They do not establish that Add and Remove work through the original native sheets. This delivery adds two UI methods to the already included `CherriUITests/NativeSourceParameterUITests` target. No production, compiler, source-map, scheme, Core or generated documentation change is included.

## New controls

- `testCollectionDraftAddRemoveRetainsUnicodeAndCancelLeavesSourceExact` types Hebrew and an emoji into the native scalar field, saves into a nested list draft, performs Add and Remove, checks the exact current UTF-8 draft and retained spacing, then cancels the parent sheet. It requires the complete original document and compilation to remain unchanged.
- `testNestedDictionaryAndListAddRemovePublishAtomicallyWithUndoRedo` adds a nested dictionary through the original type menu, adds two keys, removes the first key and first list item, checks exact nested drafts, and commits through the original validated root Save. One native Undo and Redo must restore the full original and edited source, with the original preview invalidation behavior.

All interactions use production controls and keyboard input. Hierarchy and screenshot attachments are retained by the authored cases when they run. Current-draft continuity after an edit is the scope; deterministic replay of a captured stale closure is not injected or claimed.

## Source review and execution boundary

Exactly 174 lines are added. Removing the single contiguous addition recovers every original byte, including both pre-existing UI methods and all helpers. The other 354 tracked iOS files are unchanged in the independent root review. Existing `CherriFinalNativeAcceptance` already includes this target/file. The source and original spacing checks are included below; they are source evidence, not UI results.

Independent root review receipt: `7a24ebfb1a55a41741d5dc2d90cfb8dca36c0acc0c8e6506d78165ab3c4e9e24`. Its initial inverse-marker attempt left one inserted blank line; that reviewer failure remains retained in the root evidence. The candidate source was not modified to satisfy the reviewer.

**Build: NOT_RUN. New UI methods: NOT_RUN.** Root owns the first Apple build and the two exact selectors in the retained selection record. The eight accepted Foundation methods and the two older UI methods are not scheduled for replay. No iPad, RTL interface, current Core717, full product or release acceptance is inferred from this source delivery.

The verification manifest uses paths relative to this directory for all evidence files. The source file path is repository-relative. Original histories and task notes remain intact.
