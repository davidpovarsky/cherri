package main

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"reflect"
	"strings"
	"time"
)

// These are the real journals emitted by the pinned 4672474 Go driver. They
// are deliberately not converted into the different Darwin 65148ff schema.
type completeNativeGoCommandSelection struct {
	Argv                 []string                          `json:"argv"`
	CommandSeconds       int64                             `json:"commandSeconds"`
	WholeSeconds         int64                             `json:"wholeSeconds"`
	Name                 string                            `json:"name"`
	Originals            map[string]completeNativeOriginal `json:"originals"`
	SourceSnapshotSchema string                            `json:"sourceSnapshotSchema"`
}
type completeNativeGoProcessObservation struct {
	Process   *completeNativeProcessObservation
	Selection completeNativeGoCommandSelection
	Before    map[string]any
	After     map[string]any
	Record    map[string]any
}

func completeNativeGoAbsent(value any) bool {
	row, okay := value.(map[string]any)
	return okay && completeNativeKeys(row, "kernelGroupExists", "live", "members", "state") &&
		finalProvenanceString(row, "state") == "ABSENT" &&
		finalProvenanceBool(row, "kernelGroupExists", false) && finalProvenanceBool(row, "live", false) &&
		reflect.DeepEqual(row["members"], []any{})
}

func completeNativeGoNonlive(value any, pgid int64) bool {
	if completeNativeGoAbsent(value) {
		return true
	}
	row, okay := value.(map[string]any)
	if !okay || !completeNativeKeys(row, "kernelGroupExists", "live", "members", "state") ||
		finalProvenanceString(row, "state") != "ZOMBIE_ONLY" ||
		!finalProvenanceBool(row, "kernelGroupExists", true) || !finalProvenanceBool(row, "live", false) {
		return false
	}
	members, okay := row["members"].([]any)
	if !okay || len(members) == 0 || len(members) > 20000 {
		return false
	}
	var previous int64
	for _, value := range members {
		member, okay := value.(map[string]any)
		pid, pidOkay := finalProvenanceNumber(member, "pid")
		group, groupOkay := finalProvenanceNumber(member, "pgid")
		sid, sidOkay := finalProvenanceNumber(member, "sid")
		ticks, ticksOkay := finalProvenanceNumber(member, "startTicks")
		state := finalProvenanceString(member, "state")
		if !okay || !completeNativeKeys(member, "pid", "state", "pgid", "sid", "startTicks") ||
			!pidOkay || pid <= 1 || pid > 1<<31-1 || pid <= previous ||
			!groupOkay || group != pgid || !sidOkay || sid != pgid ||
			!ticksOkay || ticks < 0 || state != "Z" && state != "X" {
			return false
		}
		previous = pid
	}
	return true
}

func completeNativeGoSourceFiles(value any, source *completeNativeSourceAuthority) bool {
	rows, okay := value.(map[string]any)
	if !okay || source == nil || len(rows) == 0 || len(rows) != len(source.Files) {
		return false
	}
	for name, wantedValue := range source.Files {
		wanted, wantedOkay := wantedValue.(map[string]any)
		observed, observedOkay := rows[name].(map[string]any)
		size, sizeOkay := finalProvenanceNumber(observed, "bytes")
		wantedSize, wantedSizeOkay := finalProvenanceNumber(wanted, "bytes")
		mode, modeOkay := finalProvenanceNumber(observed, "mode")
		if !wantedOkay || !observedOkay || !completeNativePath(name) ||
			!completeNativeKeys(observed, "bytes", "sha256", "blob", "mode") ||
			!sizeOkay || !wantedSizeOkay || size < 0 || size != wantedSize ||
			finalProvenanceString(observed, "sha256") != finalProvenanceString(wanted, "sha256") ||
			finalProvenanceString(observed, "blob") != finalProvenanceString(wanted, "gitBlob") ||
			!modeOkay || mode < 0 || mode > 07777 {
			return false
		}
		// The authentic hosted Phase admits regular Git blobs only. Its snapshot
		// records stat.S_IMODE, not a Git mode string, and joins executable bits
		// exactly. Preserve that source predicate rather than inventing 0644-only
		// permissions or admitting a symlink as a regular source row.
		var executable int64
		switch finalProvenanceString(wanted, "mode") {
		case "100644":
			executable = 0
		case "100755":
			executable = 0111
		default:
			return false
		}
		if mode&0111 != executable {
			return false
		}
	}
	return true
}

func completeNativeGoProcess(ctx context.Context, archive *completeNativeArchive,
	selection completeNativeGoCommandSelection, source *completeNativeSourceAuthority,
	lower, upper time.Time) (*completeNativeGoProcessObservation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if source == nil || selection.Name == "" || !completeNativePath(selection.Name) ||
		strings.Contains(selection.Name, "/") || len(selection.Name) > 128 ||
		selection.CommandSeconds <= 0 || selection.CommandSeconds > 3600 ||
		selection.WholeSeconds < selection.CommandSeconds || selection.WholeSeconds > 7200 ||
		len(selection.Argv) < 2 || path.Base(selection.Argv[0]) != "go" ||
		!strings.HasPrefix(selection.Argv[0], "/") ||
		!completeNativePath(strings.TrimPrefix(selection.Argv[0], "/")) ||
		selection.SourceSnapshotSchema != "hosted-source-tree-files" ||
		len(selection.Originals) != 6 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_DECLARED_COMMAND")
	}
	for _, arg := range selection.Argv {
		if arg == "" || len(arg) > 8192 || strings.ContainsRune(arg, 0) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ARGV")
		}
	}
	originals := map[string][]byte{}
	objects := map[string]map[string]any{}
	for _, key := range []string{"command", "process", "stdout", "stderr", "sourceBefore", "sourceAfter"} {
		pin, present := selection.Originals[key]
		if !present {
			return nil, fmt.Errorf("COMPLETE_NATIVE_GO_SIX_ORIGINALS")
		}
		body, err := archive.original(pin)
		if err != nil {
			return nil, err
		}
		originals[key] = body
		if key != "stdout" && key != "stderr" {
			if len(body) > 16*1024*1024 {
				return nil, fmt.Errorf("COMPLETE_NATIVE_GO_OBJECT_BOUND")
			}
			object, err := decodeNativeEncodingObject(body)
			if err != nil {
				return nil, err
			}
			objects[key] = object
		}
	}
	start, process := objects["command"], objects["process"]
	if !completeNativeKeys(start, "argv", "cancelled", "commandSeconds", "effectiveCommandSeconds", "error", "exitCode",
		"name", "ownershipVerified", "pgid", "pid", "sid", "startedAt", "status", "timedOut", "wholeOwnerSeconds") ||
		!completeNativeKeys(process, "argv", "cancelSignal", "cancelled", "cleanup", "commandSeconds",
			"effectiveCommandSeconds", "elapsedSeconds", "error", "exitCode", "finishedAt", "groupAtParentExit",
			"name", "ownerElapsedSeconds", "pgid", "pid", "sid", "startedAt", "status", "stderr", "stdout",
			"timedOut", "wholeDeadlineExceeded", "wholeOwnerSeconds") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ACTUAL_467_JOURNAL_SCHEMA")
	}
	argv, okay := completeNativeStringArray(process["argv"])
	if !okay || !reflect.DeepEqual(argv, selection.Argv) || !reflect.DeepEqual(start["argv"], process["argv"]) ||
		finalProvenanceString(process, "name") != selection.Name ||
		finalProvenanceString(start, "status") != "FAILED" || !completeNativeNull(start, "error", "exitCode") ||
		!finalProvenanceBool(start, "ownershipVerified", true) ||
		!finalProvenanceBool(start, "cancelled", false) || !finalProvenanceBool(start, "timedOut", false) ||
		finalProvenanceString(process, "status") != "PASS" ||
		!completeNativeNull(process, "error", "cancelSignal") ||
		!finalProvenanceBool(process, "cancelled", false) ||
		!finalProvenanceBool(process, "timedOut", false) ||
		!finalProvenanceBool(process, "wholeDeadlineExceeded", false) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ORIGINAL_START_AND_TERMINAL")
	}
	for _, key := range []string{"name", "pid", "pgid", "sid", "startedAt", "commandSeconds", "effectiveCommandSeconds", "wholeOwnerSeconds"} {
		if !reflect.DeepEqual(start[key], process[key]) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_GO_START_PROCESS_JOIN_%s", key)
		}
	}
	pid, pidOkay := finalProvenanceNumber(process, "pid")
	pgid, pgidOkay := finalProvenanceNumber(process, "pgid")
	sid, sidOkay := finalProvenanceNumber(process, "sid")
	exit, exitOkay := finalProvenanceNumber(process, "exitCode")
	seconds, secondsOkay := finalProvenanceNumber(process, "commandSeconds")
	whole, wholeOkay := finalProvenanceNumber(process, "wholeOwnerSeconds")
	// tick precedes child_deadline's later monotonic sample; stream hashes are
	// computed after finishedAt, before the final elapsed/owner samples. The
	// original helper guarantees the following inequalities, not an arbitrary
	// 10ms scheduler allowance or equality between UTC and post-hash duration.
	effective, effectiveOkay := completeNativeReal(process["effectiveCommandSeconds"])
	elapsed, elapsedOkay := completeNativeReal(process["elapsedSeconds"])
	ownerElapsed, ownerOkay := completeNativeReal(process["ownerElapsedSeconds"])
	if !pidOkay || !pgidOkay || !sidOkay || pid <= 1 || pid > 1<<31-1 || pid != pgid || pid != sid ||
		!exitOkay || exit != 0 || !secondsOkay || seconds != selection.CommandSeconds ||
		!wholeOkay || whole != selection.WholeSeconds ||
		!effectiveOkay || effective <= 0 || !elapsedOkay || elapsed < 0 ||
		effective > float64(seconds)+elapsed || effective > float64(whole) ||
		!ownerOkay || ownerElapsed < elapsed || ownerElapsed >= float64(whole) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_REAL_PROCESS_GROUP_AND_BUDGET")
	}
	started, e1 := finalProvenanceTime(finalProvenanceString(process, "startedAt"))
	finished, e2 := finalProvenanceTime(finalProvenanceString(process, "finishedAt"))
	if e1 != nil || e2 != nil || upper.Before(lower) || finished.Before(started) ||
		started.Before(lower) || finished.After(upper) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_REAL_PROCESS_INTERVAL")
	}
	cleanup := finalProvenanceObject(process, "cleanup")
	if !completeNativeKeys(cleanup, "after", "before", "errors", "groupSignalAuthorized",
		"noLiveGroupMembers", "parentReaped", "signals") ||
		!completeNativeGoNonlive(process["groupAtParentExit"], pid) ||
		!completeNativeGoNonlive(cleanup["before"], pid) || !completeNativeGoAbsent(cleanup["after"]) ||
		!reflect.DeepEqual(cleanup["errors"], []any{}) ||
		!reflect.DeepEqual(cleanup["signals"], []any{}) ||
		!finalProvenanceBool(cleanup, "groupSignalAuthorized", true) ||
		!finalProvenanceBool(cleanup, "noLiveGroupMembers", true) ||
		!finalProvenanceBool(cleanup, "parentReaped", true) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_REAPED_GROUP_CLOSURE")
	}
	for _, key := range []string{"stdout", "stderr"} {
		body := originals[key]
		row := finalProvenanceObject(process, key)
		n, okay := finalProvenanceNumber(row, "bytes")
		if !completeNativeKeys(row, "bytes", "complete", "sha256") || !okay || n != int64(len(body)) ||
			n > completeNativeMemberLimit || !finalProvenanceBool(row, "complete", true) ||
			finalProvenanceString(row, "sha256") != finalProvenanceDigest(body) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_GO_FULL_%s", key)
		}
	}
	before, after := objects["sourceBefore"], objects["sourceAfter"]
	if !bytes.Equal(originals["sourceBefore"], originals["sourceAfter"]) ||
		!completeNativeKeys(before, "source", "tree", "files") ||
		finalProvenanceString(before, "source") != source.Source.SHA ||
		finalProvenanceString(before, "tree") != source.Source.Tree ||
		!completeNativeGoSourceFiles(before["files"], source) ||
		!reflect.DeepEqual(before, after) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_FULL_SOURCE_ORIGINAL_CLOSURE")
	}
	return &completeNativeGoProcessObservation{
		Process: &completeNativeProcessObservation{PID: pid, Started: started, Finished: finished,
			Stdout: originals["stdout"], Stderr: originals["stderr"]},
		Selection: selection, Before: before, After: after, Record: process,
	}, ctx.Err()
}
