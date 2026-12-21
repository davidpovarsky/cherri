# Standalone original-Pure Maps extension

Status: all seventeen distinct original-Pure fixture outcomes are qualified at the bounded wire-profile scope, with 34 portable methods passing and no skipped methods. The first three accepted outcomes were reused unchanged. Only the fourteen pending inputs were compiled in this continuation; the original 112-file Pure source and its existing binary remained unchanged.

This optional module adds four authoring declarations for three observed native Maps operations and nine distinct fields. It uses the original Pure compiler and original extension-pack reference/capture helpers without changing them. It does not modify the assembly, consumer locks, native catalog or generated compiler registry.

| Authoring declaration | Observed native intent | Output and arguments |
| --- | --- | --- |
| `pureShowPlacesInMaps` | `com.apple.Maps.MapsShowPlacesInAppIntent` | Native void; places and attributes are prior output references, languageId is text. |
| `pureStartMapsNavigation` | `com.apple.Maps.StartNavigationIntent` | Native NavigationSessionEntity represented by the existing variable profile; origin and destinations are references, transportation is an observed dictionary, preferences is an optional reference. |
| `pureStartMapsNavigationReferences` | same StartNavigationIntent | Separate exact attachment profile for dynamic transportation. |
| `pureUpdateMapsNavigation` | `com.apple.Maps.UpdateNavigationIntent` | Native NavigationSessionEntity; navigation and waypoints are references. |

Include `Maps.cherri` with original `#include` syntax. Pass the matching original `#ref` descriptor as the first argument. `encode_maps_values.py` reproduces the exact three descriptor dictionaries and five observed transportation dictionaries from the retained metadata; it does not rewrite a workflow. Transport options are driving, walking, transit, cycling and any, each with its observed `{identifier, value}` dictionary.

Every call requires a unique `const` identity binding so the original compiler creates a per-occurrence UUID and name. The Show Places declaration deliberately has no output type. Its binding is an unused identity anchor; `verify_maps.py` rejects any ActionOutput UUID/name or variable consumer of that anchor, including nested values in unrelated actions. The guard requires exact descriptor strings and keys, exact native parameter keys, unique producer UUIDs/names, earlier producer references and the original UTF-16 text-token rules.

Array and entity parameters are reference-only in this original-Pure profile. A synthetic text producer can establish wire provenance in a fixture; it does not establish native Maps entity or array validity. Literal arrays are unsupported: original Pure's additional-parameter serializer wraps arrays, and the extension must not patch that output into a different native form. The native catalog's empty-array profile and its rejected nonempty arrays are not inherited as Pure authoring support.

Run the guard on the original unsigned artifact before any integration. It reads at most 16 MiB, bounds actions/nodes/depth, rejects cycles in in-memory input, and leaves all input bytes unchanged. Its result is only the bounded Maps wire/profile check; other action parameter semantics are outside that result.

No Maps app, provider, account, location, entity, options query, navigation, simulator, signing or shortcut runtime call is part of this component. Native metadata is reused from immutable PR56. The original Pure source, original helpers, assembly, sources and dependencies remain unchanged.

## Qualification commands and limits

`run_original_pure.py` requires the exact qualified macOS arm64 original binary and its original 112-file build receipt. A caller must first obtain the current exclusive compile-slot/resource admission. The runner accepts only fresh output directories and explicit fixture phases; its `candidate` phase excludes the first three already-qualified inputs. Each original compiler call has the unchanged 30-second capture limit.

The portable verifier tests require a custody-bound case set, not invented substitute output: set `CHERRI_PURE_MAPS_CASE_SET` to a directory containing `index.original.json` and its original unsigned files, then run `python3 -B test_maps.py`. The thirty-four methods include complete action comparisons for all five transport options, dynamic attachments and Hebrew text, nil/omission and repeated occurrences; descriptor/parameter/UUID/name/order/void tampering; array and entity boundaries; UTF-16, cycles/depth/size, immutability and two actual guard CLI assertions. They never invoke the compiler or any provider.

Retain the original first-phase zero-call operational-prefix failure alongside the corrected attempt. Original compile/signing/Apple execution results are separate: this extension performs compile and byte checks only, and no signing or Maps execution.

## Completed continuation

The first pending batch stopped after ten actual calls because its test manifest expected the dynamic transportation string to reach wire validation. Original Pure correctly rejected the text argument at compile time with `Invalid value "walking" (text) for argument 'transportationType' (variable).` No unsigned file was emitted. The manifest now expects that compiler refusal, and the existing portable diagnostic test also asserts the exact type error and absence of an artifact. No module, guard or original compiler semantics changed. The four inputs not yet executed then completed in a second batch; neither the first ten inputs nor the earlier three were replayed.

The custody-bound 17-case set preserves all original receipts, including the first batch's original nonzero result and earlier operational failures. Complete positive action graphs cover all five native transport options, dynamic references with Hebrew text, optional fields and repeated occurrences. Negative output artifacts retain their original bytes and are rejected by the frozen guard. All 34 portable methods passed once against those artifacts. The separate [qualification record](qualification.json) includes source and output hashes, original receipt identities and the exact scope of this acceptance.

This component qualification does not establish adoption by the assembled package or consumer. Those remain separate composition work, as do Maps entity/provider/runtime acceptance.
