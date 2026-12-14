# LSP document highlights

Cherri's language server now supports the standard `textDocument/documentHighlight` request. An editor can highlight occurrences of the authored symbol under the cursor in the current document. The server advertises `documentHighlightProvider: true` during initialization.

Start the existing server with:

```sh
cherri lsp
```

Open and synchronize the document through the existing LSP document notifications, then send the standard URI and UTF-16 position:

```json
{
  "jsonrpc": "2.0",
  "id": "highlight",
  "method": "textDocument/documentHighlight",
  "params": {
    "textDocument": {"uri": "untitled:example"},
    "position": {"line": 0, "character": 5}
  }
}
```

For `let value=1\nlet result=value\n`, the result contains the declaration range and the same symbol's use range. Each item contains only `range`; the optional `kind` is omitted, so the standard generic Text classification applies. The shared reference index does not classify reads versus writes.

## Scope and positions

The adapter reuses `Service.FindSymbolReferencesUTF16` and its existing authorized import closure. It returns only locations whose URI exactly matches the requested document. Imported symbol identity remains supported, while locations in the defining module or another importer are omitted. Comments, string contents, lexical shadows and distinct type/value namespaces do not acquire matching highlights just because their text is equal.

A valid cursor without a proven authored symbol, or with incomplete/unavailable semantic analysis, returns `null`. Malformed positions, unopened or closed documents, invalid lines, and positions that split a UTF-16 surrogate pair are rejected. Character offsets beyond the logical line length normalize to that line's end, as required by LSP 3.17.

The shared source mapper now stops before both bytes of a CRLF line ending. It previously counted CR when clamping a column beyond the line, which could move navigation past the final symbol. LF, end-of-file, Unicode offsets and the existing treatment of a bare CR are preserved. The standard highlight result after clamping is tested against the exact result for a legal end-of-line position.

This request provides read-only navigation. The existing versioned `cherri/findReferences` response, document snapshots, edit validation and rename APIs are unchanged. It does not advertise a project-wide `textDocument/references` search.

## Verification

Base: `81c8229283efd826941dafa75a81ff17564dbacf`, containing the accepted FullSync repair from PR121.

- Actual original-route RED: 31 named failures from the absent capability and method, through the existing fragmented JSON-RPC producer.
- First implementation: 31 focused passes; the full package recorded 251 passes and one failure because its old capability-count assertion expected eight entries.
- That exact assertion now requires nine entries and explicitly requires the new capability. All original rename, workspace-edit and unknown-method assertions remain.
- Review identified that the draft's strict column rejection was inappropriate for standard navigation. The original failed/candidate runs are retained. A new RED run proved the standards gap and CRLF mapper defect: 3 named passes and 8 named failures, including their parents.
- Final LSP/source packages: **263 named PASS, 0 FAIL/SKIP**.
- Original service UTF-16/reference controls: **40 named PASS, 0 FAIL/SKIP** in a separate command.
- One actual CLI build and framed `cherri lsp` process passed with 12 response frames: capability, exact Hebrew/emoji ranges, CRLF clamping, split-surrogate refusal, unchanged custom reference snapshots, FullSync final source/version/hash, close and shutdown. Standard error was empty.

The 303 final named identities include parent methods and subtests across two commands. Earlier repeated results are not added. This is component/protocol and CLI acceptance; it does not establish native editor UI, Apple Core linking, full 56/179, signing or release acceptance.

Final package log SHA-256: `ff3bfada7b1c5cfade677a5d4e532de59fa08844acd5d74a47704104dd267155`.
Service log SHA-256: `7ef74c909f3d54b14e73587108102c448b5e8fb6e5ccd0b069056cdefda4e8ea`.
CLI stdout SHA-256: `6d798e1d7b702b1b28b937046969525ff566dfc5187e1dc0c488bac307f53657`.
CLI binary SHA-256: `df7c643cef10f5a9442856379033844b2396500d9eeceb71abdeba9bb28b5a4d`; the binary is retained outside Git.

`qualification.json`, `originals-manifest.json` and `originals.tar.gz` retain the actual results, synthetic protocol frames, failed attempts and producer inputs. Existing Find References task: 1221198731077985.

## Primary protocol sources

Microsoft's [document-highlight contract](https://github.com/microsoft/language-server-protocol/blob/gh-pages/_specifications/lsp/3.17/language/documentHighlight.md), blob `09bffce16e94f42256af28fe73b540540286beb8`, and [Position contract](https://github.com/microsoft/language-server-protocol/blob/gh-pages/_specifications/lsp/3.17/types/position.md), blob `49f13964bc12c6e65c35a349c33e7e3314245c60`, were read on 2026-12-14.
