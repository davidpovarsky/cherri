package shortcutmerge

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
)

func only(m dict, keys ...string) bool {
	for k := range m {
		if !slices.Contains(keys, k) {
			return false
		}
	}
	return true
}

func integer(v any) int {
	switch v.(type) {
	case int, int32, int64, uint, uint32, uint64:
		if n, err := strconv.Atoi(fmt.Sprint(v)); err == nil {
			return n
		}
	}
	return -1
}

// A name and an identifier often coexist. Cherri generates placeholder
// identifiers. Never resolve a missing or dynamic name by guessing an ID.
func target(fields dict) (string, error) {
	var w = obj(fields["WFWorkflow"])
	if fields["isSelf"] == true || w["isSelf"] == true {
		return "", errors.New("recursive Run Self is not linkable")
	}
	for _, flag := range []any{fields["isSelf"], w["isSelf"]} {
		if flag != nil && flag != false {
			return "", errors.New("ambiguous Run Self option")
		}
	}
	var name string
	for _, v := range []any{fields["WFWorkflowName"], w["workflowName"]} {
		if v == nil {
			continue
		}
		var s = str(v)
		if token := obj(v); token["WFSerializationType"] == "WFTextTokenString" && only(token, "Value", "WFSerializationType") {
			var val = obj(token["Value"])
			if only(val, "string", "attachmentsByRange") && empty(val["attachmentsByRange"]) {
				s = str(val["string"])
			}
		}
		if key(s) == "" || strings.ContainsRune(s, '\ufffc') {
			return "", errors.New("dynamic Run Shortcut name")
		}
		if name != "" && name != s {
			return "", errors.New("conflicting Run Shortcut names")
		}
		name = s
	}
	if name == "" || fields["WFWorkflow"] != nil && (w == nil || w["WFSerializationType"] != nil || w["Type"] != nil) {
		return "", errors.New("dynamic or missing Run Shortcut name")
	}
	return name, nil
}

func (m *module) checkCall(i int, a dict, child *module) error {
	var f = obj(a[params])
	if len(m.slots[i]) > 0 {
		return errors.New("import question targets a replaced call")
	}
	if !only(f, "WFWorkflow", "WFWorkflowName", "UUID", "CustomOutputName", "WFInput", "isSelf") ||
		!only(obj(f["WFWorkflow"]), "workflowName", "workflowIdentifier", "isSelf") {
		return errors.New("cannot replace a call with unknown run options")
	}
	if v, exists := f["WFInput"]; exists {
		if !acceptsText(child.Root) {
			return errors.New("child input types exclude text")
		}
		if _, ok := v.(string); ok {
			return nil
		}
		var ref = obj(obj(v)["Value"])
		j, exists := m.producers[str(ref["OutputUUID"])]
		// A conditional producer may not run. Only a guaranteed scalar Text can
		// travel through a text envelope without changing absence, type or count.
		if obj(v)["WFSerializationType"] != "WFTextTokenAttachment" || ref["Type"] != "ActionOutput" ||
			!only(ref, "Type", "OutputUUID", "OutputName") || !only(obj(v), "Value", "WFSerializationType") ||
			!exists || j >= i || obj(m.body[j])[identifier] != text {
			return errors.New("unproved call input; use literal text or an unconditional Text result for self-call, not files, images, lists or dynamic types")
		}
		var producer = obj(obj(m.body[j])[params])["WFTextActionText"]
		if _, literal := producer.(string); !literal && obj(producer)["WFSerializationType"] != "WFTextTokenString" {
			return errors.New("Text producer does not guarantee a scalar value")
		}
		for _, raw := range m.body[:j] {
			if obj(obj(raw)[params])[group] != nil {
				return errors.New("cannot prove Text input dominates the call across control flow")
			}
		}
	}
	return nil
}

var loopName = regexp.MustCompile(`^Repeat (Item|Index)(?: ([0-9]+))?$`)

func (m *module) validate() error {
	if m.body == nil {
		return errors.New("missing workflow action array")
	}
	for _, k := range []string{questions, inputs, outputs, "WFWorkflowTriggers"} {
		if _, exists := m.Root[k]; exists && list(m.Root[k]) == nil {
			return errors.New("invalid workflow header array")
		}
	}
	for _, k := range []string{inputs, outputs} {
		for _, v := range list(m.Root[k]) {
			if str(v) == "" {
				return errors.New("invalid content class")
			}
		}
	}
	for _, v := range list(m.Root[questions]) {
		var q = obj(v)
		var i = integer(q["ActionIndex"])
		var field = str(q["ParameterKey"])
		if i < 0 || i >= len(m.body) || field == "" {
			return errors.New("invalid import question ActionIndex or ParameterKey")
		}
		switch field {
		case "UUID", group, "WFControlFlowMode", "WFWorkflow", "WFWorkflowName", "isSelf":
			return errors.New("import question changes identity or control flow")
		}
		for _, prev := range m.slots[i] {
			if prev["ParameterKey"] == field {
				return errors.New("duplicate import question slot")
			}
		}
		m.slots[i] = append(m.slots[i], q)
	}
	type block struct {
		id, kind string
		items    []any
		cases    int
		hasElse  bool
	}
	var stack []block
	var groups = map[string]bool{}
	var seen = map[string]bool{}
	var defined = map[string]bool{}
	var loops int
	var each []bool
	for i, raw := range m.body {
		var a = obj(raw)
		var kind = str(a[identifier])
		var f = obj(a[params])
		if kind == "" || a[params] != nil && f == nil {
			return fmt.Errorf("invalid action %d", i+1)
		}
		if token := obj(f["WFTextActionText"]); token["WFSerializationType"] == "WFTextTokenString" && obj(token["Value"]) == nil {
			return errors.New("malformed text token")
		}
		if v, present := f["UUID"]; present {
			var id = str(v)
			if key(id) == "" || seen[key(id)] {
				return fmt.Errorf("invalid or duplicate UUID at action %d", i+1)
			}
			seen[key(id)] = true
			m.producers[id] = i
		}
		var g = str(f[group])
		var repeat = kind == prefix+"repeat.each" || kind == prefix+"repeat.count"
		var control = repeat || kind == condition || kind == menu
		if len(stack) > 0 {
			var top = stack[len(stack)-1]
			if top.kind == menu && top.cases == 0 && (g != top.id || integer(f["WFControlFlowMode"]) != 1) {
				return fmt.Errorf("menu must start with a case at action %d", i+1)
			}
		}
		if control || f[group] != nil || f["WFControlFlowMode"] != nil {
			if !control || key(g) == "" {
				return fmt.Errorf("unknown or incomplete control group at action %d", i+1)
			}
			switch integer(f["WFControlFlowMode"]) {
			case 0:
				if seen[key(g)] {
					return fmt.Errorf("duplicate GroupingIdentifier at action %d", i+1)
				}
				groups[g] = true
				seen[key(g)] = true
				var items = list(f["WFMenuItems"])
				if kind == menu && f["WFMenuItems"] != nil && items == nil {
					return fmt.Errorf("invalid menu items at action %d", i+1)
				}
				stack = append(stack, block{id: g, kind: kind, items: items})
			case 1, 2:
				if len(stack) == 0 || stack[len(stack)-1].id != g || stack[len(stack)-1].kind != kind {
					return fmt.Errorf("mismatched GroupingIdentifier at action %d", i+1)
				}
				var top = &stack[len(stack)-1]
				if integer(f["WFControlFlowMode"]) == 2 {
					if kind == menu && top.items != nil && top.cases != len(top.items) {
						return fmt.Errorf("menu item count does not match cases at action %d", i+1)
					}
					stack = stack[:len(stack)-1]
					if repeat {
						loops--
						each = each[:loops]
					}
				} else if repeat {
					return errors.New("invalid repeat branch")
				} else if kind == menu {
					if top.cases < len(top.items) {
						var item = top.items[top.cases]
						if obj(item)["WFValue"] != nil {
							item = obj(item)["WFValue"]
						}
						var title, plain = item.(string)
						if actual, ok := f["WFMenuItemTitle"].(string); plain && ok && title != actual {
							return fmt.Errorf("menu title does not match case at action %d", i+1)
						}
					}
					top.cases++
				} else if top.hasElse {
					return fmt.Errorf("branch after unconditional Else at action %d", i+1)
				} else {
					top.hasElse = f["WFCondition"] == nil && f["WFConditions"] == nil
				}
			default:
				return fmt.Errorf("invalid control mode at action %d", i+1)
			}
		}
		var check = func(d dict) error {
			if v, ok := d["OutputUUID"]; ok || d["Type"] == "ActionOutput" {
				if j, found := m.producers[str(v)]; !found || j >= i {
					return errors.New("dangling or forward OutputUUID")
				}
			}
			if v, ok := d[group]; ok && !groups[str(v)] {
				return errors.New("unresolved GroupingIdentifier")
			}
			if d["Type"] == "ExtensionInput" {
				m.readsInput = true
			}
			if d["Type"] == "Input" || d["Type"] == "ShortcutInput" {
				return errors.New("unsupported implicit input reference")
			}
			if d["Type"] == "Variable" && d["VariableName"] != nil {
				var name = str(d["VariableName"])
				if matches := loopName.FindStringSubmatch(name); matches != nil {
					var level = 1
					if matches[2] != "" {
						level, _ = strconv.Atoi(matches[2])
					}
					if level < 1 || level > loops || matches[1] == "Item" && !each[level-1] {
						return errors.New("Repeat Item or Index outside local loop depth")
					}
				} else if !defined[name] {
					m.detail.EarlyRead = true
				}
			}
			// Older Set Variable actions put serialization metadata next to WFInput.
			// Only validate a token payload when the document supplies one.
			if d["WFSerializationType"] == "WFTextTokenAttachment" && d["Value"] != nil && obj(d["Value"]) == nil {
				return errors.New("malformed text attachment")
			}
			if d["WFSerializationType"] == "WFTextTokenString" && d["Value"] != nil {
				var val = obj(d["Value"])
				if _, ok := val["string"].(string); !ok {
					return errors.New("malformed text token string")
				}
				if val["attachmentsByRange"] == nil && strings.ContainsRune(str(val["string"]), '\ufffc') {
					return errors.New("missing text attachment")
				}
			}
			if _, ok := d["attachmentsByRange"]; ok {
				return ranges(d)
			}
			return nil
		}
		if err := walk(a, check); err != nil {
			return fmt.Errorf("action %d: %w", i+1, err)
		}
		for _, q := range m.slots[i] {
			if err := walk(q, check); err != nil {
				return fmt.Errorf("import question at action %d: %w", i+1, err)
			}
		}
		if kind == prefix+"setvariable" && len(stack) == 0 {
			defined[str(f["WFVariableName"])] = true
		}
		if repeat && integer(f["WFControlFlowMode"]) == 0 {
			loops++
			each = append(each, kind == prefix+"repeat.each")
		}
	}
	if len(stack) != 0 {
		return errors.New("unclosed control group")
	}
	for k, v := range m.Root {
		if k == actions || k == questions {
			continue
		}
		if err := walk(v, func(d dict) error {
			if d["OutputUUID"] != nil || d[group] != nil {
				return errors.New("header contains an action reference that cannot be moved")
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

func walk(v any, visit func(dict) error) error {
	switch x := v.(type) {
	case dict:
		if visit != nil {
			if err := visit(x); err != nil {
				return err
			}
		}
		for k, item := range x {
			var next = visit
			if k == "AppIntentDescriptor" {
				next = nil // Still reject nulls, but app-owned keys are not linker references.
			}
			if err := walk(item, next); err != nil {
				return err
			}
		}
	case []any:
		for _, item := range x {
			if err := walk(item, visit); err != nil {
				return err
			}
		}
	case nil:
		return errors.New("null is not a plist value")
	}
	return nil
}

var rangeKey = regexp.MustCompile(`^\{([0-9]+), *1\}$`)

func ranges(d dict) error {
	var chars = utf16.Encode([]rune(str(d["string"])))
	var refs = obj(d["attachmentsByRange"])
	if refs == nil {
		return errors.New("invalid attachmentsByRange")
	}
	for k, v := range refs {
		var match = rangeKey.FindStringSubmatch(k)
		if match == nil {
			return errors.New("invalid attachment range")
		}
		var pos, err = strconv.Atoi(match[1])
		if err != nil || pos >= len(chars) || chars[pos] != 0xfffc || obj(v) == nil {
			return errors.New("attachment is not at its UTF-16 placeholder")
		}
		chars[pos] = 0
	}
	if slices.Contains(chars, 0xfffc) {
		return errors.New("missing text attachment")
	}
	return nil
}
