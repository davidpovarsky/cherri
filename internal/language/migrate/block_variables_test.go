package migrate

import (
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/schema"
)

// Every source here compiles in Legacy, where a variable belongs to the whole
// shortcut and math converts its operands.
func TestMigrationFollowsV2Rules(t *testing.T) {
	for name, test := range map[string]struct {
		source string
		want   []string
	}{
		"assigned in one block": {
			"@x = 5\nif @x > 3 {\n    @inner = \"a\"\n}\nshow(\"{@inner}\")\n",
			[]string{`rawAction("is.workflow.actions.setvariable", {"WFVariableName": "inner"})`, "    inner = \"a\""},
		},
		"assigned in two blocks": {
			"@x = 5\nif @x > 3 {\n    @inner = \"a\"\n}\nif @x < 9 {\n    @inner = \"b\"\n}\nshow(\"{@inner}\")\n",
			[]string{`rawAction("is.workflow.actions.setvariable", {"WFVariableName": "inner"})`, "    inner = \"a\"", "    inner = \"b\""},
		},
		"assigned again after the block that read it": {
			"@x = 5\nif @x > 3 {\n    @inner = \"a\"\n}\nshow(\"{@inner}\")\n@inner = \"c\"\nshow(\"{@inner}\")\n",
			[]string{`rawAction("is.workflow.actions.setvariable", {"WFVariableName": "inner"})`, "\ninner = \"c\""},
		},
		"nested blocks": {
			"@x = 5\nif @x > 3 {\n    if @x > 4 {\n        @inner = \"a\"\n    }\n    show(\"{@inner}\")\n}\n",
			[]string{`rawAction("is.workflow.actions.setvariable", {"WFVariableName": "inner"})`, "        inner = \"a\""},
		},
		"read in a loop before it is assigned": {
			"@x = 5\nrepeat i for 3 {\n    if @x > 3 {\n        show(\"{@last}\")\n    }\n    @last = \"{@x}\"\n}\n",
			[]string{`rawAction("is.workflow.actions.setvariable", {"WFVariableName": "last"})`, "    last = f\"{x}\""},
		},
		"math on a block variable": {
			"@x = 5\nif @x > 3 {\n    @inner = 4\n}\n@sum = @inner + 1\nshow(\"{@sum}\")\n",
			[]string{`rawAction("is.workflow.actions.setvariable", {"WFVariableName": "inner"})`, "sum = inner.number + 1"},
		},
		"the result of an action": {
			"@x = 5\nif @x > 3 {\n    @inner = if @x > 4 {\n        text(\"a\")\n    } else {\n        text(\"b\")\n    }\n}\nshow(\"{@inner}\")\n",
			[]string{`rawAction("is.workflow.actions.setvariable", {"WFVariableName": "inner"})`, "    inner = if"},
		},
		"declared before by a raw action": {
			"@x = 5\nnothing()\nrawAction(\"is.workflow.actions.setvariable\", {\"WFVariableName\": \"inner\"})\nif @x > 3 {\n    @inner = \"a\"\n}\nshow(\"{@inner}\")\n",
			[]string{`rawAction("is.workflow.actions.setvariable", {"WFVariableName": "inner"})`, "    inner = \"a\""},
		},
		"in a function": {
			"function pick(number n) {\n    if @n > 3 {\n        @inner = \"a\"\n    }\n    output(\"{@inner}\")\n}\nshow(pick(5))\n",
			[]string{"var inner: AnyContent? = none", "        inner = \"a\""},
		},
		"math on a dictionary value": {
			"@x = 5\n@d = {\"total\": \"{@x}\"}\n@sum = @d['total'] + 1\nshow(\"{@sum}\")\n",
			[]string{"d[\"total\"].number + 1"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			migrated, diagnostics, err := MigrateSourceWithDiagnostics(test.source)
			if err != nil {
				t.Fatal(err, diagnostics)
			}
			for _, want := range test.want {
				if strings.Count(migrated, want) != 1 {
					t.Errorf("expected %q once in\n%s", want, migrated)
				}
			}
			program := parseMigrated(migrated)
			if program == nil {
				t.Fatalf("does not parse\n%s", migrated)
			}
			analyzer := analysis.NewAnalyzer(schema.DefaultRegistry())
			analyzer.Analyze(program)
			for _, diagnostic := range analyzer.Diagnostics() {
				if diagnostic.Severity == analysis.SeverityError {
					t.Errorf("%s: %s\n%s", diagnostic.Code, diagnostic.Message, migrated)
				}
			}
		})
	}

	t.Run("what V2 accepts stays", func(t *testing.T) {
		migrated := MigrateSource("@x = 5\nif @x > 3 {\n    @inner = \"a\"\n    show(\"{@inner}\")\n}\n@sum = @x + 1\n")
		if strings.Contains(migrated, "rawAction") || strings.Contains(migrated, ".number") {
			t.Errorf("changed without a reason\n%s", migrated)
		}
	})
	t.Run("a name nothing assigns stays unknown", func(t *testing.T) {
		if migrated := MigrateSource("show(\"{missing}\")\n"); strings.Contains(migrated, "rawAction") {
			t.Errorf("declared a name nobody assigns\n%s", migrated)
		}
	})
}
