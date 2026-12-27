package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/electrikmilk/args-parser"
	oneanalysis "github.com/electrikmilk/cherri/internal/language/analysis/one"
	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/service"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func init() {
	args.Register(args.Argument{Name: "edition", ExpectsValue: true, Description: "Select one, original-3, legacy or v2 for a source file."})
}

type editionRequest struct {
	command, path string
	argv          []string
	id            edition.ID
}

func selectEdition(argv []string) (editionRequest, error) {
	var r editionRequest
	var flags, modes []edition.ID
	for i := 0; i < len(argv); i++ {
		var arg = argv[i]
		key, v, has := strings.Cut(arg, "=")
		if key == "--edition" {
			if !has && i+1 < len(argv) && !strings.HasPrefix(argv[i+1], "--") {
				i++
				v = argv[i]
			}
			flags = append(flags, edition.ID(v))
			continue
		}
		switch key {
		case "--legacy", "-legacy":
			modes = append(modes, edition.Legacy)
		case "--mode", "-mode":
			if !has && i+1 < len(argv) && !strings.HasPrefix(argv[i+1], "--") {
				i++
				v = argv[i]
			}
			v = strings.ToLower(strings.TrimSpace(v))
			if v != "v2" && v != "legacy" {
				v = "--mode=" + v
			}
			modes = append(modes, edition.ID(v))
			continue
		case "--compiler":
			switch v {
			case "upstream-3.0":
				modes = append(modes, edition.Original)
			case "v2":
				modes = append(modes, edition.V2)
			default:
				modes = append(modes, edition.ID("--compiler="+v))
			}
			continue
		case "--format", "--check", "-format", "-check":
			if has && v != "" && r.command == "" {
				r.command = strings.TrimLeft(key, "-")
				r.path = v
			}
		case "--output", "-o", "--signing-server":
			if !has && i+1 < len(argv) && !strings.HasPrefix(argv[i+1], "--") {
				r.argv = append(r.argv, arg, argv[i+1])
				i++
				continue
			}
		}
		if !strings.HasPrefix(arg, "-") && r.path == "" {
			if r.command == "" {
				switch arg {
				case "import", "docs", "lsp", "check", "format", "fmt", "debug", "compile", "build", "migrate":
					r.command = arg
				default:
					if strings.HasSuffix(arg, ".cherri") {
						r.command = "compile"
						r.path = arg
					} else {
						r.command = "unsupported"
					}
				}
			} else if r.command != "unsupported" {
				r.path = arg
			}
		}
		r.argv = append(r.argv, arg)
	}
	if !strings.HasSuffix(r.path, ".cherri") && len(flags) == 0 {
		return r, nil
	}
	tool := r.command == "import" || r.command == "docs" || r.command == "lsp"
	path := r.path
	if tool {
		path = ""
	}
	id, err := edition.Resolve(path, flags...)
	if err != nil || id == "" {
		return r, err
	}
	if !(tool && id == edition.One) && (r.path == "" || !strings.HasSuffix(r.path, ".cherri")) {
		return r, fmt.Errorf("--edition requires a .cherri source file")
	}
	for _, mode := range modes {
		if _, err = id.With(mode); err != nil {
			return r, err
		}
	}
	r.id = id
	return r, nil
}

func handleEditionCLI() bool {
	var argv = os.Args[1:]
	var preflight = len(argv) > 0 && argv[0] == "--check-edition"
	if preflight {
		argv = argv[1:]
	}
	r, err := selectEdition(argv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Edition:", err)
		os.Exit(2)
	}
	if preflight {
		return true
	}
	if r.id == "" {
		return false
	}
	if r.id == edition.One {
		if err := r.runOne(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return true
	}
	if args.Using("mode") {
		args.Args["mode"] = string(r.id)
	}
	if r.command == "build" {
		r.argv[slices.Index(r.argv, "build")] = "compile"
	}
	switch r.id {
	case edition.Original:
		if r.command != "compile" && r.command != "build" || args.Using("require-authored-workflow") {
			fmt.Fprintln(os.Stderr, "original-3 supports direct compilation without V2 verification only")
			os.Exit(2)
		}
		return runOriginal(r)
	case edition.Legacy:
		if r.command != "compile" && r.command != "build" && r.command != "debug" {
			fmt.Fprintln(os.Stderr, "Use compile or debug with the legacy edition.")
			os.Exit(2)
		}
		args.Args["legacy"] = ""
		if r.command == "debug" && !slices.Contains(r.argv, "--legacy") {
			r.argv = append(r.argv, "--legacy")
		}
	}
	// Only marked compatibility requests reach here. The original handlers own all output policies.
	os.Args = append([]string{os.Args[0]}, r.argv...)
	return false
}

func runOriginal(r editionRequest) bool {
	exe, err := os.Executable()
	if err == nil {
		var argv = []string{r.path}
		for _, arg := range r.argv {
			if arg != r.path && arg != "compile" {
				argv = append(argv, arg)
			}
		}
		var cmd = exec.Command(filepath.Join(filepath.Dir(exe), "cherri-3.0"), argv...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		err = cmd.Run()
	}
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			os.Exit(exit.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "original-3 needs the paired cherri-3.0 executable:", err)
		os.Exit(2)
	}
	return true
}

func (r editionRequest) runOne() error {
	switch r.command {
	case "import":
		return runImportCommand("one", r.argv[1:])
	case "docs":
		args := r.argv[1:]
		if len(args) > 0 && (args[0] == "--search" || strings.HasPrefix(args[0], "--search=")) {
			_, first, _ := strings.Cut(args[0], "=")
			query := strings.TrimSpace(first + " " + strings.Join(args[1:], " "))
			if query == "" {
				return fmt.Errorf("Use cherri docs --edition=one --search WORDS")
			}
			hits := schema.DefaultOneCatalog().Search(query, 10)
			if len(hits) == 0 {
				return fmt.Errorf("No One actions for %q", query)
			}
			for _, hit := range hits {
				fmt.Println(hit.Signature())
			}
			return nil
		}
		if len(args) != 1 || r.path == "" {
			return fmt.Errorf("Use cherri docs ACTION --edition=one or cherri docs --edition=one --search WORDS")
		}
		text, err := service.OneActionDocs(r.path)
		if err != nil {
			return err
		}
		fmt.Println(text)
		return nil
	case "lsp":
		if len(r.argv) != 1 {
			return fmt.Errorf("Use cherri lsp --edition=one")
		}
		return runLanguageServer(true)
	case "debug":
		if !debugWithCompiler(r.argv, compileOneForDebug) {
			return fmt.Errorf("Use cherri debug FILE --edition=one")
		}
		return nil
	}
	data, err := os.ReadFile(r.path)
	if err != nil {
		return err
	}
	var tree = oneanalysis.Parse(source.NewFile(source.DocumentID(r.path), r.path, 1, string(data)))
	var artifact []byte
	issues := tree.Diagnostics
	stage := "syntax"
	var out string
	switch r.command {
	case "build", "compile", "check":
		profile := BuildProfileRelease
		for i := 0; i < len(r.argv); i++ {
			arg := r.argv[i]
			if arg == r.path || arg == r.command {
				continue
			}
			key, v, has := strings.Cut(arg, "=")
			switch key {
			case "--check", "-check", "--no-ansi", "--skip-sign", "--derive-uuids", "--json", "--release":
			case "--output", "-o", "--unsigned-output":
				if !has && i+1 < len(r.argv) {
					i++
					v = r.argv[i]
				}
				if out != "" || v == "" || !strings.HasSuffix(v, ".shortcut") {
					return fmt.Errorf("Supply one .shortcut output path.")
				}
				out = v
			case "--build-profile":
				if !has {
					return fmt.Errorf("Supply --build-profile=release or debug.")
				}
				profile, err = normalizeBuildProfile(BuildProfile(v))
				if err != nil {
					return err
				}
			default:
				return fmt.Errorf("[E_ONE_UNAVAILABLE] Unsupported One option %q. Builds are unsigned.", arg)
			}
		}
		artifact, _, issues = compileOne(tree, profile)
		stage = "backend"
		if len(issues) > 0 {
			stage = issues[0].Stage
		}
	}
	var warnings []one.Diagnostic
	if r.command == "check" && len(issues) == 0 && strings.Contains(string(data), "native") {
		warnings = oneanalysis.Check(tree).Warnings
	}
	if r.command == "check" && slices.Contains(r.argv, "--json") {
		var response = struct {
			Edition     edition.ID       `json:"edition"`
			Stage       string           `json:"stage"`
			Valid       bool             `json:"valid"`
			Diagnostics []one.Diagnostic `json:"diagnostics"`
		}{r.id, stage, len(issues) == 0, append(append([]one.Diagnostic{}, issues...), warnings...)}
		if err := json.NewEncoder(os.Stdout).Encode(response); err != nil {
			return err
		}
		if !response.Valid {
			os.Exit(1)
		}
		return nil
	}
	if len(issues) > 0 {
		for _, d := range issues {
			fmt.Fprintf(os.Stderr, "%s [%s] %s\n", d.Span, d.Code, d.Message)
		}
		return fmt.Errorf("One %s check failed", stage)
	}
	switch r.command {
	case "check":
		for _, d := range warnings {
			fmt.Fprintf(os.Stderr, "Warning [%s] %s\n", d.Code, d.Message)
		}
		fmt.Println("One check OK")
		return nil
	case "build", "compile":
		if out == "" {
			out = strings.TrimSuffix(r.path, ".cherri") + ".shortcut"
		}
		if err := atomicWriteFile(out, artifact, 0644); err != nil {
			return err
		}
		fmt.Println("Unsigned Shortcut written to", out)
		reportInstalledName(oneDeclaredName(tree), out)
		return nil
	case "format", "fmt":
		text, err := oneanalysis.Format(tree)
		if err != nil {
			return err
		}
		if slices.Contains(r.argv, "--check") {
			if text != string(data) {
				return fmt.Errorf("%s requires formatting", r.path)
			}
			return nil
		}
		if slices.Contains(r.argv, "--write") {
			path, err := filepath.EvalSymlinks(r.path)
			if err != nil {
				return err
			}
			info, err := os.Stat(path)
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("format needs a regular file")
			}
			return atomicWriteFile(path, []byte(text), info.Mode().Perm())
		}
		_, err = fmt.Print(text)
		return err
	default:
		return fmt.Errorf("[E_ONE_UNAVAILABLE] Use check, format, build or debug for One.")
	}
}

func compileOneForDebug(path string, profile BuildProfile) ([]byte, actionOrigins, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, actionOrigins{}, err
	}
	tree := oneanalysis.Parse(source.NewFile(source.DocumentID(path), path, 1, string(data)))
	if len(tree.Body) == 1 {
		if call, ok := tree.Body[0].(*one.Call); ok && len(call.Path.Parts) == 2 && call.Path.Parts[0].Text == "native" && call.Path.Parts[1].Text == "workflow" {
			return nil, actionOrigins{}, fmt.Errorf("[E_ONE_ARCHIVE] Archived workflows cannot be executed as authored One code.")
		}
	}
	plist, origins, issues := compileOne(tree, profile)
	if len(issues) > 0 {
		d := issues[0]
		return nil, origins, fmt.Errorf("%s [%s] %s", d.Span, d.Code, d.Message)
	}
	return plist, origins, nil
}
