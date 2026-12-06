# Original Shortcuts workflow authoring — 6 December 2026

This family adds seven natural compiler callables from the installed Shortcuts 10.0 (build 5037.0.17) metadata. The original file contains 15 records; only the seven previously missing discoverable actions below are added. Existing Generate, Stop and Delete declarations and their admitted reference contracts remain unchanged.

## Original source

The original Apple `extract.actionsdata` is 46,157 bytes, SHA-256 `1d65edcfc9ce1dc3cc8a2cb6e97d81778a94435186520ecf33d4f01832a0dc97`. The app Info.plist identifies `com.apple.shortcuts`, version 10.0, build 5037.0.17 and app minimum system 27.0. That app minimum is not assigned to every action. All seven selected records are discoverable, are not assistant-only, and have no required capability list.

## Canonical contracts

| Callable | Original intent | Parameters in original order | Declared output |
| --- | --- | --- | --- |
| `addShortcutToHomeScreen` | `AddShortcutToHomeScreenAction` | `shortcut` WFWorkflowReference; required `title` text; optional `image` file (JPEG/PNG) | none |
| `changeShortcutIcon` | `ChangeShortcutIconAction` | `shortcut` WFWorkflowReference | none |
| `getShortcutAttribute` | `GetShortcutAttributesAction` | `attribute` ShortcutAttribute; `shortcut` WFWorkflowReference | Boolean |
| `moveShortcutsToFolder` | `MoveShortcutToFolderAction` | `shortcuts` array of WFWorkflowReference; `folder` RootNavigationDestination | none |
| `openShortcutsFolder` | `OpenNavigationDestinationAction` | `target` RootNavigationDestination | none |
| `renameShortcut` | `RenameShortcutAction` | `shortcut` WFWorkflowReference; `name` text | WFWorkflowReference |
| `setShortcutAttribute` | `SetShortcutAttributesAction` | `operation` SetShortcutAttributesOperation; `attribute` ShortcutAttribute; `shortcut` WFWorkflowReference; `state` Boolean | none |

The Add-to-Home-Screen title is required in the actual parameter contract, although its display description says optional and its UI default is empty. The compiler requires an explicit title, including an explicit empty string. The Set operation and Boolean state are also required, even though Apple supplies UI defaults and the toggle summary hides state. Only image is optional; omitting it or passing nil preserves absence. The icon action exposes no icon or color parameters: its original behavior opens Apple's icon editor.

Nine original shortcut/folder/file positions require qualified supplied references before ordinary literal promotion. The shortcuts array also accepts the explicitly observed empty array. Names, UUID-looking text, fabricated dictionaries and populated literal arrays do not become entities. ActionOutput, ExtensionInput and Variable carriers are observed as valid native parameter states; that does not prove that an actual supplied runtime entity is compatible.

Original enum identifiers remain unchanged:

- ShortcutAttribute: `receivesInputFromSearch`, `showInShareSheet`, `showOnWatch`, `pinInMenuBar`, `onScreenContent`, `quickActions`, `allowWhenLocked`.
- SetShortcutAttributesOperation: `turn`, `toggle`.

## Platform boundary

Apple introduces AddShortcutToHomeScreenAction in iOS 18 and explicitly obsoletes it on macOS, watchOS, tvOS and visionOS. The existing canonical platform bounds retain the iOS18 minimum and macOS exclusion; an exact-action analyzer check rejects the additional explicit watchOS/tvOS/visionOS targets, including mixed target lists. The other six actions have only the original wildcard introduction annotation; no numeric minimum is invented.

## Native metadata scope

The first finite original helper cohort inspected seven original descriptors, 15 helpers and 68 synthetic states. Fifty-two states were native-valid and serialized exactly: 45 reference states, four empty/Unicode text states, one empty array and two Boolean states. Sixteen static-enum cases serialized but were refused by the original unbound enum helpers; they remain a separate open context gate. The raw initial observations are retained without rewriting refusals as successes.

This probe did not enumerate user shortcuts/folders, query entity options, launch the Shortcuts app, mutate user data or execute an action/provider. An already-running Shortcuts process was preserved before and after the read-only helper invocation. The initial app-absence scheduling stop happened before any native invocation and is retained separately.

The installed full-file LNBundleMetadata initializer was subsequently inspected without constructing additional parameter states. It decoded the exact 15 actions and two enums, but all three target helpers still lacked enum metadata. This does not close the 16 missing native enum states.

## Compiler and consumers

Both frontends share the existing action map, original app-intent/UUID helpers, canonical generated registry and action reference. Enum references use the existing native text-attachment codec and natural importer. No parallel engine or Pure modification is introduced.

The current candidate catalog is 674 callables. All 667 earlier complete catalog objects and complete generated schema blocks are unchanged. The candidate is separate from canonical634 native product acceptance and the earlier Preview651/Freeform667 cohorts.

Qualification uses the original strict whole-typed-root XML/binary importer/comparators, original per-entry catalog and parameter executor, direct cold-factory identity checks, platform rejections, invalid entity/reference forms, classic semantic decompilation and complete CLI workflows with earlier producer edges. Actual pass counts and immutable source receipts are recorded in the final delivery proof; no passing result is asserted here before execution. Original C0 native/runtime gates remain NEEDS_EVIDENCE/BLOCKED_DEVICE until separately observed.
