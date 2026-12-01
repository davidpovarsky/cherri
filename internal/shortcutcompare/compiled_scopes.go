package shortcutcompare

import (
	"encoding/hex"
	"regexp"
	"strings"
	"unicode"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// CompareCompiledDocumentsNormalized preserves both original comparison modes.
// The additional fallback proves only private binding alpha-equivalence in
// complete compiler outputs; it never removes actions, parameters or values.
func CompareCompiledDocumentsNormalized(a, b map[string]any, sourceA, sourceB string) *ComparisonResult {
	result := compareCompiledGeneratedLabelsNormalized(a, b, sourceA, sourceB)
	if result.Equal {
		return result
	}
	infoA, okayA := compiledCacheSource(sourceA)
	infoB, okayB := compiledCacheSource(sourceB)
	if !okayA || !okayB || infoA.calls != infoB.calls {
		return result
	}
	left, right := deepCloneMap(a), deepCloneMap(b)
	pairs, okay := pairGeneratedLabelProducers(left, right)
	if !okay {
		return result
	}
	proof, okay := witnessCompiledCacheScopes(left, right, pairs, infoA, infoB)
	if !okay || !proof.alignActions(left, right) {
		return result
	}
	// Apply the already qualified UUID-display/inline-Text rules after the
	// private binding proof. Both full typed and original normalized equality
	// are mandatory, including the independent heterogeneous-list guard.
	pairs, okay = pairGeneratedLabelProducers(left, right)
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

type compiledCacheSourceInfo struct {
	calls       int
	identifiers map[string]bool
}

var cacheMetadataVersion = regexp.MustCompile("^[0-9]+(?:\\.[0-9]+)?$")

func containsCompiledScope(text string) bool {
	return strings.Contains(text, "__cherri_block_") || strings.Contains(text, "__cherri_cache_")
}

// Only literal leading name/version metadata is omitted from lexing. It cannot
// introduce source or native parameters; full workflow metadata is still compared.
// All source tokens, including decoded string literals, are checked for authored
// private names. Imports, raw/native transport and variable-name APIs fail closed.
func compiledCacheSource(text string) (compiledCacheSourceInfo, bool) {
	info := compiledCacheSourceInfo{identifiers: map[string]bool{}}
	if strings.TrimSpace(text) == "" || strings.Contains(text, "__cherri_") {
		return info, false
	}
	lines := strings.Split(text, "\n")
	header, seenMetadata := true, map[string]bool{}
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			if !header || !strings.HasPrefix(trimmed, "#define ") {
				return info, false
			}
			rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "#define "))
			field, value, found := strings.Cut(rest, " ")
			value = strings.TrimSpace(value)
			if !found || value == "" || seenMetadata[field] {
				return info, false
			}
			switch field {
			case "name":
				for _, r := range value {
					if !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r) && !strings.ContainsRune(" ._-", r) {
						return info, false
					}
				}
			case "version":
				if !cacheMetadataVersion.MatchString(value) {
					return info, false
				}
			default:
				return info, false
			}
			seenMetadata[field] = true
			lines[index] = strings.Repeat(" ", len(line))
			continue
		}
		header = false
	}
	lexer := syntax.NewLexer(source.NewFile("", "cache-parity-source", 0, strings.Join(lines, "\n")))
	var stack []syntax.TokenType
	var previous, beforePrevious syntax.TokenType
	previousText := ""
	for {
		token := lexer.NextToken()
		if strings.Contains(token.Text, "__cherri_") {
			return info, false
		}
		switch token.Type {
		case syntax.TokenEOF:
			return info, len(stack) == 0 && info.calls > 0
		case syntax.TokenError, syntax.TokenDirective, syntax.TokenImport, syntax.TokenAction,
			syntax.TokenFunction, syntax.TokenCopy, syntax.TokenPaste, syntax.TokenFStringPart:
			return info, false
		case syntax.TokenIdent, syntax.TokenAtIdent:
			name := strings.TrimPrefix(token.Text, "@")
			info.identifiers[name] = true
			if name == "native" || name == "rawAction" || name == "rawRef" || name == "rawPlist" || strings.Contains(strings.ToLower(name), "variable") {
				return info, false
			}
		case syntax.TokenLParen, syntax.TokenLBrace, syntax.TokenLBracket:
			if token.Type == syntax.TokenLParen && previous == syntax.TokenIdent && previousText == "cache" && beforePrevious != syntax.TokenDot {
				info.calls++
			}
			stack = append(stack, token.Type)
		case syntax.TokenRParen, syntax.TokenRBrace, syntax.TokenRBracket:
			want := map[syntax.TokenType]syntax.TokenType{
				syntax.TokenRParen: syntax.TokenLParen, syntax.TokenRBrace: syntax.TokenLBrace, syntax.TokenRBracket: syntax.TokenLBracket,
			}[token.Type]
			if len(stack) == 0 || stack[len(stack)-1] != want {
				return info, false
			}
			stack = stack[:len(stack)-1]
		}
		beforePrevious, previous, previousText = previous, token.Type, token.Text
	}
}

func splitCompiledScope(name string) (prefix, suffix string, okay bool) {
	for _, stem := range []string{"__cherri_block_", "__cherri_cache_"} {
		if !strings.HasPrefix(name, stem) || len(name) <= len(stem)+33 {
			continue
		}
		end := len(stem) + 32
		if name[end] != '_' {
			continue
		}
		if _, err := hex.DecodeString(name[len(stem):end]); err != nil {
			continue
		}
		return name[:end], name[end+1:], true
	}
	return "", "", false
}

type compiledScopeNames struct {
	right       string
	inputWrites int
	anchors     map[string]bool
}
type compiledScopeLabel struct {
	left, right       string
	witnessedVariable bool
	references        int
}
type compiledScopeProof struct {
	variables map[string]string
	scopes    map[string]*compiledScopeNames
	labels    map[string]*compiledScopeLabel
	pairs     map[string]*generatedLabelProducer
}

func witnessCompiledCacheScopes(a, b map[string]any, pairs map[string]*generatedLabelProducer, sourceA, sourceB compiledCacheSourceInfo) (*compiledScopeProof, bool) {
	proof := &compiledScopeProof{variables: map[string]string{}, scopes: map[string]*compiledScopeNames{}, labels: map[string]*compiledScopeLabel{}, pairs: pairs}
	rightVariables, rightScopes := map[string]string{}, map[string]string{}
	left, right := a["WFWorkflowActions"].([]any), b["WFWorkflowActions"].([]any)
	for index, raw := range left {
		action := raw.(map[string]any)
		if action["WFWorkflowActionIdentifier"] != "is.workflow.actions.setvariable" {
			continue
		}
		pa, okayA := action["WFWorkflowActionParameters"].(map[string]any)
		pb, okayB := right[index].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
		if !okayA || !okayB {
			return nil, false
		}
		na, _ := pa["WFVariableName"].(string)
		nb, _ := pb["WFVariableName"].(string)
		if !containsCompiledScope(na) && !containsCompiledScope(nb) {
			continue
		}
		ap, as, ak := splitCompiledScope(na)
		bp, bs, bk := splitCompiledScope(nb)
		if !ak || !bk || as != bs || (proof.variables[na] != "" && proof.variables[na] != nb) || (rightVariables[nb] != "" && rightVariables[nb] != na) {
			return nil, false
		}
		for _, r := range as {
			if !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r) && r != '_' {
				return nil, false
			}
		}
		scope := proof.scopes[ap]
		if scope == nil {
			if rightScopes[bp] != "" && rightScopes[bp] != ap {
				return nil, false
			}
			scope = &compiledScopeNames{right: bp, anchors: map[string]bool{}}
			proof.scopes[ap], rightScopes[bp] = scope, ap
		}
		if scope.right != bp {
			return nil, false
		}
		scope.anchors[as] = true
		if as == "input" {
			scope.inputWrites++
			if _, hasInput := pa["WFInput"]; hasInput {
				return nil, false
			}
			if _, hasInput := pb["WFInput"]; hasInput {
				return nil, false
			}
		}
		proof.variables[na], rightVariables[nb] = nb, na
	}
	if len(proof.scopes) == 0 || len(proof.scopes) > sourceA.calls {
		return nil, false
	}
	for _, scope := range proof.scopes {
		if scope.inputWrites != 1 || !scope.anchors["hit"] || !scope.anchors["result"] {
			return nil, false
		}
	}
	defaults := map[string]string{
		"is.workflow.actions.dictionary": "Dictionary",
		"is.workflow.actions.number":     "Number",
		"is.workflow.actions.gettext":    "Text",
	}
	for _, raw := range left {
		action := raw.(map[string]any)
		pa, hasParameters := action["WFWorkflowActionParameters"].(map[string]any)
		if !hasParameters {
			continue // already witnessed symmetric absence during producer pairing
		}
		id, _ := pa["UUID"].(string)
		pair := pairs[id]
		if pair == nil || (!containsCompiledScope(pair.labelA) && !containsCompiledScope(pair.labelB)) {
			continue
		}
		ap, as, ak := splitCompiledScope(pair.labelA)
		bp, bs, bk := splitCompiledScope(pair.labelB)
		scope := proof.scopes[ap]
		qualified, variableLabel := false, false
		if ak && bk && scope != nil && scope.right == bp {
			qualified = (as == pair.idA && bs == pair.idB) || proof.variables[pair.labelA] == pair.labelB
			variableLabel = as != pair.idA
		}
		identifier := action["WFWorkflowActionIdentifier"].(string)
		defaultName := defaults[identifier]
		if !qualified && defaultName != "" {
			if proof.variables[pair.labelA] != "" && pair.labelB == defaultName && !sourceB.identifiers[defaultName] {
				qualified, variableLabel = true, true
			} else if rightVariables[pair.labelB] != "" && pair.labelA == defaultName && !sourceA.identifiers[defaultName] {
				qualified, variableLabel = true, true
			}
		}
		if !qualified {
			return nil, false
		}
		// The paired native producer, including every ordinary parameter, remains
		// at this exact action index. No label can justify a different producer.
		proof.labels[id] = &compiledScopeLabel{left: pair.labelA, right: pair.labelB, witnessedVariable: variableLabel}
	}
	return proof, true
}

type scopeCarrier uint8

const (
	scopePlain scopeCarrier = iota
	scopeParameters
	scopeVariableWrite
	scopeNativeToken
	scopeTextValue
	scopeTokenRanges
)

func (p *compiledScopeProof) alignActions(a, b map[string]any) bool {
	left, right := a["WFWorkflowActions"].([]any), b["WFWorkflowActions"].([]any)
	for index, raw := range left {
		action := raw.(map[string]any)
		if _, present := action["WFWorkflowActionParameters"]; !present {
			continue // keep paired parameterless actions and their absent fields
		}
		kind := scopeParameters
		switch action["WFWorkflowActionIdentifier"] {
		case "is.workflow.actions.setvariable", "is.workflow.actions.appendvariable", "is.workflow.actions.addtovariable":
			kind = scopeVariableWrite
		}
		if !p.walk(action["WFWorkflowActionParameters"], right[index].(map[string]any)["WFWorkflowActionParameters"], kind) {
			return false
		}
	}
	for _, label := range p.labels {
		if label.witnessedVariable && label.references == 0 {
			return false
		}
	}
	return true
}

func (p *compiledScopeProof) alignVariable(a, b any) bool {
	left, okayA := a.(string)
	right, okayB := b.(string)
	if !okayA || !okayB {
		return false
	}
	if !containsCompiledScope(left) && !containsCompiledScope(right) {
		return left == right
	}
	return p.variables[left] == right && right != ""
}

func (p *compiledScopeProof) walk(a, b any, carrier scopeCarrier) bool {
	switch left := a.(type) {
	case map[string]any:
		right, okay := b.(map[string]any)
		if !okay || len(left) != len(right) {
			return false
		}
		for key, value := range left {
			other, present := right[key]
			if !present || containsCompiledScope(key) {
				return false
			}
			if (carrier == scopeVariableWrite && key == "WFVariableName") || (carrier == scopeNativeToken && left["Type"] == "Variable" && right["Type"] == "Variable" && key == "VariableName") {
				if !p.alignVariable(value, other) {
					return false
				}
				left[key] = other
				continue
			}
			if (carrier == scopeParameters || carrier == scopeVariableWrite) && key == "CustomOutputName" {
				id, _ := left["UUID"].(string)
				if label := p.labels[id]; label != nil {
					if value != label.left || other != label.right {
						return false
					}
					left[key] = other
					continue
				}
			}
			if carrier == scopeNativeToken && left["Type"] == "ActionOutput" && right["Type"] == "ActionOutput" && key == "OutputName" {
				id, _ := left["OutputUUID"].(string)
				if label := p.labels[id]; label != nil {
					pair := p.pairs[id]
					if right["OutputUUID"] != pair.idB || value != label.left || other != label.right {
						return false
					}
					left[key] = other
					label.references++
					continue
				}
			}
			next := scopePlain
			switch {
			case key == "Value" && left["WFSerializationType"] == "WFTextTokenAttachment" && right["WFSerializationType"] == "WFTextTokenAttachment":
				next = scopeNativeToken
			case key == "Value" && left["WFSerializationType"] == "WFTextTokenString" && right["WFSerializationType"] == "WFTextTokenString":
				next = scopeTextValue
			case carrier == scopeTextValue && key == "attachmentsByRange":
				next = scopeTokenRanges
			case carrier == scopeTokenRanges:
				next = scopeNativeToken
			}
			if !p.walk(value, other, next) {
				return false
			}
		}
	case []any:
		right, okay := b.([]any)
		if !okay || len(left) != len(right) {
			return false
		}
		for index, value := range left {
			if !p.walk(value, right[index], scopePlain) {
				return false
			}
		}
	case string:
		right, _ := b.(string)
		if containsCompiledScope(left) || containsCompiledScope(right) {
			return false
		}
	}
	return true
}
