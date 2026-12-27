package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	analysisOne "github.com/electrikmilk/cherri/internal/language/analysis/one"
	"github.com/electrikmilk/cherri/internal/language/convert"
	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax/one"
	"github.com/electrikmilk/cherri/internal/shortcutcompare"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
	"howett.net/plist"
)

type conversion struct {
	Note       string                              `json:"note,omitempty"`
	Class      string                              `json:"class,omitempty"`
	Simulation *shortcutdebug.SimulationComparison `json:"simulation,omitempty"`

	Status      string                       `json:"status"`
	Edition     edition.ID                   `json:"edition"`
	Preview     string                       `json:"preview,omitempty"`
	Line        int                          `json:"line,omitempty"`
	Reason      string                       `json:"reason,omitempty"`
	Differences []shortcutcompare.Difference `json:"differences,omitempty"`
	Archive     bool                         `json:"archive,omitempty"`
	Lines       []int                        `json:"sourceLines,omitempty"`
}

func convertCLI(args []string) int {
	flags := flag.NewFlagSet("convert", flag.ContinueOnError)
	var path, out, scenarioPath string
	var selections []edition.ID
	for _, name := range []string{"from", "edition"} {
		flags.Func(name, "source edition (original-3, legacy, v2, one)", func(v string) error { selections = append(selections, edition.ID(v)); return nil })
	}
	flags.StringVar(&scenarioPath, "scenarios", "", "compare both workflows on additional local debug scenarios")
	flags.StringVar(&out, "output", "", "create a new .cherri file")
	write := flags.Bool("write", false, "create FILE.one.cherri")
	archive := flags.Bool("archive", false, "export an exact One archive with the source bundle")
	machine := flags.Bool("json", false, "print a JSON report")
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: cherri convert FILE [--from=original-3|legacy|v2|one] [--write | --output=PATH] [--archive] [--scenarios=FILE] [--json]")
	}
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		path = args[0]
		args = args[1:]
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if path == "" && flags.NArg() == 1 {
		path = flags.Arg(0)
	} else if flags.NArg() != 0 || path == "" {
		flags.Usage()
		return 2
	}
	if *write && out != "" {
		flags.Usage()
		return 2
	}
	if *write {
		out = strings.TrimSuffix(path, ".cherri") + ".one.cherri"
	}
	var scenarios []shortcutdebug.Scenario
	if scenarioPath != "" {
		var err error
		scenarios, err = readDebugScenarios(scenarioPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
	}
	r := runConversionScenarios(path, selections, out, *archive, scenarios)
	if *machine {
		if json.NewEncoder(os.Stdout).Encode(r) != nil {
			return 2
		}
	} else {
		if r.Line > 0 {
			fmt.Fprintf(os.Stderr, "%s:%d: %s: %s\n", path, r.Line, r.Status, r.Reason)
		} else {
			fmt.Fprintf(os.Stderr, "%s: %s (%s)\n", path, r.Status, r.Class)
			if r.Simulation != nil && !r.Simulation.Equal {
				fmt.Fprintln(os.Stderr, r.Simulation.Reason)
			}
		}
		if r.Note != "" {
			fmt.Fprintln(os.Stderr, r.Note)
		}
		for _, d := range r.Differences {
			fmt.Fprintf(os.Stderr, "%s (%s): %v → %v\n", d.Path, d.Kind, d.A, d.B)
		}
		fmt.Print(r.Preview)
	}
	if r.Status == "not convertible here" {
		return 1
	}
	return 0
}

func runConversion(path string, selections []edition.ID, out string, archive bool) (r conversion) {
	return runConversionScenarios(path, selections, out, archive, nil)
}

func runConversionScenarios(path string, selections []edition.ID, out string, archive bool, scenarios []shortcutdebug.Scenario) (r conversion) {
	r.Status = "not convertible here"
	r.Line = 1
	defer func() {
		if v := recover(); v != nil {
			r = conversion{Status: "not convertible here", Line: 1, Reason: fmt.Sprintf("compiler failure: %v", v)}
		}
	}()
	path, err := filepath.Abs(path)
	if err == nil && !strings.HasSuffix(path, ".cherri") {
		err = errors.New("expected a .cherri file")
	}
	if err == nil {
		r.Edition, err = edition.Resolve(path, selections...)
	}
	if err == nil && r.Edition == "" {
		r.Edition = edition.V2
	}
	if err == nil && out != "" {
		if !strings.HasSuffix(out, ".cherri") {
			err = errors.New("expected a .cherri destination")
		} else {
			_, err = edition.Resolve(out, edition.One)
		}
	}
	if err == nil {
		err = r.convert(path, out, archive, scenarios)
	}
	if err != nil {
		p := convert.Problem{Line: 1, Reason: err.Error()}
		if !errors.As(err, &p) {
			p.Line = diagnosticLine(err.Error())
		}
		return conversion{Status: "not convertible here", Edition: r.Edition, Line: p.Line, Reason: p.Reason}
	}
	return r
}

var missingInclude = regexp.MustCompile("Action '([A-Za-z_0-9]+)\\(\\)' requires include")
var removedResult = regexp.MustCompile("source consumes the removed result of ([A-Za-z0-9_]+)")
var convertLine = regexp.MustCompile(`(?:\(|:|line )(\d+):\d+`)

func diagnosticLine(msg string) int {
	if m := convertLine.FindStringSubmatch(msg); m != nil {
		n, _ := strconv.Atoi(m[1])
		return max(1, n)
	}
	return 1
}

func (r *conversion) convert(path, out string, archive bool, scenarios []shortcutdebug.Scenario) error {
	snap := newSnapshot(r.Edition)
	text, err := snap.readSource(path)
	if err != nil {
		return err
	}
	raw, err := compileOld(path, string(snap.files[path]), r.Edition)
	if err != nil {
		msg := err.Error()
		if !convertLine.MatchString(msg) {
			// Older compilers can suggest a missing include without a location.
			m := missingInclude.FindStringSubmatch(msg)
			if m == nil {
				m = removedResult.FindStringSubmatch(msg)
			}
			if m != nil {
				for i, line := range strings.Split(text, "\n") {
					if strings.Contains(line, m[1]+"(") {
						return snap.locate(path, convert.Problem{Line: i + 1, Reason: "source: " + msg})
					}
				}
			}
		}
		return fmt.Errorf("source: %w", err)
	}
	if err = oneGraph(raw); err != nil {
		return fmt.Errorf("invalid source graph: %w", err)
	}
	var old map[string]any
	if _, err = plist.Unmarshal(raw, &old); err != nil {
		return err
	}
	if err = shortcutcompare.ValidateConversionDocument(old); err != nil {
		return fmt.Errorf("invalid source graph: %w", err)
	}
	var d convert.Draft
	switch {
	case archive:
		data, e := plist.Marshal(old, plist.BinaryFormat)
		if e != nil {
			return e
		}
		d.Text = "native.workflow(\"" + base64.StdEncoding.EncodeToString(data) + "\")\n"
		r.Archive = true
	case r.Edition == edition.One:
		d.Text = text
	default:
		d, err = convert.Write(path, text, r.Edition, old)
		if err != nil {
			return snap.locate(path, err)
		}
	}
	target := path
	if out != "" {
		target, err = filepath.Abs(out)
		if err != nil {
			return err
		}
	}
	data, formatted, err := r.compileDraft(target, d)
	if err != nil {
		return snap.locate(path, err)
	}
	var next map[string]any
	if _, err = plist.Unmarshal(data, &next); err != nil {
		return err
	}
	if err = shortcutcompare.ValidateConversionDocument(next); err != nil {
		return fmt.Errorf("invalid One graph: %w", err)
	}
	if r.Edition == edition.One && isConversionArchive(path, text) {
		r.Archive = true
		if err = snap.verifyBundle(path); err != nil {
			return err
		}
	}
	if r.Archive && !reflect.DeepEqual(old, next) {
		return errors.New("exact archive changed the typed workflow")
	}
	graph := shortcutcompare.CompareOneGraph(old, next)
	r.Class = "same graph"
	if !graph.Equal {
		r.Differences = append(r.Differences, graph.Differences...)
		sim := shortcutdebug.CompareSimulation(raw, data, newDebugCatalog(), append([]shortcutdebug.Scenario{{}}, scenarios...))
		r.Simulation = &sim
		r.Class = "different"
		if sim.Equal {
			r.Class = "same behaviour in simulation"
		}
	}
	r.noteFallthrough(old, next)
	r.Preview = formatted
	if origins := snap.origins[path]; len(origins) > 0 {
		for i, n := range r.Lines {
			if n > 0 && n <= len(origins) {
				r.Lines[i] = origins[n-1].line
			}
		}
	}
	r.Status = "converted and verified equal"
	if len(r.Differences) > 0 {
		r.Status = "converted, with a listed difference"
	}
	if r.Archive {
		r.Status = "converted and verified equal (exact archive)"
	}
	r.Line = 0
	if err = snap.verify(); err != nil {
		return err
	}
	if out != "" {
		return snap.publish(target, r)
	}
	return nil
}

func compileOld(path, text string, id edition.ID) ([]byte, error) {
	if id == edition.V2 {
		return CompileSourceToPlistWithOptions(path, text, CompileOptions{BuildProfile: BuildProfileRelease, DeriveUUIDs: true})
	}
	if id == edition.One {
		data, _, issues := compileOne(analysisOne.Parse(source.NewFile(source.DocumentID(path), path, 1, text)), BuildProfileRelease)
		if len(issues) > 0 {
			return nil, convert.Problem{Line: issues[0].Span.Start.Line, Reason: issues[0].Message}
		}
		return data, nil
	}
	// Both classic compilers exit on parse failure. Give each a private output
	// independent of any source-supplied workflow name.
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "cherri-convert-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	output := filepath.Join(dir, "old.shortcut")
	args := []string{path, "--no-ansi", "--skip-sign"}
	if id == edition.Original {
		exe = filepath.Join(filepath.Dir(exe), "cherri-3.0")
		args = append(args, "--no-toolkit", "--unsigned-output="+output)
	} else {
		args = append(args, "--legacy", "--build-profile=release", "--output="+output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = filepath.Dir(path)
	if log, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%s: %w", strings.TrimSpace(string(log)), err)
	}
	return os.ReadFile(output)
}

// Adapt only the expression selected by the One checker. Never move an
// effect, invent a fallback, or insert a check around the left side of ??.
func (r *conversion) compileDraft(target string, d convert.Draft) ([]byte, string, error) {
	helpers := map[string]string{}

	for {
		tree := analysisOne.Parse(source.NewFile(source.DocumentID(target), target, 1, d.Text))
		data, _, issues := compileOne(tree, BuildProfileRelease)
		if len(issues) == 0 {
			formatted, err := analysisOne.Format(tree)
			if err != nil {
				return nil, "", err
			}
			if formatted != d.Text {
				data, _, issues = compileOne(analysisOne.Parse(source.NewFile(source.DocumentID(target), target, 1, formatted)), BuildProfileRelease)
				if len(issues) != 0 {
					return nil, "", fmt.Errorf("formatted One: %s", issues[0].Message)
				}
			}
			r.Lines = d.Lines
			return data, formatted, nil
		}
		issue := issues[0]
		line := d.Original(issue.Span.Start.Line)
		problem := convert.Problem{Line: line, Reason: issue.Code + " " + issue.Message}
		start, end := issue.Span.Start.ByteOffset, issue.Span.End.ByteOffset
		if r.Archive || r.Edition == edition.One || len(r.Differences) >= 16 || end <= start || end > len(d.Text) {
			return nil, "", problem
		}
		var fn string
		switch {
		case issue.Code == "E_ONE_TYPE" && strings.HasPrefix(issue.Message, "Expected Bool, got List<"):
			fn = "!empty"
		case issue.Code == "E_ONE_OPTIONAL" && (strings.HasPrefix(issue.Message, "Expected ") || strings.HasPrefix(issue.Message, "Unwrap the container")):
			fn = "valueOrBlank"
			if strings.HasPrefix(issue.Message, "Unwrap the container") {
				fn = "objectOrEmpty"
			}
		case issue.Code == "E_ONE_TYPE" && strings.HasPrefix(issue.Message, "Expected Text, got "):
			fn = "getText"
		case r.Edition == edition.V2 && issue.Code == "E_ONE_INDEX" && strings.Contains(issue.Message, "opaque objects") && strings.HasPrefix(d.Text[start:end], "valueOrBlank("):
			fn = "getDictionary"
		default:
			return nil, "", problem
		}
		original := d.Text[start:end]
		if strings.HasPrefix(original, fn+"(") || strings.HasPrefix(strings.TrimSpace(d.Text[end:]), "??") {
			return nil, "", problem
		}
		replacement := fn + "(" + original + ")"
		if fn == "valueOrBlank" || fn == "objectOrEmpty" {
			if strings.Contains(issue.Message, "got Text?") {
				replacement = "(" + original + ` ?? "")`
			} else {
				name := helpers[fn]
				if name == "" {
					name = fn
					for strings.Contains(d.Text, name) {
						name += "Value"
					}
					helpers[fn] = name
					def := "function " + name + `(value: AnyContent?) -> AnyContent { return present(value) ? value : "" }`
					if fn == "objectOrEmpty" {
						def = "function " + name + `(value: AnyContent?) -> Map<Text, AnyContent> { return present(value) ? getDictionary(value) : getDictionary('{}') }`
					}
					// Insert before the first executable statement. Keep the source line table
					// aligned even when a second helper is needed by a nested lookup.
					pos := 0
					for _, stmt := range tree.Body {
						switch stmt.(type) {
						case *one.Header, *one.Setup, *one.Import, *one.Definition:
							continue
						}
						pos = stmt.NodeSpan().Start.ByteOffset
						break
					}
					def = strings.Replace(def, "{ return ", "{\n    return ", 1)
					def = strings.TrimSuffix(def, " }") + "\n}\n"
					i := strings.Count(d.Text[:pos], "\n")
					if i < len(d.Lines) {
						d.Lines = append(d.Lines, 0, 0, 0)
						copy(d.Lines[i+3:], d.Lines[i:])
						d.Lines[i], d.Lines[i+1], d.Lines[i+2] = line, line, line
					}
					d.Text = d.Text[:pos] + def + d.Text[pos:]
					if start >= pos {
						start += len(def)
						end += len(def)
					}
				}
				replacement = name + "(" + original + ")"
			}
		}
		r.Differences = append(r.Differences, shortcutcompare.Difference{Path: fmt.Sprintf("source line %d", line), Kind: "explicit conversion", A: original, B: replacement})
		d.Text = d.Text[:start] + replacement + d.Text[end:]
	}
}

func isConversionArchive(path, text string) bool {
	tree := analysisOne.Parse(source.NewFile(source.DocumentID(path), path, 1, text))
	if len(tree.Body) != 1 {
		return false
	}
	call, ok := tree.Body[0].(*one.Call)
	return ok && analysisOne.Name(call.Path) == "native.workflow"
}

func lastNative(doc map[string]any) string {
	actions, _ := doc["WFWorkflowActions"].([]any)
	if len(actions) == 0 {
		return ""
	}
	a, _ := actions[len(actions)-1].(map[string]any)
	id, _ := a["WFWorkflowActionIdentifier"].(string)
	return strings.TrimPrefix(id, "is.workflow.actions.")
}

func (r *conversion) noteFallthrough(old, next map[string]any) {
	if !r.Archive && (r.Edition == edition.Original || r.Edition == edition.Legacy) && lastNative(next) == "nothing" {
		switch lastNative(old) {
		case "", "output", "exit", "nothing":
		default:
			r.Note = "The caller’s result may differ because One ends without a value."
		}
	}
}
