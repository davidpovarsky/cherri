# Native Apple App Intent observations

These six fixtures retain **21 App Intent descriptors and 78 parameter states observed on macOS 27.0 (26A428), 2026-12-04**. They support 19 new canonical actions and descriptor upgrades for the existing `makeShortcut` and `searchVoiceMemos` actions. The canonical definitions remain in `actions_std.go`, with enum case IDs in `action.go`; this directory is test evidence, not a second action catalog.

## Evidence boundary

Each file explicitly records:

- `observationKind: native-descriptor-and-parameter-state-serialization`
- `actionExecution: NOT_RUN`
- `fullWorkflowSerialization: NOT_OBSERVED`

No action was executed to capture these files. The fixture does not prove signed execution, a device result, a full Apple-exported workflow, or iOS 27 availability. iOS version bounds below are metadata declared by the installed Apple app; they are not an iOS runtime test.

The descriptors were produced by the original `WFLinkActionProvider`/`INAppIntentDescriptor` serializer. Parameter states were produced by the original `LNMetadataProvider` decoder and each native parameter definition's `linkValueWithValue:` and `parameterStateFromLinkValue:` APIs. The probe runs through Apple's `osascript` with Foundation, WorkflowKit, and ActionKit loaded. It does not reimplement the descriptor serializer, invoke action execution, modify Shortcuts data, or change security settings.

The Apple serializer emitted `TeamIdentifier: "0000000000"` for these records. That exact native observation is retained, along with the original bundle identifier, app name, and intent identifier. `ActionRequiresAppInstallation` was absent and remains absent.

**A descriptor lookup is not proof of action registration.** The lookup accepts a caller-supplied outer identifier. Every outer identifier in this batch was separately checked against the existing original `docs/apple-runtime/macos-27/toolkit-apple-actions.json` capture as a discoverable runnable Apple Link action, without hidden/configuration flags. The probe therefore requires an explicitly supplied identifier from an independent native registry or Apple workflow and never constructs it from bundle and intent names.

## Source and artifact integrity

Each JSON records the source path and SHA256 of the installed app's `extract.actionsdata` and `Info.plist`, the app's own bundle ID and version, the exact probe SHA256, declared visibility/capabilities/availability, and original parameter definitions. The probe digest is `5df21eb5f5681ecc6c2fb21bcd76fb2ae3a0acb2726c24f7cc8c785f08b38b21`.

| App | Installed version | Descriptors | Fixture SHA256 |
| --- | --- | ---: | --- |
| Books | 9.0 | 5 | `1ab9cbcbd4e8d3c36941d99df968f1ac9865a3df041cdb206fd2296be95c0d16` |
| Calculator | 12.0 | 1 | `2917b2ff3c3595935b8251f9bd9e3c60cab516f9a3cf89c645813474c4efb15f` |
| Mail | 16.0 | 1 | `17fbf617ddfb8233ac183f41d6ae2c7945e8bcdf5de9310d59a7f6ca42623e9b` |
| Notes | 4.13 | 9 | `330d56f720d748f975fe1ec66fb1de252a680725e7109f33223a6a5e5dd0e2be` |
| Shortcuts | 10.0 | 2 | `a787645787c49852af11611dca9da3a3dc891ad9da743c981f06ee179d68c854` |
| VoiceMemos | 4.0 | 3 | `52c85c732b5a3365877936328fbde21ae9fbb9d0a2e89c548fcf2b6a440f672a` |

These are system metadata and nonpersonal test inputs. They contain no private user workflows or device-generated action UUIDs. Tests obtain fresh action UUIDs through the existing compiler mechanism.

## Serialization decisions

- Most native enum states serialize as their case ID string. Case IDs and capitalization are copied exactly from the native metadata and verified against every observed native state.
- Books collection and tab targets are dynamic-option states, even though their metadata value type is an enum. Their observed representation is `{"value": caseID, "identifier": caseID}`. Two action-specific callbacks retain this form. Only literal case IDs are currently accepted for these two parameters; variable-state encoding needs its own original observation before support is expanded.
- Unknown Books target keys, differing value/identifier pairs, and unobserved scalar shapes are not normalized into this named form. Negative mutation tests require the existing strict importer to retain them through its lossless fallback.
- Books declares defaults `Enable` and `Next`, while the serialized enum IDs are `enable` and `next`. Omitted parameters remain omitted so Apple supplies its own default. No spelling conversion is guessed.
- The observed `lightMode` and Calculator `app` defaults match their native case IDs. Optional creation names remain optional. Native ToolKit parameters independently establish `OpenWhenRun` and Voice Memos `ShowWhenRun` booleans; new booleans have no invented default.
- Existing `makeShortcut` keeps its `open = true` API default and prior output contract. Existing `searchVoiceMemos` keeps its prior array output contract during the descriptor migration; this batch does not claim a new native output observation.
- Five Notes actions declare numerical platform availability. Original iOS 16/macOS 13/visionOS 1 or iOS 18/macOS 15/visionOS 2 bounds are represented through the existing `platformVersions` metadata. Wildcard availability is not converted into invented numeric bounds. The generic legacy iOS minimum is retained for existing Legacy version behavior.

## Reproduce a native observation

Run the retained probe on an authorized Mac with the corresponding original app installed. Obtain the exact action ID from an independent native registry or Apple workflow first. For example, the existing ToolKit capture contains the following Books action:

```sh
python3 tools/shortcut-runtime/probe_app_intent_metadata.py \
  --app-bundle /System/Applications/Books.app \
  --action-id com.apple.iBooksX.OpenDefaultCollectionIntent \
  --output /tmp/cherri-books-observation.json
```

Repeat `--action-id` to collect multiple verified IDs from the same app. A fresh OS/app version produces different source hashes and may change its metadata; compare and review the new observation before replacing a fixture.

## Compiler and importer validation

`apple_app_intents_native_test.go` checks canonical descriptor identity, exact enums and native parameter states, optional/default behavior, independently retained ToolKit UI keys, per-platform facts and V2 version acceptance, negative type/enum cases, and compiler-generated UUID uniqueness. It compiles through both Legacy and V2. XML and binary Plist round-trips use the original strict importer and pre-overlay verifier. Synthetic workflow envelopes are identified as compiler tests, not full native exports.

Run these tests with the generated language registry built from the same candidate canonical catalog. The integration owner regenerates tracked consumers centrally; the isolated component gate uses the original `tools/language-schema` generator through a Go overlay to avoid competing writes.

The historical 173 missing actions in an 184-item inventory and the broader descriptor inventory are distinct datasets. This batch does not close either count, the broad App Intent coverage task, or native runtime acceptance.
