# Native workspace default-table localization

## Source change

The native workspace uses SwiftUI literal titles for several controls and status messages. The public base has dedicated localization tables for other components, but no default `Localizable.strings` table. This change adds English and Hebrew default tables with 23 matching keys so those existing literal lookups have Hebrew resource values.

The two product files are:

- `ios/CherriApp/Resources/en.lproj/Localizable.strings`
- `ios/CherriApp/Resources/he.lproj/Localizable.strings`

Every English value is byte-for-byte equal to its original English key. The Hebrew entries cover the workspace picker title, signing and sharing, source undo/redo titles, documentation and import menu items, source language and formatting controls, live preview, signing confirmation, and the empty, busy and ready states.

The 23 keys map to 25 existing default-table call sites. `Cancel` is deliberately shared by the signing alert and the editor's Rename Symbol and Clear Document alerts. These two editor consumers are included in the scope assessment even though no editor source is edited. Dedicated-table lookups and ordinary dynamic `String` values retain their current behavior.

## Compatibility and deferred labels

`Build` and `Options` are absent from these tables. Four existing Hebrew-capable UI helpers use those English labels when native toolbar overflow omits the accessibility identifier:

- `NativeWorkspaceLayoutUITests.swift`
- `NativePreviewControlLocalizationUITests.swift`
- `NativeSourceParameterLocalizationUITests.swift`
- `NativeRichVariableLocalizationUITests.swift`

Their active owner has been notified of the dependency. A later translation of those two labels needs a coordinated locale-aware fallback in the existing tests. This change does not edit any helper, deadline, assertion or accessibility identifier.

The original tests that select `Format Source`, the signing confirmation or `Cancel` explicitly launch with English. Their selected values remain identical in the new English table. All 16 current public UI test source bodies also match the saved current-owner body and fixture maps; that is a metadata/source comparison, not a test replay.

`V2` and `Legacy` remain source mode tokens. Dynamic compiler diagnostics, build-outcome strings, document/source text and existing named localization tables are unchanged. This is an incremental translation; it does not complete the entire Hebrew interface.

## Verification and limits

**SOURCE_ONLY.** No new test methods were authored. No Swift compilation, Foundation bundle lookup, SDK typecheck, XCTest, simulator, physical device, visual, bidirectional-text or accessibility qualification was executed for this change. The existing native integration owner retains that qualification; this branch creates no new release gate.

Static checks parsed the two UTF-8 key/value tables, checked 23 unique matching keys and exact English values, bound all 25 consumer lines and the locale-sensitive selectors, and confirmed that the existing `CherriApp` project source entry includes the locale resource parent. This is source-level resource inclusion, not a generated-project or installed-bundle result.

All 9,320 inherited tree paths, modes and Git object identities are preserved. Only two resource leaves are added, producing a 9,322-leaf implementation tree. The owner separately read all 47 app Swift bodies, 16 UI test Swift bodies and the project file from the public base and matched them exactly. This is not a claim that every inherited blob body was read.

The initial static check's ordinary Git tree write failed because inherited blob bodies are intentionally absent from the sparse checkout. The original failed receipt and a separate Git diagnostic were retained. After full inherited identity and new-file byte checks, sparse tree construction used `--missing-ok`; the product files were unchanged. No native result was produced or relabeled by that correction.

Independent source review: `ef613566588c345521b7e8d24161a47d40cc383c89048fc0e7dd1a02d60c9908`. The peer's exact scope and the owner's publication/custody checks are recorded separately in `summary.json`.

## Publication

Base: `eea0dc214206204fd8efaa25e9a5641b4c4b0043`.

Implementation: `26331407128d1e40a2c9b6a783683eaa99aa41af`, tree `2a1b957c19d7f636ba3485159012ee4b07d2ff16`.

The owner verified the canonical implementation tree, its parent/ref and both resource bodies after publication. Raw ownership records, provider responses, static-check receipts and reviewer artifacts are preserved privately. Only the two resource files and these two authored summaries are added to the public branch. Private custody is an owner verification and is not attributed to a reviewer who did not repeat it.

## API references

- [SwiftUI Text localization initializer](https://developer.apple.com/documentation/swiftui/text/init(_:tablename:bundle:comment:))
- [LocalizedStringKey](https://developer.apple.com/documentation/swiftui/localizedstringkey)

Apple documents literal-key localization and the default `Localizable` table/main-bundle lookup. Those API contracts support the source change; they do not substitute for the pending native integration check.
