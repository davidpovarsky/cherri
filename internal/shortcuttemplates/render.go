package shortcuttemplates

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/syntax"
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

func quote(s string) string { return syntax.QuoteStringLiteral(s) }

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
	metadata := "{}"
	if plan.Kind == "smcp-server" {
		metadata = `{ noInput: "WFWorkflowNoInputBehaviorContinue" }`
	}
	return "shortcut " + quote(title) + " " + metadata + "\n" + body, nil
}

func (r *renderer) steps(steps []Step, args *arguments) (string, error) {
	if len(steps) == 0 {
		return "", fmt.Errorf("expected at least one action")
	}
	var b strings.Builder
	var previous string
	var producer Action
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
			var v, e = renderValue(step.Args[j], p, previous, producer, args)
			if e != nil {
				return "", fmt.Errorf("%s.%s: %w", step.ID, p.Name, e)
			}
			params = append(params, p.Name+": "+v)
		}
		previous = ""
		if a.Output != "" && (args != nil && i == len(steps)-1 || i+1 < len(steps) && usesPrevious(steps[i+1])) {
			previous = r.variable()
			producer = a
			fmt.Fprintf(&b, "let %s = ", previous)
		}
		fmt.Fprintf(&b, "%s(%s)\n", a.Name, strings.Join(params, ", "))
	}
	if args != nil {
		if previous == "" {
			previous = quote("OK")
		} else if producer.Output == "number" || producer.Output == "float" {
			// The SMCP output action requires Text. Keep intermediate values numeric.
			previous += ".text"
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

func renderValue(value any, p Param, previous string, producer Action, args *arguments) (string, error) {
	switch v := value.(type) {
	case map[string]any:
		if len(v) == 1 {
			if previous != "" && v["previous"] == true {
				if producer.Output != p.Type || (p.Type == "variable" && strings.TrimSuffix(producer.SwiftType, "?") != strings.TrimSuffix(p.SwiftType, "?")) {
					return "", fmt.Errorf("previous result %s cannot supply %s", producer.SwiftType, p.SwiftType)
				}
				return previous, nil
			}
			if args == nil && v["shortcutInput"] == true {
				return "ShortcutInput", nil
			}
			if name, ok := v["argument"].(string); ok && args != nil && p.Type != "variable" {
				return args.bind(name, p.Type)
			}
		}
	case string:
		if p.Type == "text" {
			return quote(v), nil
		}
	case bool:
		if p.Type == "bool" {
			return strconv.FormatBool(v), nil
		}
	case json.Number, float64, int:
		encoded, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		if p.Type == "float" {
			if _, err := syntax.ParseDecimalLiteral(string(encoded)); err != nil {
				return "", err
			}
			return string(encoded), nil
		}
		if p.Type == "number" {
			if _, err := strconv.ParseInt(string(encoded), 10, 64); err == nil {
				return string(encoded), nil
			}
		}
	}
	if p.Type == "variable" {
		return "", fmt.Errorf("native %s needs a matching previous result or menu shortcutInput", p.SwiftType)
	}
	return "", fmt.Errorf("expected %s literal or compatible binding", p.Type)
}
