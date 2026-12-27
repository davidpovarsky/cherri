/*
 * Copyright (c) Cherri
 */

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/electrikmilk/args-parser"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/client"
	"github.com/go-git/go-git/v5/plumbing/transport/file"
)

var currentTest string

func TestCherri(t *testing.T) {
	if !args.Using("skip-sign") {
		if !darwin {
			t.Skip("local shortcut signing is only supported on macOS; use TestCherriNoSign on other platforms")
		}
		if os.Getenv("CI") != "" {
			t.Skip("shortcuts signing is not supported in headless CI without keychain credentials; use TestCherriNoSign")
		}
	}
	args.Args["no-ansi"] = ""
	args.Args["comments"] = ""
	defer delete(args.Args, "comments")
	var files, err = os.ReadDir("tests")
	if err != nil {
		fmt.Println(ansi("FAILED: unable to read tests directory", red))
		panic(err)
	}
	// Fresh-process baseline per invocation (repeated runs via -count>N must
	// not inherit enumerations/definitions from a previous iteration);
	// fixtures then accumulate definitions among themselves as before.
	resetParser()
	loadStandardActions()
	for _, file := range files {
		if !strings.Contains(file.Name(), ".cherri") || file.Name() == "decomp-expected.cherri" || file.Name() == "decomp-me.cherri" {
			continue
		}
		currentTest = fmt.Sprintf("tests/%s", file.Name())
		os.Args[1] = currentTest
		fmt.Println(ansi(currentTest, underline, bold))

		compile()

		fmt.Println(ansi("✅  PASSED", green, bold))
		fmt.Print("\n")

		// Scratch-state-only reset: fixtures may rely on standard-action
		// definitions accumulated by earlier fixtures, matching the
		// documented order-dependence caveat; isolation-sensitive suites
		// use resetParser() (full baseline) instead.
		resetCompilerState()
		loadStandardActions()

		if signFailed {
			fmt.Println(ansi("Using remote service HubSign", cyan, bold))
			for i := 5; i > 0; i-- {
				fmt.Print(ansi(fmt.Sprintf("Respectfully waiting %d second(s) between tests...\r", i), cyan))
				time.Sleep(1 * time.Second)
			}
			fmt.Print("\n")
		}
	}

	runCanonicalV2CompilerFixtures(t)
}

func TestCherriNoSign(t *testing.T) {
	args.Args["skip-sign"] = ""
	TestCherri(t)
}

// Go-git uses its own transport registry instead of Git's url.insteadOf.
type packageFixtureTransport struct {
	transport.Transport
	repo string
}

func (f packageFixtureTransport) NewUploadPackSession(ep *transport.Endpoint, auth transport.AuthMethod) (transport.UploadPackSession, error) {
	if ep.String() != "https://github.com/electrikmilk/cherri-package-example.git" {
		return nil, fmt.Errorf("unexpected package URL: %s", ep)
	}
	return f.Transport.NewUploadPackSession(&transport.Endpoint{Protocol: "file", Path: f.repo}, auth)
}

func TestPackages(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required for the local package clone fixture")
	}
	// Keep the package manifest, clone and trust decision out of the user's project and home.
	oldDir, oldPath, oldTrusted, oldPackage := internalDirectoryPath, trustedPackagesPlistPath, trusted, currentPkg
	defer func() {
		internalDirectoryPath, trustedPackagesPlistPath, trusted, currentPkg = oldDir, oldPath, oldTrusted, oldPackage
	}()
	internalDirectoryPath = t.TempDir()
	trustedPackagesPlistPath = filepath.Join(internalDirectoryPath, "trusted.plist")
	trusted = trustedPackages{}
	args.Args["no-ansi"] = ""
	repo := t.TempDir()
	t.Chdir(repo)
	args.Args["init"] = "@electrikmilk/package-example"
	initPackage()
	if err := os.WriteFile("main.cherri", []byte("show(1)\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, command := range [][]string{{"init", "-q"}, {"add", "main.cherri", "info.plist"}, {"-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", "Local package"}} {
		if out, err := exec.Command("git", command...).CombinedOutput(); err != nil {
			t.Fatalf("create local package: %s: %v", out, err)
		}
	}
	t.Chdir(t.TempDir())
	previous := client.Protocols["https"]
	client.InstallProtocol("https", packageFixtureTransport{Transport: file.DefaultClient, repo: repo})
	defer client.InstallProtocol("https", previous)

	args.Args["init"] = "@electrikmilk/package-test"
	initPackage()
	delete(args.Args, "init")

	args.Args["install"] = "https://github.com/electrikmilk/package-example"
	input := []byte("y")
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	_, err = w.Write(input)
	if err != nil {
		t.Error(err)
	}
	err = w.Close()
	if err != nil {
		panic(err)
	}

	// Restore stdin right after the test.
	defer func(v *os.File) { os.Stdin = v }(os.Stdin)
	os.Stdin = r

	addPackage()
	installed := filepath.Join("packages", "@electrikmilk", "package-example")
	if data, err := os.ReadFile(filepath.Join(installed, "main.cherri")); err != nil || string(data) != "show(1)\n" {
		t.Fatalf("package clone content %q: %v", data, err)
	}
	fmt.Println("You entered:", string(input))
	delete(args.Args, "install")

	listPackage()

	listPackages()

	args.Args["remove"] = "@electrikmilk/package-example"
	removePackage()
	delete(args.Args, "remove")
	if _, err := os.Stat(installed); !os.IsNotExist(err) {
		t.Fatalf("package directory not removed: %v", err)
	}
	if pkg, ok := loadPackage("info.plist"); !ok || len(pkg.Packages) != 0 {
		t.Fatal("dependency still listed after removal")
	}
}

func TestDecomp(t *testing.T) {
	resetParser()
	defer resetParser()

	tempCherri := filepath.Join(t.TempDir(), "decomp-me.cherri")
	args.Args["output"] = tempCherri
	defer delete(args.Args, "output")

	fmt.Println("Decompiling...")
	args.Args["import"] = "tests/decomp-me.plist"
	decompile(importShortcut(args.Value("import")))

	fmt.Println("Comparing to expected...")
	var bytes, readErr = os.ReadFile("tests/decomp-expected.cherri")
	handle(readErr)

	if code.String() != string(bytes) {
		fmt.Println(ansi("Does not match expected!", red, bold))
		t.Fail()
		return
	}
	fmt.Print(ansi("✅  PASSED", green, bold) + "\n\n")
}

// TestRoundTrip decompiles compiler-generated plists to verify the full compile→decompile
// pipeline. The _unsigned.shortcut files are produced by TestCherriNoSign; individual
// sub-tests skip gracefully when the file is absent rather than failing.
//
// Run independently:
//
//	go test -run TestCherriNoSign && go test -run TestRoundTrip
func TestRoundTrip(t *testing.T) {
	args.Args["no-ansi"] = ""

	// Chosen because their plist structures are within the decompiler's action handlers.
	var candidates = []string{
		"tests/math_unsigned.shortcut",
		"tests/numbers_unsigned.shortcut",
		"tests/repeats_unsigned.shortcut",
		"tests/conditionals_unsigned.shortcut",
		"tests/dictionary_unsigned.shortcut",
		"tests/variables_unsigned.shortcut",
	}

	for _, plistPath := range candidates {
		t.Run(plistPath, func(t *testing.T) {
			defer resetParser()

			if _, statErr := os.Stat(plistPath); os.IsNotExist(statErr) {
				t.Skipf("compile output absent — run TestCherriNoSign first: %s", plistPath)
			}

			// Direct decompiler output to a temporary directory so no .cherri
			// files land in tests/, which would be picked up and compiled by
			// TestCherriNoSign. os.DevNull is not a writable file path on Windows.
			var decompOutput = filepath.Join(t.TempDir(), "decompiled.cherri")
			args.Args["output"] = decompOutput
			args.Args["import"] = plistPath
			decompile(importShortcut(args.Value("import")))
			delete(args.Args, "output")

			if code.Len() == 0 {
				t.Errorf("decompile of %s produced empty output", plistPath)
			}
		})
	}
}

func TestActionIdentifiers(t *testing.T) {
	args.Args["no-ansi"] = ""
	args.Args["skip-sign"] = ""
	delete(args.Args, "comments")
	resetParser()
	loadStandardActions()

	currentTest = "tests/zz-action-identifiers.cherri"
	os.Args[1] = currentTest

	compile()

	var expected = []string{
		"is.workflow.actions.shortid",
		"is.workflow.actions.two.parts",
		"is.workflow.actions.text.match.getgroup",
		"notion.id.CreatePageIntent",
		"com.apple.facetime.facetime",
	}

	var actual []string
	for _, a := range shortcut.WFWorkflowActions {
		actual = append(actual, a.WFWorkflowActionIdentifier)
	}

	if len(actual) != len(expected) {
		t.Fatalf("Expected %d actions, got %d: %v", len(expected), len(actual), actual)
	}

	for i, ident := range expected {
		if actual[i] != ident {
			t.Errorf("Action %d: got %q, want %q", i, actual[i], ident)
		}
	}

	resetParser()
}

func TestCapitalizeEmptyString(t *testing.T) {
	if got := capitalize(""); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestDecompileTextPartsKeepsEmptyCustomSeparator(t *testing.T) {
	defer resetParser()
	var arguments = decompTextParts(&ShortcutAction{
		WFWorkflowActionParameters: map[string]any{
			"text":                  "items",
			"WFTextSeparator":       "Custom",
			"WFTextCustomSeparator": "",
		},
	})

	if len(arguments) != 2 || arguments[1] != `""` {
		t.Fatalf("expected empty custom separator argument, got %#v", arguments)
	}
}

func TestSanitizeIdentifierWhitespaceOnly(t *testing.T) {
	identifier := " "
	sanitizeIdentifier(&identifier)

	if identifier != "" {
		t.Fatalf("expected sanitized identifier to be empty, got %q", identifier)
	}
}

func compile() {
	defer func() {
		if recover() != nil {
			panicDebug(nil)
		}
	}()

	// Retained upstream source fixtures use the legacy reference compiler adapter
	filePath = fileArg()
	if filePath != "" {
		filename = checkFile(filePath)
		handleFile()
		initParse()
		generateShortcut()
		createShortcut()
	}
}

func resetParser() {
	resetCompilerStateFully()
}
