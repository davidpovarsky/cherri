package shortcuttemplates

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type Plan struct {
	Picker  string   `json:"picker,omitempty"`
	Kind    string   `json:"kind"`
	Title   string   `json:"title"`
	Options []Option `json:"options"`
}
type Option struct {
	Label       string   `json:"label,omitempty"`
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	Actions     []Step   `json:"actions,omitempty"`
	Options     []Option `json:"options,omitempty"`
}
type Step struct {
	ID   string `json:"id"`
	Args []any  `json:"args,omitempty"`
}

type renderer struct {
	resolve func(string) (Action, error)
	picker  string
	serial  int
}

func (r *renderer) variable() string {
	r.serial++
	return fmt.Sprintf("step%d", r.serial)
}

// Cherri v2 ordinary strings do not interpolate. JSON quoting also escapes controls.
func quote(s string) string {
	var b, _ = json.Marshal(s)
	return string(b)
}

func Render(plan Plan, resolve func(string) (Action, error)) (string, error) {
	var title = strings.TrimSpace(plan.Title)
	if title == "" || len(plan.Options) == 0 || resolve == nil {
		return "", fmt.Errorf("expected a title, options and action catalog")
	}
	var r = renderer{resolve: resolve, picker: plan.Picker}
	if plan.Picker != "" && plan.Kind != "mixed-menu" {
		return "", fmt.Errorf("picker requires mixed-menu")
	}
	var body string
	var err error
	switch plan.Kind {
	case "smcp-server":
		if !strings.HasSuffix(title, " Server") {
			title += " Server"
		}
		body, err = r.server(title, plan.Options)
	case "native-menu", "mixed-menu":
		body, err = r.menu(title, plan.Options, plan.Kind == "mixed-menu")
	default:
		return "", fmt.Errorf("unknown template kind %q", plan.Kind)
	}
	if err != nil {
		return "", err
	}
	return "shortcut " + quote(title) + " {}\n" + body, nil
}

func (r *renderer) steps(steps []Step, args *arguments) (string, error) {
	if len(steps) == 0 {
		return "", fmt.Errorf("expected at least one action")
	}
	var b strings.Builder
	var previous string
	for i, step := range steps {
		var a, err = r.resolve(step.ID)
		if err != nil {
			return "", err
		}
		if len(step.Args) > len(a.Params) {
			return "", fmt.Errorf("%s: too many arguments", step.ID)
		}
		var params []string
		for j, p := range a.Params {
			if j >= len(step.Args) || step.Args[j] == nil {
				if !p.Optional {
					return "", fmt.Errorf("%s: missing %s", step.ID, p.Name)
				}
				continue
			}
			var v, e = renderValue(step.Args[j], p, previous, args)
			if e != nil {
				return "", fmt.Errorf("%s.%s: %w", step.ID, p.Name, e)
			}
			params = append(params, p.Name+": "+v)
		}
		previous = ""
		if a.Output != "" && (args != nil && i == len(steps)-1 || i+1 < len(steps) && usesPrevious(steps[i+1])) {
			previous = r.variable()
			fmt.Fprintf(&b, "let %s = ", previous)
		}
		fmt.Fprintf(&b, "%s(%s)\n", a.Name, strings.Join(params, ", "))
	}
	if args != nil {
		if previous == "" {
			previous = quote("OK")
		}
		fmt.Fprintf(&b, "output(%s)\n", previous)
	}
	return b.String(), nil
}

func usesPrevious(step Step) bool {
	for _, v := range step.Args {
		if m, ok := v.(map[string]any); ok && m["previous"] == true {
			return true
		}
	}
	return false
}

func renderValue(value any, p Param, previous string, args *arguments) (string, error) {
	switch v := value.(type) {
	case map[string]any:
		if len(v) == 1 {
			if previous != "" && v["previous"] == true {
				return previous, nil
			}
			if name, ok := v["argument"].(string); ok && args != nil {
				return args.bind(name, p.Type)
			}
		}
	case string:
		return quote(v), nil
	case bool:
		return strconv.FormatBool(v), nil
	case json.Number, float64, int:
		var encoded, err = json.Marshal(v)
		return string(encoded), err
	}
	return "", fmt.Errorf("expected a literal, an available previous result or an SMCP argument")
}
