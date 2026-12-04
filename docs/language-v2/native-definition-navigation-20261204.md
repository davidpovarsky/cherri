# Native Go to Definition and editor discovery

The native Definition action now selects and reveals a declaration in the
original `CodeEditorView`. The compiler's source definition response remains
authoritative. The action does not rewrite the document.

## Implementation boundaries

Implementation `23ac676f95ae7452d7937c8362828a6b0c37aca0` validates the exact
source and caret snapshot, the mobile bridge's local document URI, UTF-16 range
bounds, line boundaries and surrogate pairs. It updates the original
`CodeEditor.Position.selections`, then reveals the selected range through the
original selectable `UITextView`. Not-found, unsupported targets, malformed
ranges and stale responses have accessible English and Hebrew messages. The
keyboard action is Control–Command–J.

Implementation `8294e02869f8dee667ce4124e5be0d0eea14f5e3` adds optional native
editor discovery to that same anchor. The callback is scoped to an explicit
document identity, exact current source, a unique selectable editor and its
window. It reports a changed document identity even when the source and editor
remain the same. It does not replace the editor's delegate, create an editor,
increment a document action sequence or mutate the source.

The locator stops descending inside each `UITextView`: the original `CodeView`
contains a separate nonselectable minimap text view. It does not rely on a
SwiftUI accessibility identifier being copied onto UIKit or on a private class
name. `CodeView` is not a public type at the existing dependency pin.

Compiler semantics, definition/source mapping APIs, dependency pins, output
mode, original completion/provider behavior and the existing native acceptance
helpers are unchanged. The optional callback is an integration point; this
branch does not own or install the source Undo session.

## Evidence boundaries

The focused range and original-compiler tests, packaged localization test and
real original-editor selection/viewport test passed in separate preserved
attempts. The actual native selection was `{1288, 6}`; its vertical content
offset changed from `1674.3333333333333` to `781.6666666666666`, and the exact
source remained unchanged. A further callback test verified document-identity
redelivery and mismatched-source rejection on the original editor.

These are per-test results. Early attempts also contained failed locator
controls, and the later binding-only Undo control failed. Those run failures
remain failures; they are not presented as a wholly passing suite. Root-owned
source Undo integration has separate tests, source and publication.

The first three product UI attempts stopped during native document-browser
preparation, before invoking Definition. They establish no product UI pass.
The production navigation source remained frozen while only the new acceptance
case's preparation was refined.

Attempt UI04 reached the real Definition action. Its one exact XCTest method,
`CherriUITests/CherriDefinitionNavigationUITests/testDefinitionButtonSelectsDeclarationAndPreservesExactSource`,
passed with zero failures and zero skips in 37.423 seconds on iPad Simulator.
The test checked unchanged source before typing and replacement of exactly the
declaration after native selection. It closed through BackButton.

The **overall UI04 runner result remains FAIL**: the independent persistence
gate found no new `.cherri` document in the app's local Documents directory.
The original XCTest exit code was 0; the runner's exit code was 1. The existing
80-byte fixture and every pre-existing local document remained unchanged.
A later read-only scan of the app's Documents and temporary directories also
found no exact synthetic output. An additional OS-reported container lookup
then identified the local Files provider: `com.apple.DocumentsApp` exposes the
`group.com.apple.FileProvider.LocalStorage` container. At 08:24:48 UTC, its
`File Provider Storage/Untitled.cherri` contained exactly the expected 322-byte
UTF-8 result, SHA-256
`a80da2b1762b8e2cac694e62e7a54bb7852fa10a21251957afda9f4c96a2e737`.
Its creation and modification times were 08:19:52 and 08:20:13 UTC, within the
UI04 attempt. The separate original readback receipt has SHA-256
`3f2c919ccb0bb119151e5df88e97859f8049858574736ab80b6e845f6d18a95a`.

This establishes a later observation of the saved synthetic content in the
actual local File Provider. It does not supply the missing before-inventory of
that container. The original runner failure remains unchanged; no extra UI
attempt or weakened persistence check is used to change its result.

## Product acceptance contract

The UI case must create an actually empty local document through the original
document browser. It types a synthetic declaration, forty intervening comment
lines and a reference. After the real Definition action, it checks the original
source is unchanged and the status identifies the declaration. A subsequent
real keystroke must replace only the selected declaration. Finally it closes
the document through the native browser.

The runner verifies every pre-existing local `.cherri` file is byte-identical
and exactly one new local document contains the expected final UTF-8 source.
The existing 80-byte `NativeComplexFixture.cherri` is never reset or edited.
The runner fails if XCTest fails or persistence/integrity checks fail. This is
a focused simulator contract, not physical-device, full-suite, integration or
TestFlight acceptance.

## Preserved originals

`docs/language-v2/evidence/native-definition-navigation-20261204/` contains
byte-identical JSON receipts and original xcresult summary/test exports for
each attempt. `source-binding.json` lists exact method identities and outcomes
per run, identifies the stable published source, and separates root-owned Undo
context from this feature's tests. No historical result or source field was
rewritten. The inventory retains the full logs, AX/video and other raw artifact
paths and hashes on the owned Mac without publishing those raw media.
