//go:build cherri30

package main

import "testing"

// Inline conditionals are Cherri 3 syntax. 2.4 rejects this source.
func TestOfficial30LanguageIsEmbedded(t *testing.T) {
	const source = "@count = 3\n@size = @count > 2 ? \"big\" : \"small\"\nshow(@size)\n"
	if data, err := runCompiler24(source); err != nil || len(data) == 0 {
		t.Fatalf("Cherri 3 source was not compiled: %v", err)
	}
}
