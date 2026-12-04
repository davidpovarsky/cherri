# Native workspace layout — 4 December 2026

Implementation: [`36f129221423e4c16b9f92692b16f35d52022a61`](https://github.com/davidpovarsky/cherri/commit/36f129221423e4c16b9f92692b16f35d52022a61)  
Base: `06bc39dd245e7fafb4f641d6eb8035bec01b23cb`  
Implementation tree: `2f631c88d3f993c57b17d2943dbdedbb9a2586c2`  
Branch: `supplementary/native-ui-67096aab`

## Delivered behavior

The original CodeEditorView and the compiled native preview remain mounted while switching between Code, Visual and Both. Regular windows default to side-by-side panes; compact windows default to Code and can display stacked panes. An explicit mode choice survives window size changes. The existing compact Code/Preview selector remains available.

A native SwiftUI toolbar menu selects the mode and exposes Equal Split. The splitter keeps both panes within finite bounds, stores the preferred code fraction, reverses horizontal dragging for RTL and preserves top-to-bottom order in compact windows. Its grip has a 44-point touch surface, a localized percentage value, adjustable accessibility actions and an Equal Split accessibility action. English and Hebrew strings are supplied for the new controls. Native Command-1/2/3 shortcuts are declared through SwiftUI.

The implementation changes two production Swift files and adds the localization resources. It does not alter CodeEditorView, the compiler, source-edit transactions, action metadata, outputMode or Nothing. The UI shows all three actions emitted for the original fixture, including Nothing. The existing ToolbarItemGroup and native preview remain the active components.

The prepared-document UI cases live in an opt-in target, outside the ordinary CherriUITests directory. The base project, existing acceptance method lists and collector controls are unchanged. The runner uses the existing mac-storage profile, dependency patch verification, xcodegen, original fixture helper and xcresulttool. It records source inputs, framework archives, actual selected test identities and installed executable/debug-library hashes.

## Observed validation

| Scope | Actual outcome | Evidence |
| --- | --- | --- |
| Split metrics and initial native mounting | Initial 6/6 cases passed. Four geometry/RTL/minimum-size cases remain applicable; the initial two generic UITextView cases were subsequently replaced by the original CodeView fixture. | [Native results](native-component-results.json) |
| Original pinned CodeView | Final 3/3 cases passed: identity/selection across modes and axes, actual RTL geometry/resize, and native window.hitTest routing only to the visible pane. | [Native results](native-component-results.json) |
| iPad Air 13-inch (M4), iOS Simulator 27.0 / 24A434, Hebrew, light | 2/2 passed, 0 skipped. Native RTL drag, equal split, mode transitions, Hebrew labels, preview interaction, hidden-pane input behavior, Code keyboard, preserved source and compilation status. | [Receipt](ipad-receipt.original.json), [summary](ipad-summary.original.json), [test identities](ipad-tests.original.json) |
| iPhone 18 Pro, same runtime, English, dark | 1/1 passed, 0 skipped. Native toolbar overflow Build action, stacked split drag, equal split, mode transitions, native preview interaction and preserved source/status. | [Receipt](iphone-receipt.original.json), [summary](iphone-summary.original.json), [test identities](iphone-tests.original.json) |

Every implementation file matches the final iPhone run inputs. Every production Swift/localization file is byte-identical to the iPad pass. The final UI helper additionally handles the observed iPhone overflow and uses the quiet lower trailing editor margin for the input-routing probe; this does not change the production source. The accepted iPad cases were reused rather than repeated. [Publication hashes](publication.json) record the exact nine implementation blobs and source digests.

Both product runs preserved the original 80-byte NativeComplexFixture.cherri, SHA-256 `48047a3aa9b1b2b871127890c6f76db6845eb77f281a0dc7dc1a3a1bc9a5b95d`. Both installed applications matched their build products:

- Cherri executable: `702d2971c814c62e813d3c45cafcf6039f0f855f46c0fb8ce03bc74bdaee29a3`.
- Cherri.debug.dylib: `b4e980f46df0792392fed0d42c00f86ce7227f5bac488f65f22512ba72d619a1`.

The original SDK typecheck used the iOS 27 SDK with an iOS 17 deployment target. Runtime evidence is from iOS 27 simulators; this is not a physical-device, iOS 17 runtime, full VoiceOver, hardware-keyboard or TestFlight qualification.

## Source and framework provenance

The native app source is based on 06bc39d plus the nine implementation files. By explicit parent coordination, layout qualification reused the existing original CherriCore.xcframework from the f1b7454 worktree; no compiler was rebuilt. The simulator archive SHA-256 is `b9826ea5b504f092af8f0a07f567ab2ce57e96a5000218e5286c92cace329183`; the device archive is `b656d29f649edb830f9085dd6a933d77359400737f9b4e30e20ef131eff7e674`. This validates the layout consumer with that original framework and does not establish current-06bc compiler acceptance.

Original dependency pins remain SwiftShortcuts `d95c0d5b6efaa5bbab7fc3ab5a8794f897ef384e` and CodeEditorView `5386056ab53d43363083cb96069715a9608aa048`. Existing dependency preparation and generated-resource gates were retained. The isolated build profile was `supplementary-layout-ios-debug`, with one build job and a workspace-specific managed cache. No other agent's simulator, source, build or release job was stopped.

## Retained failures and diagnostic conclusions

Original results remain under `/Users/m1/builds/cherri-ui-supplementary-67096aab/evidence`; no failed bundle was removed or reclassified.

- Earlier iPad drag inference used ScrollView accessibility origins to infer the split axis. The test was corrected to use the real divider axis, and native RTL dragging then passed. A real grip-centering offset was fixed with an explicit divider-slot frame.
- XCTest continues to expose identifiers and reports some retained hidden SwiftUI/UIKit descendants as hittable. The source retains them deliberately to preserve editor identity. Original-CodeView window.hitTest and actual UI keyboard/preview interactions proved correct native input routing. UIView ancestor properties did not independently establish VoiceOver eligibility, so no complete VoiceOver pass is claimed.
- The existing workflow DisclosureGroup propagates its parent accessibility identifier to child switches. Actual snapshots showed all nine switches after expansion. The isolated test uses the observed switch type/label and taps only the disclosure header, leaving all values unchanged.
- The iPhone navigation bar uses native `OverflowBarButtonItem` (More). Its actual menu contains Build, Sign and Options by label, without their original toolbar identifiers. A temporary compact-menu placement experiment was reverted completely. The final production file matches the iPad-qualified bytes; the test follows the real overflow path.
- Earlier diagnostic bundles include `layout-ipad-he-1` through `layout-ipad-he-4`, `layout-ipad-acceptance-1`, and `layout-iphone-acceptance-1` through `layout-iphone-acceptance-4`. Accepted product bundles are `layout-ipad-acceptance-2/acceptance.xcresult` and `layout-iphone-acceptance-5/acceptance.xcresult`.

No broader native202/collector acceptance, compiler performance result, signing result or deployment is credited to this change. Those owners retain their existing work.

## Reproduction

Use an owned, already booted simulator and an isolated prepared workspace with the original framework, dependency patch, metadata and documentation gates ready. Coordinate build capacity and simulator ownership first.

```sh
python3.12 ios/scripts/run_native_workspace_acceptance.py \
  --device OWNED_IPAD_UDID --lane ipad-he-light \
  --profile PREPARED_MAC_STORAGE_PROFILE --output /absolute/new/ipad-evidence

python3.12 ios/scripts/run_native_workspace_acceptance.py \
  --device OWNED_IPHONE_UDID --lane iphone-en-dark \
  --profile PREPARED_MAC_STORAGE_PROFILE --output /absolute/new/iphone-evidence
```

The runner refuses unrelated simulator names/families, uses the existing exact-fixture guard, checks observed test IDs and counts without skips, verifies source bytes after the run and compares the installed implementation dylib as well as the executable.
