package main

import (
	"strings"
	"testing"
)

func TestFunctionHeaderOrderIsStable(t *testing.T) {
	var before = functions
	defer func() { functions = before }()
	functions = map[string]*function{}
	for _, name := range []string{"delta", "alpha", "echo", "bravo", "charlie"} {
		functions[name] = &function{body: "output(\"x\")", used: true}
	}

	for range 20 {
		var header strings.Builder
		generateFunctions(&header)
		var last = -1
		for _, name := range []string{"alpha", "bravo", "charlie", "delta", "echo"} {
			var position = strings.Index(header.String(), "\""+name+"\"")
			if position <= last {
				t.Fatalf("functions are not in name order:\n%s", header.String())
			}
			last = position
		}
	}
}
