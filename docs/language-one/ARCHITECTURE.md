# One front end

[The specification](SPEC.md) defines the language. One currently ends at syntax.
All package paths below are relative to `internal/language`.

## Entry

- The root CLI calls `edition.Resolve(path, flags...)` through `edition_cli.go`.
  Empty ID preserves prior dispatch. A mismatch fails before any compiler runs.
  The paired launcher checks selection before removing its compiler option.
- `check --edition=one` checks syntax only. JSON reports the stage, validity
  and diagnostics. `format` and `fmt` support stdout, --check and --write.
  Keep E_ONE_UNAVAILABLE for compilation and debug until the backend verifies
  complete output. Never pass a One source to a compatibility parser on error.
- The V2 service keys module analysis by `edition.Key`, registry and macros,
  revalidating the dependency graph. One has no shared mutable parse cache.
  A host must also key semantic results by dependency and target facts.
- In the module resolver, check editions before migration. `edition.CheckModule`
  searches within the existing workspace root. Preserve authorized file handles
  and snapshot identity. One linking still needs export, cycle and scope checks.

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

## Next stages

Add an edition-specific visitor under analysis. Bind names and resolve calls
from the shared schema. Store types, effects, presence and flow facts by node
or source identity. Hand the checked graph to the existing IR and lower layers.
Keep source spans through specialization, serialization and debug mapping.
Importer and converter should emit this grammar, then reparse and verify it.
Editor services should use the same immutable parse and diagnostic spans.
