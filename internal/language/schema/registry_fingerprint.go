package schema

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
)

// computeFingerprint retains the original catalog wire encoding. Build each
// record directly to avoid fmt's repeated argument boxing and reflection; the
// hash still observes the complete current metadata on every registry snapshot.
func (r *Registry) computeFingerprint(actions []*ActionSchema) string {
	sorted := make([]*ActionSchema, len(actions))
	copy(sorted, actions)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].CallableName != sorted[j].CallableName {
			return sorted[i].CallableName < sorted[j].CallableName
		}
		return sorted[i].AppleIdentifier < sorted[j].AppleIdentifier
	})

	h := sha256.New()
	line := make([]byte, 0, 256)
	for _, a := range sorted {
		line = append(line[:0], "ACT:"...)
		line = appendFingerprintStrings(line, a.CallableName, a.AppleIdentifier, a.Variant, a.OutputTypeName, a.PrimaryParameterID)
		line = appendFingerprintBool(line, a.CompilerConstruct)
		line = appendFingerprintBool(line, a.MacOnly)
		line = appendFingerprintBool(line, a.NonMacOnly)
		line = append(strconv.AppendFloat(line, a.MinVersion, 'g', -1, 64), ':')
		line = append(strconv.AppendFloat(line, a.MaxVersion, 'g', -1, 64), ':')
		line = append(appendFingerprintQuote(line, string(a.EvidenceStatus)), '\n')
		h.Write(line)
		if a.ScopedBlock || a.ScopedBlockOptional || a.BlockSignature != nil {
			line = append(line[:0], "  BLOCK:"...)
			line = appendFingerprintBool(line, a.ScopedBlock)
			line = appendFingerprintBool(line, a.ScopedBlockOptional)
			line = append(line, fingerprintJSON(a.BlockSignature)...)
			h.Write(append(line, '\n'))
		}
		if len(a.PlatformVersions) > 0 {
			platforms := make([]string, 0, len(a.PlatformVersions))
			for platform := range a.PlatformVersions {
				platforms = append(platforms, platform)
			}
			sort.Strings(platforms)
			for _, platform := range platforms {
				bounds := a.PlatformVersions[platform]
				line = append(line[:0], "  PLATFORM:"...)
				line = appendFingerprintStrings(line, platform, bounds.MinVersion)
				line = append(appendFingerprintQuote(line, bounds.MaxVersion), '\n')
				h.Write(line)
			}
		}
		if a.AppIntent != nil {
			line = append(line[:0], "  INTENT:"...)
			line = appendFingerprintStrings(line, a.AppIntent.Name, a.AppIntent.BundleIdentifier, a.AppIntent.AppIntentIdentifier)
			line = append(appendFingerprintQuote(line, a.AppIntent.TeamIdentifier), '\n')
			h.Write(line)
		}
		if len(a.StaticParameters) > 0 {
			keys := make([]string, 0, len(a.StaticParameters))
			for key := range a.StaticParameters {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				line = append(line[:0], "  STAT:"...)
				line = append(appendFingerprintQuote(line, key), '=')
				line = append(line, fingerprintJSON(a.StaticParameters[key])...)
				h.Write(append(line, '\n'))
			}
		}
		for _, parameter := range a.Parameters {
			line = append(line[:0], "  P:"...)
			line = appendFingerprintStrings(line, parameter.ID, parameter.Label, parameter.TypeName)
			line = appendFingerprintBool(line, parameter.Optional)
			line = appendFingerprintStrings(line, parameter.WireKey, parameter.Codec)
			line = append(line, fingerprintDefault(parameter.DefaultValue)...)
			line = append(line, ':')
			line = appendFingerprintBool(line, parameter.Variadic)
			line = appendFingerprintStrings(line, string(parameter.OmissionPolicy), parameter.EnumName)
			line = append(appendFingerprintQuote(line, string(parameter.EvidenceStatus)), '\n')
			h.Write(line)
			if len(parameter.AcceptedForms) > 0 {
				forms := append([]string(nil), parameter.AcceptedForms...)
				sort.Strings(forms)
				line = append(line[:0], "    FORMS:["...)
				for index, form := range forms {
					if index > 0 {
						line = append(line, ' ')
					}
					line = appendFingerprintQuote(line, form)
				}
				line = append(line, ']', '\n')
				h.Write(line)
			}
			for _, value := range parameter.EnumValues {
				line = append(line[:0], "    E:"...)
				line = append(appendFingerprintQuote(line, value), '\n')
				h.Write(line)
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func appendFingerprintStrings(buffer []byte, values ...string) []byte {
	for _, value := range values {
		buffer = append(appendFingerprintQuote(buffer, value), ':')
	}
	return buffer
}

func appendFingerprintBool(buffer []byte, value bool) []byte {
	return append(strconv.AppendBool(buffer, value), ':')
}

// Most schema fields are printable ASCII identifiers. Keep Go's full quoting
// semantics for escapes, Unicode and malformed UTF-8.
func appendFingerprintQuote(dst []byte, value string) []byte {
	for i := 0; i < len(value); i++ {
		if c := value[i]; c < ' ' || c > '~' || c == '"' || c == '\\' {
			return strconv.AppendQuote(dst, value)
		}
	}
	dst = append(dst, '"')
	dst = append(dst, value...)
	return append(dst, '"')
}
