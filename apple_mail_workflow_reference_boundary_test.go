package main

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"howett.net/plist"
)

// Independent source fixtures for the 33 exact native reference positions.
// These cases do not inspect the implementation's reference allowlist.
type appleMailBoundaryDefinition struct {
	callable, intent string
	labels           []string
	required         map[string]string
}

var appleMailBoundaryDefinitions = []appleMailBoundaryDefinition{
	{"archiveMailMessages", "ArchiveMessageIntent", []string{"messages", "showWhenRun"}, map[string]string{"messages": "ShortcutInput"}},
	{"composeMailDraft", "ComposeMessageIntent", []string{"to", "cc", "bcc", "subject", "body", "account", "attachments"}, map[string]string{}},
	{"deleteMailDrafts", "DeleteDraftIntent", []string{"drafts"}, map[string]string{"drafts": "ShortcutInput"}},
	{"deleteMailMessages", "DeleteMessageIntent", []string{"messages"}, map[string]string{"messages": "ShortcutInput"}},
	{"forwardMailMessage", "ForwardMessageIntent", []string{"message", "to", "cc", "bcc", "subject", "body", "account", "attachments"}, map[string]string{"message": "ShortcutInput"}},
	{"replyToMailMessage", "ReplyMessageIntent", []string{"message", "to", "cc", "bcc", "subject", "body", "account", "attachments", "replyAll"}, map[string]string{"message": "ShortcutInput"}},
	{"saveMailDraft", "SaveDraftIntent", []string{"draft", "showWhenRun"}, map[string]string{"draft": "ShortcutInput"}},
	{"sendMailDraft", "SendDraftIntent", []string{"draft", "scheduledAt", "showWhenRun"}, map[string]string{"draft": "ShortcutInput"}},
	{"sendMailMessage", "SendMail", []string{"to", "cc", "bcc", "attachments", "subject", "body", "account", "inReplyTo"}, map[string]string{"to": "ShortcutInput", "cc": "ShortcutInput", "bcc": "ShortcutInput", "attachments": "ShortcutInput"}},
	{"setMailMessageRead", "SetMailMessageIsRead", []string{"message", "read"}, map[string]string{"message": "ShortcutInput", "read": "false"}},
	{"unsubscribeMailMessages", "UnsubscribeMessageIntent", []string{"messages", "showWhenRun"}, map[string]string{"messages": "ShortcutInput"}},
	{"updateMailMessages", "UpdateMessageIntent", []string{"messages", "read", "flagged", "junk", "flagColor", "mailbox"}, map[string]string{"messages": "ShortcutInput"}},
}

type appleMailBoundaryField struct {
	callable, label, key string
	optional, emptyArray bool
}

var appleMailBoundaryFields = []appleMailBoundaryField{
	{"archiveMailMessages", "messages", "entities", false, true},
	{"composeMailDraft", "to", "to", true, false},
	{"composeMailDraft", "cc", "cc", true, false},
	{"composeMailDraft", "bcc", "bcc", true, false},
	{"composeMailDraft", "account", "account", true, false},
	{"composeMailDraft", "attachments", "attachments", true, true},
	{"deleteMailDrafts", "drafts", "entities", false, true},
	{"deleteMailMessages", "messages", "entities", false, true},
	{"forwardMailMessage", "message", "target", false, false},
	{"forwardMailMessage", "to", "to", true, false},
	{"forwardMailMessage", "cc", "cc", true, false},
	{"forwardMailMessage", "bcc", "bcc", true, false},
	{"forwardMailMessage", "account", "account", true, false},
	{"forwardMailMessage", "attachments", "attachments", true, true},
	{"replyToMailMessage", "message", "target", false, false},
	{"replyToMailMessage", "to", "to", true, false},
	{"replyToMailMessage", "cc", "cc", true, false},
	{"replyToMailMessage", "bcc", "bcc", true, false},
	{"replyToMailMessage", "account", "account", true, false},
	{"replyToMailMessage", "attachments", "attachments", true, true},
	{"saveMailDraft", "draft", "target", false, false},
	{"sendMailDraft", "draft", "target", false, false},
	{"sendMailDraft", "scheduledAt", "sendLaterDate", true, false},
	{"sendMailMessage", "to", "to", false, true},
	{"sendMailMessage", "cc", "cc", false, true},
	{"sendMailMessage", "bcc", "bcc", false, true},
	{"sendMailMessage", "attachments", "attachments", false, true},
	{"sendMailMessage", "account", "account", true, false},
	{"sendMailMessage", "inReplyTo", "inReplyTo", true, false},
	{"setMailMessageRead", "message", "message", false, false},
	{"unsubscribeMailMessages", "messages", "messages", false, true},
	{"updateMailMessages", "messages", "target", false, true},
	{"updateMailMessages", "mailbox", "mailbox", true, false},
}

func appleMailBoundaryDefinitionFor(t *testing.T, callable string) appleMailBoundaryDefinition {
	t.Helper()
	for _, d := range appleMailBoundaryDefinitions {
		if d.callable == callable {
			return d
		}
	}
	t.Fatal("unknown native Mail fixture", callable)
	return appleMailBoundaryDefinition{}
}

func appleMailBoundaryCall(t *testing.T, d appleMailBoundaryDefinition, legacy, namedPrimary bool, label, value string) string {
	t.Helper()
	values := make(map[string]string, len(d.required)+1)
	for key, v := range d.required {
		values[key] = v
	}
	values[label] = value
	last := -1
	for i, key := range d.labels {
		if _, present := values[key]; present {
			last = i
		}
	}
	if last < 0 {
		t.Fatal("fixture does not identify a source argument")
	}
	args := []string{}
	for i, key := range d.labels {
		v, present := values[key]
		if legacy {
			if i > last {
				break
			}
			if !present {
				v = "nil"
			}
		} else {
			if !present {
				continue
			}
			if i != 0 || namedPrimary {
				v = key + ": " + v
			}
		}
		args = append(args, v)
	}
	return d.callable + "(" + strings.Join(args, ", ") + ")\n"
}

func appleMailBoundaryMode(legacy bool) string {
	if legacy {
		return string(MobileCompileModeLegacy)
	}
	return string(MobileCompileModeV2)
}

func appleMailBoundaryCompile(t *testing.T, source string, legacy bool) map[string]any {
	t.Helper()
	mode := appleMailBoundaryMode(legacy)
	response := compileForMobileMode(source, "Mail compiler reference boundary", mode, false)
	if !response.OK || response.Mode != mode || response.PlistBase64 == "" || response.SignedBase64 != "" {
		t.Fatalf("positive source failed or crossed unsigned boundary: %s\n%+v", source, response)
	}
	raw, err := base64.StdEncoding.DecodeString(response.PlistBase64)
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]any
	if _, err = plist.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	return root
}

func appleMailBoundaryReject(t *testing.T, source string, legacy, requireReferenceDiagnostic bool) {
	t.Helper()
	mode := appleMailBoundaryMode(legacy)
	response := compileForMobileMode(source, "Mail compiler rejected literal", mode, false)
	if response.OK || response.Mode != mode || response.Error == "" || response.PlistBase64 != "" || response.SignedBase64 != "" {
		t.Fatalf("invalid source escaped the original compile boundary: %s\n%+v", source, response)
	}
	if requireReferenceDiagnostic && !strings.Contains(response.Error, "native reference") {
		t.Fatalf("expected the native-reference boundary, not an unrelated parser failure: %s\n%s", source, response.Error)
	}
}

func appleMailBoundaryExpected(d appleMailBoundaryDefinition, field appleMailBoundaryField, value string) map[string]any {
	expected := map[string]any{
		"AppIntentDescriptor": map[string]any{"Name": "Mail", "BundleIdentifier": "com.apple.mail", "AppIntentIdentifier": d.intent, "TeamIdentifier": "0000000000"},
	}
	for label, v := range d.required {
		key := label
		for _, f := range appleMailBoundaryFields {
			if f.callable == d.callable && f.label == label {
				key = f.key
				break
			}
		}
		if v == "false" {
			expected[key] = false
		} else {
			expected[key] = trelloTestAttachment("ExtensionInput")
		}
	}
	switch value {
	case "nil":
		delete(expected, field.key)
	case "[]":
		expected[field.key] = []any{}
	case "ShortcutInput":
		if field.key == "sendLaterDate" {
			expected[field.key] = trelloTestText("ExtensionInput")
		} else {
			expected[field.key] = trelloTestAttachment("ExtensionInput")
		}
	}
	return expected
}

func TestAppleMailWorkflowsReferenceBoundary(t *testing.T) {
	for _, field := range appleMailBoundaryFields {
		d := appleMailBoundaryDefinitionFor(t, field.callable)
		for _, legacy := range []bool{true, false} {
			routes := []bool{false}
			if !legacy && d.labels[0] == field.label {
				routes = append(routes, true)
			}
			for _, namedPrimary := range routes {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t/named_primary_%t", field.callable, field.key, legacy, namedPrimary), func(t *testing.T) {
					for _, tc := range []struct {
						name, value                   string
						accepted, referenceDiagnostic bool
					}{
						{"native_reference", "ShortcutInput", true, false},
						{"empty_array", "[]", field.emptyArray, !field.emptyArray},
						{"nil", "nil", field.optional, false},
						{"nonempty_literal_array", "[\"synthetic entity is not a reference\"]", false, true},
					} {
						t.Run(tc.name, func(t *testing.T) {
							source := appleMailBoundaryCall(t, d, legacy, namedPrimary, field.label, tc.value)
							if !tc.accepted {
								appleMailBoundaryReject(t, source, legacy, tc.referenceDiagnostic)
								return
							}
							root := appleMailBoundaryCompile(t, source, legacy)
							expected := appleMailBoundaryExpected(d, field, tc.value)
							if err := appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: "com.apple.mail." + d.intent, explicit: expected}, legacy); err != nil {
								t.Fatalf("native field, omission, or producer count changed: %s\n%v", source, err)
							}
						})
					}
				})
			}
		}
	}
}

func TestAppleMailWorkflowReferenceLiteralKinds(t *testing.T) {
	for _, field := range []appleMailBoundaryField{
		{"forwardMailMessage", "message", "target", false, false},
		{"composeMailDraft", "account", "account", true, false},
		{"sendMailDraft", "scheduledAt", "sendLaterDate", true, false},
	} {
		d := appleMailBoundaryDefinitionFor(t, field.callable)
		for _, legacy := range []bool{true, false} {
			for _, literal := range []string{`"synthetic literal"`, "1", "false", `{"id":"synthetic"}`} {
				t.Run(fmt.Sprintf("%s/%s/legacy_%t/%s", d.callable, field.key, legacy, literal), func(t *testing.T) {
					appleMailBoundaryReject(t, appleMailBoundaryCall(t, d, legacy, false, field.label, literal), legacy, true)
				})
			}
		}
	}
}

func appleMailBoundaryAction(t *testing.T, root map[string]any, identifier string) (int, map[string]any) {
	t.Helper()
	rows, ok := root["WFWorkflowActions"].([]any)
	if !ok {
		t.Fatal("missing original workflow actions")
	}
	index := -1
	var parameters map[string]any
	for i, row := range rows {
		action, ok := row.(map[string]any)
		if !ok || action["WFWorkflowActionIdentifier"] != identifier {
			continue
		}
		if index >= 0 {
			t.Fatal("fixture must have exactly one Mail consumer")
		}
		index = i
		parameters, _ = action["WFWorkflowActionParameters"].(map[string]any)
	}
	if index < 0 || parameters == nil {
		t.Fatal("missing original native Mail action", identifier)
	}
	return index, parameters
}

func TestAppleMailWorkflowFlagColorNaturalImport(t *testing.T) {
	d := appleMailBoundaryDefinitionFor(t, "updateMailMessages")
	for _, legacy := range []bool{true, false} {
		for _, kind := range []string{"ExtensionInput", "ActionOutput", "Variable"} {
			t.Run(fmt.Sprintf("%s/legacy_%t", kind, legacy), func(t *testing.T) {
				prelude, value := "", "ShortcutInput"
				switch kind {
				case "ActionOutput":
					prelude, value = "let mailColor = text(\"red\")\n", "mailColor"
					if legacy {
						prelude = "const mailColor = text(\"red\")\n"
					}
				case "Variable":
					prelude, value = "var mailColor = \"red\"\n", "mailColor"
					if legacy {
						prelude, value = "@mailColor = \"red\"\n", "@mailColor"
					}
				}
				source := prelude + appleMailBoundaryCall(t, d, legacy, false, "flagColor", value)
				root := appleMailBoundaryCompile(t, source, legacy)
				index, parameters := appleMailBoundaryAction(t, root, "com.apple.mail.UpdateMessageIntent")
				carrier, ok := parameters["flagColor"].(map[string]any)
				body, bodyOK := carrier["Value"].(map[string]any)
				if !ok || !bodyOK || carrier["WFSerializationType"] != "WFTextTokenAttachment" || body["Type"] != kind {
					t.Fatalf("qualified flagColor native carrier changed: %#v", parameters["flagColor"])
				}
				if kind == "ActionOutput" {
					id, _ := body["OutputUUID"].(string)
					producerFound := false
					for _, row := range root["WFWorkflowActions"].([]any)[:index] {
						a := row.(map[string]any)
						p, _ := a["WFWorkflowActionParameters"].(map[string]any)
						if id != "" && p["UUID"] == id {
							producerFound = true
						}
					}
					if !producerFound {
						t.Fatal("flagColor does not reference its real source producer")
					}
				}
				if kind == "Variable" && body["VariableName"] != "mailColor" {
					t.Fatal("named-variable identity changed", body)
				}
				for _, o := range p15NativeImportRoundTrip(t, "mail-flag-"+kind, root, plist.XMLFormat, plist.BinaryFormat) {
					if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) <= index || o.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, "updateMailMessages(")) {
						t.Fatalf("qualified attachment lost natural import despite whole-tree verification: %+v\n%s", o.plan, o.source)
					}
				}
			})
		}
	}
}

func TestAppleMailWorkflowFlagColorOpaqueCarriers(t *testing.T) {
	for _, tc := range []struct {
		name, callable, label, key string
		value                      any
	}{
		{"wrong_text_token_carrier", "updateMailMessages", "messages", "flagColor", trelloTestText("ExtensionInput")},
		{"malformed_attachment_value", "updateMailMessages", "messages", "flagColor", map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": "not an attachment body"}},
		{"foreign_intent_same_key", "saveMailDraft", "draft", "flagColor", trelloTestAttachment("ExtensionInput")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := appleMailBoundaryDefinitionFor(t, tc.callable)
			root := appleMailBoundaryCompile(t, appleMailBoundaryCall(t, d, true, false, tc.label, "ShortcutInput"), true)
			index, parameters := appleMailBoundaryAction(t, root, "com.apple.mail."+d.intent)
			parameters[tc.key] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "mail-opaque-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) <= index || o.plan.Decisions[index].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatal("unsupported native shape was reinterpreted", o.plan)
				}
			}
		})
	}
}

func TestAppleMailWorkflowUnrelatedLiteralArguments(t *testing.T) {
	for _, tc := range []struct{ callable, intent, label, key, sourceValue, nativeValue string }{
		{"composeMailDraft", "ComposeMessageIntent", "subject", "subject", `"שלום Mail"`, "שלום Mail"},
		{"forwardMailMessage", "ForwardMessageIntent", "body", "body", `"body with a newline\nsecond line"`, "body with a newline\nsecond line"},
		{"updateMailMessages", "UpdateMessageIntent", "flagColor", "flagColor", `"red"`, "red"},
	} {
		d := appleMailBoundaryDefinitionFor(t, tc.callable)
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/%s/legacy_%t", tc.callable, tc.key, legacy), func(t *testing.T) {
				source := appleMailBoundaryCall(t, d, legacy, false, tc.label, tc.sourceValue)
				root := appleMailBoundaryCompile(t, source, legacy)
				expected := appleMailBoundaryExpected(d, appleMailBoundaryField{key: tc.key}, "nil")
				expected[tc.key] = tc.nativeValue
				if err := appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: "com.apple.mail." + tc.intent, explicit: expected}, legacy); err != nil {
					t.Fatal("unrelated literal field or optional omission changed", err)
				}
			})
		}
	}
}
