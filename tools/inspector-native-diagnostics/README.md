# Original Inspector witness stack diagnostic

The actual copied-native-graph witness timed out after 12.83 seconds with no
stdout in native phase 03. The original failure receipt is
`479e5de945992df46e54b7703451f020836141a987e6da5b2cf2d0f2eff8bc19`.
The retained system-log query was empty, so the stalled call is unknown.

This tool reuses the existing original executable, source and four exact input
byte streams. It does not build, boot, import, run a workflow or invoke the
Inspector verifier. During one original 12-second invocation it finds an actual
new process by its complete executable path. An existing match refuses before
execution; multiple new matches prevent sampling. Unreadable process IDs remain
explicit. It performs at most one one-second Apple `sample` command, bounded to
three seconds, and retains its original output. A sampling error does not erase
or shorten the native process observation. The total native envelope remains
16 seconds. No timeout is increased and no acceptance guard is changed.

## Execution boundary

The tool requires macOS, the original already-Booted isolated device, immutable
original byte pins, a device lock, and a separate fresh capacity/ownership
admission from the active coordinator's actual observations. The tool does not
create admission evidence or treat unknown processes as idle. The admission
schema is `cherri-inspector-stack-diagnostic-admission/1`; fields are `scope`
(`one-original-witness-with-one-stack-sample`), `host`, `deviceUdid`,
`deviceLeaseOwned`, `capacityAccepted`, `observedUTC`, `executable`,
`originalWitnessSource`, `inputs`, `output`, `deviceLock` and `devicePlist`.
It must be at most 90 seconds old and bind the exact output path and host.
The capacity and lease observations themselves are retained beside this file.

The only CLI is `python3 -B sample_owned_witness.py --admission ACTUAL_JSON
--out NEW_OWNED_DIRECTORY`. There is no CLI override for executable/input pins,
fixture name, device, native timeout or sampling frequency.

The output remains diagnostic evidence. Even a zero native exit never grants
original-import, copied-model, AX, Inspector or product acceptance. Subsequent
acceptance still requires the original verifier and genuine native evidence.
A sample identifies actual thread frames at the sample interval, not by itself
the cause of an earlier timeout. No Apple sample has run at this source freeze.

## Focused qualification

Six process-lifetime controls passed once on Linux. They use actual isolated
Python children and clearly marked synthetic process inventories/sample bytes:
existing process refusal before invocation, preservation of a nonzero child and
its full stdout, bounded timeout/reaping, refusal to sample ambiguous matches,
retention of a failed sample without shortening the native process, and a single
unique sample with exact retained bytes. These are not Apple observations.
Receipt and source hashes are in `qualification.json`. The original witness,
verifier, collector, generated Swift harness and all old tests remain unchanged.

## Delayed simulator launch correction

The original phase timed out with exit 143 and no sample. Its preserved kernel
and simulator log records show that the dispatch began at 19:15:35.776 UTC on
2026-12-06, while the exact witness image reached the launch path at
19:15:40.685 UTC, about 4.908 seconds later. The original observer stopped
searching after one second. The log establishes that observation defect; it
does not establish the native call responsible for the timeout.

The corrected observer searches for seven seconds within the same twelve-second
native cap. Five seconds remain reserved for the original three-second sampler
cap and its two one-second cleanup waits. The sixteen-second whole envelope,
original executable and input pins, device admission, lease checks, one-shot
sampling, and every acceptance flag are unchanged.

Each scan now records its actual timestamp. Before sampling, the uniquely
matched executable must have the caller's UID and a kernel creation time no
earlier than this dispatch. Two immediate identity reads must agree. Each read
binds the complete path to matching kernel PID, UID and creation-time records.
A reused PID, a different image, unreadable identity, pre-existing process,
ambiguous match or exhausted sampling reserve refuses sampling. There is no
fallback to a process name or a guessed PID.

The public Darwin proc_bsdinfo interface and PROC_PIDTBSDINFO selector were
checked against the installed macOS SDK and Apple's published source:
https://github.com/apple-oss-distributions/xnu/blob/main/bsd/sys/proc_info.h

The twelve portable controls in routing-qualification.json include the original
six unchanged test methods and six new routing/identity controls. The delayed
launch case failed against the original implementation, then passed against the
correction. These use synthetic inventories and real isolated Python children;
they are not Apple workflow evidence. A separate read-only check on macOS
verified the 136-byte ABI and stable kernel identity against the observer's own
PID, UID and ps executable path. Python's launcher path differed from its loaded
image, so an initial comparison with sys.executable was rejected and retained.

No witness was invoked for this correction at the source qualification point.
The native timeout, copied-model gate and genuine Apple AX acceptance remain
open until the original guarded native phase records new evidence.
