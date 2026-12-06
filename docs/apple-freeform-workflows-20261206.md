# Original Apple Freeform board workflows

This family adds source authoring and exact native import for 16 discoverable
Freeform App Intents and 30 original parameter positions. It extends the existing
canonical Cherri compiler, registry, Legacy/V2 paths and import pipeline. The
candidate catalog contains 667 entries; its 651 predecessor catalog objects and
complete generated schema blocks are unchanged.

**Runtime availability remains conditional.** Fourteen modern actions require
Apple's original `FeatureFlag` capability `Freeform/AppIntents=true`. The compiler
does not enable, alter or prove that capability. Two deprecated legacy intents
are explicitly introduced in iOS 17.0 and obsoleted on macOS. The eight remaining
installed action records are assistant-only or internal and are not registered.

## Original source and observed scope

The original installed source was read on 6 December 2026 from Freeform 5.0,
build 656.1.2, bundle `com.apple.freeform`. The app Info.plist lists minimum system
27.0; that app-level field is not treated as an introduction version for every
action or another platform.

- Original `extract.actionsdata`: 86,800 bytes,
  SHA256 `c9e7c5ee7eb6b5a8b312a2e7233683ca0c2f0011b8727980865b0ef9b8dfe359`.
- Original Info.plist SHA256:
  `756b10d35bd8a3e8a09076ad3740f869e496736aaa653b5f08c4051d602751d1`.
- Original native descriptor/parameter observations:
  SHA256 `7ba112dcc4858ba62473495d6f88d18015b0af302742fc5b87155eceb378ca0d`.

The single finite native producer obtained 16 original local descriptors and
30 parameter helpers, then constructed 135 synthetic parameter states:
116 validated and 19 static-enum cases were refused by their incomplete helper
context. The 116 comprise 90 reference states and 26 literal/empty-array/Shape
states. No user board, content or entity/options query, app launch, feature-flag
change, provider execution, simulator, signing or runtime action occurred.

Every observed descriptor has the exact native bundle/intent identity, the
original name `Freeform`, and Apple's observed placeholder TeamIdentifier
`0000000000`. No installation flag or invented descriptor member is added.

## Canonical action surface

`?` denotes an original optional field. Every name and field below is generated
into the shared machine-readable catalog and language schema; consumers should
use those artifacts rather than duplicate this table.

| Callable | Original intent | Parameters in original order | Original output | Availability/deprecation boundary |
|---|---|---|---|---|
| `addFreeformItem` | `CRLAddItemToBoardIntent` | target, itemType?, text?, mediaItems, url? | CRLBoardEntity | Requires Freeform/AppIntents feature capability |
| `addFreeformStickyNote` | `CRLAddStickyNoteToBoardIntent` | board, string? | CRLBoardEntity | Requires Freeform/AppIntents feature capability; deprecated in favor of CRLAddItemToBoardIntent |
| `addFreeformText` | `CRLAddTextToBoardIntent` | board, string? | CRLBoardEntity | Requires Freeform/AppIntents feature capability; deprecated in favor of CRLAddItemToBoardIntent |
| `setFreeformDotGrid` | `CRLChangeBoardCanvasGridIntent` | entity, operation | CRLBoardEntity | Requires Freeform/AppIntents feature capability |
| `setFreeformObjectConnectors` | `CRLChangeBoardObjectConnectorsIntent` | entity, operation | CRLBoardEntity | Requires Freeform/AppIntents feature capability |
| `makeFreeformBoard` | `CRLCreateBoardIntent` | title? | CRLBoardEntity | Requires Freeform/AppIntents feature capability |
| `deleteFreeformBoards` | `CRLDeleteBoardIntent` | entities | No declared output | Requires Freeform/AppIntents feature capability |
| `setFreeformFavorite` | `CRLFavoriteBoardIntent_v2` | entity, operation | No declared output | Requires Freeform/AppIntents feature capability |
| `addFreeformFiles` | `CRLInsertFilesToBoardIntent` | board, files | CRLBoardEntity | Requires Freeform/AppIntents feature capability |
| `addFreeformPhotos` | `CRLInsertPhotosToBoardIntent` | board, images | CRLBoardEntity | Requires Freeform/AppIntents feature capability |
| `addFreeformShape` | `CRLInsertShapeToBoardIntent` | board, shapes, string? | CRLBoardEntity | Requires Freeform/AppIntents feature capability; deprecated in favor of CRLAddItemToBoardIntent |
| `addFreeformURL` | `CRLInsertURLToBoardIntent` | board, url | CRLBoardEntity | Requires Freeform/AppIntents feature capability; deprecated in favor of CRLAddItemToBoardIntent |
| `openFreeformBoard` | `CRLOpenBoardIntent` | target | No declared output | Requires Freeform/AppIntents feature capability |
| `updateFreeformBoard` | `CRLUpdateBoardIntent` | target, title? | CRLBoardEntity | Requires Freeform/AppIntents feature capability |
| `makeFreeformBoardIOS` | `CRLiOSCreateBoardIntent` | none | No declared output | Deprecated iOS17; macOS obsolete |
| `openFreeformBoardIOS` | `CRLiOSOpenBoardIntent` | board | No declared output | Deprecated iOS17; macOS obsolete |

The four deprecated modern content aliases retain their original identifiers,
field names and semantics. They are not silently rewritten into the newer
AddItem intent. The two iOS legacy operations have no declared output even
though their names resemble modern operations.

## Parameter contracts

Board entities are supplied native references. The 17 board/file or
corresponding-array positions reject fabricated text, dictionaries and
nonempty literal collections before either frontend can promote them into
unrelated actions. Array helpers also accept an explicit empty array.
`ActionOutput`, `Variable` and `ExtensionInput` are the three observed supported
reference kinds; compiler checks preserve the actual earlier producer edge.

Six text/rich-text and two URL fields use the native text-token carrier. The
original rich-text helper accepts plain text; Cherri does not invent attributed
runs or styles. Empty text/URL literals retain their observed wire values;
runtime resolution and URL reachability are separate concerns.

Eight optional fields remain absent when omitted or explicitly nil.
`mediaItems` is required in the original AddItem declaration even though Apple
records an empty-array UI default. Visibility/favorite operation fields are
also required despite native UI defaults. Cherri does not inject those defaults.

Original enum case identifiers are retained verbatim:

- Canvas item: `circle`, `line`, `roundedRectangle`, `square`, `stickyNote`,
  `star`, `textBox`, `triangle`, `url`, `media`.
- Visibility: `show`, `hide`, `toggle`.
- Favorite: `favorite`, `unfavorite`, `toggle`.
- Shape: `circle`, `line`, `roundedRectangle`, `square`, `star`, `triangle`.

### Shape serialization

All six original Shape cases passed native validation as the exact dictionary
`{"identifier": "<case>", "value": "<case>"}`. The canonical emitter and both
import paths preserve that representation. Its source spelling is the enum
string. Reverse recognition is restricted to the correct original action and
`shapes` field, exactly two string members with equal known case identifiers.
Additional members, future values, mismatched values, other types and unrelated
fields retain the original strict fallback instead of dropping native data.

The other 19 enum literal cases serialize as their original string identifiers
but remain **OPEN for native validity**. The helper has no resolved enum metadata
or possible states. A separate original
`actionMetadataWithSourceBundleIdentifier:` copy successfully attached the
observed bundle, but did not resolve enum metadata for a Freeform or Preview
sample; it constructed no states and did not replay accepted cases.
No fabricated `WFItems`, allowed-values list or native validator modification
was used. Source enum/serialization checks must not be reported as native
validation or provider execution.

## Source examples and verification boundary

The retained `tests/apple-freeform-workflows-20261206/` examples contain all 16
operations and all 30 fields, including Hebrew text, native Shape envelopes,
eleven original output declarations and actual earlier producer references.
The two iOS-only operations remain separate identities from modern board
entities. `ShortcutInput` stands for externally supplied native board/file
values where the source provides no validated constructor for that exact type.

The targeted tests reuse the original full typed-tree comparator and original
catalog/parameter executor. They cover original metadata/descriptor contracts,
both frontends, every observed reference kind and field, accepted literals,
optional omission, invalid arguments, opaque fallback, original iOS/macOS
bounds, and classic semantic decompilation. They do not weaken assertions,
rerun prior 651-family acceptance, or grant native/provider/runtime/device
credit to source serialization.

Qualification receipts, exact source pins, failed controller receipts and
remaining native gates are preserved with the delivery. The current canonical
product acceptance remains the separately frozen 634 cohort until integration
and native product gates are actually completed; candidate 667 is not a release.
