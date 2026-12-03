package main

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// mobileSourceSymbols describes the exact successful compilation that returned
// it. Hosts can check provider declaration collisions without reparsing Legacy
// source as V2 or consulting a later, unrelated global compiler snapshot.
// This metadata is never part of an Apple workflow plist.
type mobileSourceSymbols struct {
	Schema        string   `json:"schema"`
	SourceSHA256  string   `json:"sourceSha256"`
	Mode          string   `json:"mode"`
	CallableNames []string `json:"callableNames"`
}

func newMobileSourceSymbols(src string, mode MobileCompileMode, names []string) *mobileSourceSymbols {
	digest := sha256.Sum256([]byte(src))
	return &mobileSourceSymbols{
		Schema:        "cherri.document-callables/v1",
		SourceSHA256:  hex.EncodeToString(digest[:]),
		Mode:          string(mode),
		CallableNames: sortedMobileCallableNames(names),
	}
}

func sortedMobileCallableNames(names []string) []string {
	unique := make(map[string]struct{}, len(names))
	for _, name := range names {
		if name != "" {
			unique[name] = struct{}{}
		}
	}
	result := make([]string, 0, len(unique))
	for name := range unique {
		result = append(result, name)
	}
	sort.Strings(result)
	return result
}

// v2MobileCallableNames uses the already analyzed entry registry and syntax
// tree from this compilation, including unused authored callable declarations.
// It neither opens another document nor reruns module resolution.
func v2MobileCallableNames(program *syntax.Program, registry *schema.Registry) []string {
	var names []string
	for _, action := range registry.AllActions() {
		names = append(names, action.CallableName)
	}
	for _, macro := range registry.CompilerMacros() {
		names = append(names, macro.CallableName)
	}
	for _, declaration := range program.Declarations {
		if function, ok := declaration.(*syntax.FunctionDecl); ok {
			names = append(names, function.Name)
		}
	}
	return sortedMobileCallableNames(names)
}

// legacyMobileCallableNames is called immediately after the real Legacy parse,
// while the same mobile/compiler session mutexes are held. Copy the names now;
// never expose these mutable maps or consult them from a later bridge request.
func legacyMobileCallableNames() []string {
	var names []string
	for name, definition := range actions {
		if definition != nil {
			names = append(names, name)
		}
	}
	for name, definition := range functions {
		if definition != nil {
			names = append(names, name)
		}
	}
	return sortedMobileCallableNames(names)
}
