# Original-source symbol references

## Contract

The original language service now exposes:

~~~go
FindSymbolReferences(uri string, version, line, column int,
    includeDeclaration bool) (SymbolReferencesResult, error)
FindSymbolReferencesUTF16(uri string, version, line, character int,
    includeDeclaration bool) (SymbolReferencesResult, error)
~~~

The first method uses the service's existing 1-based line/rune-column convention.
The second uses zero-based LSP line/UTF-16 positions and performs conversion,
version authentication, dependency authorization and reference collection under
one service lock. Native callers should use the second method.

The implementation uses the original parser, module resolver, analyzer, lexical
scope resolver, resolved action identities, type annotations and enum domains.
It captures original AST identities before copy/paste expansion. The only new
analyzer capability is a read-only module-owned enum-domain accessor.

Supported authored symbols include local variables and assignments, function
names and parameters, named argument labels, setup variables, loop/block
variables supplied by the original scope resolver, type aliases, enum domains
and members, source module aliases, and declared actions and their parameter
labels. Namespaces, lexical shadowing, default-expression visibility, and
same-spelled enum declarations in different source modules retain their original
compiler meaning.

Results cover the entry document and its **authorized forward import closure**.
They do not search arbitrary files, unrelated open documents, reverse importers,
or the entire workspace. The response states
coverage: "authorized-import-closure" explicitly. A caller that manages a wider
workspace must enumerate and authorize its entries separately.

## Source and navigation guarantees

Every location contains its URI, exact source span, token spelling and
declaration flag. Locations are unique and deterministically sorted by URI and
byte offset. includeDeclaration: false removes declaration sites, including
the name of a function or a parameter. An implicit import alias has no invented
declaration at the import-path string.

Every returned document contains the immutable original text, SHA256 and its
captured open-document version; disk dependencies have a null version.
The service reauthorizes and resolves the closure for every request, so a changed
overlay, changed disk file, removed file or revoked path cannot revive cached
references. It does not mutate open documents or disk files.

The consumer must compare the returned URI/version or content hash with the
source it intends to display before navigation. If the displayed source differs,
refresh the request. Imported source can be displayed directly from the returned
snapshot instead of interpreting a dependency's byte/rune coordinates in the
current document.

Comments, ordinary strings, record property names, native/builtin symbols,
generated copy/paste nodes and unproven source occurrences do not acquire
symbol identity from spelling. A closure containing a migrated dependency is
refused because the original resolver does not provide a mapping from the
migrated AST to the authored Legacy text. Parse/analysis failures, unsupported
targets, stale versions, clamped positions and split surrogate positions are
refused rather than returning guessed or partial locations.

## LSP and native transport

The existing cherri lsp server handles the cherri/findReferences extension.
The request is:

~~~json
{
  "textDocument": {"uri": "file:///project/main.cherri", "version": 7},
  "position": {"line": 2, "character": 12},
  "context": {"includeDeclaration": true}
}
~~~

All fields above are required, including false/zero values. The response is:

~~~json
{
  "textDocument": {"uri": "file:///project/main.cherri", "version": 7},
  "coverage": "authorized-import-closure",
  "locations": [
    {
      "uri": "file:///project/library.cherri",
      "range": {
        "start": {"line": 0, "character": 9},
        "end": {"line": 0, "character": 13}
      },
      "name": "echo",
      "declaration": true
    }
  ],
  "documents": [
    {
      "uri": "file:///project/library.cherri",
      "version": null,
      "text": "function echo(value:Text)->Text{return value}\n",
      "sha256": "<SHA256 of the exact UTF-8 text>"
    }
  ]
}
~~~

The example describes the wire shape only, not an observed test output.
The original initialize capabilities and standard Rename behavior remain
unchanged. Invalid protocol fields/positions use error -32602. A valid request
refused by semantic/version/source checks uses error -32803.

The iOS C ABI exports CherriFindReferences(const char *requestJSON).
Its JSON request has exactly the same position and document convention as LSP.
Its response adds ok and, on refusal, error. The two result collections remain
arrays for an empty successful response. Release the returned C string through
the existing CherriFree.

The iOS C ABI also exports CherriCloseEditorDocument(const char *uri). Call it
when the last native view owning that exact source document closes, to remove
its shared overlay. It preserves every other open URI. The Swift document owner
coordinates multiple windows displaying the same URI; the service does not
invent a window ownership model.

The native application first updates the entry and any authorized source overlays
using the original CherriAnalyzeVersioned(uri, version, source) path. References
then use that existing shared service without opening an arbitrary path or
creating a second compiler. Native consumers must not reinterpret the new
zero-based UTF-16 request as the older one-based Cocoa bridge convention.

## Validation and acceptance boundary

The new protocol fixture was first executed against untouched production source
at a7c57b00feda0dabbb219f47227b6a6b8c4b361a; it failed with the original
Method not found response. A broken historical module-cache symlink was
identified separately; that environment-only attempt is not counted as a
baseline semantic result.

The focused service/LSP suite then passed 55 test identities. Its independent
expected source markers and UTF-16 range checks cover lexical shadowing,
declaration filtering, type/value separation, foreign function parameter labels,
same-name foreign enum ownership, authorized transitive imports, unrelated
importer exclusion, Unicode/CRLF, live overlays, modified/deleted dependencies,
malformed requests, stale versions and document closure.

Additional tests cover declared-action labels, migrated-source refusal, original
symlink/overlay authorization and the real in-process mobile response producer.
The final execution receipt and hashes are recorded in validation.json.

The prior PR58 acceptance evidence (143 identities and 41 full NativeWorkflow
pairs) remains intact and was not repeated. This delivery does not claim Apple
runtime execution, an accepted C archive, a complete native UI feature, full
compiler acceptance, or release distribution. The native application integration
owner performs the combined C archive/Swift/UI acceptance on Apple hardware.
