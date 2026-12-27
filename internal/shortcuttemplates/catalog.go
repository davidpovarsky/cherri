package shortcuttemplates

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
)

// Action describes a concrete App Intent binding. Kit entries identify the
// actual host used for qualification, not a promise of universal installation.
type Action struct {
	AppName                 string  `json:"appName,omitempty"`
	TeamIdentifier          string  `json:"teamIdentifier,omitempty"`
	RequiresAppInstallation *bool   `json:"requiresAppInstallation,omitempty"`
	ID                      string  `json:"id"`
	Name                    string  `json:"name"`
	Import                  string  `json:"import,omitempty"`
	Output                  string  `json:"output,omitempty"`
	SwiftType               string  `json:"swiftType,omitempty"`
	Host                    string  `json:"host"`
	Bundle                  string  `json:"bundle"`
	Intent                  string  `json:"intent"`
	Identifier              string  `json:"identifier"`
	Source                  string  `json:"source"`
	Params                  []Param `json:"params"`
	LabOnly                 bool    `json:"labOnly,omitempty"`
}

type Param struct {
	Bindings  []string `json:"bindings"`
	Name      string   `json:"name"`
	Key       string   `json:"key"`
	Type      string   `json:"type"`
	SwiftType string   `json:"swiftType"`
	Optional  bool     `json:"optional"`
}

//go:embed catalog.json
var catalogJSON []byte

var bindings = func() []Action {
	var actions []Action
	if err := json.Unmarshal(catalogJSON, &actions); err != nil {
		panic(err)
	}
	return actions
}()

func copyAction(a Action) Action {
	if a.RequiresAppInstallation != nil {
		required := *a.RequiresAppInstallation
		a.RequiresAppInstallation = &required
	}
	a.Params = slices.Clone(a.Params)
	for i := range a.Params {
		p := &a.Params[i]
		if p.Type == "variable" {
			p.Bindings = []string{"previous", "shortcutInput"}
		} else {
			p.Bindings = []string{"previous", "shortcutInput", "literal", "argument"}
		}
	}
	return a
}

// Catalog returns independent copies so callers can safely customize a plan.
func Catalog() []Action {
	out := slices.Clone(bindings)
	for i := range out {
		out[i] = copyAction(out[i])
	}
	return out
}

// Resolve looks up the stable host-qualified ID, retaining the exact input order.
func Resolve(id string) (Action, error) {
	for _, a := range bindings {
		if a.ID == id {
			return copyAction(a), nil
		}
	}
	return Action{}, fmt.Errorf("unknown iTorah action %q", id)
}
