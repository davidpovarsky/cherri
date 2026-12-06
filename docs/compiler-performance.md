# Compiler performance measurements

The cold CLI comparison and the in-process benchmarks answer different questions. The CLI cohort measures a new compiler process from fork/exec through wait4. It uses the same Go toolchain, two CPUs, two warmup pairs and30 measured pairs for each of startup, minimal Legacy and the retained audit fixture. Its original process supervisor and timing runner remain unchanged.

`BenchmarkP15MobileCompiler` calls the real embedded entry point with its mutexes, resets, preview source map and symbol response. The public default is a nested V2 example containing Hebrew. `BenchmarkP15LegacyFileCompiler` calls the original Legacy file pipeline, restores the original compiler definitions between iterations and writes an unsigned local output. That reset cost is included and must not be mislabeled as CLI process-start time.

For an existing private fixture, set `CHERRI_PERF_INPUT` to its local path. The mobile benchmark additionally requires `CHERRI_PERF_MODE=legacy` or `v2`. Do not put private fixtures, profiles, raw source paths or benchmark logs in the repository. Signing is disabled.

Use the selected Go toolchain and a separately owned output directory:

```sh
go test -c -o /path/to/owned/cherri-perf.test .
/path/to/owned/cherri-perf.test -test.run='^$' -test.bench='^BenchmarkP15MobileCompiler$' -test.benchtime=100x -test.count=1 -test.benchmem -test.cpuprofile=/path/to/owned/cpu.pprof -test.memprofile=/path/to/owned/memory.pprof
```

A fixed iteration count makes profiling bounded. The Go benchmark harness also performs its calibration call and each benchmark warms the real service before resetting its timer. Do not treat the requested iteration count as the total number of compiler calls. `CHERRI_PERF_OUTPUT` optionally retains the last produced unsigned plist using a create-only file; use this only with one benchmark and `-test.count=1`. For repeated uninstrumented samples, leave that output variable unset.

CPU/heap profiles alter execution and must be kept separate from uninstrumented timings. Report allocations separately from RSS. Preserve all failures and samples, the complete source/binary/toolchain identity, actual commands and host load. The measurement task remains open until a profile-supported change is verified for correctness and compared under the same conditions.


## Profile-supported candidate

The retained same-Go-1.27 measurements on source `a3b2e5a63a688ad7792deab59c32795f87f25dab` completed 192 calls per cohort, including the separate historical source comparison. Four original entrypoint profiles then exposed repeated rune-origin buffer growth in embedded Legacy, eager rune decoding on failed keyword lookahead, and formatting work in V2 registry fingerprints. Instrumented profile timings are separate from uninstrumented acceptance.

The candidate reserves and reuses origin storage only within the existing request, streams keyword lookahead without moving a failed cursor, and preserves the complete original fingerprint encoding with direct typed appends. Every registry clone still copies mutable metadata and hashes its current content; no catalog fingerprint cache or state-sharing shortcut is introduced. The differential tests retain the original fingerprint/keyword algorithms as independent compatibility oracles, exercise all current catalog entries plus Unicode and floating-point metadata, and verify grow/shrink source origins and mutation rejection. Acceptance and before/after timing remain attached to the exact source freeze; this section does not claim a measured improvement before those checks finish.
