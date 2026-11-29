# Authored native content inputs

## Source and status

The implementation is commit `825db2849ec3a07c746bad2fb405a8dfa4c52281`, following the test-only RED commit `684c40c522eb14e1c47e9c2e45c093c428427189` on integration base `2b2b614c91d08ad20a71350557f994c0f33cd276`.

This change corrects the authored parameter carrier for content inputs whose existing declaration requires an attachment. It is a general compiler change in the shared parameter policy and the two existing frontend lowering paths. It does not modify action definitions, the 505-entry registry, signed packets, runtime programs, expected clipboard bytes, or explicit native import values.

The frozen eight-file proposal received an independent source review with 161 checks against 26 exact inputs. No execution or native acceptance follows from that static review. Actual hosted RED/GREEN results and subsequent Apple execution must be joined to their own immutable source commits.

## Observed problem

On the retained Abe iPad simulator environment, the original four-action companion containing an inline token string produced an empty clipboard instead of the original 93-byte expected output. A separately retained five-action diagnostic that explicitly placed the complete text in a Text action and passed its ActionOutput to Set Clipboard produced the exact 93 expected bytes.

The five-action run's whole receipt remains FAIL: Shortcuts persisted one previously absent UUID on the Set Clipboard action during execution. Its successful byte observation is component evidence, not a pass of the original strict native graph identity guard.

A later execution of the unchanged full 33-action FN04 packet on the same Abe products produced 0 of the expected 287 bytes. The exact stored action blob remained unchanged, while the library row's modifiedUTC timestamp advanced. The original closing guard failed before source/product closure collection. That original FAIL and the missing original closing observations remain visible. A later read-only snapshot also failed its original metadata budget; it does not fill that evidentiary gap.

These observations identify the inline content-input carrier as a useful causal lead. They do not establish that this implementation has repaired the full native case. The original programs and the 93/287-byte oracles remain unchanged for the next genuinely changed compiler candidate.

## Parameter contract

The existing shared schema distinguishes a parameter's accepted native forms from its Cherri-facing content type.

| Existing contract | Authored handling |
| --- | --- |
| Explicit text or textToken codec | Keep the existing inline text encoding. |
| Accepted forms include literal or tokenString | Keep the accepted inline form. |
| Token codec, or WFInput fallback, requiring references | Materialize an authored scalar or interpolation once and pass its attachment. |
| Existing variable/output attachment | Preserve the original reference. |
| Explicit raw/native parameter map | Preserve the original native value. |

`backend.ParameterRequiresReference` owns this shared decision. It does not infer a content-input contract from a native action identifier alone.

For Legacy catalog calls, the metadata lookup must match the selected callable, its native identifier, and the parameter's name and wire key. A custom callable that happens to share an Apple identifier cannot borrow a different canonical callable's accepted forms. Explicit custom makeParams closures, debug stdlib expansion, and raw paths retain their existing ownership.

For V2, semantic text segments are materialized through the existing native action emitter. Their original typed segments go to the existing semantic value adapter and shared text encoder. The encoder continues to own UTF-16 ranges, output UUIDs, variable attachments and property coercions.

Explicit custom token parameters receive the original expression alongside the evaluated value. An actual FString expression can therefore be recognized without interpreting an opaque native map merely because it contains similarly named serialization keys. All five custom argument paths pass that expression: primary, implicit primary, named, positional and default.

## Evaluation and graph invariants

The materializer emits exactly one ordinary Text producer for an interpolation and passes its exact ActionOutput UUID to the consumer. It evaluates the argument at the original point in written argument order. A later argument that mutates a referenced variable cannot retroactively change the earlier argument's captured value.

The existing typed scalar producers preserve empty text, zero, fractional values and Boolean numeric values. Existing references are not materialized a second time. The shared encoder preserves Hebrew text and emoji using UTF-16 attachment ranges rather than byte or rune offsets.

The two pre-existing FN04 graph oracles retain their original test identities, dispatcher/caller checks, corruption cases and terminal assertions. They now require the single Text producer containing the complete original interpolation and the exact consumer attachment. The old inline WFInput shape is rejected; it is not accepted as an alternative. Original runtime source constants and expected output bytes were not edited.

## Regression coverage

`p15_content_input_test.go` defines eight real compiler test parents covering:

- Legacy/V2 interpolation into Set Clipboard, Get Text, custom token inputs and alternate wire keys.
- Named custom V2 argument paths, exact scalar payloads and existing reference preservation.
- Text/textToken fields and metadata-declared literal/token-string contracts.
- Literal braces, Hebrew/emoji text and property attachments.
- Exact XML/binary hybrid and lossless native import, plus debug Release elision.
- Rejection of inline consumers, missing producers, wrong edges, invalid UTF-16 ranges and missing attachments.
- Written effect order with a later variable mutation.
- Custom Legacy callable identity despite a shared native action identifier.

These tests invoke the existing compiler and import helpers; they are not substitutes for the unchanged Apple runtime packet.

## Evidence and execution boundary

The immutable proposal receipt is SHA256 `663c62a24dc54c93c08a444aff5268b7b3e4f28e2e8ce6587fdeca1372fc5ce9`. The independent source review receipt is SHA256 `3842ff670440ba044a450439aeeaddac8e8e35be10809baf8e7110cabdb533e4`.

The test-only RED ref is `agent/cherri-p10r15-native-content-input-red-20261129`. Its original push automatically created [Build & Test run 46205166759](https://github.com/davidpovarsky/cherri/actions/runs/46205166759), attempt 1, at the exact RED commit. That run was queued when this provenance record was prepared; no RED test outcome is asserted here.

The implementation and this separate provenance follow-up are intended for a distinct immutable GREEN ref through the unchanged Build & Test workflow. Its ref-scoped concurrency cannot replace the RED run. No workflow configuration, test budget or acceptance threshold was changed. Oracle root-package compilation is avoided here because a prior real run reached the original memory floor before any test event.

The native originals remain privately retained in the existing Oracle evidence area. The materialized 93-byte semantic intake is `d8454b03e3c9a63d6b27ea2ad73d1f4332b47d8b36a6512217d7646b8722cfa3`; the full 0/287 semantic intake is `8a6d1d09286c896ee363af698ebb7893cf61f4a33be7675aadff750472378d8f`. Neither is a runtime result for commit 825db284. No FN04, physical iPad, final 179-case, signed release or TestFlight acceptance is granted by this source change.
