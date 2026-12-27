package main

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/migrate"
)

func TestV2MigratedReferenceAddition(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"legacy", "const left = \"12\"\nconst right = \"3\"\nconst sum = left + right\noutput(\"{sum}\")\n", "15"},
		{"legacy mutable", "@left = \"12\"\n@right = \"3\"\n@sum = @left + @right\noutput(\"{@sum}\")\n", "15"},
		{"already V2", "let left = \"12\"\nlet right = \"3\"\nlet sum = left + right\nreturn sum\n", "123"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source, diagnostics, err := migrate.MigrateSourceWithDiagnostics(tc.source)
			if err != nil || len(diagnostics) != 0 {
				t.Fatal(err, diagnostics)
			}
			report := debugV2Source(t, source, BuildProfileDebug)
			if !report.OK || len(report.Runs) == 0 || report.Runs[0].Output != tc.want || report.Runs[0].OutputType != "text" {
				t.Fatalf("want text %q after migration:\n%s\ngot %+v", tc.want, source, report.Runs)
			}
		})
	}
}
