# Maps places and navigation actions

This component adds three named App Intent actions from the installed Maps 3.0 metadata. It preserves the existing eleven Maps/location APIs. The candidate uses the original Legacy and V2 compilers, native descriptors, reference encoders, source provenance and strict whole-workflow import verifier.

The component is qualified for named authoring and strict import on the retained source. The original Legacy and V2 paths preserve the native transportation attachment/option carriers, and both reject unsupported entity literals before content promotion. Provider execution remains a separate acceptance gate.

## APIs and native boundaries

| Cherri API | Original intent | Ordered parameters | Original native result |
| --- | --- | --- | --- |
| `showPlacesInMaps` | `com.apple.Maps.MapsShowPlacesInAppIntent` | `places`, `attributes`, `languageId` | No declared output |
| `startMapsNavigation` | `com.apple.Maps.StartNavigationIntent` | `origin`, `destinations`, `transportationType`, optional `preferences` | `NavigationSessionEntity` |
| `updateMapsNavigation` | `com.apple.Maps.UpdateNavigationIntent` | `navigation`, `waypoints` | `NavigationSessionEntity` |

All three original actions are discoverable, have `assistantOnly: false`, and have no required capabilities in the retained installed metadata. The metadata uses wildcard availability. This is a source and parameter-state observation on the recorded macOS host, not an assertion that the provider runs on every Apple platform.

- `origin` is a native `PlaceEntity` or `CurrentLocationEntity` reference.
- `navigation` is a native `NavigationSessionEntity` reference, such as the output of `startMapsNavigation`.
- `places`, `destinations` and `waypoints` are native arrays of place/current-location values. The qualified named forms are native references or an explicit empty array.
- `attributes` and `preferences` are native enum-array fields. References and empty arrays are qualified. Nonempty literal lists are excluded from named authoring; the retained constructor routes did not establish a valid native array contract. Original native records remain available through exact import.
- `languageId` preserves original literal text and the original text-token carrier for qualified references. The compiler does not enumerate or validate a provider's available language identifiers.
- `transportationType` has five observed option identifiers: `driving`, `walking`, `transit`, `cycling`, `any`. Apple's literal serializer emits an exact two-key `identifier`/`value` dictionary. Qualified dynamic references use `WFTextTokenAttachment`.
- All nine fields preserve `ActionOutput`, `ExtensionInput` and named `Variable` references in the recorded native state constructors. This establishes the wire carrier, not the runtime type of an arbitrary producer.
- `preferences` has an original declared empty-array default. Omitting it or passing optional `nil` leaves the parameter absent; an explicit `[]` remains present.
- ToolKit's two `OpenWhenRun` fields are excluded from named authoring. Exact native import must preserve their original values and presence.

The compiler does not invent entity identifiers, construct a current-location entity from a string, query location services, launch Maps, or execute a navigation action during compilation or qualification.

## Example with actual producer references

The fixture is synthetic compiler input. The supplied value must contain native inputs suitable for Maps when a person actually runs the resulting shortcut.

```cherri
let supplied = getVariable(ShortcutInput)
let route = startMapsNavigation(supplied, destinations: supplied, transportationType: "walking", preferences: [])
let updated = updateMapsNavigation(route, waypoints: supplied)
showPlacesInMaps(supplied, attributes: [], languageId: "he")
```

The original compiler creates five actual references to earlier producer UUIDs in this graph: origin and destinations reference `supplied`; navigation references `route`; waypoints and places reference `supplied`. No hand-written UUID is substituted for a producer.

## Retained native evidence

The original reader is `tools/shortcut-runtime/probe_app_intent_metadata.py`, SHA-256 `5df21eb5f5681ecc6c2fb21bcd76fb2ae3a0acb2726c24f7cc8c785f08b38b21`. Installed Maps metadata is `5c489d0d5ff1a40acbd252d849d5cd60766b22ba4ae01254759a77d2f0f16eab`.

Phase 01 observed three exact App Intent descriptors, nine parameter-helper classes and six scalar states. Its original output is `testdata/apple-maps-navigation-native/metadata.json`, SHA-256 `d10bea6b40ca797fe12bee8414b73c4ff0273bccdff06e4d054422d8130543bc`. The language literal is unchanged; the five transportation literals use the native option envelope.

Phase 02 attempted exactly 55 predeclared constructions. The original output is `testdata/apple-maps-navigation-native/carriers.json`, SHA-256 `8519fda19c3f160811287886095d3a6250208ec0c72bd00ba9f11b14d00cf1cf`. It preserved 34 valid states exactly: 27 references, five empty arrays and two additional text literals. Twenty nonempty enum-array attempts raised an `NSString.valueType` exception through the tested link-value route. Reconstructing the previously observed driving envelope through a different whole-state initializer returned nil. These 21 outcomes remain explicit constructor-route limitations; they are not evidence that Maps or another platform cannot support such values. No alternate constructor was retried in that phase.

Phase 03 read method metadata for five classes already observed in phase 02. It made no state constructors or provider requests. The signatures supported a separately bounded phase 04 using the original enum member initializer, the observed whole-array initializer and the original serialized inverse.

Phase 04 constructed 48 member states and 20 whole arrays, followed by 20 inverses. Every member retained its original string. All 20 whole arrays and inverses failed the native parameter validity check. Sixteen single-item arrays serialized as scalar strings; only the four multi-item original/reverse arrays retained their complete typed array shape. The retained parameter definition was an opaque `WFParameterDefinition`, and the validator returned only a Boolean. The cause of rejection is not established. The component does not convert those scalars back into arrays, qualify duplicates, or infer that another Apple platform cannot support such arrays.

There were no Maps launches, location/entity/options/account queries, entity constructions, provider action executions, simulator sessions or signing calls. Native state validity does not grant runtime or complete product acceptance.

## Qualification and integration

The accepted set is **617 distinct named test identities across 13 methods**, including test parents, with **480 strict whole-workflow import cells**. This is the latest-identity union of separately retained cohorts; it is not one final full-suite run. The import cells cover original Legacy/V2 compilation, XML/binary inputs and hybrid/lossless import. They compare the complete typed workflow and preserve unknown or malformed native values through the original exact fallback.

| Retained phase | Actual result |
| --- | --- |
| Original missing-action baseline | 9 named failures. The Go stream reached package FAIL; the outer controller timed out before recording the process exit, which remains unknown. |
| First implemented candidate | 118 named identities: 101 passed and 17 failed. Failures established the transportation carrier/import and V2 entity-promotion seams. |
| Mac focused continuation | Resource admission stopped before any Go command; zero test events. |
| Initial Linux snapshot | Three setup exits failed before tests because original embedded/local-module dependencies were missing from the transfer. Only 13 exact files from the accepted base were added to close that snapshot. |
| First Linux cold build | The allocated 1 GiB process-group limit terminated compilation before any named test. |
| Allocated Linux continuation | Three commands exited 0: 596 named identities passed, none failed or skipped, and all 1,347 execution-source inputs remained unchanged. The process-group allocation was 1.5 GiB; assertions and selected tests were unchanged. |

The four original causal test bodies remain byte-identical. Earlier accepted named-authoring and unaffected reference controls were retained without replay. The final tests exercise all nine native fields, all three qualified reference kinds, optional omission versus explicit empty arrays, invalid values, literal/interpolated language text, unknown transportation envelopes, real navigation-session producer edges and preservation of unqualified `OpenWhenRun` metadata through exact import.

The ordinary CLI was also exercised on the two new fixture files once each. The five commands—build, build metadata, catalog and two compilations—all exited 0. The Legacy artifact contains four actions; the V2 artifact contains the same four actions plus the original empty-output `Nothing` action. Their complete typed action arrays match the predeclared oracle, including all three original descriptors, nine fields, exact parameter presence and five references to actual earlier UUIDs per graph. No shortcut was run.

```sh
./cherri reference-workflow-v2.cherri --mode=v2 --output=reference-workflow-v2.shortcut --skip-sign
```

The final candidate catalog contains 610 records. It is typed-identical to the earlier candidate catalog, and every prior 607 record remains unchanged. The original generator added only the three new schema records; all prior complete schema blocks remain byte-identical. These counts describe this isolated lineage, not a claim that the integration branch has adopted it.

Original Mac qualification used Go 1.26.5 on Darwin arm64. The source-identical Linux qualification and final CLI used the retained Go 1.24.13 on Linux amd64. Its 1,347-file execution manifest is distinct from the 14-file Mac component context: the documentation and two CLI fixtures were initially context pins outside that build snapshot. The CLI fixtures were then transferred separately with exact hashes. No language-service branch or alternative compiler was substituted.

The [qualification packet](../../tests/apple-maps-navigation-20261206/evidence/qualification.json) binds the source manifests, complete original streams, actual CLI artifacts, native observations, failure receipts and independent review. The documentation update follows execution and changes no compiler or test bytes. Operational ownership/resource records remain private; any public receipt projection explicitly identifies its original hash and omitted fields.

General CI, the original 56/179 acceptance matrix, Maps provider execution, signed device acceptance and release remain with their existing integration owners. Nonempty native enum/entity arrays and the two `OpenWhenRun` authoring fields are not accepted by this component.
