// Package edition selects a source contract without inspecting source text.
package edition

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type ID string

const (
	One      ID = "one"
	V2       ID = "v2"
	Legacy   ID = "legacy"
	Original ID = "original-3"
	Manifest    = "cherri.editions.json"
)

// Key is comparable. Hosts must also key semantic results by dependency snapshots.
type Key struct {
	Edition                                 ID
	URI, Content, Platform, Target, Catalog string
	Version                                 int
}

func (e ID) With(other ID) (ID, error) {
	switch other {
	case One, V2, Legacy, Original:
	default:
		return "", fmt.Errorf("unknown edition %q (choose one, v2, legacy or original-3)", other)
	}
	if e != "" && e != other {
		return "", fmt.Errorf("conflicting editions %q and %q", e, other)
	}
	return other, nil
}

// Resolve returns the empty ID for an unmarked invocation. The nearest manifest
// owns the subtree. A wildcard and a file entry are assertions, never overrides.
func Resolve(path string, flags ...ID) (ID, error) {
	var selected ID
	var err error
	for _, flag := range flags {
		selected, err = selected.With(flag)
		if err != nil {
			return "", err
		}
	}
	if path == "" {
		return selected, nil
	}
	file, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if real, e := filepath.EvalSymlinks(file); e == nil {
		file = real
	}
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		var name = filepath.Join(dir, Manifest)
		info, err := os.Lstat(name)
		if err == nil {
			if !info.Mode().IsRegular() {
				return "", fmt.Errorf("%s must be a regular file", name)
			}
			f, err := os.Open(name)
			if err != nil {
				return "", err
			}
			defer f.Close()
			rel, err := filepath.Rel(dir, file)
			if err != nil {
				return "", err
			}
			result, err := read(f, filepath.ToSlash(rel), selected)
			if err != nil {
				return "", fmt.Errorf("%s for %s: %w", name, rel, err)
			}
			return result, nil
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	return selected, nil
}

func read(r io.Reader, path string, selected ID) (ID, error) {
	var d = json.NewDecoder(r)
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return "", fmt.Errorf("expected an object mapping relative paths or * to editions")
	}
	var seen = map[string]bool{}
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return "", err
		}
		var name, ok = key.(string)
		if !ok || name != "*" && (!fs.ValidPath(name) || !strings.HasSuffix(name, ".cherri") || strings.Contains(name, "\\")) {
			return "", fmt.Errorf("invalid file entry %q", name)
		}
		if seen[name] {
			return "", fmt.Errorf("duplicate edition for %q", name)
		}
		seen[name] = true
		var id ID
		if err := d.Decode(&id); err != nil {
			return "", err
		}
		if _, err := ID("").With(id); err != nil {
			return "", err
		}
		if name == "*" || name == path {
			selected, err = selected.With(id)
			if err != nil {
				return "", err
			}
		}
	}
	if _, err := d.Token(); err != nil {
		return "", err
	}
	if _, err := d.Token(); err != io.EOF {
		return "", fmt.Errorf("unexpected data after project entries")
	}
	return selected, nil
}
