package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/args-parser"
)

// BenchmarkP15MobileCompiler measures the real embedded entry point, including
// its mutexes, state reset, preview map and symbol response. It never invokes
// signing. A caller may supply an existing private fixture without adding that
// fixture to the repository; the ordinary default remains a public V2 example.
// CLI process-start timing is a separate measurement and cannot be inferred here.
func BenchmarkP15MobileCompiler(b *testing.B) {
	src := "let greeting = \"שלום Cherri\"\nrepeat 2 as step {\n    if step == 1 {\n        show(greeting)\n    } else {\n        show(f\"Hello again — {step}\")\n    }\n}\n"
	mode := string(MobileCompileModeV2)
	if path := os.Getenv("CHERRI_PERF_INPUT"); path != "" {
		body, err := os.ReadFile(path)
		if err != nil {
			b.Fatal(err)
		}
		src = string(body)
		mode = strings.ToLower(os.Getenv("CHERRI_PERF_MODE"))
		if mode != string(MobileCompileModeLegacy) && mode != string(MobileCompileModeV2) {
			b.Fatal("CHERRI_PERF_MODE must select legacy or v2 for an external fixture")
		}
	}

	// Warm the genuine service once before measuring repeated requests. Do not
	// replace the production reset/locking lifecycle with a benchmark shortcut.
	invocations := 0
	compile := func() mobileCompileResponse {
		invocations++
		return compileForMobileMode(src, "Cherri performance", mode, false)
	}
	defer func() { b.Logf("actual embedded compiler invocations=%d, mode=%s", invocations, mode) }()
	warm := compile()
	if !warm.OK || warm.Mode != mode || warm.PlistBase64 == "" {
		b.Fatalf("warm embedded compile failed: %+v", warm)
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	var last mobileCompileResponse
	for i := 0; i < b.N; i++ {
		last = compile()
		if !last.OK || last.Mode != mode || last.PlistBase64 == "" {
			b.Fatalf("embedded compile %d failed: %+v", i, last)
		}
	}
	b.StopTimer()
	if path := os.Getenv("CHERRI_PERF_OUTPUT"); path != "" && b.N > 1 {
		body, err := base64.StdEncoding.DecodeString(last.PlistBase64)
		if err != nil {
			b.Fatal(err)
		}
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			b.Fatal(err)
		}
		if _, err = file.Write(body); err != nil {
			file.Close()
			b.Fatal(err)
		}
		if err = file.Close(); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkP15LegacyFileCompiler profiles the original file pipeline with a
// fresh compiler-definition baseline for each request. It includes the explicit
// reset and real local file output, but excludes OS process creation; report it
// separately from both the CLI cohort and the embedded/mobile entry point.
func BenchmarkP15LegacyFileCompiler(b *testing.B) {
	body := []byte("output(\"hello\")\n")
	if path := os.Getenv("CHERRI_PERF_INPUT"); path != "" {
		var err error
		body, err = os.ReadFile(path)
		if err != nil {
			b.Fatal(err)
		}
	}
	dir := b.TempDir()
	input := filepath.Join(dir, "audit.cherri")
	output := filepath.Join(dir, "result.shortcut")
	if err := os.WriteFile(input, body, 0600); err != nil {
		b.Fatal(err)
	}
	previousArgs := args.Args
	args.Args = map[string]string{"skip-sign": "", "no-ansi": "", "output": output}
	b.Cleanup(func() {
		resetCompilerStateFully()
		args.Args = previousArgs
	})
	invocations := 0
	defer func() { b.Logf("actual legacy file compiler invocations=%d", invocations) }()
	compile := func() {
		resetCompilerStateFully()
		invocations++
		compileLegacyCLIFile(input)
	}
	compile()
	if _, err := os.Stat(output); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		compile()
	}
	b.StopTimer()
	if path := os.Getenv("CHERRI_PERF_OUTPUT"); path != "" && b.N > 1 {
		data, err := os.ReadFile(output)
		if err != nil {
			b.Fatal(err)
		}
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			b.Fatal(err)
		}
		if _, err = file.Write(data); err != nil {
			file.Close()
			b.Fatal(err)
		}
		if err = file.Close(); err != nil {
			b.Fatal(err)
		}
	}
}
