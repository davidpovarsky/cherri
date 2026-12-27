# One front end

[The specification](SPEC.md) defines the language. The supported subset now reaches the shared Shortcut backend.
All package paths below are relative to `internal/language`.

## Entry

- The root CLI calls `edition.Resolve(path, flags...)` through `edition_cli.go`.
  Empty ID preserves prior dispatch. A mismatch fails before any compiler runs.
  The paired launcher checks selection before removing its compiler option.
- `check --edition=one` compiles in memory, including graph validation.
  JSON reports the stage, validity and diagnostics. `build` and `compile`
  atomically publish an unsigned .shortcut only on success. `debug` uses
  the shared simulator, with the same One compiler and source lines.
  `format` and `fmt` use `analysis/one.Format` to normalize resolved action
  names and labels. If binding fails, only syntax formatting is available.
  Never pass a One source to a compatibility parser on error.
- The V2 service keys module analysis by `edition.Key`, registry and macros,
  revalidating the dependency graph. One has no shared mutable parse cache.
  A host must also key semantic results by dependency and target facts.
- In the module resolver, check editions before migration. `edition.CheckModule`
  searches within the existing workspace root. Preserve authorized file handles
  and snapshot identity. Linking checks alias visibility, exports and cycles.

## Syntax contracts

- Construct `source.NewFile(id, uri, version, original)`. Pass it unchanged to
  `one.Parse` in `syntax/one`. `one.Scan` alone produces tokens and trivia only.
  Keep the returned snapshot immutable. Each parse owns its state.
- Every node implements `NodeSpan() source.Span`. Original bytes are half-open.
  Compare offsets with < End.ByteOffset. Use Position.LSPLine and
  LSPCharacterColumn for zero-based UTF-16. CRLF spans two original bytes.
- `Program.Tokens` ends in EOF. Kind names match the grammar. Text retains
  spelling. Value holds decoded RAW and CHUNK data. NL represents a logical
  break and can overlap a block comment. Comments are ordered source.Trivia.
- Lex and parse errors have codes and spans. Recovery resumes at a break or
  closing brace. Only editors may consume partial Body nodes. Limit recursive
  descent to 256 active frames and diagnostics to 64 per file.
- `Program.Body` retains top-level order. Import, Header, Setup and Definition
  preserve aliases, ordered fields and triggers, parameter defaults and bodies.
  Type.Units is a union. Unit has a path and type arguments or record properties.
  Optional property and optional payload are independent.
- Statements are Binding, Assignment, Exit, Call, If, Loop or Menu. Control
  results use the same nodes in RHS position. Blocks and arms have ordered Body.
  Loop.Names follows source order. Exit.Kind distinguishes return and yield.
- Expression nodes are Token (numeric, Boolean, none, null), Path, EnumValue,
  String, List, Map, Group, Unary, Binary, Conditional, Index and Call.
  String.Parts interleaves Token values with *Hole nodes. Count decoded UTF-16
  for attachments. Preserve source numbers until the target codec is known.
- Calls retain ordered Argument values and optional Callback. An omitted label
  has zero Token. Duplicate labels, repeated keys and positional arguments
  survive parsing for schema and type diagnostics. Map.Pairs preserves order.
- `one.Format(parsed)` rejects errors, rewrites gaps using parser roles and
  verifies the new token stream, decoded text, breaks and comments.

## Binding and analysis

Action paths contain ordinary identifiers. `analysis/one.Parse` decorates
syntax failures with a catalog spelling for a recognized spaced title.
The CLI and editor use this same diagnostic and span. The syntax package
never consults the catalog. The editor uses the same One signatures for
action lookup, completion, hover and help. Fixes recheck the proposed edit.

`analysis/one.Bind` links each workspace-relative library once. It records
declaration tokens, module owners and call edges before checking recursion.
`Check` adds type, presence, literal, list length, position and completion facts.
These tables are local to one compilation. No pass mutates the parser snapshot.

Resolve catalog calls through the read-only `schema.DefaultOneCatalog()`.
Use `schema.NewOneCatalog(registry)` for an independent projection.
The view derives aliases from titles and projects parameter indices from the
original records. `schema/one.json` contains source overrides keyed by shared
callable name. Never duplicate wire schemas or change the registry fingerprint
to rename an action. `Program.Catalog.Lookup` maps canonical and alternate
names to a single view. Use `Call.View.Name` for display, `Call.Name` for
backend identity and `Call.Slots` for source order. Intrinsics and user
declarations have their own resolution rules. Structured control and raw
compatibility entries remain subject to the grammar and wire checks.

The formatter patches resolved spans from the end, rebinds and then calls
the syntax formatter. An old positional argument may need an explicit
label to keep its effects in order. See [examples](EXAMPLES.md).

Keep the source-order slot vector through emission. Labels, primary slots,
defaults, enum domains, block signatures and wire codecs come from the
same records as other editions.
The visitor specializes producer-dependent results such as the element of a
list. A custom direct descriptor must match a single supported catalog variant.
Unsupported schedules and wire codecs are diagnosed before publication.

Branches and menu arms start from independent snapshots of presence facts.
Intersect continuing paths and invalidate writes from callbacks and loops.
Keep known injection separate from container cardinality. For a mutable
optional list observed without a proof, store a presence bit with each
write. Never infer that bit by reading a possibly empty list back. Preserve concrete
producer shape through immutable erasure for fallback tests. Unknown shape
requires an explicit conversion. Bound discrete values after folding and
before dynamic reads or repeats.

## Lowering and verification

`lower/one.Lower` accepts a checked program and the shared backend session.
It passes semantic values and resolved calls to the existing encoders and
uses native IR actions and backend control builders for generated operations.
Keep effectful operands in source order. Snapshot a mutable read before a
later write, keep fallback effects in the selected branch and guard unproven
positions before reading. Nested list results need a carrier across Repeat.
Decode carriers at typed projections. Reject lossy native consumers.
Forward a folded nested arm into the surrounding result exactly once.
Non-tail function returns use a completion flag local to that expansion.
Emit Nothing on fallthrough when an action could pass an implicit result.

`one_compile.go` owns the canonical session, stable UUID stream, source
registration and final graph check. Source lines follow parameter maps through
serialization. Numeric coercion preserves that map identity. Imported expansions use the entry call site in the single-file
debugger. The session opts out of automatic launch surfaces for One only.
Setup questions bind to action IDs before the backend resolves final indices.
`native.workflow` accepts canonical binary archives through the graph check,
preserves bytes and cannot run as authored One in debug.

The current boundaries include Text setup slots, direct catalog descriptors,
scalar native parameters, measure, scalar cache and bounded page callbacks.
Use the shared cache resolver and emitter for TTL, scope and privacy policy.
Page callbacks run through the canonical session with a validated native page
binding and the enclosing loop depth. Structural caches, item selectors,
hybrid import sidecars and dynamic decimal parsing remain open.
Keep these limitations explicit. Only enable a new lowering with an executable
test of its wire contract and observable behavior.

## Conversion

Decode argument identity in the original edition before projecting to
One slots. Preserve order through captures when a later primary has effects.
The writer retains the original line table and matches One's fallthrough
semantics. The CLI uses `shortcutcompare.CompareOneGraph` for graph identity.
It does not apply the earlier display normalization. See [conversion](CONVERT.md)
for the separate bounded simulator comparison and exact archive contract.
