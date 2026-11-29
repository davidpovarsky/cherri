# Generated Copy to Clipboard identity

## Scope

Ordinary compiler-generated `setClipboard` actions now receive a native UUID
even when the source uses the call as a statement. The rule applies to the
standard declaration and to a source-declared action with the same native
identifier, in Legacy and V2, in Debug and Release.

An existing UUID remains byte-for-byte unchanged. This metadata does not
create an additional action, re-evaluate an argument, materialize another
value, create a result binding, or change the catalog's `Unknown` output type.
No other statement action is included in this rule.

Explicit raw/native actions, native action envelopes and lossless imports use
their original paths. Their UUID absence, presence, spelling, value and
parameter-dictionary presence remain part of the exact native document.
The original strict native before/after action-blob guard is unchanged.

## Original evidence and limits

Two retained Apple observations identify the same missing metadata boundary:

| Original packet | Observed graph change | Other original outcome |
| --- | --- | --- |
| Five-action materialized caller-input diagnostic | Only action 3 gained `WFWorkflowActionParameters.UUID` | The single actual dispatch produced the exact 93 expected bytes and its callback nonce; the whole original result failed the strict graph-closing guard. |
| Original 33-action function caller-input packet | Comparing the original unsigned packet with the retained pre-run native blob finds only a UUID added to action 30, also Copy to Clipboard. | That blob was already present before the later single dispatch and stayed byte-identical across it. The later dispatch produced 0 of 287 expected bytes and changed native row `modifiedUTC`; its original whole result remains failed. |

The five-action semantic intake is
`d8454b03e3c9a63d6b27ea2ad73d1f4332b47d8b36a6512217d7646b8722cfa3`
and the value/graph addendum is
`e9c6b2f083dc98302dc8e065cfffda47db53cea1dea835c690915b9d7a500ea0`.
The original unsigned 33-action packet is
`1e8a31591226261f4cbadd5fe31d1bc8b25b4048a80061bb3b7100ee650bfe20`;
its retained 4420-byte native blob is
`402a0051c203f273181d3f535f695b2f9cd9e8d96b1aec4b7261ae388f47ae26`.
The original whole native failures
`44807889cbbb4627bab459c1974fd2cfe015718bd0bb3859b5d9fa74e4653330`
and
`686727821a248397c0ff90bdf6462fa78476c4a2d156be3feb17bfe5a5c798a5`
are preserved.

The tracked original Apple action metadata records `WFSetClipboardAction`,
required `WFInput` content, `InputPassthrough: true`, and the output name
“Copy to Clipboard.” See
[the original built-in metadata](../apple-runtime/macos-27/builtin-actions.json),
[the runtime snapshot](../apple-runtime/macos-27/apple-runtime-snapshot.json),
and [parameter encoding evidence](../apple-runtime/parameter-encodings.json).
This explains why action identity can be useful independently of a language
result binding. It does not establish a precise source return type.

This change addresses the evidenced missing action identity. It does not
claim to resolve the old 0/287 value failure, certify every Apple action,
or convert any historical failed native run into a pass.

## Implementation boundary

Legacy completes metadata only after attaching the original output binding
and only for an ordinary generated action. V2 standard calls reuse their
actual frontend `NodeID`, which comes from the existing UUID allocator.
They still return the original `OutputUUID`; a statement remains unbound.

Source-declared V2 actions select an explicit
`SourceDeclaredActionSession` capability at their authored call site.
Exact imported nodes retain their existing route. The canonical backend
uses the existing native value encoder after the shared identity check.
`EmitRawAction` and all exact native methods are unchanged. IR-only and
analysis/mock backends retain their existing compatibility route.

The shared helper:

- applies only to `is.workflow.actions.setclipboard`;
- preserves an already-present UUID without renaming or replacing it;
- requires a real, nonzero RFC UUID before adopting a supplied node identity;
- rejects collision with a preceding emitted action, including a case-only
  spelling difference;
- uses the existing shared random/derived allocator when the Legacy or
  direct generated-action caller has no node UUID;
- writes only the missing UUID after validation succeeds.

The helper does not classify a raw action by its Apple identifier. Source
origin is carried by the actual caller. There is no new wrapper Shortcut,
runtime dependency, Pack feature or metadata normalization step.

## Regression contracts

The new source tests check complete emitted graphs for standard and
source-declared calls in both dialects and profiles. They retain a positive
bound result, exact caller-input attachment, a single nested Run Shortcut
effect, unrelated statements, the Debug previous-output reference and Release
elision. Additional checks require the exact frontend UUID, proper native
UUIDs, unique identities, deterministic v5 replay, random v4 operation, and
different-workflow separation.

Raw parameter calls, action envelopes, lossless source and hybrid import
are checked against synthetic original native documents with absent
parameters, empty parameters, absent UUIDs, explicit mixed-case UUIDs and
empty UUID data. Exact lossless actions are compared before provenance
restoration as well as in the final document. A new or changed UUID must be
rejected by the original strict native preservation oracle.

The original FN04 source strings and complete graph oracles are reused
unchanged. Added corruption cases reject missing/invalid/duplicate identity,
changed values, bypass of the materialized Text producer, a retargeted input,
an extra action and a lost action. No existing test parent, child identity,
source program, native packet or 93/287-byte runtime oracle is removed.

## Qualification status

The implementation was committed as
`a682155103cf717ba025903706e227cf29cd5062`, based on immutable compiler
`bad5c22dbccee85d3dafd5f945029be4e006f384`.
At this metadata follow-up, the new tests have not executed and no new
native packet has been compiled, signed, imported or run. Actual compiler
graph qualification and a new source-bound native execution remain required.
Source review alone does not grant acceptance. Native acceptance requires
the original exact graph guard to pass on that new packet; static evidence
alone cannot grant FN04 or final 179 acceptance.

The previously reviewed full-33 runtime closing-owner successor
`d38e1e37d2ad544b3b0d1966a7a66a726700e69673ab061a1525150e88397fcb`
and its 82 original controls remain separate. That successor distinguishes
the actual dispatch's allowed row timestamp update while retaining the
exact stable identity fields and action blob, and runs independent finalizers.
This source change neither replaces nor re-runs those controls.

The non-circular provenance follow-up records implementation
`a682155103cf717ba025903706e227cf29cd5062` in the existing `setClipboard`
history in `docs/fork-action-provenance.json`. The original
`firstForkCommit` `825db2849ec3a07c746bad2fb405a8dfa4c52281`
and all earlier provenance remain intact. This metadata does not amend
the implementation commit or certify any pending test or native result.
