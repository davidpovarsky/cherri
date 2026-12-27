package main

import "strings"

func legacyLiteralSpan(name string) bool {
	return legacyLiteralBraces(name) || legacyEmissionIndex > 0 && legacyEmissionIndex <= legacyLiteralUntil[name]
}

// U+FFFC may already occur in JSON text. Mask it with one UTF-16 unit
// for the position scan only, leaving the emitted string untouched.
func mapLegacyInlinePositions(source, rendered string) {
	if strings.Contains(source, ObjectReplaceCharStr) {
		var masked = strings.ReplaceAll(source, ObjectReplaceCharStr, " ")
		rendered = collectInlineVarRegex.ReplaceAllStringFunc(masked, func(hole string) string {
			if legacyLiteralSpan(collectInlineVarRegex.FindStringSubmatch(hole)[1]) {
				return hole
			}
			return ObjectReplaceCharStr
		})
	}
	mapInlineVariables(&rendered)
}
