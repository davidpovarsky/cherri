# Set Focus: optional Enabled parameter

Status: the native wire component passed its actual hosted Linux compiler/import qualification. Product source is `06b36c6408473fa5dd6303cff51d3afcf62c8962`; the one-file test-only oracle correction is `487849cf6680f5f572bb09b6e74b5c1a4ca0cdc9`. No Focus action, device setting, Apple application, simulator, signing operation or Apple runtime test was executed for this component.

## Authoring contract

`setFocusMode` gains a fifth optional Boolean argument, `enabled`, with the original native key `Enabled`. The existing first four positions remain `focusMode`, `until`, `time`, and `event`. There is no compiler default for the new argument: an omitted or explicit `nil` value leaves the key absent.

Legacy:

```cherri
setFocusMode("Do Not Disturb", nil, nil, nil, true)
setFocusMode("Do Not Disturb", nil, nil, nil, false)
setFocusMode(nil, nil, nil, nil, true)
```

V2:

```cherri
setFocusMode("Do Not Disturb", enabled: true)
setFocusMode("Do Not Disturb", enabled: false)
setFocusMode(enabled: true)
```

These authoring forms are covered by the actual focused compiler checks. The original compiler Boolean/reference encoders handle the value. A single callback guard skips an absent first argument before the existing string assertion, so the new named parameter can be supplied while `focusMode` remains omitted. That guard does not insert the default Focus entity. No generic default, argument, importer or carrier code changes.

Apple's observed metadata declares `Enabled` as `WFSwitchParameter`, with native default `false`, and an `Operation == Turn` visibility relation. `Operation` itself has native default `Turn`. This patch does not inject either field into old calls. Existing `until`, `time`, and `event` values stay in their original positions; even inactive fields are retained exactly. `toggleFocusMode`, the original DND aliases, the Focus entity mapping, availability and return contract are unchanged.

## Original evidence

| Authority | Retained source SHA-256 | What it establishes |
| --- | --- | --- |
| Installed native action inventory | `26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3` | `is.workflow.actions.dnd.set`, original definition, Boolean class/default and parameter relations |
| Original ToolKit registry | `79274716b2ec5f6f92f1a698acc839db789ebc81ee6ec116648bad05b4f7197f` | Independent primitive Boolean declaration, Off/On labels and original visible registration |
| Original parameter-state observations | `9b153807299ae503ed2f9f665ab17ffbe650a4f6defec9f81eb0deac5a9e7969` | `WFBooleanSubstitutableState` and supported native reference categories; no serialized Boolean default instance was captured |
| Qualified S3 canonical catalog | `46888352cae8fbb4bad55ef4e47d00c03d403ce6f10c1f8923a4dcb781ebb129` | Exact prior four-parameter action contract, unchanged toggle and existing Boolean producer, from source `add4dc78a3e36ac70187e8e857dcb1ad8837f834`; 543 catalog entries |
| Sanitized original parameter-shape projection | `2596494c479da5cb4331191bb9be1e98744ddcda1635e23c9def997d92aa5d1b` | Source `4b7e8b9f467a2ddd992e95d5ec4030132058121448845cf9584792146eb5b5bf`, action 501: Integer `Enabled` with value withheld; action 504: explicit empty parameter dictionary |

The fixture contains the complete original public definition, ToolKit record and parameter-state records for this action, plus the exact previous canonical catalog records. Private filename, original integer value, UUIDs, account values and the full private shortcut are excluded. The source observations were read without any compiler, service or device execution.

The original Integer witness is not Boolean evidence. Public tests use explicitly synthetic integer values to check that the original lossless fallback preserves numeric types. They do not claim the withheld original value was replayed. The empty-dictionary shape is copied exactly; its surrounding test workflow is synthetic. No native Boolean action-instance serialization or per-platform availability beyond the unchanged canonical contract is claimed.

## Actual focused qualification

The new tests use the original compiler, its catalog and typed schema, and the unchanged `p15NativeImportRoundTrip` helper. The strict helper checks complete typed native trees across XML/binary, Legacy/V2 and hybrid/lossless, including UUID references and exact field presence. Generic import remains authoritative; the component does not force named import when exact native fallback is required.

Authoring controls cover literal `true` and `false`, omitted and explicit-nil values, named optional holes, prior argument positions, inactive fields, and a reference to the existing `isCharging` Boolean producer. Equivalent authoring spellings are checked individually without repeating the same selected strict matrix unnecessarily. Negative public compiler API controls require causal valid calls, argument-specific type refusal, and no returned unsigned or signed product. The prior toggle remains a source/catalog and authoring control.

Native boundary controls keep Integer, Real, String, unknown dictionary values, unknown keys, explicit empty parameters and a missing parameter dictionary distinct. These are representation tests, not evidence of accepted native execution.

The product implementation changes only the `setFocusMode` definition; its new test, native metadata fixture and this document complete the original four-file scope. The 26 U01 declarations, generic compiler/importer, Pure, UI, `Nothing` and `outputMode` remain outside this component. Shared generated outputs are produced later by the integration owner from the canonical action definitions.

### Original runs and unique coverage

| Actual run | Fixed source | Outcome |
| --- | --- | --- |
| [Initial component run 47436977597](https://github.com/davidpovarsky/cherri/actions/runs/47436977597) | `06b36c6408473fa5dd6303cff51d3afcf62c8962` | Build, catalog and original schema passed. All 235 leaf cases and 208 strict whole-tree cells passed. Of 266 named tests, 264 passed and the empty-map case plus its parent failed because one post-cell assertion required native fallback unnecessarily. This run remains recorded as failed. |
| [Affected continuation 47442539852](https://github.com/davidpovarsky/cherri/actions/runs/47442539852) | `487849cf6680f5f572bb09b6e74b5c1a4ca0cdc9` | Exactly ten necessary names passed: the corrected empty-map case, its actual parent and eight strict context leaves. Zero failures, skips, unexpected or unreached names. No other case was replayed. |

The original importer selected `NATURAL_VERIFIED` with `setFocusMode()` for an explicit empty parameter dictionary and preserved the complete typed native tree. The test-only correction permits that exact named choice or exact native fallback for this one shape. It still requires a present, genuinely empty parameter map, the original action identifier and complete tree equality. Integer, Real, String, unknown shapes and missing parameter dictionaries keep their existing fallback requirements.

The eight strict context leaves in the continuation had already passed in the initial run. The accepted unique inventory is therefore **256 retained, disjoint passing names plus ten continuation names: 266 unique named tests, 235 unique leaves and 208 unique strict whole-tree cells**. The continuation does not add eight new cells. Its product source and every other physical source file match the initial source; only the bounded test oracle changed.

Both runs retained 18 original owned command records and complete stdout/stderr, with every owned process group absent at completion. The continuation independently verified 8,826 physical source files unchanged before and after execution. Its generated 543-entry catalog is byte-for-byte identical to the first run: 263,924 bytes, SHA-256 `6973e555322d02df49f21221a0d21671c106bc77685c1c4d21f92719551f4da7`.

### Evidence identities

| Evidence | SHA-256 |
| --- | --- |
| Initial full original artifact ZIP, 78 members | `b77796f5fa45f1b479eb7860066eb3935791b79c720c04fb32e75837ebdf9a3f` |
| Initial original receipt | `be9d8f6083f2702ae12e332287cf455ce1676c0c335d339897f207c612931d66` |
| Continuation full original artifact ZIP, 78 members | `1e3105aa951becc0bd6703177a2c4c0e905a3a92c269cc40746f688dbbebf098` |
| Continuation original receipt | `5dab0cce4e1113c6ea927da0cdea8b3bfe206d19db02baa4544153abf2da6ea5` |
| Independent continuation intake | `0f124ded89f5a7e0cb8ad793948fa0f679f28dfcafa61ba2c002dada39179b0e` |
| Composed unique inventory proof | `2ed016816b0940adac8babed57e3dabd8c366c5c42304fd18f5c1fa380ab0322` |
| Independent original implementation source peer | `b35302fc3612343b22d6cfac499e166aba49b5f2196bd45dcbbcdf213f94bb28` |
| Independent test-only repair peer | `37bf0fc768437d061f8bd5a1a7cfec106f2e930ca4b6ac145c71049d49bd45df` |
| Independent affected controller peer | `4834a81577bc506600736c6f4ecfefa451fb17e9a240c01ff6b76bfd1eaedb6a` |

These results qualify compiler authoring, native wire preservation and the original import paths. They do not establish Apple device execution, settings effects, signed runtime acceptance or completion of the wider built-in coverage task. The completion metadata records the stable implementation commit separately and does not amend either tested source.
