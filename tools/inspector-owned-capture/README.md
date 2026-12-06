# Owned Inspector capture

This adapter completes one previously missing path: a newly authored synthetic
shortcut can be compiled, signed, imported into a newly allocated iPad simulator,
and observed through the project's original XCTest collector. It then passes the
retained observations to the unchanged Inspector. The wrapper does not implement
a replacement compiler, import observer, plist mapper, renderer, or runtime.

The source is an isolated child of Inspector PR29,
6506154c32dbca375016dfd22bee1fe3c1dd3c3d. Only this directory changes.
The original collector, generic import observer, exact library identity module,
owned-device selector, QA project and Inspector remain byte-identical.

## What a positive result means

The fixture has 28 original anchor text calls, repeated identical cards,
Hebrew/Unicode, If/Otherwise, Repeat and Menu groups. The actual native action
count is read from the new compiler output. No workflow is run.

There are three separate results:

* The generic original import protocol submits exactly an absent-name import
  and finish. It never submits runtime or replacement commands. A successful
  UI acknowledgment also needs a successful dispatch process and the original
  before/after database binding: one new UUID, exact name, timestamps, and the
  complete typed stored action graph matching the compiled file.
* The unchanged test02 collects actual sanitized AX nodes, viewport screenshots
  and scrolling. Its final foreground assertion alone is insufficient. This
  adapter independently checks exact run/name, editor identity, retained AX,
  every screenshot hash/page/count/viewport, and top/bottom anchors observed on
  distinct pages. Capture completeness is separate from parameter correctness.
* The unchanged Inspector decides mapping and parameter evidence. Its
  NEEDS_REVIEW, hidden, ambiguous and mismatched results remain intact. A parsed
  expected action tree is COMPILED_PLIST / NOT_OBSERVED, even when the capture
  phase completes.

The original hosted-import whitelist remains intact. This fixture instead uses
the original general DifferentialImports command protocol, which accepts an
explicit engineering fixture name with its absence/replacement guard.

## Source and device identities

The original QA baseline commit, actual child build/controller commit and
compiler commit are distinct provenance fields. The frozen QA files are checked
against the original baseline and rehashed before and after each phase.
The reused PR48 compiler is a466b1cdfce679a9e87d050623ea0a05dd0b293f,
binary SHA256 f004beb7d4ce47a361928e60c17d5f1fc0d9a0c6f936e442139c32749a8ef157.
The original binary and its source namespace are read-only.

A real task allocation must bind this agent, host, run and one newly named
iPad mini A17 Pro / iOS27 device before freeze. The wrapper refuses an existing
device of that name. It retains the actual creation output and uses the original
owned-device selector on current inventories before later device operations.
It never boots, shuts down, erases, changes settings on, or substitutes a foreign
device. No permission, account, key or global simulator setting is changed.

## Running the bounded phases

Create the allocation JSON outside the repository with schema
cherri-owned-inspector-allocation/1, task 1221197106347577, the real agentId,
baseCommit, ownedPrefix, actual host, runId, compilerBinary, runtime,
deviceType and deviceName matching the allocated lane. Commit the source first;
freeze deliberately requires the authentic child commit used for the build.

Run:

~~~sh
python3 tools/inspector-owned-capture/capture_owned.py freeze \
  --repository /absolute/isolated/source \
  --run-root /absolute/private/create-only-run \
  --allocation /absolute/private/allocation.json

python3 tools/inspector-owned-capture/capture_owned.py phase compile \
  --run-root /absolute/private/create-only-run \
  --admission /absolute/private/current-compile-capacity.json
~~~

Continue explicit sign, build, device, boot, import, capture and inspect phases
in order. Every phase requires a fresh measured source/run/host-bound capacity
receipt, actual foreign producer and unknown-PID inventory, no exact lease
conflict, foreign disk growth and memory reserve, and at least a 6GiB disk floor.
A resource receipt does not itself grant authorization. The original project
coordination record is still required. Build runs with one job and its own
DerivedData/module cache; original harness sources are staged byte-for-byte
outside the source checkout before xcodegen.

Accepted phases cannot be replayed. A failed phase keeps its own receipt,
streams and partial artifacts; a later correction uses a new attempt number.
Each process group belongs to the wrapper's new Popen and only that group may
be terminated on its finite deadline. Child environments remove inherited
Cherri runtime requests before passing the explicit import/capture flags.

## Evidence custody and limits

Original AX, screenshots, signed files, library blobs, xcresults and streams
remain in the private run directory. Hash-bound manifests and reviewed,
non-sensitive qualification summaries can be published separately. Do not
publish the original private captures automatically.

The focused Python controls use explicitly synthetic AX and PNG headers to
test rejection of false capture claims. They are not native observations.
The two process controls run actual local child processes, and prove only
bounded process/stream handling. No old Inspector or primary full suite is
replayed by this adapter.

This one-fixture simulator component does not close the full Inspector,
physical-device, Legacy/V2 matrix, primary native, runtime, CI, or release
requirements. Native parameters unavailable to AX remain unverified.


## Corrected dispatch and explicit preparation continuation

The first actual import attempt exposed a caller defect: its URL dispatch receipt
declared 120 seconds. The unchanged original
`XcodeProject/Shared/DifferentialImportTiming.swift` consumer requires exactly
`DeliveryBudget.differential == 60`. The caller now returns that exact budget
and refuses to launch when fewer than 60 seconds remain in its phase. It does
not expand the original native deadline or change the original test.

A corrected controller can use a new run and a separate repository while
retaining the already accepted preparation. Supply all three optional freeze
arguments together: `--parent-run`, `--parent-checkpoint`, and
`--parent-checkpoint-sha`. The checkpoint must be the previously retained,
hash-bound `cherri-inspector-preparation-checkpoint/1` document. This supports
one direct continuation; recursive continuation chains are refused.

The child references the exact parent compile, signing, build and device
receipts. It verifies the original freeze and checkpoint, every parent input,
source ancestry, the unchanged QA and fixture bytes, the compiler bytes, the
full signing provenance, staged harness files, the complete retained app
product set, the test specification, and the original device owner. These are
references to earlier work; no child PASS receipts are manufactured. Adopted
phases cannot be replayed. Boot, import, capture, inspection and native
acceptance are never adopted.

The original built harness commit and device owner source/run stay unchanged.
The new controller commit, run and nonce are explicit. Native capture receives
the actual built harness commit; the library binding separately records the
compiler, built harness and controller identities. Parent sources, artifacts,
receipts and device data must remain available and byte-identical throughout
the continuation. Existing library absence, import identity and capture gates
still run before any native observation is accepted.

The additional Python controls use explicitly synthetic files and do not claim
Apple observations. The Foundation witness compiles the unchanged original
Swift timing consumer and reads the actual failed dispatch receipt plus a
candidate receipt whose timeout is produced by the corrected caller. It does
not invoke Shortcuts or XCTest. Native success still requires a separate
actual import and capture.
