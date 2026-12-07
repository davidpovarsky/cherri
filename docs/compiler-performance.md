# Compiler performance measurements

The cold CLI comparison and the in-process benchmarks answer different questions. The CLI cohort measures a new compiler process from fork/exec through wait4. It uses the same Go toolchain, two CPUs, two warmup pairs and 30 measured pairs for each of startup, minimal Legacy and the retained audit fixture. Its original process supervisor and timing runner remain unchanged.

`BenchmarkP15MobileCompiler` calls the real embedded entry point with its mutexes, resets, preview source map and symbol response. The public default is a nested V2 example containing Hebrew. `BenchmarkP15LegacyFileCompiler` calls the original Legacy file pipeline, restores the original compiler definitions between iterations and writes an unsigned local output. That reset cost is included and must not be mislabeled as CLI process-start time.

For an existing private fixture, set `CHERRI_PERF_INPUT` to its local path. The mobile benchmark additionally requires `CHERRI_PERF_MODE=legacy` or `v2`. Do not put private fixtures, profiles, raw source paths or benchmark logs in the repository. Signing is disabled.

Use the selected Go toolchain and a separately owned output directory:

```sh
go test -c -o /path/to/owned/cherri-perf.test .
/path/to/owned/cherri-perf.test -test.run='^$' -test.bench='^BenchmarkP15MobileCompiler$' -test.benchtime=100x -test.count=1 -test.benchmem -test.cpuprofile=/path/to/owned/cpu.pprof -test.memprofile=/path/to/owned/memory.pprof
```

A fixed iteration count makes profiling bounded. The Go benchmark harness also performs its calibration call and each benchmark warms the real service before resetting its timer. Do not treat the requested iteration count as the total number of compiler calls. `CHERRI_PERF_OUTPUT` optionally retains the last produced unsigned plist using a create-only file; use this only with one benchmark and `-test.count=1`. For separate uninstrumented sample processes, give each process a fresh output path. Never reuse one output path across repeated benchmark invocations.

CPU/heap profiles alter execution and must be kept separate from uninstrumented timings. Report allocations separately from RSS. Preserve all failures and samples, the complete source/binary/toolchain identity, actual commands and host load. Final product integration remains separate from the bounded source qualification below.


## Profile-supported candidate

The retained same-Go-1.27 measurements on source `a3b2e5a63a688ad7792deab59c32795f87f25dab` completed 192 calls per cohort, including the separate historical source comparison. Four original entrypoint profiles then exposed repeated rune-origin buffer growth in embedded Legacy, eager rune decoding on failed keyword lookahead, and formatting work in V2 registry fingerprints. Instrumented profile timings are separate from uninstrumented acceptance.

The candidate reserves and reuses origin storage only within the existing request, streams keyword lookahead without moving a failed cursor, and preserves the complete original fingerprint encoding with direct typed appends. Every registry clone still copies mutable metadata and hashes its current content; no catalog fingerprint cache or state-sharing shortcut is introduced. The differential tests retain the original fingerprint/keyword algorithms as independent compatibility oracles, exercise all current catalog entries plus Unicode and floating-point metadata, and verify grow/shrink source origins and mutation rejection. Acceptance and before/after timing remain attached to the exact source freeze; this section does not claim a measured improvement before those checks finish.


## Qualified measurements: 6 December 2026

The source implementation is `8651625428528a27dc2560f899d9d3ab800ffbe6`; `efbbca1cf89d6f5486c54588233ce74d61d43003` changes only the new schema test fixture. The baseline production source is `a3b2e5a63a688ad7792deab59c32795f87f25dab`. Both were compiled with the identical authenticated Go 1.27.0 toolchain and build flags. This source qualification is separate from later product integration and Apple acceptance.

| Original entrypoint | Before median | After median | Median time change | Before p95 | After p95 |
| --- | ---: | ---: | ---: | ---: | ---: |
| CLI startup | 11.241 ms | 10.909 ms | -2.95% (uncertain) | 18.352 ms | 14.717 ms |
| CLI minimal Legacy | 26.703 ms | 23.047 ms | -13.69% | 29.464 ms | 26.092 ms |
| CLI audit Legacy | 42.182 ms | 36.395 ms | -13.72% | 45.200 ms | 40.882 ms |
| Embedded audit Legacy | 28.202 ms/op | 16.178 ms/op | -42.64% | 31.834 ms/op | 17.681 ms/op |
| Embedded nested V2 | 22.850 ms/op | 17.045 ms/op | -25.40% | 26.109 ms/op | 20.331 ms/op |

Each row has 30 before/after pairs. CLI uses the original 12 warmup plus 180 measured process protocol. The two API rows use 8 warmup plus 120 measured processes; every process performs 20 timed iterations and three separately logged calibration/warm calls, totaling 2,944 actual internal compiler calls. Those calls retain the real mutexes, resets, source mapping, symbol response and serialization. Every retained output matches the complete original workflow after only complete UUID strings are relabeled; no plist fields are discarded. The API Legacy and V2 fixtures contain 96 and 11 native actions respectively. This is structural qualification, not Apple device execution.

The paired 95% bootstrap intervals for the ratio of medians are [-18.30%, -10.34%] for minimal CLI, [-16.38%, -11.54%] for audit CLI, [-43.59%, -41.66%] for embedded Legacy and [-27.08%, -23.74%] for embedded V2. Startup's interval is [-7.96%, +4.28%], so these data do not establish a startup improvement. The intervals describe this one host/cohort; they do not replace independent machine or operating-system replication. p95 is the nearest-rank value at ceil(0.95 * 30).

Embedded Legacy median allocation fell from 17,744,682.5 to 6,144,724 bytes/op. Embedded V2 fell from 3,248,739.5 to 2,626,925.5 bytes/op and from 57,606 to 20,590 allocations/op. CLI audit median peak RSS rose slightly from 19,408 to 19,600 KiB. Allocation volume and peak resident memory are different measures; the change is not a universal memory reduction claim.

The earlier same-Go current-source versus upstream comparison remains retained: the current audit median was 42.321 ms and the upstream median 28.715 ms in that separate paired cohort. The optimized source was then compared directly with the unchanged current binary above. Do not divide medians from those different cohorts to claim a final paired speedup against upstream.

### Correctness and reproducibility

All 29 focused methods passed: 24 existing controls and five new regressions. They cover every current catalog entry and full-catalog fingerprint parity against the retained original encoding, typed metadata and exact refusals, clone/request isolation, Unicode keyword cursor behavior, generated/authored source boundaries, CRLF and Hebrew, source editing and recovery. The final retained accounting combines 13 already passed methods with 16 subsequent methods; it does not replay the passed groups. Two harness issues are preserved in the qualification record: an unsupported synthetic block-signature fixture and the original package working-directory requirement for `TestDefaultRegistry`. The production implementation was unchanged by those corrections.

The fixed paired sampling protocol is appropriate for detecting a substantial compiler regression on a controlled runner. This delivery keeps timing as a measured report, with no unmeasured hard latency threshold or noisy shared-CI speed gate. The semantic differential controls run as ordinary Go tests. Full raw JSON, profiles, source/output bodies, source and toolchain maps, process receipts and failure records remain in private custody.

Public artifacts: [measurement summary](evidence/compiler-performance-20261206/summary.json), [all 320 sample rows](evidence/compiler-performance-20261206/samples.csv), and [qualification receipts](evidence/compiler-performance-20261206/qualification.json).
