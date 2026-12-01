package main

import (
	"context"
	"strings"
	"testing"
)

// Small independent wire fixtures exercise alias deduplication, exact basename
// and digest joins, and non-aliasable engine/UI paths. No owner is executed.
func completeNativeCaseRetainedTestFixture(t *testing.T, fault string) (*completeNativeArchive,
	map[string]any, map[string]completeNativeOriginal, string) {
	t.Helper()
	nonce := strings.Repeat("1", 32)
	payload := []byte("{\"syntheticSource\":true}\n")
	empty := []byte{}
	body := map[string][]byte{
		"retained/snapshot.original.json": payload,
		"retained/stderr.original":        empty,
		"retained/other.original":         payload,
		"retained/engine.json":            []byte("{\"engineWire\":\"synthetic\"}\n"),
		"retained/ui.json":                []byte("{\"uiWire\":\"synthetic\"}\n"),
	}
	pin := func(name string) completeNativeOriginal {
		return completeNativeOriginal{name, int64(len(body[name])), finalProvenanceDigest(body[name])}
	}
	snapshot, stderr, other, engine, ui := pin("retained/snapshot.original.json"), pin("retained/stderr.original"),
		pin("retained/other.original"), pin("retained/engine.json"), pin("retained/ui.json")
	snapshotOut := "shared/" + snapshot.SHA256 + "/snapshot.original.json"
	stderrOut := "shared/" + stderr.SHA256 + "/stderr.original"
	otherOut := "shared/" + other.SHA256 + "/other.original"
	engineOut := "native-engine-" + nonce + "/engine.json"
	uiOut := "runtime-original-" + nonce + "-original-runtime-ui/ui.json"
	members := map[string]completeNativeOriginal{snapshotOut: snapshot, stderrOut: stderr, otherOut: other, engineOut: engine, uiOut: ui}
	row := func(input, output string, p completeNativeOriginal) map[string]any {
		return map[string]any{"input": map[string]any{"path": input, "bytes": p.Bytes, "sha256": p.SHA256}, "output": output}
	}
	rows := map[string]any{
		snapshotOut: row("runtime/source-before/snapshot.original.json", snapshotOut, snapshot),
		stderrOut:   row("runtime/source-before/identity/stderr.original", stderrOut, stderr),
		otherOut:    row("runtime/other.original", otherOut, other),
		engineOut:   row("runtime/"+engineOut, engineOut, engine),
		uiOut:       row("runtime/"+uiOut, uiOut, ui),
	}
	switch fault {
	case "zero_nonce":
		nonce = strings.Repeat("0", 32)
	case "bad_nonce":
		nonce = "not-a-nonce"
	case "empty_set":
		rows = map[string]any{}
		members = map[string]completeNativeOriginal{}
	case "missing_selection":
		delete(members, snapshotOut)
	case "missing_row":
		delete(rows, snapshotOut)
	case "too_many":
		rows = map[string]any{}
		members = map[string]completeNativeOriginal{}
		for i := 0; i < 20001; i++ {
			name := strings.Repeat("x", i/1000+1) + string(rune(0x1000+i))
			rows[name] = nil
			members[name] = snapshot
		}
	case "row_extra":
		rows[snapshotOut].(map[string]any)["unselected"] = true
	case "row_non_object":
		rows[snapshotOut] = "unselected"
	case "row_output_mismatch":
		rows[snapshotOut].(map[string]any)["output"] = "shared/other"
	case "row_unsafe_output":
		rows["../unsafe"] = rows[snapshotOut]
		delete(rows, snapshotOut)
		members["../unsafe"] = members[snapshotOut]
		delete(members, snapshotOut)
	case "input_unsafe":
		rows[snapshotOut].(map[string]any)["input"].(map[string]any)["path"] = "../snapshot.original.json"
	case "input_export_self":
		rows[snapshotOut].(map[string]any)["input"].(map[string]any)["path"] = "case-export.original.json"
	case "input_extra":
		rows[snapshotOut].(map[string]any)["input"].(map[string]any)["unselected"] = true
	case "input_wrong_basename":
		rows[snapshotOut].(map[string]any)["input"].(map[string]any)["path"] = "runtime/source-before/different.original.json"
	case "input_wrong_hash":
		rows[snapshotOut].(map[string]any)["input"].(map[string]any)["sha256"] = strings.Repeat("d", 64)
	case "input_wrong_bytes":
		rows[snapshotOut].(map[string]any)["input"].(map[string]any)["bytes"] = snapshot.Bytes + 1
	case "selection_wrong_hash":
		p := snapshot
		p.SHA256 = strings.Repeat("d", 64)
		members[snapshotOut] = p
	case "selection_wrong_bytes":
		p := snapshot
		p.Bytes++
		members[snapshotOut] = p
	case "selection_absent_archive":
		p := snapshot
		p.Path = "missing-original"
		members[snapshotOut] = p
	case "selection_reused_archive":
		members[otherOut] = snapshot
	case "engine_shared_remap":
		wrong := "shared/" + engine.SHA256 + "/engine.json"
		rows[wrong] = row("runtime/"+engineOut, wrong, engine)
		members[wrong] = engine
		delete(rows, engineOut)
		delete(members, engineOut)
	case "ui_shared_remap":
		wrong := "shared/" + ui.SHA256 + "/ui.json"
		rows[wrong] = row("runtime/"+uiOut, wrong, ui)
		members[wrong] = ui
		delete(rows, uiOut)
		delete(members, uiOut)
	}
	// Exercise the actual JSON wire boundary: descriptors are decoded numbers,
	// not Go int64 values passed directly to a JSON-object validator.
	exported, err := decodeNativeEncodingObject(completeNativeTestJSON(t, map[string]any{"retainedFiles": rows}))
	if err != nil {
		t.Fatal("synthetic retained wire JSON", err)
	}
	return completeNativeCaseTestArchive(t, body), exported, members, nonce
}

func TestCompleteNativeCaseRetainedOriginalSelection(t *testing.T) {
	controls := []struct{ name, code string }{
		{"positive", ""}, {"zero_nonce", "RETAINED_SET"}, {"bad_nonce", "RETAINED_SET"},
		{"empty_set", "RETAINED_SET"}, {"missing_selection", "RETAINED_SET"}, {"missing_row", "RETAINED_SET"}, {"too_many", "RETAINED_SET"},
		{"row_extra", "RETAINED_DESCRIPTOR"}, {"row_non_object", "RETAINED_DESCRIPTOR"},
		{"row_output_mismatch", "RETAINED_DESCRIPTOR"}, {"row_unsafe_output", "RETAINED_DESCRIPTOR"},
		{"input_unsafe", "RETAINED_INPUT"}, {"input_export_self", "RETAINED_INPUT"}, {"input_extra", "RETAINED_INPUT"},
		{"input_wrong_basename", "RETAINED_WIRE_PATH"}, {"input_wrong_hash", "RETAINED_WIRE_PATH"},
		{"input_wrong_bytes", "RETAINED_MEMBER"}, {"selection_wrong_hash", "RETAINED_MEMBER"}, {"selection_wrong_bytes", "RETAINED_MEMBER"},
		{"selection_absent_archive", "ORIGINAL"}, {"selection_reused_archive", "RETAINED_MEMBER"},
		{"engine_shared_remap", "RETAINED_WIRE_PATH"}, {"ui_shared_remap", "RETAINED_WIRE_PATH"},
		{"cancelled", "context canceled"},
	}
	for _, c := range controls {
		t.Run(c.name, func(t *testing.T) {
			archive, exported, members, nonce := completeNativeCaseRetainedTestFixture(t, c.name)
			ctx := context.Background()
			if c.name == "cancelled" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			got, err := completeNativeCaseRetain(ctx, archive, exported, members, nonce)
			if c.code == "" {
				if err != nil || got == nil || len(got.ByInput) != 5 || len(got.ByOutput) != 5 {
					t.Fatal("exact original set rejected", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), c.code) {
				t.Fatalf("%s: wanted %s; got %v", c.name, c.code, err)
			}
		})
	}
}

func TestCompleteNativeCaseRetainedExactAliases(t *testing.T) {
	for _, name := range []string{"before_after_snapshot", "zero_byte_stderr", "wrong_basename", "wrong_digest", "wrong_size",
		"unrecorded_engine", "unrecorded_ui", "unsafe_physical", "nil_retained", "malformed_alias_pin", "wrong_export_descriptor", "exported_absent"} {
		t.Run(name, func(t *testing.T) {
			archive, exported, members, nonce := completeNativeCaseRetainedTestFixture(t, "positive")
			r, err := completeNativeCaseRetain(context.Background(), archive, exported, members, nonce)
			if err != nil {
				t.Fatal(err)
			}
			before, err := r.physical("runtime/source-before/snapshot.original.json")
			if err != nil {
				t.Fatal(err)
			}
			expected := before
			physical := "runtime/source-after/snapshot.original.json"
			want := true
			switch name {
			case "zero_byte_stderr":
				expected, err = r.physical("runtime/source-before/identity/stderr.original")
				if err != nil {
					t.Fatal(err)
				}
				physical = "runtime/source-after/tree/stderr.original"
				if expected.Bytes != 0 || expected.SHA256 != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
					t.Fatal("zero stream not preserved")
				}
			case "wrong_basename":
				physical = "runtime/source-after/other-name.json"
				want = false
			case "wrong_digest":
				expected.SHA256 = strings.Repeat("d", 64)
				want = false
			case "wrong_size":
				expected.Bytes++
				want = false
			case "unrecorded_engine":
				physical = "runtime/native-engine-" + nonce + "/snapshot.original.json"
				want = false
			case "unrecorded_ui":
				physical = "runtime/runtime-original-" + nonce + "-original-runtime-ui/snapshot.original.json"
				want = false
			case "unsafe_physical":
				physical = "../snapshot.original.json"
				want = false
			case "nil_retained":
				r = nil
				want = false
			case "malformed_alias_pin":
				expected.SHA256 = "invalid"
				want = false
			case "wrong_export_descriptor", "exported_absent":
				value := map[string]any{"path": "shared/" + before.SHA256 + "/snapshot.original.json", "bytes": before.Bytes, "sha256": before.SHA256}
				if name == "wrong_export_descriptor" {
					value["sha256"] = strings.Repeat("d", 64)
				} else {
					value["path"] = "shared/missing"
				}
				if _, err := r.exported(value); err == nil {
					t.Fatal("altered exported original accepted")
				}
				return
			}
			got, err := r.bound(physical, expected)
			if want {
				if err != nil || got != expected {
					t.Fatal("exact immutable alias was not resolved", got, err)
				}
				// Alias resolution must not manufacture a new physical input.
				if _, present := r.ByInput[physical]; present {
					t.Fatal("removed alias reintroduced as observed physical input")
				}
			} else if err == nil {
				t.Fatal("unqualified alias accepted", physical, got)
			}
		})
	}
}

func TestCompleteNativeCaseRetainedExportAndSourceMapping(t *testing.T) {
	f := completeNativeCaseTestFixtureNew(t, "case", "positive", 0)
	observed, err := f.observe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"runtime/source-before", "runtime/source-after"} {
		proof := f.selection.SourceBefore
		if phase == "runtime/source-after" {
			proof = f.selection.SourceAfter
		}
		if err := completeNativeCaseSourceRetained(observed.Retained, phase, proof); err != nil {
			t.Fatal("complete nine-group original mapping", err)
		}
		for _, label := range []string{"identity", "tree", "index-flags-after"} {
			t.Run(phase+"/"+label, func(t *testing.T) {
				changed := proof
				changed.Commands = map[string]completeNativeSourceCommandOriginals{}
				for k, v := range proof.Commands {
					changed.Commands[k] = v
				}
				row := changed.Commands[label]
				row.Stdout.SHA256 = strings.Repeat("d", 64)
				changed.Commands[label] = row
				if err := completeNativeCaseSourceRetained(observed.Retained, phase, changed); err == nil {
					t.Fatal("altered raw source stream accepted")
				}
			})
		}
	}
	if err := completeNativeCaseSourceRetained(observed.Retained, "runtime/unselected-source", f.selection.SourceBefore); err == nil {
		t.Fatal("unselected source phase accepted")
	}
	originals := finalProvenanceObject(observed.Export, "ownerOriginals")
	p, err := observed.Retained.bindExported("runtime/source-after/snapshot.original.json", originals["sourceAfter"])
	if err != nil || p.SHA256 != f.selection.SourceBefore.Snapshot.SHA256 {
		t.Fatal("before/after snapshot byte identity lost", err)
	}
}
