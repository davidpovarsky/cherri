# Exported module enums

This component completes qualified enum values and defining-module enum contexts in V2, together with their shared editor services. It builds on module editor services at `7ca54f29c0cf3ad698cb19de22850d5daa3431cf` (PR38).

Previously, an imported module's enum could not be used reliably as `lib.Mode.Red`, a qualified annotation or an imported function/action argument domain. A same-named enum in the caller could also be consulted instead of the defining module's domain. Imported enum navigation and contextual member completion were missing.

## Authoring

`lib.cherri`:

```cherri
enum Mode { Red = "wire-red", Empty = "", Unicode = "שלום 🍒" }
function echo(value:Mode = .Empty)->Text { return value }
```

`main.cherri`:

```cherri
import "./lib.cherri" as lib
let value:lib.Mode = .Red
text(value)
lib.echo(value:.Unicode)
text(lib.Mode.Empty)
```

The compiler resolves each member to its original string value. Empty strings and Unicode remain exact. The native serializer and lowerer are unchanged. The examples use the same syntax and individual forms covered by the retained compiler inputs.

A direct import exposes that source module's enum declarations. Importing the same module under two aliases retains one declaration identity. Two different source files with identically spelled enums remain different domains, even when some serialized strings coincide. An imported function or custom action takes its parameter domain from its own defining module. Caller declarations cannot replace that domain. A transitive enum may provide the context for an exported function argument, without exposing another module's imports as a new namespace.

Existing type aliases continue through their original resolver. The component adds no new parser syntax, enum registry, type-alias engine or lowerer. Invalid exports, members and incompatible source domains remain errors and do not produce native shortcut bytes.

## Editor behavior

The original service now provides the following for authorized source modules:

| Operation | Behavior |
| --- | --- |
| Namespace and type completion | Includes the direct module's enum declarations; preserves the original function/action contributions. |
| Member completion | Uses the exact source domain, including imported named/default/incomplete call contexts, and replaces the full identifier token. |
| Value and type hover | Shows the resolved original declaration and member value instead of inferring ownership from its spelling. |
| Definition location | Returns the actual defining file URI and original UTF-16 span. |
| Edits and invalidation | Reuses the original authorized resolver and immutable analysis cache with current document/overlay/disk state. |

Native registry domains retain their original allowed values and do not acquire invented file definitions. Migrated or builtin module targets are not exposed as original source locations. Span-only definition and rename keep their document-local contract. Lexical shadows, strings, comments, denied access and mismatched source domains remain closed boundaries.

Readonly domain snapshots copy member slices and retain the original declaration identity. Editor queries do not mutate source ASTs, expand the registry or load files through a new path. The existing resolver/cache, parser, lowerer, original type-alias implementation and LSP protocol handler are byte-identical to the component base.

## Actual qualification

**204 distinct accepted named Go test identities** were established across four separate, source-bound cohorts. These counts include named parent and child events. They are not a single 204-test all-green run and do not represent the original 179 requirements or all 56 gates.

| Retained cohort | Actual named events | Process result | Accepted contribution |
| --- | --- | --- | --- |
| `candidate01` | 81 run, 81 pass | Exit 0 | 81 |
| `service-candidate02` | 105 run, 105 pass | Exit 0 | 105 |
| `native-owner-and-c04-service03` | 18 run, 17 pass, 1 fail | Exit 1 | 17 original C04 service/CLI events |
| `native-owner04` | 1 run, 1 pass | Exit 0 | 1 corrected synthetic native-domain test |

The C04 cohort builds and invokes the original CLI. The compiler cases compare complete typed native workflow trees against original literal controls. Only action-owner UUIDs, typed ActionOutput UUID references and control-group identities are consistently relabeled; scalar types, parameters, output names, headers, list order and actions remain in the equality proof.

The final native-domain case performs four actual compiler calls: a literal control, the defining native enum value, and two invalid caller-only alternatives. Invalid cases must yield an error and no native bytes. No Apple device or shortcut runtime execution is claimed.

The independent reviewer read all eight production files and four new test files, rehashed the exact inputs and source archive, recounted the four original cohorts, and compared all 16 retained typed graph pairs (32 existing plist files). The reviewer ran no compiler or test producer. The original peer receipt is `independent-peer.original.json`, SHA256 `a8717368e8a737b91025f6bc052d440fde7aa4c3b5d7e695fbbcc4df8187ee5d`.

## Retained failures and repairs

All original source snapshots, raw output, execution receipts and diagnostic inputs are retained in `originals.tar.gz`.

- The original compiler baseline had 27 failures. It exposed missing module enum membership, defining-domain confusion and invalid values that reached native output. The diagnostic-path assertion was corrected to allow the actual caller path while still rejecting leaked imported paths.
- The original editor baseline had 15 passing and 29 failing named events.
- Before the first editor candidate, the unknown-member completion oracle was corrected: valid alternatives must remain available while hover/definition reject the unresolved member.
- The first editor candidate had 42 passing and two failing named events. A diagnostic-only run showed that an unfinished qualified member's trailing dot lies just beyond the recovered AST expression. The repair accepts only the actual adjacent dot and horizontal whitespace, with no intervening line or expression. Same-source aliases, different-source identical names and no-context-borrow controls are retained.
- The first native-domain fixture used the reserved function name `native`, so its literal control correctly failed with `E_DUPLICATE_NAME`. Only that synthetic name was changed to `nextImportedNativeChoice`; the production code and equality assertions stayed fixed. The 17 already-passing C04 events were not rerun.
- An early source edit guard detected seven matching hooks rather than the expected eight and stopped. Its partial-state receipt is retained; no producer ran against that intermediate state.

The 81-event compiler cohort precedes only the addition of pure readonly snapshot APIs. Its complete original core helper is an identical byte prefix of the final helper, and its four shared analysis hooks remain byte-identical. The final qualification records that source relationship explicitly.

## Evidence and source custody

`source-manifest.json` identifies the frozen 12 source/test inputs. `qualification.original.json` is the original producer snapshot, including its then-pending review field. `acceptance.json` adds the subsequent independent review and archive custody without rewriting that original record.

`originals-manifest.json` records every archived original member. The archive was restored into an isolated verification directory, and every member's byte length and SHA256 were checked against the original. The archive contains the original source packets, fixtures, plists, commands, raw logs, corrected and failed attempts, producer scripts, and independent peer receipt.

- Source manifest SHA256: `aad802ea8b7238d2bfc1b85cf654f366675c52c5b21115f8c203ac79cf17b55b`
- Original final qualification SHA256: `78271108065aed53feaed08f89f58b993f4d54258fdcd9ad9c89dd735e1c5c02`
- Archive SHA256: `3227d3408458cefef8fe868fb1cfa31679328b05437b5743b5cdfa565334a43f`
- Archive original member count: 611
- Total original member bytes: 1927030

## Integration boundary

The PR targets the existing PR38 component branch. No workflow is modified, bypassed or manually dispatched. Original workflow path/branch filters do not schedule the reserved global corpus, native or OpenMinis suite for this delta. The existing FN04 create-event workflow is guarded to its exact unrelated probe branch; any resulting skipped run is not a passing test.

This is qualified compiler/editor functionality on an isolated component branch. Assembled product integration, the original full 179/56 acceptance, primary B02 evidence, runtime/device testing, signing and TestFlight remain separate owned work.
