# Notes workflows and filter compatibility

This addition binds 37 discoverable Notes intents to the existing Cherri action engine, generated schema, compiler, strict importer and semantic decompiler. The combined candidate catalog contains 713 definitions. The integrated product remains separately qualified by its integration and Apple acceptance gates.

## Original source

The installed Notes 4.13 metadata and original ToolKit registration determine the identifiers, parameter order, types, optionality and platform bounds. The checked fixtures are public system metadata and synthetic parameter states. They contain no user notes or provider results.

| Fixture | SHA-256 |
| --- | --- |
| `extract.actionsdata.json` | `cc3a2b31da7ef9b878479865d93f475798ea9e1c5c14b9cf37f74b506a21fbfc` |
| `registrations.json` | `370d4da316cad0987a1c708a31288abf95a10b7a8e5831086f6f32f82e926e67` |
| `native01.json` | `71c48dba0e334b23453c16f7007cf39815a10eec3353e5f1e71e93fffcb9ec56` |

The original bounded observation made 37 descriptor requests and 69 parameter-helper requests, covering 279 states. It retained 261 valid states and 18 refusals. Sixteen refusals are original enum cases without their native enum context; those acceptance gates remain open. Two literal `mentionText` states are unsupported. Three supplied mention references were accepted and normalize to the original `WFTextTokenAttachment` carrier.

Seven separately observed optional `OpenWhenRun` Boolean fields bring the authored parameter positions to 76. They are recorded in the original ToolKit registrations and are not counted as 69 helper-backed fields or replayed native observations. Supplied optional fields preserve their original value and type; omitted fields remain absent. No UI default is injected.

## Identity and compatibility

Three current Notes intents have older outer aliases:

| Intent | Original outer identifier |
| --- | --- |
| `AppendToNoteLinkAction` | `is.workflow.actions.appendnote` |
| `CreateNoteLinkAction` | `com.apple.mobilenotes.SharingExtension` |
| `OpenNoteLinkAction` | `is.workflow.actions.shownote` |

The current intent descriptor selects the current callable for these shared identifiers. Complete descriptor equality is required. Unknown or extended descriptors retain raw preservation. Descriptor-free older actions retain their existing include and parameter contracts.

The original Create Note descriptor contains exactly `AppIntentIdentifier=CreateNoteLinkAction` and `BundleIdentifier=com.apple.mobilenotes`. Its absent Name and TeamIdentifier stay absent. The other 36 descriptors retain their observed Notes name, bundle and TeamIdentifier. Generated catalog metadata preserves the same presence rules.

Entity, file and dynamic-option parameters accept qualified native references. Collection parameters also accept an explicit empty array. Arbitrary entity dictionaries, fabricated IDs and literal mention text are rejected. Original enum spellings are available for authoring; source serialization acceptance does not close the 16 native enum-context gates.

## Two distinct filter contracts

Live upstream `0a56df7d2072f61b94cc2be3ffd0486ce33678c3` defines the original three-argument API:

```cherri
filterNotes()
filterNotes("Last Modified Date")
filterNotes("Last Modified Date", "Latest First")
filterNotes("Name", "A to Z", 10)
filterNotes(nil, nil, 3)
```

Those calls retain upstream sorting, ordering, limit and array-result semantics. The recovered seven-field native predicate API is exposed as `filterNotesNative`; it preserves the original native factory, descriptor and independently optional fields. No argument-shape guessing is used. Both functions emit the original Notes filter identifier through Cherri.

Use the generated [action reference](../language-v2/actions-reference.md) or `cherri --action=filterNotes` and `cherri --action=filterNotesNative` for their complete signatures.

## Source and CLI qualification

The first new focused cohort exercised 25 parents and retained 3,136 distinct named passes, 54 failed leaves and their nine failing parents. None timed out. The failures exposed two product issues: the Notes enum-reference import hook was missing, and classic shared-alias selection ignored the current descriptor. Both were repaired. Invalid test inputs were corrected separately: older callables require their original documents include, and V2 explicitly discards an unused array result with its original Nothing action.

The targeted continuation ran all 54 failed leaves, new descriptor-corruption controls and the affected opaque-enum boundary. It passed with 576 distinct names, 621 appearances, zero failures and zero skips. The combined distinct pass-name union is 3,259; that union is evidence from the recorded scopes, not a new whole-suite run.

The authored [Legacy](../../tests/apple-notes-workflows-20261207/workflow-legacy.cherri) and [V2](../../tests/apple-notes-workflows-20261207/workflow-v2.cherri) examples each exercise all 37 new intents, all 76 explicit fields, 17 output labels, 23 references to earlier producers and nine Shortcut Input references. They compile through the actual CLI. A predecessor example initially reversed the intended Insert Note Link producer roles; its original failure is retained, and the authored examples were corrected to the native `linkedNote, target, useNoteTitleAsName` order while the declared graph oracle stayed unchanged.

The final CLI cohort passed 34 actual commands and 16 complete typed-root comparisons across XML/binary inputs, hybrid/lossless fidelity and both import modes. All 37 Notes actions retain `NATURAL_VERIFIED` in the hybrid plans. These comparisons preserve every header, action, value, numeric type, label, UUID and reference; they make no normalization exclusions.

A separate eight-command semantic CLI cohort passed four complete graph comparisons and preserved all 23 producer edges. That comparator permits only UUID bijection, unreferenced UUID changes and nonsemantic display-label changes. It retains all headers, parameters, numeric types, action ordering and reference targets.

The native filter's eight renamed API parents passed. The restored upstream filter examples preserve exact parameters, strict round-trips and rejection of unsupported argument shapes. The original per-entry catalog executor passed for all 37 new callables using the source-bound initial results and the two failed-entry repairs; it supplied no native/runtime credit.

The original shared App Intent descriptor gate passed all four controls (five named pass events). The original provenance gate passed after two missing historical commit objects were recovered byte-for-byte from an existing source clone. Its initial failure, the 1,809 original bytes and the repaired gate result are retained; no branch, history, registry entry or assertion was rewritten to obtain the pass. The 190 existing action provenance entries stay unchanged, with 39 new entries recorded separately after the implementation commit.

See [qualification.json](../../testdata/apple-notes-workflows-native/qualification.json) for immutable receipt hashes and exact scope. All initial failures remain failures in their original records.

## Boundaries and integration

No Apple action execution, user entity/options query, provider execution, Shortcuts launch, signing or device run was performed for this source qualification. Existing original native observations were reused. The 47 older Preview/Freeform/Shortcuts enum-context gates and 16 Notes enum-context gates remain open.

The shared schema and generated reference carry the new definitions. Native palettes, language services, Preview, SDK and website consumers must bind to the accepted integrated source; this document does not claim those binaries or deployments have already changed.

The source work belongs to [Asana Notes task 1221204495221507](https://app.asana.com/1/1219597879016953/project/1219603572114432/task/1221204495221507). Completion of source checks does not imply completion of all 56 gates, 179 requirements, native UI acceptance or release.
