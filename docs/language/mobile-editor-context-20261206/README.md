# Versioned mobile editor requests

`CherriEditorRequest` exposes the existing language-service operations to the native editor using the same open-document lifecycle as Find References. The entry point accepts one JSON object and returns one allocated JSON string. Release it with the existing `CherriFree`.

The host first registers the actual source through `CherriAnalyzeVersioned`. It closes only the relevant URI through `CherriCloseEditorDocument`. Existing diagnostics remain part of that analyze path. The new request carries no source, root, overlay or filesystem grant and never opens or modifies a document.

## Request

All methods require this identity and position:

```json
{
  "method": "definition",
  "textDocument": {
    "uri": "file:///authorized-project/main.cherri",
    "version": 17,
    "sha256": "<lowercase SHA-256 of the exact UTF-8 source>"
  },
  "position": { "line": 3, "character": 16 }
}
```

This is an illustrative shape, not an execution receipt. Positions are zero-based UTF-16, including for Hebrew, supplementary characters and CRLF source. Negative coordinates, coordinates beyond the original line/file, and positions inside a surrogate pair are refused. Version and coordinates must fit signed 32-bit integers. The requested URI must exactly match an open document; equal versions with different source bytes are refused by the hash check.

The methods are `completion`, `hover`, `definition`, `signatureHelp`, `renameCapability`, `rename`, `renameTypeSymbol` and `renameModuleAlias`. The three rename operations also require `newName`. Queries must omit it. Unknown fields, missing required fields and a second JSON value are refused.

## Common response binding

Successful requests return `ok: true`, the method, the exact `textDocument` identity, and `documents`. Each source snapshot has the existing Find References shape:

- `uri`: exact original URI;
- `version`: integer for the exact current open overlay, or null for a source loaded from the authorized import graph;
- `text`: original UTF-8 source;
- `sha256`: SHA-256 of those exact bytes.

The original resolver determines the permitted dependency closure. The bridge retains the original parsed source used by that operation, under the service lock. Built-in definitions and migrated synthetic files are not exposed as original source snapshots. Every returned source range or edit must rejoin one of the returned original snapshots with exact byte, rune and UTF-16 boundaries. An operation whose destination cannot meet that condition is refused.

A service lock prevents an in-process source update from changing the query during resolution and result construction. It is not a filesystem lock. The response binds the exact bytes observed by the resolver; the native host must check them again before navigation or applying an edit. Window ownership, security-scoped resources and document access remain the host's responsibility. The request does not introduce a separate window-authorization token or grant authority to a caller merely because it supplies a URI.

Rejected requests return `ok: false`, `errorCode`, `error` and an empty `documents` array. They do not return a document identity, result or edit. Malformed wire input uses `INVALID_EDITOR_REQUEST`; a failed original operation or source/authorization check uses `EDITOR_REQUEST_REJECTED`.

## Original method payloads

| Method | Payload | Consumer behavior |
| --- | --- | --- |
| `completion` | `completion`: original URI, version, language version, schema fingerprint and completion items | Use each original optional text edit against the bound current source. |
| `hover` | `hover`: original `ok`, contents and optional range | A successful request with no hover returns nested `ok: false`. |
| `definition` | `definition`: original `ok`, destination URI and range | Preserve the destination URI and verify its matching source snapshot. |
| `signatureHelp` | `signatureHelp`: original `ok`, label, documentation, parameters and active parameter | Preserve the original parameter index and strings. |
| `renameCapability` | optional `symbol` | Select the exact supported operation before presenting rename. |
| `rename` | `documentEdits` | Original local variable, parameter or function rename. |
| `renameTypeSymbol` | `documentEdits` | Original explicit type or enum rename. |
| `renameModuleAlias` | `documentEdits` | Original explicit or implicit module-alias rename. |

Completion and the other original payloads use `internal/language/protocol` structures and their existing UTF-16 conversion. The legacy mobile exports retain their existing behavior; this additive export is the native document-context route.

## Source-bound rename capability

A present `symbol` contains `uri`, `name`, `declaredName`, `kind`, `range`, an optional original `declaration` destination, an optional `renameMethod`, and an optional refusal `reason`.

The symbol comes from the authenticated original reference index. Kinds include variable, parameter, function, type, enum, enumMember, moduleAlias and action. The native UI must use the returned `renameMethod` rather than try different rename operations after a refusal. Imported declarations have no rename method in the requesting document. Unsupported kinds also have no rename method. Absence of `symbol` means there is no authenticated symbol at the requested position.

`name` is the actual occurrence spelling. `declaredName` is the original declaration name. They can differ for a named parameter label, such as occurrence `value` and declaration `_value`. An implicit module alias has no invented declaration-name range inside the import string.

## Edit proposals

A successful rename returns one `documentEdits` entry:

```text
{
  textDocument: { uri, version, sha256 }, // exact original source identity
  source: string,                       // complete proposed source
  sha256: string,                       // proposed UTF-8 source hash
  edits: [{ range: { start, end }, newText }]
}
```

All edits must belong to the requesting current document, be ordered and non-overlapping, and reproduce the complete proposed source exactly. The bridge checks those properties against the original service result. It does not update the active service document, any overlay or a file. The host must recheck the current identity, apply the original edit proposal as one editor transaction, and then analyze the new document version. Another document is never silently edited.

## Source structure and acceptance boundaries

The service implementation extracts the existing operation bodies into helpers callable while the shared service lock is held. It retains the original resolver, analyzer, scope-aware rename logic and type/module alias validation. An inverse-extraction receipt records the exact original preimages; no language parser or symbol engine is duplicated.


The new real-document fixture exposed an existing scope-span bug for legal contextual binding names. For example, the parser accepts `let copy=original`, but the old service collected only Identifier tokens and fell back to the bytes `let `. The service now retains the actual token immediately following each original `let` or `var` token and joins it to the parsed binding. It leaves the parser's accepted grammar and the reference index's exact-source guard unchanged. Controls include `copy`, `let`, `var`, `while`, `in` and `type` under both binding forms, including the distinct opening/name tokens in `let let=...`.

Focused tests cover actual wire responses, original operation equivalence on new fixtures, imported definitions and types, overlay invalidation, authorization boundaries, source identity, strict coordinates, immutable results, concurrent document updates, named labels and versioned proposals. Private evidence preserves exact request/response/source JSON together with the producing source manifest and original Go output. Public qualification records their immutable hashes and any failed attempts separately.

Go service/JSON acceptance does not by itself establish C ABI linking, native UI behavior, Apple runtime acceptance or release availability. The coordinated native consumer and original Apple build must accept the final combined source separately.

## Recorded result

[Qualification](qualification.json) records 66 distinct accepted names in 11 parent methods: 39 final-source passes plus 27 retained boundary controls. The failed initial source-token observation and its isolated causal regression are preserved, followed by the affected-path continuation. The [fixture manifest](original-fixtures.json) pins all 135 original observation files. There was no replay of the accepted historical compiler, References, catalog or NativeWorkflow cohorts. Apple linking and native UI acceptance remain separate.
