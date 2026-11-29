package main

// These packets recompile the exact authenticated original source through the
// public filename API. Only generated native identities and the compiler-owned
// self-workflow name may differ. No plist or source text is edited.
import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"howett.net/plist"
)

const p15CompleteInputSchema = "cherri-native-complete-packet-inputs/1"
const p15CompletePacketSchema = "cherri-native-complete-packet/1"
const p15CompletePacketLimit = 128 * 1024 * 1024

var p15CompleteSHA = regexp.MustCompile("^[0-9a-f]{64}$")
var p15CompleteCommit = regexp.MustCompile("^[0-9a-f]{40}$")
var p15CompleteToken = regexp.MustCompile("^[0-9a-f]{32}$")
var p15CompleteUUID = regexp.MustCompile("(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

type p15CompleteInputCase struct {
	Group                            string `json:"group"`
	Requirement                      string `json:"requirement"`
	CaseID                           string `json:"caseId"`
	Dialect                          string `json:"dialect"`
	BuildProfile                     string `json:"buildProfile"`
	CanonicalExportBase64            string `json:"canonicalExportBase64"`
	CanonicalExportSHA256            string `json:"canonicalExportSHA256"`
	CanonicalExportBytes             int    `json:"canonicalExportBytes"`
	CanonicalGoStreamSHA256          string `json:"canonicalGoStreamSHA256"`
	CanonicalGoTest                  string `json:"canonicalGoTest"`
	SourceBase64                     string `json:"sourceBase64"`
	SourceSHA256                     string `json:"sourceSHA256"`
	SourceBytes                      int    `json:"sourceBytes"`
	CanonicalUnsignedBase64          string `json:"canonicalUnsignedBase64"`
	CanonicalUnsignedSHA256          string `json:"canonicalUnsignedSHA256"`
	CanonicalUnsignedBytes           int    `json:"canonicalUnsignedBytes"`
	LiveSigningEntryContractRequired bool   `json:"liveSigningEntryContractRequired"`
}

type p15CompleteInputs struct {
	Schema                  string                 `json:"schema"`
	CompilerCommitSHA       string                 `json:"compilerCommitSha"`
	CompilerTreeSHA         string                 `json:"compilerTreeSha"`
	PacketToken             string                 `json:"packetToken"`
	Cases                   []p15CompleteInputCase `json:"cases"`
	NativeExecuted          bool                   `json:"nativeExecuted"`
	FormalAcceptanceGranted bool                   `json:"formalAcceptanceGranted"`
}

type p15CompleteGraphBinding struct {
	NativeUUIDs     map[string]string `json:"nativeUUIDs"`
	ControlGroups   map[string]string `json:"controlGroups"`
	SelfCalls       int               `json:"selfCalls"`
	RootNameChanged bool              `json:"rootNameChanged"`
	ActionCount     int               `json:"actionCount"`
}

func p15CompleteDigest(raw []byte) string { return fmt.Sprintf("%x", sha256.Sum256(raw)) }

func p15CompleteBlob(encoded string, size int, digest string, limit int) ([]byte, error) {
	if size <= 0 || size > limit || !p15CompleteSHA.MatchString(digest) || len(encoded) > 4*((limit+2)/3) {
		return nil, fmt.Errorf("complete packet byte binding")
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(raw) != size || p15CompleteDigest(raw) != digest || base64.StdEncoding.EncodeToString(raw) != encoded {
		return nil, fmt.Errorf("complete packet original bytes differ")
	}
	return raw, nil
}

// A duplicate JSON key must not select a different case/source depending on the
// reader. The following token walk preserves json.Number and rejects duplicates
// before decoding the closed input struct.
func p15CompleteJSON(raw []byte, target any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	nodes := 0
	var visit func(int) error
	visit = func(depth int) error {
		nodes++
		if depth > 96 || nodes > 2000000 {
			return fmt.Errorf("complete packet JSON bound")
		}
		token, err := d.Token()
		if err != nil {
			return err
		}
		delim, isDelim := token.(json.Delim)
		if !isDelim {
			return nil
		}
		switch delim {
		case '{':
			keys := map[string]bool{}
			for d.More() {
				key, err := d.Token()
				if err != nil {
					return err
				}
				name, ok := key.(string)
				if !ok || keys[name] {
					return fmt.Errorf("duplicate complete packet JSON key")
				}
				keys[name] = true
				if err := visit(depth + 1); err != nil {
					return err
				}
			}
			end, err := d.Token()
			if err != nil || end != json.Delim('}') {
				return fmt.Errorf("complete packet object close")
			}
		case '[':
			for d.More() {
				if err := visit(depth + 1); err != nil {
					return err
				}
			}
			end, err := d.Token()
			if err != nil || end != json.Delim(']') {
				return fmt.Errorf("complete packet array close")
			}
		default:
			return fmt.Errorf("unexpected complete packet delimiter")
		}
		return nil
	}
	if err := visit(0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("trailing complete packet JSON")
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	d.UseNumber()
	if err := d.Decode(target); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("trailing complete packet JSON")
	}
	return nil
}

func p15CompleteDecodeInputs(raw []byte) (p15CompleteInputs, error) {
	var input p15CompleteInputs
	if len(raw) == 0 || len(raw) > p15CompletePacketLimit {
		return input, fmt.Errorf("complete packet input size")
	}
	if err := p15CompleteJSON(raw, &input); err != nil {
		return input, err
	}
	if input.Schema != p15CompleteInputSchema || !p15CompleteCommit.MatchString(input.CompilerCommitSHA) ||
		!p15CompleteCommit.MatchString(input.CompilerTreeSHA) || !p15CompleteToken.MatchString(input.PacketToken) ||
		input.PacketToken == strings.Repeat("0", 32) || input.NativeExecuted || input.FormalAcceptanceGranted ||
		len(input.Cases) != 122 {
		return input, fmt.Errorf("complete packet input identity")
	}
	counts := map[string]int{"F02": 1, "RP12": 50, "RP14": 1, "RP15": 1, "RP17": 1, "RP18": 1, "RP19": 1, "RP21": 18, "RP22": 1, "RP24": 1, "RP25": 13, "RP26": 3, "BRG08": 1, "BRG10": 1, "BRG11": 1, "BRG12": 1, "BRG13": 1, "BRG14": 7, "BRG15": 1, "BRG16": 15, "BRG26": 2}
	groups := map[string]int{"flow": 3, "loops": 3, "numeric": 37, "typed": 14, "rp12": 50, "signing": 2, "supplement": 13}
	seen := map[string]bool{}
	for _, item := range input.Cases {
		key := item.Requirement + "/" + item.CaseID
		if counts[item.Requirement] <= 0 || groups[item.Group] <= 0 || seen[key] || item.CaseID == "" ||
			len(key) > 512 || strings.ContainsRune(key, 0) || item.BuildProfile != "debug" ||
			(item.Dialect != "v2" && item.Dialect != "legacy") ||
			item.LiveSigningEntryContractRequired != (item.Group == "signing") ||
			(item.Dialect == "legacy" && item.Group != "signing") || !p15CompleteSHA.MatchString(item.CanonicalGoStreamSHA256) {
			return input, fmt.Errorf("complete packet case inventory")
		}
		counts[item.Requirement]--
		groups[item.Group]--
		seen[key] = true
		if _, _, _, err := p15CompleteCaseBytes(item); err != nil {
			return input, err
		}
	}
	for _, count := range counts {
		if count != 0 {
			return input, fmt.Errorf("complete packet requirement count")
		}
	}
	for _, count := range groups {
		if count != 0 {
			return input, fmt.Errorf("complete packet group count")
		}
	}
	return input, nil
}

func p15CompleteCaseBytes(item p15CompleteInputCase) (map[string]any, []byte, []byte, error) {
	exportRaw, err := p15CompleteBlob(item.CanonicalExportBase64, item.CanonicalExportBytes, item.CanonicalExportSHA256, 16*1024*1024)
	if err != nil {
		return nil, nil, nil, err
	}
	var original map[string]any
	if err := p15CompleteJSON(exportRaw, &original); err != nil {
		return nil, nil, nil, err
	}
	source, err := p15CompleteBlob(item.SourceBase64, item.SourceBytes, item.SourceSHA256, 1024*1024)
	if err != nil {
		return nil, nil, nil, err
	}
	unsigned, err := p15CompleteBlob(item.CanonicalUnsignedBase64, item.CanonicalUnsignedBytes, item.CanonicalUnsignedSHA256, 8*1024*1024)
	if err != nil {
		return nil, nil, nil, err
	}
	if original["requirement"] != item.Requirement || original["caseId"] != item.CaseID ||
		original["nativeExecuted"] != false || original["formalAcceptanceGranted"] != false {
		return nil, nil, nil, fmt.Errorf("complete packet original export identity")
	}
	prefixes := map[string]string{"flow": "TestP15NativeFlowContractFixtureExport/", "loops": "TestP15NativeLoopContractFixtureExport/", "numeric": "TestP15NativeNumericContractFixtureExport/", "typed": "TestP15NativeTypedDefaultFixtureExport/", "rp12": "TestP15NativeRP12OriginalFixtureExport/", "signing": "TestP15NativeExplicitSigningFixtureExport/", "supplement": "TestP15NativeCompleteSupplementFixtureExport/"}
	prefix, ok := prefixes[item.Group]
	if !ok || !strings.HasPrefix(item.CanonicalGoTest, prefix) {
		return nil, nil, nil, fmt.Errorf("complete packet original Go test")
	}
	if item.Group != "signing" {
		if original["sourceBase64"] != item.SourceBase64 || original["sourceSha256"] != item.SourceSHA256 ||
			original["unsignedBase64"] != item.CanonicalUnsignedBase64 || original["unsignedSha256"] != item.CanonicalUnsignedSHA256 {
			return nil, nil, nil, fmt.Errorf("complete packet substituted source or unsigned")
		}
	} else {
		s, okS := original["currentSource"].(map[string]any)
		u, okU := original["currentUnsigned"].(map[string]any)
		if !okS || !okU || s["base64"] != item.SourceBase64 || s["sha256"] != item.SourceSHA256 ||
			u["base64"] != item.CanonicalUnsignedBase64 || u["sha256"] != item.CanonicalUnsignedSHA256 {
			return nil, nil, nil, fmt.Errorf("complete packet original signing authority")
		}
	}
	return original, source, unsigned, nil
}

func p15CompleteVariantIDs(item p15CompleteInputCase, original map[string]any) ([]string, error) {
	if item.Group == "signing" {
		// The ten real A-then-B entry/protocol variants have a separate live
		// producer. These two canonical records cannot substitute for them.
		return []string{}, nil
	}
	if item.Requirement == "RP26" {
		rows, ok := original["inputCases"].([]any)
		names := []string{"empty_dictionary", "marker_only", "magic_only", "wrong_magic", "wrong_marker", "present_empty_magic", "valid_private_markers"}
		if !ok || len(rows) != len(names) {
			return nil, fmt.Errorf("complete packet original input matrix")
		}
		result := []string{}
		for i, row := range rows {
			value, ok := row.(map[string]any)
			if !ok || len(value) != 3 || value["name"] != names[i] || value["dispatch"] != (i == 6) {
				return nil, fmt.Errorf("complete packet original input row")
			}
			if _, ok := value["input"].(map[string]any); !ok {
				return nil, fmt.Errorf("complete packet dictionary input")
			}
			result = append(result, "input."+names[i])
		}
		return result, nil
	}
	if item.Requirement == "BRG14" && item.CaseID == "joined_values" {
		semantics, ok := original["expectedLanguageSemantics"].(map[string]any)
		if !ok || !reflect.DeepEqual(semantics["requiredMenuSelections"], []any{"A", "B"}) {
			return nil, fmt.Errorf("complete packet original menu rows")
		}
		return []string{"menu.A", "menu.B"}, nil
	}
	return []string{"original"}, nil
}

func p15CompleteName(key, token string) (string, error) {
	if key == "" || len(key) > 512 || strings.ContainsRune(key, 0) || !p15CompleteToken.MatchString(token) ||
		token == strings.Repeat("0", 32) {
		return "", fmt.Errorf("complete packet unique name")
	}
	return "CherriNative_" + p15CompleteDigest([]byte(key))[:20] + "_" + token, nil
}

func p15CompleteDocument(raw []byte) (map[string]any, []map[string]any, error) {
	var doc map[string]any
	if _, err := plist.Unmarshal(raw, &doc); err != nil {
		return nil, nil, err
	}
	values, ok := doc["WFWorkflowActions"].([]any)
	if !ok || len(values) == 0 || len(values) > 10000 {
		return nil, nil, fmt.Errorf("complete packet action array")
	}
	actions := make([]map[string]any, len(values))
	for i, row := range values {
		action, ok := row.(map[string]any)
		if !ok {
			return nil, nil, fmt.Errorf("complete packet action envelope")
		}
		if id, ok := action["WFWorkflowActionIdentifier"].(string); !ok || id == "" {
			return nil, nil, fmt.Errorf("complete packet action identifier")
		}
		if p, present := action["WFWorkflowActionParameters"]; present {
			if _, ok := p.(map[string]any); !ok {
				return nil, nil, fmt.Errorf("complete packet parameter envelope")
			}
		}
		actions[i] = action
	}
	return doc, actions, nil
}

func p15CompleteGraph(canonicalRaw, candidateRaw []byte, source, oldName, newName string) (p15CompleteGraphBinding, error) {
	binding := p15CompleteGraphBinding{NativeUUIDs: map[string]string{}, ControlGroups: map[string]string{}}
	oldDoc, oldActions, err := p15CompleteDocument(canonicalRaw)
	if err != nil {
		return binding, err
	}
	newDoc, newActions, err := p15CompleteDocument(candidateRaw)
	if err != nil {
		return binding, err
	}
	if oldName == "" || newName == "" || len(oldActions) != len(newActions) {
		return binding, fmt.Errorf("complete packet cardinality or name")
	}
	binding.ActionCount = len(oldActions)
	seenOld, seenNew := map[string]bool{}, map[string]bool{}
	groupOld, groupNew := map[string]bool{}, map[string]bool{}
	add := func(before, after string, groups bool) error {
		if !p15CompleteUUID.MatchString(before) || !p15CompleteUUID.MatchString(after) ||
			strings.ReplaceAll(before, "-", "") == strings.Repeat("0", 32) ||
			strings.ReplaceAll(after, "-", "") == strings.Repeat("0", 32) {
			return fmt.Errorf("complete packet native UUID")
		}
		// Any identity present in the original authored bytes is fixed. This
		// conservative guard also protects a quoted identity in user data.
		if strings.Contains(strings.ToLower(source), strings.ToLower(before)) && before != after {
			return fmt.Errorf("complete packet authored UUID changed")
		}
		a, b := strings.ToLower(before), strings.ToLower(after)
		if groups {
			if previous, exists := binding.ControlGroups[before]; exists {
				if previous != after {
					return fmt.Errorf("complete packet split control group")
				}
				return nil
			}
			if groupOld[a] || groupNew[b] || seenOld[a] || seenNew[b] {
				return fmt.Errorf("complete packet group collision")
			}
			groupOld[a], groupNew[b] = true, true
			binding.ControlGroups[before] = after
		} else {
			if seenOld[a] || seenNew[b] || groupOld[a] || groupNew[b] {
				return fmt.Errorf("complete packet producer collision")
			}
			seenOld[a], seenNew[b] = true, true
			binding.NativeUUIDs[before] = after
		}
		return nil
	}
	for i, old := range oldActions {
		next := newActions[i]
		if old["WFWorkflowActionIdentifier"] != next["WFWorkflowActionIdentifier"] {
			return binding, fmt.Errorf("complete packet action order")
		}
		op, ohas := old["WFWorkflowActionParameters"]
		np, nhas := next["WFWorkflowActionParameters"]
		if ohas != nhas {
			return binding, fmt.Errorf("complete packet parameter presence")
		}
		if !ohas {
			continue
		}
		a, b := op.(map[string]any), np.(map[string]any)
		for _, field := range []string{"UUID", "GroupingIdentifier"} {
			x, xok := a[field]
			y, yok := b[field]
			if xok != yok {
				return binding, fmt.Errorf("complete packet identity presence")
			}
			if !xok {
				continue
			}
			s, sok := x.(string)
			q, qok := y.(string)
			if !sok || !qok {
				return binding, fmt.Errorf("complete packet identity type")
			}
			if field == "GroupingIdentifier" {
				switch old["WFWorkflowActionIdentifier"] {
				case "is.workflow.actions.conditional", "is.workflow.actions.choosefrommenu", "is.workflow.actions.repeat.count", "is.workflow.actions.repeat.each":
				default:
					if !reflect.DeepEqual(x, y) {
						return binding, fmt.Errorf("complete packet noncontrol data changed")
					}
					continue
				}
			}
			if err := add(s, q, field == "GroupingIdentifier"); err != nil {
				return binding, err
			}
		}
	}
	var compare func(any, any, string, int) error
	compare = func(left, right any, path string, state int) error {
		if reflect.TypeOf(left) != reflect.TypeOf(right) {
			return fmt.Errorf("complete packet type changed at %s", path)
		}
		switch l := left.(type) {
		case map[string]any:
			r := right.(map[string]any)
			if len(l) != len(r) {
				return fmt.Errorf("complete packet field presence at %s", path)
			}
			for key, value := range l {
				next, present := r[key]
				if !present {
					return fmt.Errorf("complete packet field missing at %s", path)
				}
				if state == 1 && key == "OutputUUID" && l["Type"] == "ActionOutput" {
					before, ok := value.(string)
					after, good := next.(string)
					if !ok || !good || binding.NativeUUIDs[before] != after {
						return fmt.Errorf("complete packet ActionOutput identity")
					}
					continue
				}
				childState := 0
				inParameters := strings.HasPrefix(path, "root.WFWorkflowActions[") && strings.Contains(path, "].WFWorkflowActionParameters")
				if inParameters && key == "Value" {
					if l["WFSerializationType"] == "WFTextTokenAttachment" {
						childState = 1
					}
					if l["WFSerializationType"] == "WFTextTokenString" {
						childState = 2
					}
				}
				if state == 2 && key == "attachmentsByRange" {
					childState = 3
				}
				if state == 3 {
					childState = 1
				}
				if err := compare(value, next, path+"."+key, childState); err != nil {
					return err
				}
			}
		case []any:
			r := right.([]any)
			if len(l) != len(r) {
				return fmt.Errorf("complete packet collection cardinality")
			}
			for i, value := range l {
				if err := compare(value, r[i], fmt.Sprintf("%s[%d]", path, i), 0); err != nil {
					return err
				}
			}
		default:
			if !reflect.DeepEqual(left, right) {
				return fmt.Errorf("complete packet value changed at %s", path)
			}
		}
		return nil
	}
	// Work on decoded copies only. No original or compiled plist is modified.
	for i, old := range oldActions {
		op, ok := old["WFWorkflowActionParameters"].(map[string]any)
		if !ok {
			continue
		}
		np := newActions[i]["WFWorkflowActionParameters"].(map[string]any)
		for _, field := range []string{"UUID", "GroupingIdentifier"} {
			before, present := op[field]
			if !present {
				continue
			}
			s := before.(string)
			if field == "UUID" {
				op[field] = binding.NativeUUIDs[s]
			} else if mapped, ok := binding.ControlGroups[s]; ok {
				op[field] = mapped
			}
		}
		if old["WFWorkflowActionIdentifier"] == "is.workflow.actions.runworkflow" {
			oldTarget, ok := op["WFWorkflowName"].(string)
			if ok && oldTarget == oldName {
				if np["WFWorkflowName"] != newName {
					return binding, fmt.Errorf("complete packet self workflow target")
				}
				if descriptor, present := op["WFWorkflow"]; present {
					// Rebind only the exact compiler-owned native self descriptor.
					// Identically shaped authored dictionaries elsewhere stay exact.
					oldSelf, oldOK := descriptor.(map[string]any)
					newSelf, newOK := np["WFWorkflow"].(map[string]any)
					if !oldOK || !newOK || len(oldSelf) != 2 || len(newSelf) != 2 ||
						oldSelf["isSelf"] != true || newSelf["isSelf"] != true ||
						oldSelf["workflowName"] != oldName || newSelf["workflowName"] != newName {
						return binding, fmt.Errorf("complete packet self workflow descriptor")
					}
					oldSelf["workflowName"] = newName
				}
				op["WFWorkflowName"] = newName
				binding.SelfCalls++
			}
		}
	}
	if original, present := oldDoc["WFWorkflowName"]; present {
		candidate, present := newDoc["WFWorkflowName"]
		if !present {
			return binding, fmt.Errorf("complete packet root name presence")
		}
		if original == oldName {
			if candidate != newName {
				return binding, fmt.Errorf("complete packet root name")
			}
			oldDoc["WFWorkflowName"] = newName
			binding.RootNameChanged = true
		}
	}
	if err := compare(oldDoc, newDoc, "root", 0); err != nil {
		return binding, err
	}
	return binding, nil
}

func TestP15NativeCompleteRuntimePackets(t *testing.T) {
	path := os.Getenv("CHERRI_NATIVE_COMPLETE_PACKET_INPUTS")
	if path == "" {
		// A normal package test has no source-authenticated canonical stream.
		// No fixture is emitted and no native producer credit can be granted.
		if _, err := p15CompleteName("RP24/full-original-scenario/original", strings.Repeat("0", 32)); err == nil {
			t.Fatal("zero native token accepted")
		}
		t.Log("COMPLETE_NATIVE_PACKET_INPUTS_NOT_PROVIDED; no packet or runtime evidence")
		return
	}
	pin := os.Getenv("CHERRI_NATIVE_COMPLETE_PACKET_INPUT_SHA256")
	if !p15CompleteSHA.MatchString(pin) {
		t.Fatal("missing exact canonical input pin")
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Mode()&os.ModeSymlink != 0 || st.Size() > p15CompletePacketLimit {
		t.Fatal("canonical packet input file", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || p15CompleteDigest(raw) != pin {
		t.Fatal("canonical packet input pin", err)
	}
	input, err := p15CompleteDecodeInputs(raw)
	if err != nil {
		t.Fatal(err)
	}
	if input.CompilerCommitSHA != os.Getenv("CHERRI_NATIVE_COMPLETE_COMPILER_SHA") || input.CompilerTreeSHA != os.Getenv("CHERRI_NATIVE_COMPLETE_COMPILER_TREE") {
		t.Fatal("canonical source environment differs")
	}
	count := 0
	names := map[string]bool{}
	for _, item := range input.Cases {
		original, source, canonicalRaw, err := p15CompleteCaseBytes(item)
		if err != nil {
			t.Fatal(err)
		}
		variants, err := p15CompleteVariantIDs(item, original)
		if err != nil {
			t.Fatal(err)
		}
		for _, variant := range variants {
			key := item.Requirement + "/" + item.CaseID + "/" + variant
			t.Run(key, func(t *testing.T) {
				name, err := p15CompleteName(key, input.PacketToken)
				if err != nil {
					t.Fatal(err)
				}
				if names[name] {
					t.Fatal("native packet name collision")
				}
				names[name] = true
				filename, ok := original["compileFilename"].(string)
				if item.Group == "rp12" {
					metadata, valid := original["originalCase"].(map[string]any)
					if !valid {
						t.Fatal("original RP12 metadata missing")
					}
					filename, ok = metadata["compileFilename"].(string)
				}
				if !ok || filename == "" {
					t.Fatal("original compile filename missing")
				}
				oldName := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
				candidate, err := CompileSourceToPlist(name+".cherri", string(source))
				if err != nil {
					t.Fatal(err)
				}
				binding, err := p15CompleteGraph(canonicalRaw, candidate, string(source), oldName, name)
				if err != nil {
					t.Fatal(err)
				}
				result := map[string]any{
					"schema": p15CompletePacketSchema, "requirement": item.Requirement, "caseId": item.CaseID, "variantId": variant,
					"group": item.Group, "dialect": item.Dialect, "buildProfile": item.BuildProfile, "packetToken": input.PacketToken,
					"compilerCommitSha": input.CompilerCommitSHA, "compilerTreeSha": input.CompilerTreeSHA,
					"workflowName": name, "compileFilename": name + ".cherri", "canonicalCompileFilename": filename,
					"canonicalExportSHA256": item.CanonicalExportSHA256, "canonicalGoStreamSHA256": item.CanonicalGoStreamSHA256,
					"canonicalUnsignedSHA256": item.CanonicalUnsignedSHA256, "sourceBase64": item.SourceBase64,
					"sourceSHA256": item.SourceSHA256, "sourceBytes": item.SourceBytes,
					"unsignedBase64": base64.StdEncoding.EncodeToString(candidate), "unsignedSHA256": p15CompleteDigest(candidate),
					"unsignedBytes": len(candidate), "actionCount": binding.ActionCount, "graphBinding": binding,
					"nativeExecuted": false, "formalAcceptanceGranted": false,
				}
				encoded, err := json.Marshal(result)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("P15_NATIVE_COMPLETE_PACKET sha256=%s bytes=%d base64=%s", p15CompleteDigest(encoded), len(encoded), base64.StdEncoding.EncodeToString(encoded))
				count++
			})
		}
	}
	if count != 139 || len(names) != 139 {
		t.Fatalf("complete native packet inventory %d", count)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(raw, after) {
		t.Fatal("canonical inputs changed", err)
	}
}

func p15CompleteCloneDocument(t *testing.T, raw []byte, edit func(map[string]any)) []byte {
	t.Helper()
	var value map[string]any
	if _, err := plist.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	edit(value)
	result, err := plist.Marshal(value, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestP15NativeCompletePacketGraphGuards(t *testing.T) {
	source := "function same(value:Text)->Text{return value}\nlet a=text(\"שלום👩‍💻\")\nreturn same(a)\n"
	oldName := "complete-original"
	newName := "CherriNative_Control_11111111111111111111111111111111"
	oldRaw, err := CompileSourceToPlist(oldName+".cherri", source)
	if err != nil {
		t.Fatal(err)
	}
	newRaw, err := CompileSourceToPlist(newName+".cherri", source)
	if err != nil {
		t.Fatal(err)
	}
	binding, err := p15CompleteGraph(oldRaw, newRaw, source, oldName, newName)
	if err != nil || binding.SelfCalls == 0 || len(binding.NativeUUIDs) == 0 {
		t.Fatal("actual complete packet equivalence", err)
	}
	cases := map[string]func(map[string]any){
		"action_missing": func(doc map[string]any) {
			a := doc["WFWorkflowActions"].([]any)
			doc["WFWorkflowActions"] = a[:len(a)-1]
		},
		"action_extra": func(doc map[string]any) {
			a := doc["WFWorkflowActions"].([]any)
			doc["WFWorkflowActions"] = append(a, a[len(a)-1])
		},
		"source_literal_changed": func(doc map[string]any) {
			for _, a := range doc["WFWorkflowActions"].([]any) {
				m := a.(map[string]any)
				if m["WFWorkflowActionIdentifier"] == "is.workflow.actions.gettext" {
					m["WFWorkflowActionParameters"].(map[string]any)["WFTextActionText"] = "LOST"
					return
				}
			}
			t.Fatal("no literal target")
		},
		"self_call_changed": func(doc map[string]any) {
			for _, a := range doc["WFWorkflowActions"].([]any) {
				m := a.(map[string]any)
				if m["WFWorkflowActionIdentifier"] == "is.workflow.actions.runworkflow" {
					m["WFWorkflowActionParameters"].(map[string]any)["WFWorkflowName"] = newName + "_other"
					return
				}
			}
			t.Fatal("no self call target")
		},
		"unknown_root_value": func(doc map[string]any) { doc["UnexpectedNativeField"] = true },
		"parameter_presence": func(doc map[string]any) {
			a := doc["WFWorkflowActions"].([]any)
			a[len(a)-1].(map[string]any)["WFWorkflowActionParameters"] = nil
		},
		"duplicate_uuid": func(doc map[string]any) {
			var first any
			for _, a := range doc["WFWorkflowActions"].([]any) {
				p, _ := a.(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
				if id, ok := p["UUID"]; ok {
					if first == nil {
						first = id
					} else {
						p["UUID"] = first
						return
					}
				}
			}
			t.Fatal("two UUID targets absent")
		},
	}
	names := []string{}
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			bad := p15CompleteCloneDocument(t, newRaw, cases[name])
			if bytes.Equal(bad, newRaw) {
				t.Fatal("corruption did not change packet")
			}
			if _, err := p15CompleteGraph(oldRaw, bad, source, oldName, newName); err == nil {
				t.Fatal("corrupted complete native graph accepted")
			}
		})
	}
	if _, err := p15CompleteGraph(oldRaw, newRaw, source, oldName, newName); err != nil {
		t.Fatal("controls altered original graph", err)
	}
}

func TestP15NativeCompletePacketInputGuards(t *testing.T) {
	for _, token := range []string{"", strings.Repeat("0", 32), strings.Repeat("1", 31), "1111111111111111111111111111111G"} {
		if _, err := p15CompleteName("RP14/full-original-scenario/original", token); err == nil {
			t.Fatal("invalid unique token accepted")
		}
	}
	a, err := p15CompleteName("RP14/full-original-scenario/original", strings.Repeat("1", 32))
	if err != nil {
		t.Fatal(err)
	}
	b, err := p15CompleteName("BRG14/joined_values/menu.A", strings.Repeat("1", 32))
	if err != nil || a == b {
		t.Fatal("distinct original variants share name", err)
	}
	for _, raw := range [][]byte{[]byte("{}"), []byte("{\"schema\":1,\"schema\":2}"), []byte("{}{}"), []byte("[NaN]")} {
		if _, err := p15CompleteDecodeInputs(raw); err == nil {
			t.Fatal("invalid canonical packet inputs accepted")
		}
	}
	original := map[string]any{"inputCases": []any{map[string]any{"name": "empty_dictionary", "input": map[string]any{}, "dispatch": false}}}
	if _, err := p15CompleteVariantIDs(p15CompleteInputCase{Requirement: "RP26"}, original); err == nil {
		t.Fatal("partial original input matrix accepted")
	}
}

func TestP15NativeCompletePacketSelfDescriptorGuards(t *testing.T) {
	source := "function child(value:Text)->Text{return value}\nreturn child(text(\"original\"))\n"
	oldName, newName := "p15-value-block-combined", "CherriNative_SelfDescriptor_Control"
	oldRaw, err := CompileSourceToPlist(oldName+".cherri", source)
	if err != nil {
		t.Fatal(err)
	}
	newRaw, err := CompileSourceToPlist(newName+".cherri", source)
	if err != nil {
		t.Fatal(err)
	}
	oldPin, newPin := p15CompleteDigest(oldRaw), p15CompleteDigest(newRaw)
	self := func(doc map[string]any) map[string]any {
		t.Helper()
		for _, value := range doc["WFWorkflowActions"].([]any) {
			action := value.(map[string]any)
			if action["WFWorkflowActionIdentifier"] == "is.workflow.actions.runworkflow" {
				return action["WFWorkflowActionParameters"].(map[string]any)
			}
		}
		t.Fatal("original native self call absent")
		return nil
	}
	// Preserve an identically shaped authored dictionary through whole equality.
	opaque := func(doc map[string]any) {
		doc["OpaqueAuthoredDictionary"] = map[string]any{"isSelf": true, "workflowName": oldName}
	}
	before := p15CompleteCloneDocument(t, oldRaw, opaque)
	candidate := p15CompleteCloneDocument(t, newRaw, opaque)
	binding, err := p15CompleteGraph(before, candidate, source, oldName, newName)
	if err != nil || binding.SelfCalls == 0 {
		t.Fatal("actual original nested self descriptors", err)
	}
	cases := map[string]func(map[string]any){
		"wrong_nested_name":             func(doc map[string]any) { self(doc)["WFWorkflow"].(map[string]any)["workflowName"] = oldName },
		"wrong_self_flag":               func(doc map[string]any) { self(doc)["WFWorkflow"].(map[string]any)["isSelf"] = false },
		"wrong_self_kind":               func(doc map[string]any) { self(doc)["WFWorkflow"].(map[string]any)["isSelf"] = 1 },
		"extra_descriptor_field":        func(doc map[string]any) { self(doc)["WFWorkflow"].(map[string]any)["extra"] = "not compiler-owned" },
		"missing_self_field":            func(doc map[string]any) { delete(self(doc)["WFWorkflow"].(map[string]any), "isSelf") },
		"missing_descriptor":            func(doc map[string]any) { delete(self(doc), "WFWorkflow") },
		"authored_dictionary_rewritten": func(doc map[string]any) { doc["OpaqueAuthoredDictionary"].(map[string]any)["workflowName"] = newName },
	}
	names := []string{}
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			wrong := p15CompleteCloneDocument(t, candidate, cases[name])
			if bytes.Equal(wrong, candidate) {
				t.Fatal("self descriptor corruption did not alter bytes")
			}
			if _, err := p15CompleteGraph(before, wrong, source, oldName, newName); err == nil {
				t.Fatal("corrupted native self descriptor or authored dictionary accepted")
			}
		})
	}
	if p15CompleteDigest(oldRaw) != oldPin || p15CompleteDigest(newRaw) != newPin {
		t.Fatal("original compile bytes changed")
	}
	if _, err := p15CompleteGraph(before, candidate, source, oldName, newName); err != nil {
		t.Fatal("controls changed positive originals", err)
	}
}
