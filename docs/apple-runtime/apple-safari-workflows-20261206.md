# Safari tabs, windows and research workflows

This candidate adds 24 named wrappers for the installed Safari App Intents. The native identifiers, parameter order, optionality, output declarations and nine ViewEntity choices come from the installed Safari metadata and retained parameter observations.

**Component qualification:** all 12 focused Go methods passed with 2,028 distinct named passing test identities and 1,544 strict full-tree import cells. Both complete 24-operation CLI workflows compile, and all 16 XML/binary, hybrid/lossless, Legacy/V2 CLI import/recompile variants preserve the complete typed workflow tree. The live catalog has 634 actions: its 610 predecessors and the 610 original generated registry blocks remain exact. Native metadata qualification adds 29 valid, typed-exact states to the 106 retained prior observations. The 13 original helper-route refusals remain recorded. Safari action execution, platform availability outside the observed Mac, integration and overall product acceptance remain separate gates.

## Authoring surface

Each native identifier below has the exact outer prefix `com.apple.Safari.`. A supplied reference retains the original Cherri ActionOutput, ExtensionInput or named Variable carrier; it is not a synthesized Safari entity.

| Cherri API | Native intent | Parameters in native order | Declared native result |
|---|---|---|---|
| `bookmarkSafariTab` | BookmarkTabIntent | tab; optional name | BookmarkEntity |
| `bookmarkSafariURL` | BookmarkURLIntent | url; optional name | BookmarkEntity |
| `closeSafariTab` | CloseTab | target | None |
| `closeSafariView` | CloseView | target | None |
| `closeSafariWindows` | CloseWindowsIntent | target | None |
| `addSafariBookmark` | CreateNewBookmark | optional name | None |
| `createSafariTab` | CreateNewTab | none | TabEntity |
| `createSafariTabGroup` | CreateNewTabGroup | optional contents; optional name | TabGroupEntity |
| `createSafariWindow` | CreateNewWindow | isPrivate | WindowEntity |
| `createSafariReadingListItem` | CreateReadingListItem | optional name; optional title; url | ReadingListItemEntity |
| `deleteSafariBookmarks` | DeleteBookmarks | entities | None |
| `deleteSafariTabGroups` | DeleteTabGroups | entities | None |
| `findInSafariPage` | FindOnPage | searchPhrase; tab | None |
| `loadURLInSafariTab` | LoadURLInTab | url; tab | None |
| `moveSafariTabsToGroup` | MoveTabsToTabGroup | entities; container | None |
| `moveSafariTabsToWindow` | MoveTabsToWindowIntent | entities; container | None |
| `openSafariBookmark` | OpenBookmark | target | None |
| `openSafariReadingListItem` | OpenReadingListItem | target | None |
| `openSafariTab` | OpenTab | target | None |
| `openSafariTabGroup` | OpenTabGroup | target | None |
| `openSafariView` | OpenView | target | None |
| `searchSafariWebsite` | QuickWebsiteSearchIntent | term; website | None |
| `searchSafariTabs` | SearchTabs | criteria | None |
| `showSafariWindow` | ShowWindowIntent | target | None |

`SearchTabs` declares no result. Its wrapper must not invent a tab-query output. `CreateNewBookmark` likewise declares no result, even though the separate BookmarkTabIntent and BookmarkURLIntent return BookmarkEntity.

The original metadata for `CreateNewTabGroup.contents` declares an array whose members can be TabEntity or URL. This candidate does not manufacture either member type or a nonempty entity array. A real earlier native output or a supplied native value remains the reference source.

The existing `addToReadingList`, `getCurrentURL`, `getWebPageDetail`, `getWebpageContents`, `runJavaScriptOnWebpage`, `searchWeb` and `showWebpage` APIs remain in their original definitions. Parent catalog/schema preservation is a required component gate.

## Original evidence

The observed source is Safari 27.0, build 22625.1.29.11.27, on the qualified macOS host. The installed SafariSwift `extract.actionsdata` SHA-256 is `c939300a2d613fd94b0ecfbd6c06f38f9557ad7f4124bb895f41e7fbb5fed635`. The API profile is bounded to the 24 discoverable original IDs without a required capability or an explicit macOS wildcard obsoletion. No iOS runtime conclusion follows from these Mac observations.

The first native phase used the original metadata reader and made 24 explicitly local metadata descriptor requests. It returned 24 descriptors, 33 helpers and 26 scalar states: eight text states and eighteen View choice states. Those observations prove construction and serialization. Native validity was not queried in that phase.

The View domain is the exact observed domain:

`bookmarks`, `history`, `readingList`, `sharedWithYou`, `sidebar`, `startPage`, `tabOverview`, `localTabGroup`, `privateTabGroup`.

Each scalar View choice was serialized by Apple as an object with exactly `identifier` and `value`, both containing that choice. This wrapper is not interchangeable with a scalar string or an arbitrary entity dictionary.

The second finite phase decoded only the already captured metadata and used the original parameter-state routes. It requested no descriptors, user data, possible values, native entities or actions. Its 119 attempts produced the following result:

| Field profile | Attempts | Constructed, native-valid and typed-exact |
|---|---:|---:|
| Entity references | 36 | 36 |
| Text references and new literals | 26 | 26 |
| URL references and plain helper samples | 15 | 9 |
| View references and prior-wrapper inverses | 8 | 6 |
| Array references and explicit empty arrays | 24 | 24 |
| Boolean references and literals | 5 | 5 |
| Search criteria attachment/helper samples | 5 | 0 |
| **Total** | **119** | **106** |

The thirteen refused routes are retained unchanged. Six URL strings produced no state through the helper's link-value conversion. The two previously observed View wrappers did not construct through the separate generic inverse route. Five criteria attachment/helper inputs also produced no state. These results do not establish platform unavailability.

The third phase executed the original fixed payload once on 2026-12-06 at 17:04 UTC. All eleven new whole-field URL/criteria states and eighteen first View forward-state validity observations constructed successfully, passed Apple's native validity check and preserved the expected typed serialization. The URL fields use `WFURLStringParameterState`; SearchTabs criteria uses `WFVariableStringParameterState`, including text-token references. The View choices use `WFLinkDynamicOptionSubstitutableState`. These 29 successful observations qualify the alternate, original native routes; they do not change the thirteen refused results or replay the previous 106 accepted identities.

The original two CLI baseline calls reused the accepted previous compiler. Both Legacy and V2 failed at the first new `createSafariTab` call and produced no shortcut. This proves two missing workflow entry points. It is not a claim that 24 separate baseline leaf tests ran.

## Preservation and acceptance boundaries

The implementation uses the existing canonical action definitions, AppIntentDescriptor policy, parameter encoders, generated schema and strict import verifier. Unknown native fields, descriptors, opaque View values and unsupported carrier shapes must retain exact import through the original raw fallback. No alternate compiler or serializer is introduced.

The native states contain synthetic reference tokens used only to inspect carrier behavior. Product fixtures must independently prove actual earlier producer UUID relationships in complete compiled graphs. A syntactically valid reference does not prove that its runtime value is the required native Safari entity.

Omission, explicit nil, explicit empty arrays and Boolean false remain distinct. Optional values do not acquire invented defaults. OpenWhenRun is not part of these 33 named fields; native imports preserve it through the existing provenance/fallback behavior.

This work does not run Safari, read browser history or account data, navigate, create/delete bookmarks, enumerate tabs, request native entities, sign shortcuts or deploy the product. Those runtime and release gates remain separate from this component's authoring/serialization/import qualification.

## Parameter forms

| Profile | Native fields | Qualified authored values | Reference encoding |
|---|---:|---|---|
| Entity | 12 | Supplied reference | `WFTextTokenAttachment` |
| Entity array | 6 | Supplied reference or explicit empty array | `WFTextTokenAttachment` |
| Text | 8 | Original text or supplied reference | `WFTextTokenString` |
| URL | 3 | Original URL text, including empty text, or supplied reference | `WFTextTokenString` |
| View | 2 | One of the nine observed choices or supplied reference | `WFTextTokenAttachment` |
| Boolean | 1 | Boolean literal or supplied reference | `WFTextTokenAttachment` |
| Search criteria | 1 | Original text or supplied reference | `WFTextTokenString` |

The three observed reference kinds are ActionOutput, ExtensionInput and named Variable. Other reference kinds remain rejected. Entity and entity-array fields are checked before both Legacy and V2 can promote an ordinary literal into a Text/List producer. Text search is not treated as an entity query or a fabricated predicate structure.

The complete workflows supply 32 of the 33 field positions, omitting the optional reading-list name explicitly with nil. Each has six named native outputs and 22 verified edges to actual earlier producers. The original Legacy graph has 25 actions; V2 has 26 because it retains its ordinary trailing Nothing action. All full-tree import comparisons preserve that difference.

## Component evidence and retained failures

The original compiler and original schema generator produced the candidate. The Linux execution closure initially omitted the already existing native parameter-encoding input; this changed 449 predecessor registry evidence blocks. Restoring the exact captured input and regenerating proved all 610 prior blocks byte-for-byte unchanged, while the 24 new blocks stayed identical.

The first full scoped Go attempt exposed twelve V2 entity-field literal-promotion failures and reached its aggregate controller limit after 1,749 passing events. That attempt is retained as a failure and is not added to the final count. The scoped V2 guard repairs the actual boundary; the final corrected-source run passed 2,028 named identities, with no failures or skips. Its three independent bounded groups retain the complete original assertions.

The first CLI validator correctly compiled the Legacy workflow but counted six legitimate CustomOutputName metadata entries as authored fields. The corrected validator checks each exact source output label separately, reuses the successful original Legacy artifact and compiler, and completes V2 plus all sixteen full-workflow round trips. No successful Legacy compile was replayed.

## Retained checkpoints

- First native metadata receipt: `4d7c8929250449eb593f33be2910df9951ff8203a4048f6536ff8031dffe4f49`.
- First native metadata result: `89a88eb1109a628a5412058944da33c6fac0cad9b65687402a52d7eadc8ee922`.
- Second native phase receipt: `19616748bf0c7213fb6a42c994036298fcbc523aa327d10d64921fb3c998a4bd`.
- Second native original output: `38b8c0009caf07b8b57e1955132810d330b72421e6bcc7834a849e91160ee54e`.
- Independent state accounting: `3b68a2e5822ab50bc1c5c20e27f2355bb3607214efbb51c2fe7dd8a0fcd8d125`.
- Third native phase receipt: `70682ca41ff1f74a869c3e1f1790a822f4ef78f15eb6c9ba7324a242eca1c6b4`.
- Third native original output: `9e0558328049fc86d4296e4a822eb4e92cba52f99c77f340665c8b783f659403`.
- Final corrected-source Go receipt: `fca1d861dbeb9ba879d0933526da4b2688285545d8d298e4a819c8154a329254`.
- Final complete CLI receipt: `db83a0f7cfc1f01f8fa15117a0ec52218f2282fbc5146fd13fdaeb1396321aee`.
- Original missing-API CLI receipt: `7cad67502af8c515a0afe6e6ab945f25f745f02c970f2fe797a2cc20023ad491`.

Original controller preparation defects and their zero-call receipts remain in the private evidence record. They are not reclassified as compiler failures or native-state results.

## Machine-readable delivery

- [Qualified source and acceptance receipt](safari-workflows-20261206/qualification.json).
- [Compressed exact passing test identity index](safari-workflows-20261206/test-identities.json.gz).
- [Thirteen retained route refusals and separately qualified replacements](safari-workflows-20261206/route-resolutions.json).
- [Independent source and retained-output review](safari-workflows-20261206/independent-review.json).
- [Recorded upstream baseline absence](safari-workflows-20261206/upstream-baseline-absence.json).
- [Current catalog comparison against frozen Apple source populations](catalog-reconciliation-20261206/README.md).

The independent review verified the final implementation and all retained compiler/CLI outputs without additional executions. Native phase03 has its own historical source manifest; the later compiler repair and documentation changes are bound by the separate final Go/CLI source pins. Historical native probe inputs and original failed receipts remain retained.
