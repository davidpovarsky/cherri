package main

import "slices"

// macOS 27 parameter-encodings.json and encoding-table.json bind these
// reference slots to token strings (also confirmed by run 44696174000).
// The event alert uses VariableString state, the reminder alert DateField.
// Each needs the same envelope. Ordinary text parameters already use it.
var dateTokenFields = map[string][]string{
	"is.workflow.actions.gettimebetweendates":                                        {"WFTimeUntilFromDate", "WFInput"},
	"is.workflow.actions.addnewevent":                                                {"WFCalendarItemStartDate", "WFCalendarItemEndDate", "WFAlertCustomTime"},
	"is.workflow.actions.addnewreminder":                                             {"WFAlertCustomTime"},
	"is.workflow.actions.converttimezone":                                            {"Date"},
	"com.apple.UniversalAccess.UASettingsShortcuts.UASetBackgroundSoundsTimerIntent": {"endInterval"},
	"is.workflow.actions.setters.calendarevents":                                     {"WFCalendarEventContentItemStartDate", "WFCalendarEventContentItemEndDate"},
	"is.workflow.actions.setters.reminders":                                          {"WFReminderContentItemDueDate"},
}

func canonicalDateFieldValue(identifier, key string, arg actionArgument) (any, bool) {
	if !slices.Contains(dateTokenFields[identifier], key) {
		return nil, false
	}
	// Re-parsing an Ask reference as {Ask} would discard its authored prompt.
	if v, ok := arg.value.(varValue); ok && v.prompt != "" {
		if ref, ok := paramValue(arg, Variable).(WFTextTokenAttachment); ok {
			return requireComparisonText(ref), true
		}
	}
	return paramValue(arg, String), true
}

// Setters choose the wire key after argument processing. Preserve their
// existing handling of omitted and literal values.
func writeDateSetter(params map[string]any, key string, args []actionArgument, value any) {
	if len(args) >= 3 && args[2].valueType == Variable {
		if token, ok := canonicalDateFieldValue(getFullActionIdentifier(), key, args[2]); ok {
			value = token
		}
	}
	params[key] = value
}
