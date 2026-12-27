package main

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

var rawActionVariableValueRegex = regexp.MustCompile(`^\$\{@?.*}$`)

func defineRawAction() {
	actions["rawAction"] = &actionDefinition{
		parameters: []parameterDefinition{
			{
				name:      "identifier",
				validType: String,
			},
			{
				name:      "parameters",
				optional:  true,
				validType: Dict,
			},
			{
				name:      "envelope",
				optional:  true,
				validType: Dict,
			},
		},
		makeParams: func(args []actionArgument) map[string]any {
			if envelope, provided, err := rawLegacyActionEnvelope(args); provided {
				if err != nil {
					exit(err.Error())
				}
				if params, ok := envelope["WFWorkflowActionParameters"].(map[string]any); ok {
					return deepClonePlistMap(params)
				}
				return map[string]any{}
			}
			if len(args) == 1 || args[1].valueType == Nil {
				return map[string]any{}
			}
			if raw, ok := args[1].value.(rawPlistDict); ok {
				return deepClonePlistMap(raw.Data)
			}

			var params, ok = getArgValue(args[1]).(map[string]any)
			if !ok {
				exit("rawAction parameters must be a dictionary. Use {} or omit the second argument.")
			}
			params = deepClonePlistMap(params)
			handleRawParams(params)

			return params
		},
		outputType: Variable,
	}
}

func handleRawParams(params map[string]any) {
	for key, value := range params {
		if key == "WFWorkflow" {
			continue
		}
		if key == "WFVariableName" {
			if varName, ok := value.(string); ok && varName != "" {
				if _, exists := variables[varName]; !exists {
					variables[varName] = varValue{
						variableType: "Variable",
						value:        varName,
					}
				}
			}
		}
		if key == "AppIntentDescriptor" || key == "IntentAppDefinition" {
			params[key] = normalizeNativeDescriptor(value)
			continue
		}
		params[key] = normalizeRawActionParamValue(value)
	}
}

func isPlainNativeDictionary(v map[string]any) bool {
	if _, ok := v["AppIntentIdentifier"]; ok {
		return true
	}
	if _, ok := v["ActionRequiresAppInstallation"]; ok {
		return true
	}
	if _, ok := v["BundleIdentifier"]; ok {
		if _, ok2 := v["TeamIdentifier"]; ok2 {
			return true
		}
	}
	if _, ok := v["fileLocation"]; ok {
		return true
	}
	return false
}

func normalizeNativeDescriptor(value any) any {
	if value == nil {
		return nil
	}
	switch m := value.(type) {
	case map[string]any:
		res := make(map[string]any, len(m))
		for k, v := range m {
			res[k] = normalizeNativeScalar(v)
		}
		return res
	default:
		return value
	}
}

func normalizeNativeScalar(v any) any {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case string:
		if strings.EqualFold(val, "true") {
			return true
		}
		if strings.EqualFold(val, "false") {
			return false
		}
		return val
	case map[string]any:
		return normalizeNativeDescriptor(val)
	default:
		return val
	}
}

func normalizeRawActionParamValue(value any) any {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case varValue:
		return variableValue(v)
	case string:
		if !strings.ContainsAny(v, "{}") {
			return value
		}
		if rawActionVariableValueRegex.MatchString(v) {
			return variableValue(varValue{
				value: strings.Trim(v, "${@}"),
			})
		}
		return attachmentValues(v)
	case map[string]any:
		if _, hasType := v["WFSerializationType"]; hasType {
			return v
		}
		if native, isNative := nativeRawValue(v); isNative {
			return normalizeNativeRawValue(native)
		}
		if file, isFile := rawFileValue(v); isFile {
			return makeRawFileValue(normalizeRawActionParamValue(file))
		}
		if isPlainNativeDictionary(v) {
			return normalizeNativeDescriptor(v)
		}
		var normalized any = normalizeRawActionDictionary(v)
		return makeDictionaryValue(&normalized)
	case []any:
		return makeRawActionArrayValue(v)
	default:
		return value
	}
}

// nativeRawKey marks a dictionary or list of a raw action that Shortcuts stores
// as it is: {"$native": {"isCurrentLocation": true}}. Without it, both are
// stored as the values of a Dictionary or List action.
const nativeRawKey = "$native"

func nativeRawValue(value map[string]any) (native any, marked bool) {
	native, marked = value[nativeRawKey]
	return native, marked && len(value) == 1
}

// rawFileKey marks a form value that is sent as a file: {"$file": "${photo}"}.
const rawFileKey = "$file"

func rawFileValue(value map[string]any) (file any, marked bool) {
	file, marked = value[rawFileKey]
	return file, marked && len(value) == 1
}

func makeRawFileValue(file any) map[string]any {
	return map[string]any{
		"Value":               file,
		"WFSerializationType": "WFTokenAttachmentParameterState",
	}
}

// normalizeNativeRawValue only replaces the references in a native value.
func normalizeNativeRawValue(value any) any {
	switch v := value.(type) {
	case string:
		return normalizeRawActionParamValue(v)
	case map[string]any:
		if _, hasType := v["WFSerializationType"]; hasType {
			return v
		}
		var native = make(map[string]any, len(v))
		for key, item := range v {
			native[key] = normalizeNativeRawValue(item)
		}
		return native
	case []any:
		var native = make([]any, len(v))
		for index, item := range v {
			native[index] = normalizeNativeRawValue(item)
		}
		return native
	default:
		return value
	}
}

// needsNativeRawKey reports whether a parameter would be stored in another form without the key.
func needsNativeRawKey(key string, value any) bool {
	switch v := value.(type) {
	case map[string]any:
		return key != "WFWorkflow" && key != "AppIntentDescriptor" && key != "IntentAppDefinition" &&
			isPlainDictionaryValue(v) && !isPlainNativeDictionary(v)
	case []any:
		return true
	}
	return false
}

func normalizeRawActionDictionary(value map[string]any) map[string]any {
	var normalized = make(map[string]any, len(value))
	for key, item := range value {
		normalized[key] = normalizeRawActionParamValue(item)
	}
	return normalized
}

func makeRawActionArrayValue(value []any) WFArrayValue {
	var items = make([]WFDictionaryFieldValueItem, 0, len(value))
	for _, item := range value {
		items = append(items, makeDictionaryItem("", normalizeRawActionParamValue(item)))
	}
	return makeArrayValue(items)
}

// JSON normally prints an integral real as an integer token. Keep its lexical
// kind so the native-parameter decoder can preserve it without rewriting any
// symbolic references or converting the whole action to an opaque payload.
func rawActionJSONNumbers(value any) any {
	switch number := value.(type) {
	case float64:
		var text = strconv.FormatFloat(number, 'g', -1, 64)
		if !strings.ContainsAny(text, ".eE") {
			text += ".0"
		}
		return json.Number(text)
	case float32:
		return rawActionJSONNumbers(float64(number))
	case map[string]any:
		var result = make(map[string]any, len(number))
		for key, child := range number {
			result[key] = rawActionJSONNumbers(child)
		}
		return result
	case []any:
		var result = make([]any, len(number))
		for index, child := range number {
			result[index] = rawActionJSONNumbers(child)
		}
		return result
	default:
		return value
	}
}

// Raw action keys are compile-time metadata. Snapshot the current literal,
// or read the declared fields from the actual runtime dictionary after a write.
func legacyRawParameters(arg actionArgument) actionArgument {
	var ref, _ = argAsVarValue(arg)
	var name, _ = ref.value.(string)
	var known = legacyKnownArgument(arg)
	if _, ok := known.value.(map[string]any); ok {
		return known
	}
	var fields, _ = getArgValue(arg).(map[string]any)
	if fields == nil || ref.getAs != "" || ref.coerce != "" {
		parserError("rawAction parameters need a literal dictionary. Use {} or omit the second argument.")
	}
	var params = make(map[string]any, len(fields))
	for key := range fields {
		params[key] = varValue{value: name, valueType: Dict, getAs: key}
	}
	legacyFlowDiagnostic(false, "rawAction parameters need a literal dictionary. Use {} or omit the second argument.")
	return actionArgument{valueType: Dict, value: params}
}
