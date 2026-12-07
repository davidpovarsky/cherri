package main

// Notes exposes a classic action identifier with a native App Intent descriptor.
// The descriptor and the enum case identifiers below come from Apple's bundled
// ActionItems.wflow and the retained macOS ToolKit registration, respectively.
func newNotesFilterAction() *actionDefinition {
	enumerations["appleNotesFilterSortProperty"] = []string{"Creation Date", "Folder", "Last Modified Date", "Name", "Random"}
	enumerations["appleNotesFilterCompoundType"] = []string{"0", "1"}
	enumerations["appleNotesFilterSource"] = []string{"Library"}
	return &actionDefinition{
		doc: selfDoc{
			title:       "Find Notes",
			description: "Finds Notes using a compile-time predicate table. Optional native fields remain omitted unless supplied; compoundType is 0 for Any or 1 for All.",
			category:    "documents",
			subcategory: "Notes",
		},
		identifier: "filter.notes",
		appIntent: appIntent{
			name:                      "Notes",
			bundleIdentifier:          "com.apple.mobilenotes",
			appIntentIdentifier:       "NoteEntity",
			legacyAppleTeamIdentifier: true,
			requiresAppInstallation:   requiresAppInstallation(true),
		},
		parameters: []parameterDefinition{
			{name: "filter", key: "WFContentItemFilter", validType: Variable, optional: true, compileTimeMetadata: true},
			{name: "sortBy", key: "WFContentItemSortProperty", validType: String, enum: "appleNotesFilterSortProperty", optional: true},
			{name: "sortOrder", key: "WFContentItemSortOrder", validType: String, optional: true},
			{name: "limitEnabled", key: "WFContentItemLimitEnabled", validType: Bool, optional: true},
			{name: "limitNumber", key: "WFContentItemLimitNumber", validType: Float, optional: true},
			{name: "compoundType", key: "WFCompoundType", validType: String, enum: "appleNotesFilterCompoundType", optional: true},
			{name: "source", key: "WFContentItemInputParameter", validType: String, enum: "appleNotesFilterSource", optional: true},
		},
		outputType:       Variable,
		makeParams:       makeNotesFilterParams,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	}
}

func notesFilterArgumentPresent(args []actionArgument, index int) bool {
	return len(args) > index && args[index].valueType != Nil
}

// The original filter builder unwraps one directly bound value. Match that
// boundary rather than recursively resolving aliases or evaluating a runtime
// Dictionary as if it were a compile-time predicate specification.
func notesFilterMetadataArgument(arg actionArgument) any {
	value := arg.value
	kind := arg.valueType
	switch arg.valueType {
	case Dict, Arr:
	case Variable:
		ref, ok := arg.value.(varValue)
		if !ok || (ref.variableType != "" && ref.variableType != "Variable") || !notesFilterPlainMetadataValue(ref) {
			panic("filterNotesNative filter requires literal or directly bound immutable predicate metadata; runtime references and Ask are unsupported")
		}
		name, ok := ref.value.(string)
		if !ok {
			panic("filterNotesNative filter requires a direct immutable metadata binding")
		}
		binding, ok := variables[name]
		if !ok || !binding.constant || !notesFilterPlainMetadataValue(binding) ||
			(binding.valueType != Dict && binding.valueType != Arr) {
			panic("filterNotesNative filter requires literal or directly bound immutable predicate metadata; aliases and runtime values are unsupported")
		}
		value = binding.value
		kind = binding.valueType
	default:
		panic("filterNotesNative filter requires a compile-time dictionary or predicate list")
	}
	switch v := value.(type) {
	case map[string]any:
		if kind != Dict {
			panic("filterNotesNative filter dictionary metadata has an inconsistent declared type")
		}
		if _, present := v["compound"]; present {
			panic("filterNotesNative requires the separate compoundType argument: 0 is Any and 1 is All; embedded compound is unsupported")
		}
		if _, present := v["WFCompoundType"]; present {
			panic("filterNotesNative requires the separate compoundType argument; WFCompoundType must not be embedded in the filter table")
		}
	case []any, []map[string]any:
		if kind != Arr {
			panic("filterNotesNative filter list metadata has an inconsistent declared type")
		}
	default:
		panic("filterNotesNative filter requires a compile-time dictionary or predicate list")
	}
	return value
}

func notesFilterPlainMetadataValue(value varValue) bool {
	return value.descriptor == nil && value.selected == nil && value.getAs == "" &&
		value.coerce == "" && !value.coerceFirst && !value.repeatItem && value.prompt == ""
}

func makeNotesFilterParams(args []actionArgument) map[string]any {
	if notesFilterArgumentPresent(args, 0) {
		notesFilterMetadataArgument(args[0])
	}
	params := make(map[string]any)
	makeActionParams(args, params)

	// Notes' native enum is 0=Any/1=All. Its original gallery action omits
	// WFCompoundType. Do not inherit the generic builder's implicit value.
	if !notesFilterArgumentPresent(args, 5) {
		delete(params, "WFCompoundType")
	}

	// The shared builder enables limits when it sees a limit number. These
	// are two independent, optional Notes fields; preserve explicit false
	// and omission through the existing argument encoder.
	if notesFilterArgumentPresent(args, 3) {
		params["WFContentItemLimitEnabled"] = argumentValue(args, 3)
	} else {
		delete(params, "WFContentItemLimitEnabled")
	}
	return params
}
