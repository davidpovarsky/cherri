package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
)

func notificationInputWitness(t *testing.T) map[string]any {
	t.Helper()
	var data, err = os.ReadFile("docs/apple-runtime/triggers-27/advanced-witness.json")
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Rows []struct {
			TriggerInput map[string]any `json:"triggerInput"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	for _, row := range report.Rows {
		if row.TriggerInput != nil {
			return row.TriggerInput
		}
	}
	t.Fatal("missing native notification input witness")
	return nil
}

func compileTriggerInputSource(t *testing.T, code string, legacy bool) map[string]any {
	t.Helper()
	var root map[string]any
	var err error
	if legacy {
		root, err = compileLegacySourceToRawMapInMemory(code)
	} else {
		var encoded []byte
		encoded, err = CompileSourceToPlist("trigger-input.cherri", code)
		if err == nil {
			root, err = decodeShortcutRawMap(encoded)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func triggerInputActionParameters(root map[string]any, identifier string) []map[string]any {
	var parameters []map[string]any
	for _, action := range root["WFWorkflowActions"].([]any) {
		var object = action.(map[string]any)
		if object["WFWorkflowActionIdentifier"] == identifier {
			parameters = append(parameters, object["WFWorkflowActionParameters"].(map[string]any))
		}
	}
	return parameters
}

func TestNativeTriggerInputSharedCodecMatchesWitness(t *testing.T) {
	var witness = notificationInputWitness(t)
	var input, found = schema.LookupNativeTriggerInput("NotificationInput")
	if !found || input.ContentItemClass != "WFNotificationContentItem" {
		t.Fatal("notification input must derive from the witnessed native content class")
	}
	var value = EncodeReferenceValue(ReferenceToDescriptor(&backend.Reference{
		Kind: backend.RefTriggerOutput, TriggerIdentifier: input.Identifier,
		ProducerID: "must-not-leak", ProducerName: "must-not-leak",
	}))
	var raw, err = plist.Marshal(value, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	var actual map[string]any
	if _, err := plist.Unmarshal(raw, &actual); err != nil {
		t.Fatal(err)
	}
	if !plistValuesStrictlyEqual(actual, witness) {
		t.Fatalf("native TriggerOutput mismatch: %#v", actual)
	}
}

func TestNativeTriggerInputDirectCoercionAndUTF16(t *testing.T) {
	var witness = notificationInputWitness(t)
	for _, legacy := range []bool{true, false} {
		var dialect = "v2"
		var source = "getType(NotificationInput)\ntext(f\"😀 {NotificationInput}\")\ngetType(NotificationInput.text)\ngetType(NotificationInput.dictionary[\"probe\"])\n"
		if legacy {
			dialect = "legacy"
			source = "getType(NotificationInput)\ntext(\"😀 {NotificationInput}\")\ngetType(NotificationInput.text)\ngetType(NotificationInput.dictionary[\"probe\"])\n"
		}
		t.Run(dialect, func(t *testing.T) {
			var root = compileTriggerInputSource(t, source, legacy)
			var params = triggerInputActionParameters(root, "is.workflow.actions.gettypeaction")
			if len(params) != 3 {
				t.Fatalf("expected three direct input actions, got %d", len(params))
			}
			var direct = params[0]["WFInput"].(map[string]any)
			if direct["WFSerializationType"] != "WFTextTokenAttachment" || !plistValuesStrictlyEqual(direct["Value"], witness) {
				t.Fatalf("direct WFInput must be native TriggerOutput: %#v", direct)
			}
			var coerced = params[1]["WFInput"].(map[string]any)["Value"].(map[string]any)
			if coerced["Type"] != "TriggerOutput" || coerced["TriggerIdentifier"] != witness["TriggerIdentifier"] {
				t.Fatalf("coercion lost trigger identity: %#v", coerced)
			}
			var aggrs = coerced["Aggrandizements"].([]any)
			if len(aggrs) != 1 || aggrs[0].(map[string]any)["CoercionItemClass"] != "WFStringContentItem" {
				t.Fatalf("explicit Text coercion lost: %#v", aggrs)
			}
			var dictionaryInput = params[2]["WFInput"].(map[string]any)["Value"].(map[string]any)
			var dictionaryAggrs = dictionaryInput["Aggrandizements"].([]any)
			if dictionaryInput["TriggerIdentifier"] != witness["TriggerIdentifier"] || len(dictionaryAggrs) != 2 ||
				dictionaryAggrs[0].(map[string]any)["CoercionItemClass"] != "WFDictionaryContentItem" ||
				dictionaryAggrs[1].(map[string]any)["DictionaryKey"] != "probe" {
				t.Fatalf("dictionary coercion/index lost native input identity: %#v", dictionaryInput)
			}
			var texts = triggerInputActionParameters(root, "is.workflow.actions.gettext")
			if len(texts) != 1 {
				t.Fatalf("expected one Text action, got %d", len(texts))
			}
			var textValue = texts[0]["WFTextActionText"].(map[string]any)["Value"].(map[string]any)
			var attachments = textValue["attachmentsByRange"].(map[string]any)
			if textValue["string"] != "😀 \uFFFC" || len(attachments) != 1 || !plistValuesStrictlyEqual(attachments["{3, 1}"], witness) {
				t.Fatalf("inline input lost UTF-16/native identity: %#v", textValue)
			}
			if root["WFWorkflowHasShortcutInputVariables"] == true {
				t.Fatal("NotificationInput must not claim ExtensionInput")
			}
		})
	}
}

func TestNativeTriggerInputAliasesRetainContent(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		var source = "let event = NotificationInput\ngetType(event)\ngetType(event.text)\nvar saved = NotificationInput\ngetType(saved)\n"
		if legacy {
			source = "const event = NotificationInput\ngetType(event)\ngetType(event.text)\n@saved = NotificationInput\ngetType(@saved)\n"
		}
		var root = compileTriggerInputSource(t, source, legacy)
		var count int
		var visit func(any)
		visit = func(value any) {
			switch x := value.(type) {
			case map[string]any:
				if x["Type"] == "TriggerOutput" {
					if x["TriggerIdentifier"] != "WFNotificationTrigger" {
						t.Fatalf("legacy=%t: alias lost input identity: %#v", legacy, x)
					}
					count++
				}
				if x["Type"] == "ExtensionInput" {
					t.Fatal("event input was aliased to ShortcutInput")
				}
				for _, nested := range x {
					visit(nested)
				}
			case []any:
				for _, nested := range x {
					visit(nested)
				}
			}
		}
		visit(root)
		if count < 2 {
			t.Fatalf("legacy=%t: const/let and mutable bindings lost native producers: %d", legacy, count)
		}
	}
}

func TestNativeTriggerInputNaturalDecompileRoundTrip(t *testing.T) {
	var witness = notificationInputWitness(t)
	var doc, raw = semBuildDocFromActions(t, []any{
		map[string]any{
			"WFWorkflowActionIdentifier": "is.workflow.actions.gettypeaction",
			"WFWorkflowActionParameters": map[string]any{"WFInput": map[string]any{
				"WFSerializationType": "WFTextTokenAttachment", "Value": witness,
			}},
		},
		map[string]any{
			"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
			"WFWorkflowActionParameters": map[string]any{"WFTextActionText": map[string]any{
				"WFSerializationType": "WFTextTokenString",
				"Value":               map[string]any{"string": "😀 \uFFFC", "attachmentsByRange": map[string]any{"{3, 1}": witness}},
			}},
		},
	}, plist.XMLFormat)
	var plan, legacy, v2, _, _ = semVerifyDualHybrid(t, doc)
	if plan.NaturalVerifiedCount != 2 || plan.ExactNativeCount != 0 {
		t.Fatalf("trigger input must decompile naturally: %+v", plan.Decisions)
	}
	for _, source := range []string{legacy, v2} {
		if !strings.Contains(source, "NotificationInput") {
			t.Fatal("missing natural NotificationInput reference")
		}
	}
	for _, decision := range plan.Decisions {
		for _, call := range []string{decision.LegacyCall, decision.V2Call} {
			for _, escape := range []string{"rawRef(", "native.ref(", "rawAction(", "native.action(", "rawPlist(", "native.workflow("} {
				if strings.Contains(call, escape) {
					t.Fatalf("native input hidden behind compatibility syntax %s", escape)
				}
			}
		}
	}
	var natural = decompileForMobile(raw, "Notification Input")
	if !natural.OK || !strings.Contains(natural.Source, "NotificationInput") {
		t.Fatalf("semantic decompile failed: %s / %s", natural.Error, natural.Source)
	}
	for _, escape := range []string{"rawRef(", "native.ref(", "rawAction(", "native.action(", "rawPlist(", "native.workflow("} {
		if strings.Contains(natural.Source, escape) {
			t.Fatalf("semantic input source requires compatibility syntax: %s", escape)
		}
	}
	compileTriggerInputSource(t, natural.Source, true)
}

func TestNativeTriggerInputUnknownIdentityFailsClosed(t *testing.T) {
	for _, value := range []map[string]any{
		{"Type": "TriggerOutput"},
		{"Type": "TriggerOutput", "TriggerIdentifier": "WFUnknownTrigger"},
		{"Type": "TriggerOutput", "TriggerIdentifier": "WFNotificationTrigger", "OutputUUID": "unexpected"},
	} {
		if _, supported := nativeTriggerInputName(value); supported {
			t.Fatalf("unrepresentable native input accepted: %#v", value)
		}
		if !hasUnrepresentableTextToken(value) {
			t.Fatal("unknown input must remain on the separate compatibility path")
		}
	}
}

// Bind every exposed global and every deliberately absent family to the actual
// native runtime discovery. A constructor serialization alone is not acceptance.
func TestNativeTriggerInputFamilyCoverage(t *testing.T) {
	var data, err = os.ReadFile("docs/apple-runtime/triggers-27/input-witness.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	var decoder = json.NewDecoder(bytes.NewReader(data))
	var seen, available int
	for {
		var row struct {
			Kind         string
			Family       string
			Identifier   string
			ContentClass *string
			Serialized   map[string]any
		}
		if err := decoder.Decode(&row); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if row.Kind != "triggerInput" {
			continue
		}
		seen++
		var spec, exists = schema.NativeTriggerSpecs[row.Family]
		if !exists || spec.Identifier != row.Identifier {
			t.Fatalf("canonical native family diverged: %s", row.Family)
		}
		if row.ContentClass == nil {
			if spec.InputName != "" {
				t.Fatalf("nil-content family must not expose a usable input: %s", row.Family)
			}
			continue
		}
		available++
		var input, found = schema.LookupNativeTriggerInput(spec.InputName)
		if !found || input.ContentItemClass != *row.ContentClass {
			t.Fatalf("input surface differs from native content class: %s", row.Family)
		}
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy=%t", row.Family, legacy), func(t *testing.T) {
				var source = fmt.Sprintf("getType(%s)\ntext(f\"😀 {%s}\")\n", input.Name, input.Name)
				if legacy {
					source = fmt.Sprintf("getType(%s)\ntext(\"😀 {%s}\")\n", input.Name, input.Name)
				}
				var root = compileTriggerInputSource(t, source, legacy)
				var direct = triggerInputActionParameters(root, "is.workflow.actions.gettypeaction")[0]["WFInput"].(map[string]any)["Value"]
				if !plistValuesStrictlyEqual(direct, row.Serialized) {
					t.Fatalf("native family input mismatch: %#v", direct)
				}
				var textValue = triggerInputActionParameters(root, "is.workflow.actions.gettext")[0]["WFTextActionText"].(map[string]any)["Value"].(map[string]any)
				if !plistValuesStrictlyEqual(textValue["attachmentsByRange"].(map[string]any)["{3, 1}"], row.Serialized) {
					t.Fatalf("native inline family input mismatch: %#v", textValue)
				}
				if actual := decompValueObject(row.Serialized); actual != input.Name {
					t.Fatalf("natural input reverse mismatch: %q", actual)
				}
			})
		}
	}
	if seen != len(schema.NativeTriggerSpecs)-len(undiscoveredTriggerFamilies) || available != len(schema.NativeTriggerInputs()) {
		t.Fatalf("native input coverage differs: families=%d inputs=%d", seen, available)
	}
}

func TestNativeTriggerInputNotificationProperties(t *testing.T) {
	var data, err = os.ReadFile("docs/apple-runtime/triggers-27/input-property-witness.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	var decoder = json.NewDecoder(bytes.NewReader(data))
	var properties int
	for {
		var row struct {
			Kind          string
			Name          string
			Serialized    map[string]any
			Restored      map[string]any
			RestoredClass string
		}
		if err := decoder.Decode(&row); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if row.Kind != "propertyReference" {
			continue
		}
		properties++
		t.Run(row.Name, func(t *testing.T) {
			if row.RestoredClass != "WFTriggerInputVariable" || !plistValuesStrictlyEqual(row.Serialized, row.Restored) {
				t.Fatal("fixture is not a native input property serialization round-trip")
			}
			for _, legacy := range []bool{true, false} {
				var ref = fmt.Sprintf("NotificationInput['%s']", row.Name)
				var source = fmt.Sprintf("getType(%s)\ntext(f\"😀 {%s}\")\n", ref, ref)
				if legacy {
					source = fmt.Sprintf("getType(%s)\ntext(\"😀 {%s}\")\n", ref, ref)
				}
				var root = compileTriggerInputSource(t, source, legacy)
				var direct = triggerInputActionParameters(root, "is.workflow.actions.gettypeaction")[0]["WFInput"].(map[string]any)["Value"]
				if !plistValuesStrictlyEqual(direct, row.Serialized) {
					t.Fatalf("legacy=%t: native property mismatch: %#v", legacy, direct)
				}
				var textValue = triggerInputActionParameters(root, "is.workflow.actions.gettext")[0]["WFTextActionText"].(map[string]any)["Value"].(map[string]any)
				if !plistValuesStrictlyEqual(textValue["attachmentsByRange"].(map[string]any)["{3, 1}"], row.Serialized) {
					t.Fatalf("legacy=%t: inline property mismatch: %#v", legacy, textValue)
				}
			}
			var doc, _ = semBuildDocFromActions(t, []any{map[string]any{
				"WFWorkflowActionIdentifier": "is.workflow.actions.gettypeaction",
				"WFWorkflowActionParameters": map[string]any{"WFInput": map[string]any{
					"WFSerializationType": "WFTextTokenAttachment", "Value": row.Serialized,
				}},
			}}, plist.XMLFormat)
			var plan, _, _, _, _ = semVerifyDualHybrid(t, doc)
			if plan.NaturalVerifiedCount != 1 || plan.ExactNativeCount != 0 {
				t.Fatalf("property must decompile naturally in both dialects: %+v", plan.Decisions)
			}
		})
	}
	if properties != 9 {
		t.Fatalf("expected nine independently witnessed notification properties, got %d", properties)
	}
}

func TestNativeTriggerInputUnsupportedFieldsRemainExact(t *testing.T) {
	for _, value := range []map[string]any{
		{"Type": "TriggerOutput", "TriggerIdentifier": "WFNotificationTrigger", "FutureField": true},
		{"Type": "TriggerOutput", "TriggerIdentifier": "WFNotificationTrigger", "Aggrandizements": "invalid"},
		{"Type": "TriggerOutput", "TriggerIdentifier": "WFNotificationTrigger", "Aggrandizements": []any{
			map[string]any{"Type": "WFPropertyVariableAggrandizement", "PropertyName": "Associated Content", "PropertyUserInfo": "opaque"},
		}},
		{"Type": "TriggerOutput", "TriggerIdentifier": "WFNotificationTrigger", "Aggrandizements": []any{
			map[string]any{"Type": "WFPropertyVariableAggrandizement", "PropertyName": "Associated Content", "FutureField": true},
		}},
	} {
		if !hasUnrepresentableTextToken(value) {
			t.Fatalf("unsupported input fields would be lost: %#v", value)
		}
		var context semanticImportContext
		if _, natural := context.renderAttachmentBodyPair(value, false); natural {
			t.Fatal("unsupported input fields must not be promoted as natural")
		}
	}
}

func TestNativeTriggerInputLiteralPlaceholderCarrier(t *testing.T) {
	var root = compileTriggerInputSource(t, "text(f\"\uFFFC😀{NotificationInput}\")\n", false)
	var texts = triggerInputActionParameters(root, "is.workflow.actions.gettext")
	var found bool
	for _, parameters := range texts {
		var token, okay = parameters["WFTextActionText"].(map[string]any)
		if !okay {
			continue
		}
		var body = token["Value"].(map[string]any)
		for _, raw := range body["attachmentsByRange"].(map[string]any) {
			var reference = raw.(map[string]any)
			if reference["Type"] == "TriggerOutput" {
				found = reference["TriggerIdentifier"] == "WFNotificationTrigger"
			}
		}
	}
	if !found {
		t.Fatal("literal U+FFFC carrier lost trigger input identity")
	}
}
