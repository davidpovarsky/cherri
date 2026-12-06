# Version-bound type and enum rename over LSP

This component makes the existing source-bound type/enum rename API available
through the original Cherri CLI language server. A client explicitly sends
`cherri/renameTypeSymbol` with a captured document version and a UTF-16
position. The server returns edits for that exact document version. It does not
apply the edits or write a document.

The implementation is an isolated child of PR54
(`59f551beba35082d64e68c567fbdfcced6e0468a`). The only change to an existing
production file is two dispatch lines in
`internal/language/lsp/server.go`. Removing those lines reproduces the
complete original server file, SHA-256
`e8f32ac6158e7a3497e4f689637903532cba7a3a07554ba9b37e012d62b8c8f8`.

## Client contract

The client first opens the source with the existing
`textDocument/didOpen` notification and keeps it current through the existing
full-text `textDocument/didChange` notifications.

For this source:

```cherri
type Label=Text
let value:Label="literal"
```

send:

```json
{
  "jsonrpc": "2.0",
  "id": "rename-type-1",
  "method": "cherri/renameTypeSymbol",
  "params": {
    "textDocument": {
      "uri": "file:///main.cherri",
      "version": 7
    },
    "position": {
      "line": 0,
      "character": 5
    },
    "newName": "Title"
  }
}
```

The result is a standard-shaped **TextDocumentEdit**, with a non-null version:

```json
{
  "jsonrpc": "2.0",
  "id": "rename-type-1",
  "result": {
    "textDocument": {
      "uri": "file:///main.cherri",
      "version": 7
    },
    "edits": [
      {
        "range": {
          "start": {"line": 0, "character": 5},
          "end": {"line": 0, "character": 10}
        },
        "newText": "Title"
      },
      {
        "range": {
          "start": {"line": 1, "character": 10},
          "end": {"line": 1, "character": 15}
        },
        "newText": "Title"
      }
    ]
  }
}
```

The client must apply the response only while that URI still has version 7.
The edits use the original source's zero-based UTF-16 ranges. Applying them in
descending source order preserves all other bytes, including comments, literal
contents and line endings. A valid request to retain the current name returns
an empty `edits` array.

All four request fields are explicit: URI, version, position and new name.
Version, line and character use LSP's signed 32-bit integer representation.
Zero is a real value, not a substitute for a missing field. Versions may be
zero or negative when that is the open document's actual version; equality with
the captured version is mandatory. Missing, null, fractional, nonnumeric or
out-of-range integer fields are rejected. Negative positions, positions beyond
the actual line or document, and positions inside a surrogate pair are rejected.

| Condition | Result |
| --- | --- |
| Valid current-document type alias or enum name | Versioned TextDocumentEdit |
| Valid same-name request | Same version and an empty edits array |
| Missing or malformed fields; unopened document; invalid UTF-16 boundary | JSON-RPC InvalidParams, `-32602` |
| Stale version; collision; reserved or invalid name; imported/member/value target; incomplete or unresolved source | LSP RequestFailed, `-32803` |
| Older server without this explicit extension | Existing MethodNotFound, `-32601` |
| Request after the existing shutdown boundary | Existing InvalidRequest, `-32600` |

A stale refactoring request is a refused request. This extension does not use
ContentModified to discard an ordinary queued request.

The existing `textDocument/rename` contract and initialize capability object
are unchanged. They do not implicitly acquire type/enum rename support. A
caller chooses this custom method explicitly; there is no automatic downgrade
to an unversioned edit and no workspace/applyEdit request.

The protocol shapes and error-code meanings follow the original
[language server protocol type definitions](https://github.com/microsoft/vscode-languageserver-node/blob/main/types/src/main.ts)
and
[protocol error definitions](https://github.com/microsoft/vscode-languageserver-node/blob/main/protocol/src/common/api.ts).
The retained read-only intake bound the exact definitions used before this
implementation. Existing protocol helpers remain unchanged.

## Source and ownership guarantees

The new handler uses the original Service.PositionFromLSP, the explicit
Service.RenameTypeSymbol API from PR54, and the original wireRange converter.
The server's ordinary dispatch loop is sequential and owns its private service.
The service revalidates the captured document version while holding the
document lock.

The original coordinate adapter deliberately clamps some out-of-range
coordinates and advances past a split surrogate. This is useful existing
behavior for other consumers but is insufficient for this explicit refactoring
contract. The new handler verifies that converting the returned original
position back to LSP coordinates exactly reproduces the requested line and
character. It adds no independent parser or source-coordinate implementation.

The service remains the authority for declaration identity and semantics.
Only names of current-document aliases and enums and their authenticated uses
are edited. Imported definitions remain read-only. Enum member names, native
raw values, unrelated value names, strings, comments and whitespace remain
unchanged. Authorized import overlays continue through the original resolver.
A changed overlay that invalidates the source causes a refusal.

This change contains no mobile/native consumer, parser, analyzer, lowerer,
serializer, source-map or rename-service modification. It does not change
standard Rename, initialize, position_wire.go, the original CLI entry, or any
existing test.

## Actual qualification

The recorded result is **113 distinct accepted named test identities** across
the retained cohorts: **84 new identities across nine new methods**, and
**29 original compatibility identities across seven unchanged methods**.
These counts include parent and subtest events. They are an incremental union,
not a single run of 113 tests.

| Original cohort | Actual result | Meaning |
| --- | --- | --- |
| baseline01 | 3 FAIL | Parent plus two real framed alias/enum requests returned MethodNotFound on the unchanged server |
| candidate01 | 79 PASS, 4 FAIL | The first handler exposed three invalid-position contract failures plus their parent |
| causal-position02 | 1 FAIL | A new negative control proved that line 100 could incorrectly select the real declaration on line 0 |
| position-fix03 | 14 PASS | Exact-coordinate fix; all eight positive source cases, affected malformed cases and the causal control |
| compatibility04 | 29 PASS | Seven original LSP methods, unchanged |

Every failure, original source archive, raw JSONL event, stderr and request/
response frame remains retained. No old test assertion was modified. Before
the first candidate, the new test file received additional raw numeric-ID and
32-bit version-boundary controls. The causal wrong-line control was executed
against the unchanged first handler before the new-handler repair and remains
unchanged in the final source.

The new tests cover declaration and use sites, forward aliases, contextual
enum members, value shadows, Hebrew, emoji, combining characters, LF and CRLF,
no final newline, malformed requests, exact version changes, close/reopen,
independent URIs, imported definitions, authorized overlays, collisions,
reserved names, incomplete source, no-op responses, notifications, large
numeric IDs and shutdown. Actual wire edits are decoded through an existing
independent UTF-16 oracle and compared with independently authored complete
source strings. Repeated requests and file-byte readback verify that the
server does not apply a rename.

The original CLI was then built once with Go 1.24.13 on Linux/amd64:
`go build -p 2 -o <owned-output>/cherri .` exited 0 in 63.631 seconds.
One invocation of the original `cherri lsp` entry exited 0 in 0.869 seconds.
It received 29 real input frames and emitted 21 responses plus five diagnostic
notifications. An independent Python client decoded the original Content-Length
framing and checked nine full-source versioned edit/no-op proofs and nine
explicit refusal cases, unchanged initialize and standard Rename behavior,
unchanged fixture files and the exact integer request ID 9007199254740993.

The original CLI receipt is
`b45a05f0709f0c134800990472cca8bd5d215aac50779d2398e40bfe7ae2850a`;
its original stdout is
`34d5660ab9d806c759750280cac1f0801a5bf52a364cce18b28dc193b80f96dc`.
The binary is retained in the owned execution namespace with SHA-256
`c7ac5e7aa2c1bfe817b768fbd2842b2069150bab2e55a28baad942041fd115a7`.
The complete source manifest was checked unchanged after the actual build and
stdio process.

## Evidence and limits

The delivery includes the original evidence archive, its member inventory,
the frozen source manifest, the chronological qualification record and the
independent source/evidence review. The original binary is retained separately
with its recipe and hash; it is not duplicated in Git. Synthetic source and
protocol evidence are public. Operational ownership records and unrelated
private Apple evidence are outside this public archive.

Independent review: accepted with no blockers by a separate real agent. The byte-exact [original receipt](independent-review.json) is bound to SHA-256 `b8f0415a4e7f0808e7b12cdccd181b291b730a45667eaf41c1ba514cf40d4ca3`. The reviewer independently checked all 13 frozen inputs, all 9,561 base Git objects, the 113-identity union, and the original CLI frames and nine complete-source edit proofs without executing tests or the CLI. Its initial archive-inventory assumption and corrected byte audit remain in the original evidence.

The scoped result establishes the explicit CLI/LSP component. It does not
establish adoption by an editor or SDK client, cross-file rename, native UI or
Apple runtime behavior, the original 56/179/330 gates, a performance gate,
main integration, signing, distribution or TestFlight acceptance. No such
producer was launched for this component.
