package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNamedProductionOutputCaptureDisabled(t *testing.T) {
	directory, err := captureNamedProductionOutput("", nil, nil, []byte("uncaptured original"), errors.New("original failure"), time.Time{}, -1)
	if err != nil || directory != "" {
		t.Fatalf("disabled sink changed existing execution: directory=%q error=%v", directory, err)
	}
}

func TestNamedProductionOutputCaptureKeepsEveryInvocation(t *testing.T) {
	root := namedProductionTestDirectory(t)
	command := exec.Command("go", "test", "-json", "-count=1", "-run", "^OriginalSelection$")
	command.Dir = "original-working-directory"
	required := []string{"OriginalSelection"}
	started := time.Date(2026, 12, 7, 1, 2, 3, 4, time.UTC)
	outputs := [][]byte{
		append([]byte("original-prefix\x00\xff\n"), bytes.Repeat([]byte("original middle\n"), 1500)...),
		[]byte("second original stderr+stdout\x00\xfe\n"),
	}
	var directories []string
	for index, original := range outputs {
		var originalErr error
		if index == 1 {
			originalErr = errors.New("original controlled child failure")
		}
		directory, err := captureNamedProductionOutput(root, command, required, original, originalErr, started, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		directories = append(directories, directory)
		raw, err := os.ReadFile(filepath.Join(directory, "named-production-combined.original.log"))
		if err != nil || !bytes.Equal(raw, original) {
			t.Fatalf("invocation %d original bytes changed: %v", index, err)
		}
		metadata, err := os.ReadFile(filepath.Join(directory, "named-production-process.json"))
		if err != nil {
			t.Fatal(err)
		}
		var receipt namedProductionOutputReceipt
		if err := json.Unmarshal(metadata, &receipt); err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(original)
		if receipt.Schema != "cherri-named-production-output/1" ||
			!reflect.DeepEqual(receipt.Command, command.Args) ||
			!reflect.DeepEqual(receipt.RequiredTests, required) ||
			receipt.WorkingDirectory != command.Dir ||
			receipt.OutputBytes != len(original) || receipt.OutputSHA256 != hex.EncodeToString(digest[:]) ||
			receipt.OutputOrigin != "exec.Cmd.CombinedOutput" ||
			receipt.StartedUTC != started.Format(time.RFC3339Nano) || receipt.ElapsedNanos != int64(time.Second) ||
			receipt.AcceptanceClaim || receipt.ProcessStarted || receipt.ExitCode != nil {
			t.Fatalf("original invocation metadata changed or claimed unobserved execution: %+v", receipt)
		}
		if (originalErr == nil && receipt.ProcessError != "") || (originalErr != nil && receipt.ProcessError != originalErr.Error()) {
			t.Fatalf("original error changed: %q", receipt.ProcessError)
		}
	}
	if directories[0] == directories[1] {
		t.Fatal("repeated named selections reused an evidence directory")
	}
	first, err := os.ReadFile(filepath.Join(directories[0], "named-production-combined.original.log"))
	if err != nil || !bytes.Equal(first, outputs[0]) {
		t.Fatalf("later invocation overwrote the first original: %v", err)
	}
}

func TestNamedProductionOutputCaptureRejectsInvalidParents(t *testing.T) {
	parent := namedProductionTestDirectory(t)
	file := filepath.Join(parent, "ordinary-file")
	if err := os.WriteFile(file, []byte("protected original"), 0600); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(parent, "physical")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(parent, "alias")
	if err := os.Symlink(target, alias); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"relative-output-directory", filepath.Join(parent, "absent"), file, alias} {
		directory, err := captureNamedProductionOutput(path, exec.Command("go", "version"), nil, []byte("original"), nil, time.Now(), time.Second)
		if err == nil || directory != "" {
			t.Fatalf("invalid parent accepted: %s, directory=%q error=%v", path, directory, err)
		}
	}
	raw, err := os.ReadFile(file)
	if err != nil || string(raw) != "protected original" {
		t.Fatalf("rejected parent was modified: %v", err)
	}
	entries, err := os.ReadDir(target)
	if err != nil || len(entries) != 0 {
		t.Fatalf("symbolic-link target was written: entries=%v error=%v", entries, err)
	}
	if _, err := os.Lstat(filepath.Join(parent, "absent")); !os.IsNotExist(err) {
		t.Fatalf("missing parent was created: %v", err)
	}
}

func TestNamedProductionOriginalRefusesOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "original.log")
	first := []byte("first original\x00\xff")
	if err := writeNamedProductionOriginal(path, first); err != nil {
		t.Fatal(err)
	}
	if err := writeNamedProductionOriginal(path, []byte("replacement")); !errors.Is(err, os.ErrExist) {
		t.Fatalf("existing original was not rejected: %v", err)
	}
	retained, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(retained, first) {
		t.Fatalf("existing original changed: %v", err)
	}
}

func namedProductionTestDirectory(t *testing.T) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNamedProductionOutputCustodyFailureCannotPass(t *testing.T) {
	root := namedProductionTestDirectory(t)
	required := []string{"TestNamedProductionOutputCaptureDisabled"}
	t.Run("actual_child_with_custody", func(t *testing.T) {
		t.Setenv(namedProductionEvidenceDirectory, root)
		passed, detail := executeNamedProductionTestsInPackage("./tools/language-acceptance", required)
		if !passed {
			t.Fatalf("real selected child failed with valid custody: %s", detail)
		}
		directories, err := os.ReadDir(root)
		if err != nil || len(directories) != 1 {
			t.Fatalf("expected one actual child capture: entries=%v error=%v", directories, err)
		}
		directory := filepath.Join(root, directories[0].Name())
		metadata, err := os.ReadFile(filepath.Join(directory, "named-production-process.json"))
		if err != nil {
			t.Fatal(err)
		}
		var receipt namedProductionOutputReceipt
		if err := json.Unmarshal(metadata, &receipt); err != nil {
			t.Fatal(err)
		}
		if !receipt.ProcessStarted || receipt.ExitCode == nil || *receipt.ExitCode != 0 || receipt.ProcessError != "" || receipt.AcceptanceClaim {
			t.Fatalf("actual child identity differs: %+v", receipt)
		}
		raw, err := os.ReadFile(filepath.Join(directory, receipt.OutputFile))
		if err != nil || !bytes.Contains(raw, []byte(`"Test":"TestNamedProductionOutputCaptureDisabled"`)) {
			t.Fatalf("actual selected child original was not retained: %v", err)
		}
	})
	t.Run("same_actual_child_missing_custody", func(t *testing.T) {
		t.Setenv(namedProductionEvidenceDirectory, filepath.Join(root, "not-reserved"))
		passed, detail := executeNamedProductionTestsInPackage("./tools/language-acceptance", required)
		if passed || !strings.Contains(detail, "Original production output custody failed:") {
			t.Fatalf("successful child bypassed custody failure: passed=%t detail=%s", passed, detail)
		}
	})
}
