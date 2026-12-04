# Pure external CLI: filter publication gate

Wrapper 1.0.2 keeps the pinned upstream compiler and the original Apple Actions
Pack unchanged. It rejects unsupported filter output before publishing an
unsigned artifact. The signing operation first compiles an unsigned preflight
with the same Pure binary and source, then reuses the project's existing
`SignUnsignedShortcutFileWithProvenance` entrypoint in an explicitly pinned
signer. That tool only signs the checked file; it does not compile the source.
Both process receipts are retained. The signer identity is separate from the
Pure compiler identity. No signing or Apple runtime validation is implied by
this gate.

## Why complex predicates remain unavailable

The original Pack 0.1.1 exposes `WFContentItemFilter` as a `variable` parameter.
The pinned Pure compiler rejects a literal `compound`/`predicates` dictionary at
that call site. A static external action body is also insufficient: Pure's
existing `normalizeRawActionParamValue` converts maps into
`WFDictionaryFieldValue`, including a dictionary that originally contained
`WFContentPredicateTableTemplate`. It reports successful compilation despite
that change in representation.

An actual two-call probe using the unchanged upstream binary confirmed that
each call received its own UUID, while both filter tables were converted into
ordinary dictionary values. A literal integer limit was also emitted as a real
number. A portable native predicate module cannot be claimed from this path.
No module generator or alternate predicate serializer is included.

The wrapper therefore rejects any `WFContentItemFilter` or `WFCompoundType` on
an `is.workflow.actions.filter.*` action with
`PURE_FILTER_PREDICATE_UNSUPPORTED`. This includes literal, dynamic, nested,
AND/OR, and native-looking tables. That last case is deliberately conservative:
a plausible table does not establish a supported Pure authoring path.

Omitted filters and nonempty literal sort strings remain available. Dynamic or
non-string sort fields fail with `PURE_FILTER_SORT_UNSUPPORTED`. A supplied
`WFContentItemLimitNumber` requires an explicit Boolean
`WFContentItemLimitEnabled`; an enabled limit also requires the number. Missing
or mistyped flags fail with `PURE_FILTER_LIMIT_UNSUPPORTED`. Only positive
literal integers are admitted for the limit. Boolean values, real numbers
(including `5.0`), nonpositive values, NaN, and dynamic tokens are rejected;
none are coerced into another type. This is a conservative authoring boundary,
not a claim that Apple universally rejects every other numeric representation.
A bounded original-corpus inspection found 54 limit values, all positive
integers, and 117 sort-property / 110 sort-order values, all strings. A checked
summary records only source hashes, indices, and shapes. Specific sort names,
platform availability, and native runtime acceptance remain outside this gate.
An explicit disabled limit remains disabled. No parameters or UUIDs are
rewritten, and repeated real actions are counted separately. A passing report
says `PASS_BOUNDED_FILTER_SHAPES`, not full parameter or native validation.

Failed compiler outputs remain in their private request directory for diagnosis;
they are not copied into the published artifact location and receive no
successful status. Errors name only the action index and identifier, without
printing parameter values. For signing, a failed preflight never invokes
the signer. Pure's original `--hubsign` path recompiles the source and creates
new UUIDs, so this wrapper cannot use it for an exact preflight binding. The
original input paths still pass the existing signer's privacy path guard before
those names are hidden by descriptors. A focused test binds the wrapper's
expression to the existing `signing.go` expression. The validated unsigned
bytes, source bytes, and pinned signer executable are
provided through sealed Linux file descriptors. Replacement or mutation of
the retained paths cannot change those snapshots. The source, staged source,
retained unsigned copy, installation, and signer are checked again afterward.
The existing signer must return provenance binding the exact source, input,
action count, and signed bytes before the result is published. Publication uses
the already validated signed bytes and checked provenance snapshot; it never
renames a signer-owned candidate that might have changed after validation. Signed output
has `EXACT_FILE_SIGNER_AEA1_FORMAT_ONLY` status, with cryptographic verification
and native runtime credit explicitly false.

Supply an already verified project signer and its SHA-256 explicitly when
requesting signing:

```sh
pure-cherri-service.sh --signer /absolute/path/to/verified-cherri \
  --signer-sha256 ACTUAL_VERIFIED_BINARY_SHA256 sign /absolute/path/to/jobs/main.cherri
```

For the unchanged Pack wrapper, which forwards only the source argument, the
same explicit configuration can be supplied as `CHERRI_PURE_EXACT_SIGNER` and
`CHERRI_PURE_EXACT_SIGNER_SHA256`. Both values are required; there is no ambient
binary lookup or fallback to a recompiling signer. Missing pins, changed signer
bytes, unavailable kernel sealing, malformed provenance, or a failed signing
operation cause an explicit failure. Compilation requires no signer. The Pure
engine and original Pack retain their existing source and binary hashes.

## Validation and scope

Run the focused wrapper controls from this directory:

```sh
/usr/bin/python3 -m unittest -v test_filter_gate test_service.PureArtifactTests
```

The publication controls use synthetic process callbacks; they do not contact a
signer. Actual Pure reproduction uses upstream source
`bcc0095754e2cc0baaeb4d93dae172b8153b4716`, binary SHA-256
`f1f4396d8e45479b323ad63247f49bd28f0e50a6cd79f1f435f3e392fcf4bec5`, and the original
Pack at `141b9cc96cf1df3f9d1593548dc49ae8a46a256a`. The original two-call probe
receipt SHA-256 is
`1b796765ea2514e857d075069f7926c535d57dac17a6765da6d9159b3971133e`.
The public synthetic source and original 11,000-byte unsigned output are
retained under `fixtures/pure-filter-static`, together with their hashes and
expected native parameter types. The focused test verifies the real mismatch
and the new rejection without recompiling the fixture.
The separate `fixtures/pure-filter-simple` control was also compiled by the
unchanged original Pure binary. Its two external calls preserve Boolean limit
enablement, an integer limit, sort/order strings, three distinct action UUIDs,
and both references to their earlier input producer. The exact 3,796-byte
output is retained and checked without rewriting its parameters. This proves
the wrapper preserves that existing simple path, not Apple runtime acceptance.

This is the task's explicit unsupported/fail-closed route. It does not complete
complex predicate authoring, dynamic or nested filters, the 15 Go-only actions,
Actions App compatibility, or physical iPadOS acceptance. The corresponding
tasks remain open.

Deploy this version through the existing `assemble.py` process into a separate
installation with a new manifest binding the wrapper hashes. Do not replace
files inside an already assembled installation or relax its digest checks.
The original Pack files, original wrapper fixture, Pure source, and Pure binary
must retain their verified bytes. See the original recovery procedure in
`docs/language-v2/pure-original-cli-recovery-20261125.md` for installation
provenance and limitations.
