"""NEW first-run hosted full14 supplement exporter and original collector.
Original go -json/-timeout=15m/14 parents/456 events/13 exports are unchanged.
No native execution, full CI, or final acceptance is granted.
"""
from pathlib import Path
from contextlib import contextmanager
import signal
import ast
import base64
import datetime
import fcntl
import hashlib
import importlib.util
import json
import math
import os
import platform
import re
import shutil
import stat
import sys
import time

START = time.monotonic()
SOURCE = '147d443b25cace2befe4243f901c01d2ab266ea5'
SOURCE_TREE = '4dae588b94ce3f20d2501c8f7fe84566b7b60aca'
SOURCE_PARENTS = ['20e7ff0407e5d31d6bc933dc0688320eefdfd14e']
SOURCE_FILES = 8628
SOURCE_REF = 'refs/heads/agent/cherri-p10r15-supplement-source-symbols-profile-20261203'
CONTROLLER_REF = 'refs/heads/probe/cherri-p10r15-supplement-full14-147d443b-namespace02-20261203'
PROSPECTIVE_PLAN_SHA256 = '48343ee98b576ff52f4e682eed72b0411cd6e0f54de7d0518d27e66df09faaba'
PROSPECTIVE_PLAN_BYTES = 9652
ORDINARY_CUSTODY_SHA256 = '7ec788abf2831ab74b119e5b17446377956dc8bfd3186b4553b882e1a6ae2cc3'
WORKFLOW = '.github/workflows/p10r15-supplement-full14-export.yml'
OWNER_PATH = 'tools/ci/supplement_export/qualify.py'
HELPER_PATH = 'tools/ci/supplement_export/owned_source_process.py'
MODULE_MANIFEST_PATH = 'tools/ci/supplement_export/module-manifest.original.json'
MODULE_MANIFEST_BYTES = 382847
MODULE_MANIFEST_SHA256 = 'bbeb53e3833339224b1a6032751729ceed8f2c32ca85a0711b8bdc8e29f268d2'
MODULE_ACQUIRER_PATH = 'tools/ci/supplement_export/acquire_modules.py'
MODULE_ACQUIRER_BYTES = 27443
MODULE_ACQUIRER_SHA256 = 'f6fd91c554048cc70989b44b18b6a6523ffb9d8c52737b7200722913e07798ba'
MODULE_FILE_COUNT = 9480
MODULE_TOTAL_BYTES = 529751469
DEPENDENCY_SOURCE_FILE_COUNT = 1263
COLLECTOR_PATH = "tools/ci/supplement_export/collect.py"
COLLECTOR_BYTES = 18221
COLLECTOR_SHA256 = '0b304ab02f508d29c9ed012afc6b25b3b0ad94ba2cecb3ef3ff426ed2f3ea539'
SOURCE_REVIEW_PIN = {'path': '/tmp/cherri-supplement-full14-hosted-20261203/proposal-02/root-independent-namespace-review-01/result.original.json', 'bytes': 1553, 'sha256': 'a88e4707421820be9057de23d932a88cb74b928b65e455adb9305f9a970b27c2'}
CONTROLLER_PATHS = (WORKFLOW, OWNER_PATH, HELPER_PATH, MODULE_MANIFEST_PATH, MODULE_ACQUIRER_PATH, COLLECTOR_PATH)
REPOSITORY = "davidpovarsky/cherri"
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
WHOLE_SECONDS = 2100
PRODUCTION_SECONDS = 600
GO_PACKAGE_SECONDS = 900
METADATA_SECONDS = 15
CLEANUP_SECONDS = 8
CLOSING_SECONDS = 60
GO_EXECUTION_SECONDS = 960
COLLECTOR_SECONDS = 60
PROFILE = {"wholeSeconds": 2100, "cleanupSeconds": 8, "closingReserveSeconds": 60}
MAX_FILE_BYTES = 67108864
MAX_ARTIFACT_BYTES = 268435456
MAX_ARTIFACT_MEMBERS = 2048
ADMISSION_FREE_BYTES = 4 * 1024**3
ADMISSION_MEMORY_BYTES = 2 * 1024**3
LIVE_FREE_BYTES = 1024**3
LIVE_MEMORY_BYTES = 512 * 1024**2
EXPECTED_GO_VERSION = "go version go1.24.13 linux/amd64"
ROOTS = ['TestBackendRecovery10CaptureOrderNative', 'TestBackendRecovery10CaptureOrderUnit', 'TestBackendRecovery14ValueBlockReturnNative', 'TestBackendRecovery14ValueBlockReturnUnit', 'TestBackendRecovery15JoinedTransportNative', 'TestBackendRecovery15JoinedTransportUnit', 'TestBackendRecovery15LoweringFailurePropagation', 'TestP15NativeCompleteSupplementExportGuards', 'TestP15NativeCompleteSupplementFixtureExport', 'TestP15NativeValueBlockClipboardIdentity', 'TestP15RP14TypedCaptureNative', 'TestP15RP14TypedCaptureUnit', 'TestP15RP26CallerInputVoidNative', 'TestP15RP26PartialMarkerInputBoundaries']
CASE_ORDER = ['TestP15NativeCompleteSupplementFixtureExport/RP14/full-original-scenario', 'TestP15NativeCompleteSupplementFixtureExport/BRG10/joined_capture_order', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/joined_values', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/main_early_return', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/main_bare_return', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/both_branches_return', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/zero_iteration_return', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/child_early_return', 'TestP15NativeCompleteSupplementFixtureExport/BRG14/child_bare_return', 'TestP15NativeCompleteSupplementFixtureExport/RP26/value', 'TestP15NativeCompleteSupplementFixtureExport/RP26/bare', 'TestP15NativeCompleteSupplementFixtureExport/RP26/fallthrough', 'TestP15NativeCompleteSupplementFixtureExport/BRG15/full-original-scenario']
COMMAND = ['go', 'test', '-count=1', '-json', '-timeout=15m', '-run', '^(TestBackendRecovery10CaptureOrderNative|TestBackendRecovery10CaptureOrderUnit|TestBackendRecovery14ValueBlockReturnNative|TestBackendRecovery14ValueBlockReturnUnit|TestBackendRecovery15JoinedTransportNative|TestBackendRecovery15JoinedTransportUnit|TestBackendRecovery15LoweringFailurePropagation|TestP15NativeCompleteSupplementExportGuards|TestP15NativeCompleteSupplementFixtureExport|TestP15NativeValueBlockClipboardIdentity|TestP15RP14TypedCaptureNative|TestP15RP14TypedCaptureUnit|TestP15RP26CallerInputVoidNative|TestP15RP26PartialMarkerInputBoundaries)$', '.']
REVIEWED_SOURCE_PINS = {'build_profile.go': {'bytes': 6722, 'gitBlob': '43805c90e8fe388951491fef49915df33f35a7bb', 'mode': '100644', 'sha256': '5c7b65dd3ef50a3be1e3f375eb1858d02d1b12a09f223ef574b97654ee08bf7e'}, 'language_emit_adapter.go': {'bytes': 17942, 'gitBlob': '06ec52e4b893060f6d847b5e6900a55bb7bd878a', 'mode': '100644', 'sha256': 'f42cdf1c287bd646575c5852c170f0c5aebe57885e70c9fcfa8246ffa8b48d30'}, 'p15_binding_defaults_acceptance_test.go': {'bytes': 24264, 'gitBlob': '80cd7b248bee84d5865046ddfd92d2c97aa587ce', 'mode': '100644', 'sha256': '284b630f0745d668e24d3a1fe43789116430ffd84ca547ed25e2518d03655c7b'}, 'p15_brg15_joined_transport_test.go': {'bytes': 12747, 'gitBlob': '559d4d67bf4f2943fb7a9d5e16cd11d845b01cfa', 'mode': '100644', 'sha256': '9057c6665be907cbedc3de764a3dac1da949c094cce01ddef1489c356510f0f8'}, 'p15_call_order_test.go': {'bytes': 14891, 'gitBlob': '48981bc70c601c92a344bc729b2ee8ba8d7fa74c', 'mode': '100644', 'sha256': '4dfe0da5d869269c435933f622423a47b74d02c6ff5667f7b40a8211b0d17c06'}, 'p15_combined_capture_order_test.go': {'bytes': 6662, 'gitBlob': '90f1b6e8742b8519cccf53bae9b9ba212270fdad', 'mode': '100644', 'sha256': 'fe02afec08c09da39d637893829670754840d7d612a8ed02167e89652c362ec6'}, 'p15_combined_value_blocks_test.go': {'bytes': 47118, 'gitBlob': '6761f5cd08dfbd85a6792c87adb16892c3de767b', 'mode': '100644', 'sha256': 'a9b66e07efb04d9335eefd52c0b41893fc48bec9c2896bad7a037c5d50f2978b'}, 'p15_function_transport_strict_oracle_test.go': {'bytes': 10330, 'gitBlob': '42e70169dfdb546f4eb6cb131c8aff154d86134d', 'mode': '100644', 'sha256': '0ed0e1043897ffc818e1db5d83e77f292cf3fc0cb8c191c75d9fe12ced646e1c'}, 'p15_native_complete_supplement_export_test.go': {'bytes': 32755, 'gitBlob': 'd17ed1213167b3130112ee9693934009a7f2fcd3', 'mode': '100644', 'sha256': 'bab37454d092756a332309946f10e93d24cab4f140092c756d343a8816c6b48f'}, 'p15_rp26_caller_input_void_test.go': {'bytes': 9956, 'gitBlob': '059145ca9c7f2f1fcdc01d2789f3bb625d73da38', 'mode': '100644', 'sha256': '982b9e94e4870fd40b08f378ba3b4a8e48f195259b449d0efe6a391069d9e363'}, 'p15_short_circuit_test.go': {'bytes': 7186, 'gitBlob': 'c4bc4c88b025502194f9230073541578d294b338', 'mode': '100644', 'sha256': '0ce9802e470d8a1b0e7f116294bfadaf21e2d311374225e2ecc78437e027bbe5'}, 'p15_typed_capture_acceptance_test.go': {'bytes': 15611, 'gitBlob': '5f24ff62fb278ad12b322944d22e3fabf9c745b0', 'mode': '100644', 'sha256': '74f1f2bfa24ff273c1a29ad343cdbb8e5e173f7fcb37f76af3b7a28c26322474'}, 'tests/language-v2/rp26-partial-marker-inputs.json': {'bytes': 1724, 'gitBlob': '58bbe684a1477275c9a0dc381351f85c41a2ee20', 'mode': '100644', 'sha256': 'daaf59cfe0961598548c8d6f7756cd9adb1f118b0161e029ab337b6c8dbd8433'}, 'tests/language-v2/v2-brg14-value-block-return.cherri': {'bytes': 388, 'gitBlob': '54060ad77e43a0b47c6bb547007500d947e5c3e7', 'mode': '100644', 'sha256': 'e4f14667ab4b2e03d9133c592d55fbd507b130d21b2c660484a944b12cb48ff0'}, 'tests/language-v2/v2-brg15-joined-transport.cherri': {'bytes': 811, 'gitBlob': '998eb7b2751c086cb0de2df2bfd10f6354acd894', 'mode': '100644', 'sha256': '47d8c52e5e9707ad9421cca1bd8c7b646ee5ebe32d535acd6dd001217985f697'}, 'tests/language-v2/v2-rp26-caller-input-void.cherri': {'bytes': 809, 'gitBlob': '20c15004ec28fadf4514f2eaaeda3b3432fca099', 'mode': '100644', 'sha256': '05468279cb487a100815d5eb0d4068b381a5958c6a19d90c6f8c1a46db41c10e'}, 'tests/runtime_poc/CherriBindingCapturePOC.cherri': {'bytes': 440, 'gitBlob': '2017e4e29ae2bb4caebd98d8cf24c0b0972fcdf2', 'mode': '100644', 'sha256': '4c649f8d53ed164b73a0324b7941999e5c9e849d28670655fafc13c87cee5558'}, 'tools/language-acceptance/capture_order_inventory.json': {'bytes': 23350, 'gitBlob': '6f6a91eec8fbae92d702a1d848f625da4ff8770b', 'mode': '100644', 'sha256': '1e673b16b6931a9db55e38a5312cf721f78540181caa3d536346374acaabeae0'}, 'tools/language-acceptance/combined_value_block_inventory.json': {'bytes': 40302, 'gitBlob': 'ca18ddb1469a54b9222e13b6f9117e7ac0c0532d', 'mode': '100644', 'sha256': '1cc374da1b70ac14e2c528bbfa146dceab37202fa343cde7298caa1cb4316e84'}, 'tools/language-acceptance/function_joined_scenarios_execution.go': {'bytes': 11621, 'gitBlob': '0c4a970199359161b5a826d92fa79de9019a42db', 'mode': '100644', 'sha256': '4343015b8a73079108f0b3467c4d9ea4c8079395b979c0a8938d9c65f0f35be5'}, 'tools/shortcuts-simulator-qa/native_complete_supplement_fixtures.py': {'bytes': 35624, 'gitBlob': '7979ad72c28d593cedea8a0b37f4e7b78b7978d5', 'mode': '100644', 'sha256': 'a8b464e73031837a15980ea09f92892d3dcd15d34dfd6c0e0b54ce5da03bf153'}, 'tools/shortcuts-simulator-qa/native_go_fixture_stream.py': {'bytes': 6395, 'gitBlob': '15c31830a0d0d28e31c2a9e5d331ab59e3b8a743', 'mode': '100644', 'sha256': '71b843d5272ff0bed52b2ad89674959c55e041d7b2c6b0e1ad72fe65071e02d2'}}
GO_TOOL_PINS = {'bin/go': {'bytes': 14327489, 'sha256': '84a0e87421e4cc48036b48ee32374de17479b7f8592822dcc57c93aa3ff337a7'}, 'bin/gofmt': {'bytes': 2926077, 'sha256': 'a59ea679748488c066579f525672abc840cc387d27eabc7100e30aba9e55218c'}, 'pkg/tool/linux_amd64/test2json': {'bytes': 2393560, 'sha256': '3da2c10bdfc9661385b50d0bf77644e4f8c930decfb6e186ee6751ed31885658'}, 'pkg/tool/linux_amd64/compile': {'bytes': 21165764, 'sha256': '793a5bed984dfe32210faaec36903ae1ab0b14953b172208b07a5369b2f0bc2b'}, 'pkg/tool/linux_amd64/link': {'bytes': 6230794, 'sha256': 'daef945dd4393fc6131a077d2bbc9870b861315ea37eb472e6157eab5c5059dc'}}

def digest(raw):
    return hashlib.sha256(raw).hexdigest()

def blob(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest()

def identity(path):
    s = path.lstat()
    return (s.st_dev, s.st_ino, s.st_mode, s.st_uid, s.st_gid, s.st_nlink,
            s.st_size, s.st_mtime_ns, s.st_ctime_ns)

def require(ok, code):
    if not ok:
        raise RuntimeError(code)

def encoded(value):
    return (json.dumps(value, sort_keys=True, ensure_ascii=False, indent=2) + "\n").encode()

def bounded_read(path, budget):
    path = Path(path)
    budget.check()
    before = identity(path)
    require(stat.S_ISREG(before[2]) and not path.is_symlink() and 0 <= before[6] <= MAX_FILE_BYTES,
            "BOUNDED_REGULAR_INPUT")
    chunks, total = [], 0
    with path.open("rb") as stream:
        while True:
            budget.check()
            part = stream.read(1048576)
            if not part:
                break
            total += len(part)
            require(total <= MAX_FILE_BYTES, "INPUT_READ_BOUND")
            chunks.append(part)
    raw = b"".join(chunks)
    require(identity(path) == before and len(raw) == before[6], "INPUT_CHANGED_DURING_READ")
    return raw

def exact_context():
    for value in (SOURCE, SOURCE_TREE):
        require(isinstance(value, str) and re.fullmatch(r"[0-9a-f]{40}", value), "ACTUAL_BOUND_SOURCE_REQUIRED")
    require(isinstance(SOURCE_PARENTS, list) and SOURCE_PARENTS and
            all(re.fullmatch(r"[0-9a-f]{40}", s) for s in SOURCE_PARENTS), "ACTUAL_ORDERED_PARENTS")
    require(type(SOURCE_FILES) is int and SOURCE_FILES > 0 and
            isinstance(SOURCE_REF, str) and SOURCE_REF.startswith("refs/heads/") and
            isinstance(CONTROLLER_REF, str) and CONTROLLER_REF.startswith("refs/heads/") and
            SOURCE_REF != CONTROLLER_REF, "ACTUAL_DISTINCT_SOURCE_AND_CONTROLLER_REFS")
    require(type(PROSPECTIVE_PLAN_BYTES) is int and PROSPECTIVE_PLAN_BYTES > 0 and
            isinstance(PROSPECTIVE_PLAN_SHA256, str) and re.fullmatch(r"[0-9a-f]{64}", PROSPECTIVE_PLAN_SHA256) and
            isinstance(ORDINARY_CUSTODY_SHA256, str) and re.fullmatch(r"[0-9a-f]{64}", ORDINARY_CUSTODY_SHA256),
            "ACTUAL_PLAN_AND_ORDINARY_CUSTODY_BINDING")
    env = os.environ
    require(env.get("GITHUB_ACTIONS") == "true" and env.get("GITHUB_REPOSITORY") == REPOSITORY and
            env.get("GITHUB_EVENT_NAME") == "create" and env.get("GITHUB_REF") == CONTROLLER_REF and
            env.get("GITHUB_RUN_ATTEMPT") == "1" and
            re.fullmatch(r"[1-9][0-9]*", env.get("GITHUB_RUN_ID", "")), "EXACT_ONCE_CREATE_CONTEXT")
    sha = env.get("GITHUB_SHA", "")
    require(re.fullmatch(r"[0-9a-f]{40}", sha) and env.get("GITHUB_WORKFLOW_SHA") == sha and
            env.get("GITHUB_WORKFLOW_REF") == REPOSITORY + "/" + WORKFLOW + "@" + CONTROLLER_REF,
            "EXACT_CONTROLLER_WORKFLOW")
    require(platform.system() == "Linux" and platform.machine() in ("x86_64", "amd64") and
            env.get("RUNNER_ARCH") == "X64" and os.getuid() != 0, "ORIGINAL_LINUX_BUILD_RUNTIME")
    workspace, temporary = Path(env["GITHUB_WORKSPACE"]), Path(env["RUNNER_TEMP"])
    for path in (workspace, temporary):
        require(path.is_absolute() and path.resolve(strict=True) == path and path.is_dir() and
                not path.is_symlink(), "REAL_RUNNER_ROOT")
    controller, producer = workspace / "controller", workspace / "producer"
    require(Path(__file__).resolve().parents[3] == controller and
            producer.resolve(strict=True) == producer and controller != producer, "DISTINCT_ORDINARY_CHECKOUTS")
    event_path = Path(env["GITHUB_EVENT_PATH"])
    before = identity(event_path)
    require(stat.S_ISREG(before[2]) and not event_path.is_symlink() and before[6] <= 1048576, "BOUNDED_CREATE_EVENT")
    event_raw = event_path.read_bytes()
    require(identity(event_path) == before, "EVENT_STABLE")
    event = json.loads(event_raw)
    require(event.get("ref_type") == "branch" and
            event.get("ref") == CONTROLLER_REF.removeprefix("refs/heads/") and
            event.get("repository", {}).get("full_name") == REPOSITORY, "ACTUAL_CREATE_EVENT")
    out = temporary / ("supplement-full14-" + env["GITHUB_RUN_ID"] + "-1") / "evidence"
    require(not out.parent.exists(), "CREATE_ONLY_OUTPUT")
    out.mkdir(parents=True, mode=0o700)
    return {"controller": controller, "producer": producer, "output": out,
            "runId": env["GITHUB_RUN_ID"], "runAttempt": 1, "controllerSha": sha, "eventRaw": event_raw}

class ReportOwner:
    def __init__(self, ctx, budget, owned):
        self.ctx, self.budget, self.owned = ctx, budget, owned
        self.out = ctx["output"]
        self.commands = self.out / "commands"
        self.commands.mkdir(mode=0o700)
        self.rows, self.counter = [], 0
        self.minimum = None
        self.cache = self.out.parent / "cache"
        self.lockfd = None
        self.lock_identity = None
        self.lock_released = False
        self.env = {key: os.environ[key] for key in
                    ("PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL", "TMPDIR", "GOPATH", "GOCACHE", "GOMODCACHE")
                    if key in os.environ}
        self.env.update(GIT_TERMINAL_PROMPT="0", GIT_ASKPASS="/bin/false", GIT_CONFIG_NOSYSTEM="1",
                        GIT_OPTIONAL_LOCKS="0", GOTOOLCHAIN="local", GOWORK="off", GOENV="off",
                        GOMAXPROCS="2", GOFLAGS="-mod=readonly", GOPROXY="off", GOSUMDB="off",
                        GOCACHE=str(self.cache/"gobuild"), GOMODCACHE=str(self.cache/"gomod"),
                        GOPATH=str(self.cache/"gopath"), GOTMPDIR=str(self.cache/"tmp"), TMPDIR=str(self.cache/"tmp"),
                        PYTHONDONTWRITEBYTECODE="1", LC_ALL="C", TZ="UTC")
        # The real Actions context belongs to the controller. Do not fabricate
        # GITHUB_SHA or a CI attestation for the distinct production checkout.
        self.git_base = ["/usr/bin/git", "--no-replace-objects", "-c", "gc.auto=0",
                         "-c", "maintenance.auto=false", "-c", "core.hooksPath=/dev/null",
                         "-c", "core.fsmonitor=false"]
    def original(self, name, value):
        return self.owned.original(self.out / name, value)
    def monitor(self):
        self.budget.check()
        current = capacity(self.out.parent)
        if self.minimum is None:
            self.minimum = dict(current)
        else:
            for key in ("freeBytes", "availableMemoryBytes"):
                self.minimum[key] = min(self.minimum[key], current[key])
        require(current["freeBytes"] >= LIVE_FREE_BYTES and current["availableMemoryBytes"] >= LIVE_MEMORY_BYTES,
                "ORIGINAL_LIVE_RESOURCE_FLOOR")
        total = 0
        count = 0
        for path in self.out.rglob("*"):
            self.budget.check()
            require(not path.is_symlink(), "NO_ARTIFACT_SYMLINK")
            if path.is_dir():
                continue
            info = path.lstat()
            require(stat.S_ISREG(info.st_mode) and 0 <= info.st_size <= MAX_FILE_BYTES,
                    "LIVE_ARTIFACT_FILE_BOUND")
            total += info.st_size
            count += 1
            require(total <= MAX_ARTIFACT_BYTES and count <= MAX_ARTIFACT_MEMBERS,
                    "LIVE_COMPLETE_ARTIFACT_BOUND")
    def command(self, label, argv, cwd, seconds=METADATA_SECONDS, finalizing=False):
        self.budget.check()
        self.counter += 1
        name = "%03d-%s" % (self.counter, label)
        row = self.owned.run_owned(argv, cwd=cwd, env=self.env, output=self.commands,
                                  name=name, budget=self.budget, seconds=seconds,
                                  monitor=self.monitor, post_reserve=0 if finalizing else CLOSING_SECONDS)
        self.rows.append(row)
        return row, bounded_read(self.commands / (name + ".stdout.original"), self.budget)
    def successful(self, row):
        self.owned.require_success(row)
        require(row["cleanup"].get("parentReaped") is True and
                row["cleanup"].get("after", {}).get("state") == "ABSENT" and
                not row["cleanup"].get("signals") and not row["cleanup"].get("errors") and
                not row.get("streamHashIncomplete") and
                all(row[k]["complete"] for k in ("stdout", "stderr")), "COMPLETE_OWNED_PROCESS")
    def git(self, cwd, *args, seconds=METADATA_SECONDS, finalizing=False):
        row, raw = self.command("git", self.git_base + ["-C", str(cwd)] + list(args),
                                cwd, seconds=seconds, finalizing=finalizing)
        self.successful(row)
        return raw
    def snapshot(self, cwd, expected_head, expected_tree, expected_count, finalizing=False):
        require(cwd.resolve(strict=True) == cwd and (cwd / ".git").is_dir() and
                not (cwd / ".git").is_symlink() and
                not (cwd / ".git/objects/info/alternates").exists() and
                not (cwd / ".git/info/grafts").exists(), "ORDINARY_SOURCE_NO_ALTERNATES")
        require(not self.git(cwd, "replace", "-l", finalizing=finalizing), "NO_REPLACE_REFS")
        require(self.git(cwd, "rev-parse", "--is-shallow-repository", finalizing=finalizing) == b"false\n", "FULL_HISTORY")
        head = self.git(cwd, "rev-parse", "HEAD", finalizing=finalizing).decode().strip()
        tree = self.git(cwd, "rev-parse", "HEAD^{tree}", finalizing=finalizing).decode().strip()
        parents = self.git(cwd, "rev-list", "--parents", "-n", "1", "HEAD", finalizing=finalizing).decode().split()
        branch = self.git(cwd, "branch", "--show-current", finalizing=finalizing).decode().strip()
        status = self.git(cwd, "status", "--porcelain=v1", "--untracked-files=all", finalizing=finalizing).decode()
        require((head, tree) == (expected_head, expected_tree), "EXACT_SOURCE_HEAD_TREE")
        require(status == "" and branch == "", "EXACT_CLEAN_DETACHED_SOURCE")
        listing = self.git(cwd, "ls-tree", "-rz", "--full-tree", "HEAD", finalizing=finalizing)
        rows = {}
        for line in listing.split(b"\0"):
            if not line:
                continue
            self.budget.check()
            left, name = line.split(b"\t", 1)
            mode, kind, git_id = left.decode().split()
            relative = name.decode()
            require(kind == "blob" and mode in ("100644", "100755", "120000") and
                    relative not in rows and not relative.startswith("/") and
                    all(part not in ("", ".", "..") for part in relative.split("/")), "SAFE_COMPLETE_GIT_ROW")
            path = cwd / relative
            before = identity(path)
            if mode == "120000":
                require(stat.S_ISLNK(before[2]), "SOURCE_SYMLINK_MODE")
                raw = os.fsencode(os.readlink(path))
                require(identity(path) == before, "SOURCE_SYMLINK_STABLE")
            else:
                require(stat.S_ISREG(before[2]) and bool(before[2] & 0o111) == (mode == "100755"), "SOURCE_EXECUTABLE_MODE")
                raw = bounded_read(path, self.budget)
            observed = {"mode": mode, "gitBlob": blob(raw), "bytes": len(raw), "sha256": digest(raw)}
            require(observed["gitBlob"] == git_id, "EVERY_TRACKED_SOURCE_BLOB_EXACT")
            rows[relative] = {"committedBlob": git_id, **observed}
        require(len(rows) == expected_count, "COMPLETE_EXPECTED_FILE_COUNT")
        return {"head": head, "tree": tree, "parents": parents[1:], "branch": branch, "status": status, "files": rows}

def collect_original_supplement(owner, test_row, raw, tools_before):
    """Run the actual committed collector in one separately owned Python child."""
    owner.successful(test_row)
    require(len(raw) == test_row["stdout"]["bytes"] and
            digest(raw) == test_row["stdout"]["sha256"], "EXACT_COMPLETE_GO_STDOUT")
    child = owner.ctx["controller"] / COLLECTOR_PATH
    child_raw = bounded_read(child, owner.budget)
    require(len(child_raw) == COLLECTOR_BYTES and digest(child_raw) == COLLECTOR_SHA256,
            "EXACT_REVIEWED_COLLECTOR_WRAPPER")
    python = Path(tools_before["python"]["path"])
    python_raw = bounded_read(python, owner.budget)
    require(identity(python) == tuple(tools_before["python"]["identity"]) and
            digest(python_raw) == tools_before["python"]["sha256"] and
            len(python_raw) == tools_before["python"]["bytes"], "EXACT_QUALIFIED_COLLECTOR_PYTHON")
    data = {"schema": "cherri-original-supplement-collector-input/1",
            "source": SOURCE, "sourceTree": SOURCE_TREE, "sourceRoot": str(owner.ctx["producer"]),
            "runId": owner.ctx["runId"], "runAttempt": 1, "controllerSha": owner.ctx["controllerSha"],
            "streamRelative": "commands/" + test_row["name"] + ".stdout.original",
            "streamBytes": len(raw), "streamSHA256": digest(raw),
            "originalCommand": COMMAND, "collectorSourcePins": REVIEWED_SOURCE_PINS}
    input_pin = owner.original("collector-input.original.json", data)
    input_path = owner.out / "collector-input.original.json"
    owner.original("collector-wrapper.original.py", child_raw)
    argv = [str(python), "-I", "-B", str(child), str(input_path), input_pin["sha256"]]
    row, _ = owner.command("original-supplement-collector", argv, owner.ctx["producer"],
                           seconds=COLLECTOR_SECONDS)
    owner.successful(row)
    result_path = owner.out / "collector/result.original.json"
    result_raw = bounded_read(result_path, owner.budget)
    result = json.loads(result_raw)
    require(result.get("status") == "PASS_ORIGINAL_14_PARENTS_456_EVENTS_13_EXPORTS" and
            result.get("source") == SOURCE and result.get("sourceTree") == SOURCE_TREE and
            result.get("runId") == owner.ctx["runId"] and result.get("runAttempt") == 1 and
            result.get("controllerSha") == owner.ctx["controllerSha"] and
            result.get("originalCommand") == COMMAND and result.get("sourcePins") == REVIEWED_SOURCE_PINS,
            "ACTUAL_CURRENT_COLLECTOR_RESULT")
    require(result.get("sourceAuthorityProfile") == "cherri-native-supplement-source-symbols/1" and
            result.get("nativeExecuted") is False and result.get("formalAcceptance") is False and
            result.get("goInvocations") == 0 and result.get("collectorInvocations") == 1 and
            result.get("networkUsed") is False and result.get("wholeSeconds") == COLLECTOR_SECONDS and
            0 <= result.get("elapsedSeconds", COLLECTOR_SECONDS) < COLLECTOR_SECONDS,
            "EXACT_COMPILER_ONLY_COLLECTOR_SCOPE")
    counts = result.get("counts")
    require(counts == {"run": 456, "pass": 456, "fail": 0, "skip": 0} and
            len(result.get("parents", [])) == 14 and set(result["parents"]) == set(ROOTS) and
            result.get("goStream", {}).get("bytes") == len(raw) and
            result.get("goStream", {}).get("sha256") == digest(raw),
            "FOURTEEN_PARENTS_456_ACTUAL_EVENTS")
    fixtures = result.get("fixtures")
    require(isinstance(fixtures, list) and len(fixtures) == 13, "THIRTEEN_ORIGINAL_FIXTURE_PAYLOADS")
    for number, item in enumerate(fixtures):
        owner.budget.check()
        pin = item["originalFixture"]
        expected_path = owner.out / "collector" / ("%02d-fixture.original.json" % (number + 1))
        require(pin["path"] == str(expected_path) and item["test"] == CASE_ORDER[number],
                "EXACT_ORDERED_ORIGINAL_EXPORT_PATH")
        value = bounded_read(expected_path, owner.budget)
        require(len(value) == pin["bytes"] and digest(value) == pin["sha256"], "ORIGINAL_EXPORT_BYTES_UNCHANGED")
    require(bounded_read(child, owner.budget) == child_raw, "COLLECTOR_WRAPPER_UNCHANGED")
    return {"parents": result["parents"], "counts": counts, "names": result["eventNames"],
            "exports": fixtures, "collectorResult": {"path": str(result_path),
                "bytes": len(result_raw), "sha256": digest(result_raw)},
            "originalGoStreamSHA256": digest(raw), "nativeExecuted": False}
def seal(owner, result):
    rows, total = [], 0
    for path in sorted(owner.out.rglob("*")):
        owner.budget.check()
        if path.is_dir():
            require(not path.is_symlink(), "NO_ARTIFACT_DIRECTORY_SYMLINK")
            continue
        relative = path.relative_to(owner.out).as_posix()
        require(relative not in ("artifact-manifest.original.json", "artifact-summary.original.json") and
                ".git" not in path.relative_to(owner.out).parts, "SAFE_ARTIFACT_PATH")
        raw = bounded_read(path, owner.budget)
        total += len(raw)
        require(total <= MAX_ARTIFACT_BYTES and len(rows) < MAX_ARTIFACT_MEMBERS, "COMPLETE_ARTIFACT_BOUNDS")
        rows.append({"path": relative, "bytes": len(raw), "sha256": digest(raw)})
    authority = {key: result[key] for key in ("source", "sourceTree", "runId", "runAttempt", "controllerSha")}
    mp = owner.original("artifact-manifest.original.json", {
        "schema": "cherri-full14-supplement-original-artifact-manifest/1", **authority,
        "files": rows, "totalBytes": total, "credentialsOrGitConfigurationArchived": False})
    owner.original("artifact-summary.original.json", {
        "schema": "cherri-full14-supplement-original-artifact-summary/1", **authority,
        "status": result["status"], "manifest": mp, "focusedGoOnly": True,
        "actualTestCounts": result.get("testCounts"), "nativeExecuted": False,
        "supplementExports": 13 if result.get("collectorResult") else None,
        "collectorResult": result.get("collectorResult"),
        "fullCIReplacement": False})

def capacity(root):
    memory = {line.split(":", 1)[0]: int(line.split()[1]) * 1024
              for line in Path("/proc/meminfo").read_text().splitlines()
              if line.startswith(("MemTotal:", "MemAvailable:"))}
    return {"freeBytes": shutil.disk_usage(root).free, "availableMemoryBytes": memory["MemAvailable"],
            "totalMemoryBytes": memory["MemTotal"], "affinityCPUs": len(os.sched_getaffinity(0))}

def directory_snapshot(root, budget, maximum=8*1024**3, max_members=200000):
    require(root.is_dir() and root.resolve(strict=True) == root and not root.is_symlink(), "REAL_SNAPSHOT_DIRECTORY")
    rows, total = {}, 0
    for directory, dirs, files in os.walk(root, followlinks=False):
        dirs.sort()
        files.sort()
        for name in dirs:
            require(not (Path(directory)/name).is_symlink(), "NO_DIRECTORY_SYMLINK")
        for name in files:
            budget.check()
            path = Path(directory)/name
            before = identity(path)
            require(stat.S_ISREG(before[2]) and not path.is_symlink(), "NO_SNAPSHOT_SPECIAL_FILE")
            total += before[6]
            require(total <= maximum and len(rows) < max_members, "BOUNDED_COMPLETE_DIRECTORY_SNAPSHOT")
            hasher = hashlib.sha256()
            seen = 0
            with path.open("rb") as stream:
                fd_before = os.fstat(stream.fileno())
                require((fd_before.st_dev, fd_before.st_ino, fd_before.st_mode, fd_before.st_uid,
                         fd_before.st_gid, fd_before.st_nlink, fd_before.st_size,
                         fd_before.st_mtime_ns, fd_before.st_ctime_ns) == before, "SNAPSHOT_FD_JOIN")
                while True:
                    budget.check()
                    part = stream.read(1048576)
                    if not part:
                        break
                    seen += len(part)
                    require(seen <= before[6] and seen <= maximum, "SNAPSHOT_STREAM_BOUND")
                    hasher.update(part)
                fd_after = os.fstat(stream.fileno())
                require((fd_after.st_dev, fd_after.st_ino, fd_after.st_mode, fd_after.st_uid,
                         fd_after.st_gid, fd_after.st_nlink, fd_after.st_size,
                         fd_after.st_mtime_ns, fd_after.st_ctime_ns) == before, "SNAPSHOT_FD_STABLE")
            require(identity(path) == before and seen == before[6], "SNAPSHOT_INPUT_STABLE")
            rows[path.relative_to(root).as_posix()] = {"bytes": seen, "sha256": hasher.hexdigest(), "mode": stat.S_IMODE(before[2])}
    return {"files": rows, "bytes": total}

def tool_snapshot(tool_root, budget):
    require(tool_root.is_dir() and tool_root.resolve(strict=True) == tool_root, "REAL_GO_TOOLCHAIN_ROOT")
    rows = {}
    for relative, expected in GO_TOOL_PINS.items():
        path = tool_root/relative
        raw = bounded_read(path, budget)
        require(len(raw) == expected["bytes"] and digest(raw) == expected["sha256"], "EXACT_ORIGINAL_GO88_TOOL_BYTES")
        rows[relative] = {"path": str(path), "identity": identity(path), **expected}
    for key, path in (("python", Path(sys.executable).resolve(strict=True)), ("git", Path("/usr/bin/git").resolve(strict=True))):
        raw = bounded_read(path, budget)
        rows[key] = {"path": str(path), "identity": identity(path), "bytes": len(raw), "sha256": digest(raw)}
    return rows

def stage_authentic_module_cache(owner, before_source, tools_before):
    """New full-root scope, using the same bounded official private intake."""
    budget = owner.budget
    root = owner.cache / "gomod"
    require(directory_snapshot(root, budget) == {"files": {}, "bytes": 0}, "FRESH_MODULE_STAGING_DESTINATION")
    manifest_path = owner.ctx["controller"] / MODULE_MANIFEST_PATH
    raw = bounded_read(manifest_path, budget)
    require(len(raw) == MODULE_MANIFEST_BYTES and digest(raw) == MODULE_MANIFEST_SHA256,
            "EXACT_METADATA_ONLY_MODULE_MANIFEST")
    manifest = json.loads(raw)
    require(manifest.get("schema") == "cherri-root-go-official-module-manifest/1" and
            manifest.get("package") == "." and manifest.get("fileCount") == MODULE_FILE_COUNT and
            manifest.get("totalBytes") == MODULE_TOTAL_BYTES and
            manifest.get("sourceFileCount") == DEPENDENCY_SOURCE_FILE_COUNT and
            manifest.get("sourceBytesOrEncodedModulePayloadIncluded") is False and
            manifest.get("dependencyBodiesExported") is False and manifest.get("priorRefusedCarrierRepublished") is False and
            manifest.get("fullBytesHashProjectionSHA256") ==
                "795fe802f14fb1e02243f44d27b2d1ee13e9dc2f3771964d1eff70b88a8b6884",
            "EXACT_ROOT_OFFICIAL_MODULE_MANIFEST_SCOPE")
    source_pins = manifest["sourceFiles"]
    require(isinstance(source_pins, dict) and len(source_pins) == DEPENDENCY_SOURCE_FILE_COUNT and
            set(source_pins) == {name for name in before_source["files"]
                                if name.endswith(".go") or Path(name).name in ("go.mod", "go.sum")},
            "EVERY_TRACKED_GO_AND_MODULE_SOURCE_PIN")
    for relative, expected in source_pins.items():
        budget.check()
        actual = before_source["files"].get(relative)
        require(actual is not None and set(expected) == {"bytes", "sha256", "gitBlob", "mode"} and
                all(actual.get(key) == value for key, value in expected.items()),
                "EVERY_COMPILED_DEPENDENCY_SOURCE_EXACT")
    metadata = manifest["metadataFiles"]
    require(isinstance(metadata, dict) and len(metadata) == manifest["metadataFileCount"] == 232 and
            len(manifest["moduleZips"]) == manifest["expandedModuleCount"] == 31 and
            manifest["endpointCount"] == 123 and
            all(set(row) == {"bytes", "sha256", "mode"} for row in metadata.values()),
            "EXACT_ROOT_MODULE_METADATA_PINS")
    acquirer = owner.ctx["controller"] / MODULE_ACQUIRER_PATH
    acquisition_raw = bounded_read(acquirer, budget)
    require(len(acquisition_raw) == MODULE_ACQUIRER_BYTES and
            digest(acquisition_raw) == MODULE_ACQUIRER_SHA256, "EXACT_REVIEWED_OFFICIAL_ACQUIRER")
    python = Path(tools_before["python"]["path"])
    python_raw = bounded_read(python, budget)
    require(identity(python) == tuple(tools_before["python"]["identity"]) and
            len(python_raw) == tools_before["python"]["bytes"] and
            digest(python_raw) == tools_before["python"]["sha256"], "EXACT_QUALIFIED_PYTHON_FOR_ACQUISITION")
    owner.original("module-manifest.original.json", raw)
    owner.original("module-acquirer.original.py", acquisition_raw)
    output = owner.out / "official-module-acquisition"
    require(not output.exists(), "ONCE_ONLY_MODULE_ACQUISITION_OUTPUT")
    argv = [str(python), "-I", "-B", str(acquirer), str(manifest_path), str(root),
            str(output), str(owner.ctx["producer"]), MODULE_MANIFEST_SHA256, owner.ctx["runId"]]
    row, _ = owner.command("official-module-acquisition", argv, owner.ctx["producer"],
                           seconds=PRODUCTION_SECONDS)
    owner.successful(row)
    acquired = json.loads(bounded_read(output / "result.original.json", budget))
    expected = acquired.get("cacheSnapshot")
    require(isinstance(expected, dict) and set(expected) == {"files", "bytes"} and
            expected["bytes"] == MODULE_TOTAL_BYTES and isinstance(expected["files"], dict) and
            len(expected["files"]) == MODULE_FILE_COUNT, "COMPLETE_ROOT_CACHE_SNAPSHOT_REQUIRED")
    projection = {}
    for relative, observed in expected["files"].items():
        budget.check()
        require(isinstance(relative, str) and not relative.startswith("/") and "\\" not in relative and
                all(part not in ("", ".", "..") for part in relative.split("/")) and
                set(observed) == {"bytes", "sha256", "mode"} and type(observed["bytes"]) is int and
                0 <= observed["bytes"] <= MODULE_TOTAL_BYTES and
                re.fullmatch(r"[0-9a-f]{64}", observed["sha256"]) and
                observed["mode"] == (0o664 if relative.startswith("cache/download/") else 0o444),
                "EXACT_ROOT_SNAPSHOT_ROW_SHAPE")
        projection[relative] = {key: observed[key] for key in ("bytes", "sha256")}
    projection_raw = (json.dumps(projection, sort_keys=True, separators=(",", ":")) + "\n").encode()
    require(digest(projection_raw) == manifest["fullBytesHashProjectionSHA256"] and
            sum(row["bytes"] for row in projection.values()) == MODULE_TOTAL_BYTES and
            all(expected["files"].get(name) == row for name, row in metadata.items()),
            "ALL_9480_HISTORICAL_BYTE_HASH_ROWS_AUTHENTICATED")
    require(acquired.get("status") == "PASS_OFFICIAL_EXACT_9480_MODULE_FILES" and
            acquired.get("errorType") is None and acquired.get("errorCode") is None and
            acquired.get("runIdFromActualParent") == owner.ctx["runId"] and
            acquired.get("endpointAttempts") == acquired.get("requiredEndpoints") == 123 and
            acquired.get("cacheFiles") == MODULE_FILE_COUNT and acquired.get("cacheBytes") == MODULE_TOTAL_BYTES and
            acquired.get("networkUsed") is True and acquired.get("retry") is False and
            acquired.get("goTestInvocations") == 0 and acquired.get("sourceMutation") is False and
            acquired.get("credentialsReadOrSent") is False and acquired.get("dependencyContentsExported") is False and
            acquired.get("allInputIdentitiesUnchanged") is True,
            "ACTUAL_ROOT_OFFICIAL_ACQUISITION_REQUIRED")
    require(directory_snapshot(root, budget) == expected, "COMPLETE_STAGED_MODULE_SNAPSHOT")
    require(bounded_read(acquirer, budget) == acquisition_raw and bounded_read(manifest_path, budget) == raw,
            "OFFICIAL_ACQUIRER_AND_MANIFEST_UNCHANGED")
    owner.original("module-staging.original.json", {"schema": "cherri-root-go-module-staging/1",
        "manifestBytes": len(raw), "manifestSHA256": digest(raw), "sourceFiles": len(source_pins),
        "fileCount": len(projection), "totalBytes": MODULE_TOTAL_BYTES, "networkUsed": True,
        "fullBytesHashProjectionSHA256": digest(projection_raw),
        "historicalModuleAuthority": manifest["originalModuleAuthority"],
        "officialAcquisitionResult": {"bytes": (output / "result.original.json").stat().st_size,
            "sha256": digest(bounded_read(output / "result.original.json", budget))},
        "existingCacheReadOrMutation": False, "newPrivateCacheOnly": True,
        "subsequentGoTestGOPROXY": "off", "subsequentGoTestGOSUMDB": "off"})
    return expected
def read_pinned(path, expected, maximum):
    require(type(expected) is str and re.fullmatch(r"[0-9a-f]{64}", expected),
            "UNBOUND_FILE_AUTHORITY")
    before = path.lstat()
    require(stat.S_ISREG(before.st_mode) and not path.is_symlink(), "REGULAR_AUTHORITY_REQUIRED")
    require(before.st_size <= maximum, "AUTHORITY_SIZE")
    with path.open("rb") as stream:
        require(file_identity(os.fstat(stream.fileno())) == file_identity(before), "AUTHORITY_OPEN_IDENTITY")
        raw = stream.read(maximum + 1)
        require(file_identity(os.fstat(stream.fileno())) == file_identity(before), "AUTHORITY_READ_IDENTITY")
    require(len(raw) == before.st_size and file_identity(path.lstat()) == file_identity(before),
            "AUTHORITY_STABLE_SIZE")
    require(hashlib.sha256(raw).hexdigest() == expected, "AUTHORITY_HASH")
    return raw

def load_helper(directory):
    path = directory / "owned_source_process.py"
    read_pinned(path, HELPER_SHA256, 20000)
    spec = importlib.util.spec_from_file_location("full_python_qa_owned_process", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module

def file_identity(value):
    return [value.st_dev, value.st_ino, value.st_mode, value.st_uid, value.st_gid,
            value.st_nlink, value.st_size, value.st_mtime_ns, value.st_ctime_ns]

@contextmanager
def invocation_budget():
    """One absolute deadline includes verified-helper loading and all setup."""
    started = time.monotonic()
    deadline = started + PROFILE["wholeSeconds"]
    require(sys.platform == "linux", "LINUX_OWNER_REQUIRED")
    require(signal.getitimer(signal.ITIMER_REAL) == (0.0, 0.0), "NO_INHERITED_ALARM")
    previous = {}

    def prelude_signal(signum, _frame):
        raise RuntimeError("INVOCATION_DEADLINE" if signum == signal.SIGALRM else "INVOCATION_CANCELLED")

    try:
        for signum in (signal.SIGINT, signal.SIGTERM, signal.SIGALRM):
            previous[signum] = signal.getsignal(signum)
            signal.signal(signum, prelude_signal)
        signal.setitimer(signal.ITIMER_REAL, max(0.000001, deadline - time.monotonic()))
        here = Path(__file__).resolve().parent
        helper = load_helper(here)
        require(time.monotonic() < deadline, "PRELUDE_DEADLINE")
        budget = helper.WholeBudget(PROFILE["wholeSeconds"],
                                   cleanup_seconds=PROFILE["cleanupSeconds"],
                                   final_reserve=PROFILE["closingReserveSeconds"])
        # Bind the existing helper's public timing fields to the same entry
        # instant; its numeric profile and every child deadline stay unchanged.
        budget.started = started
        budget.deadline = deadline
        signal.setitimer(signal.ITIMER_REAL, 0)
        for signum, handler in previous.items():
            signal.signal(signum, handler)
        previous.clear()
        with budget:
            budget.check()
            yield helper, budget, here
    finally:
        if previous:
            signal.setitimer(signal.ITIMER_REAL, 0)
            for signum, handler in previous.items():
                signal.signal(signum, handler)

def retain_terminal(output, result, helper, budget):
    """A provisional result cannot become accepted PASS after cancellation or the deadline."""
    accepted = output / "result.original.json"
    provisional = output / "result.provisional-unaccepted.original.json"
    late = output / "result.terminal-unaccepted.original.json"
    with budget.defer():
        result["finishedAt"] = helper.utc()
        result["ownerSeconds"] = time.monotonic() - budget.started
        result["cancelSignal"] = budget.cancel_signal
        result["alarmFired"] = budget.alarm_fired
        if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline:
            result["status"] = "FAILED"
        raw = (json.dumps(result, sort_keys=True, indent=2) + "\n").encode()
        require(len(raw) <= 2 * 1024 * 1024, "TERMINAL_RESULT_BOUND")
        with provisional.open("xb") as stream:
            stream.write(raw)
            stream.flush()
            os.fsync(stream.fileno())
        observation = {
            "schema": "cherri-linux-qa-terminal-retention-observation/1",
            "resultBytes": len(raw), "resultSHA256": hashlib.sha256(raw).hexdigest(),
            "phase": "after-provisional-result-retention", "observedAt": helper.utc(),
            "ownerSeconds": time.monotonic() - budget.started,
            "cancelSignal": budget.cancel_signal, "alarmFired": budget.alarm_fired,
            "acceptedResultClaim": False,
        }
        helper.original(output / "terminal-retention.original.json", observation)
        if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline:
            result["status"] = "FAILED"
            return False
        require(not accepted.exists() and not late.exists(), "TERMINAL_NAMESPACE")
        provisional.rename(accepted)
        if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline:
            accepted.rename(late)
            result["status"] = "FAILED"
            return False
        return True

def main():
    os.umask(0o077)
    with invocation_budget() as (owned, budget, here):
        require(isinstance(SOURCE_REVIEW_PIN, dict) and
                type(SOURCE_REVIEW_PIN.get("bytes")) is int and SOURCE_REVIEW_PIN["bytes"] > 0 and
                re.fullmatch(r"[0-9a-f]{64}", SOURCE_REVIEW_PIN.get("sha256", "")),
                "GENUINE_INDEPENDENT_SOURCE_REVIEW_REQUIRED")
        ctx = exact_context()
        helper = here / "owned_source_process.py"
        raw = bounded_read(helper, budget)
        require(len(raw) == 13465 and digest(raw) == HELPER_SHA256, "EXACT_PROCESS_HELPER")
        owner = ReportOwner(ctx, budget, owned)
        source, controller = ctx["producer"], ctx["controller"]
        result = {"schema": "cherri-full14-supplement-hosted-owner/1", "status": "FAIL",
                  "source": SOURCE, "sourceTree": SOURCE_TREE, "sourceParents": SOURCE_PARENTS,
                  "sourceRef": SOURCE_REF, "sourceFileCount": SOURCE_FILES,
                  "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
                  "prospectivePlanSHA256": PROSPECTIVE_PLAN_SHA256, "prospectivePlanBytes": PROSPECTIVE_PLAN_BYTES,
                  "ordinaryCustodySHA256": ORDINARY_CUSTODY_SHA256,
                  "profileKind": "NEW_FIRST_RUN_ORIGINAL_15M_EXPORT_AND_COLLECTOR_ENVELOPE",
                  "wholeSeconds": WHOLE_SECONDS, "moduleAcquisitionSeconds": PRODUCTION_SECONDS,
                  "goChildSeconds": GO_EXECUTION_SECONDS, "collectorSeconds": COLLECTOR_SECONDS,
                  "sourceReview": SOURCE_REVIEW_PIN,
                  "goPackageSeconds": GO_PACKAGE_SECONDS, "cleanupSeconds": CLEANUP_SECONDS,
                  "closingSeconds": CLOSING_SECONDS, "processes": owner.rows, "failures": [],
                  "goTestInvocations": 0, "collectorInvocations": 0, "nativeExecuted": False, "fullCIReplacement": False,
                  "formalAcceptance": False, "remoteSourceMutation": False, "focusedGoOnly": True}
        before_source = before_controller = module_before = tools_before = git_before = None
        tool_root = None
        test_row = None
        terminal_retained = False
        owner.original("event.original.json", ctx["eventRaw"])
        owner.original("owner.original.py", bounded_read(Path(__file__), budget))
        owner.original("helper.original.py", raw)
        owner.original("workflow.original.yml", bounded_read(controller / WORKFLOW, budget))
        try:
            current = capacity(owner.out.parent)
            owner.original("capacity-before.original.json", current)
            require(current["freeBytes"] >= ADMISSION_FREE_BYTES and
                    current["availableMemoryBytes"] >= ADMISSION_MEMORY_BYTES, "ORIGINAL_RESOURCE_ADMISSION")
            require(not owner.cache.exists(), "FRESH_EXCLUSIVE_CACHE_NAMESPACE")
            owner.cache.mkdir(mode=0o700)
            for name in ("gobuild", "gomod", "gopath", "tmp"):
                (owner.cache/name).mkdir(mode=0o700)
            lock_path = owner.cache/"owner.lock"
            owner.lockfd = os.open(lock_path, os.O_RDWR | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
            owner.lock_identity = identity(lock_path)
            require(os.fstat(owner.lockfd).st_ino == owner.lock_identity[1] and
                    owner.lock_identity[3] == os.getuid() and owner.lock_identity[5] == 1,
                    "EXACT_CREATED_CACHE_LOCK")
            fcntl.flock(owner.lockfd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            owner.original("cache-ownership.original.json", {"namespace": str(owner.cache), "lock": str(lock_path),
                "identity": owner.lock_identity, "uid": os.getuid(), "exclusive": True,
                "moduleDownloadsAllowed": "official-pinned-preparation-child-only", "sharedGCPOrMacCacheUsed": False})
            controller_tree = owner.git(controller, "rev-parse", "HEAD^{tree}").decode().strip()
            before_controller = owner.snapshot(controller, ctx["controllerSha"], controller_tree, SOURCE_FILES + len(CONTROLLER_PATHS))
            require(before_controller["parents"] == [SOURCE], "SOLE_ACTUAL_SOURCE_CONTROLLER_PARENT")
            delta = owner.git(controller, "diff-tree", "--no-commit-id", "--name-status", "--no-renames",
                              "-r", SOURCE, ctx["controllerSha"]).decode().splitlines()
            require(sorted(delta) == sorted("A\t" + path for path in CONTROLLER_PATHS), "ONLY_SIX_CONTROLLER_ADDITIONS")
            owner.original("controller-before.original.json", before_controller)
            origin = owner.git(source, "remote", "get-url", "origin").decode().strip()
            require(origin in ("https://github.com/" + REPOSITORY, "https://github.com/" + REPOSITORY + ".git"),
                    "EXACT_QUALIFIED_CHECKOUT_ORIGIN")
            before_source = owner.snapshot(source, SOURCE, SOURCE_TREE, SOURCE_FILES)
            require(before_source["parents"] == SOURCE_PARENTS, "EXACT_ACTUAL_SOURCE_ORDERED_PARENTS")
            require(all(before_controller["files"].get(path) == row for path, row in before_source["files"].items()),
                    "CONTROLLER_BASE_SOURCE_EXACT")
            for name, expected in REVIEWED_SOURCE_PINS.items():
                actual = before_source["files"][name]
                require(all(actual[key] == value for key, value in expected.items()), "EXACT_REVIEWED_CONSUMER_SOURCE")
            owner.original("source-before.original.json", before_source)
            git_before = directory_snapshot(source/".git", budget)
            owner.original("git-metadata-before.original.json", git_before)
            go = Path(shutil.which("go", path=owner.env["PATH"])).resolve(strict=True)
            require(go.name == "go" and go.parent.name == "bin", "EXACT_SETUP_GO_EXECUTABLE_LAYOUT")
            tool_root = go.parent.parent
            tools_before = tool_snapshot(tool_root, budget)
            owner.original("tools-before.original.json", tools_before)
            version_row, version = owner.command("go-version", [str(go), "version"], source)
            owner.successful(version_row)
            require(version.decode().strip() == EXPECTED_GO_VERSION, "ORIGINAL_QUALIFIED_GO_VERSION")
            expected_modules = stage_authentic_module_cache(owner, before_source, tools_before)
            module_before = directory_snapshot(owner.cache/"gomod", budget)
            require(module_before == expected_modules, "AUTHENTIC_POPULATED_OFFLINE_MODULE_CACHE")
            owner.original("module-cache-before.original.json", module_before)
            argv = [str(go)] + COMMAND[1:]
            require(argv[1:] == ["test", "-count=1", "-json", "-timeout=15m", "-run",
                                "^(" + "|".join(ROOTS) + ")$", "."], "EXACT_ORIGINAL_FOURTEEN_PARENT_ARGV")
            owner.original("invocation.original.json", {"schema": "cherri-full14-supplement-original-invocation/1",
                "source": SOURCE, "sourceTree": SOURCE_TREE, "runId": ctx["runId"], "runAttempt": 1,
                "controllerSha": ctx["controllerSha"], "argv": argv, "roots": ROOTS,
                "originalCommand": COMMAND, "testSelectionChanged": False,
                "actualGoPathSubstitutionOnly": True, "fakeGithubSourceEnvironment": False})
            owner.original("environment.original.json", {key: owner.env[key] for key in
                ("GOTOOLCHAIN", "GOWORK", "GOENV", "GOMAXPROCS", "GOFLAGS", "GOPROXY", "GOSUMDB",
                 "GOCACHE", "GOMODCACHE", "GOPATH", "GOTMPDIR", "TMPDIR", "GIT_OPTIONAL_LOCKS")})
            result["goTestInvocations"] = 1
            test_row, stdout = owner.command("fourteen-supplement-parents", argv, source, seconds=GO_EXECUTION_SECONDS)
            owner.successful(test_row)
            result["collectorInvocations"] = 1
            outcomes = collect_original_supplement(owner, test_row, stdout, tools_before)
            owner.original("named-outcomes.original.json", outcomes)
            result["testCounts"] = outcomes["counts"]
            result["collectorResult"] = outcomes["collectorResult"]
            result["status"] = "PASS_FOURTEEN_SUPPLEMENT_PARENTS_AND_ORIGINAL_COLLECTOR"
        except BaseException as error:
            result["failures"].append({"stage": "qualification", "type": type(error).__name__, "message": str(error)})
        finally:
            with budget.finalizing():
                closing_groups = []
                try:
                    after_source = owner.snapshot(source, SOURCE, SOURCE_TREE, SOURCE_FILES, finalizing=True)
                    owner.original("source-after.original.json", after_source)
                    require(before_source is not None and after_source == before_source, "ENTIRE_SOURCE_UNCHANGED")
                    after_controller = owner.snapshot(controller, ctx["controllerSha"], before_controller["tree"], SOURCE_FILES + len(CONTROLLER_PATHS), finalizing=True)
                    owner.original("controller-after.original.json", after_controller)
                    require(after_controller == before_controller, "ENTIRE_CONTROLLER_UNCHANGED")
                    git_after = directory_snapshot(source/".git", budget)
                    owner.original("git-metadata-after.original.json", git_after)
                    require(git_before is not None and git_after == git_before, "ORIGINAL_GIT_METADATA_UNCHANGED")
                    module_after = directory_snapshot(owner.cache/"gomod", budget)
                    owner.original("module-cache-after.original.json", module_after)
                    require(module_before is not None and module_after == module_before, "OFFLINE_MODULE_CACHE_UNCHANGED")
                    tools_after = tool_snapshot(tool_root, budget)
                    owner.original("tools-after.original.json", tools_after)
                    require(tools_before is not None and tools_after == tools_before, "ORIGINAL_TOOLS_UNCHANGED")
                    require(bounded_read(helper, budget) == raw, "EXACT_HELPER_AFTER")
                    result["sourceAndControllerAndGitUnchanged"] = True
                    result["moduleCacheAndToolsUnchanged"] = True
                except BaseException as error:
                    result["failures"].append({"stage": "closing-identities", "type": type(error).__name__, "message": str(error)})
                try:
                    for row in owner.rows:
                        budget.check()
                        observed = owned.group_observation(row["pgid"]) if row.get("pgid") is not None else None
                        closing_groups.append({"name": row["name"], "pid": row.get("pid"), "pgid": row.get("pgid"),
                                               "sid": row.get("sid"), "observation": observed})
                        require(row["cleanup"].get("parentReaped") is True and observed is not None and
                                observed.get("state") == "ABSENT", "FRESH_OWNED_GROUP_ABSENCE")
                    owner.original("groups-closing.original.json", closing_groups)
                except BaseException as error:
                    result["failures"].append({"stage": "group-closure", "type": type(error).__name__, "message": str(error)})
                try:
                    if owner.lockfd is not None:
                        lock_path = owner.cache/"owner.lock"
                        require(identity(lock_path) == owner.lock_identity and
                                os.fstat(owner.lockfd).st_ino == owner.lock_identity[1], "EXACT_OWNED_CACHE_LOCK_AFTER")
                        fcntl.flock(owner.lockfd, fcntl.LOCK_UN)
                        os.close(owner.lockfd)
                        owner.lockfd = None
                        owner.lock_released = True
                    owner.original("cache-release.original.json", {"lockReleased": owner.lock_released,
                        "identity": owner.lock_identity, "cacheRetained": True, "foreignCacheMutation": False})
                except BaseException as error:
                    result["failures"].append({"stage": "lock-closure", "type": type(error).__name__, "message": str(error)})
                if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline:
                    result["failures"].append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE", "signal": budget.cancel_signal})
                result["elapsedSeconds"] = time.monotonic() - budget.started
                result["ownedGroups"] = len(owner.rows)
                result["minimumCapacity"] = owner.minimum
                result["cacheLockReleased"] = owner.lock_released
                result["allOwnedGroupsClosed"] = all(row["cleanup"].get("parentReaped") and
                    row["cleanup"].get("after", {}).get("state") == "ABSENT" for row in owner.rows)
                if result["failures"] or not result["allOwnedGroupsClosed"] or not owner.lock_released:
                    result["status"] = "FAIL"
                try:
                    terminal_retained = retain_terminal(owner.out, result, owned, budget)
                    if terminal_retained:
                        seal(owner, result)
                except BaseException as error:
                    terminal_retained = False
                    result["status"] = "FAIL"
                    with budget.defer():
                        owner.original("artifact-seal-failure.original.json", {
                            "schema": "cherri-full14-supplement-seal-failure/1",
                            "type": type(error).__name__, "message": str(error),
                            "existingOriginalsPreserved": True, "formalAcceptance": False})
                finally:
                    with budget.defer():
                        if (not terminal_retained or budget.cancel_signal is not None or
                                budget.alarm_fired or time.monotonic() >= budget.deadline):
                            for name in ("result.original.json", "artifact-manifest.original.json",
                                         "artifact-summary.original.json"):
                                path = owner.out / name
                                if path.exists():
                                    path.rename(owner.out / (name + ".terminal-unaccepted"))
                            terminal_retained = False
                            result["status"] = "FAIL"
        successful = False
        try:
            budget.check()
            require(budget.cancel_signal is None and not budget.alarm_fired,
                    "TERMINAL_CANCEL_OR_ALARM")
            print(json.dumps({"status": result["status"], "source": SOURCE,
                              "result": str(owner.out/"result.original.json"),
                              "testCounts": result.get("testCounts"), "formalAcceptance": False}))
            budget.check()
            successful = terminal_retained and result["status"] == "PASS_FOURTEEN_SUPPLEMENT_PARENTS_AND_ORIGINAL_COLLECTOR"
        finally:
            with budget.defer():
                if (not successful or budget.cancel_signal is not None or
                        budget.alarm_fired or time.monotonic() >= budget.deadline):
                    for name in ("result.original.json", "artifact-manifest.original.json",
                                 "artifact-summary.original.json"):
                        path = owner.out / name
                        if path.exists():
                            path.rename(owner.out / (name + ".final-unaccepted"))
                    successful = False
        return 0 if successful else 1
if __name__ == "__main__":
    raise SystemExit(main())
