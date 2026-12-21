package main

import (
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/analysis"
)

func TestNEXTImportedEnumNativeOwnerGraph(t *testing.T) {
	const prefix = "import \"./lib.cherri\" as lib\nenum backgroundSound { Bogus=\"caller-only\" }\n"
	const module = "function nextImportedNativeChoice(value:backgroundSound=.Ocean)->Text{return value}\n"
	path, source := p15ModuleProject(t, map[string]string{"main.cherri": prefix + "lib.nextImportedNativeChoice(.Ocean)\n", "lib.cherri": module})
	control, err := nextModuleEnumCompile(t, path, prefix+"lib.nextImportedNativeChoice(\"Ocean\")\n", "native-literal-control")
	if err != nil {
		t.Fatal("existing native literal control", err)
	}
	actual, err := nextModuleEnumCompile(t, path, source, "native-context-candidate")
	if err != nil {
		t.Fatal("defining native domain was replaced by caller enum", err)
	}
	expected, observed := nextModuleEnumGraph(t, control), nextModuleEnumGraph(t, actual)
	if !plistValuesStrictlyEqual(expected, observed) {
		t.Fatal("native domain changed the full wire tree", firstPlistDiffPath(expected, observed, ""))
	}
	for _, bad := range []string{"lib.nextImportedNativeChoice(.Bogus)\n", "lib.nextImportedNativeChoice(\"caller-only\")\n"} {
		raw, err := nextModuleEnumCompile(t, path, prefix+bad, "native-invalid-"+strings.ReplaceAll(bad, "/", "_"))
		if err == nil || len(raw) != 0 || !strings.Contains(err.Error(), "["+analysis.CodeEnumMember+"]") {
			t.Fatalf("caller-only native value escaped defining domain: %v bytes=%d", err, len(raw))
		}
	}
}
