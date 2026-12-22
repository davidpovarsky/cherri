//go:build ios || cherri24 || cherri30

package main

import (
	"encoding/json"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"howett.net/plist"
)

// Measure the embedded compiler with a fresh guest for every editor request.
// Keep the source synthetic and avoid filesystem, signing or network inputs.
func BenchmarkOfficial24MobileCompile(b *testing.B) {
	const source = "show(\"synthetic compiler latency fixture\")\n"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		data, err := runCompiler24(source)
		if err != nil {
			b.Fatal(err)
		}
		if len(data) == 0 {
			b.Fatal("empty Shortcut")
		}
	}
}

// Observe the real interpreter cache in one process before use, while warm,
// after its idle callback, and after a fresh request and second idle callback.
// RSS is reported on Linux; the semantic and heap checks are portable.
func TestOfficial24IdleMemoryRelease(t *testing.T) {
	waitIdle := func() {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			preparedCompiler24.mu.Lock()
			idle := preparedCompiler24.active == 0 && preparedCompiler24.program == nil
			preparedCompiler24.mu.Unlock()
			if idle {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("compiler resources were not released after the idle interval")
	}
	snapshot := func(phase string) uint64 {
		runtime.GC()
		var memory runtime.MemStats
		runtime.ReadMemStats(&memory)
		rss := int64(-1)
		if statm, err := os.ReadFile("/proc/self/statm"); err == nil {
			fields := strings.Fields(string(statm))
			if len(fields) >= 2 {
				if pages, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
					rss = pages * int64(os.Getpagesize())
				}
			}
		}
		observation, _ := json.Marshal(map[string]any{
			"phase": phase, "heapAllocBytes": memory.HeapAlloc,
			"heapInuseBytes": memory.HeapInuse, "rssBytes": rss,
		})
		t.Logf("COMPILER24_MEMORY %s", observation)
		return memory.HeapAlloc
	}
	compile := func(text string) {
		t.Helper()
		data, err := runCompiler24("show(\"" + text + "\")\n")
		if err != nil {
			t.Fatal(err)
		}
		var shortcut struct {
			WFWorkflowActions []struct {
				WFWorkflowActionIdentifier string
				WFWorkflowActionParameters map[string]any
			}
		}
		if _, err := plist.Unmarshal(data, &shortcut); err != nil {
			t.Fatal(err)
		}
		if len(shortcut.WFWorkflowActions) != 1 ||
			shortcut.WFWorkflowActions[0].WFWorkflowActionIdentifier != "is.workflow.actions.showresult" ||
			shortcut.WFWorkflowActions[0].WFWorkflowActionParameters["Text"] != text {
			t.Fatalf("request output changed across idle eviction: %#v", shortcut)
		}
	}

	waitIdle()
	before := snapshot("before")
	compile("before idle")
	preparedCompiler24.mu.Lock()
	warm := snapshot("warm")
	preparedCompiler24.mu.Unlock()
	waitIdle()
	released := snapshot("idle")
	if warm <= before || released > before+(warm-before)/2 {
		t.Errorf("idle eviction retained the compiled program: before=%d warm=%d idle=%d", before, warm, released)
	}
	compile("after idle")
	waitIdle()
	after := snapshot("second-idle")
	if warm > before && after > before+(warm-before)/2 {
		t.Errorf("a fresh request retained code after its own idle interval: before=%d warm=%d idle=%d", before, warm, after)
	}
}

// Isolate the real idle callback body from scheduler/polling delay. The separate
// memory-release test exercises the actual two-second timer and reclamation.
func TestOfficial24IdleCallbackCost(t *testing.T) {
	measure := func() time.Duration {
		t.Helper()
		start := time.Now()
		data, err := runCompiler24("show(\"synthetic compiler latency fixture\")\n")
		if err != nil || len(data) == 0 {
			t.Fatalf("compile measurement failed: %v", err)
		}
		return time.Since(start)
	}
	evict := func() time.Duration {
		t.Helper()
		preparedCompiler24.mu.Lock()
		generation := preparedCompiler24.generation
		if preparedCompiler24.active != 0 || preparedCompiler24.program == nil || preparedCompiler24.idleTimer == nil {
			preparedCompiler24.mu.Unlock()
			t.Fatal("measurement requires an idle prepared program")
		}
		preparedCompiler24.idleTimer.Stop()
		preparedCompiler24.mu.Unlock()
		start := time.Now()
		preparedCompiler24.evictIdle(generation)
		return time.Since(start)
	}
	cold := measure()
	preparedCompiler24.mu.Lock()
	firstRuntime := preparedCompiler24.runtime
	preparedCompiler24.mu.Unlock()
	warm := measure()
	preparedCompiler24.mu.Lock()
	reused := preparedCompiler24.runtime == firstRuntime
	preparedCompiler24.mu.Unlock()
	if !reused {
		t.Fatal("warm measurement did not reuse the same prepared runtime")
	}
	imports := firstRuntime.Module("wasi_snapshot_preview1")
	pause := evict()
	if imports == nil || !imports.IsClosed() {
		t.Fatal("measured callback did not close the idle runtime")
	}
	after := measure()
	preparedCompiler24.mu.Lock()
	recreated := preparedCompiler24.runtime != firstRuntime
	preparedCompiler24.mu.Unlock()
	if !recreated {
		t.Fatal("request after eviction reused the closed runtime")
	}
	evict()
	observation, _ := json.Marshal(map[string]any{
		"coldNanoseconds": cold.Nanoseconds(), "warmNanoseconds": warm.Nanoseconds(),
		"idleCallbackNanoseconds": pause.Nanoseconds(), "afterEvictionNanoseconds": after.Nanoseconds(),
		"idleCallbackScope": "close compiled code and runtime, then process-wide FreeOSMemory",
	})
	t.Logf("COMPILER24_LIFECYCLE_COST %s", observation)
}
