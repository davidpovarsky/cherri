/*
 * Copyright (c) Cherri Language v2.0
 */

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/electrikmilk/args-parser"
	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/lsp"
	"github.com/electrikmilk/cherri/internal/language/migrate"
	"github.com/electrikmilk/cherri/internal/language/protocol"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/service"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func init() {
	args.Register(args.Argument{
		Name:        "require-authored-workflow",
		Description: "Reject imported native workflow provenance before finalizing a V2 compilation.",
	})
	args.Register(args.Argument{
		Name:        "capabilities-json",
		Description: "Print language v2.0 capabilities and schema metadata as JSON.",
	})
	args.Register(args.Argument{
		Name:         "action-schema-json",
		Description:  "Print action schema definition as JSON.",
		ExpectsValue: true,
	})
	args.Register(args.Argument{
		Name:         "check",
		Description:  "Analyze a Cherri v2 source file without compiling or signing.",
		ExpectsValue: true,
	})
	args.Register(args.Argument{
		Name:        "json",
		Description: "Output results in JSON format.",
	})
	args.Register(args.Argument{
		Name:         "format",
		Description:  "Format a Cherri v2 source file.",
		ExpectsValue: true,
	})
	args.Register(args.Argument{
		Name:        "write",
		Description: "Write formatted output back to file in-place.",
	})
}

// HandleLanguageV2CLI processes v2 CLI commands. Returns true if handled.
func HandleLanguageV2CLI() bool {
	if handleEditVerificationCLI() || handleDebugCLI() {
		return true
	}
	// 0. compile <file> [--output <out>] [--skip-sign]
	if len(os.Args) > 1 && os.Args[1] == "compile" {
		var compPath string
		var outPath string
		skipSign := false
		for i := 2; i < len(os.Args); i++ {
			arg := os.Args[i]
			if strings.HasPrefix(arg, "--output=") {
				outPath = strings.TrimPrefix(arg, "--output=")
			} else if arg == "-o" || arg == "--output" {
				if i+1 < len(os.Args) {
					outPath = os.Args[i+1]
					i++
				}
			} else if arg == "--skip-sign" {
				skipSign = true
			} else if arg == "--hubsign" {
				skipSign = false
			} else if strings.HasPrefix(arg, "--signing-server=") || arg == "--signing-server" {
				skipSign = false
				if arg == "--signing-server" && i+1 < len(os.Args) {
					if args.Args == nil {
						args.Args = make(map[string]string)
					}
					args.Args["signing-server"] = os.Args[i+1]
					i++
				} else if strings.HasPrefix(arg, "--signing-server=") {
					if args.Args == nil {
						args.Args = make(map[string]string)
					}
					args.Args["signing-server"] = strings.TrimPrefix(arg, "--signing-server=")
				}
			} else if !strings.HasPrefix(arg, "-") && compPath == "" {
				compPath = arg
			}
		}
		if compPath == "" {
			fmt.Fprintf(os.Stderr, "Usage: cherri compile <file.cherri> [--mode=legacy|v2] [--legacy] [--output <path>] [--skip-sign] [--hubsign]\n")
			os.Exit(1)
		}
		if !darwin && !args.Using("hubsign") && !args.Using("signing-server") {
			skipSign = true
		}
		mode, modeErr := compileLanguageModeFromArgs()
		if modeErr != nil {
			fmt.Fprintf(os.Stderr, "Compilation error: %v\n", modeErr)
			os.Exit(1)
		}
		if mode == "legacy" {
			if args.Args == nil {
				args.Args = make(map[string]string)
			}
			if outPath != "" {
				args.Args["output"] = outPath
			}
			if skipSign {
				args.Args["skip-sign"] = ""
			} else {
				delete(args.Args, "skip-sign")
			}
			compileLegacyCLIFile(compPath)
			return true
		}
		if err := CompileFileV2(compPath, outPath, skipSign); err != nil {
			fmt.Fprintf(os.Stderr, "Compilation error: %v\n", err)
			os.Exit(1)
		}
		return true
	}

	// 0a. sign <unsigned.shortcut> --output <signed.shortcut> [--hubsign] [--signing-server <url>] [--source-file <file.cherri>] [--compiler-sha <sha>] [--manifest-out <provenance.json>]
	if len(os.Args) > 1 && os.Args[1] == "sign" {
		var unsignedPath string
		var outPath string
		var sourcePath string
		var compilerSHA string
		var manifestOutPath string
		var customServerURL string
		for i := 2; i < len(os.Args); i++ {
			arg := os.Args[i]
			if strings.HasPrefix(arg, "--output=") {
				outPath = strings.TrimPrefix(arg, "--output=")
			} else if arg == "-o" || arg == "--output" {
				if i+1 < len(os.Args) {
					outPath = os.Args[i+1]
					i++
				}
			} else if strings.HasPrefix(arg, "--source-file=") {
				sourcePath = strings.TrimPrefix(arg, "--source-file=")
			} else if arg == "--source-file" && i+1 < len(os.Args) {
				sourcePath = os.Args[i+1]
				i++
			} else if strings.HasPrefix(arg, "--compiler-sha=") {
				compilerSHA = strings.TrimPrefix(arg, "--compiler-sha=")
			} else if arg == "--compiler-sha" && i+1 < len(os.Args) {
				compilerSHA = os.Args[i+1]
				i++
			} else if strings.HasPrefix(arg, "--manifest-out=") {
				manifestOutPath = strings.TrimPrefix(arg, "--manifest-out=")
			} else if arg == "--manifest-out" && i+1 < len(os.Args) {
				manifestOutPath = os.Args[i+1]
				i++
			} else if strings.HasPrefix(arg, "--signing-server=") {
				customServerURL = strings.TrimPrefix(arg, "--signing-server=")
			} else if arg == "--signing-server" && i+1 < len(os.Args) {
				customServerURL = os.Args[i+1]
				i++
			} else if !strings.HasPrefix(arg, "-") && unsignedPath == "" {
				unsignedPath = arg
			}
		}
		if unsignedPath == "" || outPath == "" {
			fmt.Fprintf(os.Stderr, "Usage: cherri sign <unsigned.shortcut> --output=<signed.shortcut> [--hubsign] [--signing-server=<url>] [--source-file=<file.cherri>] [--compiler-sha=<sha>] [--manifest-out=<provenance.json>]\n")
			os.Exit(1)
		}
		var svc *SigningService
		if strings.TrimSpace(customServerURL) != "" {
			svc = &SigningService{
				name: "Custom Signing Server",
				url:  strings.TrimSpace(customServerURL),
			}
		}
		manifest, err := SignUnsignedShortcutFileWithProvenance(unsignedPath, outPath, sourcePath, compilerSHA, svc)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Signing error: %v\n", err)
			os.Exit(1)
		}
		if content, readErr := os.ReadFile(sourcePath); readErr == nil {
			reportInstalledName(declaredShortcutName(sourcePath, string(content)), outPath)
		}
		if manifestOutPath != "" {
			mb, mErr := json.MarshalIndent(manifest, "", "  ")
			if mErr != nil {
				fmt.Fprintf(os.Stderr, "Marshal signing manifest error: %v\n", mErr)
				os.Exit(1)
			}
			if wErr := os.WriteFile(manifestOutPath, mb, 0644); wErr != nil {
				fmt.Fprintf(os.Stderr, "Write signing manifest error: %v\n", wErr)
				os.Exit(1)
			}
		}
		return true
	}

	// 0b. import <file> [--output <out>] [--unsigned]
	if len(os.Args) > 1 && os.Args[1] == "import" {
		if err := runImportCommand("v2", os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return true
	}

	// 0c. migrate <file> [--write] [--check]
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		var migPath string
		writeFlag := false
		checkFlag := false
		for i := 2; i < len(os.Args); i++ {
			arg := os.Args[i]
			if arg == "--write" || arg == "-w" {
				writeFlag = true
			} else if arg == "--check" || arg == "-c" {
				checkFlag = true
			} else if !strings.HasPrefix(arg, "-") && migPath == "" {
				migPath = arg
			}
		}
		if migPath == "" {
			fmt.Fprintf(os.Stderr, "Usage: cherri migrate <file.cherri> [--write] [--check]\n")
			os.Exit(1)
		}
		content, err := os.ReadFile(migPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", migPath, err)
			os.Exit(1)
		}
		migrated, diags, err := migrate.MigrateSourceWithDiagnosticsAtPath(string(content), migPath)
		if err != nil {
			for _, d := range diags {
				fmt.Fprintf(os.Stderr, "Migration error: %s\n", d)
			}
			fmt.Fprintf(os.Stderr, "Migration failed: %v\n", err)
			os.Exit(1)
		}
		if checkFlag {
			file := source.NewFile(source.DocumentID(migPath), migPath, 1, migrated)
			p := syntax.NewParser(file)
			_ = p.ParseProgram()
			if len(p.Errors()) > 0 {
				fmt.Fprintf(os.Stderr, "Migration check failed for %s: %v\n", migPath, p.Errors())
				os.Exit(1)
			}
			fmt.Printf("File %s can be migrated cleanly.\n", migPath)
			return true
		}
		if writeFlag {
			if err := atomicWriteFile(migPath, []byte(migrated), 0644); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", migPath, err)
				os.Exit(1)
			}
			fmt.Printf("Migrated and updated %s successfully.\n", migPath)
			return true
		}
		fmt.Print(migrated)
		return true
	}

	// 1. --capabilities-json
	if args.Using("capabilities-json") {
		caps := protocol.BuildCapabilities(schema.DefaultRegistry())
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(caps)
		return true
	}

	// 1b. --action-schema-json[=actionName]
	if args.Using("action-schema-json") || (len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "--action-schema-json")) {
		actName := args.Value("action-schema-json")
		if actName == "" {
			for _, arg := range os.Args {
				if strings.HasPrefix(arg, "--action-schema-json=") {
					actName = strings.TrimPrefix(arg, "--action-schema-json=")
				}
			}
		}
		reg := schema.DefaultRegistry()
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if actName != "" {
			act, ok := reg.LookupAction(actName)
			if !ok {
				fmt.Fprintf(os.Stderr, "Error: action %q not found in schema\n", actName)
				os.Exit(1)
			}
			_ = enc.Encode(act)
		} else {
			_ = enc.Encode(reg.AllActions())
		}
		return true
	}

	// 2. check <file> [--json]
	isCheck := (len(os.Args) > 1 && os.Args[1] == "check") || (args.Using("check") && args.Value("check") != "")
	var checkPath string
	if len(os.Args) > 1 && os.Args[1] == "check" {
		for i := 2; i < len(os.Args); i++ {
			if !strings.HasPrefix(os.Args[i], "-") {
				checkPath = os.Args[i]
				break
			}
		}
	} else if args.Using("check") {
		checkPath = args.Value("check")
	}

	if isCheck && checkPath != "" {
		content, err := os.ReadFile(checkPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file %s: %v\n", checkPath, err)
			os.Exit(1)
		}

		svc := service.NewService(schema.DefaultRegistry())
		uri := "file:///" + checkPath
		svc.OpenDocument(uri, 1, string(content))
		diags, fp := svc.Analyze(uri)

		hasErrors := false
		for _, d := range diags {
			if d.Severity == analysis.SeverityError {
				hasErrors = true
				break
			}
		}

		isJSON := args.Using("json")
		if isJSON {
			var wireDiags []protocol.DiagnosticItem
			for _, d := range diags {
				wireDiags = append(wireDiags, protocol.ToDiagnosticItem(d))
			}
			resp := protocol.AnalyzeResponse{
				URI:               uri,
				Version:           1,
				LanguageVersion:   schema.LanguageVersion,
				SchemaFingerprint: fp,
				Diagnostics:       wireDiags,
				Valid:             !hasErrors,
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(resp)
		} else {
			if len(diags) == 0 {
				fmt.Printf("File %s is valid Cherri v2.0.\n", checkPath)
			} else {
				for _, d := range diags {
					fmt.Println(d.String())
				}
			}
		}

		if hasErrors {
			os.Exit(1)
		}
		return true
	}

	// 3. format / fmt <file> [--write] [--check]
	isFormat := (len(os.Args) > 1 && (os.Args[1] == "format" || os.Args[1] == "fmt")) || (args.Using("format") && args.Value("format") != "")
	var fmtPath string
	if len(os.Args) > 1 && (os.Args[1] == "format" || os.Args[1] == "fmt") {
		for i := 2; i < len(os.Args); i++ {
			if !strings.HasPrefix(os.Args[i], "-") {
				fmtPath = os.Args[i]
				break
			}
		}
	} else if args.Using("format") {
		fmtPath = args.Value("format")
	}

	if isFormat && fmtPath != "" {
		content, err := os.ReadFile(fmtPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file %s: %v\n", fmtPath, err)
			os.Exit(1)
		}

		file := source.NewFile(source.DocumentID(fmtPath), fmtPath, 1, string(content))
		parser := syntax.NewParser(file)
		prog := parser.ParseProgram()
		if len(parser.Errors()) > 0 {
			fmt.Fprintf(os.Stderr, "Cannot format file with syntax errors: %s\n", parser.Errors()[0])
			os.Exit(1)
		}

		formatted := syntax.Format(prog)
		isCheckFmt := false
		for _, a := range os.Args {
			if a == "--check" {
				isCheckFmt = true
				break
			}
		}
		if isCheckFmt {
			if string(content) != formatted {
				fmt.Fprintf(os.Stderr, "File %s requires formatting\n", fmtPath)
				os.Exit(1)
			}
			return true
		}

		isWrite := args.Using("write") || strings.Contains(strings.Join(os.Args, " "), "--write")
		if isWrite {
			if err := os.WriteFile(fmtPath, []byte(formatted), 0644); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing formatted file: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Formatted %s\n", fmtPath)
		} else {
			fmt.Print(formatted)
		}
		return true
	}

	// 4. lsp
	if len(os.Args) > 1 && os.Args[1] == "lsp" {
		if err := runLanguageServer(false); err != nil {
			fmt.Fprintf(os.Stderr, "LSP server error: %v\n", err)
			os.Exit(1)
		}
		return true
	}

	return false
}

func runLanguageServer(forceOne bool) error {
	srv := lsp.NewServer(os.Stdin, os.Stdout, schema.DefaultRegistry())
	srv.ConfigureOne(forceOne, func(tree *one.Program) []one.Diagnostic {
		_, _, issues := compileOne(tree, BuildProfileRelease)
		return issues
	})
	return srv.Run()
}

func atomicWriteFile(filePath string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(filePath)
	tmpFile, err := os.CreateTemp(dir, "cherri-atomic-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		if tmpPath != "" {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to write data: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to sync data: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temporary file: %w", err)
	}
	if err := os.Chmod(tmpPath, perm); err != nil {
		return fmt.Errorf("failed to set permissions: %w", err)
	}
	if err := os.Rename(tmpPath, filePath); err != nil {
		return fmt.Errorf("failed to atomically rename %s to %s: %w", tmpPath, filePath, err)
	}
	tmpPath = ""
	return nil
}

func runImportCommand(selected string, argv []string) error {
	var importPath string
	var outPath string
	var planJSONPath string
	var exact bool
	mode := selected
	fidelity := "lossless"
	if selected == "one" {
		fidelity = "semantic"
	}
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		if strings.HasPrefix(arg, "--output=") {
			outPath = strings.TrimPrefix(arg, "--output=")
		} else if arg == "-o" || arg == "--output" {
			if i+1 < len(argv) {
				outPath = argv[i+1]
				i++
			}
		} else if arg == "--exact" {
			exact = true
		} else if arg == "--plan-json" {
			if i+1 < len(argv) {
				planJSONPath = argv[i+1]
				i++
			}
		} else if strings.HasPrefix(arg, "--plan-json=") {
			planJSONPath = strings.TrimPrefix(arg, "--plan-json=")
		} else if arg == "--legacy" {
			mode = "legacy"
		} else if arg == "--mode" {
			if i+1 < len(argv) {
				mode = argv[i+1]
				i++
			}
		} else if strings.HasPrefix(arg, "--mode=") {
			mode = strings.TrimPrefix(arg, "--mode=")
		} else if arg == "--fidelity" || arg == "--import-fidelity" {
			if i+1 < len(argv) {
				fidelity = argv[i+1]
				i++
			}
		} else if strings.HasPrefix(arg, "--fidelity=") {
			fidelity = strings.TrimPrefix(arg, "--fidelity=")
		} else if strings.HasPrefix(arg, "--import-fidelity=") {
			fidelity = strings.TrimPrefix(arg, "--import-fidelity=")
		} else if !strings.HasPrefix(arg, "-") && importPath == "" {
			importPath = arg
		}
	}
	if importPath == "" {
		fmt.Fprintf(os.Stderr, "Usage: cherri import <file.shortcut> [--output <path>] [--mode legacy|v2 | --edition=one] [--exact] [--fidelity lossless|hybrid|semantic]\n")
		os.Exit(1)
	}
	if mode != selected && selected == "one" || mode == "one" && selected != "one" {
		return fmt.Errorf("select One with --edition=one only")
	}
	res, err := ExecuteImportPipeline(ImportOptions{
		Exact:      exact,
		InputPath:  importPath,
		OutputPath: outPath,
		Mode:       mode,
		Fidelity:   fidelity,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "import error: %v\n", err)
		os.Exit(1)
	}
	if mode == "one" {
		if len(res.Differences) == 0 {
			fmt.Println("identical")
		} else {
			fmt.Printf("identical in meaning with %d listed differences (%s)\n", len(res.Differences), strings.Join(res.Differences, ", "))
		}
	}
	if planJSONPath != "" && res != nil && res.Plan != nil {
		pb, mErr := json.MarshalIndent(res.Plan, "", "  ")
		if mErr != nil {
			fmt.Fprintf(os.Stderr, "marshal plan json: %v\n", mErr)
			os.Exit(1)
		}
		if wErr := os.WriteFile(planJSONPath, pb, 0644); wErr != nil {
			fmt.Fprintf(os.Stderr, "write plan json: %v\n", wErr)
			os.Exit(1)
		}
	}
	return nil
}
