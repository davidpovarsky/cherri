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
