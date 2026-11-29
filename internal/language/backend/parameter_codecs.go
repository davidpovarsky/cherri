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
// a codec's default. Explicit text codecs and native token-string fields accept
// composed text directly; token-only content inputs require a value producer.
func ParameterRequiresReference(codec, wireKey string, acceptedForms []string) bool {
	if codec == CodecText || codec == CodecTextToken {
		return false
	}
	for _, form := range acceptedForms {
		if form == "literal" || form == "tokenString" {
			return false
		}
	}
	return codec == CodecToken || wireKey == "WFInput"
}
