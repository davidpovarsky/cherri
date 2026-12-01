package main

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"strings"
	"time"
)

// Both inputs are independently pinned files in the final provenance context.
// The inventory is not taken from the native bundle's claimed source snapshot.
type completeNativeSourceAuthority struct {
	Source       finalProvenanceSource
	Inventory    finalProvenanceFile
	TreeOriginal finalProvenanceFile
	Files        map[string]any
}

type completeNativeSourceCommandOriginals struct {
	Record   completeNativeOriginal `json:"record"`
	Started  completeNativeOriginal `json:"started"`
	Finished completeNativeOriginal `json:"finished"`
	Stdout   completeNativeOriginal `json:"stdout"`
	Stderr   completeNativeOriginal `json:"stderr"`
}

type completeNativeSourceProof struct {
	Snapshot completeNativeOriginal                          `json:"snapshot"`
	Report   completeNativeOriginal                          `json:"report"`
	Commands map[string]completeNativeSourceCommandOriginals `json:"commands"`
}

type completeNativeSourceObservation struct {
	Snapshot  map[string]any
	Report    map[string]any
	Processes map[string]*completeNativeProcessObservation
	Started   time.Time
	Finished  time.Time
}

func completeNativeSourceAuthorityFromOriginals(ctx context.Context, source finalProvenanceSource,
	inventoryRaw, treeRaw []byte) (*completeNativeSourceAuthority, error) {
	if source.Repository != "davidpovarsky/cherri" || !finalProvenanceHex(source.SHA, 40) ||
		!finalProvenanceHex(source.Tree, 40) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_AUTHORITY_IDENTITY")
	}
	inventory, err := decodeNativeEncodingObject(inventoryRaw)
	if err != nil || !completeNativeKeys(inventory, "schema", "repository", "commit", "tree", "files") ||
		finalProvenanceString(inventory, "schema") != "cherri-complete-native-source-authority/1" ||
		finalProvenanceString(inventory, "repository") != source.Repository ||
		finalProvenanceString(inventory, "commit") != source.SHA ||
		finalProvenanceString(inventory, "tree") != source.Tree {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_AUTHORITY_SCHEMA")
	}
	// This existing validator rebuilds every directory's Git object, including
	// the root, from the entire independently acquired provider original.
	tree, err := githubOriginalTree(treeRaw, source.Repository, source.Tree)
	if err != nil {
		return nil, err
	}
	files := finalProvenanceObject(inventory, "files")
	if len(files) == 0 || len(files) != len(tree) || len(files) > 20000 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_AUTHORITY_INVENTORY")
	}
	for name, value := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		row, okay := value.(map[string]any)
		size, number := finalProvenanceNumber(row, "bytes")
		provider, present := tree[name]
		if !okay || !present || !completeNativePath(name) ||
			!completeNativeKeys(row, "mode", "gitBlob", "bytes", "sha256") ||
			!number || size < 0 || size != provider.Size ||
			finalProvenanceString(row, "mode") != provider.Mode ||
			finalProvenanceString(row, "gitBlob") != provider.SHA ||
			!finalProvenanceHex(finalProvenanceString(row, "sha256"), 64) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_AUTHORITY_ROW")
		}
	}
	return &completeNativeSourceAuthority{
		Source:       source,
		Inventory:    finalProvenanceFile{SHA256: finalProvenanceDigest(inventoryRaw), Bytes: int64(len(inventoryRaw))},
		TreeOriginal: finalProvenanceFile{SHA256: finalProvenanceDigest(treeRaw), Bytes: int64(len(treeRaw))},
		Files:        files,
	}, nil
}

func completeNativeLoadSourceAuthority(ctx context.Context, in *finalProvenanceInputs,
	role, inventoryID, treeID string) (*completeNativeSourceAuthority, error) {
	source, present := in.Expected.Sources[role]
	if !present || inventoryID == "" || treeID == "" || inventoryID == treeID {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_EXTERNAL_SELECTION")
	}
	read := func(id string) ([]byte, error) {
		pin, selected := in.Expected.Files[id]
		name, located := in.Manifest.Files[id]
		if !selected || !located {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_EXTERNAL_FILE")
		}
		// Re-read the actual pinned regular file; an already decoded cached
		// object must not hide a changed external authority.
		return finalProvenanceRead(name, pin, true)
	}
	inventory, err := read(inventoryID)
	if err != nil {
		return nil, err
	}
	tree, err := read(treeID)
	if err != nil {
		return nil, err
	}
	authority, err := completeNativeSourceAuthorityFromOriginals(ctx, source, inventory, tree)
	if err != nil {
		return nil, err
	}
	if _, err := read(inventoryID); err != nil {
		return nil, err
	}
	if _, err := read(treeID); err != nil {
		return nil, err
	}
	return authority, ctx.Err()
}

func completeNativeSourceSnapshot(archive *completeNativeArchive, pin completeNativeOriginal,
	authority *completeNativeSourceAuthority, criticalPaths []string) (map[string]any, error) {
	snapshot, err := archive.object(pin)
	if err != nil {
		return nil, err
	}
	if authority == nil || !completeNativeKeys(snapshot, "commit", "tree", "completeTrackedSource", "files", "criticalSource") ||
		finalProvenanceString(snapshot, "commit") != authority.Source.SHA ||
		finalProvenanceString(snapshot, "tree") != authority.Source.Tree ||
		!finalProvenanceBool(snapshot, "completeTrackedSource", true) ||
		!reflect.DeepEqual(snapshot["files"], authority.Files) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_FULL_PHYSICAL_SOURCE")
	}
	critical := finalProvenanceObject(snapshot, "criticalSource")
	entries := finalProvenanceArray(critical, "files")
	if !completeNativeKeys(critical, "commit", "tree", "sourceClean", "files") ||
		finalProvenanceString(critical, "commit") != authority.Source.SHA ||
		finalProvenanceString(critical, "tree") != authority.Source.Tree ||
		!finalProvenanceBool(critical, "sourceClean", true) ||
		len(criticalPaths) == 0 || len(entries) != len(criticalPaths) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CRITICAL_SOURCE")
	}
	seen := map[string]bool{}
	for i, value := range entries {
		row, okay := value.(map[string]any)
		name := finalProvenanceString(row, "path")
		full, found := authority.Files[name].(map[string]any)
		n, numeric := finalProvenanceNumber(row, "bytes")
		fullSize, sizeOkay := finalProvenanceNumber(full, "bytes")
		if !okay || !completeNativeKeys(row, "path", "bytes", "sha256") ||
			name != criticalPaths[i] || seen[name] || !found || !numeric || !sizeOkay ||
			n != fullSize || n > 2*1024*1024 || finalProvenanceString(full, "mode") == "120000" ||
			finalProvenanceString(row, "sha256") != finalProvenanceString(full, "sha256") {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CRITICAL_SOURCE_ROW")
		}
		seen[name] = true
	}
	return snapshot, nil
}

func completeNativeSourceGitArgv(value any, repository, executable string, tail []string) bool {
	argv, okay := completeNativeStringArray(value)
	if !okay || len(argv) == 0 || argv[0] != "/usr/bin/env" ||
		(executable != "/usr/bin/git" && executable != "/opt/homebrew/bin/git") {
		return false
	}
	i, previous := 1, ""
	for i < len(argv) && argv[i] == "-u" {
		if i+1 >= len(argv) || !regexp.MustCompile(`^GIT_[A-Za-z0-9_]+$`).MatchString(argv[i+1]) ||
			argv[i+1] <= previous {
			return false
		}
		previous = argv[i+1]
		i += 2
	}
	expected := []string{"GIT_NO_REPLACE_OBJECTS=1", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", executable,
		"--no-replace-objects", "-C", repository}
	expected = append(expected, tail...)
	return reflect.DeepEqual(argv[i:], expected)
}

func completeNativeSourceIndex(raw []byte, authority *completeNativeSourceAuthority) bool {
	if len(raw) == 0 || raw[len(raw)-1] != 0 {
		return false
	}
	rows := bytes.Split(raw[:len(raw)-1], []byte{0})
	if len(rows) != len(authority.Files) {
		return false
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if !bytes.HasPrefix(row, []byte("H ")) {
			return false
		}
		name := string(row[2:])
		if _, present := authority.Files[name]; !present || seen[name] {
			return false
		}
		seen[name] = true
	}
	return true
}

func completeNativeSourceTree(raw []byte, authority *completeNativeSourceAuthority) bool {
	if len(raw) == 0 || raw[len(raw)-1] != 0 {
		return false
	}
	rows := bytes.Split(raw[:len(raw)-1], []byte{0})
	if len(rows) != len(authority.Files) {
		return false
	}
	seen := map[string]bool{}
	for _, raw := range rows {
		parts := bytes.SplitN(raw, []byte{'\t'}, 2)
		if len(parts) != 2 {
			return false
		}
		metadata := strings.Split(string(parts[0]), " ")
		name := string(parts[1])
		row, present := authority.Files[name].(map[string]any)
		if len(metadata) != 3 || !present || seen[name] ||
			metadata[0] != finalProvenanceString(row, "mode") || metadata[1] != "blob" ||
			metadata[2] != finalProvenanceString(row, "gitBlob") {
			return false
		}
		seen[name] = true
	}
	return true
}

// This validates all nine original Git process groups, not only a successful
// source JSON summary. Callers must first authenticate the actual owner through
// the provider/outer boundary and bind its executing helper bytes to authority.
func completeNativeObserveSource(ctx context.Context, archive *completeNativeArchive,
	proof completeNativeSourceProof, authority *completeNativeSourceAuthority,
	repository, gitExecutable string, criticalPaths []string, lower, upper time.Time) (*completeNativeSourceObservation, error) {
	snapshot, err := completeNativeSourceSnapshot(archive, proof.Snapshot, authority, criticalPaths)
	if err != nil {
		return nil, err
	}
	report, err := archive.object(proof.Report)
	if err != nil {
		return nil, err
	}
	if !completeNativeAbsolute(repository) ||
		!completeNativeKeys(report, "schema", "status", "commit", "repo", "startedUTC",
			"metadataSeconds", "closingSeconds", "wholeSeconds", "failureCleanupSeconds",
			"sourceMutation", "nativeInvocation", "processes", "metadataCompletedUTC", "sourceFiles",
			"criticalFiles", "sourceCleanBeforeAndAfter", "snapshotSHA256", "completeTrackedSource",
			"metadataProcessCount", "closingProcessCount", "completedUTC") ||
		finalProvenanceString(report, "schema") != "cherri-complete-source-binding-observation/1" ||
		finalProvenanceString(report, "status") != "SOURCE_VERIFIED" ||
		finalProvenanceString(report, "commit") != authority.Source.SHA ||
		finalProvenanceString(report, "repo") != repository ||
		finalProvenanceString(report, "snapshotSHA256") != proof.Snapshot.SHA256 ||
		!finalProvenanceBool(report, "sourceMutation", false) ||
		!finalProvenanceBool(report, "nativeInvocation", false) ||
		!finalProvenanceBool(report, "sourceCleanBeforeAndAfter", true) ||
		!finalProvenanceBool(report, "completeTrackedSource", true) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_OBSERVER_REPORT")
	}
	for key, expected := range map[string]int64{"metadataSeconds": 10, "closingSeconds": 15,
		"wholeSeconds": 120, "failureCleanupSeconds": 2, "metadataProcessCount": 5,
		"closingProcessCount": 4, "sourceFiles": int64(len(authority.Files)),
		"criticalFiles": int64(len(criticalPaths))} {
		n, okay := finalProvenanceNumber(report, key)
		if !okay || n != expected {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_OBSERVER_PROFILE")
		}
	}
	started, e1 := finalProvenanceTime(finalProvenanceString(report, "startedUTC"))
	metadataFinished, e2 := finalProvenanceTime(finalProvenanceString(report, "metadataCompletedUTC"))
	finished, e3 := finalProvenanceTime(finalProvenanceString(report, "completedUTC"))
	if e1 != nil || e2 != nil || e3 != nil || started.Before(lower) || finished.After(upper) ||
		metadataFinished.Before(started) || finished.Before(metadataFinished) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_OBSERVER_TIME")
	}
	commandSpecs := []struct {
		label string
		tail  []string
	}{
		{"identity", []string{"rev-parse", "HEAD", "HEAD^{tree}", "--show-toplevel", "--git-path", "info/grafts", "--git-path", "objects/info/alternates"}},
		{"clean", []string{"status", "--porcelain=v1", "--untracked-files=all"}},
		{"replacements", []string{"for-each-ref", "--format=%(refname)", "refs/replace"}},
		{"index-flags", []string{"ls-files", "-v", "-z"}},
		{"tree", []string{"ls-tree", "-rz", "--full-tree", authority.Source.SHA}},
		{"identity-after", []string{"rev-parse", "HEAD", "HEAD^{tree}"}},
		{"clean-after", []string{"status", "--porcelain=v1", "--untracked-files=all"}},
		{"replacements-after", []string{"for-each-ref", "--format=%(refname)", "refs/replace"}},
		{"index-flags-after", []string{"ls-files", "-v", "-z"}},
	}
	rows := finalProvenanceArray(report, "processes")
	if len(rows) != len(commandSpecs) || len(proof.Commands) != len(commandSpecs) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_NINE_GROUPS")
	}
	processes := map[string]*completeNativeProcessObservation{}
	previousEnd := started
	var metadataDeadline, closingDeadline float64
	for index, spec := range commandSpecs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		row, okay := rows[index].(map[string]any)
		pins, present := proof.Commands[spec.label]
		if !okay || !present ||
			!completeNativeKeys(row, "label", "receipt", "argv", "observation", "process",
				"executionDeadlineMonotonic", "cleanupDeadlineMonotonic", "lastJournalEvent") ||
			finalProvenanceString(row, "label") != spec.label ||
			finalProvenanceString(row, "receipt") != path.Join(spec.label, "process.original.json") ||
			finalProvenanceString(row, "lastJournalEvent") != "finished" ||
			!completeNativeSourceGitArgv(row["argv"], repository, gitExecutable, spec.tail) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_EXACT_GIT_COMMAND")
		}
		record, err := archive.object(pins.Record)
		if err != nil {
			return nil, err
		}
		selected := map[string]any{}
		for key, value := range row {
			if key != "label" && key != "receipt" {
				selected[key] = value
			}
		}
		if !reflect.DeepEqual(record, selected) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_COMMAND_ORIGINAL")
		}
		execution, executionOkay := completeNativeReal(row["executionDeadlineMonotonic"])
		cleanup, cleanupOkay := completeNativeReal(row["cleanupDeadlineMonotonic"])
		if !executionOkay || !cleanupOkay || execution <= 0 || cleanup < execution || cleanup-execution > 2 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_COMMAND_DEADLINES")
		}
		maximum, phaseUpper := int64(10), metadataFinished
		if index < 5 {
			if index == 0 {
				metadataDeadline = execution
			} else if execution != metadataDeadline {
				return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_METADATA_DEADLINE")
			}
		} else {
			maximum, phaseUpper = 15, finished
			if index == 5 {
				closingDeadline = execution
				if closingDeadline < metadataDeadline || previousEnd.After(metadataFinished) {
					return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_CLOSING_DEADLINE")
				}
				previousEnd = metadataFinished
			} else if execution != closingDeadline {
				return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_CLOSING_DEADLINE")
			}
		}
		process, err := completeNativeCapturedProcess(archive, finalProvenanceObject(row, "observation"),
			finalProvenanceObject(row, "process"), pins.Started, pins.Finished, pins.Stdout, pins.Stderr,
			previousEnd, phaseUpper, maximum, 2*1024*1024)
		if err != nil {
			return nil, err
		}
		processes[spec.label] = process
		previousEnd = process.Finished
	}
	for _, label := range []string{"clean", "replacements", "clean-after", "replacements-after"} {
		if len(processes[label].Stdout) != 0 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_GIT_REDIRECTION_OR_DIRTY")
		}
	}
	identity := strings.Split(strings.TrimSuffix(string(processes["identity"].Stdout), "\n"), "\n")
	if len(identity) != 5 || identity[0] != authority.Source.SHA || identity[1] != authority.Source.Tree ||
		identity[2] != repository || identity[3] != ".git/info/grafts" || identity[4] != ".git/objects/info/alternates" ||
		string(processes["identity-after"].Stdout) != authority.Source.SHA+"\n"+authority.Source.Tree+"\n" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_ACTUAL_GIT_IDENTITY")
	}
	if !completeNativeSourceIndex(processes["index-flags"].Stdout, authority) ||
		!bytes.Equal(processes["index-flags"].Stdout, processes["index-flags-after"].Stdout) ||
		!completeNativeSourceTree(processes["tree"].Stdout, authority) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SOURCE_COMPLETE_GIT_INVENTORY")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &completeNativeSourceObservation{snapshot, report, processes, started, finished}, nil
}
