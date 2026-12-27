package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// installedNameNote explains a file name that differs from the declared name.
// The workflow format has no name field, so Shortcuts names an imported
// shortcut after its file and calls by the declared name then fail.
func installedNameNote(declared string, path string) string {
	declared = strings.TrimSpace(declared)
	if declared == "" || path == "" {
		return ""
	}
	name := strings.TrimSuffix(filepath.Base(path), ".shortcut")
	if name == declared {
		return ""
	}
	note := fmt.Sprintf("Note: Shortcuts names an imported shortcut after its file. This file installs as %q, but the source declares %q.", name, declared)
	if strings.ContainsAny(declared, "/\\") {
		return note + " Rename the shortcut after importing it."
	}
	return note + fmt.Sprintf(" Name the file %q before sharing it.", declared+".shortcut")
}

// reportInstalledName writes to stderr so machine-readable stdout stays intact.
func reportInstalledName(declared string, path string) {
	if note := installedNameNote(declared, path); note != "" {
		fmt.Fprintln(os.Stderr, note)
	}
}

// declaredShortcutName reads only the header. Compilation reports syntax errors.
func declaredShortcutName(path string, content string) string {
	program := syntax.NewParser(source.NewFile(source.DocumentID(path), path, 1, content)).ParseProgram()
	for _, declaration := range program.Declarations {
		if header, ok := declaration.(*syntax.ShortcutDecl); ok && header != nil {
			return header.Name
		}
	}
	return ""
}
