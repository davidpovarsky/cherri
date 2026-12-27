package main

// Keep source spellings accepted by older Cherri versions while emitting the
// enum IDs in macos-27/builtin-actions.json and toolkit-registry.json.
var appleLiteralAliases = map[string]map[string]map[string]string{
	"is.workflow.actions.math":                      {"WFScientificMathOperation": {"х^3": "x^3", "x^у": "x^y", "In(x)": "ln(x)", "cos(X)": "cos(x)"}},
	"is.workflow.actions.round":                     {"WFRoundTo": {"Hundreds": "Hundreds Place", "Tens": "Tens Place", "Integer": "Ones Place", "Ten-Thousandths": "Ten Thousandths", "Hundred-Thousandths": "Hundred Thousandths", "Ten-Millionths": "Ten Millionths", "Hundred-Millionths": "Hundred Millionths", "10^": "10 ^"}},
	"is.workflow.actions.format.filesize":           {"WFFileSizeFormat": {"Closest Unit": "Automatic", "Kilobytes": "KB", "Megabytes": "MB", "Gigabytes": "GB", "Terabytes": "TB", "Petabytes": "PB", "Exabytes": "EB", "Zettabytes": "ZB", "Yottabytes": "YB or Higher"}},
	"is.workflow.actions.addnewreminder":            {"WFAlertCondition": {"When Arriving": "When I Arrive", "When Leaving": "When I Leave"}},
	"is.workflow.actions.getwifi":                   {"WFEthernetDetail": {"Router": "Router IP"}},
	"is.workflow.actions.overlaytext":               {"WFTextPosition": {"Custom": "Custom Position"}},
	"is.workflow.actions.encodemedia":               {"WFMediaSize": {"640×480": "640x480", "960×540": "960x540", "1280×720": "1280x720", "1920×1080": "1920x1080", "3840×2160": "3840x2160", "HEVC 1920×1080": "HEVC 1920x1080"}},
	"is.workflow.actions.properties.calendarevents": {"WFContentItemPropertyName": {"Is Canceled": "Canceled"}},
	"is.workflow.actions.properties.music":          {"WFContentItemPropertyName": {"Track Number": "Album Track #", "Disc Number": "Disc #"}},
	"is.workflow.actions.setairdropreceiving":       {"WFAirDropState": {"No One": "Off"}},
	"is.workflow.actions.dictatetext":               {"WFSpeechLanguage": {"jp-JP": "ja-JP", "vn-VN": "vi-VN"}},
	"is.workflow.actions.text.translate":            {"WFSelectedLanguage": {"jp_JP": "ja_JP", "vn_VN": "vi_VN"}, "WFSelectedFromLanguage": {"jp_JP": "ja_JP", "vn_VN": "vi_VN"}},
}

func appleLiteralValue(identifier, key string, arg actionArgument) (string, bool) {
	if identifier == "is.workflow.actions.addnewreminder" && key == "WFAlertEnabled" && arg.valueType == Bool {
		if enabled, ok := arg.value.(bool); ok {
			if enabled {
				return "Alert", true
			}
			return "No Alert", true
		}
	}
	if arg.valueType != String && arg.valueType != RawString {
		return "", false
	}
	value, ok := arg.value.(string)
	if !ok {
		return "", false
	}
	wire, found := appleLiteralAliases[identifier][key][value]
	return wire, found
}
