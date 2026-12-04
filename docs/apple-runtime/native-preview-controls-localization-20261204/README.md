# Native preview controls: Hebrew, original English and variable accessibility

## Immutable implementation

Implementation: `fa2785edae195a27e568b266e9f1ff8dd1f24fdf`  
Parent: `f784438e34cf356b3d4167d74217eba6c472d8fa`  
Tree: `3afe561110c67f4cbe5e09fc28043cdac150379b`  
Branch: `supplementary/preview-controls-67096aab`

This scope adds 39 English/Hebrew interface keys to the existing native preview and fixes the accessibility boundary between a structured parameter and its variable button. It preserves compiler/catalog names, authored values, source mapping, edit guards, callbacks and all 13 original accessibility identifier expressions. The helper preserves original ungrouped integer formatting and concatenates authored labels directly, including decomposed Unicode and percent tokens.

The parent already contains the persistent native workspace layout, the separately accepted collection-button hit shape (`c62c1efab3b6607ae4c3360ee796a2f0a0ac9af9`), and the optional-manifest acceptance runner (`f784438e34cf356b3d4167d74217eba6c472d8fa`). Those are inherited dependencies, not new changes in this implementation. The independently developed source-parameter browser and rich-popover translations are not in these test sources.

`publication.json` records the seven implementation blobs, their SHA256 values, authenticated GitHub readback and the original execution paths. Both UI runs were made before publication from an explicit seven-file overlay on the recorded parent. All **50 recorded source inputs in each run** were subsequently compared byte-for-byte with this immutable implementation. The original receipts retain the actual parent and dirty status; they have not been rewritten to imply a clean-commit run.

## Executed checks

| Check | Actual result | Original evidence |
| --- | --- | --- |
| Foundation formatting with the actual resource tables | 13 passed | `format-check-03/result.original.json`, `format.stdout`, `main.swift` |
| Hebrew iPad Air 13-inch M4 simulator, light appearance | 1 passed, 0 failed, 0 skipped | `preview-ipad-acceptance-01/receipt.original.json`, `summary.original.json`, `tests.original.json` |
| English iPhone 18 Pro simulator, dark appearance | 1 passed, 0 failed, 0 skipped | `preview-iphone-acceptance-01/receipt.original.json`, `summary.original.json`, `tests.original.json` |
| Canonical publication | Seven blobs and exact tree/ref matched | `publication.json` |

Both native cases built and installed the real SwiftUI app, opened the existing prepared synthetic document, compiled it through the original framework, opened Workflow Settings, inspected all nine native toggle labels, collapsed the disclosure through its header, checked the real source controls, and opened then closed the native variable popover. They checked zero WebViews and returned to the original code editor to compare exact UTF-8 source and compilation status. The tests do not mutate workflow settings or authored source.

The exact test identities are:

```text
CherriPreviewControlAcceptanceTests/NativePreviewControlLocalizationUITests/testPreparedHebrewNativePreviewControlsPreserveSource
CherriPreviewControlAcceptanceTests/NativePreviewControlLocalizationUITests/testPreparedEnglishNativePreviewControlsPreserveSource
```

The iPad receipt covers `2026-12-04T08:12:30Z` through `08:14:43Z`; the iPhone receipt covers `08:16:16Z` through `08:17:44Z`. Both use Xcode 27.0 and iOS 27.0 simulators, with the existing iOS 17 deployment target. The runner used the managed `supplementary-preview-controls-ios-debug` profile, one build job and serial testing. The original native202/224 inventory and collector were not edited or rerun.

## Accessibility defect and direct product proof

The retained `baseline-parameter-ax.original.txt` comes from the earlier parameter-browser run. Its actual `settings (age)` Button carried `nativeStructuredParameter_1_Text`, so the parent identifier displaced the button's own `nativeVariableReference` identifier. This file is historical observation of that AX defect; its failed parameter-browser run is not represented as a baseline execution of these new tests.

The production correction is a single `.accessibilityElement(children: .contain)` modifier on the existing structured-parameter VStack. The original narrow patch is retained as `rich-accessibility-container.original.patch`; it predates the inherited collection hit-shape change. No rich-value decoding or callback changes were made.

The accepted iPad attachment `E4516DFB-2185-4961-AB36-4EF006A35A6E.txt` records this real hierarchy:

```text
Other identifier: nativeStructuredParameter_1_Text
  Button identifier: nativeVariableReference, label: settings (age)
```

The iPhone attachment `B7E1B1A2-D062-4FAD-AF04-8AB1D73B4C42.txt` records the corresponding compact-layout result. Each test locates the button through that exact container/child relationship, requires it to be hittable, taps it, requires the actual producing-action control in its popover, then closes it. This proves native identity and interaction for the synthetic fixture; it is not a claim of complete VoiceOver acceptance.

The original iPad and iPhone screenshots were visually inspected. The Hebrew iPad settings have right-aligned labels and native RTL toggle placement; the English iPhone shows all nine original labels in dark appearance without truncation at the tested size. Screenshot originals and full `.xcresult` bundles remain in the isolated evidence directories on Mac2. Their attachment manifests and AX text are included here. The iPhone screenshot hash inventory is in `publication.json`; the inspected Hebrew workflow screenshot `EF5DE1FC-BED6-43BD-B3CA-4A21C3416F88.png` has SHA256 `aea03ee2a72b2906acf131dfe3286ab507b0e1d43e29940bef52500a85f254b0`.

## Source and installed implementation preservation

The synthetic document is exactly 80 bytes:

```cherri
let settings = {"age": 25, "values": ["first", "second"]}
show(settings["age"])
```

Its SHA256 before and after both cases is `48047a3aa9b1b2b871127890c6f76db6845eb77f281a0dc7dc1a3a1bc9a5b95d`. All three actual compiler actions, including Nothing, remain present. No output-mode or compiler semantics change is part of this scope.

Both runs compared the built binaries with the installed app, including the Debug implementation dylib:

| Binary | Built and installed SHA256 |
| --- | --- |
| `Cherri` | `4776cf7fd454ee4848809af211e68ab38f468d980aae3bb8d5253124efa4d132` |
| `Cherri.debug.dylib` | `e67c59a62098cb52c43086482ee79e3820e0e60f15efc21218713540ccd112b8` |

The approved original f1b7454 compiler framework was reused for UI qualification. The simulator archive is `b9826ea5b504f092af8f0a07f567ab2ce57e96a5000218e5286c92cace329183`; the device archive is `b656d29f649edb830f9085dd6a933d77359400737f9b4e30e20ef131eff7e674`. This is not a new compiler build or qualification of a later compiler revision. Original CodeEditorView `5386056ab53d43363083cb96069715a9608aa048`, SwiftShortcuts `d95c0d5b6efaa5bbab7fc3ab5a8794f897ef384e` and shared presentation `3c8e19cb2c331d0572394fcbd3a1b385dfaaf3a3` remain pinned. Existing dependency/resource preparation and verification were reused.

## Retained failures and review scope

`format-check-01` retains the original failed formatting run and the exact earlier helper. `String.localizedStringWithFormat` grouped a large integer and changed original English labels. The corrected helper uses `String(format:)`; `format-check-03` exercised 13 concrete controls, including 0/1234/4096 counts, actual Hebrew resource lookup and exact authored Unicode. `format-check-02` records a resource preflight refusal before any compilation. Neither earlier result is relabeled as a pass.

`independent-review.original.json` is the peer's unchanged read-only source review. It reviewed the final formatting helper and tables, but an earlier preview-view hash before the inherited collection hit shape and the AX containment line. It explicitly left runtime verification pending. The later original UI receipts, final hash inventory and direct AX attachments provide that separate proof.

## Reproduction and handoff

The opt-in target uses the existing runner and prepared synthetic-document helper. Run only on an allocated simulator after the normal ownership, process, storage and dependency preflight. Do not run this manifest through the ordinary CI scheme without its preparation.

```bash
python3.12 ios/scripts/run_native_workspace_acceptance.py \
  --device CC29AA54-64FB-4838-BCBD-AFDD95237D8D \
  --lane ipad-he-light \
  --manifest NativePreviewControlAcceptance/manifest.json \
  --profile supplementary-preview-controls-ios-debug \
  --output /allocated/new/evidence/path \
  --jobs 1
```

For the English compact case select `iphone-en-dark` and the allocated iPhone. The actual commands, managed paths and arguments used are retained in each receipt. The evidence root on Mac2 is `/Users/m1/builds/cherri-preview-controls-67096aab/evidence/`; source is its sibling `source` directory.

This scope is ready for the primary integration owner. The build/test window and the two allocated simulators were released to the navigation/rich-variable worker after the iPhone run. No main merge, PR, upload or TestFlight action was performed here.

Remaining qualification belongs to primary integration: combined-source acceptance, full existing native inventory, physical devices, older supported runtimes and comprehensive VoiceOver. Structural action-menu interaction was not exercised by this three-action fixture; its static translations were checked through the real Foundation tables and unchanged source guards. These limits do not downgrade the recorded focused passes, and those passes do not establish full-project or release completion.
