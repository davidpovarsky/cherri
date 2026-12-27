package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/electrikmilk/cherri/internal/shortcutcompare"
)

// The authored sources rule out raw actions and user bindings in the private namespaces.
// Changes to either source require reviewing the emitted action positions again.
func scopedDateParity(legacy, migrated, leftPath, rightPath string) bool {
	digest := func(s string) string {
		return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ReplaceAll(s, "\r\n", "\n"))))
	}
	if digest(legacy) != "96d3b359fa731a0e10c7be7752e4d2fe9d85ab7dbf0270ead53feef5d60e760e" ||
		digest(migrated) != "06573688a690f2f0f042e3d766469498c8fa0efeaf61410acf367cb929b7777b" {
		return false
	}
	left, err := shortcutcompare.LoadShortcutDocument(leftPath)
	if err != nil {
		return false
	}
	right, err := shortcutcompare.LoadShortcutDocument(rightPath)
	return err == nil && scopedDateGraph(left, true) && scopedDateGraph(right, false) &&
		shortcutcompare.CompareDocumentsNormalized(left, right).Equal
}

// Work only on freshly decoded copies. Keep the complete workflow and compare all
// actions, including the forwarding action, after proving the single indirect read.
func scopedDateGraph(doc map[string]any, legacy bool) bool {
	actions, _ := doc["WFWorkflowActions"].([]any)
	if len(actions) != 414 {
		return false
	}
	params := func(index int, kind string) map[string]any {
		action, _ := actions[index].(map[string]any)
		if action["WFWorkflowActionIdentifier"] != "is.workflow.actions."+kind {
			return nil
		}
		p, _ := action["WFWorkflowActionParameters"].(map[string]any)
		return p
	}
	binding := func(index int) string {
		name, _ := params(index, "setvariable")["WFVariableName"].(string)
		return name
	}
	input := binding(13)
	event := strings.TrimSuffix(binding(146), "previous")
	if !regexp.MustCompile(`^__cherri_block_[A-Fa-f0-9]{32}_input$`).MatchString(input) ||
		!regexp.MustCompile(`^__cherri_debug_export_[A-Fa-f0-9]{32}_event_$`).MatchString(event) ||
		binding(146) != event+"previous" || binding(148) != event+"errors" ||
		binding(158) != event+"valid" || binding(263) != event+"layout" {
		return false
	}
	snapshot, forward, read := params(16, "getvariable"), params(26, "getvariable"), params(34, "getvariable")
	id, _ := snapshot["UUID"].(string)
	alias, _ := forward["UUID"].(string)
	if id == "" || alias == "" || id == alias || params(17, "gettimebetweendates") == nil {
		return false
	}
	token := func(value map[string]any) map[string]any {
		return map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": value}
	}
	if !reflect.DeepEqual(snapshot["WFVariable"], token(map[string]any{"Type": "CurrentDate"})) {
		return false
	}
	from := map[string]any{"Type": "ActionOutput", "OutputUUID": id}
	target := id
	if legacy {
		name := strings.TrimSuffix(input, "input") + "snapshot"
		if len(forward) != 3 || snapshot["CustomOutputName"] != name || forward["CustomOutputName"] != "captured" {
			return false
		}
		from["OutputName"], target = name, alias
	} else if len(forward) != 2 || snapshot["CustomOutputName"] != "captured" {
		return false
	}
	if len(snapshot) != 3 || len(read) != 2 || !reflect.DeepEqual(forward["WFVariable"], token(from)) ||
		!reflect.DeepEqual(read["WFVariable"], token(map[string]any{"Type": "ActionOutput", "OutputUUID": target, "OutputName": "captured"})) {
		return false
	}
	read["WFVariable"] = token(map[string]any{"Type": "ActionOutput", "OutputUUID": id, "OutputName": "captured"})

	names := map[string]string{input: "block.input"}
	for _, role := range []string{"previous", "errors", "valid", "layout"} {
		names[event+role] = "export." + role
	}
	// Require every expected write and read, including repeated writes in export branches.
	uses := map[string]int{}
	producers := map[string]bool{}
	for _, raw := range actions {
		action, _ := raw.(map[string]any)
		p, _ := action["WFWorkflowActionParameters"].(map[string]any)
		if uuid, declared := p["UUID"]; declared {
			key, _ := uuid.(string)
			if key == "" || producers[key] {
				return false
			}
			producers[key] = true
		}
		if action["WFWorkflowActionIdentifier"] == "is.workflow.actions.setvariable" {
			variable, _ := p["WFVariableName"].(string)
			if name, ok := names[variable]; ok {
				uses[name]++
				p["WFVariableName"] = name
			}
		}
		for _, value := range p {
			attachment, _ := value.(map[string]any)
			node, _ := attachment["Value"].(map[string]any)
			if attachment["WFSerializationType"] == "WFTextTokenAttachment" && node["Type"] == "Variable" {
				variable, _ := node["VariableName"].(string)
				if name, ok := names[variable]; ok {
					uses[name]++
					node["VariableName"] = name
				}
			}
		}
	}
	return reflect.DeepEqual(uses, map[string]int{
		"block.input": 2, "export.previous": 4, "export.errors": 5, "export.valid": 24, "export.layout": 22,
	})
}
