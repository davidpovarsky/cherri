# V5 compiler and native development successor — 2026-12-14

This branch preserves the frozen PR113 base and combines the reviewed development changes with ordinary history-preserving merges:

| Component | Original commit | Delivery |
| --- | --- | --- |
| Fixed WASM code reuse, fresh guests and idle eviction | f8dffd76b0dbe32d1bd0dc6b197a1ce4323d4ba0 | PR116 |
| Bounded Retry-After conversion and public-unicast classification | ea8399a2fb88f97e0791cffdd89b98f980ab066b | PR117 |
| Opt-in function preview navigation provenance | 7ed6f70f1353ef4dda3966223e65a5ce43984f36 | PR118 |
| Native viewport, parameter hit area and history scheduling | 26301ef4895d9d4bdd8fc19ca5b51d0f988f6413 | PR119 |
| Original native test locator/custody repair | 644755aaa9ab36f78871725f73150c13ff4d2830 | PR119 |

The original component branches and commit identities remain intact. The 25 compiler-component paths do not overlap one another. The five native paths do not overlap those compiler changes. All adopted files are byte-identical to their original delivery commits. No protected release branch, signing or TestFlight action is involved.

## Actual combined checks

Compiler merge head: `f9b3051ec68090eead6f5b74a1a881366076c214`.
Go 1.27.5 linux/amd64, GOMAXPROCS=2, GOMEMLIMIT=2GiB, offline dependencies.

The first run omitted the `cherri24` build tag. Its event inventory contains navigation tests only, so it is **not evidence of compiler24 execution**. Its original log and receipt are retained. It did qualify 10 lowerer boundary identities and 28 offline resolver identities, with zero failures/skips.

The corrected run used the original `-tags=cherri24` and the byte-identical fixed embedded WASM:
`46383c5ef93ccd3367ee4e304365a6fb3177e869f7b56eb96409e1864cb667e7`.

```sh
go test -p=2 -tags=cherri24 -count=1 -json \
  -run '^(TestPreviewNavigation|TestOfficial24MobileIsolation|TestOfficial24RequestStateIsolation|TestOfficial24ConcurrentRequests|TestOfficial24CacheLifecycle|TestOfficial24IdleEvictionPreservesActiveGuest)' .
go test -p=2 -count=1 -json -run '^TestPreviewNavigationFrozenBoundary$' ./internal/language/lower
go test -p=2 -count=1 -json ./internal/icloudshortcut
```

The tagged run, job `job_41e230c56ef0`, passed 39 named identities with zero failures/skips. Its inventory explicitly includes all five required compiler24 parent methods and all four navigation parent methods. The lowerer and resolver results above remain separate: 39 + 10 + 28 named identities, including parents/subtests, not assertions. The duplicated untagged navigation results are not counted again.

All 23 retained full navigation responses, including opted-in and original responses plus failed compilation, are byte-identical to the qualified PR118 outputs. Source hashes and Git state remained unchanged during both runs. Peak tagged-run RSS was 1,998,556 KiB. The original 15-second request deadline was unchanged.

Full instrumented cold-guest race execution previously exceeded that original deadline and remains a failure, not a full-race PASS. PR116's source-matched scoped race/lifecycle and memory evidence remains documented with its limits. No performance benchmark was rerun for this merge.

## Native boundary and open acceptance

Roni's native product and separate harness commits were subsequently merged without conflicts. Their source review and actual List/Wrap 2/2 acceptance are bound to the original PR119/e2b run with Live Preview off, source Undo/Redo and manual Build. The Live Preview on controls remain open: their observed failures occurred before history at missing/offscreen target fields. This document does not relabel them as passing.

The added Swift files do not change any Go source, and the tested compiler files remain byte-identical. No claim is made that the native consumer of the new navigation sidecar, its Core rebuild or the full UI suite has passed on this combined tree. Roni continues that work on a separate accepted-source branch.

The original CurrentDate legacy-parity fixture remains `PARITY_DIFFERENCE`; neither the comparator nor its thresholds were changed. Fresh original56 remains source-bound 55 PASS + R22 blocked by platform. RP43 still requires its actual capacity and custody gates. None of those gates is closed by this integration.

`validation.json` and `originals-manifest.json` bind the receipts and all retained original artifacts in `originals.tar.gz`. The archive includes both the initially incomplete-tag run and the corrected tagged run, with the exact bounded producer scripts. Every archive member was read back and rehashed before publication.
