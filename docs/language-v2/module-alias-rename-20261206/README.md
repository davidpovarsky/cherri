# Rename a source module alias

`Service.RenameModuleAlias(uri, version, line, column, newName)` proposes an atomic current-document rename of an authored import namespace. It returns the complete proposed source and ordered `TextEdit` values for the caller's captured document version. The service does not apply the edits or replace any open document.

This component adds a separate API. Existing `Rename`, `RenameTypeSymbol`, standard LSP rename, the opt-in type-rename LSP route, mobile APIs and native editor integrations keep their existing contracts.

## Supported source operations

For an explicit import, select the name after `as` or an actual bound qualifier:

```cherri
import "./messages.cherri" as mail
let draft = mail.compose("Hello")
```

Renaming `mail` to `messages` changes only that alias token and the qualifiers which the original analyzer binds to that direct import.

An implicit basename alias can be selected through an actual bound qualifier:

```cherri
import "./messages.cherri"; // preserve this comment
let draft = messages.compose("Hello")
```

Renaming it to `mail` inserts exactly ` as mail` after the original path token and changes the bound qualifiers. The path literal, comments, spacing, semicolon and line endings remain byte-identical. The insertion has a zero-width original source span. Selecting text inside the path never selects the namespace. An unused implicit import has no selectable qualifier, while an unused explicit alias can be renamed from its declaration. A same-name request returns the unchanged source and zero edits.

The original parser and analyzer establish uses in function calls, declared-action calls, type annotations and enum expressions. This includes default arguments, nested control blocks and interpolation expressions. Lexical value shadows keep their names and source bytes; static type namespaces continue to use the original type binding rules.

## Version and coordinate contract

The caller supplies the exact open-document URI and version. The service holds its existing document lock through capture and validation, and rejects stale versions or inconsistent document identity.

Positions follow the existing service API: one-based line numbers and one-based rune columns. They are not UTF-16 columns. The implementation rejects out-of-range lines/columns instead of accepting the existing offset helper's clamping behavior. `TextEdit.Span` retains original byte offsets and source positions. Consumers must use their existing coordinate adapters; this component does not change those adapters.

## Source and semantic proof

The implementation captures the original parser's declaration, expression and type-annotation identities before expansion. It uses the unchanged authorized module resolver and current open-document overlays. It does not construct a second loader, infer permission from a graph key, or trust a file timestamp as source identity.

Before returning a proposal it reparses and reanalyzes the exact spliced source. The selected import alone may change its alias. The root retains the original supplied Program identity; its optional File follows the original resolver contract, while every dependency's actual source, resolved path, migration/builtin metadata and import edges must remain equal. Imported callable declarations, native action identities, enum domains/wire values, annotation meanings and unedited lexical references retain their original bindings.

The feature's qualification drives the original parser, analyzer, module graph and lowerer on complete before/after source pairs with deterministic UUID allocation. It compares every typed `ir.NativeWorkflow` field. An unbound imported function result uses the original allocator's `alias.functionResult` label, so renaming that alias legitimately changes this generated label and the names on its exact typed UUID references. The qualification helper derives those expected changes from the original declaration, source-call identity, dispatcher location, payload and result UUID. It also validates the original Number and Optional return adapters. Explicitly authored binding names, dependency calls, unrelated equal strings and opaque native payloads remain exact.

This helper exists only in the new test file. It does not run inside the editor API, normalize product output or add lowerer passes to a rename request. Every remaining workflow field is still covered by complete typed equality. These are lowerer and semantic results; serialized plist, Apple provider execution and native UI integration are separate acceptance work.


When an explicit `native.ref` occurs anywhere in the original root or resolved dependency ASTs, the qualification helper disables all serialized-envelope name exceptions. The original f-string lowerer can erase that reference's internal provenance marker, including after it passes through a binding. Explicit maps therefore remain exact; mixed cases which would require an ambiguous serialized-name exception remain unqualified by this bounded proof. This restriction belongs to the qualification helper and does not alter the production rename API or claim a new data-flow analysis.

## Refusals

Requests fail atomically for imported member names, comments and literal strings, invalid or colliding new identifiers, malformed or unresolved sources, incomplete/unproven namespace uses, unsupported expansion templates, builtin/migrated imports, inaccessible dependencies, stale document versions or dependency drift. Imported file bytes are never edited. Existing function, type, enum declaration names and enum members/raw values are not renamed through this API.

## Qualification and retained history

The scoped service component has **143 distinct accepted named test identities across 14 top-level methods**. This is the chronological union of the original focused runs below, not one 143-test invocation. The accounting retains parent and subcase identities, every earlier failure, and three explicitly superseded fixture names.

| Original cohort | Named RUN | PASS | FAIL | Observed boundary |
| --- | ---: | ---: | ---: | --- |
| Missing API baseline | 4 | 0 | 4 | Original service has no selected alias route |
| Candidate01 | 73 | 46 | 27 | New root Program/File identity bug and one invalid new shadow fixture |
| Candidate02 | 100 | 91 | 9 | Four generated-label graph leaves and one incorrect overlay oracle; four parent failures |
| Proof candidate03 | 0 | 0 | 0 | Compile-only failure in two newly authored DocumentID comparisons |
| Proof candidate04 | 39 | 32 | 7 | Four unsupported Optional fixture expressions and one incorrect raw-flag fixture; two parent failures |
| Five fixture corrections only | 11 | 11 | 0 | Original Optional grammar, actual exact raw parameters and Optional adapter negatives |
| Explicit-name failed leaf only | 2 | 2 | 0 | Complete original graph and exact source edits |
| Transitive-name failed leaf only | 2 | 2 | 0 | Dependency bytes and complete graph retained |
| Two implicit-name failed leaves only | 3 | 3 | 0 | Zero-width alias insertion and complete graphs |
| Corrected overlay leaf only | 2 | 2 | 0 | Authorized overlay precedence and genuine external-disk denial |

Already accepted leaves were not replayed after their unrelated siblings failed. The compiler-only candidate03 has a nonzero Go exit and zero test methods; the table does not recast that setup failure as a test pass.

The actual producers used the existing Go 1.24.13 toolchain and original parser/analyzer/resolver/lowerer. The final custody audit independently reapplied the retained UTF-8 edits, checked original rune and UTF-16 positions, and compared **41 accepted complete workflow graph pairs**. Two further complete pairs are explicitly negative: their original source contains native references whose serialized provenance is ambiguous, so the bounded qualification proof refuses the generated-name exception. They are not counted as accepted graph pairs.

The final source remains `module_alias_rename.go` SHA-256 `50f99600b1ecde0f62a6f2410f722a40e98fbb172206ea9efae66ef7a2f07608`; the qualification file is `3bac1c870636870c474f0d5ab52ecd7aeb76b899f3726e6d0833ae1e8ac99f03`. All **9,570 original tracked file bytes and modes** match base `c7291c38b8ac6e45c2fc9778c714688783231e30`. The audit also matched all 529 input records across the ten retained execution archives.

The history preserves the source-causal root identity repair, original generated-label differences, the independent review finding about erased native-reference provenance, the conservative AST-wide repair, and each narrowly scoped fixture correction. An invalid root duplicate-name positive became a rejection control; the initial explicit-only implicit-alias refusal was superseded by the separately allocated implicit feature; and the invalid overlay oracle became a positive overlay-precedence test plus a real denial after that overlay closes. None changes an original compiler rule.

All raw outputs, exact source snapshots, full workflow pairs, producer receipts and independent review are delivered as intentionally versioned synthetic qualification artifacts. Byte-only packaging audit errors are retained separately and supply no test credit. No private corpus, account content, credentials, build cache or compiled product is included.

This service API has no automatic LSP, mobile or native UI adoption in this change. Serialized plist, Apple runtime, application interaction, the original CI/56-gate/179-requirement matrix and release acceptance remain separate work.

Independent final review: `85ab20c24a52531335363297cfaa6a5a03ee3366cfdd9e920311ead413201d57`. The reviewer independently rehashed the original sources and execution archives, recounted the chronological outcomes, and checked all retained graph/source pairs without compiler, test or native replay. The earlier provenance finding and its source repair reviews remain separate originals.
