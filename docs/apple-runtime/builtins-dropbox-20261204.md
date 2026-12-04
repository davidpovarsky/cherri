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

## Qualification boundary

The focused component gate will check canonical metadata, both authoring
frontends, exact native field types and absence, positive and causal negative
inputs, file-output bindings, and strict whole-workflow XML/binary import
round-trips through the existing hybrid/lossless pipeline. The original
all-optional V2 absent-parameter shape may require exact native fallback;
that preservation is distinct from named authoring support.

At source preparation, these tests are **NOT RUN**. Metadata and existing
archive observations do not prove Dropbox authentication, account access,
network behavior, UI presentation, file mutation, or action execution. No
Dropbox service operation, Apple runtime invocation, signing, simulator or
device run is part of this component. No per-platform minimum version is
claimed from the macOS inventory.
