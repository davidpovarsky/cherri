# Open App windowing parameter — original native source qualification

This component adds an optional third `windowingFormat` argument to the existing `openApp` callable. Its native key is `WFWindowingFormat`. The first two arguments remain `appID` and optional `slideOver`; the action identifier, app selection encoding, output contract and availability metadata remain unchanged.

Legacy authoring:

    openApp("com.sindresorhus.Actions", nil, "Left")

V2 authoring:

    openApp("com.sindresorhus.Actions", windowingFormat: "Left")

The application identifier in these examples is taken from the original public Actions helper. Authoring a workflow does not open the app.

## Native parameter contract

The original macOS 27 `WFOpenAppAction` definition, independently registered ToolKit action and native parameter-state metadata agree on `WFEnumerationParameter` / `WFStringSubstitutableState`. The twelve exact native case identifiers, in definition order, are:

- Full Screen
- Left
- Right
- Top
- Bottom
- Top Leading
- Top Trailing
- Bottom Leading
- Bottom Trailing
- Left Third
- Middle Third
- Right Third

The native default is `Full Screen`. The compiler does not insert that default: omission and explicit optional `nil` leave the field absent. The original device relation is retained in the evidence as `WFDeviceIdiomResource`. Its complete device predicate, per-option OS minimum and hardware support have not been established, so this component adds no invented availability constraint or runtime claim.

The existing app-ID normalization is applied only to `appID` in this action. The shared normalizer and all other actions keep their previous behavior. This prevents a windowing case such as `Left` from being interpreted as an application bundle identifier.

## Import boundary

The original semantic importer deliberately uses exact native fallback when `WFWindowingFormat` is present. This component preserves that behavior. Focused tests require full typed-tree equality through original XML and binary Plist import/recompile in Legacy and V2. They also preserve unknown future window values and the original public helper's richer app descriptor without flattening its `Name` or `TeamIdentifier` fields.

A second original public shortcut, MultiSwitcher, was linked by its author at https://www.macstories.net/notes/ipados-27-finally-lets-you-automate-window-placement-with-shortcuts/ through the exact Apple share link https://www.icloud.com/shortcuts/89c6e8b00b7f41c3ac7fe198d29ef9f8. Its 2,912-byte Apple binary Plist has eight actions. Original Open App action index 7 contains a dynamic `WFWindowingFormat` with `WFTextTokenAttachment` / `ActionOutput`; its original output reference binds to the earlier Match Text action at index 4. The separate app reference binds to Get Current App at index 6. The sanitized fixture records the exact key/type shapes and producer indices without copying UUIDs, output labels or comments.

The dynamic authoring test uses a compiler-generated text producer and checks the same original attachment shape, generated producer binding and unchanged app selection through full typed-tree round trips. This is a new composition, not a replay of the complete author's shortcut. The observed native instance corroborates the explicit windowing field and its dynamic reference encoding; it does not establish device execution or a minimum OS.

The richer app record is a separate original wire observation. It does not prove the new windowing parameter: the original public helper contains no `WFWindowingFormat`. Its parameter projection is retained in the fixture; the complete public shortcut, its download record and signed asset URL remain in the private evidence store. The shape test composes those original parameters with a compiler-produced workflow header and does not claim a whole-original-shortcut replay.

## Sources and qualification

- Original native inventory: SHA256 `26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3`.
- Original ToolKit registry: SHA256 `79274716b2ec5f6f92f1a698acc839db789ebc81ee6ec116648bad05b4f7197f`.
- Original parameter encodings: SHA256 `9b153807299ae503ed2f9f665ab17ffbe650a4f6defec9f81eb0deac5a9e7969`.
- Original author-linked MultiSwitcher Apple asset: SHA256 `9733dd614a8c71c69b57af5406099a9c138c305fb5e3a441d6939f471ec3d122`; author page `efbf68d0fce3a72628f7fa08a2d99ea5aed385faf3f4b5b95f474c5a6731a447`, Apple record `8eb55d0bfff10733cd3251e467f8cea33e11d94603338cc6ca9d16797442635a`, download receipt `c91ccb67b9986fa014142482e47020d49c8e31a22e317c11a89ed5384ebebae2`.
- Previous canonical catalog: SHA256 `31a6c671987e3c3b59a51a1b71b96a508a2ea7cf8a57b2f5947af1abfa106daa`.
- Original author-linked Apple helper: SHA256 `c191e7f7d62bc49e3c8a2b83fe162a5962de5379b3a326dbb979df52bee0dd3a`, action index 0.
- Original author-page source: SHA256 `e730210ffad4a1380e6a4f7db04bff35bd4b46cea6eaa525b5e2fcf5d2f72aa8`; download attribution receipt `fab4ebc612e0bb8ccd6986b43215db1e55a50b78bbbcb6f54cc2889bbef7f23f`.

Current state: the original [Linux component run](https://github.com/davidpovarsky/cherri/actions/runs/47424556207) built the compiler and catalog/schema successfully, then failed the Legacy and V2 dynamic-output assertions. It completed 394 named tests successfully; the two dynamic cases and their parent failed, and their 16 round-trip descendants were not run. A source correction now routes only the Open App window selector through the existing direct attachment encoder, preserving ordinary authored-text behavior. This correction still requires execution on the integrated candidate. The focused tests cover canonical and derived schema identity, every literal enum value, original dynamic attachment shape, old and combined argument positions, nil/omission, causal refusals and exact native fallback. No app launch, Apple execution, signing or universal iOS/macOS acceptance is claimed. No protected upstream declaration, generic importer, Pure, Duration or SwiftUI source changes are included.
