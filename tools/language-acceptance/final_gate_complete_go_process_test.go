package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"strings"
	"testing"
	"time"
)

// Small independently constructed 467 journals exercise process authentication
// only. They are not hosted Go/native observations and grant no requirement.

func completeNativeGoTestAuthority(t *testing.T) *completeNativeSourceAuthority {
	t.Helper()
	files := map[string]any{}
	rows := []any{}
	var treeBody bytes.Buffer
	for _, item := range []struct{ name, mode, body string }{
		{"main.go", "100644", "package main\n"}, {"run.py", "100755", "# synthetic executable source\n"},
	} {
		raw := []byte(item.body)
		blob := githubObjectSHA("blob", raw)
		object, err := hex.DecodeString(blob)
		if err != nil {
			t.Fatal(err)
		}
		treeBody.WriteString(item.mode + " " + item.name)
		treeBody.WriteByte(0)
		treeBody.Write(object)
		files[item.name] = map[string]any{"mode": item.mode, "gitBlob": blob, "bytes": len(raw), "sha256": finalProvenanceDigest(raw)}
		rows = append(rows, map[string]any{"path": item.name, "mode": item.mode, "type": "blob", "sha": blob,
			"size": len(raw), "url": "https://api.github.com/repos/davidpovarsky/cherri/git/blobs/" + blob})
	}
	source := finalProvenanceSource{Repository: "davidpovarsky/cherri", SHA: strings.Repeat("a", 40), Tree: githubObjectSHA("tree", treeBody.Bytes())}
	inventory := map[string]any{"schema": "cherri-complete-native-source-authority/1", "repository": source.Repository,
		"commit": source.SHA, "tree": source.Tree, "files": files}
	tree := map[string]any{"sha": source.Tree, "url": "https://api.github.com/repos/" + source.Repository + "/git/trees/" + source.Tree,
		"truncated": false, "tree": rows}
	authority, err := completeNativeSourceAuthorityFromOriginals(context.Background(), source, completeNativeTestJSON(t, inventory), completeNativeTestJSON(t, tree))
	if err != nil {
		t.Fatal(err)
	}
	return authority
}

func completeNativeGoTestFixture(t *testing.T, fault string) (*completeNativeArchive,
	completeNativeGoCommandSelection, *completeNativeSourceAuthority, time.Time, time.Time) {
	t.Helper()
	authority := completeNativeGoTestAuthority(t)
	lower := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	upper := lower.Add(10 * time.Minute)
	argv := []string{"/opt/toolcache/go/1.24.13/bin/go", "test", "-json", "-count=1", "-timeout=3m",
		"-run", "^TestP15Dedicated53NativePackets$", "."}
	selected := completeNativeGoCommandSelection{Argv: argv, CommandSeconds: 180, WholeSeconds: 900,
		Name: "012-dedicated53-native-packets", SourceSnapshotSchema: "hosted-source-tree-files"}
	stamp := func(delta time.Duration) string { return lower.Add(delta).Format(time.RFC3339Nano) }
	absent := func() map[string]any {
		return map[string]any{
			"kernelGroupExists": false, "live": false, "members": []any{}, "state": "ABSENT"}
	}
	stdout := []byte("{\"Action\":\"pass\",\"Test\":\"synthetic_process_control_only\"}\n")
	stderr := []byte{}
	start := map[string]any{"argv": argv, "cancelled": false, "commandSeconds": 180,
		"effectiveCommandSeconds": 180.000002, "error": nil, "exitCode": nil, "name": selected.Name,
		"ownershipVerified": true, "pgid": 2896, "pid": 2896, "sid": 2896, "startedAt": stamp(10 * time.Second),
		"status": "FAILED", "timedOut": false, "wholeOwnerSeconds": 900}
	process := map[string]any{"argv": argv, "cancelSignal": nil, "cancelled": false,
		"cleanup": map[string]any{"after": absent(), "before": absent(), "errors": []any{},
			"groupSignalAuthorized": true, "noLiveGroupMembers": true, "parentReaped": true, "signals": []any{}},
		"commandSeconds": 180, "effectiveCommandSeconds": 180.000002, "elapsedSeconds": 1.5,
		"error": nil, "exitCode": 0, "finishedAt": stamp(11500 * time.Millisecond), "groupAtParentExit": absent(),
		"name": selected.Name, "ownerElapsedSeconds": 11.5, "pgid": 2896, "pid": 2896, "sid": 2896,
		"startedAt": stamp(10 * time.Second), "status": "PASS", "timedOut": false,
		"wholeDeadlineExceeded": false, "wholeOwnerSeconds": 900,
		"stdout": map[string]any{"bytes": len(stdout), "complete": true, "sha256": finalProvenanceDigest(stdout)},
		"stderr": map[string]any{"bytes": len(stderr), "complete": true, "sha256": finalProvenanceDigest(stderr)}}
	snapshotFiles := map[string]any{}
	for name, value := range authority.Files {
		row := value.(map[string]any)
		mode := 420
		if finalProvenanceString(row, "mode") == "100755" {
			mode = 493
		}
		snapshotFiles[name] = map[string]any{"bytes": row["bytes"], "sha256": row["sha256"], "blob": row["gitBlob"], "mode": mode}
	}
	snapshot := map[string]any{"source": authority.Source.SHA, "tree": authority.Source.Tree, "files": snapshotFiles}
	cleanup := process["cleanup"].(map[string]any)
	both := func(key string, value any) { start[key] = value; process[key] = value }
	switch fault {
	case "selected600_reported600":
		selected.CommandSeconds = 600
		both("commandSeconds", 600)
		both("effectiveCommandSeconds", 600.000002)
	case "reported600_selected180":
		both("commandSeconds", 600)
		both("effectiveCommandSeconds", 600.000002)
	case "wrong_argv":
		both("argv", []string{"/usr/bin/go", "test", "-run", "Unrelated", "."})
	case "relative_driver":
		selected.Argv[0] = "go"
	case "undeclared_snapshot_schema":
		selected.SourceSnapshotSchema = "invented-source-schema"
	case "selected_bound":
		selected.CommandSeconds = 3601
	case "selected_whole":
		selected.WholeSeconds = 179
	case "nil_authority":
		authority = nil
	case "start_schema":
		start["unrecordedSidAuthority"] = true
	case "terminal_schema":
		process["syntheticSuccess"] = true
	case "start_status":
		start["status"] = "PASS"
	case "start_exit":
		start["exitCode"] = 0
	case "start_not_owned":
		start["ownershipVerified"] = false
	case "start_pid_changed":
		start["pid"] = 2900
	case "process_name":
		both("name", "unrelated")
	case "process_pid":
		both("pid", 1)
		both("pgid", 1)
		both("sid", 1)
	case "process_pgid":
		both("pgid", 2900)
	case "process_sid":
		both("sid", 2900)
	case "nonzero_exit":
		process["exitCode"] = 1
	case "declared_whole":
		both("wholeOwnerSeconds", 901)
	case "effective_increased":
		both("effectiveCommandSeconds", 182)
	case "effective_nonfinite_text":
		both("effectiveCommandSeconds", "NaN")
	case "negative_elapsed":
		process["elapsedSeconds"] = -1
	case "elapsed_exceeds_owner":
		process["elapsedSeconds"] = 12
	case "owner_elapsed_precedes_child":
		process["ownerElapsedSeconds"] = 1
	case "owner_over_budget":
		process["ownerElapsedSeconds"] = 910
	case "terminal_failure":
		process["status"] = "FAILED"
	case "terminal_error":
		process["error"] = "failure"
	case "cancelled":
		process["cancelled"] = true
	case "cancel_signal":
		process["cancelSignal"] = 15
	case "timed_out":
		process["timedOut"] = true
	case "whole_expired":
		process["wholeDeadlineExceeded"] = true
	case "started_before_provider":
		both("startedAt", stamp(-time.Second))
	case "finished_after_provider":
		upper = lower.Add(11 * time.Second)
	case "finished_before_started":
		process["finishedAt"] = stamp(9 * time.Second)
	case "positive_hashing_tail":
		process["elapsedSeconds"] = 181
		process["ownerElapsedSeconds"] = 191
	case "positive_scheduler_delay":
		both("effectiveCommandSeconds", 181)
		process["elapsedSeconds"] = 2
		process["ownerElapsedSeconds"] = 12
	case "owner_equals_budget":
		process["ownerElapsedSeconds"] = 900
	case "effective_exceeds_whole":
		selected.CommandSeconds = 900
		both("commandSeconds", 900)
		both("effectiveCommandSeconds", 901)
	case "positive_zombie_before", "zombie_wrong_sid", "zombie_duplicate_pid", "zombie_live_state",
		"zombie_negative_ticks", "zombie_extra", "closing_zombie":
		member := map[string]any{"pid": 2900, "state": "Z", "pgid": 2896, "sid": 2896, "startTicks": 100}
		zombie := map[string]any{"kernelGroupExists": true, "live": false, "members": []any{member}, "state": "ZOMBIE_ONLY"}
		process["groupAtParentExit"] = zombie
		cleanup["before"] = zombie
		switch fault {
		case "zombie_wrong_sid":
			member["sid"] = 999
		case "zombie_duplicate_pid":
			zombie["members"] = []any{member, member}
		case "zombie_live_state":
			member["state"] = "R"
		case "zombie_negative_ticks":
			member["startTicks"] = -1
		case "zombie_extra":
			member["invented"] = true
		case "closing_zombie":
			cleanup["after"] = zombie
		}
	case "parent_not_reaped":
		cleanup["parentReaped"] = false
	case "live_group":
		cleanup["noLiveGroupMembers"] = false
	case "closing_group_present":
		cleanup["after"].(map[string]any)["kernelGroupExists"] = true
	case "parent_group_present":
		process["groupAtParentExit"].(map[string]any)["live"] = true
	case "cleanup_errors":
		cleanup["errors"] = []any{"unreaped"}
	case "cleanup_signals":
		cleanup["signals"] = []any{"SIGTERM"}
	case "no_signal_authority":
		cleanup["groupSignalAuthorized"] = false
	case "stream_truncated":
		process["stdout"].(map[string]any)["complete"] = false
	case "stream_size":
		process["stdout"].(map[string]any)["bytes"] = 1
	case "stream_hash":
		process["stdout"].(map[string]any)["sha256"] = strings.Repeat("a", 64)
	case "stderr_bytes_changed":
		stderr = []byte("unreported")
	case "source_commit":
		snapshot["source"] = strings.Repeat("b", 40)
	case "source_tree":
		snapshot["tree"] = strings.Repeat("b", 40)
	case "source_partial":
		snapshot["files"] = map[string]any{}
	case "source_extra":
		snapshot["clean"] = true

	case "positive_readonly_regular":
		snapshotFiles["main.go"].(map[string]any)["mode"] = 0444
	case "positive_readonly_executable":
		snapshotFiles["run.py"].(map[string]any)["mode"] = 0555
	case "source_legacy_authority_schema":
		snapshot["files"] = authority.Files
	case "source_row_not_object":
		snapshotFiles["main.go"] = "not an original row"
	case "source_row_extra":
		snapshotFiles["main.go"].(map[string]any)["regular"] = true
	case "source_row_size":
		snapshotFiles["main.go"].(map[string]any)["bytes"] = 0
	case "source_row_negative_size":
		snapshotFiles["main.go"].(map[string]any)["bytes"] = -1
	case "source_row_sha256":
		snapshotFiles["main.go"].(map[string]any)["sha256"] = strings.Repeat("b", 64)
	case "source_row_blob":
		snapshotFiles["main.go"].(map[string]any)["blob"] = strings.Repeat("b", 40)
	case "source_git_mode_string":
		snapshotFiles["main.go"].(map[string]any)["mode"] = "100644"
	case "source_mode_negative":
		snapshotFiles["main.go"].(map[string]any)["mode"] = -1
	case "source_mode_outside_permissions":
		snapshotFiles["main.go"].(map[string]any)["mode"] = 0100644
	case "source_nonexec_gained_exec":
		snapshotFiles["main.go"].(map[string]any)["mode"] = 0755
	case "source_exec_lost_bit":
		snapshotFiles["run.py"].(map[string]any)["mode"] = 0744
	case "source_symlink_authority":
		authority.Files["main.go"].(map[string]any)["mode"] = "120000"
	case "source_renamed_path":
		snapshotFiles["other.go"] = snapshotFiles["main.go"]
		delete(snapshotFiles, "main.go")

	}
	before := completeNativeTestJSON(t, snapshot)
	after := append([]byte(nil), before...)
	if fault == "source_original_bytes_differ" {
		after = append(after, ' ')
	}
	entries := []completeNativeTestMember{
		{"go/start.original.json", completeNativeTestJSON(t, start), 0},
		{"go/process.original.json", completeNativeTestJSON(t, process), 0},
		{"go/stdout.original", stdout, 0}, {"go/stderr.original", stderr, 0},
		{"go/source-before.original.json", before, 0}, {"go/source-after.original.json", after, 0},
	}
	filename, pin, members := completeNativeTestArchive(t, entries)
	archive, err := completeNativeReadArchive(context.Background(), filename, pin, members)
	if err != nil {
		t.Fatal(err)
	}
	selected.Originals = map[string]completeNativeOriginal{}
	for i, key := range []string{"command", "process", "stdout", "stderr", "sourceBefore", "sourceAfter"} {
		entry := entries[i]
		pin := members[entry.name]
		selected.Originals[key] = completeNativeOriginal{entry.name, pin.Bytes, pin.SHA256}
	}
	if fault == "missing_original" {
		delete(selected.Originals, "sourceAfter")
	}
	if fault == "pin_rebound" {
		p := selected.Originals["stdout"]
		p.SHA256 = strings.Repeat("b", 64)
		selected.Originals["stdout"] = p
	}
	return archive, selected, authority, lower, upper
}

func TestCompleteNativeGoDriverOriginals(t *testing.T) {
	cases := []struct{ name, code string }{
		{"positive", ""}, {"selected600_reported600", ""},
		{"reported600_selected180", "GO_REAL_PROCESS_GROUP_AND_BUDGET"},
		{"wrong_argv", "GO_ORIGINAL_START_AND_TERMINAL"}, {"relative_driver", "GO_DECLARED_COMMAND"},
		{"undeclared_snapshot_schema", "GO_DECLARED_COMMAND"}, {"selected_bound", "GO_DECLARED_COMMAND"},
		{"selected_whole", "GO_DECLARED_COMMAND"}, {"nil_authority", "GO_DECLARED_COMMAND"},
		{"start_schema", "GO_ACTUAL_467_JOURNAL_SCHEMA"}, {"terminal_schema", "GO_ACTUAL_467_JOURNAL_SCHEMA"},
		{"start_status", "GO_ORIGINAL_START_AND_TERMINAL"}, {"start_exit", "GO_ORIGINAL_START_AND_TERMINAL"},
		{"start_not_owned", "GO_ORIGINAL_START_AND_TERMINAL"}, {"start_pid_changed", "GO_START_PROCESS_JOIN_pid"},
		{"process_name", "GO_ORIGINAL_START_AND_TERMINAL"}, {"process_pid", "GO_REAL_PROCESS_GROUP_AND_BUDGET"},
		{"process_pgid", "GO_REAL_PROCESS_GROUP_AND_BUDGET"}, {"process_sid", "GO_REAL_PROCESS_GROUP_AND_BUDGET"},
		{"nonzero_exit", "GO_REAL_PROCESS_GROUP_AND_BUDGET"}, {"declared_whole", "GO_REAL_PROCESS_GROUP_AND_BUDGET"},
		{"effective_increased", "GO_REAL_PROCESS_GROUP_AND_BUDGET"}, {"effective_nonfinite_text", "GO_REAL_PROCESS_GROUP_AND_BUDGET"},
		{"negative_elapsed", "GO_REAL_PROCESS_GROUP_AND_BUDGET"}, {"elapsed_exceeds_owner", "GO_REAL_PROCESS_GROUP_AND_BUDGET"},
		{"owner_elapsed_precedes_child", "GO_REAL_PROCESS_GROUP_AND_BUDGET"}, {"owner_over_budget", "GO_REAL_PROCESS_GROUP_AND_BUDGET"},
		{"terminal_failure", "GO_ORIGINAL_START_AND_TERMINAL"}, {"terminal_error", "GO_ORIGINAL_START_AND_TERMINAL"},
		{"cancelled", "GO_ORIGINAL_START_AND_TERMINAL"}, {"cancel_signal", "GO_ORIGINAL_START_AND_TERMINAL"},
		{"timed_out", "GO_ORIGINAL_START_AND_TERMINAL"}, {"whole_expired", "GO_ORIGINAL_START_AND_TERMINAL"},
		{"started_before_provider", "GO_REAL_PROCESS_INTERVAL"}, {"finished_after_provider", "GO_REAL_PROCESS_INTERVAL"},
		{"finished_before_started", "GO_REAL_PROCESS_INTERVAL"}, {"positive_hashing_tail", ""}, {"positive_scheduler_delay", ""}, {"positive_zombie_before", ""},
		{"owner_equals_budget", "GO_REAL_PROCESS_GROUP_AND_BUDGET"}, {"effective_exceeds_whole", "GO_REAL_PROCESS_GROUP_AND_BUDGET"},
		{"zombie_wrong_sid", "GO_REAPED_GROUP_CLOSURE"}, {"zombie_duplicate_pid", "GO_REAPED_GROUP_CLOSURE"},
		{"zombie_live_state", "GO_REAPED_GROUP_CLOSURE"}, {"zombie_negative_ticks", "GO_REAPED_GROUP_CLOSURE"},
		{"zombie_extra", "GO_REAPED_GROUP_CLOSURE"}, {"closing_zombie", "GO_REAPED_GROUP_CLOSURE"},
		{"parent_not_reaped", "GO_REAPED_GROUP_CLOSURE"}, {"live_group", "GO_REAPED_GROUP_CLOSURE"},
		{"closing_group_present", "GO_REAPED_GROUP_CLOSURE"}, {"parent_group_present", "GO_REAPED_GROUP_CLOSURE"},
		{"cleanup_errors", "GO_REAPED_GROUP_CLOSURE"}, {"cleanup_signals", "GO_REAPED_GROUP_CLOSURE"},
		{"no_signal_authority", "GO_REAPED_GROUP_CLOSURE"}, {"stream_truncated", "GO_FULL_stdout"},
		{"stream_size", "GO_FULL_stdout"}, {"stream_hash", "GO_FULL_stdout"}, {"stderr_bytes_changed", "GO_FULL_stderr"},
		{"source_commit", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"}, {"source_tree", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_partial", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"}, {"source_extra", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_original_bytes_differ", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"}, {"missing_original", "GO_DECLARED_COMMAND"},
		{"positive_readonly_regular", ""},
		{"positive_readonly_executable", ""},
		{"source_legacy_authority_schema", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_row_not_object", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_row_extra", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_row_size", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_row_negative_size", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_row_sha256", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_row_blob", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_git_mode_string", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_mode_negative", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_mode_outside_permissions", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_nonexec_gained_exec", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_exec_lost_bit", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_symlink_authority", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"source_renamed_path", "GO_FULL_SOURCE_ORIGINAL_CLOSURE"},
		{"pin_rebound", "ORIGINAL_REBOUND"}, {"context_cancelled", "context canceled"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			archive, selection, authority, lower, upper := completeNativeGoTestFixture(t, item.name)
			ctx := context.Background()
			if item.name == "context_cancelled" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			result, err := completeNativeGoProcess(ctx, archive, selection, authority, lower, upper)
			if item.code != "" {
				if err == nil || !strings.Contains(err.Error(), item.code) {
					t.Fatal("original causal rejection", item.name, err)
				}
			} else if err != nil || result == nil || result.Process.PID != 2896 ||
				len(result.Process.Stdout) == 0 || len(result.Process.Stderr) != 0 ||
				result.Selection.CommandSeconds != selection.CommandSeconds {
				t.Fatal("coherent original-schema process control", err)
			}
		})
	}
}
