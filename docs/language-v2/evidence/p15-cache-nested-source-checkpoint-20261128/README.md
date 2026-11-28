# Nested-List cache source checkpoint — 2026-11-28

**Status: in progress.** This is a recoverable source snapshot, not an adopted
implementation or a successful compiler, model, native, CI, or final acceptance run.

The candidate extends cache persistence to present V2 homogeneous pure List
chains with Text, Number, or Bool leaves. It preserves compiler-owned List cells,
including empty inner Lists, and compares the complete reconstructed archive node
before accepting a hit. New Map-bearing cell layouts, Optional/None, mixed values,
Record, Legacy containers, and File remain excluded.

## Exact source

- Base commit: `1c3a29f89a3c7eaa514bfba60d1391d526ca176a`.
- Base tree: `9bed597bb6ce51ce50dd1e8d22f6067d136ca795`.
- Frozen candidate tree: `f2b9300270df288a7dc1d05e06593acc94097ea5`.
- Original source manifest: `2321a1386b824b9e89208ff6ac8fc7e50fd498f3df90d120233fa9ed8b941dad`.
- All 14 authored source/fixture files, exact staged patch, 1,025 build input pins,
  original status, and the exact focused runner are included in `source-evidence.tar.gz`.
- All nine protected production paths retain their original hashes.

The publication commit adds evidence only to its base tree. It does **not** install
the candidate files into production paths or have the candidate tree identity.
Go snapshots stay inside the archive, so this checkpoint adds no Go packages.

## Evidence and remaining work

Independent static review accepts the production change and focused fixtures.
The baseline CLI rejected all nine new examples with `E_CACHE_VALUE_TYPE`; three
already-supported controls compiled. This checkpoint includes that original
receipt, not its complete raw output collection.

The first focused-Go launch acknowledgment timed out during a host interruption.
After reconnection, the exact source, staged tree, runner and build pins were
unchanged. No launch/start/green files or matching owned processes were observed.
Historical execution remains unproven. A new dispatch was not started at this
checkpoint because the primary integration session owns the current Go window.
No Go success, timeout, or semantic failure is inferred from transport failure.

The separate graph oracle is still under independent review. Its local helper
checks do not constitute execution of actual compiler graphs. Actual new graph
execution, source-bound focused Go, and integration/provenance publication remain
pending. Original native Stored Content, cross-run/TTL/clock/scope/concurrency,
physical iPad, complete CI and formal acceptance requirements remain open.

The TTL fixture change admits a qualified typed V2 consumer and requires a
specific Legacy `E_CACHE_VALUE_TYPE` rejection. The original Go string escaping
was valid; this change is not a syntax repair.

## Recovery

Verify the archive and all members against `manifest.derived.json`. Extract only
into a separate scratch directory. On a clean checkout of the exact base, apply
`freeze-01/source-diff.original.patch`; compare every authored file and build
input against the original manifests, then require `git write-tree` to equal the
candidate tree above. The public checkpoint is evidence, not a reason to bypass
source ownership, existing run reconciliation, resource admission, or review.

The archive was assembled deterministically from exact original member bytes.
All original failed/partial launch evidence and operational records are retained
separately. No original result was rewritten.
