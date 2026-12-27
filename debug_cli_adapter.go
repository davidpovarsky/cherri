/*
 * Copyright (c) Cherri
 */

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/electrikmilk/args-parser"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

const debugUsage = "Usage: cherri debug <file.cherri|unsigned.shortcut> [--scenarios=FILE.json] [--release] [--legacy] [--apple|--no-apple]\nFor One, authored is the source spelling. Use sampleKey as samples[].action, for example getContentsOfURL uses downloadURL and saveFile without a destination uses saveFilePrompt."

// handleDebugCLI implements `cherri debug`. It always prints one JSON report,
// because its readers are agents and services. Exit codes: 0 no faults found,
// 1 faults found, 2 unusable arguments or files.
func handleDebugCLI() bool {
	return debugWithCompiler(os.Args[1:], compileV2ForDebug)
}

func debugWithCompiler(argv []string, compile func(string, BuildProfile) ([]byte, actionOrigins, error)) bool {
	if len(argv) == 0 || argv[0] != "debug" {
		return false
	}
	// The argument parser reads the bare word as the --debug flag, whose compiler
	// tracing would bury the report.
	delete(args.Args, "debug")
	var path, scenarioPath string
	var release, legacy, apple, noApple bool
	var socket shortcutdebug.AppleRunner
	for _, argument := range argv[1:] {
		switch {
		case strings.HasPrefix(argument, "--scenarios="):
			scenarioPath = strings.TrimPrefix(argument, "--scenarios=")
		case argument == "--help":
			fmt.Println(debugUsage)
			return true
		case argument == "--release":
			release = true
		case argument == "--legacy":
			legacy = true
		case argument == "--apple":
			apple = true
		case strings.HasPrefix(argument, "--apple-fd="):
			var number, err = strconv.Atoi(strings.TrimPrefix(argument, "--apple-fd="))
			if err != nil || number < 3 {
				debugUsageError("--apple-fd needs the number of an open socket")
			}
			socket = appleSocket(os.NewFile(uintptr(number), "apple"))
		case argument == "--no-apple":
			noApple = true
		case argument == "--no-ansi", argument == "--json":
		case !strings.HasPrefix(argument, "-") && path == "":
			path = argument
		default:
			debugUsageError("unknown argument " + argument)
		}
	}
	if path == "" {
		debugUsageError("a file is required")
	}
	var options = shortcutdebug.Options{Release: release, Apple: socket}
	if scenarioPath != "" {
		var scenarios, err = readDebugScenarios(scenarioPath)
		if err != nil {
			debugUsageError(err.Error())
		}
		options.Scenarios = scenarios
	}
	var profile = BuildProfileDebug
	if release {
		profile = BuildProfileRelease
	}
	var err error
	switch {
	case !strings.HasSuffix(path, ".cherri"):
		options.Plist, err = os.ReadFile(path)
		if err != nil {
			debugUsageError(err.Error())
		}
	case legacy:
		options.Plist, err = compileLegacyForDebug(path, profile)
	default:
		var origins actionOrigins
		options.Plist, origins, err = compile(path, profile)
		options.Lines, options.Macros, options.Authored = origins.lines, origins.macros, origins.authored
	}
	if err != nil {
		printDebugReport(shortcutdebug.CompileFailure(withActionSuggestions(err.Error())))
		os.Exit(1)
	}
	options.Catalog = newDebugCatalog()
	var runner = os.Getenv(appleRunnerVariable)
	if apple && runner == "" && socket == nil {
		debugUsageError("--apple needs " + appleRunnerVariable + ". See tools/shortcut-apple-run/README.md")
	}
	if runner != "" && !noApple {
		options.Apple = appleRunner(runner)
	}
	var report, debugErr = shortcutdebug.Debug(options)
	if debugErr != nil {
		debugUsageError(debugErr.Error())
	}
	printDebugReport(report)
	if !report.OK {
		os.Exit(1)
	}
	return true
}

// appleRunnerVariable holds the command that reaches a Mac. Setting it once
// adds Apple's engine to every debug run on that machine.
const appleRunnerVariable = "CHERRI_APPLE_RUNNER"

func appleRunner(command string) shortcutdebug.AppleRunner {
	return func(request []byte) ([]byte, error) {
		var limited, cancel = context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		var process = exec.CommandContext(limited, "sh", "-c", command)
		process.WaitDelay = time.Second
		process.Stdin = bytes.NewReader(request)
		var problems bytes.Buffer
		process.Stderr = &problems
		var answer, err = process.Output()
		if err != nil && len(answer) == 0 {
			return nil, fmt.Errorf("%w %s", err, strings.TrimSpace(problems.String()))
		}
		return answer, nil
	}
}

// appleSocket reaches the Mac through a socket its parent process holds. A
// server confines this program, so it can neither start another nor connect.
// Each message is preceded by its length in four bytes.
func appleSocket(socket *os.File) shortcutdebug.AppleRunner {
	return func(request []byte) ([]byte, error) {
		var size = binary.BigEndian.AppendUint32(nil, uint32(len(request)))
		if _, err := socket.Write(append(size, request...)); err != nil {
			return nil, err
		}
		if _, err := io.ReadFull(socket, size); err != nil {
			return nil, err
		}
		var length = binary.BigEndian.Uint32(size)
		if length > maxAppleAnswer {
			return nil, fmt.Errorf("the answer is too large")
		}
		var answer = make([]byte, length)
		var _, err = io.ReadFull(socket, answer)
		return answer, err
	}
}

const maxAppleAnswer = 32 << 20

var unknownActionName = regexp.MustCompile(`unknown action or function "([A-Za-z0-9_]+)"[^\n]*`)

// withActionSuggestions names the closest real actions next to each unknown one,
// which saves an agent a search for every misremembered name.
func withActionSuggestions(message string) string {
	return unknownActionName.ReplaceAllStringFunc(message, func(found string) string {
		var wanted = nameWords(unknownActionName.FindStringSubmatch(found)[1])
		type candidate struct {
			name  string
			score float64
		}
		var candidates []candidate
		for name := range EnsureCanonicalStandardActions() {
			var words = nameWords(name)
			var shared float64
			for word := range wanted {
				if words[word] {
					shared++
				}
			}
			if shared > 0 {
				candidates = append(candidates, candidate{name, shared * 2 / float64(len(words)+len(wanted))})
			}
		}
		if len(candidates) == 0 {
			return found
		}
		sort.Slice(candidates, func(i, j int) bool {
			if candidates[i].score != candidates[j].score {
				return candidates[i].score > candidates[j].score
			}
			return candidates[i].name < candidates[j].name
		})
		var names []string
		for _, entry := range candidates[:min(4, len(candidates))] {
			names = append(names, entry.name)
		}
		return found + ". Similar actions: " + strings.Join(names, ", ")
	})
}

var nameWord = regexp.MustCompile(`[A-Z]+[a-z0-9]*|[a-z0-9]+`)

func nameWords(name string) map[string]bool {
	var words = map[string]bool{}
	for _, word := range nameWord.FindAllString(name, -1) {
		words[strings.TrimSuffix(strings.ToLower(word), "s")] = true
	}
	return words
}

func debugUsageError(message string) {
	fmt.Fprintln(os.Stderr, "[CHERRI_DEBUG_USAGE] "+message+"\n"+debugUsage)
	os.Exit(2)
}

func printDebugReport(report shortcutdebug.Report) {
	var encoder = json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(report)
}

// readDebugScenarios accepts one scenario or a list. Unknown fields are errors,
// so a misspelled expectation cannot pass by being ignored.
func readDebugScenarios(path string) ([]shortcutdebug.Scenario, error) {
	var data, err = os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimSpace(data)
	var decoder = json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if len(data) > 0 && data[0] == '[' {
		var list []shortcutdebug.Scenario
		if err = decoder.Decode(&list); err != nil {
			return nil, fmt.Errorf("scenarios: %w", err)
		}
		return list, nil
	}
	var one shortcutdebug.Scenario
	if err = decoder.Decode(&one); err != nil {
		return nil, fmt.Errorf("scenario: %w", err)
	}
	return []shortcutdebug.Scenario{one}, nil
}

func compileV2ForDebug(path string, profile BuildProfile) ([]byte, actionOrigins, error) {
	var origins actionOrigins
	var content, err = os.ReadFile(path)
	if err != nil {
		return nil, origins, err
	}
	var data, compileErr = CompileSourceToPlistWithOptions(path, string(content), CompileOptions{BuildProfile: profile, actionOrigins: &origins})
	return data, origins, compileErr
}

// compileLegacyForDebug uses a child process: the Legacy pipeline reports its
// errors by exiting, which would otherwise end this command without a report.
func compileLegacyForDebug(path string, profile BuildProfile) ([]byte, error) {
	var binary, err = os.Executable()
	if err != nil {
		return nil, err
	}
	var absolute, absoluteErr = filepath.Abs(path)
	if absoluteErr != nil {
		return nil, absoluteErr
	}
	var output = strings.TrimSuffix(absolute, ".cherri") + unsignedEnd
	if _, statErr := os.Stat(output); statErr == nil {
		return nil, fmt.Errorf("%s already exists; remove it or debug that file directly", filepath.Base(output))
	}
	defer os.Remove(output)
	var message, runErr = exec.Command(binary, absolute, "--legacy", "--skip-sign", "--no-ansi", "--build-profile="+string(profile)).CombinedOutput()
	var data, readErr = os.ReadFile(output)
	if runErr != nil || readErr != nil {
		return nil, fmt.Errorf("%s", strings.TrimSpace(string(message)))
	}
	return data, nil
}

type debugVariant struct {
	name, outputType string
	fixed            map[string]any
}
type debugCatalogEntry struct {
	name, outputType string
	variants         []debugVariant
}

// debugCatalog reads the compiler's own action definitions, so a new action is
// known to the debugger as soon as it is added to the shared catalog.
type debugCatalog map[string]debugCatalogEntry

func newDebugCatalog() debugCatalog {
	var catalog = debugCatalog{}
	// Variants can disagree on the placeholder type. Pick the first typed
	// definition in the same order as the display name, independent of map order.
	var definitions = EnsureCanonicalStandardActions()
	var names = make([]string, 0, len(definitions))
	for name := range definitions {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if len(names[i]) != len(names[j]) {
			return len(names[i]) < len(names[j])
		}
		return names[i] < names[j]
	})
	for _, name := range names {
		var definition = definitions[name]
		if definition == nil || isDebugStdlibMacro(name) {
			continue
		}
		var identifier = catalogShortcutIdentifier(name, definition)
		current := catalog[identifier]
		current.variants = append(current.variants, debugVariant{name, string(definition.outputType), definition.appendParams})
		if len(definition.appendParams) == 0 && (current.name == "" || len(name) < len(current.name)) {
			current.name, current.outputType = name, string(definition.outputType)
		}
		catalog[identifier] = current
	}
	for _, structural := range []string{"conditional", "repeat.count", "repeat.each", "choosefrommenu", "setvariable", "appendvariable", "getvariable",
		"gettext", "number", "dictionary", "list", "nothing", "comment", "exit", "output", "math", "calculateexpression", "runworkflow", "getvalueforkey", "getitemfromlist", "text.changecase", "detect.dictionary", "detect.number", "detect.text"} {
		var identifier = "is.workflow.actions." + structural
		var entry = catalog[identifier]
		if name := debugStructuralNames[structural]; name != "" {
			entry.name = name
		}
		catalog[identifier] = entry
	}
	return catalog
}

var debugStructuralNames = map[string]string{"conditional": "if", "repeat.count": "repeat", "repeat.each": "for", "choosefrommenu": "menu",
	"setvariable": "set variable", "appendvariable": "add to variable", "getvariable": "get variable", "gettext": "text", "number": "number",
	"dictionary": "dictionary", "list": "list", "exit": "stop", "output": "output", "math": "calculate", "runworkflow": "run shortcut",
	"getvalueforkey": "getValue", "text.changecase": "changeCase", "getitemfromlist": "getListItem", "detect.dictionary": "getDictionary", "detect.number": "getNumbers", "detect.text": "getText"}

func (c debugCatalog) Known(identifier string) bool        { _, ok := c[identifier]; return ok }
func (c debugCatalog) Name(identifier string) string       { return c[identifier].name }
func (c debugCatalog) OutputType(identifier string) string { return c[identifier].outputType }

// Prefer the most specific matching fixed parameters. Variants arrive in
// name order, so equal specificity and length have deterministic ties.
func (c debugCatalog) Variant(id string, params map[string]any) (string, string) {
	entry := c[id]
	if _, structural := debugStructuralNames[strings.TrimPrefix(id, "is.workflow.actions.")]; structural {
		return entry.name, entry.outputType
	}
	var best debugVariant
	for _, v := range entry.variants {
		ok := true
		for k, val := range v.fixed {
			actual, present := params[k]
			if !present || !plistCanonicalEqual(val, actual) {
				ok = false
				break
			}
		}
		if ok && (best.name == "" || len(best.fixed) < len(v.fixed) || len(best.fixed) == len(v.fixed) && len(best.name) > len(v.name)) {
			best = v
		}
	}
	return best.name, best.outputType
}
