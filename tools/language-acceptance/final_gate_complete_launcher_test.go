package main

import (
	"bytes"
	"context"
	"encoding/json"
	"sort"
	"strings"
	"testing"
)

// This is the exact reviewed template, retained as inert parser fixture bytes.
// No Python, provider, source process, signing or runtime executes in these tests.
const completeNativeTestLaunchTemplate = "\"\"\"Pinned single-process Sentinel entry for the local complete-cohort owner.\n\nReplace only SELECTION_JSON's None literal with one canonical JSON string.\nThe full resulting source is the provider request.content original. No file is\ncreated, no child is spawned and no credential is read in this preflight.\nThe exec replacement and outer owner share the provider's original whole cap.\n\"\"\"\nfrom __future__ import annotations\nimport hashlib\nimport json\nimport math\nimport os\nimport pwd\nfrom pathlib import Path\nimport re\nimport signal\nimport stat\nimport sys\nimport time\n\nSELECTION_JSON = None\nSCHEMA = \"cherri-native-complete-sentinel-launch-selection/1\"\nPREFLIGHT_SECONDS = 10\nWHOLE_SECONDS = {\"case\": 1240, \"dedicated53\": 1240, \"build\": 820}\nKEYS = {\"schema\", \"kind\", \"hostId\", \"linkId\", \"providerTimeoutSeconds\",\n        \"sourceCommitSha\", \"runId\", \"runNonce\", \"invocationPlanFile\",\n        \"outerSource\", \"pythonExecutable\"}\nPIN_KEYS = {\"path\", \"bytes\", \"sha256\"}\nHOST = \"host_4b47bdb65d00e49d\"\nLINK = \"link_6b05f2866b80819186b74f8c85154eac\"\n\n\ndef require(value, code):\n    if not value: raise ValueError(code)\n\n\ndef strict_json(raw):\n    def pairs(rows):\n        result = {}\n        for key, value in rows:\n            require(key not in result, \"DUPLICATE_LAUNCH_KEY\")\n            result[key] = value\n        return result\n    def constant(value): raise ValueError(\"NONFINITE_LAUNCH_JSON\")\n    return json.loads(raw, object_pairs_hook=pairs, parse_constant=constant)\n\n\ndef selection(raw):\n    require(type(raw) is str and len(raw.encode()) <= 16384, \"BOUND_LAUNCH_SELECTION\")\n    value = strict_json(raw)\n    require(type(value) is dict and set(value) == KEYS and value[\"schema\"] == SCHEMA,\n            \"EXACT_LAUNCH_SELECTION\")\n    require(value[\"kind\"] in WHOLE_SECONDS and\n            type(value[\"providerTimeoutSeconds\"]) is int and\n            value[\"providerTimeoutSeconds\"] == WHOLE_SECONDS[value[\"kind\"]] and\n            value[\"hostId\"] == HOST and value[\"linkId\"] == LINK, \"BOUND_PROVIDER_ROUTE\")\n    for field, pattern in ((\"sourceCommitSha\", \"[0-9a-f]{40}\"),\n                           (\"runId\", \"[A-Za-z0-9_-]{1,64}\"), (\"runNonce\", \"[0-9a-f]{32}\")):\n        require(type(value[field]) is str and re.fullmatch(pattern, value[field]), \"BOUND_LAUNCH_CONTEXT\")\n    require(value[\"runNonce\"] != \"0\"*32, \"FRESH_LAUNCH_NONCE\")\n    require(raw == json.dumps(value, ensure_ascii=True, allow_nan=False, sort_keys=True,\n                              separators=(\",\", \":\")), \"CANONICAL_LAUNCH_SELECTION\")\n    return value\n\n\ndef file_identity(st):\n    return (st.st_dev, st.st_ino, st.st_mode, st.st_size, st.st_mtime_ns, st.st_ctime_ns)\n\n\ndef pinned(pin, limit, keep=False, allow_symlink=False):\n    require(type(pin) is dict and set(pin) == PIN_KEYS and\n            type(pin[\"path\"]) is str and \"\\0\" not in pin[\"path\"] and\n            \"\\n\" not in pin[\"path\"], \"EXACT_LAUNCH_PIN\")\n    path = Path(pin[\"path\"])\n    require(path.is_absolute() and \"..\" not in path.parts and\n            (allow_symlink or not path.is_symlink()), \"LAUNCH_PIN_PATH\")\n    require(type(pin[\"bytes\"]) is int and 0 < pin[\"bytes\"] <= limit and\n            type(pin[\"sha256\"]) is str and re.fullmatch(\"[0-9a-f]{64}\", pin[\"sha256\"]),\n            \"LAUNCH_PIN_BOUNDS\")\n    with path.open(\"rb\") as stream:\n        before = os.fstat(stream.fileno())\n        require(stat.S_ISREG(before.st_mode) and before.st_size == pin[\"bytes\"], \"LAUNCH_REGULAR_PIN\")\n        digest, size, pieces = hashlib.sha256(), 0, []\n        while True:\n            block = stream.read(1024*1024)\n            if not block: break\n            size += len(block); require(size <= limit, \"LAUNCH_PIN_READ_BOUND\")\n            digest.update(block)\n            if keep: pieces.append(block)\n        require(file_identity(os.fstat(stream.fileno())) == file_identity(before), \"LAUNCH_PIN_READ_CHANGED\")\n    require(size == pin[\"bytes\"] and digest.hexdigest() == pin[\"sha256\"] and\n            file_identity(path.stat()) == file_identity(before), \"LAUNCH_PIN_CHANGED\")\n    return b\"\".join(pieces) if keep else None, file_identity(before)\n\n\ndef drop_to_mac_owner():\n    \"\"\"Use the existing ordinary Mac account, including its real home context.\"\"\"\n    require(sys.platform == \"darwin\", \"ACTUAL_MAC_PLATFORM\")\n    account = pwd.getpwnam(\"m1\")\n    require((account.pw_uid, account.pw_gid, account.pw_dir) == (501, 20, \"/Users/m1\"),\n            \"EXACT_EXISTING_MAC_ACCOUNT\")\n    require(os.getuid() == os.geteuid() and os.geteuid() in (0, 501), \"AUTHORIZED_LAUNCH_IDENTITY\")\n    if os.geteuid() == 0:\n        os.initgroups(\"m1\", 20)\n        os.setgid(20)\n        os.setuid(501)\n    require((os.getuid(), os.geteuid(), os.getgid(), os.getegid()) == (501, 501, 20, 20),\n            \"ACTUAL_MAC_OWNER\")\n    os.environ[\"HOME\"] = account.pw_dir\n    os.environ[\"USER\"] = os.environ[\"LOGNAME\"] = \"m1\"\n\n\ndef launch(raw=SELECTION_JSON):\n    require(signal.getitimer(signal.ITIMER_REAL) == (0., 0.), \"NO_FOREIGN_LAUNCH_TIMER\")\n    started = time.clock_gettime(time.CLOCK_MONOTONIC)\n    old = signal.getsignal(signal.SIGALRM)\n    def interrupted(sig, frame): raise TimeoutError(\"LAUNCH_PREFLIGHT_DEADLINE\")\n    signal.signal(signal.SIGALRM, interrupted)\n    signal.setitimer(signal.ITIMER_REAL, PREFLIGHT_SECONDS)\n    try:\n        value = selection(raw)\n        drop_to_mac_owner()\n        plan_raw, plan_stat = pinned(value[\"invocationPlanFile\"], 4*1024**2, keep=True)\n        _, outer_stat = pinned(value[\"outerSource\"], 2*1024**2)\n        _, python_stat = pinned(value[\"pythonExecutable\"], 64*1024**2, allow_symlink=True)\n        plan = strict_json(plan_raw)\n        require(type(plan) is dict and plan.get(\"schema\") == \"cherri-native-complete-invocation-plan/1\" and\n                plan.get(\"kind\") == value[\"kind\"] and\n                all(plan.get(k) == value[k] for k in (\"sourceCommitSha\", \"runId\", \"runNonce\", \"pythonExecutable\")),\n                \"LAUNCH_PLAN_CONTEXT\")\n        repo = Path(plan[\"repo\"])\n        require(repo.is_absolute() and str(repo).startswith(\"/Users/m1/\") and\n                \"..\" not in repo.parts and not repo.is_symlink() and\n                Path(value[\"outerSource\"][\"path\"]) == repo / \"tools/shortcuts-simulator-qa/native_complete_case_job.py\" and\n                value[\"invocationPlanFile\"][\"path\"].startswith(\"/Users/m1/\"),\n                \"BOUND_OUTER_AND_PLAN_PATHS\")\n        python = value[\"pythonExecutable\"][\"path\"]\n        require(python.startswith(\"/opt/homebrew/\") and os.access(python, os.X_OK), \"ACTUAL_PINNED_HOMEBREW_PYTHON\")\n        require(all(file_identity(Path(pin[\"path\"]).stat()) == before for pin, before in (\n                    (value[\"invocationPlanFile\"], plan_stat), (value[\"outerSource\"], outer_stat),\n                    (value[\"pythonExecutable\"], python_stat))), \"LAUNCH_FINAL_INPUT_IDENTITIES\")\n        require(math.isfinite(started) and 0 <= time.clock_gettime(time.CLOCK_MONOTONIC)-started < PREFLIGHT_SECONDS,\n                \"LAUNCH_PREFLIGHT_AVAILABLE\")\n        argv = [python, \"-B\", value[\"outerSource\"][\"path\"], \"--plan\", value[\"invocationPlanFile\"][\"path\"],\n                \"--launcher-started-monotonic\", repr(started)]\n        signal.setitimer(signal.ITIMER_REAL, 0)\n        os.execv(python, argv)\n        raise AssertionError(\"EXEC_RETURNED\")\n    finally:\n        signal.setitimer(signal.ITIMER_REAL, 0)\n        signal.signal(signal.SIGALRM, old)\n\n\nif __name__ == \"__main__\":\n    launch()\n"

func completeNativeTestBoundInvocation(t *testing.T, kind, fault string) (*completeNativeArchive, *completeNativeSourceAuthority, completeNativeBoundSelection) {
	t.Helper()
	baseKind := kind
	if kind == "dedicated53" {
		baseKind = "case"
	}
	previous, selection := completeNativeTestCustody(t, baseKind, "")
	bodies := map[string][]byte{}
	for name, pin := range previous.Members {
		body, err := previous.original(completeNativeOriginal{name, pin.Bytes, pin.SHA256})
		if err != nil {
			t.Fatal(err)
		}
		bodies[name] = body
	}
	add := func(name string, raw []byte) completeNativeOriginal {
		bodies[name] = append([]byte(nil), raw...)
		return completeNativeOriginal{name, int64(len(raw)), finalProvenanceDigest(raw)}
	}
	object := func(pin completeNativeOriginal) map[string]any {
		v, err := decodeNativeEncodingObject(bodies[pin.Path])
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	desc := func(pin completeNativeOriginal, name string) map[string]any {
		return map[string]any{"path": name, "bytes": pin.Bytes, "sha256": pin.SHA256}
	}
	plan, result := object(selection.InvocationPlan), object(selection.InvocationResult)
	selection.Kind = kind
	plan["kind"], result["kind"] = kind, kind
	ownerName := "native_complete_cohort_owner.py"
	if kind == "build" {
		ownerName = "native_complete_harness_build.py"
	} else if kind == "dedicated53" {
		ownerName = "native_dedicated53_case_owner.py"
	}
	repo := finalProvenanceString(plan, "repo")
	ownerPath := repo + "/tools/shortcuts-simulator-qa/" + ownerName
	finalProvenanceObject(plan, "ownerSource")["path"] = ownerPath
	result["ownerSource"] = plan["ownerSource"]
	argv := result["argv"].([]any)
	argv[2] = ownerPath
	selection.InvocationPlan = add(selection.InvocationPlan.Path, completeNativeTestJSON(t, plan))
	selection.InvocationResult = add(selection.InvocationResult.Path, completeNativeTestJSON(t, result))
	selection.InvocationMembers["invocation-plan.original.json"] = selection.InvocationPlan
	selection.InvocationMembers["result.original.json"] = selection.InvocationResult
	selected := completeNativeBoundSelection{
		Custody:            selection,
		LauncherTemplate:   add("source/native_complete_sentinel_launcher.py", []byte(completeNativeTestLaunchTemplate)),
		InvocationPlanPath: "/Users/m1/test-only-plans/invocation.original.json",
	}
	if fault == "unreviewed_template" {
		selected.LauncherTemplate = add(selected.LauncherTemplate.Path, append([]byte(completeNativeTestLaunchTemplate), []byte("\n# unreviewed synthetic change\n")...))
	}
	sourceRows := map[string]any{}
	for _, entry := range []struct {
		name string
		pin  completeNativeOriginal
	}{
		{"native_complete_sentinel_launcher.py", selected.LauncherTemplate},
		{"native_complete_case_job.py", selection.OuterSource},
		{ownerName, selection.Inputs["ownerSource"]},
		{"project_prerequisite_observation.py", selection.Inputs["helperSource"]},
	} {
		body := bodies[entry.pin.Path]
		sourceRows["tools/shortcuts-simulator-qa/"+entry.name] = map[string]any{
			"mode": "100644", "gitBlob": githubObjectSHA("blob", body),
			"bytes": len(body), "sha256": finalProvenanceDigest(body),
		}
	}
	// This fixture targets the invocation seam. Full independent provider-tree
	// authority parsing is covered separately; this object is explicitly synthetic.
	rowObject, err := decodeNativeEncodingObject(completeNativeTestJSON(t, sourceRows))
	if err != nil {
		t.Fatal(err)
	}
	authority := &completeNativeSourceAuthority{
		Source: finalProvenanceSource{Repository: "davidpovarsky/cherri", SHA: selection.SourceCommitSHA, Tree: strings.Repeat("b", 40)},
		Files:  rowObject,
	}
	ownerRow := finalProvenanceObject(rowObject, "tools/shortcuts-simulator-qa/"+ownerName)
	switch fault {
	case "authority_source":
		authority.Source.SHA = strings.Repeat("d", 40)
	case "source_missing":
		delete(rowObject, "tools/shortcuts-simulator-qa/"+ownerName)
	case "source_bytes":
		ownerRow["bytes"] = json.Number("1")
	case "source_digest":
		ownerRow["sha256"] = strings.Repeat("d", 64)
	case "source_blob":
		ownerRow["gitBlob"] = strings.Repeat("d", 40)
	case "source_symlink":
		ownerRow["mode"] = "120000"
	}
	python := finalProvenanceObject(plan, "pythonExecutable")
	binding := map[string]any{
		"schema": "cherri-native-complete-sentinel-launch-selection/1",
		"kind":   kind, "hostId": selection.HostID, "linkId": selection.LinkID,
		"providerTimeoutSeconds": selection.ToolTimeoutSeconds,
		"sourceCommitSha":        selection.SourceCommitSHA, "runId": selection.RunID, "runNonce": selection.RunNonce,
		"invocationPlanFile": desc(selection.InvocationPlan, selected.InvocationPlanPath),
		"outerSource":        desc(selection.OuterSource, repo+"/tools/shortcuts-simulator-qa/native_complete_case_job.py"),
		"pythonExecutable":   desc(selection.Inputs["pythonExecutable"], finalProvenanceString(python, "path")),
	}
	switch fault {
	case "binding_host":
		binding["hostId"] = "host_0000000000000000"
	case "binding_link":
		binding["linkId"] = "link_" + strings.Repeat("0", 32)
	case "binding_kind":
		binding["kind"] = "build"
	case "binding_timeout":
		binding["providerTimeoutSeconds"] = 1300
	case "binding_source":
		binding["sourceCommitSha"] = strings.Repeat("c", 40)
	case "binding_run":
		binding["runId"] = "unselected-run"
	case "binding_nonce":
		binding["runNonce"] = strings.Repeat("2", 32)
	case "binding_plan_path":
		binding["invocationPlanFile"].(map[string]any)["path"] = "/Users/m1/foreign-plan.json"
	case "binding_plan_digest":
		binding["invocationPlanFile"].(map[string]any)["sha256"] = strings.Repeat("c", 64)
	case "binding_outer_path":
		binding["outerSource"].(map[string]any)["path"] = "/Users/m1/foreign-outer.py"
	case "binding_python_path":
		binding["pythonExecutable"].(map[string]any)["path"] = "/opt/homebrew/unselected-python"
	case "binding_extra":
		binding["unreviewed"] = true
	}
	// All fixture values are ASCII without HTML characters. Standard JSON
	// marshaling is an independent construction from the production ASCII encoder.
	canonical, err := json.Marshal(binding)
	if err != nil {
		t.Fatal(err)
	}
	if fault == "binding_noncanonical" {
		canonical = append([]byte(" "), canonical...)
	}
	literal, err := json.Marshal(string(canonical))
	if err != nil {
		t.Fatal(err)
	}
	bound := bytes.Replace(bodies[selected.LauncherTemplate.Path], []byte("\nSELECTION_JSON = None\n"), []byte("\nSELECTION_JSON = "+string(literal)+"\n"), 1)
	if fault == "launcher_extra_code" {
		bound = append(bound, []byte("\nprint('synthetic-unselected-code')\n")...)
	}
	selection.LauncherSource = add(selection.LauncherSource.Path, bound)
	request := object(selection.RequestOriginal)
	request["content"] = string(bound)
	selection.RequestOriginal = add(selection.RequestOriginal.Path, completeNativeTestJSON(t, request))
	terminal := object(selection.TerminalOriginal)
	job := finalProvenanceObject(finalProvenanceObject(terminal, "structuredContent"), "job")
	output, err := decodeNativeEncodingObject([]byte(finalProvenanceString(job, "output")))
	if err != nil {
		t.Fatal(err)
	}
	output["kind"] = kind
	output["result"] = desc(selection.InvocationResult, selection.ResultPath)
	job["output"] = string(completeNativeTestJSON(t, output))
	selection.TerminalOriginal = add(selection.TerminalOriginal.Path, completeNativeTestJSON(t, terminal))
	selected.Custody = selection
	switch fault {
	case "selection_plan_outside_mac":
		selected.InvocationPlanPath = "/tmp/foreign-plan.json"
	case "selection_timeout_extension":
		selected.Custody.ToolTimeoutSeconds++
	case "selection_kind":
		selected.Custody.Kind = "unreviewed"
	}
	names := make([]string, 0, len(bodies))
	for name := range bodies {
		names = append(names, name)
	}
	sort.Strings(names)
	members := make([]completeNativeTestMember, 0, len(names))
	for _, name := range names {
		members = append(members, completeNativeTestMember{name, bodies[name], 0o600})
	}
	filename, pin, inventory := completeNativeTestArchive(t, members)
	archive, err := completeNativeReadArchive(context.Background(), filename, pin, inventory)
	if err != nil {
		t.Fatal(err)
	}
	return archive, authority, selected
}

func TestCompleteNativeBoundLauncher(t *testing.T) {
	controls := []struct{ name, kind, code string }{
		{"positive_case", "case", ""},
		{"positive_build", "build", ""},
		{"positive_dedicated53", "dedicated53", ""},
		{"authority_source", "case", "LAUNCH_EXTERNAL_SOURCE"},
		{"selection_plan_outside_mac", "case", "LAUNCH_EXTERNAL_SOURCE"},
		{"selection_timeout_extension", "case", "LAUNCH_EXACT_TIMEOUT"},
		{"selection_kind", "case", "LAUNCH_KIND"},
		{"source_missing", "case", "EXECUTING_SOURCE_PIN"},
		{"source_bytes", "case", "EXECUTING_SOURCE_PIN"},
		{"source_digest", "case", "EXECUTING_SOURCE_PIN"},
		{"source_blob", "case", "EXECUTING_SOURCE_BLOB"},
		{"source_symlink", "case", "EXECUTING_SOURCE_PIN"},
		{"unreviewed_template", "case", "REVIEWED_LAUNCH_TEMPLATE"},
		{"launcher_extra_code", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_host", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_link", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_kind", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_timeout", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_source", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_run", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_nonce", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_plan_path", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_plan_digest", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_outer_path", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_python_path", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_extra", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"binding_noncanonical", "case", "ACTUAL_LAUNCHER_BINDING"},
		{"cancelled", "case", "context canceled"},
	}
	for _, control := range controls {
		t.Run(control.name, func(t *testing.T) {
			archive, authority, selection := completeNativeTestBoundInvocation(t, control.kind, control.name)
			ctx := context.Background()
			if control.name == "cancelled" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			observed, err := completeNativeBoundInvocation(ctx, archive, authority, selection)
			if control.code == "" {
				if err != nil || observed == nil || observed.Provider.Selection.Kind != control.kind {
					t.Fatalf("valid exact bound invocation rejected: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), control.code) {
				t.Fatalf("fault %s: wanted %s, got %v", control.name, control.code, err)
			}
		})
	}
}

func TestCompleteNativeCanonicalLaunchJSON(t *testing.T) {
	controls := []struct {
		name  string
		value any
		want  string
	}{
		{"sorted_compact", map[string]any{"z": int64(1240), "a": "case"}, `{"a":"case","z":1240}`},
		{"html_characters", "<>&", `"<>&"`},
		{"hebrew", "שלום", `"\u05e9\u05dc\u05d5\u05dd"`},
		{"non_bmp", "😀", `"\ud83d\ude00"`},
		{"del_and_controls", string([]byte{0x7f, '\b', '\t', '\n', '\r', '\f', 0}), `"\u007f\b\t\n\r\f\u0000"`},
		{"string_literal", `{"path":"\u05e9"}`, `"{\"path\":\"\\u05e9\"}"`},
		{"line_separators", "\u2028\u2029", `"\u2028\u2029"`},
	}
	for _, control := range controls {
		t.Run(control.name, func(t *testing.T) {
			got, err := completeNativeCanonicalASCIIJSON(control.value)
			if err != nil || string(got) != control.want {
				t.Fatalf("canonical Python-compatible bytes: %q != %q: %v", got, control.want, err)
			}
		})
	}
}
