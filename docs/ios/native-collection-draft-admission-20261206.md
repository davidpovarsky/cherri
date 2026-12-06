# Native collection draft admission

The Add Item and Remove item controls now verify that their rendered collection snapshot still matches the live expression draft byte for byte. The existing collection adapter continues to own the source ranges and literal edits. A stale control raises the existing stale-source error before the Browser assigns a replacement draft.

This closes a source-level data-loss path: a control captured from an older render could previously build its result from that older expression after the current draft changed. The original collection code preserves formatting, comments, literal keys and nested values. The new admission does not reparse, normalize or substitute the newer draft, and it does not change compiler validation or the final document transaction.

## Scope

The production change consists of `NativeSourceCollection.checked(against:)` and its use at the existing Add Item and Remove item call sites. Exact UTF-8 equality is intentional: canonically equivalent Swift Strings may still have different authored bytes and byte offsets. The existing child editor, compiler, source map, document publication, Undo/Redo and native presentation remain on their original paths.

## Recovery provenance

This completes the intent of the unpublished supplementary collection-draft proposal based on `fc7953a3bb5af4b4c6f1de449522d5202bbbf981`. Its retained record identifies Browser `b72f0cb0`, ExpressionIndex `c14ca757`, test source `bf2f8dda` and source freeze `af48dc2b`. The proposed file bodies and seven historical Foundation controls were not recovered. Those seven controls remain **UNRECOVERED / NOT_RUN** and receive no acceptance credit.

The current implementation is an isolated successor of `9ae5578db47d9360b06ca46f1bf54b24acee20d3`. It uses the durable original Browser and Collection implementation. Historical workspaces and any later recovered source remain separate and preserved.

## New qualification controls

`NativeSourceCollectionDraftAdmissionTests` contains eight newly authored XCTest methods. They cover edited content, shifted rows, repeated Add/Remove callbacks, refresh after rejection, canonically equivalent Unicode, changed trivia and line endings, a changed collection kind or incomplete expression, and successful literal editing on exact current snapshots. The fixtures include Hebrew, emoji, nested values and dictionary key collisions. They do not represent the missing historical tests.

The additive `project-native-collection-draft-acceptance.yml` exposes `CherriCollectionDraftAcceptance` and builds the original application plus only the new `CherriCollectionDraftTests` test bundle. It reuses the original dependency and compiler inputs and does not require a new Go/CABI build.

At source publication these eight methods are **NOT_RUN**. Source inspection confirms both actual Browser controls call the new guard and all pre-existing tests are unchanged. This is not a claim of observed UIKit callback ordering, real device acceptance, or full collection-editor acceptance. Runtime receipts will be recorded separately after the bounded first execution.
