package main

import "testing"

func TestCapitalizeKeepsMultibyteFirstCharacter(t *testing.T) {
	for input, want := range map[string]string{
		"":       "",
		"monday": "Monday",
		"élan":   "Élan",
		"שלום":   "שלום",
	} {
		if got := capitalize(input); got != want {
			t.Errorf("capitalize(%q) = %q, want %q", input, got, want)
		}
	}
}
