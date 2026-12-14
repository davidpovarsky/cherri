# Standard references over the authorized import closure

The LSP server now advertises `referencesProvider` and handles `textDocument/references`. This lets standard LSP clients reach the existing source-authenticated reference service. The versioned `cherri/findReferences` extension is retained unchanged.

## Contract

The adapter accepts the standard text document, UTF-16 position and required `context.includeDeclaration` flag. It obtains the current open version in the server's existing wire-order processing and calls `FindSymbolReferencesUTF16`, whose original lock, snapshot validation, lexical identity and authorized import closure remain unchanged. It returns only `Location` objects (`uri` and `range`); source text, versioned snapshot envelopes and editing authority are not sent through the standard response.

Coverage is the entry document and its authorized forward import closure. It does not scan arbitrary project files, reverse importers or unrelated open documents. This is deliberately narrower than a whole-workspace index. The separate extension still exposes its explicit coverage and immutable snapshots to consumers that need those details.

Standard character offsets past the logical line end clamp to that end. Invalid lines, negative values, malformed/missing fields, overflow and split-surrogate positions are rejected. The strict versioned extension still rejects clamped positions and stale versions. Positions without a proven authored symbol or incomplete analysis return null; existing diagnostics remain independent.

The [Microsoft LSP 3.17 References specification](https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/#textDocument_references) defines the request and `Location[] | null` response. The original reviewed upstream blob is `e7d2e030383c581e32b8abf1335542779feaf8e0`. The already qualified standard Position behavior is reused; no shared position, resolver, analyzer or source-edit validation changes are introduced.

## Qualification

The frozen new protocol fixture is SHA-256 `a7c4664e5f356a78d0c05b3ceba84bd2450fee645abd9cbdef00921e9d189ae7`. It uses independent authored token ranges and the existing independent UTF-16 decoder, rather than deriving expected locations from the service result.

- Original missing-route RED: 0 named PASS, 35 FAIL, 0 SKIP; raw `ca18ee62dc72c66d4f4ab76488457d0f00b941dc0961d696b371f73d2382e75a`.
- Same frozen fixture after implementation: 35 named PASS; raw `7446d3f0e8b0685aac412dd7179f97d1c3a199ea2387c899fac09888b3fb44a2`.
- Complete LSP package: 303 named PASS, zero failures/skips; raw `7348f563521b9b555a0f56153c5452a950ca86a0512409f8567924e1ba6aef4f`.
- Original reference-service cohort: 39 named PASS, zero failures/skips; raw `7b99d7902a1544685483a20e6d22ff91a505e2017346484a4025f329baf256e9`.

The focused 35 overlap the full LSP cohort and are not added. Counts include parent tests and subtests. Semantic cases cover local/parameter/type/enum identity, shadowing, assignment, the corrected repeat index, Hebrew/emoji/CRLF, include/exclude declaration, authorized dependencies, exclusion of unrelated importers, unchanged snapshots, current/stale full-sync, close/reopen, malformed inputs and standard-clamp versus strict-extension behavior. The existing capability contract increases from ten to eleven entries with an explicit new provider assertion; all previous assertions remain.

One actual CLI was built with the original Go toolchain and launched as `cherri lsp`. Its eleven response frames (plus the original diagnostic notification) independently verified standard references, document symbols, both includeDeclaration states, exact Unicode ranges, end-of-line clamping, no-symbol null, strict/stale extension errors and unchanged source snapshots. Binary SHA-256 `cfab878bdb6c5582c8c57d09ca62c37e736e7710027485979dd31238d848ef79`; raw stdout `e76d2c25a8e3497edd3e284081d0a5f0fa128418b62d67c1a8e25db2846e6dff`. Response frames are protocol observations, not eleven additional named tests.

Lior read the exact product source and cleared it. Source and HEAD stayed fixed throughout qualification. No Core, Native, device, full179 or release run is claimed.

## Evidence

`original-evidence.tar.gz` retains 758 exact producer, raw stream, source fixture and receipt members. Every member was read back and rehashed. Archive SHA-256 `9608328cbfe69555bbd2e08b74ed2650af0d5f05264f05c55521c9ea9fbcd149`. The CLI executable itself is retained in the bounded evidence workspace and pinned by its digest, rather than duplicated in this source archive.
