package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/electrikmilk/cherri/internal/shortcuttemplates"
)

// Register before canonical, CLI and mobile sessions snapshot the builtins.
// The template resolver and compiler both consume the same verified records.
func registerITorahActions() {
	for _, a := range shortcuttemplates.Catalog() {
		if _, exists := actions[a.Name]; exists {
			panic("duplicate iTorah action: " + a.Name)
		}
		appName := a.AppName
		if appName == "" {
			appName = a.Host
		}
		def := &actionDefinition{
			builtin:            true,
			doc:                selfDoc{title: a.Intent, category: "itorah", subcategory: a.Host},
			appIdentifier:      a.Bundle,
			identifier:         a.Intent,
			overrideIdentifier: a.Identifier,
			appIntent:          appIntent{name: appName, bundleIdentifier: a.Bundle, appIntentIdentifier: a.Intent, teamIdentifier: a.TeamIdentifier, requiresAppInstallation: a.RequiresAppInstallation},
			outputType:         tokenType(a.Output),
		}
		if len(a.Params) != 0 {
			def.parameters = make([]parameterDefinition, 0, len(a.Params))
		}
		for _, p := range a.Params {
			def.parameters = append(def.parameters, parameterDefinition{
				name: p.Name, key: p.Key, validType: tokenType(p.Type), optional: p.Optional,
			})
		}
		actions[a.Name] = def
	}
}

func writeShortcutTemplate(value string, out io.Writer) error {
	switch value {
	case "list":
		return json.NewEncoder(out).Encode(shortcuttemplates.Catalog())
	case "":
		return fmt.Errorf("expected list, a JSON plan path or - for stdin")
	case "-":
		return renderShortcutTemplate(os.Stdin, out)
	}
	f, err := os.Open(value)
	if err != nil {
		return err
	}
	defer f.Close()
	return renderShortcutTemplate(f, out)
}

func renderShortcutTemplate(in io.Reader, out io.Writer) error {
	d := json.NewDecoder(in)
	d.DisallowUnknownFields()
	d.UseNumber()
	var plan shortcuttemplates.Plan
	if err := d.Decode(&plan); err != nil {
		return err
	}
	if err := d.Decode(new(json.RawMessage)); err != io.EOF {
		return fmt.Errorf("expected exactly one JSON plan")
	}
	source, err := shortcuttemplates.Render(plan, shortcuttemplates.Resolve)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, source)
	return err
}
