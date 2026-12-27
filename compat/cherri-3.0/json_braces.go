package main

// Only names can be references. JSON delimiters and regex counts are text.
const inlineName = `[\p{L}\p{Nd}_]+`
const inlineSuffix = `(?:\['(.*?)'])?(?:\.(.*?))?}`

// The original parsers also accept numeric names. Only an unbound
// decimal count is literal, and an explicit @ always requests a variable.
func literalCount(span string, emitting bool) bool {
	if len(span) < 3 || span[0] != '{' {
		return false
	}
	var name = span[1 : len(span)-1]
	for _, c := range name {
		if c < '0' || c > '9' {
			return false
		}
	}
	// Emission sees the final symbol table, including future declarations.
	if emitting {
		return loopVariables[name] == "" && uuids[name] == ""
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

// A JSON object can enclose further objects and references. Look past
// both physical whitespace and string escapes before tracking a hole.
func startsJSONObject() bool {
	for i := 1; ; i++ {
		switch next(i) {
		case ' ', '\n', '\r', '\t':
			continue
		case '\\':
			i++
			switch next(i) {
			case 'n', 'r', 't':
				continue
			case '"':
				return true
			}
		case '}':
			return true
		}
		return false
	}
}
