package shortcuttemplates

import (
	"encoding/json"
	"fmt"
	"strings"
)

func (r *renderer) menu(title string, options []Option, mixed bool) (string, error) {
	var b strings.Builder
	var selected string
	if mixed {
		var err error
		selected, err = r.pick(&b, options)
		if err != nil {
			return "", err
		}
	} else {
		fmt.Fprintf(&b, "menu(%s) {\n", quote(title))
	}
	var labels = map[string]bool{}
	for i, opt := range options {
		var label = strings.TrimSpace(opt.Label)
		if label == "" || opt.Name != "" || (len(opt.Options) > 0) == (len(opt.Actions) > 0) {
			return "", fmt.Errorf("option %d needs a label and either actions or nested options", i+1)
		}
		if mixed {
			fmt.Fprintf(&b, "if %s.text == %s {\n", selected, quote(rowID(i)))
		} else {
			if labels[label] || opt.Type != "" || opt.Icon != "" || opt.Description != "" {
				return "", fmt.Errorf("expected a unique native menu label without mixed metadata: %q", label)
			}
			labels[label] = true
			fmt.Fprintf(&b, "case %s {\n", quote(label))
		}
		var body string
		var err error
		if len(opt.Options) > 0 {
			body, err = r.menu(label, opt.Options, mixed)
		} else {
			body, err = r.steps(opt.Actions, nil)
		}
		if err != nil {
			return "", fmt.Errorf("%s: %w", label, err)
		}
		b.WriteString(body + "}\n")
	}
	if !mixed {
		b.WriteString("}\n")
	}
	return b.String(), nil
}

func rowID(index int) string { return fmt.Sprintf("row%d", index+1) }

func (r *renderer) pick(b *strings.Builder, options []Option) (string, error) {
	if len(options) > 80 {
		return "", fmt.Errorf("mixed menu exceeds 80 rows")
	}
	var rows []map[string]string
	for i, opt := range options {
		var row = map[string]string{"id": rowID(i), "title": strings.TrimSpace(opt.Label)}
		if opt.Type != "" {
			if opt.Type != "rich" && opt.Type != "vcard" {
				return "", fmt.Errorf("invalid mixed menu row type %q", opt.Type)
			}
			row["type"] = opt.Type
		}
		if opt.Icon != "" {
			row["icon"] = opt.Icon
		}
		if opt.Description != "" {
			row["subtitle"] = opt.Description
		}
		rows = append(rows, row)
	}
	var encoded, err = json.Marshal(rows)
	if err != nil || len(encoded) > 1000000 {
		return "", fmt.Errorf("invalid mixed menu or payload exceeds 1 MB")
	}
	const intent = "iTorahShowMixedMenuIntent"
	if r.picker == "" {
		for _, a := range Catalog() {
			if a.Intent == intent {
				r.picker = a.ID
				break
			}
		}
	}
	var a, e = r.resolve(r.picker)
	if e != nil || a.Intent != intent || a.Output == "" || len(a.Params) == 0 {
		return "", fmt.Errorf("mixed menu requires a catalog host for %s", intent)
	}
	var raw = r.variable()
	var dict = r.variable()
	var id = r.variable()
	fmt.Fprintf(b, "let %s = %s(%s: %s)\nlet %s = getDictionary(%s)\nlet %s = getValue(%s, key: \"id\")\n", raw, a.Name, a.Params[0].Name, quote(string(encoded)), dict, raw, id, dict)
	return id, nil
}
