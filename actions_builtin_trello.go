/*
 * Copyright (c) Cherri
 */

package main

// Trello's bundled actions consume native Board/List references. Their app
// attribution is not an App Intent binding. Optional parameters deliberately
// have no source defaults, so omitted native fields stay absent.
func newCreateTrelloBoardAction() *actionDefinition {
	return &actionDefinition{
		doc: selfDoc{
			title:       "Create Trello Board",
			description: "Creates a Trello board with name and an optional description. Returns the native board for createTrelloList, addTrelloCard, or getTrelloItems. Requires Trello access in Shortcuts.",
			category:    "sharing", subcategory: "Trello",
		},
		identifier: "trello.add.board",
		parameters: []parameterDefinition{
			{name: "name", key: "WFTrelloName", validType: String},
			{name: "description", key: "WFTrelloDescription", validType: String, optional: true},
		},
		outputType: Variable, check: checkTrelloArguments,
	}
}

func newCreateTrelloListAction() *actionDefinition {
	enumerations["trelloPosition"] = []string{"Top", "Bottom"}
	return &actionDefinition{
		doc: selfDoc{
			title:       "Create Trello List",
			description: "Creates a list in a native Trello board reference and returns the list. board accepts a board variable or an earlier board result, not a board name. Omitted position preserves Apple's Top default.",
			category:    "sharing", subcategory: "Trello",
		},
		identifier: "trello.add.list",
		parameters: []parameterDefinition{
			{name: "name", key: "WFTrelloName", validType: String},
			{name: "board", key: "WFTrelloBoard", validType: Variable},
			{name: "position", key: "WFTrelloPosition", validType: String, enum: "trelloPosition", optional: true},
		},
		outputType: Variable, check: checkTrelloArguments,
	}
}

func newAddTrelloCardAction() *actionDefinition {
	enumerations["trelloPosition"] = []string{"Top", "Bottom"}
	return &actionDefinition{
		doc: selfDoc{
			title:       "Add Trello Card",
			description: "Creates a card in the supplied native Trello board and list references. dueDate accepts date text or a date variable through Apple's date text state. Optional position, attachments, and description remain absent when omitted; position then uses Apple's Top default. Returns the native card.",
			category:    "sharing", subcategory: "Trello",
		},
		identifier: "trello.add.card",
		parameters: []parameterDefinition{
			{name: "name", key: "WFTrelloName", validType: String},
			{name: "board", key: "WFTrelloBoard", validType: Variable},
			{name: "list", key: "WFTrelloList", validType: Variable},
			{name: "dueDate", key: "WFTrelloDueDate", validType: String, optional: true},
			{name: "position", key: "WFTrelloCardPosition", validType: String, enum: "trelloPosition", optional: true},
			{name: "attachments", key: "WFTrelloAttachments", validType: Variable, optional: true},
			{name: "description", key: "WFTrelloDescription", validType: String, optional: true},
		},
		outputType: Variable, check: checkTrelloArguments,
	}
}

func newGetTrelloItemsAction() *actionDefinition {
	enumerations["trelloItemType"] = []string{"Boards", "Lists", "Cards"}
	return &actionDefinition{
		doc: selfDoc{
			title:       "Get Trello Items",
			description: "Gets native Trello Boards, Lists, or Cards. Omitted itemType preserves Apple's Boards default. board applies to Lists and Cards; list applies to Cards. Inactive or omitted options are preserved without normalization. Results can feed other Trello actions and item details.",
			category:    "sharing", subcategory: "Trello",
		},
		identifier: "trello.get",
		parameters: []parameterDefinition{
			{name: "itemType", key: "WFTrelloItemType", validType: String, enum: "trelloItemType", optional: true},
			{name: "board", key: "WFTrelloBoard", validType: Variable, optional: true},
			{name: "list", key: "WFTrelloList", validType: Variable, optional: true},
		},
		outputType: Variable, check: checkTrelloArguments,
	}
}

func newGetDetailsOfTrelloItemAction() *actionDefinition {
	enumerations["trelloItemProperty"] = []string{"Description", "URL", "Card Due Date", "Card Attachments", "Name"}
	return &actionDefinition{
		doc: selfDoc{
			title:       "Get Details of Trello Item",
			description: "Gets the selected native property of Trello board, list, or card input. Card Due Date and Card Attachments apply to cards. The output content depends on the selected property; unknown future property names remain available through exact native import.",
			category:    "sharing", subcategory: "Trello",
		},
		identifier: "properties.trello",
		parameters: []parameterDefinition{
			{name: "item", key: "WFInput", validType: Variable},
			{name: "property", key: "WFContentItemPropertyName", validType: String, enum: "trelloItemProperty"},
		},
		outputType: Variable, check: checkTrelloArguments,
	}
}

// These exact enum pickers use WFStringSubstitutableState. Their dynamic
// values use the original reference serializer, not a text interpolation.
func isTrelloEnumParameter(identifier, key string) bool {
	switch identifier {
	case "is.workflow.actions.trello.add.list":
		return key == "WFTrelloPosition"
	case "is.workflow.actions.trello.add.card":
		return key == "WFTrelloCardPosition"
	case "is.workflow.actions.trello.get":
		return key == "WFTrelloItemType"
	case "is.workflow.actions.properties.trello":
		return key == "WFContentItemPropertyName"
	default:
		return false
	}
}

func checkTrelloArguments(args []actionArgument, definition *actionDefinition) {
	for i, arg := range args {
		if i >= len(definition.parameters) {
			continue
		}
		param := definition.parameters[i]
		if arg.valueType == Nil || arg.value == nil {
			if !param.optional {
				parserError("argument '" + param.name + "' is required and cannot be nil.")
			}
			continue
		}
		if param.validType == Variable && arg.valueType != Variable && arg.valueType != Action {
			parserError("Trello argument '" + param.name + "' requires a native content reference, not a literal value.")
			continue
		}
		kind := trelloArgumentReferenceKind(arg)
		if kind == "" {
			continue
		}
		switch param.key {
		case "WFTrelloBoard", "WFTrelloList", "WFTrelloPosition", "WFTrelloCardPosition", "WFTrelloItemType", "WFContentItemPropertyName":
			switch kind {
			case "ActionOutput", "Variable", "ExtensionInput", "TriggerOutput", "Ask":
			default:
				parserError("Trello argument '" + param.name + "' does not support the native reference kind '" + kind + "'.")
			}
		case "WFTrelloAttachments", "WFInput":
			if kind == "Ask" {
				parserError("Trello argument '" + param.name + "' requires a content reference; Ask is not supported.")
			}
		}
	}
}

// Validation reads symbolic identity without serializing, coercing, resolving
// provider data or assigning output UUIDs. Unknown runtime content stays a
// reference; Board/List record bodies and account identifiers are never built.
func trelloArgumentReferenceKind(arg actionArgument) string {
	if arg.valueType == Action {
		return "ActionOutput"
	}
	v, ok := arg.value.(varValue)
	if arg.valueType != Variable || !ok {
		return ""
	}
	if v.descriptor != nil && v.descriptor.Kind != "" {
		return v.descriptor.Kind
	}
	if name, ok := v.value.(string); ok {
		if global, found := globals[name]; found {
			return global.variableType
		}
		if resolved, found := getVariableValue(name); found && resolved != nil && resolved.descriptor != nil && resolved.descriptor.Kind != "" {
			return resolved.descriptor.Kind
		}
	}
	return "Variable"
}

// Reference-only pickers must reject literal authoring before the original
// frontend turns general content literals into synthetic producer actions.
func isTrelloContentReferenceParameter(identifier, key string) bool {
	switch identifier {
	case "is.workflow.actions.trello.add.list":
		return key == "WFTrelloBoard"
	case "is.workflow.actions.trello.add.card":
		return key == "WFTrelloBoard" || key == "WFTrelloList" || key == "WFTrelloAttachments"
	case "is.workflow.actions.trello.get":
		return key == "WFTrelloBoard" || key == "WFTrelloList"
	case "is.workflow.actions.properties.trello":
		return key == "WFInput"
	default:
		return false
	}
}

func checkTrelloReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	if !isTrelloContentReferenceParameter(getFullActionIdentifier(), parameter.key) {
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("Trello argument '" + parameter.name + "' requires a native content reference, not a literal value.")
	}
}
