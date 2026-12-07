package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/args-parser"
	"github.com/electrikmilk/cherri/internal/shortcutcompare"
)

const canonicalV2FixtureDirectory = "tests/apple-builtin-v2-20261206"
const canonicalV2FixtureCount = 7

type compilerFrontendFixture struct {
	Path   string `json:"path"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type compilerFrontendFixtures struct {
	Schema   string                    `json:"schema"`
	Frontend string                    `json:"frontend"`
	Fixtures []compilerFrontendFixture `json:"fixtures"`
}

// The flat tests/ manifest remains the retained legacy differential inventory.
// These original V2-only sources must execute through the canonical V2 file
// entry point, rather than being silently omitted or sent to the legacy parser.
func loadCanonicalV2CompilerFixtures(directory string) ([]compilerFrontendFixture, error) {
	var data, err = os.ReadFile(filepath.Join(directory, "fixtures-manifest.json"))
	if err != nil {
		return nil, err
	}
	if len(data) > 64<<10 {
		return nil, fmt.Errorf("V2 fixture manifest exceeds its bound")
	}
	var manifest compilerFrontendFixtures
	var decoder = json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("V2 fixture manifest has trailing data")
	}
	if manifest.Schema != "cherri-compiler-frontend-fixtures/1" || manifest.Frontend != "v2" ||
		len(manifest.Fixtures) != canonicalV2FixtureCount {
		return nil, fmt.Errorf("V2 fixture frontend or complete original inventory changed")
	}
	var listed = make(map[string]bool, len(manifest.Fixtures))
	for _, fixture := range manifest.Fixtures {
		if fixture.Path == "" || filepath.Base(fixture.Path) != fixture.Path ||
			strings.ContainsAny(fixture.Path, "/\\") || !strings.HasSuffix(fixture.Path, ".cherri") ||
			listed[fixture.Path] || fixture.Bytes < 1 || fixture.Bytes > 64<<10 {
			return nil, fmt.Errorf("invalid or duplicate V2 fixture identity %q", fixture.Path)
		}
		listed[fixture.Path] = true
		var path = filepath.Join(directory, fixture.Path)
		var info, statErr = os.Lstat(path)
		if statErr != nil || !info.Mode().IsRegular() || info.Size() != fixture.Bytes {
			return nil, fmt.Errorf("missing or changed original V2 fixture %q", fixture.Path)
		}
		var source, readErr = os.ReadFile(path)
		var digest = sha256.Sum256(source)
		if readErr != nil || int64(len(source)) != fixture.Bytes || hex.EncodeToString(digest[:]) != fixture.SHA256 {
			return nil, fmt.Errorf("original V2 fixture content changed %q", fixture.Path)
		}
	}
	var entries, readErr = os.ReadDir(directory)
	if readErr != nil {
		return nil, readErr
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".cherri") && !listed[entry.Name()] {
			return nil, fmt.Errorf("unregistered V2 compiler fixture %q", entry.Name())
		}
	}
	return manifest.Fixtures, nil
}

func runCanonicalV2CompilerFixtures(t *testing.T) {
	t.Helper()
	var fixtures, err = loadCanonicalV2CompilerFixtures(canonicalV2FixtureDirectory)
	if err != nil {
		t.Fatal(err)
	}
	var outputDirectory = t.TempDir()
	for _, fixture := range fixtures {
		var sourcePath = filepath.Join(canonicalV2FixtureDirectory, fixture.Path)
		var outputPath = filepath.Join(outputDirectory, strings.TrimSuffix(fixture.Path, ".cherri")+".shortcut")
		currentTest = sourcePath
		fmt.Println(sourcePath)
		if err := CompileFileV2(sourcePath, outputPath, args.Using("skip-sign")); err != nil {
			t.Fatalf("canonical V2 fixture %s: %v", sourcePath, err)
		}
		var output, readErr = os.ReadFile(outputPath)
		if readErr != nil || len(output) == 0 {
			t.Fatalf("canonical V2 fixture %s produced no shortcut: %v", sourcePath, readErr)
		}
		if args.Using("skip-sign") {
			var document, parseErr = shortcutcompare.LoadShortcutDocument(outputPath)
			if parseErr != nil {
				t.Fatalf("canonical V2 fixture %s produced an invalid plist: %v", sourcePath, parseErr)
			}
			var actions, ok = document["WFWorkflowActions"].([]any)
			if !ok || len(actions) == 0 {
				t.Fatalf("canonical V2 fixture %s produced no native actions", sourcePath)
			}
		}
		var outputDigest = sha256.Sum256(output)
		t.Logf("canonical-v2-fixture source=%s inputSHA256=%s outputSHA256=%x outputBytes=%d signed=%t",
			sourcePath, fixture.SHA256, outputDigest, len(output), !args.Using("skip-sign"))
		fmt.Println(ansi("✅  PASSED", green, bold))
		fmt.Print("\n")
	}
}

func TestCherriNoSignV2FixtureManifestControls(t *testing.T) {
	var original, err = os.ReadFile(filepath.Join(canonicalV2FixtureDirectory, "fixtures-manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest compilerFrontendFixtures
	if err := json.Unmarshal(original, &manifest); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCanonicalV2CompilerFixtures(canonicalV2FixtureDirectory); err != nil {
		t.Fatalf("complete original V2 inventory rejected: %v", err)
	}
	for _, fault := range []string{"missing_manifest", "empty_inventory", "missing_identity", "legacy_misclassification", "unknown_frontend", "duplicate_identity", "missing_file", "changed_source", "changed_digest", "wrong_size", "unregistered_file", "traversal", "unknown_field", "trailing_json"} {
		t.Run(fault, func(t *testing.T) {
			var directory = t.TempDir()
			for _, fixture := range manifest.Fixtures {
				var source, readErr = os.ReadFile(filepath.Join(canonicalV2FixtureDirectory, fixture.Path))
				if readErr != nil {
					t.Fatal(readErr)
				}
				if err := os.WriteFile(filepath.Join(directory, fixture.Path), source, 0600); err != nil {
					t.Fatal(err)
				}
			}
			var changed compilerFrontendFixtures
			if err := json.Unmarshal(original, &changed); err != nil {
				t.Fatal(err)
			}
			switch fault {
			case "empty_inventory":
				changed.Fixtures = nil
			case "missing_identity":
				changed.Fixtures = changed.Fixtures[:len(changed.Fixtures)-1]
			case "legacy_misclassification":
				changed.Frontend = "legacy"
			case "unknown_frontend":
				changed.Frontend = "auto"
			case "duplicate_identity":
				changed.Fixtures[1] = changed.Fixtures[0]
			case "missing_file":
				if err := os.Remove(filepath.Join(directory, changed.Fixtures[0].Path)); err != nil {
					t.Fatal(err)
				}
			case "changed_source":
				if err := os.WriteFile(filepath.Join(directory, changed.Fixtures[0].Path), []byte("text(\"substitution\")\n"), 0600); err != nil {
					t.Fatal(err)
				}
			case "changed_digest":
				changed.Fixtures[0].SHA256 = strings.Repeat("0", 64)
			case "wrong_size":
				changed.Fixtures[0].Bytes++
			case "unregistered_file":
				if err := os.WriteFile(filepath.Join(directory, "unregistered.cherri"), []byte("text(\"fixture\")\n"), 0600); err != nil {
					t.Fatal(err)
				}
			case "traversal":
				changed.Fixtures[0].Path = "../fixture.cherri"
			}
			var data, marshalErr = json.Marshal(changed)
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			if fault == "unknown_field" {
				data = append([]byte("{\"skip\":true,"), data[1:]...)
			}
			if fault == "trailing_json" {
				data = append(data, []byte(" {}")...)
			}
			if fault != "missing_manifest" {
				if err := os.WriteFile(filepath.Join(directory, "fixtures-manifest.json"), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := loadCanonicalV2CompilerFixtures(directory); err == nil {
				t.Fatal("missing, substituted or misclassified V2 inventory was accepted")
			}
		})
	}
}

func TestCherriNoSignV2InvalidFixture(t *testing.T) {
	var directory = t.TempDir()
	var source = filepath.Join(directory, "invalid.cherri")
	var output = filepath.Join(directory, "invalid.shortcut")
	if err := os.WriteFile(source, []byte("getInstapaperBookmarks(ShortcutInput, definitelyUnknownLabel: 2)\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := CompileFileV2(source, output, true); err == nil {
		t.Fatal("canonical V2 entry point accepted an invalid named argument")
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatal("failed V2 fixture left a shortcut output", err)
	}
}
