package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func p15CheckForeignCompiler(t *testing.T, f *p15ExtractedInstall, migration, arch string) {
	t.Helper()
	// Only the native inspector runs. The parser shim alone cannot detect
	// an inspector reporting its own architecture for every input.
	path := p15ExtractedBuildWithEnv(t, f.root, f.sourceSHA, ".", map[string]string{
		"GOOS": "linux", "GOARCH": arch, "CGO_ENABLED": "0",
	})
	out, err := exec.CommandContext(t.Context(), migration, "--inspect-build-json", path).CombinedOutput()
	if err != nil {
		t.Fatalf("inspect foreign compiler: %v\n%s", err, out)
	}
	var identity map[string]string
	if err := json.Unmarshal(out, &identity); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"tool": "cherri", "modulePath": "github.com/electrikmilk/cherri",
		"sourceCommit": f.sourceSHA, "buildState": "clean",
		"goos": "linux", "goarch": arch, "sha256": p15ExtractedHash(t, path),
	} {
		if identity[key] != want {
			t.Errorf("foreign compiler %s = %q, want %q", key, identity[key], want)
		}
	}
}

func TestP15RP45IdentityValidationOrder(t *testing.T) {
	p15FullSuiteSubprocessParallel(t)
	f := p15ExtractedFixture(t, "RP45", false)
	migration := p15InstallActualTool(t, f.root, f.sourceSHA, "./cmd/cherri-migrate", "")
	other := "arm64"
	if runtime.GOARCH == "arm64" {
		other = "amd64"
	}
	p15CheckForeignCompiler(t, f, migration, other)
	p15InstallWrite(t, f.migration, p15InstallRead(t, migration))
	p15InstallWrite(t, f.migration+".commit", []byte(f.sourceSHA+"\n"))
	p15InstallWrite(t, f.migration+".sha256", []byte(p15ExtractedHash(t, f.migration)+"\n"))
	f.env["CHERRI_BIN"] = filepath.ToSlash(f.compiler)
	doctor := filepath.Join(f.skill, "scripts", "doctor.sh")
	if output, err := p15InstallRun(t, doctor, f.env); err != nil {
		t.Fatalf("healthy real identity pair: %v\n%s", err, output)
	}
	for _, name := range []string{"missing_checksum_before_execution", "migration_wrapper_cannot_borrow_identity", "different_platform_metadata"} {
		t.Run(name, func(t *testing.T) {
			original := map[string][]byte{}
			for _, path := range []string{f.compiler, f.compiler + ".commit", f.compiler + ".sha256", f.migration, f.migration + ".commit", f.migration + ".sha256"} {
				original[path] = p15InstallRead(t, path)
			}
			t.Cleanup(func() {
				for path, data := range original {
					if current, err := os.ReadFile(path); err == nil && bytes.Equal(current, data) {
						continue
					}
					if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
						t.Fatal(err)
					}
					p15InstallWrite(t, path, data)
				}
			})
			marker := filepath.Join(t.TempDir(), "must-not-execute")
			diagnostic := ""
			env := p15InstallEnvCopy(f.env)
			trace := filepath.Join(t.TempDir(), "identity-fields")
			switch name {
			case "missing_checksum_before_execution":
				actual := filepath.Join(t.TempDir(), "actual-compiler")
				if isWindowsRuntime() {
					actual += ".exe"
				}
				p15InstallWrite(t, actual, original[f.compiler])
				if err := os.Remove(f.compiler); err != nil {
					t.Fatal(err)
				}
				p15InstallWrite(t, f.compiler, []byte("#!/bin/sh\nprintf observed > "+p15ExtractedShellQuote(filepath.ToSlash(marker))+"\nexec "+p15ExtractedShellQuote(filepath.ToSlash(actual))+" \"$@\"\n"))
				if err := os.Remove(f.compiler + ".sha256"); err != nil {
					t.Fatal(err)
				}
				diagnostic = "RECEIPT_MISSING"
			case "migration_wrapper_cannot_borrow_identity":
				// The actual current migrator reports its own identity; a shell
				// script forwarding its commands is a different file and role.
				if err := os.Remove(f.migration); err != nil {
					t.Fatal(err)
				}
				p15InstallWrite(t, f.migration, []byte("#!/bin/sh\nexec "+p15ExtractedShellQuote(filepath.ToSlash(migration))+" \"$@\"\n"))
				p15InstallWrite(t, f.migration+".sha256", []byte(p15ExtractedHash(t, f.migration)+"\n"))
				diagnostic = "tool role"
			case "different_platform_metadata":
				// Alter only the inspected compiler JSON before the real parser reads it.
				// Editing an executable invalidates its signature on Apple silicon.
				shim := t.TempDir()
				body := fmt.Sprintf(`#!/bin/sh
real=%s
case "$6" in
  */json-object.awk) ;;
  *) exec "$real" "$@" ;;
esac
raw=$(cat) || exit 1
case "$raw" in
  *'"tool":"cherri"'*'"sha256":"%s"'*)
    printf '%%s\n' "$2" >> %s || exit 1
    raw=$(printf '%%s\n' "$raw" | sed 's/"goarch":"%s"/"goarch":"%s"/') || exit 1
    ;;
esac
printf '%%s\n' "$raw" | "$real" "$@"
`, p15ExtractedShellQuote(p15InstallRealCommand(t, "awk")), p15ExtractedHash(t, f.compiler),
					p15ExtractedShellQuote(filepath.ToSlash(trace)), runtime.GOARCH, other)
				p15InstallWrite(t, filepath.Join(shim, "awk"), []byte(body))
				env["P15_INSTALL_SHIM_DIR"], env["P15_INSTALL_SHIM_COMMAND"] = shim, "awk"
				f.receipt["platform_metadata_goarch"] = other
				diagnostic = "[CHERRI_TOOL_PLATFORM_MISMATCH] Compiler and migration tool goarch identities differ"
			}
			if name == "different_platform_metadata" {
				for path, data := range original {
					if !bytes.Equal(p15InstallRead(t, path), data) {
						t.Fatalf("platform control changed installed tool or receipt before launch: %s", path)
					}
				}
			}
			output, err := p15InstallRun(t, doctor, env)
			if name == "different_platform_metadata" {
				fields := strings.Fields(string(p15InstallRead(t, trace)))
				want := "wanted= wanted=tool wanted=modulePath wanted=sourceCommit wanted=buildState wanted=sha256 wanted=goos wanted=goarch"
				if strings.Join(fields, " ") != want {
					t.Errorf("compiler identity validation order changed: %v", fields)
				}
			}
			p15ExtractedRecordControl(f, name, []byte(output), err)
			if err == nil || !strings.Contains(output, diagnostic) {
				t.Errorf("identity gate accepted/misdiagnosed %s: %v expected=%s\n%s", name, err, diagnostic, output)
			}
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Errorf("unverified compiler executed before mandatory byte receipt validation: %v", err)
			}
		})
	}
	if output, err := p15InstallRun(t, doctor, f.env); err != nil {
		t.Fatalf("healthy real identity pair did not recover: %v\n%s", err, output)
	}
}
