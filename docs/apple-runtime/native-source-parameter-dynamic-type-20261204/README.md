# Source parameter previews at accessibility text sizes

Status: **SOURCE_ONLY**. This component changes one existing SwiftUI file. No Swift compilation, SDK typecheck, XCTest method, native UI, VoiceOver or visual qualification was executed for this change.

## User-visible change

The source parameter browser and its nested expression view both presented a verbatim source/value preview with an unconditional two-line limit. The source change reads the current Dynamic Type size in each existing view and removes that line limit in accessibility size categories.

| Existing preview | Non-accessibility text sizes | Accessibility text sizes |
| --- | --- | --- |
| Source parameter row expression | Two lines | No explicit line-count limit (`nil`) |
| Nested expression value | Two lines | No explicit line-count limit (`nil`) |

The complete diff consists of two environment readers and two conditional `lineLimit` expressions in `ios/CherriApp/Preview/NativeSourceParameterBrowser.swift`. Removing those four deltas reconstructs the original file byte for byte. Verbatim source text, the local left-to-right code direction, full accessibility labels and hints, field identifiers, navigation, validation, edit handlers and source ranges retain their original bytes. No tests or localization resources were changed.

This addresses the explicit line cap found in the source. There was no native baseline screenshot or observed clipping measurement. The source review does not establish final row geometry, on-screen visibility, scroll behavior or VoiceOver behavior at an accessibility size.

## Exact source and integration scope

The isolated branch starts at `67a4d4e4f3c46d91a31d214008469ccb4b721e90`. Its original browser file is byte-identical to the same file in the separately inspected current public source `48fdd93b6843fad6c8045b6cffe7fc10e0525d78`. This comparison is for that file; the isolated branch does not replace or qualify the current primary application's complete composition.

The source implementation is `2b30f7704a5dcf637c2f87bb5e00b0350d38a5fd`, tree `91fe0ca98c7b4363261c01856137cb2f6eb23ba2`. The changed file has SHA-256 `42b554bc85fb2e480de90f514a11b5483b2df0280e3c62c6f0cbfdfa21d6c268` and Git blob `958337a5d05bd0c414ccf763063f69cdeb43a537`; its preimage has SHA-256 `7be886fa45fa2bc745c831ee8e111172de9282a38b32cfb3ce7a948f538f9189`.

The actual current native, editor-localization and array-integration workset manifests were read before the scoped claim. None included this file. Active default localization tables, editor transactions, the native preview renderer, documentation view and primary integration worksets were left untouched. Runtime adoption remains with the existing native integration owner; this component introduces no additional global waiting condition.

## Source verification

The owner performed 85 static byte, identity and selector-source checks, with 72 materialized body bindings and all 9,332 baseline/candidate leaf identities. These are source inspection counts, not executed product tests. The independent source peer performed 104 checks over 90 retained records, confirmed the complete inverse and the same 72 bodies/9,332 identities, and reported no findings. The identities cover path, mode and Git object identity; neither review claims to have materialized all 9,332 blob bodies.

The original English and Hebrew source parameter UI test files were read and remain byte-exact. Their field selection uses unchanged complete accessibility labels and identifiers. They were not executed, and the source comparison does not certify a Dynamic Type layout result.

Apple's original documentation confirms that `dynamicTypeSize` reads the current environment size, `isAccessibilitySize` identifies accessibility categories, and the optional `EnvironmentValues.lineLimit` uses `nil` for no line-count limit. The source uses the same conditional pattern already present in the inspected current action palette; that palette was not edited.

- [Dynamic Type environment value](https://developer.apple.com/documentation/swiftui/environmentvalues/dynamictypesize)
- [Accessibility-size classification](https://developer.apple.com/documentation/swiftui/dynamictypesize/isaccessibilitysize)
- [Optional line limit](https://developer.apple.com/documentation/swiftui/environmentvalues/linelimit)

## Publication and retained evidence

The owner classified the one public source file before creating remote Git objects, then independently read back the implementation's parent, branch, all 9,332 leaf identities and the complete changed file. The exact canonical commit was imported locally only after its raw Git hash matched. These publication checks are owner verification, separate from the independent source peer.

The original intake, source preimage, preparation, static checks, full peer/helper and review-construction failure, publication responses and readbacks are retained in a private archive. The owner verified all 60 archive members, including its inventory, and received a successful durable-save acknowledgement. The original pre-upload seal still records that saving was pending; the later successful acknowledgement is separate. No raw ownership records, review artifacts, archive, private paths or provider identifiers are published here.

The original intake reader error, independent review hunk-count error and first absent-branch update rejection remain preserved with their actual scopes. The branch was subsequently created through the dedicated branch-creation operation. None of these were product or native test failures.

Only the Swift source and these two authored summaries are proposed for publication. This record supplies no native visual, accessibility, combined-application, compiler-semantic, signing, release or deployment acceptance.
