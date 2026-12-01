# Fresh native trigger identity admission

This adapter prepares a **nonexecuting, import-identity-only** profile for the
central Apple owner. It reuses `shortcut_library_identity.py` for strict JSON,
source/device context, typed action graphs, original import binding, and current
library observation. It does not compile, sign, query Apple databases, enable an
automation, run a shortcut, or grant runtime acceptance.

## Original inputs and offline CLI

The separately SHA-pinned request uses
`cherri-fresh-trigger-admission-request/1`. Its exact file roles are
`fixtureManifest`, `compiler`, `compilerReceipt`, `source`, `unsigned`,
`signed`, `signingSidecar`, `context`, `before`, `after`, `dispatch`,
`binding`, `importResult`, and `current`. Each local file has an absolute,
canonical path and an exact SHA-256. `supportingFiles` explicitly relocates every
referenced original compile/sign log and, for Legacy, the additional original
producer records. Archived path strings remain metadata and are never followed.

Only the two observed `cherri-native-associated-entity-fixture/1` notification
manifest variants are admitted. Their original direct or `runuser` command
records must identify the same absolute `cherri` compiler, exact compile arguments,
and existing HubSign signing arguments. Source, compiler, signed sidecar, native
acknowledgment, stored action graph, new row/UUID, and current observation must
agree. Header validation is explicitly `AEA1_HEADER_PASS`; it is not a native
execution result.

Run from the repository root, replacing every placeholder with actual owner pins:

```sh
python3 -B tools/shortcuts-simulator-qa/fresh_trigger_fixture.py \
  --request /absolute/request.original.json \
  --request-sha256 REQUEST_SHA256 \
  --output /absolute/new-profile.json \
  --compiler-source COMPILER_COMMIT_SHA \
  --harness-source BUILT_HARNESS_COMMIT_SHA \
  --controller-source CONTROLLER_COMMIT_SHA \
  --run-id OWNED_RUN_ID \
  --simulator-udid ACTUAL_SIMULATOR_UDID \
  --name FRESH_OWNED_NAME \
  --nonce FRESH_NONCE \
  --compiler-sha256 COMPILER_BINARY_SHA256 \
  --compiler-receipt-sha256 ORIGINAL_COMPILER_RECEIPT_SHA256
```

The name starts with `cherri-pro02-` and contains the compiler's first eight
commit characters and the fresh 32-character lowercase hexadecimal nonce.
Historical compiler sources and all four recorded historical entity nonces are
rejected. The simulator UUID is canonical uppercase. Independent CLI pins must
match the pinned request; the request cannot override them.

The output must not exist. Success writes compact, sorted UTF-8 JSON without a
trailing newline and prints `IMPORT_IDENTITY_ONLY PROFILE_SHA256`. Its schema is
`cherri-fresh-native-trigger-profile/1`. The original current-observation
freshness limit remains 120 seconds. All execution and acceptance flags are false.

## Native consumer and selectors

Root supplies these independent test-process environment values:

| Variable | Required value |
|---|---|
| `CHERRI_FRESH_TRIGGER_PROFILE` | Absolute profile path |
| `CHERRI_FRESH_TRIGGER_PROFILE_SHA256` | Exact profile-byte SHA-256 |
| `CHERRI_FRESH_TRIGGER_COMPILER_SOURCE` | Actual compiler commit |
| `CHERRI_FRESH_TRIGGER_HARNESS_SOURCE` | Actual built harness source commit |
| `CHERRI_FRESH_TRIGGER_CONTROLLER_SOURCE` | Actual host controller source commit |
| `CHERRI_FRESH_TRIGGER_RUN_ID` | Owned run ID |
| `CHERRI_FRESH_TRIGGER_SIMULATOR_UDID` | Actual destination UUID |
| `CHERRI_FRESH_TRIGGER_NAME` | Exact fresh name |
| `CHERRI_FRESH_TRIGGER_NONCE` | Exact fresh nonce |
| `CHERRI_FRESH_TRIGGER_OUTPUT` | New absolute output directory for the UI case |

The synthetic native consumer controls are
`CherriSimulatorQAUITests/FreshTriggerFixtureProfileTests` (12 methods).

The two separate UI selectors are:

- `CherriSimulatorQAUITests/FreshTriggerFixtureAdmissionUITests/testFreshProfileIsolationWithOwnedCleanup`
- `CherriSimulatorQAUITests/FreshTriggerFixtureAdmissionUITests/testDisableFreshOwnedAutomation`

Both register teardown before UI access, require the seven explicitly named
historical automations to be present and OFF, and identify the fresh target by
its exact unique label/name. The isolation selector requires the target to start
OFF. Teardown only disables that fresh target if its observed toggle is ON.
Historical toggles are never tapped. An existing output directory is rejected.

The original ten-second transition/toggle limits, twelve-page row-search bound,
and 240-second case allowance are retained. AX snapshots, screenshots, admission
receipts, and either cleanup success or cleanup failure are written without
overwriting. These receipts assert no automatic event or runtime success.

## Verification scope and remaining work

The original 26 synthetic host controls passed in `controls-01`. Root then
applied the actual callback-input binding, output-directory guard, and three
additional host controls; `controls-02` records 29 host controls passing, exit 0.
Those originals remain in the owner's `evidence/native-events-admission-01`.
The 29-control receipt SHA-256 is
`602e66dc332c72ee422d3a46d07203aa2bb34e70754b91a82c82ade4de97965f`.

That receipt binds the host module
`f4afbced4aadbd542f1346eb7a899bae8e900998d293d76465d26b980562b55c`
and host controls
`6831a84300d7d197c2e27eabedf1e9c26d173365dc6c5cef0e0a15f6405048e5`.
Its Swift hashes precede the separate fourth-historical-nonce consumer fix.
No unchanged host suite was replayed for that Swift-only correction.

At this source handoff, all 12 synthetic Swift methods and both UI selectors
remain **NOT_RUN on Apple**. Compilation, import, and automatic event execution
are separate evidence tiers. The host controls use temporary synthetic inputs
and carry no Apple evidence authority.

App-open/app-close metadata routing recognizes the Receiver and Notebook bundle
identities, but full admission deliberately rejects those cases because their
original producer manifest format has not been recovered. Notebook notification
entity support is not admitted. No configuration supplies missing producer
evidence, and no profile grants permission to execute a trigger.
