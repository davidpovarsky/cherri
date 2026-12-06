# Explicit current-document type and enum rename

This component adds the opt-in Go language-service method `RenameTypeSymbol`. It proposes a complete source edit for a type alias or enum declaration and the uses that the original Cherri parser and analyzer bind to that declaration. It leaves the open document unchanged, so a caller can review and apply the result against its captured document version.

The implementation is an isolated child of PR47, source `1dacf6b58a5bcd7b8335de8a9576586869b053fe`. Only two new Go files implement and test the capability. The original `Rename` API, module resolver, parser, analyzer, lowerer, mobile bridge and LSP adapter remain unchanged. This delivery does not install a mobile, native or LSP command.

## API and coordinates

```go
func (s *Service) RenameTypeSymbol(
    uri string,
    version, line, column int,
    newName string,
) (updatedSource string, edits []TextEdit, err error)
```

The caller supplies the version captured with its selection. The service checks that version, the current URI and the original file identity while holding its existing mutex. Line and column use the service's existing **1-based line and rune-column** convention. Returned `TextEdit` spans retain the original file's byte, rune and UTF-16 positions; this method does not introduce UTF-16 input coordinates.

For example, with an open version-7 document:

```cherri
type Label=Text
let value:Label="Label"
text(value)
// Label
```

Calling `RenameTypeSymbol(uri, 7, 1, 6, "Title")` returns:

```cherri
type Title=Text
let value:Title="Label"
text(value)
// Label
```

The two edits refer to the declaration and its actual type use. The string and comment keep their original bytes. Edits are sorted by their positions in the original source. A consumer applying individual edits must apply them from the end toward the beginning, or use the returned complete source. Consumer publication and version handling remain the consumer's responsibility. An error returns no partial source or edits. A valid request for the existing name returns the original source with no edits.

The selection may be on the local declaration or an authenticated use. Current-document alias chains, container and optional annotations, function and declared-action signatures, and actual enum qualifiers are covered. Enum member names and serialized values do not change. Same-spelled lexical values keep their own original bindings.

## How source identity is preserved

The method parses the current original source with the existing parser and captures its AST identities before analysis. It analyzes that source with the existing registry and authorized module resolver, including current open overlays. It does not open an alternative loader, reconstruct source from a shortcut, or replace the open document.

Alias occurrences use the original type-alias resolution rules. Enum qualifiers use the analyzer's resolved enum values and lexical shadowing behavior. Imported declarations have no editable local identity. Every occurrence must belong to the selected local declaration, carry the original file's span, and match the exact old name bytes.

The proposed source changes only those nonoverlapping name spans. The method then reparses and reanalyzes the entire proposed source through the same original services. It compares dependency metadata and import edges, resolved annotations, enum domains and wire values, expression types and unaffected reference bindings after mapping source offsets. Ambiguous targets, invalid documents, unresolved annotations, unsafe dependencies and name collisions fail without a partial result.

The original optional-type parser gives the optional wrapper and its named inner annotation the same span. The new comparison key therefore includes the actual AST kind as well as the mapped span, preserving both meanings. The parser itself is unchanged.

The original analyzer's shallow `cloneStatements` preserves source AST pointers for an actually pasted authored copy. Such an authenticated use can be edited together with its declaration. Unresolved authored copy annotations or enum expressions remain rejected. This qualification is bound to the original compiler behavior and does not grant ownership to imported or generated declarations.

Name validation retains the original identifier rules and conservatively rejects reserved, primitive, generic, action, import, type, enum and value collisions. It also preserves named parameter labels and unrelated value scopes. Existing value/function rename behavior continues through the unchanged older API.

## Qualification

All execution used the existing Go 1.24.13 linux/amd64 toolchain, with one owned Go producer and isolated cache. The actual toolchain output is recorded in each original receipt. No Apple, account, provider, private corpus, full native or broad acceptance producer ran for this component.

The chronological accepted union contains **155 distinct named test events: 70 new events across 10 new top-level methods and 85 original events across 14 original top-level methods**. Parent and subtest events are included in those counts. It is an incremental union, not one 155-test execution.

| Retained cohort | Actual outcome | Interpretation |
| --- | --- | --- |
| baseline01 | 10 FAIL | Eight positive leaves and two parents reached the absent new API after the original analyzer accepted their inputs. |
| candidate01 | Build failure; zero methods | The first new implementation redeclared a Go variable. The failed source, compiler output and receipt remain intact. |
| candidate02 | 10 PASS | The original eight positive inputs passed exact source and complete original lowerer comparisons. |
| candidate03 | 64 PASS, 5 FAIL | Found a real same-span optional-annotation key defect, an incorrect new copy rejection oracle and an unsupported new shadow fixture. |
| candidate04-affected | 5 PASS, 2 FAIL | The optional repair and actual authored-copy positive passed. Only the still-invalid new Record fixture failed original analysis. |
| candidate05-affected | 3 PASS | The supported value-coercion shadow fixture and declared-action type-slot proof passed. |
| compatibility06 | 112 PASS | Fourteen unchanged original Rename-related methods and the current new boundary method passed. |

All failed outputs and their exact source archives are retained. The two shadow-fixture corrections changed only newly added tests: original analysis rejected the earlier Map/Record constructions before the API was invoked. The final Text-coercion example tests the intended distinction between a same-spelled lexical value and an enum qualifier. The original blanket copy-rejection oracle was replaced by a dedicated positive that proves exact source and complete original lowered workflow equality. No original repository assertion changed.

Fifteen retained before/after pairs compare the **complete original lowered `NativeWorkflow`**, including scalar types and UUID edges, using the original deterministic UUID hook. These are original compiler-lowerer results; they are not serialized-shortcut or native-device observations. Every accepted positive also checks the exact expected source, ordered nonoverlapping edits, byte/rune/UTF-16 coordinates, unchanged document identity and version, and the older API's unchanged refusal of type/enum rename.

A separate 160-binding document returned 161 exact edits in **66,370,464 ns** in one retained measurement. This is a bounded service observation, not the project's original performance gate or an old-vs-new benchmark.

Independent reviewer `agent-b677d952fe974b5cb14c8fc5bee2dfc7` accepted the scoped component without blockers. The reviewer read all new source and test bodies, independently matched all 9,552 original tracked files and modes to the base, checked all seven execution archives and raw cohorts, and compared all fifteen whole lowered-workflow pairs and source edits. The reviewer ran no compiler, test or native producer. The original review and its read-only tool failures are preserved unchanged.

## Evidence and reproducibility

- [qualification.json](qualification.json) is the byte-identical chronological identity union, with each original cohort receipt, raw log and source archive pin.
- [frozen-source.json](frozen-source.json) binds the two new source files and 21 protected original inputs.
- [independent-review.json](independent-review.json) is the original independent peer receipt.
- [evidence-manifest.json](evidence-manifest.json) inventories every retained original archive member by path, size and SHA-256.
- [original-evidence.tar.gz](original-evidence.tar.gz) contains the original producer scripts, sources, execution receipts, stdout/stderr, synthetic source/output pairs, corrections and independent audit files.

The archive contains only this public-project component's synthetic evidence. It does not include the separate private UI-custody packets or user shortcuts. The original producer scripts and receipts record the exact Go commands, toolchain, cache environment, input pins, timestamps and exit codes. Historical cohort archives preserve the source each run actually used; final source must not be substituted when interpreting an earlier result.

No workflow was altered or skipped. The isolated child PR targets the qualified PR47 branch. Its two new service files and this documentation do not match the original corpus/native path filters, and the existing push gates target other branch patterns. Workflow preflight is retained in the archive. Broader 56/179/330, primary CI/performance, main integration and product-release ownership remain open.
