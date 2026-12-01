package backend

import (
	"regexp"
	"strconv"
)

const cacheJSONNumberPattern = "-?(?:0|[1-9][0-9]*)(?:\\.[0-9]+)?(?:[eE][+-]?[0-9]+)?"
const cacheBase64Pattern = "(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?"
const cacheJSONField = "_cherri_cache_value"

func (b *scopedCacheEmitter) valueName(label string) string {
	b.valueSerial++
	return "value_" + label + "_" + strconv.Itoa(b.valueSerial)
}
func (b *scopedCacheEmitter) valueText(parts ...any) *Reference {
	return b.produce("gettext", map[string]any{"WFTextActionText": cacheText(parts...)})
}
func (b *scopedCacheEmitter) valueValid(body func()) {
	b.when(b.get("valid"), 4, 1, OperandNumber, body)
}
func (b *scopedCacheEmitter) valueCharacters(value *Reference) *Reference {
	return b.produce("count", map[string]any{"Input": cacheReference(value), "WFCountType": "Characters"})
}
func (b *scopedCacheEmitter) valueMatch(value *Reference, pattern any) *Reference {
	return b.produce("text.match", map[string]any{
		"WFMatchTextPattern": pattern, "text": cacheText(value), "WFMatchTextCaseSensitive": true,
	})
}
func (b *scopedCacheEmitter) valueReplace(value *Reference, pattern string) *Reference {
	return b.produce("text.replace", map[string]any{
		"WFInput": cacheText(value), "WFReplaceTextFind": pattern,
		"WFReplaceTextReplace": "", "WFReplaceTextRegularExpression": true, "WFReplaceTextCaseSensitive": true,
	})
}
func (b *scopedCacheEmitter) valueRegex(value *Reference, pattern string) {
	// Empty input has an empty replacement remainder even when nothing matched.
	// Require one actual full match as well; the remainder check also rejects a
	// newline after a dollar anchor.
	b.rejectIf(b.count(b.valueMatch(value, "^"+pattern+"$")), 5, 1, OperandNumber)
	b.rejectIf(b.valueCharacters(b.valueReplace(value, "^"+pattern+"$")), 5, 0, OperandNumber)
}
func (b *scopedCacheEmitter) valueEqual(value, expected *Reference) {
	b.rejectIf(b.hash(value), 5, cacheText(b.hash(expected)), OperandString)
}
func (b *scopedCacheEmitter) valueLiteral(value *Reference, expected string) {
	b.valueEqual(value, b.valueText(expected))
}
func (b *scopedCacheEmitter) valueType(value, witness *Reference) {
	var actual = b.produce("getitemtype", map[string]any{"WFInput": cacheReference(value)})
	b.rejectIf(actual, 5, cacheText(witness), OperandString)
}
func (b *scopedCacheEmitter) valueSplit(value *Reference, separator string) *Reference {
	var parts = b.produce("text.split", map[string]any{
		"text": cacheText(value), "WFTextSeparator": "Custom", "WFTextCustomSeparator": separator,
	})
	b.rejectIf(b.count(parts), 4, 0, OperandNumber)
	b.valueValid(func() {
		// Native Split may omit empty components. A canonical rejoin must retain
		// every original separator before any field/count is trusted.
		var joined = b.produce("text.combine", map[string]any{
			"text": cacheReference(parts), "WFTextSeparator": "Custom", "WFTextCustomSeparator": separator,
		})
		b.valueEqual(value, joined)
	})
	return parts
}
func (b *scopedCacheEmitter) valueIndex(value *Reference, oneBased int) *Reference {
	return b.produce("getitemfromlist", map[string]any{
		"WFInput": cacheReference(value), "WFItemSpecifier": "Item At Index", "WFItemIndex": oneBased,
	})
}
func (b *scopedCacheEmitter) valueAppend(name string, value *Reference, separator string) {
	b.when(b.valueCharacters(b.get(name)), 2, 0, OperandNumber, func() {
		b.set(name, b.valueText(b.get(name), separator))
	})
	b.set(name, b.valueText(b.get(name), value))
}

// repeatEach captures the innermost native item before any nested codec loop.
// Caller loops and recursive value/key loops share the same scoped depth.
func (b *scopedCacheEmitter) repeatEach(value *Reference, body func(*Reference)) {
	var group = b.nextID()
	b.add("repeat.each", BuildRepeatEachStart(group, cacheReference(value)))
	b.repeatDepth++
	defer func() { b.repeatDepth-- }()
	name := "Repeat Item"
	if b.repeatDepth > 1 {
		name += " " + strconv.Itoa(b.repeatDepth)
	}
	item := b.produce("getvariable", map[string]any{"WFVariable": cacheVariable(name)})
	body(item)
	b.add("repeat.each", BuildLoopEnd(group, ""))
}
func (b *scopedCacheEmitter) valueEach(value *Reference, body func(*Reference)) {
	b.repeatEach(value, func(item *Reference) {
		b.valueValid(func() { body(item) })
	})
}
func (b *scopedCacheEmitter) valueDictionary(fields []any) *Reference {
	return b.produce("dictionary", map[string]any{"WFItems": map[string]any{
		"WFSerializationType": "WFDictionaryFieldValue",
		"Value":               map[string]any{"WFDictionaryFieldValueItems": fields},
	}})
}

// valueJSONFragment quotes one freshly constructed canonical native field.
// Only its anchored, known outer wrapper is removed. No user JSON is trimmed,
// scanned, or reinterpreted, and interior escapes/whitespace remain unchanged.
func (b *scopedCacheEmitter) valueJSONFragment(value *Reference, fieldKind int) *Reference {
	var out = b.valueName("fragment")
	b.set(out, b.valueText(""))
	var dictionary = b.valueDictionary([]any{cacheField(cacheJSONField, fieldKind, cacheText(value))})
	var json = b.valueText(dictionary)
	const prefix = "^[ \\t\\r\\n]*\\{[ \\t\\r\\n]*\"_cherri_cache_value\"[ \\t\\r\\n]*:[ \\t\\r\\n]*"
	const suffix = "[ \\t\\r\\n]*\\}[ \\t\\r\\n]*$"
	b.rejectIf(b.count(b.valueMatch(json, prefix)), 5, 1, OperandNumber)
	b.rejectIf(b.count(b.valueMatch(json, suffix)), 5, 1, OperandNumber)
	b.valueValid(func() { b.set(out, b.valueReplace(b.valueReplace(json, prefix), suffix)) })
	return b.get(out)
}
func (b *scopedCacheEmitter) valueNumberFragment(value *Reference) *Reference {
	var fragment = b.valueJSONFragment(value, 3)
	b.valueRegex(fragment, cacheJSONNumberPattern)
	return fragment
}

// Count is already a native nonnegative integer. Its archive token must not
// depend on whether JSON spells an integral Number as 3 or 3.0. A native text
// form outside decimal digits skips persistence instead of writing an unreadable
// node. Stored counts are compared as Text and are never converted to Number.
func (b *scopedCacheEmitter) valueCountText(value *Reference) *Reference {
	var count = b.valueText(value)
	b.valueRegex(count, "(?:0|[1-9][0-9]*)")
	return count
}

func (b *scopedCacheEmitter) valueParseNumber(text *Reference) *Reference {
	var out = b.valueName("number")
	b.set(out, b.zero)
	b.valueRegex(text, cacheJSONNumberPattern)
	b.valueValid(func() {
		// The lexical guard excludes Boolean/null/string tokens. Native number
		// range/conversion errors are not caught or advertised as cache misses.
		var number = b.produce("number", map[string]any{"WFNumberActionNumber": cacheReference(text)})
		b.rejectIf(b.count(number), 5, 1, OperandNumber)
		b.valueValid(func() {
			b.valueType(number, b.numberType)
			var canonical = b.valueNumberFragment(number)
			b.valueEqual(canonical, text)
			b.valueValid(func() { b.set(out, number) })
		})
	})
	return b.get(out)
}
func (b *scopedCacheEmitter) valueEncodeBase64(prefix string, value *Reference) *Reference {
	var text = b.valueText(prefix, value)
	return b.produce("base64encode", map[string]any{
		"WFInput": cacheReference(text), "WFEncodeMode": "Encode", "WFBase64LineBreakMode": "None",
	})
}
func (b *scopedCacheEmitter) valueDecodeBase64(encoded *Reference, prefix string, strip bool) *Reference {
	var out = b.valueName("decoded")
	b.set(out, b.valueText(""))
	b.valueRegex(encoded, cacheBase64Pattern)
	b.rejectIf(b.valueCharacters(encoded), 4, 0, OperandNumber)
	b.valueValid(func() {
		var decoded = b.produce("base64encode", map[string]any{"WFInput": cacheReference(encoded), "WFEncodeMode": "Decode"})
		var text = b.valueText(decoded)
		var again = b.produce("base64encode", map[string]any{
			"WFInput": cacheReference(text), "WFEncodeMode": "Encode", "WFBase64LineBreakMode": "None",
		})
		b.valueEqual(encoded, again)
		var pattern = "^" + regexp.QuoteMeta(prefix)
		b.rejectIf(b.count(b.valueMatch(text, pattern)), 5, 1, OperandNumber)
		b.valueValid(func() {
			if strip {
				text = b.valueReplace(text, pattern)
			}
			b.set(out, text)
		})
	})
	return b.get(out)
}
func (b *scopedCacheEmitter) valueKey(value *Reference) {
	// Native dictionary lookup treats dots as paths. Empty/path keys are a
	// skip-persistence domain boundary; other Unicode key bytes are retained.
	b.rejectIf(b.valueCharacters(value), 4, 0, OperandNumber)
	b.rejectIf(b.count(b.valueMatch(value, "\\.")), 2, 0, OperandNumber)
}
func (b *scopedCacheEmitter) valueFields(dictionary *Reference, names []string) map[string]*Reference {
	var keys = b.produce("getvalueforkey", map[string]any{"WFInput": cacheReference(dictionary), "WFGetDictionaryValueType": "All Keys"})
	b.rejectIf(b.count(keys), 5, len(names), OperandNumber)
	var known = b.valueName("known")
	b.set(known, b.zero)
	b.valueEach(keys, func(key *Reference) {
		for _, name := range names {
			b.when(b.hash(key), 4, cacheText(b.hash(b.valueText(name))), OperandString, func() {
				b.set(known, b.math(b.get(known), "+", 1))
			})
		}
	})
	b.rejectIf(b.get(known), 5, len(names), OperandNumber)
	var fields = map[string]*Reference{}
	// The caller's valid guard must enclose access to each resulting reference.
	b.valueValid(func() {
		for _, name := range names {
			fields[name] = b.lookup(dictionary, name)
			b.rejectIf(b.count(fields[name]), 5, 1, OperandNumber)
			b.valueValid(func() { b.valueType(fields[name], b.textType) })
		}
	})
	return fields
}
