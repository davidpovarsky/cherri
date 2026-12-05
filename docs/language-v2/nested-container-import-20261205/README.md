# Recursive Dictionary and List import in requested V2 mode

This component turns supported nested native Dictionary values, including Dictionary values inside Lists, into editable Cherri V2 source. The complete workflow must recompile to the original native typed tree before an addition is accepted. Existing verified actions keep their prior decisions and identity bindings.

The change is based on corrected Books source `ea1242e099cdc0b52bca5d131579806436a27fc7`. It is a separately reviewed component, not a completed integration or release.

## User-visible behavior

Requested V2 hybrid import can now produce ordinary nested values such as:

```cherri
let payload = {"outer":{"flag":false,"n":7,"text":"שלום café"}}
show(payload)
```

The accepted cases include empty Dictionary/List values, recursive Lists, Dictionary elements in Lists, references to an earlier action, interpolated text, and a Dictionary inside an If region. A nested scalar can be edited and recompiled while preserving the workflow header, action identities, consumer references, the native carrier types, all unrelated values, and the original output name.

The native form remains exact fallback when natural source cannot preserve the actual wire structure. This includes unknown carrier fields or kinds, malformed wrappers, unsorted or duplicate native Dictionary keys, noncanonical scalar forms, incompatible Legacy wrappers, and unsupported output-name presence combinations.

## Requested-mode contract

`PlanHybridImportForMode(doc, "v2")` starts from the original `PlanHybridImport(doc)` result. Only previously exact-fallback actions containing typed nested Dictionary values are considered. The extension uses a separate uncached semantic context, requires agreement with the original symbol graph, preserves existing `NATURAL_VERIFIED` decisions, applies the existing forward-reference and atomic-region protections, and invokes the original complete-workflow verifier.

A successfully extended plan has optional JSON `verificationMode: "v2"`. Both public render paths reject rendering that plan as Legacy, and reject unknown verification modes. Original plans omit the field. `PlanHybridImportForMode(doc, "legacy")` returns the original dual-dialect plan. Empty or unknown requested modes return a diagnostic.

The existing CLI import pipeline and mobile hybrid decompiler route their explicit requested mode through the new entry point. The original default planner, its paired proof, and its cache contract remain unchanged.

## Why this is V2-specific

Six retained original CLI calls compiled three authored sources in both dialects. Legacy emitted a double `WFDictionaryFieldValue` wrapper for these nested values and omitted the items field in an empty Dictionary. V2 emitted one wrapper and an explicit empty items array. The extension does not alter either original serializer or normalize that difference.

The fixtures are verified against their own original complete workflows. They do not assert that Legacy and V2 originally emitted identical action counts or wrappers.

## Preserving names after an edit

The first candidate passed native equality for an unchanged import but failed the scalar-edit assertion: its Dictionary producer changed from the original custom name to `Dictionary`. An initial repair in `lower.go` did not affect the active path and was reverted byte-for-byte.

The active runtime Dictionary path passes through `literal_list.go`. Its private helper now accepts a name from the existing binding resolver only when a pending imported binding UUID and original output-name specification exist. A Dictionary emitted as a native List element still receives the original anonymous `Dictionary` name. The original UUID allocator, shared provenance matching, generic codecs and strict comparison are unchanged.

Nonempty authored or opaque Unicode names, and complete name omission, are covered by actual edit tests. An explicitly empty producer name and an absent producer name with a named consumer stay at the original exact fallback.

## Actual qualification

| Retained stage | Observed result | Interpretation |
| --- | --- | --- |
| Original Mac producer | Six CLI calls, all exit 0 | Three synthetic sources in both original dialects; native outputs retained |
| Original Linux producer | Build and two distinct CLI calls exit 0 | Earlier-action reference/interpolation and If-region fixtures |
| Baseline attempt 01 | Sentinel timeout during cold setup; no test events | Setup failure, not a product result |
| Baseline attempt 02 | Exit 1; six readability cells fail after exact fallback equality succeeds | Reproduces the missing natural import |
| Candidate 01 | 68 named PASS, 1 FAIL | Nested edit changed the producer output name |
| Candidate 02 | 1 named PASS, 7 FAIL | Initial naming fix missed the active path; name boundary controls exposed unsupported shapes |
| Candidate 03 | Exit 0; 77 named PASS, 0 FAIL, 0 SKIP | Frozen final source; 13 top-level methods including two unchanged original regression methods |

The final run started at 2026-12-05 22:48:16 UTC and completed at 22:50:23 UTC. Its manifest remained unchanged throughout execution. It used Go 1.24.13 on the authorized Linux server, with a private cache, `GOMAXPROCS=2`, `-p=1`, `-parallel=1`, `-count=1`, and the exact selection in the retained receipt.

The 77 count includes parent tests and subcases. It is not a count of independent requirements. The tests compare complete typed trees for XML and binary Plists and retain the unmodified n=7 to n=8 edit assertion. They also exercise malformed carriers, actual Legacy preservation, mobile/lossless entry points, mode rejection, prior accepted decisions, output-name boundaries, and anonymous Dictionary values within a native List.

An independent real agent read the complete change and tests, verified all 20 current and archived manifest entries, rehashed the original raw output, and independently counted 77 unique run/pass events. The reviewer executed no tests and changed no source. The exact peer receipt is included.

## Evidence and limits

`qualification.json` identifies the tested source, exact producer receipts, final result and peer. `evidence.tar.gz` retains the original baseline/failing/final logs and source snapshots, six recovered original Mac sources/Plists/stdout/stderr, both full Linux producer records, and the independent peer receipt. `evidence-inventory.json` lists every archive member and its byte hash. Original Mac files were transferred through authorized Sentinel reads after process creation failed; the transfer receipt records the exact paths and hash checks.

The eight synthetic native fixtures are also checked in under `testdata/hybrid-nested-containers/` for the focused tests. No private user Shortcut corpus is included.

This is bounded compiler/import qualification. It claims no Apple runtime execution, UI acceptance, performance gain, full CI, 56-gate completion, 179-requirement completion, signing or release. The exact component must be integrated with the separately owned branches before any overall product claim.

Existing CI workflows are unchanged. A `next/*` branch push avoids the reserved full Build & Test and OpenMinis jobs. A pull request containing `import.go` matches the existing Shortcut Corpus workflow on every base, including draft PRs; PR creation is coordinated with the current CI owner.
