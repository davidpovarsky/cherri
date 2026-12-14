# Cherri 2.4 editor-request compiler cache

The embedded interpreter previously decoded, validated and compiled the same
fixed WASM program for every editor request. The baseline allocation profile
attributes about 84% of allocated bytes to interpreter program compilation.

This change reuses only that fixed program and its WASI imports during an active
editing burst. Every request still creates an anonymous guest with its own
memory, globals, input, output and diagnostics. The 15-second request context,
128MiB guest memory limit, 1MiB source limit and stream limits are unchanged.

A lease counter keeps the shared runtime alive until every guest has closed.
An idle callback runs after two seconds with no active request. A generation
guard prevents a stale callback from closing a newer guest. The callback closes
compiled code and runtime, then calls Go's process-wide debug.FreeOSMemory.
Initialization errors and canceled preparation are not retained.

## Memory and latency trade-off

An initial lifetime-cache prototype retained about 320MiB of sampled Go heap
after GC and was rejected. The accepted implementation was observed in one
process with GC at each measurement:

| Phase | Heap allocated, bytes | RSS, bytes |
| --- | ---: | ---: |
| Before use | 1,242,352 | 22,335,488 |
| Warm program | 342,536,232 | 422,084,608 |
| After natural idle callback | 1,236,880 | 44,818,432 |
| New request and second idle callback | 1,237,584 | 45,490,176 |

RSS remains above the initial process value; returning the program's heap does
not imply that every runtime or executable page disappears.

A separate cost observer invoked the exact idle-callback body after stopping
its pending timer, isolating close/GC cost from timer scheduling. It measured
58.824ms for close plus process-wide FreeOSMemory. The preceding cold request
was 1.784s, warm reuse 0.597s, and the next request after eviction 1.678s. These are
individual observations. The natural two-second timer and active-guest
protection were tested separately.

The two-second interval trades reuse during an editing burst for prompt idle
memory release. A later request pays initialization again. Process-wide GC can
pause other Go work; the observed callback cost is not a platform-wide bound.

## Observed smoke benchmark

Same synthetic source, Go 1.27.5, Linux/amd64, GOMAXPROCS=2 and GOMEMLIMIT=2GiB.
Each side has three observations of three timed iterations. Runs occurred on
a shared host at different times, so elapsed-time results are exploratory,
not a controlled latency gate or overall compiler-performance acceptance.

| Metric | Before | Accepted cache |
| --- | ---: | ---: |
| Observed time per operation | 1.821–2.299s | 0.627–0.687s |
| Allocated bytes per operation | about 401.75MB | about 35.61MB |
| Allocations per operation | about 445,300 | about 149,200 |
| Benchmark process peak RSS | 773,888KiB | 489,164KiB |

The roughly 91% allocation-byte reduction removes repeated program preparation;
it does not remove the guest's own compilation work.

## Validation

The accepted product source passed six normal test parents and seven original
subcases, including warning-clean XML, errors, limits, sequential declaration
isolation, concurrent request isolation, cache cancellation recovery, active
guest protection, and natural idle memory release. The concurrent-request test
also passed alone in a fresh process. An additive cost observer passed on
byte-identical product source.

Two cache lifecycle/eviction methods passed with Go's race detector using a
minimal valid WASM program. Full Cherri execution under race instrumentation
hit the unchanged 15-second limit in both a cold concurrent run and a single
original request. Those failures are retained; full-compiler race is not
accepted.

validation.json contains exact source hashes, commands, raw benchmark rows,
memory observations, failure logs and source-bound receipt metadata. Private
original binaries, profiles and all complete logs remain in the existing
authorized evidence custody.

Reproduction after preparing the existing embedded WASM artifact:

~~~sh
go test -tags=cherri24 -run '^TestOfficial24' -count=1 .
go test -race -tags=cherri24 -run '^TestOfficial24(CacheLifecycle|IdleEvictionPreservesActiveGuest)$' -count=1 .
go test -tags=cherri24 -run '^$' -bench '^BenchmarkOfficial24MobileCompile$' -benchtime=3x -count=3 .
~~~

The original compiler/guest implementation, language semantics and Apple
permissions are unchanged. Apple-specific performance, QL22, the wider
Legacy/V2 comparison matrix and release acceptance remain separate.
