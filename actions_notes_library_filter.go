package main

// Preserve the upstream three-argument contract at
// 0a56df7d2072f61b94cc2be3ffd0486ce33678c3. The separate native predicate
// callable retains its independently optional Apple fields.
func newNotesLibraryFilterAction() *actionDefinition {
	enumerations["notesSortBy"] = []string{"Creation Date", "Folder", "Last Modified Date", "Name", "Random"}
	enumerations["notesOrderings"] = []string{"Latest First", "Oldest First", "A to Z", "Z to A", "Ascending", "Descending"}
	return &actionDefinition{
		builtin: true,
		doc: selfDoc{
			title:       "Filter Notes",
			description: "Get notes from the Notes library, sorted by sortBy in orderBy order, up to limit notes. Preserves the original upstream three-argument API. Use filterNotesNative for the separate explicit native predicate contract.",
			category:    "documents",
			subcategory: "Notes",
		},
		identifier: "filter.notes",
		parameters: []parameterDefinition{
			{name: "sortBy", key: "WFContentItemSortProperty", validType: String, enum: "notesSortBy", optional: true},
			{name: "orderBy", key: "WFContentItemSortOrder", validType: String, enum: "notesOrderings", optional: true},
			{name: "limit", key: "WFContentItemLimitNumber", validType: Integer, optional: true},
		},
		outputType: Arr,
		appendParamsFunc: func(args []actionArgument) map[string]any {
			return map[string]any{
				"WFContentItemLimitEnabled": len(args) > 2 && args[2].value != nil,
			}
		},
		emittedKeys: []string{"WFContentItemLimitEnabled"},
	}
}
