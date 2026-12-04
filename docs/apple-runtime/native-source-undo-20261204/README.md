# Native source undo adapter — 2026-12-04

## Scope and source

This component registers already validated, complete original-source snapshots in
the existing native editor's `UndoManager`. It does not maintain a second undo
stack, reconstruct source from a plist, modify the compiler, or replace
CodeEditorView. Base: `06bc39dd245e7fafb4f641d6eb8035bec01b23cb`.

The caller must register in the synchronous source-publication block immediately
before assigning the validated new source. Both registration and replay check
document identity and exact UTF-8 source bytes. Canonical Unicode equivalence is
insufficient. Replay rejects a departed document, stale source, failed restore,
reentrant edit, or invalidated history, and clears only this adapter's targets.

`restore` is synchronous and must leave any native undo-registration disable and
enable calls balanced. No production restore callback in this component disables
native registration. Original editor manager acquisition and product integration
are separate work; this component's evidence is not an app or TestFlight gate.

## Actual verification

`macos-verify-05` is the accepted component run on Mac 2 with Apple's Foundation
and XCTest. All 15 test methods executed with zero failures on 2026-12-04 at
06:33 UTC. The standalone target compiles the exact production source and removes
exactly one `@testable import Cherri` line from the test file because both are in
the same target. Test bodies are otherwise unchanged. `execution.json` records
the command, original file hashes, method names and actual stdout/stderr hashes.

- Production SHA-256: `5c077fec79a3cd2ff56f2e7c85b1e96faf4d08f252fe31fce1ab02d52ae14c1d`.
- Test SHA-256: `18b59c5e5bad1e613f474c238b2b67415e3cf1207957d4c05b8dc779c25036a6`.
- Original XCTest stderr SHA-256: `0f8ba9c3186938a659a4f4768d1b54efc6b099d957f349631b49ab753b51309d`.
- The same final production source type-checks against the iOS 27 SDK with an
  iOS 17 deployment target; the command and exit status are retained separately.

The tests exercise actual native undo/redo ordering, exact Hebrew/emoji/combining
Unicode/CRLF/comment/UUID preservation, unavailable or changed documents, stale
bytes, no-op registration, disabled registration, separate managers, native
group ownership, rejected restores, and preservation of unrelated undo targets.

## Independent review and retained failures

The `shared_presentation` subagent independently reviewed the source without
rerunning the suite. It found that a synchronous restore callback could invalidate
the adapter before reverse-entry registration. The corrected code checks manager
and document ownership after both callbacks and rejects reentry before reading
the current source. Two regression tests cover invalidation during reading and
during restoration. The reviewer accepted scoped target cleanup and the explicit
balanced-registration callback contract.

`macos-verify-02` retains the earlier 12-test passing component run. The subsequent
15-test attempts `03` and `04` failed one newly added negative control each:
first, an assumption that Foundation would clear `canRedo` after a callback left
undo registration disabled; second, an attempt to invoke that empty redo group.
The three `native-*-control` source files and original results reproduce this
Foundation behavior without this adapter. Native `canRedo` can remain true and
calling redo can raise `NSInternalInconsistencyException`. Removing only the old
target again does not repair that native group.

The final negative control therefore checks the actual adapter contract:
unbalanced registration is explicitly rejected, original source is retained,
and foreign undo remains usable. It does not claim to repair a native manager
whose callback violated its registration lifecycle, clear unrelated history, or
reinterpret `canRedo` as proof of an adapter-owned action. The implementation
checks registration again before reverse-entry registration. The two lifecycle
regressions and all original 12 tests remain in the accepted suite.

These are intentionally versioned synthetic component records. No private
shortcut corpus, signing credentials, compiler outputs or native build products
are included. No full app regression suite, Apple Shortcuts execution, device
acceptance or release acceptance is asserted here.
