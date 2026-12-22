//go:build !ios && !cherri24 && !cherri30

package main

import (
	"errors"
	"strings"
)

func runOfficialCompiler(mode, _ string) ([]byte, error) {
	return nil, errors.New("This build does not embed Cherri " + strings.TrimPrefix(mode, "upstream-") + ". Use the paired CLI.")
}
