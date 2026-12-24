package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

// sharedParityDifferences are the actions the two compilers write differently on
// purpose, with the reason. Everything else must be written the same.
var sharedParityDifferences = map[string]string{
	"appendNote": "the official compiler adds the App Intent descriptor; this one writes the classic form, and has appendTextToNote for the App Intent",
	"openNote":   "the official compiler adds the App Intent descriptor; this one writes the classic form",
}

// sharedParityOrders are the actions that take the same arguments in another
// order in the official compiler, which came to them first. A source for one
// compiler does not mean the same in the other.
var sharedParityOrders = map[string][]sharedParityCase{
	"filterContacts": {
		{source: `filterContacts(Ask, {"Name": "A"}, "Name", "A to Z", 2)`, official: `filterContacts(Ask, "Name", "A to Z", 2, {"Name": "A"})`},
		{source: `filterContacts()`},
	},
	"filterFiles": {
		{source: `filterFiles(Ask, {"Name": "A"}, 2, "Name", "A to Z")`, official: `filterFiles(Ask, 2, "Name", "A to Z", {"Name": "A"})`},
	},
	"getWindows": {
		{source: `getWindows(Ask, {"Title": "A"}, "Title", "asc", 2)`, official: `getWindows("Title", "asc", 2, Ask, {"Title": "A"})`},
		{source: `getWindows()`},
	},
	"getTravelTime": {
		{source: `getTravelTime(Ask, ShortcutInput, "Walking", true, false)`, official: `getTravelTime("Walking", Ask, ShortcutInput, false, true)`},
	},
	"rawAction": {
		{source: "@value = \"hello\"\nrawAction(\"is.workflow.actions.custom\", {\"Input\": \"{value}\"})", official: "@value = \"hello\"\nrawAction(\"is.workflow.actions.custom\", {\"Input\": \"{@value}\"})"},
	},
}

type sharedParityCase struct {
	action string
	source string
	// official is the source for the official compiler, when it is not the same.
	official string
}

// TestSharedCompilerParity compiles every action of the catalog with both
// compilers, with its required arguments, all of its arguments and a variable,
// and compares what is written.
func TestSharedCompilerParity(t *testing.T) {
	var official = buildOfficialCompiler(t)

	resetCompilerStateFully()
	schema.ResetDefaultRegistry()
	relativePath = ""
	resetParser()
	markBuiltins()
	defineRawAction()
	loadStandardActions()
	var registry = schema.DefaultRegistry()
	var categories = buildActionIncludeCategoryMap()

	var cases []sharedParityCase
	var compared = map[string]bool{}
	for _, entry := range buildActionCatalog() {
		if entry.CompilerConstruct {
			continue
		}
		compared[entry.Name] = true
		if pairs := sharedParityOrders[entry.Name]; pairs != nil {
			var header, _, _ = strings.Cut(buildLegacySourceForEntry(entry, categories), entry.Name+"(")
			for _, pair := range pairs {
				if pair.official == "" {
					pair.official = pair.source
				}
				cases = append(cases, sharedParityCase{action: entry.Name, source: header + pair.source + "\n", official: header + pair.official + "\n"})
			}
			continue
		}
		var contract = verifyCatalogActionParameterContract(entry, registry, categories)
		var seen = map[string]bool{}
		for _, evidence := range []DimensionCheckEvidence{contract.RequiredParams, contract.OptionalParams, contract.DynamicReference} {
			if source := strings.TrimSpace(evidence.TestInput); source != "" && !seen[source] {
				seen[source] = true
				cases = append(cases, sharedParityCase{action: entry.Name, source: source + "\n", official: source + "\n"})
			}
		}
		if len(seen) == 0 {
			t.Errorf("%s has no source to compare", entry.Name)
		}
	}

	var expected = make([]any, len(cases))
	for index, test := range cases {
		var response = compileForMobileMode(test.source, "Parity", "legacy", false)
		if response.OK {
			var data, _ = base64.StdEncoding.DecodeString(response.PlistBase64)
			expected[index] = sharedParityActions(t, data)
		}
	}

	var problems = make([]string, len(cases))
	sharedParityEach(len(cases), func(index int) {
		var written, err = compileOfficial(official, filepath.Join(t.TempDir(), "parity.cherri"), cases[index].official)
		if expected[index] == nil {
			// Some of the sources are there to be refused.
			if err == nil {
				problems[index] = "only this compiler refuses it"
			}
			return
		}
		if err != nil {
			problems[index] = "the official compiler fails: " + err.Error()
			return
		}
		if actual := sharedParityActions(t, written); !reflect.DeepEqual(expected[index], actual) {
			problems[index] = "written differently: " + sharedParityDifference("", expected[index], actual)
		}
	})

	var differing = map[string]bool{}
	for index, problem := range problems {
		if problem == "" {
			continue
		}
		differing[cases[index].action] = true
		if sharedParityDifferences[cases[index].action] == "" {
			t.Errorf("%s: %s\n%s", cases[index].action, problem, cases[index].official)
		}
	}
	for name := range sharedParityDifferences {
		if !differing[name] {
			t.Errorf("%s is written the same by both compilers now; remove it from sharedParityDifferences", name)
		}
	}
	t.Logf("compared %d sources of %d actions", len(cases), len(compared))
}

func buildOfficialCompiler(t *testing.T) string {
	t.Helper()
	var binary = filepath.Join(t.TempDir(), "cherri-official")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	var build = exec.Command("go", "build", "-o", binary, ".")
	build.Dir = sharedCompilerModule
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=auto") // It needs a newer Go than this module.
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the official compiler: %v\n%s", err, output)
	}
	return binary
}

func compileOfficial(binary string, path string, source string) ([]byte, error) {
	return compileOfficialIn(".", binary, path, source)
}

// compileOfficialIn compiles from a directory, which is what the source's own includes are read from.
func compileOfficialIn(directory string, binary string, path string, source string) ([]byte, error) {
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		return nil, err
	}
	var output = path + ".shortcut"
	var command = exec.Command(binary, path, "--skip-sign", "--no-ansi", "--no-toolkit", "--unsigned-output="+output)
	command.Dir, _ = filepath.Abs(directory)
	if message, err := command.CombinedOutput(); err != nil {
		// Some actions are always there in this compiler and in an include in the official one.
		if include := sharedParityInclude.FindSubmatch(message); include != nil && !strings.Contains(source, string(include[1])) {
			return compileOfficialIn(directory, binary, path, string(include[1])+"\n"+source)
		}
		return nil, fmt.Errorf("%v\n%s", err, message)
	}
	return os.ReadFile(output)
}

var sharedParityInclude = regexp.MustCompile(`requires include:\s+(#include '[^']+')`)

func sharedParityEach(count int, run func(index int)) {
	var group sync.WaitGroup
	var slots = make(chan struct{}, runtime.NumCPU())
	for index := range count {
		group.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; group.Done() }()
			run(index)
		}()
	}
	group.Wait()
}

var sharedParityUUID = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// sharedParityActions reads the actions and triggers, with each UUID replaced by the order it first appears in.
func sharedParityActions(t *testing.T, data []byte) any {
	var stored map[string]any
	if _, err := plist.Unmarshal(data, &stored); err != nil {
		t.Errorf("read plist: %v", err)
		return nil
	}
	var order = map[string]string{}
	var normalize func(value any) any
	normalize = func(value any) any {
		if reference, isReference := value.(map[string]any); isReference && reference["OutputUUID"] != nil {
			delete(reference, "OutputName")
		}
		switch value := value.(type) {
		case string:
			return sharedParityUUID.ReplaceAllStringFunc(value, func(found string) string {
				if order[found] == "" {
					order[found] = fmt.Sprintf("uuid-%d", len(order)+1)
				}
				return order[found]
			})
		case []any:
			for index := range value {
				value[index] = normalize(value[index])
			}
		case map[string]any:
			for _, key := range slices.Sorted(maps.Keys(value)) {
				value[key] = normalize(value[key])
			}
		case uint64:
			// The same integer, read as signed or not depending on how it was written.
			return int64(value)
		}
		return value
	}
	if triggers, _ := stored["WFWorkflowTriggers"].([]any); len(triggers) == 0 {
		delete(stored, "WFWorkflowTriggers")
	}
	// The name of an output that has none in the source is each compiler's own. References are by UUID.
	for _, action := range stored["WFWorkflowActions"].([]any) {
		if parameters, _ := action.(map[string]any)["WFWorkflowActionParameters"].(map[string]any); parameters != nil {
			delete(parameters, "CustomOutputName")
		}
	}
	return normalize(map[string]any{"actions": stored["WFWorkflowActions"], "triggers": stored["WFWorkflowTriggers"]})
}

// sharedParityDifference names the first place two values differ.
func sharedParityDifference(path string, ours any, official any) string {
	switch ours := ours.(type) {
	case map[string]any:
		if other, isMap := official.(map[string]any); isMap {
			var keys = append(slices.Collect(maps.Keys(ours)), slices.Collect(maps.Keys(other))...)
			slices.Sort(keys)
			for _, key := range slices.Compact(keys) {
				var a, inOurs = ours[key]
				var b, inOfficial = other[key]
				if inOurs != inOfficial || !reflect.DeepEqual(a, b) {
					return sharedParityDifference(path+"/"+key, a, b)
				}
			}
		}
	case []any:
		if other, isList := official.([]any); isList {
			for index := range min(len(ours), len(other)) {
				if !reflect.DeepEqual(ours[index], other[index]) {
					return sharedParityDifference(fmt.Sprintf("%s[%d]", path, index), ours[index], other[index])
				}
			}
		}
	}
	return fmt.Sprintf("%s: ours %s, official %s", path, sharedParityText(ours), sharedParityText(official))
}

func sharedParityText(value any) string {
	var text, _ = json.Marshal(value)
	return string(text)
}
