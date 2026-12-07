# Find Notes: native metadata and authoring

Status: implementation candidate. The first focused CI run recorded 137 named passes, six failed leaf checks and three failed parent checks; all 64 strict Plist round-trip cells passed. The failed checks are preserved while a test and documentation correction awaits focused qualification. This page does not claim Notes, Apple Shortcuts, signing, or device execution.

## Callable

The canonical action registry exposes one new callable, `filterNotesNative`, for `is.workflow.actions.filter.notes`. It uses the existing App Intent descriptor emitter, predicate builder, numeric/reference serializers, and Legacy/V2 compiler paths.

All seven parameters are optional and have no compiler default:

| Position | Parameter | Native key | Type / observed case identifiers |
| --- | --- | --- | --- |
| 1 | filter | WFContentItemFilter | Compile-time dictionary or predicate list |
| 2 | sortBy | WFContentItemSortProperty | Creation Date, Folder, Last Modified Date, Name, Random |
| 3 | sortOrder | WFContentItemSortOrder | Text; the retained registration does not enumerate case identifiers |
| 4 | limitEnabled | WFContentItemLimitEnabled | Boolean |
| 5 | limitNumber | WFContentItemLimitNumber | Number, with original integer/real representation retained |
| 6 | compoundType | WFCompoundType | String 0 = Any, string 1 = All |
| 7 | source | WFContentItemInputParameter | Library |

The result uses the compiler's opaque native-value type. The ToolKit result is a NoteEntity; it is not evidence for an Array return contract.

V2:

```cherri
filterNotesNative()
filterNotesNative(sortBy: "Name", limitEnabled: true, limitNumber: 10, source: "Library")
filterNotesNative(filter: {"predicates":[{"property":"Name","operator":"contains","value":{"String":"Planning","Unit":4}}]}, compoundType: "1")
```

Legacy uses the same positional order:

```cherri
filterNotesNative()
filterNotesNative(nil, "Name", nil, true, 10, nil, "Library")
filterNotesNative({"predicates":[{"property":"Name","operator":"contains","value":{"String":"Planning","Unit":4}}]}, nil, nil, nil, nil, "1")
```

Omitting `compoundType` leaves WFCompoundType absent, including when a filter is supplied. Pass the separate compoundType argument to select Any or All. A top-level `compound` shorthand or an embedded WFCompoundType is rejected: silently using the generic filter mapping would reverse Notes' native case identifiers.

Omitting `limitEnabled` leaves that field absent even when limitNumber is present. Pass true explicitly to enable a limit; explicit false remains false. The action does not invent a native sort-order enum, minimum OS, integer-only range, or default value.

Both dialects accept inline literal maps and lists. Legacy also accepts directly bound immutable dictionary metadata. The original Legacy parser rejects constant array bindings, so a predicate list must be supplied inline. V2 dictionary/list bindings are runtime values and are rejected as filter specifications. Runtime filter dictionaries, Ask, selected/coerced references, mutable bindings and deeper aliases are rejected locally. The shared builder remains responsible for predicate validation; nested compound authoring retains its existing unsupported status. Dynamic values *inside* a V2 literal predicate use the existing semantic value/reference bridge. Legacy's existing JSON-number and text representation remains unchanged.

## Native source evidence

The original Apple-bundled file was read without executing it from:

/System/Library/PrivateFrameworks/WorkflowKit.framework/Versions/A/Resources/Gallery.bundle/Contents/Resources/ActionItems.wflow

The source was macOS 27.0, build 26A428, arm64. The file is 3,216 bytes, SHA256 `ed525039f105c89a7a9e2705a9d51d18edb74ac766c5d376bf40357f77f0ad76`. Its entire six-action decoded workflow equals ActionItems.wflow in the existing `docs/apple-runtime/macos-27/gallery-workflows.json` (SHA256 `8b2215656a512d87da2f10b9f8303c9ea9e862f2234d036bf5034b07815c1098`). The pinned original ShortcutKit exporter ee52c32937053268e4a035eba4b372fe77ec6411 reads that bundle with plistlib.

Action 1 (zero-based) carries the actual NoteEntity descriptor: Notes, com.apple.mobilenotes, TeamIdentifier 0000000000, ActionRequiresAppInstallation true. These exact values were observed in the original file; no identifier or UUID was synthesized as evidence.

Its native WFContentPredicateTableTemplate contains Name/Operator 99, Unit 4, an explicit false bounded-date flag, and a WFTextTokenString with an ActionOutput reference to the preceding Ask action. It omits compound, sort, limit, and input-source fields. The retained ToolKit registration (SHA256 `79274716b2ec5f6f92f1a698acc839db789ebc81ee6ec116648bad05b4f7197f`) independently supplies all seven parameter keys, enum IDs, public visibility, WFLinkActionProvider, and NoteEntity output.

## Fidelity boundaries

The original importer intentionally keeps nonempty filter tables as exact native fallback. This change preserves that guard. Native import and round-trip checks must preserve all six original actions, descriptors, parameter presence, number kinds, token ranges, UUIDs and control structures; named import is not a required result for this native sample.

Authored output receives new identities from the existing compiler. Any comparison to the native dynamic specimen must disclose its exact producer UUID/OutputName mapping. No whole-native equality claim may silently ignore extra fields or Legacy's existing numeric-kind difference.

This component does not alter Pure, generic filter semantics, native codecs, Nothing/outputMode, SwiftUI, Preview, or the primary release/acceptance paths. Generated schema, documentation and consumer packages are refreshed from the canonical producer after the component is qualified; there is no second manual action catalog.


## Upstream source compatibility (2026-12-07)

The upstream `filterNotes(sortBy?, orderBy?, limit?)` API retains its original name, Notes sort/order enums, array output, and derived limit-enabled behavior. The recovered seven-field native predicate contract is exposed separately as `filterNotesNative(filter?, sortBy?, sortOrder?, limitEnabled?, limitNumber?, compoundType?, source?)`. Both reuse the original Cherri action machinery and the original `is.workflow.actions.filter.notes` identifier. The upstream library form omits the App Intent descriptor; the native form preserves the observed descriptor and independent optional fields. Calls are never guessed or reinterpreted by argument type. Historical acceptance receipts predate this public-name repair and remain source-bound; current acceptance covers the renamed surface.
