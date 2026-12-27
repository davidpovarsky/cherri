package schema

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
)

// NativeTriggerParameter describes an authored option and its observed wire
// location. Compilation uses the same registry and typed value codecs.
type NativeTriggerParameter struct {
	Name       string            `json:"name"`
	Scope      string            `json:"scope"`
	NativeKeys map[string]string `json:"nativeKeys,omitempty"`
	Choices    []string          `json:"choices,omitempty"`
}

type NativeTriggerCatalogEntry struct {
	Family                        string                   `json:"family"`
	Identifier                    string                   `json:"identifier"`
	Parameters                    []NativeTriggerParameter `json:"parameters"`
	InputName                     string                   `json:"inputName,omitempty"`
	InputContentItemClass         string                   `json:"inputContentItemClass,omitempty"`
	RequiresOnDeviceConfiguration bool                     `json:"requiresOnDeviceConfiguration"`
}

// NativeTriggerCatalog derives compiler/editor/SDK/documentation metadata from
// the actual forward definitions. It does not certify native event execution.
func NativeTriggerCatalog() []NativeTriggerCatalogEntry {
	var families []string
	for family, spec := range NativeTriggerSpecs {
		if spec.Authorable {
			families = append(families, family)
		}
	}
	sort.Strings(families)
	var catalog = make([]NativeTriggerCatalogEntry, 0, len(families))
	for _, family := range families {
		var spec = NativeTriggerSpecs[family]
		var entry = NativeTriggerCatalogEntry{
			Family: family, Identifier: spec.Identifier,
			InputName: spec.InputName, InputContentItemClass: spec.InputContentItemClass,
			RequiresOnDeviceConfiguration: spec.RequiresOnDeviceConfiguration,
		}
		entry.Parameters = append(entry.Parameters,
			NativeTriggerParameter{Name: "uuid", Scope: "identity", NativeKeys: map[string]string{"ios": "WFTriggerUUID", "macos": "WFTriggerUUID"}},
			NativeTriggerParameter{Name: "platform", Scope: "authoring", Choices: []string{"ios", "macos"}},
		)
		if spec.EventKey != "" {
			entry.Parameters = append(entry.Parameters, NativeTriggerParameter{
				Name: "event", Scope: "parameter",
				NativeKeys: map[string]string{"ios": spec.EventKey, "macos": spec.EventKey},
				Choices:    append([]string(nil), spec.Events...),
			})
		}
		if spec.AppKey != "" {
			entry.Parameters = append(entry.Parameters, NativeTriggerParameter{
				Name: "apps", Scope: "parameter",
				NativeKeys: map[string]string{"ios": spec.AppKey, "macos": spec.AppKey},
			})
		}
		for _, field := range nativeTriggerFields(family, "ios") {
			entry.Parameters = append(entry.Parameters, NativeTriggerParameter{
				Name: field.alias, Scope: "parameter",
				Choices:    append([]string(nil), triggerFieldChoices[field.wire]...),
				NativeKeys: map[string]string{"ios": field.wire, "macos": nativeTriggerFieldKey(family, "macos", field.alias)},
			})
		}
		if spec.RequiresOnDeviceConfiguration {
			entry.Parameters = append(entry.Parameters, NativeTriggerParameter{Name: "configureOnDevice", Scope: "deviceConfiguration"})
		}
		if spec.AllowsUnfilteredSelection {
			entry.Parameters = append(entry.Parameters, NativeTriggerParameter{Name: "all", Scope: "authoring"})
		}
		catalog = append(catalog, entry)
	}
	return catalog
}

func NativeTriggerFingerprint() string {
	var data, _ = json.Marshal(NativeTriggerCatalog())
	var sum = sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
