# Nested preview source maps, version 2

Direct action parameters inside authored V2 control bodies can now be edited through the existing mobile source-edit bridge. The compiler preserves the original source and supplies the exact byte ranges that produced each eligible native parameter.

This is an explicit opt-in contract. Existing callers retain version 1 and its original top-level-only boundary. The compiler and source-edit C ABI signatures are unchanged.

## Request and response contract

The document compiler JSON request accepts the optional integer `previewSourceMapVersion`.

| Requested value | Result |
| --- | --- |
| Omitted, `0`, or `1` | Version 1 with the existing eligibility rules |
| `2` with explicit V2 mode | Version 2 with direct calls in eligible authored control bodies |
| Any other integer | Error before compilation |
| A string, Boolean, or fractional number | Invalid JSON request for the integer field |
| `2` with empty, auto, or Legacy mode | Error; there is no dialect fallback |

JSON `null` follows the decoder's existing zero-value behavior and therefore selects version 1. The compile mode is normalized using the existing case and whitespace convention. Editing still requires the exact returned map mode, name, and profile.

For example:

```json
{
  "source": "if (true) {\n    wait(1)\n}\n",
  "name": "Nested parameter edit",
  "mode": "v2",
  "signed": false,
  "previewSourceMapVersion": 2
}
```

The response retains the existing `previewSourceMap` shape. Its `version` is `2`; its entries use the same action indices, action identifiers, call byte ranges, parameter wire keys, and argument byte ranges. The integrity hash is recomputed after assigning the version. Source, plist, document/revision, name, profile, and action-count binding remain mandatory.

The source-edit JSON request also accepts `previewSourceMapVersion`. A consumer editing a version 2 result must send `2` and the original returned sidecar. Omitted, zero, or one continues to require a version 1 sidecar. Mutating a version 1 sidecar to say version 2 does not opt an old request into the new path.

Consumers must retain the actual compiled source, unsigned plist, and sidecar together. They must not construct a map from the workflow or visual renderer. An older compiler rejects the new request field; consumers must bind this capability to the matching compiler build and preserve source on an error.

## Eligible source forms

Version 2 walks the original parser tree and enrolls direct action calls used as statements or binding values. It descends into:

- If and Else bodies, including Else-If chains.
- Menu case bodies.
- Repeat bodies.
- For-Each bodies.
- Those same control forms used as binding values.
- Ordinary authored blocks.

It does not descend into function declarations, copy bodies, call arguments, or callback blocks. Imported documents and raw/generated actions do not acquire editable origins. Generated control headers and condition materialization remain read-only through this parameter-edit path.

Eligibility is necessary but not sufficient. The existing canonical emitter must report the actual ordinary argument-to-wire write, and the existing editable-wire and scalar-value guards must accept it. Special builders, unrepresented parameters, and non-scalar/native attachments retain their existing read-only behavior.

## Provenance and edit implementation

The capture occurs immediately after parsing, before module resolution or analysis. This timing is required because copy/paste analysis mutates the parsed program in place.

The capture stores original call-node pointers and spans from the same document. The lowerer receives a private copy of this frozen membership. Equal offsets, a shallow copy of a node, or a later AST insertion cannot establish provenance. The unchanged original lowerer guard also requires the call's span to remain equal to the captured span.

The version 2 editor parses the complete original document and requires exactly one eligible call at the selected byte range. It then invokes the unchanged version 1 argument/expression validator on that exact authored call slice. The edited slice is spliced back into the surrounding original bytes. Comments, indentation, line endings, Unicode bytes, and the rest of the document are retained. No source is reconstructed from a plist.

All existing map guards run before the new service dispatch: version, dialect, profile, document identity and revisions, exact source and plist hashes, map integrity, sorted unique action indices and parameter keys, native action identity, action count, allowed wire key, scalar value, and range validity.

The integrity hash is an accidental-mutation check, not authentication of a C caller. The original trust boundary is unchanged.

## Evidence and integration boundary

The [bounded implementation evidence](evidence/nested-preview-source-map-20261205/README.md) preserves the failing baseline, the first candidate's copy-expansion failure, and the final focused result.

The final candidate executed 34 named passing test identities with no failures or skips. This includes real mobile compiler outputs and exact-source parameter edits for eight control forms, deterministic version-isolation checks, stale-document and forged-origin controls, excluded contexts, invalid version requests, and original-pointer membership checks.

The first candidate also executed all 133 named existing RP41, BRG28 native-document, and RP52 entrypoint source-boundary controls successfully. They were not repeated after the correction confined to version 2 origin capture. The final focused run and that earlier compatibility run are reported separately.

Swift consumer adoption, combined native-editor qualification, the full 56-gate and 179-item acceptance runs, signing, Apple-device interaction, and release promotion remain separate work. This component evidence does not claim those results.
