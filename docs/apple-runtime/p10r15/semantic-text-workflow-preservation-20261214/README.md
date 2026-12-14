# Semantic text-token workflow preservation — 2026-12-14

## Product defect and boundary

Semantic import could discard unknown native fields from a WFTextTokenString. A more consequential failure occurred when the existing raw-action fallback retained an ActionOutput's original OutputUUID while semantic emission regenerated the producer's UUID. The output then contained a dangling reference.

The original public CLI comparison distinguishes two histories:

- Before PR128, an unsupported range input lost its reference. PR128 retained the carrier, exposing the old-UUID/new-producer mismatch on that input.
- A valid-range carrier containing an unsupported literal brace expression already produced a dangling Legacy reference before PR128; its V2 roundtrip already failed to compile. Those original failures are retained.
- Supported producer-reference controls resolved before and after PR128. They continue through natural semantic emission after this fix.

The PR128 range-only acceptance remains valid for its tested carriers without dependent producers. This component extends acceptance to the specific producer-graph and unknown-field cases described here. Full semantic losslessness, all future native schemas, Apple runtime execution and release qualification remain outside these results.

## Source change

Four product files change: decompile.go, import.go, mobile_compiler.go, and the new semantic_text_preservation.go.

After the original reference maps are prepared, a bounded preflight visits the original document header and action records. Each action uses its original record.Index for the existing orphan/known-reference checks. The previous actionIndex is restored by defer. This preserves the existing distinction between an earlier producer and a forward or self reference.

The complete original workflow is emitted through the existing lossless Legacy/V2 renderer when either condition holds:

1. A WFTextTokenString has unknown fields at the outer token, Value, or reference-attachment level. Such fields can contain opaque identities; their contents are preserved without interpretation.
2. A text carrier is rejected by the existing representability guards and contains an ActionOutput reference.

The original whole-workflow renderer retains header metadata, action UUIDs and raw native values together. An internal bool carries that decision to the V2 boundary, which uses the existing V2 renderer directly instead of migrating the generated Legacy preservation source. Default Legacy mobile import and explicit semantic options share the same decision. Response structures, requested mode/fidelity labels, C ABI, mutex ownership, panic recovery, the typed decoder, comparison rules and existing representability guards remain unchanged.

Supported carriers continue through the original natural path. Unsupported ranges without a dependent ActionOutput keep their established PR128 raw-action behavior. This change does not define a universal grammar for every native field or aggrandizement.

## Frozen causal evidence

| Execution | Actual result | Meaning |
|---|---:|---|
| Unknown-field fixture on original 4d319418 | 35 PASS / 29 FAIL | Unknown fields were lost on the semantic routes |
| Producer-graph fixture on original 4d319418 | 8 PASS / 49 FAIL | Supported controls passed; unsafe graph/opaque cases failed |
| First preservation candidate | fields 64 PASS; graph 48 PASS / 9 FAIL; ranges 113 PASS | The preflight used actionIndex 0 for every consumer and over-preserved the supported control |
| Final preservation candidate | fields 64 PASS; graph 57 PASS; ranges 113 PASS | Same frozen fixtures; zero failures/skips |
| Original affected cohort | 80 PASS | Same original import/Unicode/trigger/fallback controls used for PR128 |
| Additional touched boundaries | 26 PASS | Original metadata, import-question, isolation, numeric-lossless and direct-reference controls |

Named Go counts include parents and subtests. The final focused run contains 234 named checks; the separate original run contains 106. The two original new regression files and the existing range fixture were not altered to obtain GREEN.

The graph fixture exercises seven cases through all five public routes: pipeline Legacy/V2, explicit mobile semantic Legacy/V2, and default mobile Legacy. Unsafe cases require strict equality of the complete decoded original workflow, the original action sequence, the exact reference count and every producer link. Cases include unknown fields at all three levels and a field containing an untyped opaque producer identity. The field fixture also retains false, zero, empty collections, mixed known/extended attachments, Hebrew, emoji and CRLF.

Final focused run: 2026-12-14 22:09:17–22:11:11 UTC, raw SHA-256 bc4968c497eacbacbcf8d8f2cdef6f5237132637c75b0f2b1fb1d16b02b1b847.

Original affected run: 2026-12-14 22:14:04–22:14:43 UTC, raw SHA-256 fcd10e0c0d0e3f89b44b677706a1cf3b77c6383d910d133bbf639fbe14369a36. All 38 required parent names were observed; existing test sources matched committed bytes.

## Actual CLI roundtrips

One fresh CLI build from the final product source, SHA-256 518cabed4dd1acad7340b839b5020cae745a856969433f1bf431646e48243adb, ran eight original synthetic inputs copied byte-for-byte from the causal observations.

All 32 mode/fidelity roundtrip routes and 64 subprocesses passed in Legacy and V2, semantic and lossless. Every unsafe semantic result retained the complete typed original root; all ActionOutput references resolved and action order/count remained exact. Supported semantic controls stayed natural. The independent CLI comparison requires matching Python types recursively, so false cannot equal zero and native number/string differences are not normalized.

Execution: 2026-12-14 22:17:11–22:17:25 UTC. Original receipt SHA-256 79494a2794fb1da282a53d5aa3369b10777a2b09b72dc770ce9006e39fb0fc6a.

## Custody and integration

qualification.json identifies exact source hashes, selectors, job IDs, times and source-bound results. manifest.json inventories every member of original-evidence.tar.gz; the archive is read back and hashed member by member. Original failed candidates, RED fixtures, before/after CLI observations, raw outputs and the successful producer scripts are retained. The executable is retained in the authorized workspace and identified by hash; it is excluded from the archive.

The component starts at 4d319418bddebe60c37fb94039e5ee926344b327 and is delivered into PR120 through a normal history-preserving merge. The independent Inspector PR129 is already integrated at a7a1e9e2; it changes Python/workflow/docs and has no overlapping Go or native source. Integration evidence must identify the actual merged tree; no prior native run is relabeled as execution on this component.

The broader semantic-import task, CurrentDate parity difference, RP43/179 and native/release gates retain their independently recorded scope.
