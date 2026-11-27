# Source-proven structural cache persistence — 27 November 2026

Original task: [1220544665232085](https://app.asana.com/0/0/1220544665232085). Implementation base: `831541058d1a215ecb8cf8fe7315a29e62fb91b9`.

This increment implements and locally qualifies a bounded structural subset in the existing cache macro. It does **not** complete the original cache task, prove native Stored Content behavior, or grant Apple, cross-run/restart, physical iPad, signed workflow, final 179 or release acceptance. File persistence remains excluded.

## Admitted source matrix

| Source value | Source implementation | Boundary |
| --- | --- | --- |
| Present Text, Number, Bool and Date | Existing Legacy/V2 v1 paths retained | Their original native, precision, parser and lifecycle qualifications still apply. |
| V2 `List<T>` | Present native sequence; recursive Text/Number/Bool leaves | A List directly containing another List is rejected because its source layout requires private cells. Empty, singleton and multiple-item lists are explicit cases. |
| V2 `Map<Text,T>` | Present Dictionary with homogeneous recursive value type | Keys must be nonempty and contain no dot. Other Unicode key bytes, including Hebrew, are retained. |
| Permitted recursion | Examples: `Map<Text,List<Bool>>`, `Map<Text,Map<Text,Number>>`, `List<Map<Text,List<Number>>>` | Every child must independently satisfy this matrix. Native Dictionary arrays and root native content sequences retain their respective layouts. |
| Definite V2 JsonNull | Semantic null archive; reconstruction of the canonical present-null cell | The cell contains `_cherri_value_cell_v1:"1"`, `kind:"null"`, `has_value:"1"` and no value field. |
| Optional/None | Rejected | The generic cache body/result interface has one reference and no independent presence result. No-content is never inferred to mean absence or null. |
| Nested null/JsonValue, untagged unions, Unknown/AnyContent, Record, nested Date/File/other native objects | Rejected | Each requires a deliberate representation and reconstruction contract. |
| Legacy containers | Rejected | Legacy's coarse container token does not establish the recursive leaf/layout contract. |

A dictionary whose user keys resemble private cell metadata stays an ordinary Map when its source type is Map. Key spelling never grants private-cell ownership.

`tests/language-v2/cache-structural-v2.cherri` is a source fixture for `Map<Text,List<Bool>>`. It is not an Apple acceptance probe.

## Storage and lifecycle

There is one storage backend: the existing native Get/Set Stored Content route with the same literal key, scope, TTL and explicit sensitive-value opt-in rules. Scalar/Date v1 serialization and namespace branches are retained.

Structural entries use `cherri.cache.v2.<scope>.<sha256(full-type)>.<sha256(key)>`. The complete recursive type identity appears in both the envelope and every recursive node, so `list<number>`, `list<bool>`, `map<number>` and their nested forms do not share an archive contract.

The outer JSON envelope has exactly seven Dictionary keys: `version`, `typeTag`, `created`, `expires`, `ttl`, `namespace`, `value`. All seven values are native **Text**. Version is `"2"`; numeric header fields are canonical JSON-number fragments stored as Text, checked lexically before Number conversion, then checked by an exact canonical reconstruction. This prevents untrusted Boolean/Number category aliasing from turning `true` into a numeric field.

Positive TTL still captures implicit Previous before every helper and restores the complete original input immediately before the lazy miss body. A hit does not execute the body or its captured writes. A miss snapshots and returns the original body result. Creation time is taken after the body and encoder; expiry is inclusive, rollback and changed policy miss, and an unrepresentably small positive lifetime is not written. TTL zero emits only the body and original-value forwarding.

A semantic body-domain rejection, such as a path-containing key or a wrong native leaf category, marks the structural encoder invalid and skips the store. It preserves the original body result. This does not catch a native action failure. Semantic read rejection follows the existing lazy miss path before `hit` is set.

## Recursive wire format

Each node is exactly:

```
c2|full-type|count|payload
```

The four nonempty fields must survive Split and custom-separator recombination byte-for-byte. This prevents a native Split implementation that drops empty components from accepting extra, leading or trailing separators. Node counts are nonnegative decimal integer Text. A fresh native Count is converted to Text and checked against that grammar; this avoids depending on whether JSON spells an integral Number as `3` or `3.0`. Stored counts are compared to fresh counts as Text and never converted to Number.

| Node | Payload |
| --- | --- |
| Text | `s:` followed by canonical Base64 of UTF-8 `t:` plus the exact Text |
| Number | `n:` plus a canonical JSON-number fragment |
| Bool | Exactly `b:0` or `b:1` |
| JsonNull | Exactly `null`, count `1` |
| List/Map | `c:` plus semicolon-separated records, or exactly `c:` for count `0` |

A List record is canonical Base64 of a complete child node. A Map record is canonical Base64 of `k:` plus the exact key, a dot separator, and canonical Base64 of its child node. Base64's alphabet excludes the framing delimiters. Record count, full recursive identity, key bytes and duplicate Map keys are checked before reconstruction.

Base64 Decode is followed by Get Text and an exact Base64 re-encoding comparison before prefix removal. The non-JSON prefixes avoid depending on JSON auto-classification, but do not claim that Decode returns native Text. Invalid UTF-8, noncanonical pad bits or changed coercion bytes cannot earn a modeled hit.

Number and count tags cannot be inferred from Get Type. A source-proven Bool may arrive as native Boolean or Number 0/1 and is normalized deliberately; a stored Number remains explicitly tagged and lexically numeric. The independent model exercises Boolean/Number type-label aliasing.

## Deliberate reconstruction

The implementation does not serialize private in-process container cells and later treat their key names as proof.

Text and keys are quoted through the existing canonical native Dictionary encoder. The helper constructs one fresh Dictionary with a fixed `_cherri_cache_value` field, gets its JSON Text, verifies anchored outer prefix/suffix, and removes only those wrappers. Interior whitespace, escapes, Unicode and literal object characters remain intact. Numeric fields use the existing explicit typed Number dictionary row.

Validated child fragments form a complete Map or List JSON value. A fresh fixed-key Dictionary wrapper is parsed, and Get Dictionary Value retrieves the **whole** value. No First Item operation is used to reconstruct user collections. Root cardinality is checked before the result is accepted. JsonNull instead reconstructs the exact canonical three-field private cell through the existing dictionary adapter and source-type tracking.

## Honest native limits

The independent graph model is an explicit, bounded action model. It retains native-abort behavior instead of inventing catch semantics.

Malformed outer JSON may abort in Get Dictionary before later guards. A syntactically valid number outside the native Number range may abort during conversion; canonical syntax is not a native range proof. Base64/Text conversion, JSON quoting/parsing, content-item cardinality and Stored Content can also fail or differ on Apple. The Date v1 range/precision limitations described in the earlier matrix remain unchanged.

The unchanged v1 numeric archive still depends on its original native type-witness behavior. A separate conditional model control, with Boolean and Number type labels deliberately aliased, demonstrates that a v1 numeric payload containing JSON false can pass that old guard. This is a retained native-qualification limitation, not an observed Apple failure and not a v1 repair. Structural v2 rejects the corresponding untrusted Boolean numeric token before Number conversion. The old scalar interpreter and original scalar tests were not silently changed to hide this distinction.

Strict canonical checks can cause a safe miss or skipped write if a runtime's number/count/JSON/Text formatting differs from the admitted contract. Exact native empty/singleton/List/Dictionary/Bool behavior, supported key semantics and cross-run persistence require the original Apple owner and acceptance harness. No native execution was performed for this increment.

## Qualification and retained failures

The task-owned original evidence is under:

```
/mnt/development/projects/agent-workspaces/cherri-macro-completion-20261127/cache-complex-evidence
```

The initial production RED captured 47 named failures and eight exclusion passes; all 36 requested positive/TTL-zero compile records failed `E_CACHE_VALUE_TYPE`. The owner then failed while writing its closure bookkeeping because it called nonexistent `os.killpgid`. Its Go output is complete, but no original PID/PGID closure attestation is invented. The original files and a separately named read-only intake remain retained.

Further retained intermediate runs exposed a source-type value/pointer admission error, a source fixture that used an already-rejected literal empty key, and a test helper incorrectly applied to TTL zero. Independent review identified an empty-regex-match guard gap and Split empty-component ambiguity before qualification. An actual-graph pilot separately exposed integral JSON count spelling (`3.0`) inconsistent with the node count grammar; its five model failures are preserved.

### Initial source cohorts (frozen at `83f1e9ac`)

| Original result | Actual scope and outcome | SHA-256 |
| --- | --- | --- |
| `cache-green-01/receipt.original.json` | Combined root/schema/backend cache cohort: 396 named PASS, three named test-harness FAIL (TTL-zero captured-write children and parent); production unchanged | `2ebfd935282bdf0df8b63c598c109bc83c00ab309057c8d96115dec8f7ef152e` |
| `capture-green-01/receipt.original.json` | Only the corrected captured-write family: five named PASS, zero FAIL; only the test's positive-TTL oracle guard changed | `67c188a6200a69bca03856f3b7e908092f3df36667fb3d4fde8814af136d58d8` |
| `model-final-01/structural.stdout.original.json` | 62 actual graphs, 186 mode runs, 4,185 scenarios, all PASS | `e1608d1172e717efdce61b3b7682d6eb21c69a18648b60e0b9867a84cc9cf7c0` |
| `model-final-01/structural-faults.stdout.original.json` | 15 actual graph mutations, all rejected | `aab6920c0545c859b86dc23e881d2b6629b75d8557e5760a5c4302d156f92913` |
| `model-final-01/scalar-detail/result.original.json` | Unmodified scalar oracle: 36 graphs, 1,432 scenarios, PASS | `6c73bf1d4b8eb4084f50a9a49161a5cb79e4dd1dcc564d3dac188811f4e72b71` |
| `model-final-01/scalar-fault-detail/result.original.json` | Unmodified scalar causal controls: 14 rejected mutations | `54a34dd004b6b3f3f115b0ed8d794bc77e10f2ad9bfed10081eacbd175cbdb06` |
| `model-final-01/capture-detail/result.original.json` | Unmodified scalar capture oracle: eight graphs, 64 scenarios, 16 rejected mutations | `c0ec6031b2450a67dbd0fc7277da49612f16c1f4bcd4e4586c9c7299a55141be` |
| `guard-counterexamples-01/result.original.json` | Six source-bound guard observations: original empty-numeric/Split counterexamples and fixed controls, retained v1 alias limitation, v2 lexical guard | `4065d6be651f55b81b27134d7a96ea74e9eeeb011154fefe5694acfc4ae297e9` |

The two initial Go cohorts cover **399 distinct named passing test identities** after the three test-only failures were resolved. The second run's five passes overlap the first; they are not five additional unique tests. Both completed Go owners and the five final model subprocesses record parent reaping and an absent owned process group. No final run timed out or changed its pinned source during execution. The only Go file changed between the combined cohort and targeted rerun was the test-only TTL-zero guard in `p15_cache_complex_test.go`.

The initial handoff records source hashes, original commands/results, process closure, the independent model modes, actual miss-produced archives reused by separate hit executions, independently authored good/bad archives, typed downstream values, captured writes, expiry/rollback/scope controls and causal graph mutations. Model and Go counts describe their exact cohorts and must not be added as disjoint tests.


### Native parameter carrier review and repair

Independent review of frozen implementation `83f1e9ac97901a2739bb3663273c7df1fa9c020a` found four new-helper parameter envelopes that did not match the captured macOS 27 native state contract. The repair changes only these four production lines:

| Dynamic consumer | Captured state | Correct carrier |
| --- | --- | --- |
| `text.match.text` | `WFVariableStringParameterState` | `WFTextTokenString` |
| `text.replace.WFInput` | `WFVariableStringParameterState` | `WFTextTokenString` |
| `text.split.text` | `WFVariableStringParameterState` | `WFTextTokenString` |
| `number.WFNumberActionNumber` | `WFNumberStringSubstitutableState` | `WFTextTokenAttachment` |

The `text.combine.text` whole-list input remains a bare attachment. Numeric Dictionary rows retain the existing typed-row token-string convention. No original scalar/Date branch changed.

The test oracle reads `docs/apple-runtime/macos-27/parameter-encodings.json` and `encoding-table.json` directly, substitutes only the actual preceding producer's UUID/name into the captured sample, and compares the complete envelope, placeholder and UTF-16 attachment range. Six actual Debug/Release structural graphs cover Number lists, Text maps and definite null. Ten independent corruptions cover the four wrong carriers, a coercing Combine carrier, incorrect placeholder/range, an extra field and wrong producer identity/name.

On unchanged `83f1` production, the new oracle produced **31 named FAIL and 17 PASS**: all four defective consumer paths failed in all six graphs, with their parent cases; whole-list Combine and oracle controls passed. The original RED output is retained. After the four-line repair, the focused GREEN includes the carrier oracle, all complex-cache families and existing authored Text carrier controls: **133 named PASS, zero FAIL**, with 75 emitted records.

The initial semantic model resolved both carrier forms to a modeled value; its historical PASS did not qualify the native envelopes. The updated structural model checks the captured-state contract before semantic execution. Five additional actual-graph mutations independently restore each wrong carrier, including the unchanged Combine control, and must fail that gate. Native execution remains unperformed.

| Follow-up original | Actual outcome | SHA-256 |
| --- | --- | --- |
| `carrier-red-01/receipt.original.json` | 31 named FAIL / 17 PASS, six graphs, Go exit 1; production `83f1` unchanged | `85aa8a93b607ab1ed2bcede684537422cc1ddd569b6cfe80abb67470c367da5d` |
| `carrier-green-01/receipt.original.json` | 133 named PASS / 0 FAIL, 75 emitted records, Go exit 0 | `4134fbe98bbf4867995d2e8beea5a9f5de3e4f9962ebc1bdf2891da589300b57` |
| `carrier-model-01/structural.stdout.original.json` | 62 new actual graphs, 186 mode runs, 4,185 scenarios, all PASS after native-envelope validation | `ef75b3bc78a1d3d3b01b0bae61d616de21cb9e9a483535d8780f9dbd076aee34` |
| `carrier-model-01/structural-faults.stdout.original.json` | 20 actual graph mutations, all rejected, including five native-carrier mutations | `d256ee774aafe40f2b4848e4eae0420bda488ecf682b38f760f4fd6ca0457f5c` |

Both Go owners and both follow-up model subprocesses record the parent reaped and the owned process group absent, with no timeout or signal. All pinned source and model inputs stayed unchanged during their respective runs. The initial cohorts and follow-up overlap; their counts are not additive. The original `83f1` handoff, failures and receipts remain immutable, with a separately named follow-up handoff binding the repair.

All original task obligations outside the admitted matrix and the required native gates remain open.
