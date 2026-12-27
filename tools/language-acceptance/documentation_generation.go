package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const documentationGeneratorPath = "ios/scripts/build_documentation_index.py"

func documentationPython() (string, error) {
	return acceptancePython3("CHERRI_D03_PYTHON")
}

// Replay the generator from the exact app revision, even when the current
// checkout has since changed. The collector's page hashes alone are insufficient.
func canonicalDocumentationIndex(repository, implementation string, manifest []byte, sources map[string]string) ([]byte, error) {
	var generator, sourceErr = documentationGitBlob(repository, implementation, documentationGeneratorPath)
	if sourceErr != nil {
		return nil, fmt.Errorf("canonical documentation generator is unavailable at K: %w", sourceErr)
	}
	if len(sources) != len(appDocumentationPaths) {
		return nil, fmt.Errorf("canonical documentation verification needs exactly five compiler pages")
	}
	var python, pythonErr = documentationPython()
	if pythonErr != nil {
		return nil, pythonErr
	}
	var directory, directoryErr = os.MkdirTemp("", "cherri-d03-canonical-")
	if directoryErr != nil {
		return nil, fmt.Errorf("canonical documentation temporary directory: %w", directoryErr)
	}
	defer os.RemoveAll(directory)
	hashes, err := json.Marshal(sources)
	if err != nil {
		return nil, err
	}
	inputs := map[string][]byte{"build_documentation_index.py": generator, "manifest.json": manifest, "hashes.json": hashes}
	for name, data := range inputs {
		var destination = filepath.Join(directory, name)
		if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
			return nil, fmt.Errorf("canonical documentation input directory: %w", err)
		}
		if err := os.WriteFile(destination, data, 0600); err != nil {
			return nil, fmt.Errorf("canonical documentation input: %w", err)
		}
	}
	const adapter = `import json, runpy, sys
from pathlib import Path
root = Path(sys.argv[1])
canonical = runpy.run_path(str(root / "build_documentation_index.py"))
sources, manifest = canonical["compiler_sources"](Path(sys.argv[2]), sys.argv[3], check_local=False)
if json.loads((root / "manifest.json").read_bytes()) != manifest:
    raise ValueError("app metadata differs from the compiler")
index = canonical["build_index_from_sources"](sources, manifest)
if {row["path"]: row["sha256"] for row in index["sourceFiles"]} != json.loads((root / "hashes.json").read_bytes()):
    raise ValueError("compiler page hashes differ")
(root / "canonical-index.json").write_bytes(
    (json.dumps(index, ensure_ascii=False, indent=2) + "\n").encode("utf-8"))
`
	var ctx, cancel = context.WithTimeout(context.Background(), 210*time.Second)
	defer cancel()
	root, err := filepath.Abs(repository)
	if err != nil {
		return nil, err
	}
	var command = exec.CommandContext(ctx, python, "-I", "-B", "-c", adapter, directory, root, implementation)
	command.Dir = directory
	command.WaitDelay = 2 * time.Second
	var output, runErr = command.CombinedOutput()
	if runErr != nil {
		if len(output) > 1000 {
			output = output[len(output)-1000:]
		}
		return nil, fmt.Errorf("canonical documentation regeneration failed: %v: %s", runErr, strings.TrimSpace(string(output)))
	}
	var generatedPath = filepath.Join(directory, "canonical-index.json")
	var info, statErr = os.Stat(generatedPath)
	if statErr != nil || !info.Mode().IsRegular() || info.Size() > 2_000_000 {
		return nil, fmt.Errorf("canonical documentation regeneration produced no bounded bundle")
	}
	var generated, readErr = os.ReadFile(generatedPath)
	if readErr != nil {
		return nil, fmt.Errorf("canonical documentation regeneration output: %w", readErr)
	}
	return generated, nil
}
