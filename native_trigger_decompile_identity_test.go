package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestNativeTriggerNaturalDuplicateAuthoredIdentities(t *testing.T) {
	var identity = "abcdef01-0000-4000-8000-abcdef012345"
	for _, second := range []string{identity, strings.ToUpper(identity)} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy=%v", second, legacy), func(t *testing.T) {
				var source = fmt.Sprintf("#trigger wifi {\"uuid\":%q}\n#trigger bluetooth {\"uuid\":%q}\n", identity, second)
				if !legacy {
					var err error
					source, err = MigrateSemanticLegacySourceToV2Strict(source)
					if err != nil {
						t.Fatal(err)
					}
				}
				if _, err := compileHybridSource(source, legacy); err == nil || !strings.Contains(strings.ToLower(err.Error()), "duplicate trigger") {
					t.Fatalf("duplicate authored identity was not rejected: %v", err)
				}
			})
		}
	}
}
