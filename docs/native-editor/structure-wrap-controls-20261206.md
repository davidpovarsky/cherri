# Native structure wrapping controls

The original native preview exposes Wrap in If, Wrap in Repeat and Wrap in Menu for eligible source-mapped actions and closed groups. A SwiftUI form edits the condition, repeat count, prompt, ordered choices and payload branch. Existing source transactions, complete workflow verification and Undo/Redo remain authoritative.

English and Hebrew resources use the original system menus, forms, fields, switches, steppers and toolbar controls. Source is preserved directly.

## Retained component acceptance

The original If/Repeat 28 passing tests and original Menu 28 passing tests are reused. Menu source is df8ab3f16b5e04b341901033bd46737bb523aa51. Its original receipt is91ed2450ee50cde7b83cc4a42b45e1ae9082b1ae79f4f3c225ef64c7eee194f1; recovered-evidence qualification is82c332839a670dc7826b4e762db0db5c0c3eb36abe04dcd7c0fb106af9d77749.

## Actual UI evidence

Xcode27.0/27A266a and the iOS27 simulator ran the original application. Tests type through the native editor and system document browser, compare every UTF-16 unit, compile the authored source and verify one Undo plus Redo.

| New test | Observed result |
| --- | --- |
| testActualRepeatWrapReadsNativeCountAndHistory | PASS,86.825s |
| testActualMenuWrapMovesWholeGroupIntoChosenBranch | PASS,85.589s |
| testActualHebrewMenuWrapPreservesDocumentAndHistory | PASS,124.032s |
| testActualIfWrapPublishesSourceAndSingleUndo | Not accepted; retained failures are being investigated |

Repeat log SHA256:be2b167a37518c9685c535161fbfdde2b263010aa594dd071b36fb0b4f58d449.
Menu/If log SHA256:70971a1b25f86797c8e6dcf4ca56671ced2e683ca4f4113c88c636a17f426aed.
All81 product files and260 source/resource files remained unchanged during these runs.

The first If source mismatch retained if true after the test tapped the center of the native toggle row. The original screen recording still showed its trailing switch on. The revised test targets that control and requires its real accessibility value to change1→0 before applying. Its expected if false source and history assertions remain unchanged.

The incremental build changed two test products and one test source; all40 application files remained byte-identical. A verified174,593-byte delta reused the other products. Its run stopped earlier: the second Wrap in If menu selection after Cancel→Code→Preview left the menu visible and the form absent at the original5-second bound. Original log43fc513e6cc0d4abac109e1db39c255b7fba0244285275568a824a04bcf5306b is retained. This is not a passing If result.

## Scope

The named component and UI outcomes do not establish a physical-device Shortcuts run, all56/179 compiler gates, acceptance of the later combined compiler/editor, signing or distribution. The References interface and newer compiler are qualified separately before full product acceptance.
