# Bundled Dropbox actions — 2026-12-04

## Scope and original sources

This component adds two canonical Go definitions: `getDropboxFile` for
`is.workflow.actions.dropbox.open` and `appendToDropboxFile` for
`is.workflow.actions.dropbox.appendfile`. The existing
`saveToDropbox`/`saveToDropboxPrompt` definitions remain unchanged. No
`actions/*.cherri` file or generic compiler, importer, enum checker or
serializer is changed. Both actions enter the existing authoritative map;
the original generator supplies compiler, mobile/editor, completion, docs,
Skill and Preview consumers during owner-controlled integration.

The bounded fixture `tests/apple-builtin-dropbox-metadata-20261204.json`
retains each complete original bundled provider definition, its public
ToolKit row, and its original parameter-encoding record. Sources:

- Native macOS 27.0 (26A428) provider inventory: SHA256
  `26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3`.
- Original ToolKit registry: SHA256
  `79274716b2ec5f6f92f1a698acc839db789ebc81ee6ec116648bad05b4f7197f`.
- Original parameter encodings: SHA256
  `9b153807299ae503ed2f9f665ab17ffbe650a4f6defec9f81eb0deac5a9e7969`.

The separately retained original shortcut SHA256
`3897b4331e8aad1d0c0a9ff771393fa7ad6727bd1516ded86b2e7e67737fc5c9`, action index 36, corroborates
the opening action identity and an exact Boolean pair:
`WFShowFilePicker=true`, `WFFileErrorIfNotFound=false`.
Its only other parameter key is `UUID`; the UUID value and all private
path/text/account values are excluded. The original source was read once
within the authorized scope and its hash was unchanged. No private input was
compiled or replayed. The append action currently has metadata evidence,
without an original exported shortcut witness.

## Parameters and omission

The public argument order of `getDropboxFile` follows the five native fields.
All are optional. A false `showDocumentPicker` plus `path` selects direct
retrieval; `selectMultiple` describes picker behavior, and
`errorIfNotFound` describes path behavior. These native visibility relations
do not authorize rejecting retained inactive fields: the original witness
contains picker=true and error=false together.

`appendToDropboxFile` requires a path and text, with optional `mode`
(`Append` or `Prepend`) and `newLine`. Its required-nil check is local to
this definition. It neither resolves dynamic references nor changes other
actions' requiredness.

No compiler default is assigned to any parameter. Omitted fields and explicit
nil optional holes remain absent. Apple's observed defaults are picker=true,
multiple=false, error=true, append mode=`Append`, and new-line=true; these
are documented values, not synthesized fields. Text fields use the original
native token-string codec and Boolean/enum fields use original scalar handling.
Both results remain consumable through the compiler's original generated
output references. No descriptor, bundle ID, team ID or UUID is fabricated.

## Qualification and remaining acceptance

The exact implementation commit `0c1a1628009cf2ac7878adafaf0337d4433261b8` passed the original hosted Linux component gate in [run 47416431969](https://github.com/davidpovarsky/cherri/actions/runs/47416431969). The separate fixed controller was `33c2aa983e1eb52086a3b0edeb3d98d69a8302ed`, using Go 1.24.13 on Linux amd64.

The original build, canonical catalog export and language-schema generator passed. The export contains 539 canonical entries and 423 distinct all-entry identifiers; these totals do not establish complete Apple coverage. All 8,812 physical source files were unchanged before and after. All 18 owned commands exited successfully, with their original stdout/stderr and cleanup receipts retained.

Exactly 214 leaf cases and 27 actual parents passed: 241 unique named tests, with zero failures, skips, unexpected or unterminated cases. The 176 strict whole-tree round-trip cells cover XML/binary import, hybrid/lossless fidelity and Legacy/V2 recompilation. The suite also verifies native scalar and dynamic-text wire types, omitted fields and nil holes, both file output bindings, canonical/derived schema metadata, causal invalid-input refusals and unchanged existing save callables. Counts are unique identities, not sums of repeated events.

The all-optional V2 absent-parameter shape intentionally retains exact native fallback. Explicit supported variants require verified named import; unknown native fields or mode values retain exact fallback and whole-tree equality. The generic importer and its absence behavior are unchanged.

Machine-readable qualification: [builtins-dropbox-qualification-20261204.json](builtins-dropbox-qualification-20261204.json). The complete original artifact has 78 verified members (40,807,953 bytes), ZIP SHA256 `eb593ad616c09c1bcb7d7b02226a85f1953efcff8615cf9f091b7898dd07caeb`. Original receipt: `0698717f475199ab6a56852bf96b2972f27f79e46430d39a0151ebea98ae4a1e`. Independent root intake: `d92d455107d48196868dc54f238b046911d16db6bfc18d6b0c7514991cb1351b`. Component-owner readback `dab010d3e940b53226984b327828ceab765ce564ca921a8bd37a6b16c12bf61e` verified those existing receipts without another test run.

This qualifies compiler authoring and exact native-wire preservation. It does not prove Dropbox authentication, account access, network behavior, picker presentation, file mutation or action execution. Apple runtime, Dropbox service execution, signing, simulator and device acceptance remain **NOT RUN**. No per-platform minimum version is inferred from the macOS inventory. Shared generated consumers remain subject to the integration owner's coherent generation and acceptance.
