package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/testfixture"
)

const (
	evernoteNativeDir = "docs/apple-runtime/evidence/builtins-evernote-20261205/native-state-02/"
	trelloNativeDir   = "docs/apple-runtime/evidence/builtins-trello-20261205/native-state-01/"
)

type retainedNativeReceipt struct {
	RuntimeExecuted bool   `json:"runtime_executed"`
	BinarySHA256    string `json:"binary_sha256"`
	Commands        []struct {
		Name string
		Exit *int
	}
	Files map[string]struct {
		SHA256 string
		Bytes  int64
	}
}

func readRetainedNativeStates(dir string, live fs.FS) (*retainedNativeReceipt, []byte, error) {
	var raw, err = fs.ReadFile(live, "receipt.json")
	if err != nil {
		return nil, nil, err
	}
	var original, archiveErr = testfixture.Archived(dir + "receipt.json")
	if archiveErr != nil {
		return nil, nil, archiveErr
	}
	if !bytes.Equal(raw, original) {
		return nil, nil, fmt.Errorf("%sreceipt.json differs from the archived receipt", dir)
	}
	var receipt retainedNativeReceipt
	if err = json.Unmarshal(raw, &receipt); err != nil {
		return nil, nil, err
	}
	for _, c := range receipt.Commands {
		if c.Exit == nil || *c.Exit != 0 {
			return nil, nil, fmt.Errorf("native producer command failed: %s", c.Name)
		}
	}
	var output []byte
	for name, pin := range receipt.Files {
		// Only these streams were removed in 34982cc0. A missing checkout file must fail.
		var data []byte
		switch name {
		case "native-state.stdout", "native-state.stderr", "compile.stdout", "compile.stderr",
			"compile-dynamic.stdout", "compile-dynamic.stderr", "compile-numbers.stdout",
			"compile-numbers.stderr", "compile-workflow.stdout", "compile-workflow.stderr":
			data, err = testfixture.Archived(dir + name)
		default:
			data, err = fs.ReadFile(live, name)
		}
		if err != nil {
			return nil, nil, err
		}
		if int64(len(data)) != pin.Bytes || fmt.Sprintf("%x", sha256.Sum256(data)) != pin.SHA256 {
			return nil, nil, fmt.Errorf("native evidence changed: %s%s", dir, name)
		}
		if name == "native-output.json" {
			output = data
		}
	}
	return &receipt, output, nil
}

func TestRetainedNativeStatesRejectCheckoutDrift(t *testing.T) {
	for _, dir := range []string{evernoteNativeDir, trelloNativeDir} {
		t.Run(filepath.Base(filepath.Dir(filepath.Clean(dir))), func(t *testing.T) {
			var copyDir = t.TempDir()
			if err := os.CopyFS(copyDir, os.DirFS(dir)); err != nil {
				t.Fatal(err)
			}
			var live = os.DirFS(copyDir)
			for _, name := range []string{"receipt.json", "native-output.json", "cases.json"} {
				var path = filepath.Join(copyDir, name)
				var original, err = os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if name == "cases.json" {
					err = os.Remove(path)
				} else {
					var changed = bytes.Replace(original, []byte("\n"), []byte(" "), 1)
					err = os.WriteFile(path, changed, 0600)
				}
				if err != nil {
					t.Fatal(err)
				}
				_, _, err = readRetainedNativeStates(dir, live)
				if err == nil || !strings.Contains(err.Error(), name) || (name == "cases.json" && !errors.Is(err, fs.ErrNotExist)) {
					t.Fatalf("expected rejection of %s, got %v", name, err)
				}
				if err := os.WriteFile(path, original, 0600); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
