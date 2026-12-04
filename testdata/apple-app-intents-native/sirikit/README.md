# Apple Watch SiriKit coverage

This component adds three canonical actions from Apple's original NanoSettings
SiriKit provider. They have no return value and do not emit a modern
`AppIntentDescriptor`.

| Cherri action | Exact registered outer identifier | Parameters |
| --- | --- | --- |
| `setWatchTheaterMode` | `com.apple.NanoSettings.NPRFSetTheaterModeIntent` | Required `operation`; optional `state`, `showWhenRun` |
| `setWatchWaterLock` | `com.apple.NanoSettings.NPRFSetWaterLockIntent` | Required `operation`; optional `state`, `showWhenRun` |
| `pingMyIPhone` | `com.apple.NanoSettings.NPRFPingMyPhoneIntent` | Required `lights`; optional `showWhenRun` |

The operation cases are the native strings `set` and `toggle`. State and lights
use the native strings `off` and `on`. The source SiriKit enum declarations have
an Integer underlying type, while the original ActionKit parameter states and
shortcut witnesses use strings. Cherri emits those strings, not enum indexes.

```cherri
setWatchTheaterMode("toggle")
setWatchWaterLock("set", "on", false)
setWatchWaterLock("set")
pingMyIPhone("off")
pingMyIPhone("on", true)
```

For `pingMyIPhone`, the public `lights` argument maps to the native `state` key:
it controls whether the paired iPhone's flashlight pulses while the sound plays.
It does not turn the iPhone on or off. The initial qualified subset requires
this argument because every retained original Ping witness contains that key.

## Omission and native defaults

Theater Mode and Water Lock have original operation-only shortcut witnesses.
Omitting `state` therefore leaves its native key absent, including an explicit
`nil` positional hole. Their original SiriKit relationship makes state apply
only when operation is `set`; named authoring rejects an explicit state for
`toggle`. Omit state when toggling.

`showWhenRun` maps to the Boolean `ShowWhenRun` key. Omission leaves it absent;
explicit `false` and `true` remain Boolean values. There are no Cherri defaults
that manufacture native keys.

The original metadata declares defaults of `set` for operation, `on` for
Theater/Water state, `off` for Ping lights, and `true` for Show When Run. These
are source metadata, not additional serialized values inferred from an omitted
key. Operation and Ping lights remain required in this initial authoring subset.

The enum metadata advertises Ask, but no exact Ask wire observation was qualified
for this component. Named enum arguments are limited to literal native cases;
unsupported values, numeric indexes, dynamic enum attachments and the reserved
`unknown` case are not promoted to named authoring. Existing lossless import
retains unsupported original shapes.

## Original evidence

`nano-settings-observation.json` contains a bounded projection of original iOS
metadata, three current provider records and twelve sanitized action witnesses.
The twelve occurrences represent three action identities, not twelve new
actions.

| Source | Identity |
| --- | --- |
| Original public ToolKit registry | `docs/apple-runtime/macos-27/toolkit-registry.json`, SHA256 `79274716b2ec5f6f92f1a698acc839db789ebc81ee6ec116648bad05b4f7197f` |
| Original ActionKit parameter metadata | `docs/apple-runtime/macos-27/parameter-encodings.json`, SHA256 `9b153807299ae503ed2f9f665ab17ffbe650a4f6defec9f81eb0deac5a9e7969` |
| Current 432-record ActionKit provider capture | SHA256 `26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3` |
| Original iOS 27.0 / 24A434 NanoSettings `Intents.intentdefinition` | 73,113 bytes, SHA256 `61482e5cd7b74c5d9470217810f45a176572648dcccabecd628c454790a6a6f5` |
| Sanitized original shortcut shape ledger | SHA256 `032d0a5d9aee77031c1b7458cc076cda7b38bb115b5c8a4a4619d6b8a0c73d52` |
| Private original source 26 | SHA256 `5a356f0a0e93a14a8242f6c9880fc3add2706966c085d58b9bfaa42907c7d351`; Theater indices 511/1109/2058/2271, Water 515/1113/2062/2275, Ping 513/1111/2060/2273 |

The original iOS file is under
`System/Library/PrivateFrameworks/WorkflowKit.framework/BundledIntentDefinitions/com.apple.NanoSettings/Base.lproj/Intents.intentdefinition`
inside the observed runtime. It was read as a file; no framework was loaded and
no simulator was launched. Its exact `INIntentClassName` fields independently
match the public registered identities. Source files remain in protected,
hash-verified custody on GCP and Mac2; the public fixture excludes private
workflow UUIDs, names and values. The Ping witnesses establish a string state
shape, not a published private state value.

The current definitions conservatively restrict named authoring to the
non-macOS target. This is a qualification limit from the observed iOS source,
not proof that these actions are universally incompatible with macOS. The
retained definitions contain no per-action minimum OS version. The runtime
version, framework minimum version and metadata tool version are not used as
invented action minimums.

## Canonical integration and verification boundary

The definitions live in the original canonical action map, with their two
enums registered locally by `newAppleWatchSiriKitAction`. The existing catalog
export and schema generator propagate them to consumers; there is no second
manual catalog. The original automatic parameter encoder and UUID generator
are reused. No generic parser, importer, descriptor codec, control-flow,
Nothing, output-mode or UI behavior is changed.

The focused test source compares original identities, parameter classes,
enum cases, defaults and no-output contracts, then checks both Legacy and V2
compilation, exact omitted/Boolean keys, compiler-generated UUIDs, complete
XML/binary lossless round trips, named import for supported states and raw
fallback for deliberately unsupported states. Synthetic negative cases are
labelled in the test source.

**Verification status:** the compiler component is qualified for the supported
source and wire forms above. The original build, 541-entry catalog and derived
schema generation passed. The initial focused gate retains **71 named passes
and 7 named failures, including two failed parents**. Its unchanged receipt is
SHA256 `f991e577b86db2bd797a777cb28960952a5ef08f12c177f060764fc2ff1a22fe`.

A local required-nil guard repair and the exact enum projection oracle correction
were independently reviewed. [The affected-only Linux CI continuation](https://github.com/davidpovarsky/cherri/actions/runs/47413043530)
passed **all 21 required leaf cases plus three real top-level parents: 24 named
tests, zero failures, skips or unterminated tests**. It reused the unchanged
original generated schema, SHA256
`030353dc8b7c2fec74bb0e737aa908ed27ef7772ee235f839cc07c80fb9fc7ea`.
The earlier passing cases and prior App Intent/Delete suites were not replayed.
These counts overlap and must not be added together.

The CI checked implementation
`e58a05d42e605f62511ca034dc5ef8313567a037` with Go 1.24.13 on Linux.
All 8,810 physical source records were unchanged before and after; the 14 owned
commands exited successfully and left no owned process groups running. The
original CI receipt is SHA256
`361f27ba765b7836bc9e6cf152800acf8f01379cd9e8680b23ada5fdfd8d1e90`;
the independent intake is SHA256
`31cc0a662c4398656d4d56235337b9e5ea858978283d58841b9f28960e2704c8`.
The CI controller commit is
`3534ec7e7ba3ce0600d0ac76623d7105e0463aa6`; the original artifact archive is
SHA256 `4d9ae8533b34427221601aebb525f75d62b504d95375759508e48ea73ad5bd0d`.
Shared consumer integration and broader product/release acceptance remain
separate owner-controlled gates.

Native action execution, Apple signing, installation and device acceptance are
**NOT_RUN**. Structural and compiler checks must not be reported as execution
on an Apple Watch or iPhone.
