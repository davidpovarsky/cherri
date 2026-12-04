# Native Rename dialog localization

**Status: SOURCE_ONLY.** This isolated successor adds three English/Hebrew entries to the native default localization tables. It has an independent source review and exact public-source readback. No Swift compiler, SDK, Foundation bundle lookup, XCTest, native application, visual, RTL or accessibility run was performed for this change.

## Change

The existing native Rename dialog already uses SwiftUI literal localization keys. The two resource files now include:

| Literal key and preserved English value | Hebrew value |
| --- | --- |
| Rename Symbol | שינוי שם המזהה |
| New Name | שם חדש |
| Rename | שינוי שם |

The prior 23 entries and their complete byte prefixes remain unchanged. Each language now has 26 keys. Only `ios/CherriApp/Resources/en.lproj/Localizable.strings` and `ios/CherriApp/Resources/he.lproj/Localizable.strings` change. No Swift, test, project, compiler, catalog or transaction file changes.

The source is `c8662b268262ea24eb9a270d848c33c4c83ed573`, tree `2c18447d1102a74cff1e0daea127d0910bfb857f`, on `supplementary/native-editor-rename-localization-67096aab`. Its exact parent is the completed default-table delivery `aa445220078e01ab662b60d16a244d7f2fcd250c`, based on public `eea0dc214206204fd8efaa25e9a5641b4c4b0043`. This is an isolated source successor, not a claim about the current integrated application.

## Existing consumers and preservation

The three consumers are the `CherriEditorView` alert title, text-field title and Rename button. Apple's documented literal `LocalizedStringKey` initializers use the main bundle and default Localizable table. The [Text localization initializer](https://developer.apple.com/documentation/swiftui/text/init(_:tablename:bundle:comment:)) and [TextField title initializer](https://developer.apple.com/documentation/swiftui/textfield/init(_:text:)) describe that API contract. This establishes the source lookup route; it is not an executed bundle or UI check.

The ordinary `String` value passed as `actionName: "Rename Symbol"` is untouched. Its path through source publication, Workspace, editor session and UndoHistory remains original. Authored identifiers, document text and undo transaction names are not rewritten by these resource additions. The existing Cancel entry from the prior delivery is unchanged.

The relevant `CherriEditorUITests`, `CherriJoinedContractUITests` and `CherriRP40UITests` launch with English language arguments; the joined RP39 relaunch retains those arguments. All English resource values remain exactly equal to the original keys. No assertion, accessibility identifier, fixture or test helper is changed, and those suites were not rerun.

`Clear Document?`, `Clear Document` and its explanatory sentence remain outside this successor. Four Hebrew-capable fixture helpers still depend on English Clear selectors. Build and Options also retain their previously identified owner dependency. Their translation requires the corresponding owner adjustment; this delivery does not claim complete Hebrew coverage.

## Source verification

The independent root source peer `f1a2b63c94341cd0ed944e00b00dd799a18949a724451483780fa2496dfec17e` completed 198 static checks and 79 full reads with no findings. It checked the old prefixes, the three translations, existing literal consumers, unchanged String action-name flow, English selectors, current owner metadata and declared resource inclusion. These are source checks, not executable tests.

The owner separately compared all 9,324 canonical leaf identities and modes, the two changed resource bodies, parent and branch ref. Readback `20ff03bef32f8a1801ade15c86795848ed4abe8f726ca00410188d75815630fb` matched exactly. A bounded set of 47 app Swift bodies, 16 UI-test bodies and the project declaration also remains unchanged. Comparing all tree identities does not mean all inherited blob bodies were materialized or read.

The initial sparse-clone attempt failed before source checkout because an inherited blob body was absent. The original failure is retained; preparation then used authenticated existing public Git objects and exact tree identities. A first static reader rejected the pre-existing one-line block comment in the strings file; its correction changed only the reader. Both resource files stayed frozen. These are preparation/readback failures, not native test results.

## Evidence and integration

The owner sealed and read back 46 private original records plus one inventory, then saved the 47-member archive successfully. Archive SHA256 is `9abdd923dcd44b10a5f6b336045baf001043c3d09e92ebe9b90dd62260eb7222` (3,244,149 bytes). The original pre-upload SAVE_PENDING record remains unchanged; a later provider receipt records successful saving separately. Full raw ownership/provider data, official-document responses, original failures and peer/helper files remain outside the public diff. Canonical readback and archive custody are owner verification, distinct from the independent source review.

An initial Asana claim received a network error and is not represented as successful. The approved source work continued under the recorded coordinator allocation; a later thread read found no matching Rename claim, allowing one accurate final scope handoff rather than repeating the failed write.

Only the two resources and authored delivery summaries are intended for the public branch. This work adds zero test methods and executes zero tests. It neither merges nor releases the application and adds no new acceptance condition. Native qualification remains with the existing integration owner.
