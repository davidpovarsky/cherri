//go:build ios || cherri24 || cherri30

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tetratelabs/wazero"
	"howett.net/plist"
)

func TestOfficial24MobileIsolation(t *testing.T) {
	const mode = embeddedOfficialMode
	const valid = "@name = \"hello\"\nshow(@name)\n"
	doc := mobileDocumentContext{URI: "file:///tmp/input.cherri", DocumentID: "e394ecbf-a083-48dc-9435-e13b0fe63b7c", Revision: 7, AssetRevision: 3}
	for _, tc := range []struct {
		name, source, reason string
		sign                 bool
	}{
		{"official", valid, "", false},
		{"nonfatal warning", "stop()\nshow(\"unreachable\")\n", "", false},
		{"syntax", "show(\n", "Value expected", false},
		{"local file", "#include 'input.cherri'\n", "Local includes", false},
		{"sign", valid, "unsigned", true},
		{"limit", strings.Repeat(" ", 1<<20+1), "exceeds", false},
		{"fresh declarations after errors", valid, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := compileForMobileDocumentWithOptions(tc.source, "Document", mode, tc.sign, CompileOptions{}, &doc)
			if r.Mode != mode || r.Document == nil || *r.Document != doc || r.SignedBase64 != "" || r.PreviewSourceMap != nil || r.SourceSymbols != nil {
				t.Fatal("unexpected document, mode, or native metadata")
			}
			if tc.reason != "" {
				if r.OK || !strings.Contains(r.Error, tc.reason) || r.PlistBase64 != "" {
					t.Fatalf("expected %q, got %q", tc.reason, r.Error)
				}
				return
			}
			if !r.OK {
				t.Fatal(r.Error)
			}
			data, err := base64.StdEncoding.DecodeString(r.PlistBase64)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(data, []byte(xml.Header)) {
				t.Fatal("Shortcut output contains text before its XML declaration")
			}
			var result struct {
				WFWorkflowActions []struct{ WFWorkflowActionIdentifier string }
			}
			if _, err = plist.Unmarshal(data, &result); err != nil {
				t.Fatal(err)
			}
			actions := result.WFWorkflowActions
			if len(actions) == 0 || actions[len(actions)-1].WFWorkflowActionIdentifier != "is.workflow.actions.showresult" {
				t.Fatalf("unexpected actions: %v", actions)
			}
		})
	}
	if r := compileForMobile("show(\"V2\")\n", "V2", false); !r.OK || r.Mode != "v2" {
		t.Fatalf("V2 regression: %s", r.Error)
	}
}

func TestOfficialOtherVersionIsRefused(t *testing.T) {
	other := "upstream-3.0"
	if embeddedOfficialMode == other {
		other = "upstream-2.4"
	}
	r := compileForMobileMode("show(\"x\")\n", "Other", other, false)
	if r.OK || r.PlistBase64 != "" || !strings.Contains(r.Error, "This build embeds "+embeddedOfficialName) {
		t.Fatalf("a different official version was not refused: ok=%v error=%q", r.OK, r.Error)
	}
}

func TestOfficial24RequestStateIsolation(t *testing.T) {
	if _, err := runCompiler24("@requestValue = \"synthetic private value\"\nshow(@requestValue)\n"); err != nil {
		t.Fatal(err)
	}
	if data, err := runCompiler24("show(@requestValue)\n"); err == nil || !strings.Contains(err.Error(), "Undefined variable reference") || len(data) != 0 {
		t.Fatalf("a previous request leaked its declaration: error=%v, output=%d bytes", err, len(data))
	}
	for _, value := range []string{"first request", "בקשה נפרדת 🚀", "last request"} {
		data, err := runCompiler24("show(\"" + value + "\")\n")
		if err != nil {
			t.Fatal(err)
		}
		var result struct {
			WFWorkflowActions []struct {
				WFWorkflowActionIdentifier string
				WFWorkflowActionParameters map[string]any
			}
		}
		if _, err := plist.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}
		if len(result.WFWorkflowActions) != 1 {
			t.Fatalf("expected only the current request action: %#v", result.WFWorkflowActions)
		}
		action := result.WFWorkflowActions[0]
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.showresult" || action.WFWorkflowActionParameters["Text"] != value {
			t.Fatalf("request output changed or leaked: %#v", action)
		}
	}
}

// Each request must get its own WASI streams and mutable Go guest state, even
// when the compiled program and its imports are shared by concurrent callers.
func TestOfficial24ConcurrentRequests(t *testing.T) {
	type requestResult struct {
		value string
		data  []byte
		err   error
	}
	results := make(chan requestResult, 4)
	for _, value := range []string{"concurrent first", "בקשה מקבילה 🚀", "concurrent last", ""} {
		go func(value string) {
			source := "show(\"" + value + "\")\n"
			if value == "" {
				source = "show(@unknownConcurrentValue)\n"
			}
			data, err := runCompiler24(source)
			results <- requestResult{value, data, err}
		}(value)
	}
	for range 4 {
		result := <-results
		if result.value == "" {
			if result.err == nil || !strings.Contains(result.err.Error(), "Undefined variable reference") || len(result.data) != 0 {
				t.Errorf("a failed request escaped its own result: error=%v, output=%d bytes", result.err, len(result.data))
			}
			continue
		}
		if result.err != nil {
			t.Errorf("request %q failed: %v", result.value, result.err)
			continue
		}
		var shortcut struct {
			WFWorkflowActions []struct {
				WFWorkflowActionIdentifier string
				WFWorkflowActionParameters map[string]any
			}
		}
		if _, err := plist.Unmarshal(result.data, &shortcut); err != nil {
			t.Error(err)
			continue
		}
		if len(shortcut.WFWorkflowActions) != 1 {
			t.Errorf("request %q has unexpected actions: %#v", result.value, shortcut.WFWorkflowActions)
			continue
		}
		action := shortcut.WFWorkflowActions[0]
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.showresult" || action.WFWorkflowActionParameters["Text"] != result.value {
			t.Errorf("concurrent request %q changed or leaked: %#v", result.value, action)
		}
	}
}

// A minimal, valid module keeps the cache lifecycle race test separate from
// instrumented execution of the full Go compiler and its 15-second budget.
func TestOfficial24CacheLifecycle(t *testing.T) {
	cache := compiler24Cache{wasm: []byte{0, 97, 115, 109, 1, 0, 0, 0}, idleTTL: 20 * time.Millisecond}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if runtime, program, err := cache.acquire(canceled); !errors.Is(err, context.Canceled) || runtime != nil || program != nil {
		t.Fatalf("canceled initialization was accepted: runtime=%v, program=%v, err=%v", runtime, program, err)
	}

	first, cancelFirst := context.WithTimeout(context.Background(), 15*time.Second)
	runtime, program, err := cache.acquire(first)
	cancelFirst()
	if err != nil {
		t.Fatal(err)
	}
	defer cache.release()

	if gotRuntime, gotProgram, err := cache.acquire(canceled); !errors.Is(err, context.Canceled) || gotRuntime != nil || gotProgram != nil {
		t.Fatalf("a canceled caller reused the program: runtime=%v, program=%v, err=%v", gotRuntime, gotProgram, err)
	}
	next, cancelNext := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelNext()
	var requests sync.WaitGroup
	for range 4 {
		requests.Add(1)
		go func() {
			defer requests.Done()
			reusedRuntime, reusedProgram, err := cache.acquire(next)
			if err != nil || runtime != reusedRuntime || program != reusedProgram {
				t.Errorf("cancellation invalidated the shared program: %v", err)
				return
			}
			defer cache.release()
			guest, err := reusedRuntime.InstantiateModule(next, reusedProgram, wazero.NewModuleConfig().WithName(""))
			if guest != nil {
				defer guest.Close(context.Background())
			}
			if err != nil {
				t.Errorf("fresh guest after cancellation: %v", err)
			}
		}()
	}
	requests.Wait()
}

func TestOfficial24IdleEvictionPreservesActiveGuest(t *testing.T) {
	cache := compiler24Cache{wasm: []byte{0, 97, 115, 109, 1, 0, 0, 0}, idleTTL: 20 * time.Millisecond}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _, err := cache.acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cache.release()

	runtime, program, err := cache.acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	guest, err := runtime.InstantiateModule(ctx, program, wazero.NewModuleConfig().WithName(""))
	if err != nil {
		cache.release()
		t.Fatal(err)
	}
	// The preceding release queued an idle callback. It must not close a guest
	// acquired subsequently, even after that original timer's deadline.
	time.Sleep(60 * time.Millisecond)
	if guest.IsClosed() {
		t.Error("idle callback closed an active guest")
	}
	guest.Close(context.Background())
	imports := runtime.Module("wasi_snapshot_preview1")
	cache.release()
	deadline := time.Now().Add(time.Second)
	for !imports.IsClosed() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !imports.IsClosed() {
		t.Fatal("idle runtime was not closed")
	}
	nextRuntime, nextProgram, err := cache.acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer cache.release()
	if nextRuntime == runtime || nextProgram == program {
		t.Fatal("a closed program was reused after idle eviction")
	}
	nextGuest, err := nextRuntime.InstantiateModule(ctx, nextProgram, wazero.NewModuleConfig().WithName(""))
	if nextGuest != nil {
		defer nextGuest.Close(context.Background())
	}
	if err != nil {
		t.Fatalf("request after idle eviction failed: %v", err)
	}
}
