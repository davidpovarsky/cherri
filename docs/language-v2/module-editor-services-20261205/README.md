# Imported-module editor services

This component adds editor support for functions declared in directly imported Cherri modules. Qualified function calls now expose authored hover information, named/default-argument signature help, member completion, and definition locations in the defining file. Imported action schemas retain their original signature and completion behavior.

The change is an isolated child of `284c145aae12778becb3aa4bcd52f7c0b972ac12` (PR36). Its acceptance is limited to the source, focused service/LSP checks, and build described here. It does not complete the original 56 gates or 179 acceptance requirements.

## Behavior and compatibility

The module resolver already validates allowed roots and reads dependency overlays. The service now retains its actual parsed `source.File`, module graph and migration status. Editor results use those parsed files and authored function declarations. They do not reconstruct source from a compiled workflow.

`Service.DefinitionLocation` returns a URI and source span. LSP uses the defining file URI and its actual UTF-16 coordinates, including Unicode paths and text. The existing span-only `Definition` method remains local to the calling document; existing mobile/native callers cannot mistake imported coordinates for a location in the current document. Rename remains a single-document operation.

Qualified lookup respects lexical shadowing, the actual direct import alias, function/action namespace ownership and the existing analyzer. An unknown qualified member cannot borrow a similarly named unqualified function or action. Migrated and builtin modules do not acquire fabricated file destinations. Completion edits only the member portion, preserves the alias, and excludes comments, literal text, type annotations and unsupported chained namespaces. Function precedence over same-named action schemas matches the analyzer.

## Authorized query cache

Every imported-document editor query still calls the original authorized resolver with the current disk files and open overlays. Only immutable analysis is reused after that authorization succeeds.

A hit requires the exact open caller document identity, URI, source and version; the private registry identity plus catalog and compiler-macro fingerprints; and the complete resolved graph, including paths, source hashes, parsed source bytes, migration state and import bindings. Open, change and close retire the caller cache. Changed content, overlays, transitive imports, registry state, unresolved dependencies and access denial miss the cache. No new loader, access root, mtime shortcut or permission bypass is introduced.

The first implementation re-analyzed the entire graph for every request. A retained, bounded measurement showed a substantial repeated-query cost. The repaired version still reauthorizes and resolves each request, then reuses matching immutable analysis.

## Actual qualification

All counts below are unique named Go test events, including parent tests and named subtests. They are not counts of independent product acceptance requirements.

| Cohort | Actual result | Meaning |
| --- | --- | --- |
| Original service baseline01 | 0 PASS / 10 FAIL | Seven leaf cases and three parents reproduced missing imported-function editor features on otherwise valid sources. |
| Candidate01 | 27 PASS / 5 FAIL | Two product leaves exposed type-position/member-edit defects; one Unicode fixture setup failure was retained separately. |
| Candidate02 | 76 PASS / 0 FAIL | Focused new services, real framed LSP and selected original regressions passed; later compatibility inspection still held acceptance. |
| Original builtin signature comparison | Original 1 PASS; candidate02 1 FAIL | Same assertion exposed loss of canonical builtin-module action signature dispatch. |
| Candidate03 | 57 PASS / 0 FAIL | Repaired builtin dispatch and focused module/LSP behavior passed. |
| Original imported action completion comparison | Original 1 PASS; candidate03 1 FAIL | Same assertion exposed interception of authored imported ActionDecl completion. |
| Candidate04 | 66 PASS / 0 FAIL / 0 SKIP | Final focused semantic/invalidation/protocol/compatibility cohort, unchanged source inputs. |
| Whole CLI build | Exit 0 | Original `go build -p 1` from the final candidate; no test replacement or workflow modification. |

The final cohort includes actual overlay edit, stale-version rejection, close/reopen, same-size/same-mtime disk edits, transitive dependency changes and denied symlink access. It also exercises real registry fingerprint mutation, defining-module type aliases, local shadows, unknown members, named/default/incomplete calls, UTF-16 spans and actual framed LSP responses. Original registry-lifetime and selected E01/E03 assertions remain unchanged.

The complete original failure logs, receipts, historical source snapshots, final source manifest and independent source review are retained in the accompanying evidence archive. The single Unicode fixture correction does not receive product-fix credit.

## Same-workload query measurement

The benchmark uses a real disk module with 50 authored functions, Go 1.24.13 on Linux amd64, GOMAXPROCS=2, and 20 measured iterations per query. The benchmark source is identical before and after the cache repair. These are bounded observations from this host and workload; they are not the primary compiler performance gate, a percentile study, or a general latency guarantee.

| Query | Candidate03 ns/op | Candidate04 ns/op | Candidate03 B/op | Candidate04 B/op |
| --- | ---: | ---: | ---: | ---: |
| Hover | 609,572,903 | 2,787,365 | 7,596,175 | 292,837 |
| Completion | 473,443,889 | 2,722,168 | 7,638,481 | 329,068 |
| Signature | 257,691,900 | 2,236,396 | 7,602,917 | 294,319 |
| Definition | 252,097,129 | 4,509,078 | 8,035,752 | 733,270 |

Both raw benchmark streams and receipts are preserved. A benchmark `run` event is not counted as a passing test method.

## Reproduction and scope

The exact commands, toolchain, source hashes, elapsed times and process exits are recorded in `qualification.json` and the original receipts. The final service/LSP cohort and the query benchmark are separate commands; the CLI build is a third command. No original global suite, Apple native producer or private corpus was rerun for this component.

The existing workflow files are unchanged. Relative to this component's intended PR36 base, the modified paths do not match the original Shortcut Corpus Analysis trigger. No hosted CI success is claimed from that absence. The parent PR36's original corpus run 47579850476 remains a separately retained failure handed to the primary owner; this component does not replace or downgrade it.

The shipped binary is retained in the isolated producer workspace with its hash in the build receipt. The Git evidence archive contains receipts and logs rather than the binary. Public synthetic sources and original evidence bytes are preserved.
