package main

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"reflect"
	"strings"
)

// These inputs are derived by the original Go-producer intake and its immutable
// source parsers. They are not fields accepted from a native case's own export.
// This intermediate layer alone never grants a requirement.
type completeNativeWorkflowInput struct {
	Name           string
	Unsigned       completeNativeOriginal
	OriginalSigned *completeNativeOriginal
	ActionCount    int64
}
type completeNativeCaseInputs struct {
	Source            map[string]any
	SourceReceipt     completeNativeOriginal
	Case              map[string]any
	PacketToken       string
	Packet            completeNativeOriginal
	CanonicalExport   *completeNativeOriginal
	CanonicalUnsigned *completeNativeOriginal
	CanonicalSource   *completeNativeOriginal
	Workflows         map[string]completeNativeWorkflowInput
	RootRole          string
	LiveSigning       bool
	InputMode         string
	Input             *completeNativeOriginal
	ExpectedDisplays  []string
	MenuChoices       []string
	RequiredRawKeys   []string
}
type completeNativeSignedWorkflow struct {
	Role        string
	Name        string
	Unsigned    completeNativeOriginal
	Signed      completeNativeOriginal
	Receipt     completeNativeOriginal
	ActionCount int64
	Process     *completeNativeCaseCaptured
}
type completeNativeSigningObservation struct {
	Inputs    *completeNativeCaseInputs
	Workflows map[string]*completeNativeSignedWorkflow
}

// A pin inside the Mac original uses its real path relative to runtime. The
// acquired ZIP has a separate path. Preserve both identities and compare bytes.
func completeNativeCaseLocalOriginal(r *completeNativeCaseRetained, name string, value any,
	expected completeNativeOriginal) error {
	local, err := completeNativeOriginalObject(value)
	if err != nil || !completeNativePath(name) || local.Path != name ||
		local.Bytes != expected.Bytes || local.SHA256 != expected.SHA256 {
		return fmt.Errorf("COMPLETE_NATIVE_CASE_LOCAL_ORIGINAL")
	}
	actual, err := r.bound("runtime/"+name, expected)
	if err != nil {
		return err
	}
	return completeNativeSameOriginal(r.Archive, actual, expected)
}

func completeNativeCaseInputSet(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	inputs *completeNativeCaseInputs) ([]string, error) {
	if observed == nil || inputs == nil || !reflect.DeepEqual(inputs.Case, observed.Case) ||
		!completeNativeKeys(inputs.Source, "commitSha", "treeSha", "sourceReceiptSHA256") ||
		!reflect.DeepEqual(inputs.Source, observed.Plan["compilerSource"]) ||
		finalProvenanceString(inputs.Source, "sourceReceiptSHA256") != inputs.SourceReceipt.SHA256 ||
		!finalProvenanceHex(inputs.PacketToken, 32) || inputs.PacketToken == strings.Repeat("0", 32) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_PRODUCER_SOURCE_AND_CASE")
	}
	if _, err := archive.original(inputs.SourceReceipt); err != nil {
		return nil, err
	}
	roles := []string{""}
	if observed.Kind == "dedicated53" {
		roles = []string{"target"}
		if finalProvenanceString(observed.Case, "requirement") == "M02" {
			roles = append(roles, "caller")
		}
		root := "target"
		if len(roles) == 2 {
			root = "caller"
		}
		if inputs.RootRole != root || inputs.LiveSigning || inputs.CanonicalExport != nil ||
			inputs.CanonicalUnsigned == nil || inputs.CanonicalSource == nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_D53_PRODUCER_ROLES")
		}
	} else if observed.Kind != "case" || inputs.RootRole != "" || inputs.CanonicalExport == nil ||
		inputs.CanonicalUnsigned != nil || inputs.CanonicalSource != nil ||
		inputs.LiveSigning != (finalProvenanceString(observed.Case, "requirement") == "BRG26") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_PRODUCER_ROLES")
	}
	if len(inputs.Workflows) != len(roles) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_PRODUCER_WORKFLOW_SET")
	}
	for _, role := range roles {
		workflow, okay := inputs.Workflows[role]
		if !okay || workflow.Name == "" || len(workflow.Name) > 4096 || strings.ContainsRune(workflow.Name, 0) ||
			workflow.Unsigned.Bytes <= 0 || workflow.Unsigned.Bytes > 8*1024*1024 ||
			workflow.ActionCount < 0 || workflow.ActionCount > 2048 ||
			(workflow.OriginalSigned != nil) != inputs.LiveSigning {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_PRODUCER_WORKFLOW")
		}
		if _, err := archive.original(workflow.Unsigned); err != nil {
			return nil, err
		}
	}
	if inputs.Packet.Bytes <= 0 || inputs.Packet.Bytes > 4*1024*1024 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_PRODUCER_PACKET_BOUND")
	}
	if _, err := archive.original(inputs.Packet); err != nil {
		return nil, err
	}
	for _, p := range []*completeNativeOriginal{inputs.CanonicalExport, inputs.CanonicalUnsigned, inputs.CanonicalSource, inputs.Input} {
		if p != nil {
			if _, err := archive.original(*p); err != nil {
				return nil, err
			}
		}
	}
	if inputs.InputMode == "none" {
		if inputs.Input != nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_NO_INPUT")
		}
	} else if inputs.Input == nil || (inputs.InputMode != "dictionary-json" && inputs.InputMode != "png-image" && inputs.InputMode != "utf8-text") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_ORIGINAL_INPUT_MODE")
	}

	if observed.Kind == "dedicated53" {
		if finalProvenanceString(observed.Case, "requirement") == "FN04" {
			if inputs.InputMode != "utf8-text" || inputs.Input == nil {
				return nil, fmt.Errorf("COMPLETE_NATIVE_D53_EXACT_FN04_INPUT")
			}
			body, err := archive.original(*inputs.Input)
			if err != nil {
				return nil, err
			}
			if !bytes.Equal(body, []byte("CHERRI-CALLER-"+finalProvenanceString(observed.Plan, "runNonce"))) {
				return nil, fmt.Errorf("COMPLETE_NATIVE_D53_FN04_INPUT_BYTES")
			}
		} else if inputs.InputMode != "none" || inputs.Input != nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_D53_NO_UNDECLARED_INPUT")
		}
	}
	return roles, nil
}

func completeNativeCaseSigning(ctx context.Context, archive *completeNativeArchive,
	observed *completeNativeCaseObservation, processes map[string]*completeNativeCaseCaptured,
	inputs *completeNativeCaseInputs, signer completeNativeOriginal) (*completeNativeSigningObservation, error) {
	roles, err := completeNativeCaseInputSet(archive, observed, inputs)
	if err != nil {
		return nil, err
	}
	if signer.Path != "/usr/bin/shortcuts" || signer.Bytes <= 0 || signer.Bytes > 64*1024*1024 ||
		!finalProvenanceHex(signer.SHA256, 64) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_DECLARED_SIGNER")
	}
	nonce := finalProvenanceString(observed.Plan, "runNonce")
	base := "case-" + nonce + "-inputs"
	r := observed.Retained
	raw := finalProvenanceObject(observed.Export, "raw")
	canonical := map[string]*completeNativeOriginal{"packetExport": &inputs.Packet}
	if observed.Kind == "case" {
		canonical["canonicalExport"] = inputs.CanonicalExport
	} else {
		canonical["canonicalUnsignedArtifact"] = inputs.CanonicalUnsigned
		canonical["canonicalSource"] = inputs.CanonicalSource
	}
	for key, p := range canonical {
		actual, err := r.exported(raw[key])
		if err != nil {
			return nil, err
		}
		if p == nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_MISSING_CANONICAL_INPUT")
		}
		if err := completeNativeSameOriginal(archive, actual, *p); err != nil {
			return nil, err
		}
	}
	out := &completeNativeSigningObservation{inputs, map[string]*completeNativeSignedWorkflow{}}
	for _, role := range roles {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		workflow := inputs.Workflows[role]
		folder := base
		label := "sign-original-packet"
		originals := raw
		ownerValue := finalProvenanceObject(observed.Export, "ownerOriginals")["signingReceipt"]
		if role != "" {
			folder = path.Join(base, role)
			label = "sign-original-" + role
			originals = finalProvenanceObject(finalProvenanceObject(observed.Export, "workflowOriginals"), role)
			ownerValue = finalProvenanceObject(finalProvenanceObject(observed.Export, "ownerOriginals"), "signingReceipt")[role]
		}
		unsigned, err := r.bindExported("runtime/"+folder+"/unsigned.original.shortcut", originals["unsignedArtifact"])
		if err != nil {
			return nil, err
		}
		signed, err := r.bindExported("runtime/"+folder+"/signed.original.shortcut", originals["signedArtifact"])
		if err != nil {
			return nil, err
		}
		if err := completeNativeSameOriginal(archive, unsigned, workflow.Unsigned); err != nil {
			return nil, err
		}
		bytesSigned, err := archive.original(signed)
		if err != nil {
			return nil, err
		}
		if len(bytesSigned) < 16 || len(bytesSigned) > 16*1024*1024 || !bytes.HasPrefix(bytesSigned, []byte("AEA1")) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_SIGNED_CONTAINER")
		}
		nonzero := false
		for _, v := range bytesSigned[4:] {
			if v != 0 {
				nonzero = true
				break
			}
		}
		if !nonzero {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_EMPTY_SIGNED_CONTAINER")
		}
		if inputs.LiveSigning {
			if processes[label] != nil || workflow.OriginalSigned == nil ||
				finalProvenanceString(finalProvenanceObject(observed.Plan, "devicePolicy"), "mode") != "create-only-case-owned" {
				return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_GENUINE_LIVE_SIGNING")
			}
			if err := completeNativeSameOriginal(archive, signed, *workflow.OriginalSigned); err != nil {
				return nil, err
			}
			receipt, err := r.bindExported("runtime/"+folder+"/packet-export.original.json", ownerValue)
			if err != nil {
				return nil, err
			}
			if err := completeNativeSameOriginal(archive, receipt, inputs.Packet); err != nil {
				return nil, err
			}
			out.Workflows[role] = &completeNativeSignedWorkflow{Role: role, Name: workflow.Name, Unsigned: unsigned, Signed: signed, Receipt: receipt, ActionCount: workflow.ActionCount}
			continue
		}
		captured := processes[label]
		if captured == nil || captured.Process == nil || captured.Cleanup != nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_ACTUAL_SIGNING_PROCESS")
		}
		receiptPin, err := r.bindExported("runtime/"+folder+"/signing-receipt.original.json", ownerValue)
		if err != nil {
			return nil, err
		}
		receipt, err := archive.object(receiptPin)
		if err != nil {
			return nil, err
		}
		fields := []string{"schema", "status", "compilerSource", "controllerCommitSha", "runId", "runNonce", "caseKey", "packetToken",
			"workflowName", "method", "argv", "signer", "declaredChildSeconds", "unsigned", "signed", "process", "signerBefore", "signerAfter",
			"compilePerformed", "formalAcceptanceGranted"}
		schema := "cherri-native-complete-case-signing/1"
		if role != "" {
			fields = append(fields, "role", "packetSHA256")
			schema = "cherri-dedicated53-role-signing/1"
		}
		argv := []string{"/usr/bin/shortcuts", "sign", "--mode", "anyone", "--input",
			path.Join(observed.Runtime, folder, "unsigned.original.shortcut"), "--output",
			path.Join(observed.Runtime, folder, "signed.original.shortcut")}
		actualArgv, argvOkay := completeNativeStringArray(receipt["argv"])
		seconds, secondsOkay := finalProvenanceNumber(receipt, "declaredChildSeconds")
		signerPin, signerErr := completeNativeOriginalObject(receipt["signer"])
		if !completeNativeKeys(receipt, fields...) || finalProvenanceString(receipt, "schema") != schema ||
			finalProvenanceString(receipt, "status") != "SIGNED_ORIGINAL" ||
			!reflect.DeepEqual(receipt["compilerSource"], inputs.Source) ||
			finalProvenanceString(receipt, "controllerCommitSha") != finalProvenanceString(observed.Plan, "controllerCommitSha") ||
			finalProvenanceString(receipt, "runId") != finalProvenanceString(observed.Plan, "runId") ||
			finalProvenanceString(receipt, "runNonce") != nonce ||
			finalProvenanceString(receipt, "caseKey") != finalProvenanceString(observed.Plan, "caseKey") ||
			finalProvenanceString(receipt, "packetToken") != inputs.PacketToken ||
			finalProvenanceString(receipt, "workflowName") != workflow.Name ||
			finalProvenanceString(receipt, "method") != "owned-case-shortcuts-sign/1" ||
			!secondsOkay || seconds != 120 || !argvOkay || !reflect.DeepEqual(argv, actualArgv) ||
			!reflect.DeepEqual(receipt["argv"], captured.Record["argv"]) ||
			signerErr != nil || signerPin != signer || !finalProvenanceBool(receipt, "compilePerformed", false) ||
			!finalProvenanceBool(receipt, "formalAcceptanceGranted", false) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_SIGNING_RECEIPT")
		}
		if role != "" && (finalProvenanceString(receipt, "role") != role || finalProvenanceString(receipt, "packetSHA256") != inputs.Packet.SHA256) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_D53_SIGNING_PACKET_ROLE")
		}
		for _, side := range []string{"signerBefore", "signerAfter"} {
			pin := finalProvenanceObject(receipt, side)
			n, okay := finalProvenanceNumber(pin, "bytes")
			if !completeNativeKeys(pin, "bytes", "sha256") || !okay || n != signer.Bytes || finalProvenanceString(pin, "sha256") != signer.SHA256 {
				return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_SIGNER_BYTE_CLOSURE")
			}
		}
		for _, item := range []struct {
			name, key string
			pin       completeNativeOriginal
		}{
			{folder + "/unsigned.original.shortcut", "unsigned", unsigned}, {folder + "/signed.original.shortcut", "signed", signed},
			{"processes/" + label + "/process.original.json", "process", captured.RecordOriginal},
		} {
			if err := completeNativeCaseLocalOriginal(r, item.name, receipt[item.key], item.pin); err != nil {
				return nil, err
			}
		}
		out.Workflows[role] = &completeNativeSignedWorkflow{Role: role, Name: workflow.Name, Unsigned: unsigned, Signed: signed, Receipt: receiptPin, ActionCount: workflow.ActionCount, Process: captured}
	}
	return out, ctx.Err()
}
