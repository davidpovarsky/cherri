package shortcuttemplates

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var toolName = regexp.MustCompile("^[A-Za-z0-9_.-]{1,128}$")

type arguments struct {
	r          *renderer
	properties map[string]map[string]string
	required   []string
	bindings   map[string]string
}

func (a *arguments) bind(name, kind string) (string, error) {
	if !toolName.MatchString(name) {
		return "", fmt.Errorf("invalid argument name %q", name)
	}
	var schemaType = map[string]string{"text": "string", "string": "string", "number": "integer", "integer": "integer", "float": "number", "bool": "boolean", "boolean": "boolean", "dictionary": "object", "array": "array"}[kind]
	if schemaType == "" {
		return "", fmt.Errorf("cannot advertise argument of type %q", kind)
	}
	if v, ok := a.bindings[name]; ok {
		if a.properties[name]["type"] != schemaType {
			return "", fmt.Errorf("conflicting types for %q", name)
		}
		return v, nil
	}
	a.properties[name] = map[string]string{"type": schemaType}
	a.required = append(a.required, name)
	a.bindings[name] = a.r.variable()
	return a.bindings[name], nil
}

func (r *renderer) server(title string, options []Option) (string, error) {
	if utf8.RuneCountInString(title) > 120 || len(options) > 250 {
		return "", fmt.Errorf("SMCP server exceeds 120 characters or 250 tools")
	}
	var seen = map[string]bool{}
	var defs []map[string]any
	var branches strings.Builder
	for _, opt := range options {
		if !toolName.MatchString(opt.Name) || seen[strings.ToLower(opt.Name)] || len(opt.Options) > 0 || opt.Type != "" || opt.Icon != "" || opt.Label != "" {
			return "", fmt.Errorf("expected a unique SMCP tool name and actions, got %q", opt.Name)
		}
		seen[strings.ToLower(opt.Name)] = true
		var args = arguments{r: r, properties: map[string]map[string]string{}, bindings: map[string]string{}, required: []string{}}
		var body, err = r.steps(opt.Actions, &args)
		if err != nil {
			return "", fmt.Errorf("%s: %w", opt.Name, err)
		}
		var description = opt.Description
		if strings.TrimSpace(description) == "" {
			description = opt.Name
		}
		var schema = map[string]any{"type": "object", "properties": args.properties, "required": args.required}
		defs = append(defs, map[string]any{"name": opt.Name, "description": description, "inputSchema": schema})
		fmt.Fprintf(&branches, "if toolName.text == %s {\n", quote(opt.Name))
		if len(args.required) > 0 {
			var dict = r.variable()
			fmt.Fprintf(&branches, "let %s = getDictionary(toolArgs)\n", dict)
			for _, name := range args.required {
				var v = args.bindings[name]
				fmt.Fprintf(&branches, "let %s = getValue(%s, key: %s)\nif !%s {\noutput(%s)\n}\n", v, dict, quote(name), v, quote("Missing argument: "+name))
			}
		}
		branches.WriteString(body + "}\n")
	}
	var encoded, err = json.Marshal(defs)
	if err != nil || len(encoded) > 92160 {
		return "", fmt.Errorf("invalid SMCP definitions or payload exceeds 92160 bytes")
	}
	// The bridge passes functionCall directly, not the enclosing sync job.
	return "if !ShortcutInput {\noutput(" + quote(string(encoded)) + ")\n}\n" +
		"let request = getDictionary(ShortcutInput)\n" +
		"let toolName = getValue(request, key: \"name\")\n" +
		"let toolArgs = getValue(request, key: \"args\")\n" +
		branches.String() + "output(\"Unknown SMCP tool\")\n", nil
}
