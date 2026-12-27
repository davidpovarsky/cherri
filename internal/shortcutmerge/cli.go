package shortcutmerge

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const usage = `cherri merge menu|embed|insert [flags] [Name=]FILE ...
cherri merge compare [--json] A B
  menu uses input order and titles. embed and insert take the main first.
  insert --at start|end|after "exact comment"   run modules in order, no input
  --if has-input|no-input|input-is=TEXT        guard the inserted batch
  compare reports actions only in A/B, changed and moved, ignoring ID renames.
  --allow-shared-input NAME  repeat per module. Required for every SELF-CALL.
  --name NAME       installed shortcut name (default Merged)
  --output FILE     new unsigned file (default NAME.shortcut)
  --edition v2|one|legacy   compiler for local .cherri files
  --check           analyze and measure without writing any files
  --json            print the report as JSON
Builds also write FILE.txt and FILE.json. Existing files are never replaced.
Use unsigned XML, binary plist or JSON. Review external calls and privacy.
Menu entries stop on shared input by default. Forged SELF-CALL input can
bypass the menu or guard. Keep the installed name and check permissions inside.
`

type Loader func(path, edition string, data []byte) (map[string]any, error)

// CLI keeps compiler-specific loading in the executable. No signing, opening
// or network service is involved.
func CLI(argv []string, load Loader, stdout, stderr io.Writer) int {
	if len(argv) == 0 || argv[0] == "--help" || argv[0] == "-h" {
		fmt.Fprint(stdout, usage)
		return 0
	}
	var fs = flag.NewFlagSet("merge", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var name = fs.String("name", "Merged", "")
	var out = fs.String("output", "", "")
	var edition = fs.String("edition", "v2", "")
	var check = fs.Bool("check", false, "")
	var at = fs.String("at", "", "")
	var guard = fs.String("if", "", "")
	var shared []string
	fs.Func("allow-shared-input", "", func(name string) error {
		shared = append(shared, name)
		return nil
	})
	var machine = fs.Bool("json", false, "")
	if err := fs.Parse(argv[1:]); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprint(stdout, usage)
			return 0
		}
		fmt.Fprint(stderr, usage)
		return 2
	}
	var marker string
	if *at == "after" && fs.NArg() > 0 {
		marker = fs.Arg(0)
		// The marker is the second argument of --at after. Continue parsing
		// options on either side of it, stopping at the first input file.
		if err := fs.Parse(fs.Args()[1:]); err != nil || *at != "after" {
			fmt.Fprint(stderr, usage)
			return 2
		}
	}
	var req = Request{AllowSharedInput: shared, Mode: argv[0], Name: *name, Insert: Insertion{At: *at, If: *guard, Marker: marker}}
	var files = fs.Args()
	var report = Report{Mode: req.Mode, Name: redact(*name)}
	var data []byte
	if req.Mode != "menu" && req.Mode != "embed" && req.Mode != "insert" && req.Mode != "compare" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	if req.Mode == "compare" && (len(shared) != 0 || *at != "" || *guard != "" || *out != "" || len(files) != 2) {
		report.Error = "compare requires exactly two inputs and no placement or output"
	}
	if *at == "after" && len(files) < 2 {
		report.Error = "--at after requires comment text, a main and at least one module"
	}
	if *out == "" {
		if filepath.Base(*name) != *name {
			report.Error = "supply --output for a name containing a path separator"
		}
		*out = *name + ".shortcut"
	}
	var remaining int64 = 64 << 20
	for i, arg := range files {
		if report.Error != "" {
			break
		}
		var label, path, explicit = strings.Cut(arg, "=")
		if !explicit {
			path = arg
			label = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		}
		var info, statErr = os.Stat(path)
		if statErr != nil || !info.Mode().IsRegular() || info.Size() > remaining {
			report.Error = fmt.Sprintf("input %d must be a readable regular file within the 64 MiB batch limit", i+1)
			break
		}
		var file, err = os.Open(path)
		if err != nil {
			report.Error = fmt.Sprintf("input %d cannot be read", i+1)
			break
		}
		var raw, readErr = io.ReadAll(io.LimitReader(file, remaining+1))
		file.Close()
		if readErr != nil || int64(len(raw)) > remaining {
			report.Error = fmt.Sprintf("input %d cannot be read within the 64 MiB batch limit", i+1)
			break
		}
		remaining -= int64(len(raw))
		if strings.HasPrefix(string(raw[:min(len(raw), 4)]), "AEA1") {
			report.Error = fmt.Sprintf("input %d is signed; supply an unsigned shortcut", i+1)
			break
		}
		var root, loadErr = load(path, *edition, raw)
		if loadErr != nil {
			report.Error = fmt.Sprintf("input %d: invalid unsigned document; check XML, binary plist or JSON", i+1)
			if strings.HasSuffix(path, ".cherri") {
				report.Error = fmt.Sprintf("input %d: source compilation failed; check the edition and compile alone", i+1)
			}
			break
		}
		if !explicit && req.Mode != "menu" && str(root["WFWorkflowName"]) != "" {
			label = str(root["WFWorkflowName"])
		}
		req.Inputs = append(req.Inputs, Input{Name: label, Root: root, Bytes: len(raw)})
	}
	if report.Error == "" && req.Mode == "compare" {
		var c, err = Compare(req.Inputs[0].Root, req.Inputs[1].Root)
		if err == nil {
			if *machine {
				_ = json.NewEncoder(stdout).Encode(c)
			} else {
				fmt.Fprint(stdout, c.String())
			}
			return 0
		}
		report.Error = err.Error()
	}
	if report.Error == "" {
		data, report, _ = Merge(req)
	}
	if !*check && report.Error == "" {
		if err := save(*out, data, report); err != nil {
			report.Error = err.Error()
		}
	}
	if *machine {
		_ = json.NewEncoder(stdout).Encode(report)
	} else {
		fmt.Fprint(stdout, report.String())
	}
	if report.Error != "" {
		return 1
	}
	return 0
}

func save(path string, data []byte, r Report) error {
	var encoded, _ = json.MarshalIndent(r, "", "  ")
	var created []string
	for _, file := range []struct {
		path string
		data []byte
	}{{path + ".txt", []byte(r.String())}, {path + ".json", append(encoded, '\n')}, {path, data}} {
		var f, err = os.OpenFile(file.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err == nil {
			created = append(created, file.path)
			_, err = f.Write(file.data)
			if e := f.Close(); err == nil {
				err = e
			}
		}
		if err != nil {
			for _, s := range created {
				os.Remove(s)
			}
			return errors.New("cannot create new shortcut and reports; check for existing files and directory permissions")
		}
	}
	return nil
}
