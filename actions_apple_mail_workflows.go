package main

// This profile is bound to the installed Mail metadata and the original
// WFLinkActionProvider descriptors retained in testdata/apple-mail-workflows-native.
// Entity identifiers, account selections and recipient objects are supplied by
// native references; this compiler never invents or queries them.
type appleMailWorkflowParameter struct {
	definition parameterDefinition
	profile    string
}
type appleMailWorkflowDefinition struct {
	title, description, nativeOutput string
	parameters                       []appleMailWorkflowParameter
}

func appleMailParameter(name, key, profile string, optional bool) appleMailWorkflowParameter {
	kind := Variable
	switch profile {
	case "array":
		kind = Arr
	case "text", "date", "flag":
		kind = String
	case "bool":
		kind = Bool
	}
	p := parameterDefinition{name: name, key: key, validType: kind, optional: optional}
	if profile == "flag" {
		p.enum = "appleMailFlagColor"
	}
	return appleMailWorkflowParameter{definition: p, profile: profile}
}

var appleMailWorkflowDefinitions = map[string]appleMailWorkflowDefinition{
	"ArchiveMessageIntent": {
		title: "Archive Mail Messages", description: "Authors Apple's Archive Message intent for native Mail message references.", nativeOutput: "MailMessageEntity[]",
		parameters: []appleMailWorkflowParameter{
			appleMailParameter("messages", "entities", "array", false),
		},
	},
	"ComposeMessageIntent": {
		title: "Compose Mail Draft", description: "Authors Apple's Compose Message intent. Its recipients and attachments have native empty-array defaults; omission preserves those defaults.", nativeOutput: "DraftMessageEntity",
		parameters: []appleMailWorkflowParameter{
			appleMailParameter("to", "to", "recipients", true),
			appleMailParameter("cc", "cc", "recipients", true),
			appleMailParameter("bcc", "bcc", "recipients", true),
			appleMailParameter("subject", "subject", "text", true),
			appleMailParameter("body", "body", "text", true),
			appleMailParameter("account", "account", "entity", true),
			appleMailParameter("attachments", "attachments", "array", true),
		},
	},
	"DeleteDraftIntent": {
		title: "Delete Mail Drafts", description: "Authors Apple's Delete Draft intent for native draft references.",
		parameters: []appleMailWorkflowParameter{appleMailParameter("drafts", "entities", "array", false)},
	},
	"DeleteMessageIntent": {
		title: "Delete Mail Messages", description: "Authors Apple's Delete Message intent for native Mail message references.", nativeOutput: "MailMessageEntity[]",
		parameters: []appleMailWorkflowParameter{appleMailParameter("messages", "entities", "array", false)},
	},
	"ForwardMessageIntent": {
		title: "Forward Mail Message", description: "Authors Apple's Forward Message intent for a native MailMessageEntity reference. Recipients and attachments retain Apple's declared empty defaults.", nativeOutput: "DraftMessageEntity",
		parameters: []appleMailWorkflowParameter{
			appleMailParameter("message", "target", "entity", false),
			appleMailParameter("to", "to", "recipients", true),
			appleMailParameter("cc", "cc", "recipients", true),
			appleMailParameter("bcc", "bcc", "recipients", true),
			appleMailParameter("subject", "subject", "text", true),
			appleMailParameter("body", "body", "text", true),
			appleMailParameter("account", "account", "entity", true),
			appleMailParameter("attachments", "attachments", "array", true),
		},
	},
	"ReplyMessageIntent": {
		title: "Reply to Mail Message", description: "Authors Apple's Reply Message intent for a native MailMessageEntity reference. Omitted replyAll retains Apple's declared default; false remains explicit.", nativeOutput: "DraftMessageEntity",
		parameters: []appleMailWorkflowParameter{
			appleMailParameter("message", "target", "entity", false),
			appleMailParameter("to", "to", "recipients", true),
			appleMailParameter("cc", "cc", "recipients", true),
			appleMailParameter("bcc", "bcc", "recipients", true),
			appleMailParameter("subject", "subject", "text", true),
			appleMailParameter("body", "body", "text", true),
			appleMailParameter("account", "account", "entity", true),
			appleMailParameter("attachments", "attachments", "array", true),
			appleMailParameter("replyAll", "isReplyAll", "bool", true),
		},
	},
	"SaveDraftIntent": {
		title: "Save Mail Draft", description: "Authors Apple's Save Draft intent from a native DraftMessageEntity reference.", nativeOutput: "DraftMessageEntity",
		parameters: []appleMailWorkflowParameter{
			appleMailParameter("draft", "target", "entity", false),
		},
	},
	"SendDraftIntent": {
		title: "Send Mail Draft", description: "Authors Apple's Send Draft intent. scheduledAt accepts a native date reference through the original text-token date field carrier.",
		parameters: []appleMailWorkflowParameter{
			appleMailParameter("draft", "target", "entity", false),
			appleMailParameter("scheduledAt", "sendLaterDate", "date", true),
		},
	},
	"SendMail": {
		title: "Send Mail Message", description: "Authors Apple's distinct Send an Email intent. to, cc and bcc require native MailAddresseeEntity references or explicit empty arrays; account uses MailAccountEntity and inReplyTo uses MailMessage. These differ from the draft-composer entity types.",
		parameters: []appleMailWorkflowParameter{
			appleMailParameter("to", "to", "array", false),
			appleMailParameter("cc", "cc", "array", false),
			appleMailParameter("bcc", "bcc", "array", false),
			appleMailParameter("attachments", "attachments", "array", false),
			appleMailParameter("subject", "subject", "text", true),
			appleMailParameter("body", "body", "text", true),
			appleMailParameter("account", "account", "entity", true),
			appleMailParameter("inReplyTo", "inReplyTo", "entity", true),
		},
	},
	"SetMailMessageIsRead": {
		title: "Set Mail Message Read", description: "Authors Apple's Mark Email Read intent for a native MailMessage reference and an explicit Boolean or native Boolean reference.",
		parameters: []appleMailWorkflowParameter{
			appleMailParameter("message", "message", "entity", false),
			appleMailParameter("read", "read", "bool", false),
		},
	},
	"UnsubscribeMessageIntent": {
		title: "Unsubscribe Mail Messages", description: "Authors Apple's Unsubscribe Message intent for native MailMessageEntity references.",
		parameters: []appleMailWorkflowParameter{
			appleMailParameter("messages", "messages", "array", false),
		},
	},
	"UpdateMessageIntent": {
		title: "Update Mail Messages", description: "Authors Apple's Update Message intent with independent read, flag, junk, native flag-color and mailbox fields. Inactive fields and explicit false values are preserved.", nativeOutput: "MailMessageEntity[]",
		parameters: []appleMailWorkflowParameter{
			appleMailParameter("messages", "target", "array", false),
			appleMailParameter("read", "isRead", "bool", true),
			appleMailParameter("flagged", "isFlagged", "bool", true),
			appleMailParameter("junk", "isJunk", "bool", true),
			appleMailParameter("flagColor", "flagColor", "flag", true),
			appleMailParameter("mailbox", "mailbox", "entity", true),
		},
	},
}

func newAppleMailWorkflowAction(intent string) *actionDefinition {
	spec, found := appleMailWorkflowDefinitions[intent]
	if !found {
		panic("unknown curated Mail intent: " + intent)
	}
	if intent == "UpdateMessageIntent" {
		enumerations["appleMailFlagColor"] = []string{"red", "orange", "yellow", "green", "blue", "purple", "gray", "defaultColor"}
	}
	parameters := make([]parameterDefinition, len(spec.parameters))
	for i, p := range spec.parameters {
		parameters[i] = p.definition
	}
	var output tokenType
	if spec.nativeOutput != "" {
		output = Variable
	}
	return &actionDefinition{
		doc: selfDoc{
			title:       spec.title,
			description: spec.description + " Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.",
			category:    "sharing", subcategory: "Mail",
		},
		appIdentifier:    "com.apple.mail",
		identifier:       intent,
		appIntent:        appleAppIntent("Mail", "com.apple.mail", intent),
		parameters:       parameters,
		outputType:       output,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
		check:            checkAppleMailWorkflowArguments,
	}
}

func appleMailWorkflowParameterProfile(identifier, key string) string {
	for intent, spec := range appleMailWorkflowDefinitions {
		if identifier != "com.apple.mail."+intent {
			continue
		}
		for _, p := range spec.parameters {
			if p.definition.key == key {
				return p.profile
			}
		}
	}
	return ""
}

func isAppleMailWorkflowEnumParameter(identifier, key string) bool {
	return identifier == "com.apple.mail.UpdateMessageIntent" && key == "flagColor"
}

func appleMailWorkflowEmptyArray(argument actionArgument) bool {
	if argument.valueType != Arr {
		return false
	}
	items, ok := argument.value.([]any)
	return ok && len(items) == 0
}

// This is intentionally exact to the curated Mail action and parameter pairs.
// Native entity selections and dates cannot be replaced with promoted literals.
// Empty native arrays are admitted only in the original ordinary-array positions.
// Composer recipients use native references, including the original emailAddress
// action output; a raw empty array is not a serialized recipient field.
func checkAppleMailWorkflowReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	profile := appleMailWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
	switch profile {
	case "array":
		if appleMailWorkflowEmptyArray(argument) {
			return
		}
	case "recipients", "entity", "date":
	default:
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("Mail argument '" + parameter.name + "' requires a native reference; only array fields also accept an explicit empty array.")
	}
}

// V2's original semantic adapter passes interpolated text as this exact typed
// carrier. Keep it intact; native enum/entity/date slots do not inherit it.
func appleMailWorkflowTextArgument(argument actionArgument) bool {
	if argument.valueType != String && argument.valueType != RawString {
		return false
	}
	switch value := argument.value.(type) {
	case string:
		if argument.valueType == String {
			// Inspect the identifiers using the original Legacy interpolation
			// grammar and reference resolver; leave serialization untouched.
			for _, match := range collectInlineVarRegex.FindAllStringSubmatch(value, -1) {
				kind := trelloArgumentReferenceKind(actionArgument{valueType: Variable, value: varValue{value: match[1]}})
				switch kind {
				case "ActionOutput", "ExtensionInput", "Variable":
				default:
					return false
				}
			}
		}
		return true
	case WFTextTokenString:
		if argument.valueType != String || value.WFSerializationType != "WFTextTokenString" || len(value.Value.AttachmentsByRange) == 0 {
			return false
		}
		for _, reference := range value.Value.AttachmentsByRange {
			switch reference.Type {
			case "ActionOutput", "ExtensionInput", "Variable":
			default:
				return false
			}
		}
		return true
	}
	return false
}

func checkAppleMailWorkflowArguments(args []actionArgument, definition *actionDefinition) {
	identifier := getFullActionIdentifier()
	for i, argument := range args {
		if i >= len(definition.parameters) {
			continue
		}
		parameter := definition.parameters[i]
		profile := appleMailWorkflowParameterProfile(identifier, parameter.key)
		if profile == "" {
			continue
		}
		if argument.valueType == Nil || argument.value == nil {
			if !parameter.optional {
				parserError("Mail argument '" + parameter.name + "' is required and cannot be nil.")
			}
			continue
		}
		if profile == "array" && appleMailWorkflowEmptyArray(argument) {
			continue
		}
		if kind := trelloArgumentReferenceKind(argument); kind != "" {
			switch kind {
			case "ActionOutput", "ExtensionInput", "Variable":
				continue
			default:
				parserError("Mail argument '" + parameter.name + "' does not support the qualified native reference kind '" + kind + "'.")
			}
		}
		switch profile {
		case "array", "recipients", "entity", "date":
			parserError("Mail argument '" + parameter.name + "' requires a native reference; entity/account/recipient literals are not synthesized.")
		case "bool":
			if argument.valueType != Bool {
				parserError("Mail argument '" + parameter.name + "' requires an actual Boolean or qualified native reference.")
			}
		case "text":
			if !appleMailWorkflowTextArgument(argument) {
				parserError("Mail argument '" + parameter.name + "' requires original text or a qualified text reference.")
			}
		case "flag":
			if _, ok := argument.value.(string); !ok || (argument.valueType != String && argument.valueType != RawString) {
				parserError("Mail argument '" + parameter.name + "' requires text or a qualified native reference.")
			}
		}
	}
}

// Only a complete, already qualified single-reference date token can become a
// direct source reference. Original serializers and whole-workflow verification
// still decide whether that reference reproduces the original native graph.
func appleMailWorkflowDateReference(identifier, key string, raw any) (map[string]any, bool) {
	if identifier != "com.apple.mail.SendDraftIntent" || key != "sendLaterDate" {
		return nil, false
	}
	token, ok := raw.(map[string]any)
	if !ok || len(token) != 2 || token["WFSerializationType"] != "WFTextTokenString" {
		return nil, false
	}
	value, ok := token["Value"].(map[string]any)
	if !ok || len(value) != 2 || value["string"] != "\uFFFC" {
		return nil, false
	}
	ranges, ok := value["attachmentsByRange"].(map[string]any)
	if !ok || len(ranges) != 1 {
		return nil, false
	}
	reference, ok := ranges["{0, 1}"].(map[string]any)
	if !ok {
		return nil, false
	}
	switch reference["Type"] {
	case "ExtensionInput":
		if len(reference) != 1 {
			return nil, false
		}
	case "Variable":
		name, ok := reference["VariableName"].(string)
		if !ok || name == "" || len(reference) != 2 {
			return nil, false
		}
	case "ActionOutput":
		id, ok := reference["OutputUUID"].(string)
		if !ok || id == "" || (len(reference) != 2 && len(reference) != 3) {
			return nil, false
		}
		if len(reference) == 3 {
			if _, ok := reference["OutputName"].(string); !ok {
				return nil, false
			}
		}
	default:
		return nil, false
	}
	return reference, true
}
