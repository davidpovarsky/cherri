package main

import "strings"

// Only names can be references. JSON delimiters and regex counts are text.
const inlineName = `[\p{L}\p{Nd}_]+`
const inlineSuffix = `(?:\['(.*?)'])?(?:\.(.*?))?}`

// The original parsers also accept numeric names. Only an unbound
// decimal count is literal, and an explicit @ always requests a variable.
func literalCount(span string) bool {
	if len(span) < 3 || span[0] != '{' {
		return false
	}
	var name = span[1 : len(span)-1]
	for _, c := range name {
		if c < '0' || c > '9' {
			return false
		}
	}
	_, bound := variables[name]
	return !bound
}

// Get Dictionary requires a reference. Use the same Text producer as an
// explicit assignment so raw strings never pass through interpolation.
func dictionaryTextInput(param *parameterDefinition, kind *tokenType, value *any) {
	if (*kind == String || *kind == RawString) && param.validType == Variable &&
		param.key == "WFInput" && getFullActionIdentifier() == "is.workflow.actions.detect.dictionary" {
		insertInlineReference(checkDuplicateReferenceName("Text"), kind, value)
	}
}

func replaceInlineHole(span string) string {
	if literalCount(span) {
		return span
	}
	return ObjectReplaceCharStr
}

// A literal U+FFFC occupies one UTF-16 unit but has no entry in varIndex.
func mapInlinePositions(source, rendered string) {
	if strings.Contains(source, ObjectReplaceCharStr) {
		var masked = strings.ReplaceAll(source, ObjectReplaceCharStr, " ")
		rendered = collectInlineVarRegex.ReplaceAllStringFunc(masked, replaceInlineHole)
	}
	mapInlineVariables(&rendered)
}
