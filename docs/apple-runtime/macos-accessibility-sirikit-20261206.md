# Native macOS accessibility controls

This component adds 26 explicit macOS accessibility functions through the original Cherri action catalog, parameter encoders, Legacy/V2 frontends and import pipeline. Each function uses a registered Apple UniversalAccess **SiriKit** identity. The branch contains **587 catalog records**, including language constructs: the prior 561 records remain identical and these 26 Apple identities are added.

## Authoring contract

Every function below has the same signature:

```text
setMac…(operation: macAccessibilityOperation, state?: bool, showWhenRun?: bool)
```

The operation must be the literal native value `"turn"` or `"toggle"`. V2 also supports `.turn`, `.toggle` and qualified `macAccessibilityOperation` members. With `turn`, state accepts a Boolean or an ordinary supported Boolean reference. With `toggle`, omit state or pass a nil hole. The optional Show When Run argument also accepts the original Boolean reference representation.

Omitted parameters remain omitted. Explicit false remains Boolean false. This implementation injects no native defaults. The named API requires an explicit operation; a native shortcut that omits its operation retains that omission through exact import.

```cherri
shortcut "Mac accessibility controls" {
    target: "macos"
}

setMacHeadPointer(.turn, state: false, showWhenRun: false)
setMacHoverText(.toggle, showWhenRun: false)
setMacFullKeyboardAccess(.turn, state: true)

let enabled = getVariable(ShortcutInput)
setMacVoiceControl(.turn, state: enabled, showWhenRun: false)
```

Use Boolean content for the dynamic setting value. The compiler preserves the producer edge; validation of a reference carrier does not establish the value that an external input will have during execution. Legacy accepts the same calls with positional arguments and its original `#define mac true` target directive.

## Exact native identities

The full native identifier for every row is the prefix `com.apple.UniversalAccess.UASettingsShortcuts.` followed by its listed intent name.

| Function | Native intent |
| --- | --- |
| setMacAccessibilityKeyboard | `UAToggleAccessibilityKeyboardIntent` |
| setMacAlternatePointerActions | `UAToggleAlternatePointerActionsIntent` |
| setMacAudioDescriptions | `UAToggleAudioDescriptionsIntent` |
| setMacBackgroundSounds | `UAToggleBackgroundSoundsIntent` |
| setMacCaptions | `UAToggleCaptionsIntent` |
| setMacClassicInvert | `UAToggleClassicInvertIntent` |
| setMacColorFilters | `UAToggleColorFiltersIntent` |
| setMacContrast | `UAToggleContrastIntent` |
| setMacFullKeyboardAccess | `UAToggleFullKeyboardAccessIntent` |
| setMacHeadPointer | `UAToggleHeadPointerIntent` |
| setMacHoverText | `UAToggleHoverTextIntent` |
| setMacHoverTyping | `UAToggleHoverTypingIntent` |
| setMacLiveCaptions | `UAToggleLiveCaptionsIntent` |
| setMacLiveSpeech | `UAToggleLiveSpeechIntent` |
| setMacMonoAudio | `UAToggleMonoAudioIntent` |
| setMacMotionCues | `UAToggleMotionCuesIntent` |
| setMacMouseKeys | `UAToggleMouseKeysIntent` |
| setMacReduceMotion | `UAToggleReduceMotionIntent` |
| setMacSlowKeys | `UAToggleSlowKeysIntent` |
| setMacSmartInvert | `UAToggleSmartInvertIntent` |
| setMacStickyKeys | `UAToggleStickyKeysIntent` |
| setMacSwitchControl | `UAToggleSwitchControlIntent` |
| setMacReduceTransparency | `UAToggleTransparencyIntent` |
| setMacVoiceControl | `UAToggleVoiceControlIntent` |
| setMacVoiceOver | `UAToggleVoiceOverIntent` |
| setMacZoom | `UAToggleZoomIntent` |

The existing iOS accessibility functions and Apple Watch functions keep their original definitions. These new functions have a conservative macOS authoring boundary. No per-action minimum OS version is inferred from the toolchain, source file or observed OS.

## Native source and parameter representation

The original source was read from:

```text
/System/Library/PrivateFrameworks/UniversalAccess.framework/PlugIns/UASettingsShortcuts.appex/Contents/Resources/Base.lproj/Intents.intentdefinition
```

It contains 257,559 bytes, SHA-256 `f298e24ece6eb3070a0d38cc80e1fc986a65363ccddf660e582604b5d2ea6289`. The retained projection contains the exact 26 registration records, original parameter metadata and enum facts. Current metadata was produced by `WFIntentActionProvider` on macOS 27.0 / 26A428: all 26 instances were present as `WFHandleCustomIntentAction`, with 78 visible parameters and no declared output content.

| Key | Actual Shortcuts parameter state | Named authoring |
| --- | --- | --- |
| `operation` | `WFStringSubstitutableState` | Required literal `turn` or `toggle` |
| `state` | `WFBooleanSubstitutableState` | Optional Boolean/reference, with explicit `turn` |
| `ShowWhenRun` | `WFBooleanSubstitutableState` | Optional Boolean/reference |

The intent source declares state as an integer-backed `on`/`off` enum. The actual Shortcuts parameter is Boolean, and the implementation preserves that observed wire type. The reserved source enum member `unknown` is excluded from named operation authoring.

Twenty-five original state relationships explicitly name `operation` as parent with the predicate `EnumHasExactValue(turn)`. **Background Sounds preserves an original exception:** its relationship includes that predicate and value but omits the parent-name field. The source projection keeps this omission byte for byte. The named API uses the conservative explicit-turn condition for an authored state; the evidence does not claim that Apple runtime rejects every other stored combination.

The source response metadata is retained as provenance. It does not manufacture an authoring result: the current native provider declares no output content for this family. The original V2 Void policy continues to append a Nothing action, including its absent parameters dictionary; Legacy retains its own original output behavior.

## Import and fidelity

Named authoring and verified natural import cover the supported literal, nil-hole and reference compositions. The original full typed-tree oracle compares the entire workflow in XML and binary formats through Legacy and V2, in both hybrid and lossless modes.

Unknown fields, unsupported operation carriers, reserved/unknown enums, string or numeric substitutes for Boolean fields, contradictory authored toggle/state combinations, and absent or empty native parameter dictionaries retain exact fallback. The original absent UUID route remains intact. No general importer, provenance, equality, Boolean/text codec, Nothing policy or existing action definition is changed.

## Recorded qualification

| Producing phase | Actual result |
| --- | --- |
| Original base `4c9d82d`, before implementation | 53 named failures: 52 distinct missing-action cases across 26 APIs and two frontends, plus their parent |
| Candidate 01 | 730 PASS, 29 FAIL, 0 SKIP; 152 strict full-tree import cells passed |
| Affected-only correction | 38 PASS, 0 FAIL, 0 SKIP across three commands; eight additional omission cells |
| Incremental accepted coverage | **768 distinct accepted identities**, nine top-level methods, **160 strict import cells**, no unresolved failed identity |
| Final CLI/catalog/schema checks | Successful original producer, 587 records, previous 561 records unchanged, original generated-registry verification passed |
| Final compiled-output native validation | Four successful V2 CLI compilations and one successful native probe: **31 cases, 92 parameter states, 26 exact identities** |
| Independent typed evidence check | All original file hashes, compiled case extraction, Boolean/scalar kinds, producer edges, native input/output values and validity flags verified |

The 768 figure is an incremental union of 730 retained passing identities and 38 affected/new identities. It is not presented as a single clean execution of the full cohort. The original failing tests and their exact input snapshots remain in the evidence bundle.

The two test corrections follow independent original evidence. A pre-change compiler control produces the exact same V2 trailing Nothing action, and the original Background Sounds definition omits the asserted parent name. The corrected tests assert those original shapes explicitly. Production code did not change to accommodate the incorrect assertions.

The final native producer is SHA-256 `e20976c7630741723c9ad97342d79cbef72ed536d156bcfd2125f67b2066e541`. Its production source is identical to the final factory, registrations and generated registry. Actual compiled ExtensionInput, ActionOutput and Ask carriers were accepted and serialized unchanged by native parameter states. The earlier bounded observation also preserves symbolic Variable carriers. The final verifier compares types recursively, so numeric zero and Boolean false cannot be treated as equal.

An initial larger native state attempt timed out before a complete output was retained and receives zero observation credit. A subsequent four-case probe and the final compiled-output probe have their own successful commands and immutable receipts. The original CLI control runner also retained a filename-assumption error after an already successful Legacy compilation; the actual Legacy output was read later without recompiling it.

## Scope and delivery

Base: Evernote PR37, `4c9d82dae7ba0586df7efd7ebdecfada1877edfb`, preserving the corrected Books lineage and the qualified sharing/Trello/Evernote components. The new implementation owns one factory, 26 canonical registrations, their original generated schema, focused tests, native facts/probe and this evidence.

Evidence lives in [the component evidence directory](evidence/macos-accessibility-sirikit-20261206/). It includes original producing commands, immutable failures, test snapshots, native inputs/outputs, the distinct identity ledger, the final qualification receipt and attached independent review. The manifest excludes itself and records source plus evidence hashes.

The native observations deserialize and validate parameter states; they do not execute accessibility settings, display Apple Shortcuts cards, exercise a physical device or establish application release acceptance. Broader CI, the 56/179 acceptance matrices and release work remain with their existing owners. Background Sounds Timer, its duration/date representations, and the existing sound/volume functions remain separate from this 26-control component.
