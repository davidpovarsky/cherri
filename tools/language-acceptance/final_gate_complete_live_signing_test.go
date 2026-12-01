package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func completeNativeLiveTestObject(t *testing.T, value any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	out, err := decodeNativeEncodingObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
func completeNativeLiveTestStat(pid, ppid, pgid, sid, ticks int64, state string) string {
	fields := make([]string, 23)
	for i := range fields {
		fields[i] = "0"
	}
	fields[0], fields[1], fields[2], fields[3], fields[19] =
		state, fmt.Sprint(ppid), fmt.Sprint(pgid), fmt.Sprint(sid), fmt.Sprint(ticks)
	return fmt.Sprintf("%d (name with ) spaces) %s\n", pid, strings.Join(fields, " "))
}
func completeNativeLiveTestSnapshot(pid, ppid, ticks int64, exe string, argv []string) map[string]any {
	identity := map[string]any{"path": exe, "device": 2049, "inode": 30000 + pid,
		"bytes": 1024, "mode": 0755, "mtimeNs": int64(1764000000000000000)}
	return map[string]any{"pid": pid,
		"statBefore":       completeNativeLiveTestStat(pid, ppid, 100, 100, ticks, "R"),
		"statAfter":        completeNativeLiveTestStat(pid, ppid, 100, 100, ticks, "S"),
		"cmdlineBase64":    base64.StdEncoding.EncodeToString([]byte(strings.Join(argv, "\x00") + "\x00")),
		"executableBefore": identity, "executableAfter": identity}
}

type completeNativeLiveTestFixture struct {
	original, start, result map[string]any
	process                 *completeNativeProcessObservation
	argv                    []string
	nonce, source           string
	lower, upper            time.Time
}

func completeNativeLiveTestFixtureNew(t *testing.T) *completeNativeLiveTestFixture {
	t.Helper()
	base := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	at := func(n int) string { return base.Add(time.Duration(n) * time.Second).Format(time.RFC3339Nano) }
	argv := []string{"/opt/go1.24.13/bin/go", "test", "-json", "-count=1", "-timeout=18m",
		"-run", completeNativeLiveSelector, "."}
	start := map[string]any{"argv": argv, "name": "001-live-signing", "pid": 100, "pgid": 100, "sid": 100,
		"startedAt": at(1), "commandSeconds": 1200, "wholeOwnerSeconds": 1500, "effectiveCommandSeconds": 1200.0,
		"status": "FAILED", "timedOut": false, "cancelled": false, "error": nil, "exitCode": nil,
		"ownershipVerified": true}
	journal := map[string]any{}
	for k, v := range start {
		if k != "ownershipVerified" {
			journal[k] = v
		}
	}
	root := completeNativeLiveTestSnapshot(100, 90, 1000, argv[0], argv)
	middle := completeNativeLiveTestSnapshot(150, 100, 1001, "/opt/go1.24.13/pkg/tool/linux_amd64/test2json",
		[]string{"/opt/go1.24.13/pkg/tool/linux_amd64/test2json", "-t", "-p", "github.com/electrikmilk/cherri"})
	child := completeNativeLiveTestSnapshot(201, 150, 1002, "/tmp/go-build123/b001/cherri.test",
		[]string{"/tmp/go-build123/b001/cherri.test", "-test.run=" + completeNativeLiveSelector})
	liveFD := map[string]any{"events": 0, "fdinfo": "pos:\t0\nflags:\t02000002\nmnt_id:\t5\nino:\t90\nPid:\t201\nNSpid:\t201\n"}
	original := map[string]any{"schema": "cherri-live-signing-test-ancestry/1",
		"attemptNonce": strings.Repeat("a", 32), "compilerSource": strings.Repeat("b", 40),
		"observerPID": 90, "bootId": "01234567-89ab-cdef-0123-456789abcdef", "clockTicks": 100,
		"createdUTC": at(0), "driver": map[string]any{"journal": journal, "snapshot": root,
			"observedUTC": at(2), "observedMonotonicNs": 2000000000},
		"samples": []any{
			map[string]any{"observedUTC": at(3), "observedMonotonicNs": 3000000000,
				"chain": []any{root, middle, child}, "pidfd": liveFD},
			map[string]any{"observedUTC": at(4), "observedMonotonicNs": 4000000000,
				"chain": []any{root, middle, child}, "pidfd": liveFD}},
		"exit": map[string]any{"observedUTC": at(12), "observedMonotonicNs": 12000000000,
			"pidfd": map[string]any{"events": 17, "fdinfo": "pos:\t0\nflags:\t02000002\nmnt_id:\t5\nino:\t90\nPid:\t-1\nNSpid:\t-1\n"}},
		"limits": map[string]any{"members": 512, "chain": 16, "samples": 2, "statBytes": 16384,
			"cmdlineBytes": 65536, "fdinfoBytes": 16384, "originalBytes": 1048576},
		"nativeExecuted": false, "formalAcceptance": false}
	return &completeNativeLiveTestFixture{
		original: completeNativeLiveTestObject(t, original), start: completeNativeLiveTestObject(t, start),
		result:  completeNativeLiveTestObject(t, map[string]any{"startedUTC": at(0), "finishedUTC": at(13)}),
		process: &completeNativeProcessObservation{PID: 100, Started: base.Add(time.Second), Finished: base.Add(10 * time.Second)},
		argv:    argv, nonce: strings.Repeat("a", 32), source: strings.Repeat("b", 40), lower: base, upper: base.Add(20 * time.Second)}
}
func (f *completeNativeLiveTestFixture) observe() (int64, error) {
	return completeNativeLiveAncestry(f.original, f.start, f.result, f.process, f.argv,
		f.nonce, f.source, f.lower, f.upper)
}
func (f *completeNativeLiveTestFixture) sample(index int) map[string]any {
	return f.original["samples"].([]any)[index].(map[string]any)
}
func (f *completeNativeLiveTestFixture) node(sample, index int) map[string]any {
	return f.sample(sample)["chain"].([]any)[index].(map[string]any)
}
func completeNativeLiveTestNumbers(t *testing.T, value map[string]any) map[string]any {
	return completeNativeLiveTestObject(t, value)
}

// Pure synthetic controls. These create no subprocess, inspect no real procfs,
// make no signing request and grant no runtime or signing acceptance.
func TestFinalCompleteLiveSigningKernelAncestry(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*completeNativeLiveTestFixture)
		code   string
	}{
		{"complete_two_samples_and_reaped_pidfd", func(f *completeNativeLiveTestFixture) {}, ""},
		{"go124_original_injected_flags", func(f *completeNativeLiveTestFixture) {
			for i := 0; i < 2; i++ {
				f.node(i, 2)["cmdlineBase64"] = base64.StdEncoding.EncodeToString([]byte(strings.Join([]string{
					"/tmp/go-build123/b001/cherri.test", "-test.paniconexit0", "-test.v=test2json",
					"-test.count=1", "-test.timeout=18m0s", "-test.run=" + completeNativeLiveSelector}, "\x00") + "\x00"))
			}
		}, ""},
		{"exit_observed_during_owner_finalization", func(f *completeNativeLiveTestFixture) {
			f.original["exit"].(map[string]any)["observedUTC"] = f.process.Finished.Add(time.Second).Format(time.RFC3339Nano)
		}, ""},
		{"nonce_not_payload_authority", func(f *completeNativeLiveTestFixture) { f.original["attemptNonce"] = strings.Repeat("c", 32) }, "ANCESTRY_SCHEMA"},
		{"source_not_payload_authority", func(f *completeNativeLiveTestFixture) { f.original["compilerSource"] = strings.Repeat("c", 40) }, "ANCESTRY_SCHEMA"},
		{"no_native_credit", func(f *completeNativeLiveTestFixture) { f.original["nativeExecuted"] = true }, "ANCESTRY_SCHEMA"},
		{"no_formal_credit", func(f *completeNativeLiveTestFixture) { f.original["formalAcceptance"] = true }, "ANCESTRY_SCHEMA"},
		{"kernel_namespace_missing", func(f *completeNativeLiveTestFixture) { f.original["bootId"] = "" }, "KERNEL_AUTHORITY"},
		{"original_limits_preserved", func(f *completeNativeLiveTestFixture) { f.original["limits"].(map[string]any)["chain"] = 17 }, "KERNEL_AUTHORITY"},
		{"owner_outside_provider", func(f *completeNativeLiveTestFixture) {
			f.result["finishedUTC"] = f.upper.Add(time.Second).Format(time.RFC3339Nano)
		}, "OWNER_INTERVAL"},
		{"owner_closes_before_driver", func(f *completeNativeLiveTestFixture) {
			f.result["finishedUTC"] = f.process.Finished.Add(-time.Second).Format(time.RFC3339Nano)
		}, "OWNER_INTERVAL"},
		{"started_journal_mutated", func(f *completeNativeLiveTestFixture) {
			f.original["driver"].(map[string]any)["journal"].(map[string]any)["pid"] = 101
		}, "ACTUAL_STARTED_JOURNAL"},
		{"real_go_driver_pid", func(f *completeNativeLiveTestFixture) { f.process.PID = 101 }, "REAL_GO_DRIVER"},
		{"real_observer_parent", func(f *completeNativeLiveTestFixture) { f.original["observerPID"] = 91 }, "REAL_GO_DRIVER"},
		{"driver_not_payload_command", func(f *completeNativeLiveTestFixture) { f.argv[4] = "-timeout=19m" }, "REAL_GO_DRIVER"},
		{"both_live_samples_required", func(f *completeNativeLiveTestFixture) { f.original["samples"] = f.original["samples"].([]any)[:1] }, "TWO_KERNEL_SAMPLES"},
		{"distinct_monotonic_samples", func(f *completeNativeLiveTestFixture) {
			f.sample(1)["observedMonotonicNs"] = f.sample(0)["observedMonotonicNs"]
		}, "SAMPLE_INTERVAL_OR_CHAIN"},
		{"sample_before_driver", func(f *completeNativeLiveTestFixture) {
			f.sample(0)["observedUTC"] = f.process.Started.Format(time.RFC3339Nano)
		}, "SAMPLE_INTERVAL_OR_CHAIN"},
		{"sample_after_driver_exit", func(f *completeNativeLiveTestFixture) {
			f.sample(1)["observedUTC"] = f.process.Finished.Add(time.Second).Format(time.RFC3339Nano)
		}, "SAMPLE_INTERVAL_OR_CHAIN"},
		{"missing_parent_chain", func(f *completeNativeLiveTestFixture) { f.sample(0)["chain"] = []any{f.node(0, 2)} }, "SAMPLE_INTERVAL_OR_CHAIN"},
		{"unobserved_parent_gap", func(f *completeNativeLiveTestFixture) { f.sample(0)["chain"] = []any{f.node(0, 0), f.node(0, 2)} }, "PARENT_LINK"},
		{"private_pgid_required", func(f *completeNativeLiveTestFixture) {
			n := f.node(0, 2)
			n["statBefore"] = completeNativeLiveTestStat(201, 150, 999, 100, 1002, "R")
			n["statAfter"] = n["statBefore"]
		}, "PARENT_CHAIN_IDENTITY"},
		{"private_sid_required", func(f *completeNativeLiveTestFixture) {
			n := f.node(0, 2)
			n["statBefore"] = completeNativeLiveTestStat(201, 150, 100, 999, 1002, "R")
			n["statAfter"] = n["statBefore"]
		}, "PARENT_CHAIN_IDENTITY"},
		{"parent_start_order", func(f *completeNativeLiveTestFixture) {
			n := f.node(0, 2)
			n["statBefore"] = completeNativeLiveTestStat(201, 150, 100, 100, 999, "R")
			n["statAfter"] = n["statBefore"]
		}, "PARENT_LINK"},
		{"reparented_second_sample", func(f *completeNativeLiveTestFixture) {
			n := f.node(1, 2)
			n["statBefore"] = completeNativeLiveTestStat(201, 100, 100, 100, 1002, "R")
			n["statAfter"] = n["statBefore"]
		}, "PARENT_LINK"},
		{"pid_reused_between_samples", func(f *completeNativeLiveTestFixture) {
			n := f.node(1, 2)
			n["statBefore"] = completeNativeLiveTestStat(201, 150, 100, 100, 1003, "R")
			n["statAfter"] = n["statBefore"]
		}, "PID_REUSE_OR_REPARENT"},
		{"pid_reused_during_snapshot", func(f *completeNativeLiveTestFixture) {
			f.node(0, 2)["statAfter"] = completeNativeLiveTestStat(201, 150, 100, 100, 1003, "R")
		}, "PARENT_CHAIN_IDENTITY"},
		{"zombie_is_not_live_sample", func(f *completeNativeLiveTestFixture) {
			n := f.node(0, 2)
			n["statBefore"] = completeNativeLiveTestStat(201, 150, 100, 100, 1002, "Z")
			n["statAfter"] = n["statBefore"]
		}, "PARENT_CHAIN_IDENTITY"},
		{"test2json_is_not_test_binary", func(f *completeNativeLiveTestFixture) {
			n := f.node(0, 2)
			for _, k := range []string{"executableBefore", "executableAfter"} {
				n[k].(map[string]any)["path"] = "/opt/go/bin/go"
			}
		}, "ACTUAL_TEST_COMMAND"},
		{"wrong_test_selector", func(f *completeNativeLiveTestFixture) {
			f.node(0, 2)["cmdlineBase64"] = base64.StdEncoding.EncodeToString([]byte("cherri.test\x00-test.run=Other\x00"))
		}, "ACTUAL_TEST_COMMAND"},
		{"selector_duplicate_rejected", func(f *completeNativeLiveTestFixture) {
			f.node(0, 2)["cmdlineBase64"] = base64.StdEncoding.EncodeToString([]byte("cherri.test\x00-test.run=" + completeNativeLiveSelector + "\x00-test.run=" + completeNativeLiveSelector + "\x00"))
		}, "ACTUAL_TEST_COMMAND"},
		{"test_executable_replaced", func(f *completeNativeLiveTestFixture) {
			f.node(1, 2)["executableBefore"].(map[string]any)["inode"] = 777
			f.node(1, 2)["executableAfter"].(map[string]any)["inode"] = 777
		}, "PID_REUSE_OR_REPARENT"},
		{"live_pidfd_already_exited", func(f *completeNativeLiveTestFixture) { f.sample(0)["pidfd"].(map[string]any)["events"] = 1 }, "PIDFD_EVENT"},
		{"live_pidfd_wrong_pid", func(f *completeNativeLiveTestFixture) {
			f.sample(0)["pidfd"].(map[string]any)["fdinfo"] = "Pid:\t202\n"
		}, "PIDFD_IDENTITY"},
		{"pidfd_duplicate_identity", func(f *completeNativeLiveTestFixture) {
			f.sample(0)["pidfd"].(map[string]any)["fdinfo"] = "Pid:\t201\nPid:\t201\n"
		}, "PIDFD_DUPLICATE"},
		{"real_exit_event_required", func(f *completeNativeLiveTestFixture) {
			f.original["exit"].(map[string]any)["pidfd"].(map[string]any)["events"] = 0
		}, "PIDFD_EVENT"},
		{"exit_error_not_exit", func(f *completeNativeLiveTestFixture) {
			f.original["exit"].(map[string]any)["pidfd"].(map[string]any)["events"] = 8
		}, "PIDFD_EVENT"},
		{"exit_wrong_kernel_pid", func(f *completeNativeLiveTestFixture) {
			f.original["exit"].(map[string]any)["pidfd"].(map[string]any)["fdinfo"] = "Pid:\t202\n"
		}, "PIDFD_IDENTITY"},
		{"exit_before_last_sample", func(f *completeNativeLiveTestFixture) {
			f.original["exit"].(map[string]any)["observedMonotonicNs"] = f.sample(1)["observedMonotonicNs"]
		}, "EXIT_INTERVAL"},
		{"exit_after_owner_closed", func(f *completeNativeLiveTestFixture) {
			f.original["exit"].(map[string]any)["observedUTC"] = f.upper.Format(time.RFC3339Nano)
		}, "EXIT_INTERVAL"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := completeNativeLiveTestFixtureNew(t)
			tc.mutate(f)
			f.original = completeNativeLiveTestObject(t, f.original)
			f.start = completeNativeLiveTestObject(t, f.start)
			f.result = completeNativeLiveTestObject(t, f.result)
			pid, err := f.observe()
			if tc.code == "" {
				if err != nil || pid != 201 {
					t.Fatalf("pid=%d err=%v", pid, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "COMPLETE_NATIVE_LIVE_"+tc.code) {
				t.Fatalf("expected causal %s, pid=%d err=%v", tc.code, pid, err)
			}
		})
	}
}

func TestFinalCompleteLiveSigningCallsite(t *testing.T) {
	name := "Live BRG26 original signing producer"
	command := "/usr/bin/python3 -I -B tools/ci/native_complete/live_signing_driver.py --plan tools/ci/native_complete/live_signing_plan.json"
	base := "name: Original live producer\njobs:\n  live:\n    runs-on: ubuntu-24.04\n    steps:\n      - name: " + name + "\n        shell: bash\n        run: " + command + "\n      - name: Retain originals\n        uses: actions/upload-artifact@reviewed-pin\n"
	cases := []struct {
		name     string
		raw      string
		selected string
		okay     bool
	}{
		{"exact_selected_source_invocation", base, name, true},
		{"other_provider_step", base, "Unrelated", false},
		{"driver_not_invoked", strings.Replace(base, command, "true", 1), name, false},
		{"different_plan", strings.Replace(base, "--plan tools/ci/native_complete/live_signing_plan.json", "--plan another.json", 1), name, false},
		{"shell_command_append", strings.Replace(base, command, command+"; true", 1), name, false},
		{"different_shell", strings.Replace(base, "shell: bash", "shell: python", 1), name, false},
		{"continue_on_error", strings.Replace(base, "      - name: Retain originals", "        continue-on-error: true\n      - name: Retain originals", 1), name, false},
		{"two_calls", base + base, name, false},
		{"comment_not_call", strings.Replace(base, "      - name: "+name, "      # - name: "+name, 1), name, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := completeNativeLiveWorkflowStep([]byte(tc.raw), tc.selected)
			if (err == nil) != tc.okay {
				t.Fatalf("okay=%v err=%v", tc.okay, err)
			}
		})
	}
}
func TestFinalCompleteLiveSigningArtifactJoin(t *testing.T) {
	body := []byte("{\"original\":true}\n")
	pin := finalProvenanceFile{Bytes: int64(len(body)), SHA256: finalProvenanceDigest(body)}
	for _, fault := range []string{"none", "provider_bytes", "native_bytes", "selected_digest", "other_prefix"} {
		t.Run(fault, func(t *testing.T) {
			a := &completeNativeArchive{Members: map[string]finalProvenanceFile{"live/ancestry.original.json": pin},
				Bytes: map[string][]byte{"live/ancestry.original.json": append([]byte{}, body...)}}
			b := &completeNativeArchive{Members: map[string]finalProvenanceFile{"native/ancestry.json": pin},
				Bytes: map[string][]byte{"native/ancestry.json": append([]byte{}, body...)}}
			selected := completeNativeOriginal{"native/ancestry.json", pin.Bytes, pin.SHA256}
			prefix := "live"
			switch fault {
			case "provider_bytes":
				a.Bytes["live/ancestry.original.json"][0] = '['
			case "native_bytes":
				b.Bytes["native/ancestry.json"][0] = '['
			case "selected_digest":
				selected.SHA256 = strings.Repeat("0", 64)
			case "other_prefix":
				prefix = "other"
			}
			actual, err := completeNativeLiveArtifactJoin(b, a, prefix, "ancestry.original.json", selected)
			if fault == "none" {
				if err != nil || !reflect.DeepEqual(actual, body) {
					t.Fatal(err)
				}
			}
			if fault != "none" && err == nil {
				t.Fatal("rebound original accepted")
			}
		})
	}
}

func TestFinalCompleteLiveSigningLinuxPaths(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		okay       bool
	}{
		{"linux_go", "/opt/go1.24.13/bin/go", true},
		{"linux_test", "/tmp/go-build123/b001/cherri.test", true},
		{"hosted_go", "/opt/hostedtoolcache/go/1.24.13/x64/bin/go", true},
		{"relative", "tmp/cherri.test", false},
		{"parent_traversal", "/tmp/../cherri.test", false},
		{"double_slash", "//tmp/cherri.test", false},
		{"trailing_slash", "/tmp/cherri.test/", false},
		{"control", "/tmp/cherri.test\n", false},
		{"windows", "C:\\tmp\\cherri.test", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := completeNativeLiveAbsolute(tc.path); got != tc.okay {
				t.Fatalf("path=%q got=%v", tc.path, got)
			}
		})
	}
}
