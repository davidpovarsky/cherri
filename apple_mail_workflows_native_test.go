package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

// These exact twelve identities are independently present in the installed
// Apple ToolKit registry and the phase01 WFLinkActionProvider observations.
var appleMailMinimalCases = []struct {
	name, intent, source string
	inputKeys            []string
	explicit             map[string]any
}{
	{"archiveMailMessages", "ArchiveMessageIntent", "archiveMailMessages(ShortcutInput)", []string{"entities"}, nil},
	{"composeMailDraft", "ComposeMessageIntent", "composeMailDraft()", nil, nil},
	{"deleteMailDrafts", "DeleteDraftIntent", "deleteMailDrafts(ShortcutInput)", []string{"entities"}, nil},
	{"deleteMailMessages", "DeleteMessageIntent", "deleteMailMessages(ShortcutInput)", []string{"entities"}, nil},
	{"forwardMailMessage", "ForwardMessageIntent", "forwardMailMessage(ShortcutInput)", []string{"target"}, nil},
	{"replyToMailMessage", "ReplyMessageIntent", "replyToMailMessage(ShortcutInput)", []string{"target"}, nil},
	{"saveMailDraft", "SaveDraftIntent", "saveMailDraft(ShortcutInput)", []string{"target"}, nil},
	{"sendMailDraft", "SendDraftIntent", "sendMailDraft(ShortcutInput)", []string{"target"}, nil},
	{"sendMailMessage", "SendMail", "sendMailMessage(ShortcutInput, ShortcutInput, ShortcutInput, ShortcutInput)", []string{"to", "cc", "bcc", "attachments"}, nil},
	{"setMailMessageRead", "SetMailMessageIsRead", "setMailMessageRead(ShortcutInput, false)", []string{"message"}, map[string]any{"read": false}},
	{"unsubscribeMailMessages", "UnsubscribeMessageIntent", "unsubscribeMailMessages(ShortcutInput)", []string{"messages"}, nil},
	{"updateMailMessages", "UpdateMessageIntent", "updateMailMessages(ShortcutInput)", []string{"target"}, nil},
}

func TestAppleMailWorkflowsNamedAuthoring(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			if _, err := compileHybridSource("getVariable(ShortcutInput)\n", legacy); err != nil {
				t.Fatalf("original reference control failed: %v", err)
			}
			for _, tc := range appleMailMinimalCases {
				t.Run(tc.name, func(t *testing.T) {
					root, err := compileHybridSource(tc.source+"\n", legacy)
					if err != nil {
						t.Fatal(err)
					}
					expected := map[string]any{
						"AppIntentDescriptor": map[string]any{"Name": "Mail", "BundleIdentifier": "com.apple.mail", "AppIntentIdentifier": tc.intent, "TeamIdentifier": "0000000000"},
					}
					for _, key := range tc.inputKeys {
						expected[key] = trelloTestAttachment("ExtensionInput")
					}
					for key, value := range tc.explicit {
						expected[key] = value
					}
					if err := appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: "com.apple.mail." + tc.intent, explicit: expected}, legacy); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}

type appleMailTestParameter struct {
	Name, Key, Kind, Profile string
	Optional                 bool
	EnumValues               []string
}
type appleMailTestAction struct {
	Name, Intent, Identifier, OutputType string
	Descriptor                           map[string]any
	Parameters                           []appleMailTestParameter
}

func appleMailTestContracts(t *testing.T) []appleMailTestAction {
	t.Helper()
	var contract struct{ Actions []appleMailTestAction }
	raw := contentDeliveryPinned(t, "testdata/apple-mail-workflows-native/contract.json", "bf65a7d2a1137a24629673b703067133183cb70b26e4002e11bb1eae698d4dfa")
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	if len(contract.Actions) != 12 {
		t.Fatal("original twelve-action contract changed")
	}
	// The original contract retains all 51 observed metadata fields. Only the
	// 47 independently qualified raw-intent fields are named-authoring inputs.
	for i := range contract.Actions {
		parameters := []appleMailTestParameter{}
		for _, parameter := range contract.Actions[i].Parameters {
			if parameter.Profile != "show" {
				parameters = append(parameters, parameter)
			}
		}
		contract.Actions[i].Parameters = parameters
	}
	return contract.Actions
}
func appleMailTestFind(t *testing.T, name string) appleMailTestAction {
	t.Helper()
	for _, d := range appleMailTestContracts(t) {
		if d.Name == name {
			return d
		}
	}
	t.Fatal("unknown independent Mail contract", name)
	return appleMailTestAction{}
}
func appleMailTestCall(d appleMailTestAction, legacy bool, values map[string]string) string {
	args := []string{}
	last := -1
	for i, p := range d.Parameters {
		if _, ok := values[p.Name]; ok || !p.Optional {
			last = i
		}
	}
	for i, p := range d.Parameters {
		v, ok := values[p.Name]
		if !ok && !p.Optional {
			v = "ShortcutInput"
			if p.Profile == "bool" {
				v = "false"
			}
			ok = true
		}
		if legacy {
			if i > last {
				break
			}
			if !ok {
				v = "nil"
			}
			args = append(args, v)
		} else if ok {
			if i == 0 {
				args = append(args, v)
			} else {
				args = append(args, p.Name+": "+v)
			}
		}
	}
	return d.Name + "(" + strings.Join(args, ", ") + ")"
}
func appleMailTestExpected(d appleMailTestAction, overrides map[string]any) map[string]any {
	want := map[string]any{"AppIntentDescriptor": d.Descriptor}
	for _, p := range d.Parameters {
		if !p.Optional {
			if p.Profile == "bool" {
				want[p.Key] = false
			} else {
				want[p.Key] = trelloTestAttachment("ExtensionInput")
			}
		}
	}
	for k, v := range overrides {
		want[k] = v
	}
	return want
}
func appleMailTestNatural(t *testing.T, d appleMailTestAction, legacy bool, values map[string]string, overrides map[string]any) {
	t.Helper()
	root, err := compileHybridSource(appleMailTestCall(d, legacy, values)+"\n", legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err = appleBuiltinGraphError(root, appleBuiltinCompileCase{identifier: d.Identifier, explicit: appleMailTestExpected(d, overrides)}, legacy); err != nil {
		t.Fatal(err)
	}
	for _, o := range p15NativeImportRoundTrip(t, "apple-mail-"+d.Name, root, plist.XMLFormat, plist.BinaryFormat) {
		if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) == 0 || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, d.Name+"(")) {
			t.Fatalf("qualified original Mail fields lost named strict import: %+v\n%s", o.plan, o.source)
		}
	}
}
func TestAppleMailWorkflowsCatalogNativeContract(t *testing.T) {
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		Source struct {
			Actions []struct {
				OuterIdentifier      string
				Discoverable         bool
				VisibilityMetadata   struct{ AssistantOnly, IsDiscoverable bool }
				RequiredCapabilities []any
				Parameters           []struct {
					Key             string
					Optional        bool
					DeclaredDefault any
				}
			}
		}
		Native []struct {
			OuterIdentifier, DescriptorClass string
			Descriptor                       map[string]any
			Parameters                       []struct{ Key, HelperClass string }
		}
	}
	if err = json.Unmarshal(contentDeliveryPinned(t, "testdata/apple-mail-workflows-native/metadata.json", "23f8e694b57f36e7913a9d9a639863d2d8b7b7b05f8eac391f1454aff39c470b"), &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Source.Actions) != 12 || len(original.Native) != 12 {
		t.Fatal("source/native identity count changed")
	}
	var rawFields, allFields int
	for _, d := range appleMailTestContracts(t) {
		t.Run(d.Name, func(t *testing.T) {
			got, ok := catalog[d.Name]
			typed, typedOK := schema.DefaultRegistry().LookupAction(d.Name)
			if !ok || !typedOK || got.ShortcutIdentifier != d.Identifier || typed.AppleIdentifier != d.Identifier || got.AppIntent == nil || typed.AppIntent == nil || got.OutputType != d.OutputType || got.Category != "sharing" || got.Subcategory != "Mail" || len(got.Parameters) != len(d.Parameters) || len(typed.Parameters) != len(d.Parameters) {
				t.Fatal("native/catalog/schema identity or arity mismatch", got, typed)
			}
			if got.AppIntent.Name != "Mail" || got.AppIntent.BundleIdentifier != "com.apple.mail" || got.AppIntent.AppIntentIdentifier != d.Intent || got.AppIntent.TeamIdentifier != "0000000000" || typed.AppIntent.Name != got.AppIntent.Name || typed.AppIntent.BundleIdentifier != got.AppIntent.BundleIdentifier || typed.AppIntent.AppIntentIdentifier != d.Intent || typed.AppIntent.TeamIdentifier != "0000000000" {
				t.Fatal("observed original descriptor changed")
			}
			foundSource, foundNative := false, false
			originalParams := map[string]bool{}
			for _, a := range original.Source.Actions {
				if a.OuterIdentifier == d.Identifier {
					foundSource = true
					if !a.Discoverable || !a.VisibilityMetadata.IsDiscoverable || a.VisibilityMetadata.AssistantOnly || len(a.RequiredCapabilities) != 0 {
						t.Fatal("source visibility/capability guard changed")
					}
					for _, p := range a.Parameters {
						originalParams[p.Key] = p.Optional || p.DeclaredDefault != nil
						rawFields++
					}
				}
			}
			for _, a := range original.Native {
				if a.OuterIdentifier == d.Identifier {
					foundNative = true
					if a.DescriptorClass != "INAppIntentDescriptor" || !plistValuesStrictlyEqual(a.Descriptor, d.Descriptor) || len(a.Parameters) != len(originalParams) {
						t.Fatal("native descriptor/helper observation changed")
					}
					for _, p := range a.Parameters {
						if _, ok := originalParams[p.Key]; !ok || p.HelperClass == "" {
							t.Fatal("unobserved native parameter", p)
						}
					}
				}
			}
			if !foundSource || !foundNative {
				t.Fatal("missing original source or native definition")
			}
			for i, p := range d.Parameters {
				t.Run(p.Key, func(t *testing.T) {
					allFields++
					gp, sp := got.Parameters[i], typed.Parameters[i]
					if gp.Name != p.Name || gp.Key != p.Key || gp.Type != p.Kind || gp.Optional != p.Optional || gp.Default != nil || gp.Reference || gp.Literal || sp.Label != p.Name || sp.WireKey != p.Key || sp.RawType != p.Kind || sp.Optional != p.Optional || sp.DefaultValue != nil || !slices.Equal(gp.EnumValues, p.EnumValues) || !slices.Equal(sp.EnumValues, p.EnumValues) {
						t.Fatal("original field/default/enum contract changed", gp, sp, p)
					}
					if p.Profile != "show" {
						if optional, ok := originalParams[p.Key]; !ok || optional != p.Optional {
							t.Fatal("native optional/default contract changed", p)
						}
					}
				})
			}
		})
	}
	if rawFields != 47 || allFields != 47 {
		t.Fatal("raw/ToolKit field accounting changed", rawFields, allFields)
	}
}
func TestAppleMailWorkflowsRetainedNativeStates(t *testing.T) {
	type row struct {
		Accepted, Valid              bool
		Input, Serialized            any
		Name, Identifier, Key, Route string
	}
	var phase02 struct {
		ObservedStates, PlannedStates            int
		ActionExecution, EntityQuery, MailLaunch string
		Parameters                               []struct {
			Identifier, Key, ParameterClass, StateClass string
			States                                      []row
		}
	}
	if err := json.Unmarshal(contentDeliveryPinned(t, "testdata/apple-mail-workflows-native/parameter-states.json", "542e9b82a9572c031683c67c34290fce2755f89309d88cfea0cf6747f3b3e928"), &phase02); err != nil {
		t.Fatal(err)
	}
	if phase02.ActionExecution != "NOT_RUN" || phase02.EntityQuery != "NOT_RUN" || phase02.ObservedStates != 183 || phase02.PlannedStates != 183 || len(phase02.Parameters) != 47 {
		t.Fatal("phase02 scope changed")
	}
	accepted, total := 0, 0
	for _, p := range phase02.Parameters {
		if p.ParameterClass == "" || p.StateClass == "" {
			t.Fatal("native class omitted")
		}
		for _, r := range p.States {
			total++
			if r.Accepted {
				accepted++
				if !r.Valid || !plistValuesStrictlyEqual(r.Input, r.Serialized) {
					t.Fatal("accepted native state changed", p.Identifier, p.Key, r)
				}
			}
		}
	}
	if total != 183 || accepted != 145 {
		t.Fatal("phase02 actual145 accepted/38 refused boundary changed", total, accepted)
	}
	var phase03 struct {
		ActionExecution, EntityQuery string
		Observations                 []row
	}
	if err := json.Unmarshal(contentDeliveryPinned(t, "testdata/apple-mail-workflows-native/body-literal-states.json", "a89b08ffd227206f646f30edcad3bfb08b14f2037e15e01408b82909479d9ed0"), &phase03); err != nil {
		t.Fatal(err)
	}
	if len(phase03.Observations) != 8 || phase03.ActionExecution != "NOT_RUN" || phase03.EntityQuery != "NOT_RUN" {
		t.Fatal("phase03 scope changed")
	}
	for _, r := range phase03.Observations {
		if !r.Accepted || !r.Valid || !plistValuesStrictlyEqual(r.Input, r.Serialized) {
			t.Fatal("original serialized body route changed", r)
		}
	}
	var phase04 struct {
		ActionExecution, EntityQuery, Status                             string
		RecipientObservations, ShowWhenRunObservations, DateObservations []row
		NativeActions                                                    []any
	}
	if err := json.Unmarshal(contentDeliveryPinned(t, "testdata/apple-mail-workflows-native/recipient-whole-field-states.json", "78c3e69f5ce03de36e51628f0978b38cc722169039d0a8af5cc5ed7fb4f6e372"), &phase04); err != nil {
		t.Fatal(err)
	}
	if phase04.Status != "IN_PROGRESS" || phase04.ActionExecution != "NOT_RUN" || phase04.EntityQuery != "NOT_RUN" || len(phase04.RecipientObservations) != 45 || len(phase04.ShowWhenRunObservations) != 0 || len(phase04.DateObservations) != 0 || len(phase04.NativeActions) != 0 {
		t.Fatal("partial original phase04 incorrectly promoted to full success")
	}
	accepted = 0
	for _, r := range phase04.RecipientObservations {
		want := r.Name != "raw-empty-array"
		if r.Accepted != want {
			t.Fatal("recipient whole-field boundary changed", r)
		}
		if want {
			accepted++
			if !r.Valid || !plistValuesStrictlyEqual(r.Input, r.Serialized) {
				t.Fatal("whole recipient state altered", r)
			}
		}
	}
	if accepted != 36 {
		t.Fatal("recipient reference/contact count changed")
	}
}
func TestAppleMailWorkflowsCompleteFieldReferences(t *testing.T) {
	for _, d := range appleMailTestContracts(t) {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", d.Name, legacy), func(t *testing.T) {
				values := map[string]string{}
				wire := map[string]any{}
				for _, p := range d.Parameters {
					values[p.Name] = "ShortcutInput"
					if p.Profile == "date" || p.Profile == "text" {
						wire[p.Key] = trelloTestText("ExtensionInput")
					} else {
						wire[p.Key] = trelloTestAttachment("ExtensionInput")
					}
				}
				appleMailTestNatural(t, d, legacy, values, wire)
			})
		}
	}
}
func TestAppleMailWorkflowsOptionalOmissionAndFalse(t *testing.T) {
	for _, d := range appleMailTestContracts(t) {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", d.Name, legacy), func(t *testing.T) {
				values := map[string]string{}
				wire := map[string]any{}
				for _, p := range d.Parameters {
					if p.Optional {
						values[p.Name] = "nil"
					}
					switch p.Profile {
					case "bool", "show":
						values[p.Name] = "false"
						wire[p.Key] = false
					case "text":
						values[p.Name] = strconv.Quote("")
						wire[p.Key] = ""
					case "flag":
						values[p.Name] = strconv.Quote("defaultColor")
						wire[p.Key] = "defaultColor"
					}
				}
				appleMailTestNatural(t, d, legacy, values, wire)
			})
		}
	}
}
func TestAppleMailWorkflowsExplicitEmptyArrays(t *testing.T) {
	for _, d := range appleMailTestContracts(t) {
		values := map[string]string{}
		wire := map[string]any{}
		for _, p := range d.Parameters {
			if p.Profile == "array" {
				values[p.Name] = "[]"
				wire[p.Key] = []any{}
			}
		}
		if len(values) == 0 {
			continue
		}
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", d.Name, legacy), func(t *testing.T) {
				appleMailTestNatural(t, d, legacy, values, wire)
			})
		}
	}
}
func TestAppleMailWorkflowsBodyAndSubjectLiterals(t *testing.T) {
	for _, name := range []string{"composeMailDraft", "forwardMailMessage", "replyToMailMessage", "sendMailMessage"} {
		d := appleMailTestFind(t, name)
		for i, value := range []string{"Mail <&> שלום 🙂\nline", "literal {braces}", "quote \" and slash \\"} {
			for _, legacy := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/value_%d/legacy_%t", name, i, legacy), func(t *testing.T) {
					literal := strconv.Quote(value)
					if legacy && strings.Contains(value, "{") {
						literal = "'" + value + "'"
					}
					appleMailTestNatural(t, d, legacy, map[string]string{"subject": literal, "body": literal}, map[string]any{"subject": value, "body": value})
				})
			}
		}
	}
}
func TestAppleMailWorkflowsActualRecipientAndDraftEdges(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			binding := "let "
			if legacy {
				binding = "const "
			}
			lines := []string{binding + "addresses=emailAddress(\"mail-first@example.invalid\", \"mail-second@example.invalid\")"}
			compose := appleMailTestFind(t, "composeMailDraft")
			lines = append(lines, binding+"draft="+appleMailTestCall(compose, legacy, map[string]string{"to": "addresses", "cc": "addresses", "bcc": "addresses", "subject": strconv.Quote("שלום <&>"), "body": strconv.Quote("original body")}))
			lines = append(lines, binding+"saved="+appleMailTestCall(appleMailTestFind(t, "saveMailDraft"), legacy, map[string]string{"draft": "draft"}))
			lines = append(lines, appleMailTestCall(appleMailTestFind(t, "sendMailDraft"), legacy, map[string]string{"draft": "saved"}))
			source := strings.Join(lines, "\n") + "\n"
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			verify := func(graph map[string]any) {
				want := []string{"is.workflow.actions.email", "com.apple.mail.ComposeMessageIntent", "com.apple.mail.SaveDraftIntent", "com.apple.mail.SendDraftIntent"}
				rows := []map[string]any{}
				for _, raw := range graph["WFWorkflowActions"].([]any) {
					a := raw.(map[string]any)
					if a["WFWorkflowActionIdentifier"] == "is.workflow.actions.nothing" {
						if legacy {
							t.Fatal("unexpected Legacy Nothing")
						}
						continue
					}
					rows = append(rows, a)
				}
				if len(rows) != len(want) {
					t.Fatal("original producer graph changed", len(rows))
				}
				params := make([]map[string]any, len(rows))
				for i, a := range rows {
					if a["WFWorkflowActionIdentifier"] != want[i] {
						t.Fatal("native producer/action order changed", i, a)
					}
					params[i] = a["WFWorkflowActionParameters"].(map[string]any)
				}
				var originalCarrier any
				if err := json.Unmarshal(contentDeliveryPinned(t, "testdata/apple-mail-workflows-native/original-email-address-carrier.json", "d42c22a63ead6dd97c2e213540b1686abc7d940ba871220f533baea4225d0152"), &originalCarrier); err != nil {
					t.Fatal(err)
				}
				// Compare the compiler's original contact encoder shape after decoding
				// the recorded JSON through plist, preserving its numeric EntryType.
				entries := params[0]["WFEmailAddress"]
				if entries == nil {
					t.Fatal("original emailAddress field missing", params[0])
				}
				if !plistValuesStrictlyEqual(entries, originalCarrier) {
					// JSON is an evidence container; normalize only its integer tags
					// for the typed plist oracle, never the product output.
					v := originalCarrier.(map[string]any)["Value"].(map[string]any)["WFContactFieldValues"].([]any)
					for _, item := range v {
						m := item.(map[string]any)
						if n, ok := m["EntryType"].(float64); ok && n == 2 {
							m["EntryType"] = int64(2)
						}
					}
					if !plistValuesStrictlyEqual(entries, originalCarrier) {
						t.Fatal("original contact serializer changed", entries, originalCarrier)
					}
				}
				for _, edge := range []struct {
					consumer, producer int
					key                string
				}{{1, 0, "to"}, {1, 0, "cc"}, {1, 0, "bcc"}, {2, 1, "target"}, {3, 2, "target"}} {
					ref, ok := params[edge.consumer][edge.key].(map[string]any)
					if !ok || ref["WFSerializationType"] != "WFTextTokenAttachment" {
						t.Fatal("missing original attachment", edge, ref)
					}
					value, ok := ref["Value"].(map[string]any)
					uuid, _ := params[edge.producer]["UUID"].(string)
					if !ok || uuid == "" || value["Type"] != "ActionOutput" || value["OutputUUID"] != uuid {
						t.Fatal("actual prior producer UUID edge lost", edge, value)
					}
				}
				if _, ok := params[3]["sendLaterDate"]; ok {
					t.Fatal("omitted scheduled date injected")
				}
				if _, ok := params[2]["ShowWhenRun"]; ok {
					t.Fatal("omitted ShowWhenRun injected")
				}
			}
			verify(root)
			for _, o := range p15NativeImportRoundTrip(t, "apple-mail-real-recipient-draft-edges", root, plist.XMLFormat, plist.BinaryFormat) {
				verify(o.compiled)
				if o.fidelity == "hybrid" {
					for _, i := range []int{1, 2, 3} {
						if o.plan == nil || o.plan.Decisions[i].Classification != "NATURAL_VERIFIED" {
							t.Fatal("Mail chain lost natural strict import", o.plan)
						}
					}
				}
			}
		})
	}
}
func TestAppleMailWorkflowsOpaqueNativeFieldsStayExact(t *testing.T) {
	var recipients any
	if err := json.Unmarshal(contentDeliveryPinned(t, "testdata/apple-mail-workflows-native/original-email-address-carrier.json", "d42c22a63ead6dd97c2e213540b1686abc7d940ba871220f533baea4225d0152"), &recipients); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, callable, key string
		value               any
	}{
		{"recipient_inline_original", "composeMailDraft", "to", recipients},
		{"recipient_raw_empty", "composeMailDraft", "cc", []any{}},
		{"recipient_literal", "composeMailDraft", "bcc", "mail-first@example.invalid"},
		{"account_opaque", "composeMailDraft", "account", map[string]any{"UnrecognizedOriginalEntityPayload": []any{false, "", int64(0)}}},
		{"entity_literal", "saveMailDraft", "target", "stored native entity"},
		{"date_literal", "sendMailDraft", "sendLaterDate", "2027-01-02"},
		{"date_attachment", "sendMailDraft", "sendLaterDate", trelloTestAttachment("ExtensionInput")},
		{"bool_number", "setMailMessageRead", "read", int64(0)},
		{"bool_string", "replyToMailMessage", "isReplyAll", "false"},
		{"flag_unknown", "updateMailMessages", "flagColor", "future-native-flag"},
		{"flag_tokens", "updateMailMessages", "flagColor", trelloTestText("ExtensionInput")},
		{"body_future_wrapper", "composeMailDraft", "body", map[string]any{"FutureRichText": true}},
		{"array_nonempty_opaque", "archiveMailMessages", "entities", []any{map[string]any{"originalOpaqueSelection": false}}},
		{"unknown_key", "deleteMailMessages", "FutureMailField", map[string]any{"false": false, "empty": []any{}}},
		{"descriptor_extra", "composeMailDraft", "AppIntentDescriptor", map[string]any{"Name": "Mail", "BundleIdentifier": "com.apple.mail", "AppIntentIdentifier": "ComposeMessageIntent", "TeamIdentifier": "0000000000", "FutureDescriptor": false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := appleMailTestFind(t, tc.callable)
			root, err := compileHybridSource(appleMailTestCall(d, true, nil)+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			root["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)[tc.key] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "apple-mail-opaque-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) != 1 || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatal("unqualified native shape reinterpreted", o.plan)
				}
			}
		})
	}
}
func TestAppleMailWorkflowsWholeParameterPresence(t *testing.T) {
	for _, d := range appleMailTestContracts(t) {
		for _, present := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/present_%t", d.Name, present), func(t *testing.T) {
				root, err := compileHybridSource(appleMailTestCall(d, true, nil)+"\n", true)
				if err != nil {
					t.Fatal(err)
				}
				a := root["WFWorkflowActions"].([]any)[0].(map[string]any)
				if present {
					a["WFWorkflowActionParameters"] = map[string]any{}
				} else {
					delete(a, "WFWorkflowActionParameters")
				}
				for _, o := range p15NativeImportRoundTrip(t, "apple-mail-presence-"+d.Name, root, plist.XMLFormat, plist.BinaryFormat) {
					got := o.compiled["WFWorkflowActions"].([]any)[0].(map[string]any)
					p, exists := got["WFWorkflowActionParameters"]
					if exists != present || (exists && !plistValuesStrictlyEqual(p, map[string]any{})) {
						t.Fatal("absent versus empty parameters changed")
					}
					if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
						t.Fatal("native descriptor or required input fabricated")
					}
				}
			})
		}
	}
}
func TestAppleMailWorkflowsCarrierSchema(t *testing.T) {
	for _, tc := range []struct {
		name, label, key string
		forms            []string
	}{
		{"updateMailMessages", "flagColor", "flagColor", []string{"literal", "attachment(output)", "attachment(variable)"}},
		{"sendMailDraft", "scheduledAt", "sendLaterDate", []string{"tokenString"}},
	} {
		t.Run(tc.name+"_"+tc.label, func(t *testing.T) {
			a, ok := schema.DefaultRegistry().LookupAction(tc.name)
			if !ok {
				t.Fatal("missing Mail schema")
			}
			found := false
			for _, p := range a.Parameters {
				if p.ID == tc.label {
					found = true
					if p.WireKey != tc.key || !slices.Equal(p.AcceptedForms, tc.forms) {
						t.Fatal("native field carrier profile differs", p)
					}
				}
			}
			if !found {
				t.Fatal("missing native field")
			}
		})
	}
}

func TestAppleMailWorkflowsExplicitTextInterpolation(t *testing.T) {
	d := appleMailTestFind(t, "composeMailDraft")
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			expr := "f\"prefix {ShortcutInput}\""
			if legacy {
				expr = "\"prefix {ShortcutInput}\""
			}
			wire := map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{"string": "prefix \uFFFC", "attachmentsByRange": map[string]any{"{7, 1}": map[string]any{"Type": "ExtensionInput"}}}}
			appleMailTestNatural(t, d, legacy, map[string]string{"subject": expr, "body": expr}, map[string]any{"subject": wire, "body": wire})
		})
	}
}

func TestAppleMailWorkflowsUnqualifiedToolKitFieldsRemainExact(t *testing.T) {
	for _, name := range []string{"archiveMailMessages", "saveMailDraft", "sendMailDraft", "unsubscribeMailMessages"} {
		d := appleMailTestFind(t, name)
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/reject_named/legacy_%t", name, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				code := name + "(ShortcutInput, showWhenRun: false)\n"
				if legacy {
					code = name + "(ShortcutInput, false)\n"
					if name == "sendMailDraft" {
						code = name + "(ShortcutInput, nil, false)\n"
					}
				}
				bad := compileForMobileMode(code, "unqualified ToolKit argument", mode, false)
				if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatal("unqualified ShowWhenRun entered named authoring", bad)
				}
			})
		}
		for _, tc := range []struct {
			name  string
			value any
		}{{"false", false}, {"reference", trelloTestAttachment("ExtensionInput")}} {
			t.Run(name+"/raw_"+tc.name, func(t *testing.T) {
				root, err := compileHybridSource(appleMailTestCall(d, true, nil)+"\n", true)
				if err != nil {
					t.Fatal(err)
				}
				root["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["ShowWhenRun"] = tc.value
				for _, o := range p15NativeImportRoundTrip(t, "mail-unqualified-toolkit-"+name, root, plist.XMLFormat, plist.BinaryFormat) {
					// The original verified metadata allowlist preserves ShowWhenRun
					// through source-bound provenance. This does not expose a named
					// argument or qualify its native state constructor.
					if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED" || o.plan.Decisions[0].LegacyCall != name+"(ShortcutInput)" || o.plan.Decisions[0].V2Call != name+"(ShortcutInput)" || !strings.Contains(o.source, importProvenanceKey)) {
						t.Fatal("original opaque metadata preservation lost its bound natural call", o.plan)
					}
					preserved := o.compiled["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
					if value, present := preserved["ShowWhenRun"]; !present || !plistValuesStrictlyEqual(value, tc.value) {
						t.Fatal("original metadata value or presence changed", preserved)
					}
				}
			})
		}
	}
}

func TestAppleMailWorkflowsTextReferenceKindBoundary(t *testing.T) {
	d := appleMailTestFind(t, "composeMailDraft")
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			mode := string(MobileCompileModeV2)
			expression := "f\"prefix {Ask}\""
			if legacy {
				mode = string(MobileCompileModeLegacy)
				expression = "\"prefix {Ask}\""
			}
			source := appleMailTestCall(d, legacy, map[string]string{"subject": expression, "body": expression}) + "\n"
			result := compileForMobileMode(source, "Mail unqualified interpolated reference", mode, false)
			if result.OK || result.Error == "" || result.Mode != mode || result.PlistBase64 != "" || result.SignedBase64 != "" {
				t.Fatalf("unqualified interpolated reference escaped the original no-output boundary: %s\n%+v", source, result)
			}
		})
	}
}

func TestAppleMailWorkflowsDateReferenceNaturalImport(t *testing.T) {
	d := appleMailTestFind(t, "sendMailDraft")
	for _, legacy := range []bool{true, false} {
		for _, kind := range []string{"ExtensionInput", "ActionOutput", "Variable"} {
			t.Run(fmt.Sprintf("%s/legacy_%t", kind, legacy), func(t *testing.T) {
				prelude, expression := "", "ShortcutInput"
				switch kind {
				case "ActionOutput":
					prelude, expression = "let scheduled = date(\"2026-12-07T10:00:00Z\")\n", "scheduled"
					if legacy {
						prelude = "#include 'actions/calendar'\nconst scheduled = date(\"2026-12-07T10:00:00Z\")\n"
					}
				case "Variable":
					prelude, expression = "var scheduled = date(\"2026-12-07T10:00:00Z\")\n", "scheduled"
					if legacy {
						prelude, expression = "#include 'actions/calendar'\n@scheduled = date(\"2026-12-07T10:00:00Z\")\n", "@scheduled"
					}
				}
				root := appleMailBoundaryCompile(t, prelude+appleMailTestCall(d, legacy, map[string]string{"scheduledAt": expression})+"\n", legacy)
				index, params := appleMailBoundaryAction(t, root, "com.apple.mail.SendDraftIntent")
				token, ok := params["sendLaterDate"].(map[string]any)
				value, valueOK := token["Value"].(map[string]any)
				ranges, rangeOK := value["attachmentsByRange"].(map[string]any)
				body, bodyOK := ranges["{0, 1}"].(map[string]any)
				if !ok || !valueOK || !rangeOK || !bodyOK || token["WFSerializationType"] != "WFTextTokenString" || value["string"] != "\uFFFC" || len(ranges) != 1 || body["Type"] != kind {
					t.Fatal("original date reference carrier changed", params["sendLaterDate"])
				}
				if kind == "ActionOutput" {
					uuid, _ := body["OutputUUID"].(string)
					found := false
					for _, row := range root["WFWorkflowActions"].([]any)[:index] {
						action := row.(map[string]any)
						parameters, _ := action["WFWorkflowActionParameters"].(map[string]any)
						if uuid != "" && parameters["UUID"] == uuid && action["WFWorkflowActionIdentifier"] == "is.workflow.actions.date" {
							found = true
						}
					}
					if !found {
						t.Fatal("date token does not reference the actual original date producer", body)
					}
				}
				if kind == "Variable" && body["VariableName"] != "scheduled" {
					t.Fatal("date token lost the authored variable identity", body)
				}
				for _, o := range p15NativeImportRoundTrip(t, "mail-date-reference-"+kind, root, plist.XMLFormat, plist.BinaryFormat) {
					if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, "sendMailDraft(")) {
						t.Fatal("qualified single-reference date lost exact natural import", o.plan)
					}
				}
			})
		}
	}
}

func TestAppleMailWorkflowsDateOpaqueTokenBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mutate  func(map[string]any)
		foreign bool
	}{
		{"extra_outer_field", func(token map[string]any) { token["FutureField"] = true }, false},
		{"extra_value_field", func(token map[string]any) { token["Value"].(map[string]any)["FutureField"] = true }, false},
		{"extra_reference_field", func(token map[string]any) {
			token["Value"].(map[string]any)["attachmentsByRange"].(map[string]any)["{0, 1}"].(map[string]any)["FutureField"] = true
		}, false},
		{"prefixed_text", func(token map[string]any) {
			value := token["Value"].(map[string]any)
			value["string"] = "date \uFFFC"
			value["attachmentsByRange"] = map[string]any{"{5, 1}": map[string]any{"Type": "ExtensionInput"}}
		}, false},
		{"two_references", func(token map[string]any) {
			value := token["Value"].(map[string]any)
			value["string"] = "\uFFFC\uFFFC"
			value["attachmentsByRange"] = map[string]any{"{0, 1}": map[string]any{"Type": "ExtensionInput"}, "{1, 1}": map[string]any{"Type": "ExtensionInput"}}
		}, false},
		{"noncanonical_range", func(token map[string]any) {
			token["Value"].(map[string]any)["attachmentsByRange"] = map[string]any{"{0,1}": map[string]any{"Type": "ExtensionInput"}}
		}, false},
		{"foreign_action_same_key", func(token map[string]any) {}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name := "sendMailDraft"
			if tc.foreign {
				name = "saveMailDraft"
			}
			d := appleMailTestFind(t, name)
			root := appleMailBoundaryCompile(t, appleMailTestCall(d, true, nil)+"\n", true)
			index, params := appleMailBoundaryAction(t, root, "com.apple.mail."+d.Intent)
			token := trelloTestText("ExtensionInput")
			tc.mutate(token)
			params["sendLaterDate"] = token
			for _, o := range p15NativeImportRoundTrip(t, "mail-opaque-date-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[index].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatal("unqualified or non-singleton date token became a natural reference", o.plan)
				}
			}
		})
	}
}

func TestAppleMailWorkflowsTextInterpolationReferenceEdges(t *testing.T) {
	d := appleMailTestFind(t, "composeMailDraft")
	for _, legacy := range []bool{true, false} {
		for _, kind := range []string{"ActionOutput", "Variable", "literal_braces"} {
			t.Run(fmt.Sprintf("%s/legacy_%t", kind, legacy), func(t *testing.T) {
				prelude, expression := "", strconv.Quote("literal {Ask}")
				if legacy {
					expression = "'literal {Ask}'"
				}
				if kind != "literal_braces" {
					binding, ref := "let", "mailText"
					if kind == "Variable" {
						binding = "var"
					}
					if legacy {
						if kind == "Variable" {
							binding, ref = "", "@mailText"
						} else {
							binding = "const"
						}
					}
					if legacy && kind == "Variable" {
						prelude = "@mailText = text(\"original producer\")\n"
					} else {
						prelude = binding + " mailText = text(\"original producer\")\n"
					}
					expression = "f\"prefix {" + ref + "}\""
					if legacy {
						expression = "\"prefix {" + ref + "}\""
					}
				}
				root := appleMailBoundaryCompile(t, prelude+appleMailTestCall(d, legacy, map[string]string{"subject": expression, "body": expression})+"\n", legacy)
				index, params := appleMailBoundaryAction(t, root, "com.apple.mail.ComposeMessageIntent")
				for _, key := range []string{"subject", "body"} {
					if kind == "literal_braces" {
						if params[key] != "literal {Ask}" {
							t.Fatal("literal braces were interpreted", params[key])
						}
						continue
					}
					token, ok := params[key].(map[string]any)
					value, valueOK := token["Value"].(map[string]any)
					ranges, rangeOK := value["attachmentsByRange"].(map[string]any)
					body, bodyOK := ranges["{7, 1}"].(map[string]any)
					if !ok || !valueOK || !rangeOK || !bodyOK || token["WFSerializationType"] != "WFTextTokenString" || value["string"] != "prefix \uFFFC" || len(ranges) != 1 || body["Type"] != kind {
						t.Fatal("qualified text reference changed", params[key])
					}
					if kind == "ActionOutput" {
						found := false
						for _, row := range root["WFWorkflowActions"].([]any)[:index] {
							a := row.(map[string]any)
							p, _ := a["WFWorkflowActionParameters"].(map[string]any)
							if body["OutputUUID"] != "" && p["UUID"] == body["OutputUUID"] && a["WFWorkflowActionIdentifier"] == "is.workflow.actions.gettext" {
								found = true
							}
						}
						if !found {
							t.Fatal("text does not reference actual producer", body)
						}
					} else if body["VariableName"] != "mailText" {
						t.Fatal("text lost named variable", body)
					}
				}
				for _, o := range p15NativeImportRoundTrip(t, "mail-text-edge-"+kind, root, plist.XMLFormat, plist.BinaryFormat) {
					if o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[index].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, "composeMailDraft(")) {
						t.Fatal("qualified text lost natural strict import", o.plan)
					}
				}
			})
		}
	}
}
