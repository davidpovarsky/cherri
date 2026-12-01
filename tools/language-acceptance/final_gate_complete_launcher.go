package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"unicode/utf16"
)

const completeNativeLauncherTemplateSHA256 = "27106d30e8c2227ce259396fd8545d7c64c7e3f6a97aabad467114d828d49841"

// These additional selections are external authority. The template is the
// reviewed, unbound source file; InvocationPlanPath is the actual Mac input
// path, not an archive member name derived from a case's own report.
type completeNativeBoundSelection struct {
	Custody            completeNativeCustodySelection `json:"custody"`
	LauncherTemplate   completeNativeOriginal         `json:"launcherTemplate"`
	InvocationPlanPath string                         `json:"invocationPlanPath"`
}

// The launcher uses Python's compact sorted ensure_ascii JSON twice: first for
// the selection object, then for the Python string literal containing it.
// Go's default HTML escapes and UTF-8 strings are not that byte representation.
func completeNativeCanonicalASCIIJSON(value any) ([]byte, error) {
	var encoded bytes.Buffer
	writer := json.NewEncoder(&encoded)
	writer.SetEscapeHTML(false)
	if err := writer.Encode(value); err != nil {
		return nil, err
	}
	raw := bytes.TrimSuffix(encoded.Bytes(), []byte{'\n'})
	var ascii bytes.Buffer
	for _, r := range string(raw) {
		if r < 0x7f {
			ascii.WriteRune(r)
		} else if r <= 0xffff {
			fmt.Fprintf(&ascii, "\\u%04x", r)
		} else {
			hi, lo := utf16.EncodeRune(r)
			fmt.Fprintf(&ascii, "\\u%04x\\u%04x", hi, lo)
		}
	}
	return ascii.Bytes(), nil
}

func completeNativeSourceFile(archive *completeNativeArchive, authority *completeNativeSourceAuthority,
	name string, original completeNativeOriginal) ([]byte, error) {
	if authority == nil || !completeNativePath(name) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_EXECUTING_SOURCE_AUTHORITY")
	}
	row, present := authority.Files[name].(map[string]any)
	size, numeric := finalProvenanceNumber(row, "bytes")
	mode := finalProvenanceString(row, "mode")
	if !present || !numeric || size <= 0 || size > 2*1024*1024 ||
		(mode != "100644" && mode != "100755") || size != original.Bytes ||
		finalProvenanceString(row, "sha256") != original.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_EXECUTING_SOURCE_PIN")
	}
	body, err := archive.original(original)
	if err != nil {
		return nil, err
	}
	if githubObjectSHA("blob", body) != finalProvenanceString(row, "gitBlob") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_EXECUTING_SOURCE_BLOB")
	}
	return body, nil
}

// A successful provider job must have executed this exact reviewed launcher
// with the externally selected inputs. A copied successful outer receipt or
// an arbitrary launcher that prints its hash is insufficient.
func completeNativeBoundInvocation(ctx context.Context, archive *completeNativeArchive,
	authority *completeNativeSourceAuthority, selected completeNativeBoundSelection) (*completeNativeOuterObservation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	selection := selected.Custody
	if authority == nil || authority.Source.SHA != selection.SourceCommitSHA ||
		!completeNativeAbsolute(selected.InvocationPlanPath) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LAUNCH_EXTERNAL_SOURCE")
	}
	whole := int64(1240)
	if selection.Kind == "build" {
		whole = 820
	} else if selection.Kind != "case" && selection.Kind != "dedicated53" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LAUNCH_KIND")
	}
	if selection.ToolTimeoutSeconds != whole {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LAUNCH_EXACT_TIMEOUT")
	}
	outer, err := completeNativeOuterInvocation(archive, selection)
	if err != nil {
		return nil, err
	}
	const qa = "tools/shortcuts-simulator-qa/"
	template, err := completeNativeSourceFile(archive, authority, qa+"native_complete_sentinel_launcher.py", selected.LauncherTemplate)
	if err != nil {
		return nil, err
	}
	if selected.LauncherTemplate.SHA256 != completeNativeLauncherTemplateSHA256 ||
		bytes.Count(template, []byte("\nSELECTION_JSON = None\n")) != 1 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_REVIEWED_LAUNCH_TEMPLATE")
	}
	ownerName := "native_complete_cohort_owner.py"
	if selection.Kind == "build" {
		ownerName = "native_complete_harness_build.py"
	} else if selection.Kind == "dedicated53" {
		ownerName = "native_dedicated53_case_owner.py"
	}
	for _, item := range []struct {
		name string
		pin  completeNativeOriginal
	}{
		{qa + "native_complete_case_job.py", selection.OuterSource},
		{qa + ownerName, selection.Inputs["ownerSource"]},
		{qa + "project_prerequisite_observation.py", selection.Inputs["helperSource"]},
	} {
		if _, err := completeNativeSourceFile(archive, authority, item.name, item.pin); err != nil {
			return nil, err
		}
	}
	plan := outer.Provider.Plan
	repo := finalProvenanceString(plan, "repo")
	python, err := completeNativeOriginalObject(plan["pythonExecutable"])
	if err != nil {
		return nil, err
	}
	descriptor := func(pin completeNativeOriginal, local string) map[string]any {
		return map[string]any{"path": local, "bytes": pin.Bytes, "sha256": pin.SHA256}
	}
	binding := map[string]any{
		"schema": "cherri-native-complete-sentinel-launch-selection/1",
		"kind":   selection.Kind, "hostId": selection.HostID, "linkId": selection.LinkID,
		"providerTimeoutSeconds": whole, "sourceCommitSha": selection.SourceCommitSHA,
		"runId": selection.RunID, "runNonce": selection.RunNonce,
		"invocationPlanFile": descriptor(selection.InvocationPlan, selected.InvocationPlanPath),
		"outerSource":        descriptor(selection.OuterSource, path.Join(repo, qa, "native_complete_case_job.py")),
		"pythonExecutable":   descriptor(selection.Inputs["pythonExecutable"], python.Path),
	}
	canonical, err := completeNativeCanonicalASCIIJSON(binding)
	if err != nil || len(canonical) > 16384 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_LAUNCH_SELECTION_ENCODING")
	}
	literal, err := completeNativeCanonicalASCIIJSON(string(canonical))
	if err != nil {
		return nil, err
	}
	bound := bytes.Replace(template, []byte("\nSELECTION_JSON = None\n"),
		[]byte("\nSELECTION_JSON = "+string(literal)+"\n"), 1)
	actual, err := archive.original(selection.LauncherSource)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(actual, bound) || strings.Contains(string(actual), "\nSELECTION_JSON = None\n") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_ACTUAL_LAUNCHER_BINDING")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return outer, nil
}
