package main

import (
	"fmt"

	"github.com/electrikmilk/cherri/internal/language/lower"
	"github.com/electrikmilk/cherri/internal/language/service"
)

const functionPreviewSourceMapVersion = 3

// This optional field is emitted only for version-three function-body entries.
// It grants exact parameter provenance, never structural-edit permission.
type previewSourceFunctionOwner struct {
	Name             string `json:"name"`
	DeclarationStart int    `json:"declarationStart"`
	DeclarationEnd   int    `json:"declarationEnd"`
}

type functionPreviewCallRange struct {
	start int
	end   int
}

func finalizeFunctionPreviewSourceMap(mapping previewSourceMap, candidates []previewSourceCandidate, owners *lower.FunctionVisualSourceOwners) previewSourceMap {
	var counts = make(map[functionPreviewCallRange]int)
	var functions = make(map[functionPreviewCallRange]previewSourceFunctionOwner)
	for _, candidate := range candidates {
		var span = candidate.callSpan
		var key = functionPreviewCallRange{span.Start.ByteOffset, span.End.ByteOffset}
		counts[key]++
		if owner, ok := owners.Owner(span); ok {
			functions[key] = previewSourceFunctionOwner{
				Name: owner.Name, DeclarationStart: owner.DeclarationSpan.Start.ByteOffset,
				DeclarationEnd: owner.DeclarationSpan.End.ByteOffset,
			}
		}
	}
	var entries = make([]previewSourceEntry, 0, len(mapping.Entries))
	for _, entry := range mapping.Entries {
		var key = functionPreviewCallRange{entry.CallStart, entry.CallEnd}
		// A call that produced more than one candidate is not a unique edit target,
		// even if a later emitter/filter left only one surviving native entry.
		if counts[key] != 1 {
			continue
		}
		if function, ok := functions[key]; ok {
			var owner = function
			entry.Function = &owner
		}
		entries = append(entries, entry)
	}
	mapping.Version = functionPreviewSourceMapVersion
	mapping.Entries = entries
	mapping.IntegritySHA256 = previewMapIntegrity(mapping)
	return mapping
}

func validateFunctionPreviewSourceEntries(mapping previewSourceMap, content string) error {
	var seen = make(map[functionPreviewCallRange]bool)
	for _, entry := range mapping.Entries {
		var key = functionPreviewCallRange{entry.CallStart, entry.CallEnd}
		if seen[key] {
			return fmt.Errorf("native preview contains repeated source emission; function arguments are read-only")
		}
		seen[key] = true
		if owner := entry.Function; owner != nil {
			if owner.Name == "" || owner.DeclarationStart < 0 || owner.DeclarationEnd > len(content) ||
				owner.DeclarationStart >= owner.DeclarationEnd ||
				entry.CallStart < owner.DeclarationStart || entry.CallEnd > owner.DeclarationEnd {
				return fmt.Errorf("native preview function owner is invalid; source preserved")
			}
		}
	}
	return nil
}

func applyFunctionPreviewSourceArgument(svc *service.Service, content string, entry previewSourceEntry, parameter previewSourceParameter, expression string) (string, error) {
	var owner *service.VisualSourceFunctionOwner
	if entry.Function != nil {
		owner = &service.VisualSourceFunctionOwner{Name: entry.Function.Name,
			DeclarationStart: entry.Function.DeclarationStart, DeclarationEnd: entry.Function.DeclarationEnd}
	}
	return svc.ApplyFunctionVisualSourceArgument(content, entry.CallStart, entry.CallEnd,
		parameter.ArgumentStart, parameter.ArgumentEnd, expression, owner)
}
