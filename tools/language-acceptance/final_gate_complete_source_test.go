package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// These controls build synthetic byte-rebound originals, not provider receipts
// or native runtime evidence. No Git, Python, helper, compiler or child process
// is invoked by this file. Published archive/JSON helpers only create test files.
type completeNativeSourceTestInputs struct {
	source    finalProvenanceSource
	inventory map[string]any
	tree      map[string]any
}

func completeNativeSourceTestAuthority(t *testing.T) completeNativeSourceTestInputs {
	t.Helper()
	repository := "davidpovarsky/cherri"
	content := map[string][]byte{
		"main.go":          []byte("package main\n"),
		"ios/Editor.swift": []byte("// synthetic critical source\n"),
		"scripts/check":    []byte("#!/bin/sh\nexit 0\n"),
		"link":             []byte("main.go"),
	}
	modes := map[string]string{
		"main.go": "100644", "ios/Editor.swift": "100644",
		"scripts/check": "100755", "link": "120000",
	}
	blobs := map[string]string{}
	files := map[string]any{}
	for name, body := range content {
		blobs[name] = githubObjectSHA("blob", body)
		files[name] = map[string]any{"mode": modes[name], "gitBlob": blobs[name],
			"bytes": len(body), "sha256": finalProvenanceDigest(body)}
	}
	// Git's ordinary tree object is built from raw binary object IDs. This
	// supplies a coherent nested provider tree without spawning temporary Git.
	treeID := func(entries ...[3]string) string {
		var body bytes.Buffer
		for _, entry := range entries {
			id, err := hex.DecodeString(entry[2])
			if err != nil || len(id) != 20 {
				t.Fatal("synthetic Git object ID", err)
			}
			fmt.Fprintf(&body, "%s %s%c", entry[0], entry[1], byte(0))
			body.Write(id)
		}
		return githubObjectSHA("tree", body.Bytes())
	}
	ios := treeID([3]string{"100644", "Editor.swift", blobs["ios/Editor.swift"]})
	scripts := treeID([3]string{"100755", "check", blobs["scripts/check"]})
	root := treeID([3]string{"40000", "ios", ios}, [3]string{"120000", "link", blobs["link"]},
		[3]string{"100644", "main.go", blobs["main.go"]}, [3]string{"40000", "scripts", scripts})
	rows := []any{}
	for _, name := range []string{"ios", "ios/Editor.swift", "link", "main.go", "scripts", "scripts/check"} {
		mode, kind, id, plural := modes[name], "blob", blobs[name], "blobs"
		if name == "ios" || name == "scripts" {
			mode, kind, plural = "040000", "tree", "trees"
			id = ios
			if name == "scripts" {
				id = scripts
			}
		}
		row := map[string]any{"path": name, "mode": mode, "type": kind, "sha": id,
			"url": "https://api.github.com/repos/" + repository + "/git/" + plural + "/" + id}
		if kind == "blob" {
			row["size"] = len(content[name])
		}
		rows = append(rows, row)
	}
	source := finalProvenanceSource{Repository: repository, SHA: strings.Repeat("a", 40), Tree: root}
	return completeNativeSourceTestInputs{
		source,
		map[string]any{"schema": "cherri-complete-native-source-authority/1",
			"repository": repository, "commit": source.SHA, "tree": root, "files": files},
		map[string]any{"sha": root, "url": "https://api.github.com/repos/" + repository + "/git/trees/" + root,
			"truncated": false, "tree": rows},
	}
}

func TestCompleteNativeSourceExternalAuthority(t *testing.T) {
	cases := map[string]string{
		"positive_nested_tree": "", "wrong_repository": "SOURCE_AUTHORITY_IDENTITY",
		"bad_commit": "SOURCE_AUTHORITY_IDENTITY", "bad_tree": "SOURCE_AUTHORITY_IDENTITY",
		"schema": "SOURCE_AUTHORITY_SCHEMA", "inventory_extra": "SOURCE_AUTHORITY_SCHEMA",
		"commit": "SOURCE_AUTHORITY_SCHEMA", "tree_identity": "SOURCE_AUTHORITY_SCHEMA",
		"missing_file": "SOURCE_AUTHORITY_INVENTORY", "extra_file": "SOURCE_AUTHORITY_INVENTORY",
		"mode": "SOURCE_AUTHORITY_ROW", "blob": "SOURCE_AUTHORITY_ROW",
		"size": "SOURCE_AUTHORITY_ROW", "sha256": "SOURCE_AUTHORITY_ROW",
		"row_extra": "SOURCE_AUTHORITY_ROW", "unsafe_path": "SOURCE_AUTHORITY_ROW",
		"provider_truncated": "TREE_HEADER", "provider_wrong_url": "TREE_HEADER",
		"provider_duplicate": "TREE_PATH", "provider_missing_directory": "TREE_PARENT",
		"provider_blob_merkle": "TREE_MERKLE", "provider_directory_merkle": "TREE_MERKLE",
		"cancelled": "context canceled",
	}
	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			f := completeNativeSourceTestAuthority(t)
			files := f.inventory["files"].(map[string]any)
			row := files["main.go"].(map[string]any)
			provider := f.tree["tree"].([]any)
			ctx := context.Background()
			switch name {
			case "wrong_repository":
				f.source.Repository = "foreign/repository"
			case "bad_commit":
				f.source.SHA = "not-a-commit"
			case "bad_tree":
				f.source.Tree = "not-a-tree"
			case "schema":
				f.inventory["schema"] = "self-declared-source/1"
			case "inventory_extra":
				f.inventory["nativePass"] = true
			case "commit":
				f.inventory["commit"] = strings.Repeat("b", 40)
			case "tree_identity":
				f.inventory["tree"] = strings.Repeat("b", 40)
			case "missing_file":
				delete(files, "link")
			case "extra_file":
				files["unexpected"] = completeNativeTestClone(t, row)
			case "mode":
				row["mode"] = "100755"
			case "blob":
				row["gitBlob"] = strings.Repeat("c", 40)
			case "size":
				row["bytes"] = 999
			case "sha256":
				row["sha256"] = "not-a-digest"
			case "row_extra":
				row["selfAuthenticated"] = true
			case "unsafe_path":
				delete(files, "main.go")
				files["../main.go"] = row
			case "provider_truncated":
				f.tree["truncated"] = true
			case "provider_wrong_url":
				f.tree["url"] = "https://api.github.com/repos/foreign/repository/git/trees/" + f.source.Tree
			case "provider_duplicate":
				f.tree["tree"] = append(provider, completeNativeTestClone(t, provider[1].(map[string]any)))
			case "provider_missing_directory":
				f.tree["tree"] = provider[1:]
			case "provider_blob_merkle":
				p := provider[1].(map[string]any)
				p["sha"] = strings.Repeat("c", 40)
				p["url"] = "https://api.github.com/repos/davidpovarsky/cherri/git/blobs/" + strings.Repeat("c", 40)
				files["ios/Editor.swift"].(map[string]any)["gitBlob"] = strings.Repeat("c", 40)
			case "provider_directory_merkle":
				p := provider[0].(map[string]any)
				p["sha"] = strings.Repeat("d", 40)
				p["url"] = "https://api.github.com/repos/davidpovarsky/cherri/git/trees/" + strings.Repeat("d", 40)
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			authority, err := completeNativeSourceAuthorityFromOriginals(ctx, f.source,
				completeNativeTestJSON(t, f.inventory), completeNativeTestJSON(t, f.tree))
			if cases[name] == "" {
				if err != nil || authority == nil || len(authority.Files) != 4 ||
					authority.Source.Tree != f.source.Tree {
					t.Fatal("coherent external full-inventory control", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), cases[name]) {
				t.Fatal("changed independently selected authority was not rejected causally", name, err)
			}
		})
	}
}

func TestCompleteNativeSourceFreshExternalFiles(t *testing.T) {
	for _, fault := range []string{"positive", "inventory_changed", "tree_changed", "inventory_symlink",
		"selection_missing", "manifest_missing", "same_selected_id", "source_role_missing"} {
		t.Run(fault, func(t *testing.T) {
			f := completeNativeSourceTestAuthority(t)
			dir := t.TempDir()
			inventory := completeNativeTestJSON(t, f.inventory)
			tree := completeNativeTestJSON(t, f.tree)
			inventoryPath, treePath := filepath.Join(dir, "inventory.original.json"), filepath.Join(dir, "tree.original.json")
			for name, body := range map[string][]byte{inventoryPath: inventory, treePath: tree} {
				if err := os.WriteFile(name, body, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			in := &finalProvenanceInputs{}
			in.Expected.Sources = map[string]finalProvenanceSource{"controller": f.source}
			in.Expected.Files = map[string]finalProvenanceFile{
				"inventory": {SHA256: finalProvenanceDigest(inventory), Bytes: int64(len(inventory))},
				"tree":      {SHA256: finalProvenanceDigest(tree), Bytes: int64(len(tree))},
			}
			in.Manifest.Files = map[string]string{"inventory": inventoryPath, "tree": treePath}
			// Seed cached decoded bytes, then alter only physical files/selection.
			// A stale in-memory object cannot satisfy a fresh external-file read.
			in.JSON = map[string]map[string]any{"inventory": completeNativeTestClone(t, f.inventory),
				"tree": completeNativeTestClone(t, f.tree)}
			in.Bytes = map[string][]byte{"inventory": append([]byte(nil), inventory...), "tree": append([]byte(nil), tree...)}
			if _, err := completeNativeLoadSourceAuthority(context.Background(), in, "controller", "inventory", "tree"); err != nil {
				t.Fatal("initial independently pinned fixture", err)
			}
			role, inventoryID, treeID := "controller", "inventory", "tree"
			switch fault {
			case "inventory_changed":
				changed := append([]byte(nil), inventory...)
				changed[len(changed)-1] = ' '
				if err := os.WriteFile(inventoryPath, changed, 0o600); err != nil {
					t.Fatal(err)
				}
			case "tree_changed":
				changed := append([]byte(nil), tree...)
				changed[len(changed)-1] = ' '
				if err := os.WriteFile(treePath, changed, 0o600); err != nil {
					t.Fatal(err)
				}
			case "inventory_symlink":
				copyPath := filepath.Join(dir, "same-original-bytes.json")
				if err := os.WriteFile(copyPath, inventory, 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Remove(inventoryPath); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(copyPath, inventoryPath); err != nil {
					t.Fatal(err)
				}
			case "selection_missing":
				delete(in.Expected.Files, "tree")
			case "manifest_missing":
				delete(in.Manifest.Files, "tree")
			case "same_selected_id":
				treeID = inventoryID
			case "source_role_missing":
				role = "unselected-role"
			}
			got, err := completeNativeLoadSourceAuthority(context.Background(), in, role, inventoryID, treeID)
			if fault == "positive" {
				if err != nil || got == nil || len(got.Files) != 4 {
					t.Fatal("fresh physical authority", err)
				}
			} else if err == nil {
				t.Fatal("physical replacement or external selection was hidden by cached inputs", fault)
			}
		})
	}
}

type completeNativeSourceTestFixture struct {
	archive      *completeNativeArchive
	proof        completeNativeSourceProof
	authority    *completeNativeSourceAuthority
	critical     []string
	repository   string
	lower, upper time.Time
}

func (f completeNativeSourceTestFixture) observe(ctx context.Context) (*completeNativeSourceObservation, error) {
	return completeNativeObserveSource(ctx, f.archive, f.proof, f.authority,
		f.repository, "/usr/bin/git", f.critical, f.lower, f.upper)
}

func completeNativeSourceTestFixtureNew(t *testing.T, fault string, target int) completeNativeSourceTestFixture {
	t.Helper()
	external := completeNativeSourceTestAuthority(t)
	authority, err := completeNativeSourceAuthorityFromOriginals(context.Background(), external.source,
		completeNativeTestJSON(t, external.inventory), completeNativeTestJSON(t, external.tree))
	if err != nil {
		t.Fatal("synthetic independent authority must be coherent", err)
	}
	bodies := map[string][]byte{}
	add := func(name string, body []byte) completeNativeOriginal {
		bodies[name] = append([]byte(nil), body...)
		return completeNativeOriginal{name, int64(len(body)), finalProvenanceDigest(body)}
	}
	repository := "/Users/m1/source-proof-synthetic-only"
	critical := []string{"main.go", "ios/Editor.swift"}
	if fault == "critical_symlink" {
		critical = []string{"link"}
	}
	entries := []any{}
	for _, name := range critical {
		row := authority.Files[name].(map[string]any)
		entries = append(entries, map[string]any{"path": name, "bytes": row["bytes"], "sha256": row["sha256"]})
	}
	criticalSource := map[string]any{"commit": external.source.SHA, "tree": external.source.Tree,
		"sourceClean": true, "files": entries}
	snapshot := map[string]any{"commit": external.source.SHA, "tree": external.source.Tree,
		"completeTrackedSource": true, "files": completeNativeTestClone(t, authority.Files),
		"criticalSource": criticalSource}
	switch fault {
	case "snapshot_commit":
		snapshot["commit"] = strings.Repeat("b", 40)
	case "snapshot_tree":
		snapshot["tree"] = strings.Repeat("b", 40)
	case "snapshot_incomplete":
		snapshot["completeTrackedSource"] = false
	case "snapshot_extra":
		snapshot["verified"] = true
	case "snapshot_file_missing":
		delete(snapshot["files"].(map[string]any), "scripts/check")
	case "snapshot_file_changed":
		snapshot["files"].(map[string]any)["main.go"].(map[string]any)["sha256"] = strings.Repeat("e", 64)
	case "critical_missing":
		criticalSource["files"] = entries[:1]
	case "critical_empty_selection":
		critical = nil
		criticalSource["files"] = []any{}
	case "critical_commit":
		criticalSource["commit"] = strings.Repeat("b", 40)
	case "critical_tree":
		criticalSource["tree"] = strings.Repeat("b", 40)
	case "critical_dirty":
		criticalSource["sourceClean"] = false
	case "critical_envelope_extra":
		criticalSource["verified"] = true
	case "critical_duplicate":
		entries[1] = completeNativeTestClone(t, entries[0].(map[string]any))
	case "critical_reordered":
		entries[0], entries[1] = entries[1], entries[0]
	case "critical_wrong_bytes":
		entries[0].(map[string]any)["bytes"] = 999
	case "critical_wrong_sha":
		entries[0].(map[string]any)["sha256"] = strings.Repeat("e", 64)
	case "critical_row_extra":
		entries[0].(map[string]any)["assumed"] = true
	}
	proof := completeNativeSourceProof{
		Snapshot: add("source/snapshot.original.json", completeNativeTestJSON(t, snapshot)),
		Commands: map[string]completeNativeSourceCommandOriginals{},
	}
	// The nine argv tails and output shapes come from the unchanged source
	// observer contract. No command below is executed by these parser controls.
	specs := []struct {
		label string
		tail  []string
	}{
		{"identity", []string{"rev-parse", "HEAD", "HEAD^{tree}", "--show-toplevel", "--git-path", "info/grafts", "--git-path", "objects/info/alternates"}},
		{"clean", []string{"status", "--porcelain=v1", "--untracked-files=all"}},
		{"replacements", []string{"for-each-ref", "--format=%(refname)", "refs/replace"}},
		{"index-flags", []string{"ls-files", "-v", "-z"}},
		{"tree", []string{"ls-tree", "-rz", "--full-tree", external.source.SHA}},
		{"identity-after", []string{"rev-parse", "HEAD", "HEAD^{tree}"}},
		{"clean-after", []string{"status", "--porcelain=v1", "--untracked-files=all"}},
		{"replacements-after", []string{"for-each-ref", "--format=%(refname)", "refs/replace"}},
		{"index-flags-after", []string{"ls-files", "-v", "-z"}},
	}
	names := []string{"ios/Editor.swift", "link", "main.go", "scripts/check"}
	var indexRaw, treeRaw bytes.Buffer
	for _, name := range names {
		row := authority.Files[name].(map[string]any)
		fmt.Fprintf(&indexRaw, "H %s%c", name, byte(0))
		fmt.Fprintf(&treeRaw, "%s blob %s\t%s%c", row["mode"], row["gitBlob"], name, byte(0))
	}
	epoch := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	stamp := func(seconds float64) string {
		return epoch.Add(time.Duration(seconds * float64(time.Second))).Format(time.RFC3339Nano)
	}
	metadataFinished, reportFinished := 10.0, 30.0
	if fault == "positive_utc_planning_gaps" {
		metadataFinished, reportFinished = 35, 150
	}
	report := map[string]any{
		"schema": "cherri-complete-source-binding-observation/1", "status": "SOURCE_VERIFIED",
		"commit": external.source.SHA, "repo": repository, "startedUTC": stamp(1),
		"metadataSeconds": 10, "closingSeconds": 15, "wholeSeconds": 120, "failureCleanupSeconds": 2,
		"sourceMutation": false, "nativeInvocation": false, "metadataCompletedUTC": stamp(metadataFinished),
		"sourceFiles": len(authority.Files), "criticalFiles": len(critical), "sourceCleanBeforeAndAfter": true,
		"snapshotSHA256": proof.Snapshot.SHA256, "completeTrackedSource": true,
		"metadataProcessCount": 5, "closingProcessCount": 4, "completedUTC": stamp(reportFinished),
	}
	switch fault {
	case "report_extra":
		report["sourceAuthenticated"] = true
	case "report_status":
		report["status"] = "FAIL"
	case "report_repo":
		report["repo"] = "/Users/m1/foreign-source"
	case "report_snapshot_digest":
		report["snapshotSHA256"] = strings.Repeat("e", 64)
	case "report_source_mutation":
		report["sourceMutation"] = true
	case "report_native_invocation":
		report["nativeInvocation"] = true
	case "report_metadata_extension":
		report["metadataSeconds"] = 12
	case "report_closing_extension":
		report["closingSeconds"] = 17
	case "report_whole_extension":
		report["wholeSeconds"] = 121
	case "report_cleanup_extension":
		report["failureCleanupSeconds"] = 3
	case "report_file_count":
		report["sourceFiles"] = len(authority.Files) - 1
	case "report_metadata_count":
		report["metadataProcessCount"] = 4
	case "report_closing_count":
		report["closingProcessCount"] = 5
	case "report_metadata_before_start":
		report["metadataCompletedUTC"] = stamp(0)
	case "report_finish_before_metadata":
		report["completedUTC"] = stamp(9)
	}
	rows := []any{}
	for i, spec := range specs {
		startSeconds, elapsed := float64(2+i), int64(100)
		execution := 1000.0
		if i >= 5 {
			startSeconds, execution = float64(20+i-5), 1100
			if fault == "positive_utc_planning_gaps" {
				startSeconds = float64(40 + i - 5)
			}
		}
		stdout, stderr := []byte{}, []byte{}
		switch spec.label {
		case "identity":
			stdout = []byte(external.source.SHA + "\n" + external.source.Tree + "\n" + repository + "\n.git/info/grafts\n.git/objects/info/alternates\n")
		case "identity-after":
			stdout = []byte(external.source.SHA + "\n" + external.source.Tree + "\n")
		case "index-flags", "index-flags-after":
			stdout = append([]byte(nil), indexRaw.Bytes()...)
		case "tree":
			stdout = append([]byte(nil), treeRaw.Bytes()...)
		}
		if i == target {
			switch fault {
			case "positive_stderr":
				stderr = []byte("synthetic retained Git warning; not source-state evidence\n")
			case "positive_stream_boundary":
				stderr = bytes.Repeat([]byte("x"), 2*1024*1024)
			case "stream_over_limit":
				stderr = bytes.Repeat([]byte("x"), 2*1024*1024+1)
			case "dirty_stdout":
				stdout = []byte("M main.go\n")
			case "identity_commit":
				stdout = bytes.Replace(stdout, []byte(external.source.SHA), []byte(strings.Repeat("c", 40)), 1)
			case "identity_checkout":
				stdout = bytes.Replace(stdout, []byte(repository), []byte("/Users/m1/foreign-source"), 1)
			case "identity_grafts":
				stdout = bytes.Replace(stdout, []byte(".git/info/grafts"), []byte("/tmp/foreign-grafts"), 1)
			case "identity_alternates":
				stdout = bytes.Replace(stdout, []byte(".git/objects/info/alternates"), []byte(".git/worktrees/other/alternates"), 1)
			case "identity_after_tree":
				stdout = bytes.Replace(stdout, []byte(external.source.Tree), []byte(strings.Repeat("c", 40)), 1)
			case "index_assume_unchanged":
				stdout[0] = 'h'
			case "index_skip_worktree":
				stdout[0] = 'S'
			case "index_unterminated":
				stdout = stdout[:len(stdout)-1]
			case "index_missing":
				stdout = bytes.SplitN(stdout, []byte{0}, 2)[1]
			case "index_duplicate":
				parts := bytes.Split(stdout[:len(stdout)-1], []byte{0})
				parts[1] = parts[0]
				stdout = append(bytes.Join(parts, []byte{0}), 0)
			case "index_after_reordered":
				parts := bytes.Split(stdout[:len(stdout)-1], []byte{0})
				parts[0], parts[1] = parts[1], parts[0]
				stdout = append(bytes.Join(parts, []byte{0}), 0)
			case "tree_wrong_mode":
				stdout = bytes.Replace(stdout, []byte("100644 blob"), []byte("100755 blob"), 1)
			case "tree_wrong_blob":
				stdout = bytes.Replace(stdout, []byte(authority.Files["main.go"].(map[string]any)["gitBlob"].(string)), []byte(strings.Repeat("e", 40)), 1)
			case "tree_unterminated":
				stdout = stdout[:len(stdout)-1]
			case "metadata_at_rounded_boundary":
				elapsed = 10000
			case "metadata_over_original_limit":
				elapsed = 10001
			case "metadata_cleanup_is_not_pass_grace":
				elapsed = 12000
			case "closing_at_rounded_boundary":
				elapsed = 15000
			case "closing_over_original_limit":
				elapsed = 15001
			case "closing_cleanup_is_not_pass_grace":
				elapsed = 17000
			}
		}
		stdoutPin := add("source/"+spec.label+"/stdout.original", stdout)
		stderrPin := add("source/"+spec.label+"/stderr.original", stderr)
		empty := map[string]any{"bytes": 0, "sha256": finalProvenanceDigest(nil), "eof": false, "overflow": false}
		pid := 100 + i
		start := map[string]any{
			"startedAt": stamp(startSeconds), "stdin": "DEVNULL", "pid": pid,
			"returnCodeObserved": nil, "cleanupGroupSignalSent": false, "cleanupParentReaped": true,
			"groupPresentAfterCleanup": nil, "groupBeforeCleanup": nil, "groupAfterCleanup": nil,
			"cleanupGroupSignal": nil, "stdout": completeNativeTestClone(t, empty), "stderr": completeNativeTestClone(t, empty),
		}
		absent := map[string]any{"state": "ABSENT", "present": false, "errno": nil}
		process := map[string]any{
			"startedAt": stamp(startSeconds), "finishedAt": stamp(startSeconds + 0.1),
			"stdin": "DEVNULL", "pid": pid, "returnCodeObserved": 0,
			"cleanupGroupSignalSent": false, "cleanupParentReaped": true, "groupPresentAfterCleanup": false,
			"groupBeforeCleanup": completeNativeTestClone(t, absent), "groupAfterCleanup": completeNativeTestClone(t, absent),
			"cleanupGroupSignal": map[string]any{"state": "ABSENT", "signalSent": false, "errno": nil},
			"stdout":             map[string]any{"bytes": stdoutPin.Bytes, "sha256": stdoutPin.SHA256, "eof": true, "overflow": false},
			"stderr":             map[string]any{"bytes": stderrPin.Bytes, "sha256": stderrPin.SHA256, "eof": true, "overflow": false},
		}
		observation := map[string]any{"result": "PASS", "exitCode": 0, "elapsedMs": elapsed}
		argv := []string{"/usr/bin/env", "-u", "GIT_DIR", "-u", "GIT_INDEX_FILE",
			"GIT_NO_REPLACE_OBJECTS=1", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
			"GIT_TERMINAL_PROMPT=0", "/usr/bin/git", "--no-replace-objects", "-C", repository}
		argv = append(argv, spec.tail...)
		row := map[string]any{"label": spec.label, "receipt": spec.label + "/process.original.json",
			"argv": argv, "observation": observation, "process": process,
			"executionDeadlineMonotonic": execution, "cleanupDeadlineMonotonic": execution + 2,
			"lastJournalEvent": "finished"}
		if i == target {
			switch fault {
			case "row_extra":
				row["verified"] = true
			case "row_label":
				row["label"] = "foreign-command"
			case "row_receipt":
				row["receipt"] = "../other/process.original.json"
			case "row_unfinished":
				row["lastJournalEvent"] = "started"
			case "argv_extra":
				row["argv"] = append(argv, "--unreviewed")
			case "argv_unsets_unsorted":
				argv[2], argv[4] = argv[4], argv[2]
			case "argv_unset_duplicate":
				argv[4] = argv[2]
			case "argv_unset_foreign":
				argv[2] = "HOME"
			case "argv_global_config":
				argv[7] = "GIT_CONFIG_GLOBAL=/Users/m1/.gitconfig"
			case "argv_foreign_git":
				argv[9] = "/tmp/git"
			case "argv_repo":
				argv[12] = "/Users/m1/foreign-source"
			case "deadline_zero":
				row["executionDeadlineMonotonic"] = 0
				row["cleanupDeadlineMonotonic"] = 2
			case "cleanup_before_execution":
				row["cleanupDeadlineMonotonic"] = execution - 0.01
			case "cleanup_extended":
				row["cleanupDeadlineMonotonic"] = execution + 2.001
			case "metadata_deadline_disagrees", "closing_deadline_disagrees":
				row["executionDeadlineMonotonic"] = execution + 1
				row["cleanupDeadlineMonotonic"] = execution + 3
			case "closing_deadline_before_metadata":
				row["executionDeadlineMonotonic"] = 999
				row["cleanupDeadlineMonotonic"] = 1001
			case "process_failed":
				observation["result"] = "FAIL"
			case "process_exit":
				process["returnCodeObserved"] = 1
			case "process_unreaped":
				process["cleanupParentReaped"] = false
			case "process_group_unknown":
				process["groupAfterCleanup"] = map[string]any{"state": "PERMISSION_DENIED", "present": nil, "errno": 1}
			case "process_not_devnull":
				process["stdin"] = "inherited"
			case "process_missing_eof":
				process["stdout"].(map[string]any)["eof"] = false
			case "process_overflow":
				process["stderr"].(map[string]any)["overflow"] = true
			case "process_wrong_stream_digest":
				process["stdout"].(map[string]any)["sha256"] = strings.Repeat("f", 64)
			case "process_bad_signal":
				process["cleanupGroupSignal"] = map[string]any{"state": "SIGNAL_FAILED", "signalSent": false, "errno": 1}
			case "process_outside_phase":
				process["finishedAt"] = stamp(190)
			case "process_before_previous":
				process["startedAt"] = stamp(0)
			case "start_journal_pid":
				start["pid"] = pid + 1000
			case "start_journal_eof":
				start["stdout"].(map[string]any)["eof"] = true
			}
		}
		finish := completeNativeTestClone(t, process)
		if i == target && fault == "finish_journal_changed" {
			finish["pid"] = pid + 1000
		}
		selected := map[string]any{}
		for key, value := range row {
			if key != "label" && key != "receipt" {
				selected[key] = value
			}
		}
		if i == target && fault == "record_differs_from_report" {
			selected["argv"] = []string{"/tmp/not-the-observed-command"}
		}
		pins := completeNativeSourceCommandOriginals{
			Record:   add("source/"+spec.label+"/process.original.json", completeNativeTestJSON(t, selected)),
			Started:  add("source/"+spec.label+"/process-started.original.json", completeNativeTestJSON(t, start)),
			Finished: add("source/"+spec.label+"/process-finished.original.json", completeNativeTestJSON(t, finish)),
			Stdout:   stdoutPin, Stderr: stderrPin,
		}
		proof.Commands[spec.label] = pins
		rows = append(rows, row)
	}
	switch fault {
	case "missing_command":
		delete(proof.Commands, specs[target].label)
	case "missing_report_group":
		rows = append(rows[:target], rows[target+1:]...)
	case "reordered_report_groups":
		rows[0], rows[1] = rows[1], rows[0]
	case "wrong_original_mapping":
		pins := proof.Commands[specs[target].label]
		pins.Record = proof.Commands[specs[(target+1)%len(specs)].label].Record
		proof.Commands[specs[target].label] = pins
	}
	report["processes"] = rows
	proof.Report = add("source/report.original.json", completeNativeTestJSON(t, report))
	memberNames := make([]string, 0, len(bodies))
	for name := range bodies {
		memberNames = append(memberNames, name)
	}
	sort.Strings(memberNames)
	members := make([]completeNativeTestMember, 0, len(memberNames))
	for _, name := range memberNames {
		members = append(members, completeNativeTestMember{name, bodies[name], 0o600})
	}
	filename, pin, inventory := completeNativeTestArchive(t, members)
	archive, err := completeNativeReadArchive(context.Background(), filename, pin, inventory)
	if err != nil {
		t.Fatal("synthetic byte-rebound ZIP must pass physical integrity before semantic rejection", fault, err)
	}
	lower, upper := epoch, epoch.Add(200*time.Second)
	if fault == "report_before_provider" {
		lower = epoch.Add(2 * time.Second)
	}
	if fault == "report_after_provider" {
		upper = epoch.Add(29 * time.Second)
	}
	return completeNativeSourceTestFixture{archive, proof, authority, critical, repository, lower, upper}
}

func TestCompleteNativeSourcePhysicalSnapshot(t *testing.T) {
	cases := map[string]string{
		"positive": "", "snapshot_commit": "FULL_PHYSICAL_SOURCE", "snapshot_tree": "FULL_PHYSICAL_SOURCE",
		"snapshot_incomplete": "FULL_PHYSICAL_SOURCE", "snapshot_extra": "FULL_PHYSICAL_SOURCE",
		"snapshot_file_missing": "FULL_PHYSICAL_SOURCE", "snapshot_file_changed": "FULL_PHYSICAL_SOURCE",
		"critical_missing": "CRITICAL_SOURCE", "critical_empty_selection": "CRITICAL_SOURCE",
		"critical_commit": "CRITICAL_SOURCE", "critical_tree": "CRITICAL_SOURCE",
		"critical_dirty": "CRITICAL_SOURCE", "critical_envelope_extra": "CRITICAL_SOURCE",
		"critical_duplicate": "CRITICAL_SOURCE_ROW", "critical_reordered": "CRITICAL_SOURCE_ROW",
		"critical_wrong_bytes": "CRITICAL_SOURCE_ROW", "critical_wrong_sha": "CRITICAL_SOURCE_ROW",
		"critical_row_extra": "CRITICAL_SOURCE_ROW", "critical_symlink": "CRITICAL_SOURCE_ROW",
	}
	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			f := completeNativeSourceTestFixtureNew(t, name, 0)
			got, err := completeNativeSourceSnapshot(f.archive, f.proof.Snapshot, f.authority, f.critical)
			if cases[name] == "" {
				if err != nil || got == nil || len(finalProvenanceObject(got, "files")) != 4 {
					t.Fatal("full snapshot and independently selected critical files", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), cases[name]) {
				t.Fatal("self-consistent archive did not excuse changed physical source", name, err)
			}
		})
	}
}

func TestCompleteNativeSourceAllNineOriginalGroups(t *testing.T) {
	labels := []string{"identity", "clean", "replacements", "index-flags", "tree",
		"identity-after", "clean-after", "replacements-after", "index-flags-after"}
	// Every real command position must join its own report, process record,
	// start/finish journals and stream closure. A successful nine-row summary
	// cannot substitute for even one missing or mismatched original.
	cases := []struct{ name, expected string }{
		{"missing_command", "SOURCE_NINE_GROUPS"},
		{"record_differs_from_report", "SOURCE_COMMAND_ORIGINAL"},
		{"start_journal_pid", "CAPTURE_JOURNALS"},
		{"finish_journal_changed", "CAPTURE_JOURNALS"},
		{"process_missing_eof", "CAPTURE_STREAM"},
	}
	for index, label := range labels {
		for _, control := range cases {
			t.Run(label+"/"+control.name, func(t *testing.T) {
				f := completeNativeSourceTestFixtureNew(t, control.name, index)
				if _, err := f.observe(context.Background()); err == nil || !strings.Contains(err.Error(), control.expected) {
					t.Fatal("one original command was not independently joined", label, control.name, err)
				}
			})
		}
	}
	t.Run("positive_all_nine", func(t *testing.T) {
		f := completeNativeSourceTestFixtureNew(t, "", 0)
		got, err := f.observe(context.Background())
		if err != nil || got == nil || len(got.Processes) != 9 {
			t.Fatal("all nine synthetic original-shaped captures", err)
		}
		for index, label := range labels {
			if got.Processes[label] == nil || got.Processes[label].PID != int64(100+index) {
				t.Fatal("actual selected process identity was replaced", label)
			}
		}
	})
}

func TestCompleteNativeSourceCommandAndStateGuards(t *testing.T) {
	cases := []struct {
		name     string
		target   int
		expected string
	}{
		{"positive_stderr", 1, ""},
		{"positive_stream_boundary", 1, ""},
		{"stream_over_limit", 1, "CAPTURE_STREAM"},
		{"row_extra", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"row_label", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"row_receipt", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"row_unfinished", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"argv_extra", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"argv_unsets_unsorted", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"argv_unset_duplicate", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"argv_unset_foreign", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"argv_global_config", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"argv_foreign_git", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"argv_repo", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"wrong_original_mapping", 4, "SOURCE_COMMAND_ORIGINAL"},
		{"missing_report_group", 4, "SOURCE_NINE_GROUPS"},
		{"reordered_report_groups", 0, "SOURCE_EXACT_GIT_COMMAND"},
		{"process_failed", 4, "CAPTURE_CLOSURE"},
		{"process_exit", 4, "CAPTURE_CLOSURE"},
		{"process_unreaped", 4, "CAPTURE_CLOSURE"},
		{"process_group_unknown", 4, "CAPTURE_CLOSURE"},
		{"process_not_devnull", 4, "CAPTURE_CLOSURE"},
		{"process_overflow", 4, "CAPTURE_STREAM"},
		{"process_wrong_stream_digest", 4, "CAPTURE_STREAM"},
		{"process_bad_signal", 4, "CAPTURE_GROUP_SIGNAL"},
		{"process_outside_phase", 4, "CAPTURE_TIME"},
		{"process_before_previous", 4, "CAPTURE_TIME"},
		{"start_journal_eof", 4, "CAPTURE_STREAM"},
		{"identity_commit", 0, "SOURCE_ACTUAL_GIT_IDENTITY"},
		{"identity_checkout", 0, "SOURCE_ACTUAL_GIT_IDENTITY"},
		{"identity_grafts", 0, "SOURCE_ACTUAL_GIT_IDENTITY"},
		{"identity_alternates", 0, "SOURCE_ACTUAL_GIT_IDENTITY"},
		{"identity_after_tree", 5, "SOURCE_ACTUAL_GIT_IDENTITY"},
		{"index_assume_unchanged", 3, "SOURCE_COMPLETE_GIT_INVENTORY"},
		{"index_skip_worktree", 3, "SOURCE_COMPLETE_GIT_INVENTORY"},
		{"index_unterminated", 3, "SOURCE_COMPLETE_GIT_INVENTORY"},
		{"index_missing", 3, "SOURCE_COMPLETE_GIT_INVENTORY"},
		{"index_duplicate", 3, "SOURCE_COMPLETE_GIT_INVENTORY"},
		{"index_after_reordered", 8, "SOURCE_COMPLETE_GIT_INVENTORY"},
		{"tree_wrong_mode", 4, "SOURCE_COMPLETE_GIT_INVENTORY"},
		{"tree_wrong_blob", 4, "SOURCE_COMPLETE_GIT_INVENTORY"},
		{"tree_unterminated", 4, "SOURCE_COMPLETE_GIT_INVENTORY"},
	}
	for _, control := range cases {
		t.Run(control.name, func(t *testing.T) {
			f := completeNativeSourceTestFixtureNew(t, control.name, control.target)
			got, err := f.observe(context.Background())
			if control.expected == "" {
				if err != nil || got == nil || len(got.Processes) != 9 {
					t.Fatal("retained original streams within the original 2 MiB cap", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), control.expected) {
				t.Fatal("source command or actual closed-state original was not rejected", control.name, err)
			}
		})
	}
	for _, index := range []int{1, 2, 6, 7} {
		t.Run(fmt.Sprintf("dirty_or_replacement_stdout_%d", index), func(t *testing.T) {
			f := completeNativeSourceTestFixtureNew(t, "dirty_stdout", index)
			if _, err := f.observe(context.Background()); err == nil || !strings.Contains(err.Error(), "GIT_REDIRECTION_OR_DIRTY") {
				t.Fatal("each before/after clean/replacement result must be genuinely empty", index, err)
			}
		})
	}
}

func TestCompleteNativeSourceClockContract(t *testing.T) {
	// UTC fields establish ordering/provider containment only: startedUTC is
	// before WholeDeadline construction and completedUTC is after its exit.
	// The unchanged authenticated Python source enforces its actual 120-second
	// traversal; these synthetic JSON controls cannot prove a real execution.
	//
	// Rounded elapsedMs equality at 10,000/15,000 is admitted. Boundary controls
	// vary that recorded integer independently of UTC; they do not promise a
	// full phase allowance or replace the actual monotonic execution deadline.
	cases := []struct {
		name     string
		target   int
		expected string
	}{
		{"positive_utc_planning_gaps", 0, ""},
		{"metadata_at_rounded_boundary", 4, ""},
		{"closing_at_rounded_boundary", 8, ""},
		{"metadata_over_original_limit", 4, "CAPTURE_CLOSURE"},
		{"closing_over_original_limit", 8, "CAPTURE_CLOSURE"},
		{"metadata_cleanup_is_not_pass_grace", 4, "CAPTURE_CLOSURE"},
		{"closing_cleanup_is_not_pass_grace", 8, "CAPTURE_CLOSURE"},
		{"deadline_zero", 0, "SOURCE_COMMAND_DEADLINES"},
		{"cleanup_before_execution", 0, "SOURCE_COMMAND_DEADLINES"},
		{"cleanup_extended", 0, "SOURCE_COMMAND_DEADLINES"},
		{"metadata_deadline_disagrees", 1, "SOURCE_METADATA_DEADLINE"},
		{"closing_deadline_disagrees", 6, "SOURCE_CLOSING_DEADLINE"},
		{"closing_deadline_before_metadata", 5, "SOURCE_CLOSING_DEADLINE"},
		{"report_metadata_before_start", 0, "SOURCE_OBSERVER_TIME"},
		{"report_finish_before_metadata", 0, "SOURCE_OBSERVER_TIME"},
		{"report_before_provider", 0, "SOURCE_OBSERVER_TIME"},
		{"report_after_provider", 0, "SOURCE_OBSERVER_TIME"},
		{"report_metadata_extension", 0, "SOURCE_OBSERVER_PROFILE"},
		{"report_closing_extension", 0, "SOURCE_OBSERVER_PROFILE"},
		{"report_whole_extension", 0, "SOURCE_OBSERVER_PROFILE"},
		{"report_cleanup_extension", 0, "SOURCE_OBSERVER_PROFILE"},
		{"report_file_count", 0, "SOURCE_OBSERVER_PROFILE"},
		{"report_metadata_count", 0, "SOURCE_OBSERVER_PROFILE"},
		{"report_closing_count", 0, "SOURCE_OBSERVER_PROFILE"},
		{"report_extra", 0, "SOURCE_OBSERVER_REPORT"},
		{"report_status", 0, "SOURCE_OBSERVER_REPORT"},
		{"report_repo", 0, "SOURCE_OBSERVER_REPORT"},
		{"report_snapshot_digest", 0, "SOURCE_OBSERVER_REPORT"},
		{"report_source_mutation", 0, "SOURCE_OBSERVER_REPORT"},
		{"report_native_invocation", 0, "SOURCE_OBSERVER_REPORT"},
	}
	for _, control := range cases {
		t.Run(control.name, func(t *testing.T) {
			f := completeNativeSourceTestFixtureNew(t, control.name, control.target)
			got, err := f.observe(context.Background())
			if control.expected == "" {
				if err != nil || got == nil || len(got.Processes) != 9 {
					t.Fatal("source clock boundary must not invent a UTC phase-duration claim", control.name, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), control.expected) {
				t.Fatal("original process/profile clock guard was weakened", control.name, err)
			}
		})
	}
	t.Run("cancelled_context", func(t *testing.T) {
		f := completeNativeSourceTestFixtureNew(t, "", 0)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := f.observe(ctx); err == nil || !strings.Contains(err.Error(), "context canceled") {
			t.Fatal("cancelled file-only source proof", err)
		}
	})
}

func TestCompleteNativeSourceGitExecutableSelection(t *testing.T) {
	repo := "/Users/m1/source-proof-synthetic-only"
	for _, git := range []string{"/usr/bin/git", "/opt/homebrew/bin/git"} {
		argv := []string{"/usr/bin/env", "GIT_NO_REPLACE_OBJECTS=1", "GIT_CONFIG_NOSYSTEM=1",
			"GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", git, "--no-replace-objects",
			"-C", repo, "rev-parse", "HEAD"}
		values := make([]any, len(argv))
		for i, value := range argv {
			values[i] = value
		}
		if !completeNativeSourceGitArgv(values, repo, git, []string{"rev-parse", "HEAD"}) {
			t.Fatal("the independently selected canonical Git path is supported", git)
		}
		if completeNativeSourceGitArgv(values, repo, "/tmp/git", []string{"rev-parse", "HEAD"}) {
			t.Fatal("unqualified executable selection was admitted")
		}
	}
}
