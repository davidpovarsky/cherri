package service

import (
	"fmt"
	"sort"
	"strings"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

type oneParam struct {
	label, typ           string
	positional, optional bool
	members              []string
}
type oneSignature struct {
	aliases                   map[string]string
	operations, units         []string
	name, result, description string
	params                    []oneParam
}

func (sig oneSignature) help(active int) *SignatureHelpResult {
	h := &SignatureHelpResult{Parameters: []string{}, ActiveParameter: active}
	var docs []string
	if sig.description != "" {
		docs = append(docs, sig.description)
	}
	for _, p := range sig.params {
		part := p.label + ": " + p.typ
		if p.positional {
			part = p.typ
			role := "primary"
			if sig.name == "qty" || sig.name == "color" {
				role = "positional"
			}
			docs = append(docs, role+" "+p.label+" ("+p.typ+")")
		}
		if p.optional {
			part = "[" + part + "]"
		}
		h.Parameters = append(h.Parameters, part)
		if len(p.members) > 0 {
			docs = append(docs, p.label+" = "+strings.Join(p.members, " | "))
		}
	}
	h.Label = sig.name + "(" + strings.Join(h.Parameters, ", ") + ") -> " + sig.result
	h.Documentation = strings.Join(docs, "\n\n")
	return h
}

// OneActionDocs shares the same signature and enum spelling as the editor.
func OneActionDocs(name string) (string, error) {
	sig, ok := oneCatalogSignature(schema.DefaultRegistry(), name)
	if !ok {
		return "", fmt.Errorf("unknown One action %q", name)
	}
	h := sig.help(0)
	return strings.TrimSpace(h.Label + "\n" + h.Documentation), nil
}

func oneCatalogSignature(reg *schema.Registry, name string) (oneSignature, bool) {
	view, found := schema.DefaultOneCatalog().Lookup(name)
	if found {
		name = view.Name
	}
	sig := oneSignature{name: name}
	if labels := a.IntrinsicLabels(name); labels != nil {
		for i, label := range labels {
			sig.params = append(sig.params, oneParam{label: label, typ: "AnyContent", positional: i == 0 || name == "qty" || name == "color"})
		}
		switch name {
		case "qty":
			sig.params[0].typ, sig.params[1].typ, sig.result = "Number", "Text", "Quantity"
		case "color":
			for i := range sig.params {
				sig.params[i].typ = "Number"
			}
			sig.result = "Color"
		case "number":
			sig.params[0].typ, sig.result = "Text", "Number"
		case "Ask":
			sig.params[0].typ, sig.result = "Text", "Text | Number"
		case "require":
			sig.params[0].typ, sig.result = "T?", "T"
		case "contains", "endsWith", "beginsWith":
			sig.params[0].typ, sig.params[1].typ, sig.result = "Text", "Text", "Bool"
		case "native.action", "native.ref", "native.plist", "native.workflow":
			sig.result = "AnyContent"
		default:
			sig.result = "Bool"
		}
		return sig, true
	}
	if !found || view.Structured {
		return sig, false
	}
	act := view.Action
	sig.aliases = map[string]string{}
	for label, k := range view.LabelAliases {
		sig.aliases[label] = view.Labels[k]
	}
	sig.operations = view.Operations
	sig.result = act.OutputTypeName
	if item, _ := view.PickerItem(); item != "" {
		sig.result = item + " | List<" + item + "> with selectMultiple: true"
	}
	if view.OmitDestination != "" {
		sig.description = "Omit the destination to prompt when run."
	}
	switch act.AppleIdentifier {
	case "is.workflow.actions.text.split", "is.workflow.actions.text.match":
		sig.result = "List<Text>"
	case "is.workflow.actions.getitemfromlist":
		if name == "getFirstItem" || name == "getLastItem" || name == "getListItem" || name == "getRandomItem" {
			sig.result = "T? (T if in bounds)"
		}
	}
	if name == "output" || name == "stop" {
		sig.result = "Void"
	}
	sig.description = strings.TrimSpace(sig.description + " " + act.Docs.Description)
	if len(view.Operations) > 0 {
		sig.description = "Use adjustDate(date, add: 1, unit: .days) or adjustDate(date, subtract: qty(1, \"hr\")).\n" + sig.description
	}
	for i, p := range act.Parameters {
		param := oneParam{label: view.Labels[i], typ: p.TypeName, optional: !view.Required[i], positional: i == view.Primary}
		if view.OmitDestination != "" && param.label == "to" {
			param.optional = true
		}
		if p.RawType == "color" {
			param.typ = "Color"
		}
		if p.Label == "operation" && len(view.Operations) > 0 {
			for _, op := range view.Operations {
				sig.aliases[op] = param.label
			}
		}
		if name == "output" && param.positional {
			param.optional = false
			param.typ = "AnyContent"
		}
		if view.TextFilterKey != "" && i == view.Primary {
			param.typ = "Text | " + p.TypeName
		}
		if p.Variadic {
			param.typ = "List<" + p.TypeName + ">"
		}
		domain := p.EnumValues
		if len(domain) == 0 && p.EnumName != "" {
			domain, _ = reg.LookupEnum(p.EnumName)
		}
		param.members = oneMembers(domain, p.TypeName == "Quantity")
		if len(view.Operations) > 0 && p.Label == "unit" {
			for _, unit := range domain {
				if oneWord(unit) {
					sig.units = append(sig.units, "."+unit)
				}
			}
		}
		sig.params = append(sig.params, param)
	}
	// Primary is always written first, even if wire order differs.
	sort.SliceStable(sig.params, func(i, j int) bool { return sig.params[i].positional && !sig.params[j].positional })
	return sig, true
}

func oneMembers(domain []string, units bool) []string {
	var members []string
	counts := map[string]int{}
	for _, v := range domain {
		counts[a.EnumMember(v)]++
		if v != a.EnumMember(v) {
			counts[v]++
		}
	}
	for _, v := range domain {
		m := a.EnumMember(v)
		if units || m == "" || counts[m] != 1 || !oneWord(m) {
			q := "'" + strings.ReplaceAll(v, "'", "''") + "'"
			if units {
				q = "qty(Number, " + q + ")"
			}
			members = append(members, q)
		} else {
			members = append(members, "."+m)
		}
	}
	return members
}

func oneWord(text string) bool {
	p := s.Scan(source.NewFile("", "", 0, text))
	return len(p.Diagnostics) == 0 && len(p.Tokens) == 2 && p.Tokens[0].Text == text && p.Tokens[0].Kind != "NUM" && p.Tokens[0].Kind != "RAW"
}

func oneDeclaredSignature(f *source.File, name string, d *s.Definition) oneSignature {
	sig := oneSignature{name: name, result: "Void"}
	if d.Type != nil {
		sig.result = f.Slice(d.Type.Span)
	}
	var primary string
	if d.Descriptor != nil {
		for _, pair := range d.Descriptor.Pairs {
			if key, _ := a.Text(pair.Key); key == "primary" {
				primary, _ = a.Text(pair.Value)
			}
		}
	}
	for i, p := range d.Params {
		pos := d.Descriptor == nil && i == 0 || p.Name.Text == primary
		sig.params = append(sig.params, oneParam{label: p.Name.Text, typ: f.Slice(p.Type.Span), positional: pos, optional: p.Default != nil})
	}
	sort.SliceStable(sig.params, func(i, j int) bool { return sig.params[i].positional && !sig.params[j].positional })
	return sig
}

func oneTriggerSignature(name string) (oneSignature, bool) {
	sig := oneSignature{name: name, result: "Void"}
	for _, entry := range schema.NativeTriggerCatalog() {
		if entry.Family != name {
			continue
		}
		for _, field := range entry.Parameters {
			param := oneParam{label: field.Name, typ: "constant"}
			for _, value := range field.Choices {
				if oneWord(value) {
					param.members = append(param.members, "."+value)
				}
			}
			sig.params = append(sig.params, param)
		}
		return sig, true
	}
	return sig, false
}
