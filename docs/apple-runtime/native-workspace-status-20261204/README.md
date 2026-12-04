# Hebrew native compilation status

The native compilation status now uses dedicated English and Hebrew resources. In Hebrew it displays `ההידור הושלם`, `פעולה` and `פעולות`; English output remains unchanged. The status still counts the actual `WFWorkflowActions` array, including generated Nothing actions, and retains the compiler's mode token with its existing uppercasing. Invalid plist data never receives an invented action count.

Implementation: `2a95615c676bf09c81cfbde8705705b9ce48e84c`, tree `a9421940c168ae6ab71781db4a54666d175abb44`, parent `06bc39dd245e7fafb4f641d6eb8035bec01b23cb`, branch `supplementary/native-workspace-status-67096aab`.

## Changes

The implementation changes five files: the existing `CherriWorkspaceStatus` helper, the dedicated `WorkspaceStatus.strings` table in `en.lproj` and `he.lproj`, the existing status tests, and five new localization tests. The action-count implementation is byte-identical to the original. The helper accepts an optional bundle for deterministic resource testing; existing application calls keep using `Bundle.main`. The original mode and decimal count are interpolated directly, so localization cannot add thousands grouping or reinterpret formatting characters in an authored mode token.

Source review found that the two original English assertions implicitly depended on the host's language. They now require the actual English resource bundle through `XCTUnwrap` and pass it explicitly. Their method identities, original inputs, expected strings and action-count assertions are unchanged; a missing resource bundle fails the tests. Their source bodies are therefore intentionally no longer byte-identical. No global app or host-language override was introduced.

## Actual focused qualification

One qualification ran on **2026-12-04 from 11:42:16.526904 to 11:42:27.012432 UTC**. It passed all **seven real Foundation XCTest methods**, with zero failures and zero skips. The five new methods cover both real language bundles, counts 0/1/2/1000, actual Nothing rows, malformed/missing action arrays, exact uppercase mode/Unicode bytes and the original English fallback when the table is absent.

- `CherriWorkspaceStatusTests/testCountsActualNativeActionsIncludingGeneratedNothing`
- `CherriWorkspaceStatusTests/testMalformedPlistDoesNotInventCount`
- `CherriWorkspaceStatusLocalizationTests/testActualEnglishResourceKeepsOriginalCountFormatting`
- `CherriWorkspaceStatusLocalizationTests/testActualHebrewResourceUsesRealCountsIncludingNothing`
- `CherriWorkspaceStatusLocalizationTests/testMalformedPlistDoesNotInventLocalizedCount`
- `CherriWorkspaceStatusLocalizationTests/testMissingLocalizedTableRetainsOriginalEnglishFallback`
- `CherriWorkspaceStatusLocalizationTests/testModeTokenRetainsOriginalUppercaseAndExactUnicodeBytes`

The original complete helper also passed an **iOS 17 deployment-target typecheck using the installed iPhoneSimulator 27.0 SDK**. The actual toolchain was Xcode 27.0 build 27A266a and Swift 6.4. The Foundation tests linked the installed original XCTest framework and Swift support library. Their only standalone compilation projection removes the single `@testable import Cherri` line from each of the two test files; no test method or assertion is substituted.

Both actual resource tables passed `plutil`, were copied byte for byte into the proof bundle and were loaded explicitly by the tests. The proof's preferred main-bundle localizations were `en,en`; this is not a rendered Hebrew-host application test. Nine recorded content inputs stayed byte-identical before and after execution. The independent reviewer read 44 original text files, all 22 command streams, seven exact start/pass identities, both import projections and real resource copies. No additional execution was needed for the review.

## Evidence

The original qualification receipt SHA-256 is `f78f4462208dd82fc32ec54be2e06467de9653090c1ce7e33fc7494ce0c520d1`. The source, driver, locale-delta and execution reviews are bound by exact hashes in `summary.json`. All five published source files, the branch, its parent and the complete 8,774-leaf implementation tree were read back and matched the tested inputs.

Original operational failures remain preserved: a read-only process-capacity refusal occurred before staging, a local preparation assertion occurred before any execution, and an oversized local tree-read response was refused before a complete bounded readback succeeded. These are separate from the one successful qualification. Original receipts were not restamped with the later publication commit.

The private archive contains 46 original evidence/review files plus its inventory, 47 members in total, all read back byte for byte. Its SHA-256 is `670312dfb4b996c798b354822759faf163d787c9b3401c98c43a52f15fe7822e`; it was saved durably. Repository-backed source copies and reproducible test projections are represented by their original hashes rather than duplicated in that archive. The executable remains on the Mac, bound by producer and current owner hashes; the independent reviewer did not read Mach-O bytes. This evidence child publishes only this README and `summary.json`, with no raw host logs, private paths, archives or binaries.

## Scope

This delivery establishes helper/resource behavior and SDK compatibility. It does not claim a Cherri app build, rendered SwiftUI, iPhone/iPad interaction, RTL layout, VoiceOver, native app locale selection, compiler acceptance or TestFlight distribution. It changes no WorkspaceView, Session, CodeEditorView, Palette, compiler semantics, outputMode or Nothing behavior. No Mac2 build/UI work or rerun of existing native suites was performed. Primary integration retains adoption, final native gates and release ownership; this successor adds no new waiting condition to S.
