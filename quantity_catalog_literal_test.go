package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/migrate"
)

func checkLiteralQuantityCatalogParameter(t *testing.T, entry catalogActionInfo, parameter catalogParameter, source, migrated, unit string) {
	t.Helper()
	var dynamicConstructor = fmt.Sprintf("qty(quantityMagnitude, %q)", unit)
	if strings.Count(source, dynamicConstructor) != 1 {
		t.Fatal("quantity fixture must contain exactly one dynamic constructor")
	}
	var literalSource = strings.Replace(source, dynamicConstructor, fmt.Sprintf("qty(5, %q)", unit), 1)
	var literalMigrated, diagnostics, err = migrate.MigrateSourceWithDiagnostics(literalSource)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("literal quantity fixture migration: %v %v", err, diagnostics)
	}
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("literal_required/legacy=%t", legacy), func(t *testing.T) {
			var dynamicFixture, literalFixture = migrated, literalMigrated
			var mode = string(MobileCompileModeV2)
			if legacy {
				dynamicFixture, literalFixture = source, literalSource
				mode = string(MobileCompileModeLegacy)
			}
			var rejected = compileForMobileMode(dynamicFixture, "Quantity literal boundary", mode, false)
			if rejected.OK || rejected.Error == "" || rejected.PlistBase64 != "" || rejected.SignedBase64 != "" ||
				!strings.Contains(strings.ToLower(rejected.Error), "literal") {
				t.Fatalf("literal-only %s.%s accepted a dynamic magnitude or returned output: %#v", entry.Name, parameter.Name, rejected)
			}
			var actions = compileDebugFixture(t, literalFixture, legacy)
			var magnitude, _ = quantityMagnitude(t, actions, entry.ShortcutIdentifier, parameter.Key, unit)
			if magnitude != "5" {
				t.Fatalf("literal quantity changed its original scalar wire value: %#v", magnitude)
			}
		})
	}
}
