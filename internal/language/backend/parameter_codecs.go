package backend

// These are the parameter codec identities implemented by the canonical
// semantic-value adapters. A public declaration may select an existing identity;
// naming an arbitrary codec never creates a new encoding implementation.
const (
	CodecText       = "text"
	CodecTextToken  = "textToken"
	CodecNumber     = "number"
	CodecBool       = "bool"
	CodecDictionary = "dictionary"
	CodecArray      = "array"
	CodecToken      = "token"
	CodecEnum       = "enum"
)

func IsRegisteredParameterCodec(name string) bool {
	switch name {
	case CodecText, CodecTextToken, CodecNumber, CodecBool, CodecDictionary, CodecArray, CodecToken, CodecEnum:
		return true
	default:
		return false
	}
}

// ParameterRequiresReference applies the declared accepted-form contract before
// a codec's default. A tokenString form permits actual composed text; it does not
// also permit a plain scalar in a field whose contract excludes literal values.
// Explicit text codecs and literal-capable fields retain their own encoders.
func ParameterRequiresReference(codec, wireKey string, acceptedForms []string, composedText bool) bool {
	if codec == CodecText || codec == CodecTextToken {
		return false
	}
	for _, form := range acceptedForms {
		if form == "literal" || (form == "tokenString" && composedText) {
			return false
		}
	}
	return codec == CodecToken || wireKey == "WFInput"
}
