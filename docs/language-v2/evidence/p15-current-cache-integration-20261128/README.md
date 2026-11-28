# Current-source cache integration and original catalog evidence — 28 November 2026

The published current compiler source is **e83b337f5afc507437777e86477cb42cc4ae242c**, an exact merge of published S `8f8083bb13b6682245b1fdf5987dea7be05e117c` and the reviewed cache/archive proof lineage `d7679b2936b672b0afb60ccb04cd80e2aa6ce68f`. The union contains 8,155 tracked paths. The 23 changes on S and 161 supplemental changes have no overlapping paths.

The original primary worktree and its two uncommitted CM reports were preserved byte-for-byte. Current execution used a separate clean full-history ordinary clone, without alternates or shared hardlinks. Main and every unrelated remote branch remain unchanged.

## Macro coverage and report adoption

The unchanged macro generator ran on clean source e83b337f with Go 1.24.13 on Linux ARM64. Its original 600-second maximum, the verifier's 300-second maximum and the 15-second diff check were preserved. Actual generation took 23.557 seconds; verification took 16.337 seconds.

- All 21 compiler fixtures passed.
- All 56 causal macro mutations and 314 label mutations were exercised.
- Twelve label compiler fixtures were exercised.
- The separate original verifier passed 61 of 61 checks.
- Every owned process group was absent on completion; there was no timeout, cancellation or cleanup signal.

Only the two generated macro JSON/Markdown reports were adopted in **2a7d664691d1dc155d07c6f3191341a27f76beb7** (M). They retain their actual compiler source e83b337f. All eleven macro release obligations remain open.

## Actual public products and fresh raw505 on M

On clean M, the public test binary, compiler and migrator were built once under their 600-second command maxima. Their actual build metadata records M and `vcs.modified=false`.

| Product | Bytes | SHA256 |
| --- | ---: | --- |
| Public test binary | 41,954,672 | 67381fc360dc2ec3ea4ac32138fe50d358cb8691d63da580c049c82c77622b23 |
| Compiler | 25,188,047 | d2ef403688e9471b60f2d2ed6335f9a8a4f5f286a1c7b2854a59c9003c1a8611 |
| Migrator | 7,008,480 | d6efebeffb6676db1fcd65288d29f7c720f23d60ba4fa53e5a3028aa243b13f8 |

The original two raw catalog producers then ran in one Go invocation with `-count=1 -json -timeout=15m -parallel=2` and the exact two-name selection. Actual duration was 22.483 seconds. Both named tests passed, the complete stream contains 108 JSON events, and there were no failed or skipped results. All six owned process groups closed.

The actual output contains 505 unique entries: 497 callable actions and eight constructs. Every entry passes Legacy compile, V2 compile, identifier, parameter contract, decompile, roundtrip and structural roundtrip. The separate parameter artifact reports 505 passing contracts and no failures. An additional read-only intake recounted all per-entry and six parameter-dimension/subkind populations, joined the two action-name sets and checked the complete unchanged source witness.

The 8,155-path physical source inventory was byte-identical before and after (witness SHA256 `5bcde1eeefa68fd9e2760d3325138c6b96fa1e2a94c9544472fd477c800c6c0c`). The independent integration owner separately reviewed the original result and recount before this evidence adoption.

Both newly produced raw files are **already byte-identical to their tracked counterparts**. This evidence child records the fresh execution and intake; it does not manufacture a raw-data change or rewrite the historical raw reports.

| Raw output | Bytes | SHA256 |
| --- | ---: | --- |
| p10-505-execution-evidence.json | 717,877 | dd4532b8ff7d025cd09821979ce785d4ba4f2c4461877686d8d26b4c4779bf28 |
| p10-505-parameter-contract-evidence.json | 1,814,832 | 74c5ed6ffb65594937aefcf248cef7f1d5ed47388fc57352c148f478e14f8eb5 |

## Preserved originals and execution limits

The archive retains 87 original files, 12,666,177 uncompressed bytes, including CM results and generated copies, complete physical source witnesses, actual raw artifacts and streams, product metadata, source joins, publication receipts and submitted controller source. Binary products and temporary compiler caches are retained on Oracle separately. Every archived member was read back and matched against its original bytes and hash.

Archive SHA256: **0b341fbdbeeb1bb4bfbccd76520be8b405f043cda7b3f2a1620f07d850cb8935**.

The first public-product launch failed before starting any Go command because its clean PATH did not locate a relative `runuser` executable. Its original failure is retained. Attempt 02 changed only that launcher to the absolute established executable and completed the actual builds and raw producers. No successful test was rerun to repair that launch failure.

The bounded credential-pattern scan found no matches in the retained archive inputs. It is not an exhaustive environment scan.

## Remaining gates

Native specimen parity and Apple runtime counts in raw505 are both **zero**. This compiler/structural result does not prove native File/Stored Content, signed import, physical iPad, full Go/CI, formal 179 acceptance, installed consumers or project release. Current canonical action ledgers, derived ledgers, the 56 release gates, full-suite execution and native diagnostic routing continue separately on their actual bound sources. The original cache and project tasks remain open.
