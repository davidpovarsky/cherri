package shortcutcompare

import (
	"encoding/hex"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// compareCompiledGeneratedLabelsNormalized adds a source-qualified fallback for two
// generated display labels. It never folds an unrecognized graph: after aligning
// these labels the complete typed documents and the existing normalized
// comparison must both agree. In particular, the numeric-list witness is not
// weakened when a compiler emits a heterogeneous append sequence.
func compareCompiledGeneratedLabelsNormalized(a, b map[string]any, sourceA, sourceB string) *ComparisonResult {
	result := CompareDocumentsNormalized(a, b)
	if result.Equal || !generatedLabelSource(sourceA) || !generatedLabelSource(sourceB) {
		return result
	}
	left, right := deepCloneMap(a), deepCloneMap(b)
	pairs, okay := pairGeneratedLabelProducers(left, right)
	if !okay {
		return result
	}
	for _, pair := range pairs {
		if pair.inline {
			pair.a["CustomOutputName"] = pair.b["CustomOutputName"]
		}
	}
	if !alignGeneratedReferences(left["WFWorkflowActions"], right["WFWorkflowActions"], pairs, sourceA, sourceB) {
		return result
	}
	for _, pair := range pairs {
		if pair.inline && pair.references == 0 {
			return result
		}
	}
	if !CompareDocumentsStrict(left, right).Equal {
		return result
	}
	if normalized := CompareDocumentsNormalized(left, right); normalized.Equal {
		return normalized
	}
	return result
}

// CompareCompiledFilesNormalized preserves the original compiler artifacts and
// requires the complete original and migrated source strings from the caller.
func CompareCompiledFilesNormalized(pathA, pathB, sourceA, sourceB string) (*ComparisonResult, error) {
	a, err := LoadShortcutDocument(pathA)
	if err != nil {
		return nil, err
	}
	b, err := LoadShortcutDocument(pathB)
	if err != nil {
		return nil, err
	}
	return CompareCompiledDocumentsNormalized(a, b, sourceA, sourceB), nil
}

const generatedInlinePrefix = "__cherri_inline_"

// The compiler reserves these fresh names only after checking the complete
// source (legacyInlineNameTaken). Use its canonical lexer for both dialects,
// reject authored reserved names, and decline files whose complete source or
// native parameter provenance is unavailable. Escaped native labels cannot
// bypass this check because the native/raw call itself is rejected.
func generatedLabelSource(text string) bool {
	if strings.TrimSpace(text) == "" || strings.Contains(text, generatedInlinePrefix) {
		return false
	}
	lexer := syntax.NewLexer(source.NewFile("", "parity-source", 0, text))
	for {
		token := lexer.NextToken()
		switch token.Type {
		case syntax.TokenEOF:
			return true
		case syntax.TokenError, syntax.TokenDirective, syntax.TokenImport, syntax.TokenAction:
			return false
		case syntax.TokenIdent:
			if token.Text == "native" || token.Text == "rawAction" {
				return false
			}
		}
	}
}

type generatedLabelProducer struct {
	a, b       map[string]any
	idA, idB   string
	labelA     string
	labelB     string
	inline     bool
	references int
}

// Pair the entire action sequence, not only whichever producers happen to be
// referenced. Missing, duplicate, moved or differently identified producers
// cannot justify a generated-label substitution.
func pairGeneratedLabelProducers(a, b map[string]any) (map[string]*generatedLabelProducer, bool) {
	actionsA, okayA := a["WFWorkflowActions"].([]any)
	actionsB, okayB := b["WFWorkflowActions"].([]any)
	if !okayA || !okayB || len(actionsA) == 0 || len(actionsA) != len(actionsB) {
		return nil, false
	}
	pairs := map[string]*generatedLabelProducer{}
	seenB := map[string]bool{}
	for index, rawA := range actionsA {
		actionA, okayA := rawA.(map[string]any)
		actionB, okayB := actionsB[index].(map[string]any)
		if !okayA || !okayB {
			return nil, false
		}
		identifier, okay := actionA["WFWorkflowActionIdentifier"].(string)
		if !okay || identifier == "" || actionB["WFWorkflowActionIdentifier"] != identifier {
			return nil, false
		}
		rawParamsA, presentA := actionA["WFWorkflowActionParameters"]
		rawParamsB, presentB := actionB["WFWorkflowActionParameters"]
		if !presentA || !presentB {
			if presentA != presentB {
				return nil, false
			}
			// Two parameterless native actions remain absent on both sides.
			// Do not insert an empty map or collapse a present null/map.
			continue
		}
		paramsA, okayA := rawParamsA.(map[string]any)
		paramsB, okayB := rawParamsB.(map[string]any)
		if !okayA || !okayB {
			return nil, false
		}
		rawIDA, declaredA := paramsA["UUID"]
		rawIDB, declaredB := paramsB["UUID"]
		if declaredA != declaredB {
			return nil, false
		}
		if !declaredA {
			continue
		}
		idA, okayA := rawIDA.(string)
		idB, okayB := rawIDB.(string)
		if !okayA || !okayB || idA == "" || idB == "" || pairs[idA] != nil || seenB[idB] {
			return nil, false
		}
		pair := &generatedLabelProducer{a: paramsA, b: paramsB, idA: idA, idB: idB}
		pair.labelA, _ = paramsA["CustomOutputName"].(string)
		pair.labelB, _ = paramsB["CustomOutputName"].(string)
		if pair.labelA != pair.labelB && (strings.HasPrefix(pair.labelA, generatedInlinePrefix) || strings.HasPrefix(pair.labelB, generatedInlinePrefix)) {
			if identifier != "is.workflow.actions.gettext" ||
				!generatedInlineLabels(pair.labelA, pair.labelB) {
				return nil, false
			}
			textA, okayA := paramsA["WFTextActionText"].(string)
			textB, okayB := paramsB["WFTextActionText"].(string)
			if !okayA || !okayB || textA != textB {
				return nil, false
			}
			pair.inline = true
		}
		pairs[idA], seenB[idB] = pair, true
	}
	return pairs, true
}

func generatedInlineLabels(a, b string) bool {
	generated := func(label string) bool {
		if !strings.HasPrefix(label, generatedInlinePrefix) {
			return false
		}
		suffix := strings.TrimPrefix(label, generatedInlinePrefix)
		_, err := hex.DecodeString(suffix)
		return err == nil && len(suffix) == 32
	}
	return generated(a) && b == "Text" || a == "Text" && generated(b)
}

// Visit matched native token envelopes. Ordinary payload strings, dictionaries,
// labels, field presence and unknown parameters are left for the strict
// comparator; there is no recursive replacement of arbitrary UUID-like text.
func alignGeneratedReferences(a, b any, pairs map[string]*generatedLabelProducer, sourceA, sourceB string) bool {
	switch left := a.(type) {
	case map[string]any:
		right, okay := b.(map[string]any)
		if !okay || len(left) != len(right) {
			return false
		}
		if serialization, okay := left["WFSerializationType"].(string); okay {
			if right["WFSerializationType"] != serialization {
				return false
			}
			switch serialization {
			case "WFTextTokenAttachment":
				if !alignGeneratedOutput(left["Value"], right["Value"], pairs, sourceA, sourceB) {
					return false
				}
			case "WFTextTokenString":
				valueA, okayA := left["Value"].(map[string]any)
				valueB, okayB := right["Value"].(map[string]any)
				if !okayA || !okayB {
					return false
				}
				rawRangesA, presentA := valueA["attachmentsByRange"]
				rawRangesB, presentB := valueB["attachmentsByRange"]
				if presentA != presentB {
					return false
				}
				// A literal token string can omit its attachment map on both
				// sides. Preserve that absence and compare all remaining fields.
				// Present null, non-map and one-sided fields remain invalid.
				if presentA {
					rangesA, okayA := rawRangesA.(map[string]any)
					rangesB, okayB := rawRangesB.(map[string]any)
					if !okayA || !okayB || len(rangesA) != len(rangesB) {
						return false
					}
					for key, outputA := range rangesA {
						if !alignGeneratedOutput(outputA, rangesB[key], pairs, sourceA, sourceB) {
							return false
						}
					}
				}
			}
		}
		for key, valueA := range left {
			valueB, present := right[key]
			if !present || !alignGeneratedReferences(valueA, valueB, pairs, sourceA, sourceB) {
				return false
			}
		}
	case []any:
		right, okay := b.([]any)
		if !okay || len(left) != len(right) {
			return false
		}
		for index, valueA := range left {
			if !alignGeneratedReferences(valueA, right[index], pairs, sourceA, sourceB) {
				return false
			}
		}
	}
	return true
}

func alignGeneratedOutput(a, b any, pairs map[string]*generatedLabelProducer, sourceA, sourceB string) bool {
	left, okayA := a.(map[string]any)
	right, okayB := b.(map[string]any)
	if !okayA || !okayB {
		return false
	}
	if left["Type"] != "ActionOutput" || right["Type"] != "ActionOutput" {
		return left["Type"] == right["Type"]
	}
	idA, okayA := left["OutputUUID"].(string)
	idB, okayB := right["OutputUUID"].(string)
	pair := pairs[idA]
	if !okayA || !okayB || pair == nil || pair.idB != idB {
		return false
	}
	if pair.inline {
		if left["OutputName"] != pair.labelA || right["OutputName"] != pair.labelB {
			return false
		}
		left["OutputName"] = right["OutputName"]
		pair.references++
	} else if left["OutputName"] == idA && right["OutputName"] == idB {
		_, namedA := pair.a["CustomOutputName"]
		_, namedB := pair.b["CustomOutputName"]
		if namedA || namedB || strings.Contains(sourceA, idA) || strings.Contains(sourceB, idB) {
			return false
		}
		left["OutputName"] = right["OutputName"]
	}
	return true
}
