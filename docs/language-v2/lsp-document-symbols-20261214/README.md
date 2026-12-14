# Standard local document symbols

The LSP server now advertises `documentSymbolProvider` and handles `textDocument/documentSymbol`. An editor can list declarations in its currently open Cherri document, including distinct declarations with the same spelling in nested scopes.

The service captures the local open document under a read lock and parses that original text with the existing parser and lexer. It never resolves an import, enumerates another overlay, invokes analyzer expansion or uses reference occurrences as declarations. Every result must match the complete name-token span and text in the same original document. Results are ordered by source offset and de-duplicated only by exact span.

## Protocol and display kinds

The wire result is a flat `SymbolInformation[]`: each item contains only `name`, `kind` and a local `location` with the exact UTF-16 name-token range. Flat results are supported without hierarchical-symbol negotiation by the [Microsoft LSP 3.17 document-symbol specification](https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/#textDocument_documentSymbol). The reviewed upstream specification blob is `3ccab548296a8d3a086c4c70c1854063c4fde11b`.

Only kinds from the original LSP 1–18 set are emitted:

| Authored declaration | Display kind |
| --- | --- |
| Shortcut | File (1) |
| Explicit import alias | Module (2) |
| Copy block | Namespace (3) |
| Type alias | Class (5) |
| Enum | Enum (10) |
| Function or action | Function (12) |
| Mutable binding, setup, parameter, loop/block parameter | Variable (13) |
| Immutable binding or enum member | Constant (14) |

LSP has no dedicated type-alias kind. **Class is a generic display category here; it adds no class or nominal-type semantics to a Cherri alias.** These navigation locations do not grant scalar or structural edit authority.

The authored contents of copy blocks appear once before expansion. Built-ins, literal text, comments, ordinary references and declarations synthesized by macro expansion are excluded. An explicit import alias is local; declarations inside its dependency are not returned.

Missing/malformed/unknown/closed documents return invalid-params. Empty or incomplete/unparsed source returns an empty array. Close/reopen and the current full-sync version are honored.

## Qualification

The frozen new regression file is SHA-256 `ace8db320e7a5d3f43127afd48c5ccd29cb022369f447252f6b3fb57047a1afd`. All seven authored-source fixtures were parsed by the original parser before route qualification.

- Original RED: **0 named PASS / 12 FAIL / 0 SKIP**; missing route/capability, with valid fixture syntax.
- Same frozen regression after implementation: **12 named PASS**, zero failures/skips.
- Final complete LSP package: **268 named PASS**, zero failures/skips.
- Final original scope/reference/repeat service cohort: **112 named PASS**, zero failures/skips.

The two final commands have 380 distinct named identities including parent tests and subtests. The focused twelve overlap the final LSP cohort and are not added. Raw final logs are `40253e2a3f647b9f55b957e3029454320b60c717e2d55014dd7b977088302b97` and `c4f8c9bd4b9ca324d376b1e6cd1157d0e297be878e61413341422ffab5f8bff6`, respectively.

The tests execute real framed `Server.Run` requests, independently decode returned UTF-16 positions to authored byte ranges, preserve shadowed names, verify Hebrew/emoji/combining marks/CRLF, exclude imported and unrelated documents, compare reference snapshots before and after, and exercise current/stale full-sync and close/reopen. The existing exact capability test changes from nine to ten entries and explicitly requires the new provider; all prior assertions remain.

No source or HEAD changed during qualification. This is language-service acceptance, not a new Core, Native, physical-device, full179 or release run.

## Evidence

`original-evidence.tar.gz` retains 543 exact raw logs, protocol streams, source fixtures, producer scripts and receipts. Every archive member was read back and rehashed. Archive SHA-256: `6f7288bdefc05690b251ee54171fb9fa8396878e58cdea7c7c4ec346f2f2b325`.
