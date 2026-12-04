# Set Focus: optional Enabled parameter

Status: source implementation prepared; independent source review and actual component qualification are pending. No Focus action, device setting, Apple application, simulator, signing operation or Apple runtime test was executed for this component.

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

These snippets are proposed source examples until the focused compiler gate reports its actual result. The original compiler Boolean/reference encoders handle the value. A single callback guard skips an absent first argument before the existing string assertion, so the new named parameter can be supplied while `focusMode` remains omitted. That guard does not insert the default Focus entity. No generic default, argument, importer or carrier code changes.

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

## Focused qualification plan

The new tests use the original compiler, its catalog and typed schema, and the unchanged `p15NativeImportRoundTrip` helper. The strict helper checks complete typed native trees across XML/binary, Legacy/V2 and hybrid/lossless, including UUID references and exact field presence. Generic import remains authoritative; the component does not force named import when exact native fallback is required.

Authoring controls cover literal `true` and `false`, omitted and explicit-nil values, named optional holes, prior argument positions, inactive fields, and a reference to the existing `isCharging` Boolean producer. Equivalent authoring spellings are checked individually without repeating the same selected strict matrix unnecessarily. Negative public compiler API controls require causal valid calls, argument-specific type refusal, and no returned unsigned or signed product. The prior toggle remains a source/catalog and authoring control.

Native boundary controls keep Integer, Real, String, unknown dictionary values, unknown keys, explicit empty parameters and a missing parameter dictionary distinct. These are representation tests, not evidence of accepted native execution.

Only four implementation files are changed. The 26 U01 declarations, generic compiler/importer, Pure, UI, `Nothing` and `outputMode` remain outside this component. Shared generated outputs are produced later by the integration owner from the canonical action definitions. Completion provenance is added only after an actual accepted component run; no PASS is asserted here.
