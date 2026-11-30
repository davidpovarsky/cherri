package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

type naturalTriggerDeclaration struct {
	family string
	args   map[string]any
}

// The complete ordered list is promoted atomically. An unrepresentable row
// keeps the original header on the separate hybrid/lossless path, so a partial
// natural list can never overwrite unknown trigger data or change row order.
func decodeNaturalTriggerDeclarations(header map[string]any) ([]naturalTriggerDeclaration, error) {
	var raw, present = header["WFWorkflowTriggers"]
	if !present {
		return nil, nil
	}
	var rows, ok = raw.([]any)
	if !ok {
		return nil, fmt.Errorf("trigger metadata is not an array")
	}
	var declarations = make([]naturalTriggerDeclaration, 0, len(rows))
	var identities = make([]string, 0, len(rows))
	for index, rawRow := range rows {
		var row, rowOK = rawRow.(map[string]any)
		if !rowOK {
			return nil, fmt.Errorf("trigger %d is not a dictionary", index)
		}
		for key := range row {
			switch key {
			case "WFTriggerIdentifier", "WFTriggerSerializedParameters", "WFTriggerUUID", "WFTriggerMinimumClientVersion":
			default:
				return nil, fmt.Errorf("trigger %d has unsupported metadata", index)
			}
		}
		var identifier, identifierOK = row["WFTriggerIdentifier"].(string)
		var params, paramsOK = row["WFTriggerSerializedParameters"].(map[string]any)
		if !identifierOK || !paramsOK {
			return nil, fmt.Errorf("trigger %d has invalid identifier or parameters", index)
		}
		var family, args, err = schema.DecodeNativeTrigger(identifier, params)
		if err != nil {
			return nil, fmt.Errorf("trigger %d: %w", index, err)
		}
		args["uuid"] = row["WFTriggerUUID"]
		var identity, identityOK = row["WFTriggerUUID"].(string)
		if !identityOK {
			return nil, fmt.Errorf("trigger %d has an unsupported identity", index)
		}
		identities = append(identities, identity)
		var minimum = schema.NativeTriggerMinimumClientVersion(params)
		var nativeMinimum, hasMinimum = row["WFTriggerMinimumClientVersion"]
		if hasMinimum != (minimum != "") || (hasMinimum && nativeMinimum != minimum) {
			return nil, fmt.Errorf("trigger %d has an unrepresentable minimum client version", index)
		}
		declarations = append(declarations, naturalTriggerDeclaration{family: family, args: args})
	}
	if err := schema.ValidateNativeTriggerIdentities(identities); err != nil {
		return nil, err
	}
	return declarations, nil
}

func renderNaturalTriggerDeclarations(declarations []naturalTriggerDeclaration, legacy bool) (string, error) {
	if len(declarations) == 0 {
		return "", nil
	}
	var out strings.Builder
	for _, declaration := range declarations {
		var literal, err = json.Marshal(declaration.args)
		if err != nil {
			return "", fmt.Errorf("encode natural trigger arguments: %w", err)
		}
		out.WriteString("#trigger ")
		out.WriteString(declaration.family)
		out.WriteByte(' ')
		out.Write(literal)
		out.WriteByte('\n')
	}
	if legacy {
		return out.String(), nil
	}
	return MigrateSemanticLegacySourceToV2Strict(out.String())
}

func semanticNativeTriggerSource(header map[string]any) (string, error) {
	var declarations, err = decodeNaturalTriggerDeclarations(header)
	if err != nil {
		return "", fmt.Errorf("natural trigger import: %w; use hybrid or lossless fidelity to preserve unsupported trigger data", err)
	}
	return renderNaturalTriggerDeclarations(declarations, true)
}

// Both renderers and the planner's line map use the same preamble. Natural
// trigger rows are absent from the exact header and emitted through the shared
// compiler, making later source edits authoritative over the original values.
func hybridWorkflowPreamble(doc *NativeShortcutDocument, plan *HybridImportPlan, legacy bool) (string, error) {
	var header = headerWithImportProvenanceWithSymbols(doc.Header, doc.Actions, effectiveSymbolsForPlan(plan))
	var declarations, decodeErr = decodeNaturalTriggerDeclarations(doc.Header)
	var triggerSource string
	if decodeErr == nil && len(declarations) != 0 {
		var err error
		triggerSource, err = renderNaturalTriggerDeclarations(declarations, legacy)
		if err != nil {
			return "", err
		}
		delete(header, "WFWorkflowTriggers")
	}
	var headerLiteral, err = encodePlistValueToLiteral(header)
	if err != nil {
		return "", fmt.Errorf("encode workflow header: %w", err)
	}
	var out strings.Builder
	if legacy {
		out.WriteString("#workflowheader ")
		out.WriteString(formatCherriDoubleQuotedString(headerLiteral))
		out.WriteByte('\n')
	} else {
		out.WriteString("native.workflow(native.plist(")
		out.WriteString(formatCherriDoubleQuotedString(headerLiteral))
		out.WriteString("), exact: true)\n")
	}
	out.WriteString(triggerSource)
	return out.String(), nil
}
