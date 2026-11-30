# Native trigger preview: component qualification, 2026-11-30

This checkpoint records completed implementation and component observations. The
intended version is `v2.3.1-p10r15-trigger-preview.1`; no release, main merge,
remote-service promotion or complete Stage 1 acceptance is asserted here.

## Source and implementation

The shared registry and codecs began in
`410b412dd90b992c525d12de4734856b52ef0241`; all 28 named families and typed
conditions/recurrence were added in `e4ce15686b78ff60f637de52453898f31162cb59`
and `54131fde571b3b9b9e03860fb5b18add80a74ede`.
Both frontends use that registry. Later commits add nine witnessed native input
families, typed notification properties including Associated Content, natural
trigger import, preserved UUIDs, explicit macOS Date routing and discovery
metadata generated from the same source. Local-resource selection remains an
Apple device configuration and permission step.

The integrated component source is
`7a193ac89d663dabd748711302cdc5aadd7ed1f5`, tree
`dfd1ee253cf9e9acdbfc7a9c3dc4b4b2398b8fd7`. Later integration
`addddc9592d11b572b7b5e32c59e385f81b61877` adds CI/dependency fingerprint
coverage, documentation consumers, reviewed native QA and Skill instructions.
These later commits do not inherit a new exact-source test result from 7a193ac8.

## Actual compiler and dependency tests

Original receipts and losslessly compressed JSONL/raw-log streams are in
[candidate component evidence](../apple-runtime/triggers-27/candidate-component-20261130/manifest.json).

| Observation | Exact scope | Actual result |
|---|---|---|
| Integrated trigger, metadata, LANG002 and native-Date regression | Clean 7a193ac8; six Go packages; 56 top-level groups | 406 named PASS, zero FAIL/SKIP |
| Shared Date serialization RED | 85763ba3 plus 13 exact changed-file hashes in the original receipt | 7 PASS, 10 FAIL; the failure exposed binary Date precision loss |
| Shared Date serialization GREEN | 85763ba3 plus the receipt's 66 changed-file hashes | 21 PASS, zero FAIL/SKIP |
| Local plist module regression | 85763ba3 plus the receipt's 67 changed-file hashes, including final finite/range guards | 484 PASS in 25 groups, zero FAIL/SKIP |
| Existing fingerprint closures | Original agent commit 24421e5d, adopted as f1f45ac0 | Four focused tests PASS after seven actual RED failures; source add/change/remove invalidates receipts |

The dependency source is the pinned howett.net/plist v1.0.1 replacement in
`third_party/go-plist`, with the original license and file hashes retained.
Only the existing binary Date encoder/parser production paths are corrected.
The shared serializer uses binary Dates when XML would lose fractional seconds,
and rejects values that binary roundtrip cannot represent exactly. It does not
introduce a second plist engine, tolerance-based Date comparison or a raw
preservation substitute for typed triggers.

The Nix vendor computation reproduced the previous pinned vendor hash before
calculating the final replacement hash
`sha256-vMNKveNbPSTNh0tUh2AzGY6aoDucHhr0fUrGSFjoZI8=`.
The original baseline and final calculation receipts are retained. This is a
verified vendor/NAR calculation, not an executed Nix build; the actual Nix lane
remains required.

## Apple observations and their boundaries

Native discovery, input/property and Foundation Date witnesses are retained in
`docs/apple-runtime/triggers-27`. The Foundation witness shows that native XML
rejects fractional/offset Date text while native binary preserves the tested
fractional Date. Discovery or object serialization does not establish event
execution.

An ordinary Apple-UI-created Text control ran and returned the exact
38-byte `CHERRI_QA_NATIVE_TEXT_CONTROL_20261130` payload (SHA256
`6bda550c54028f12e65fad65196e1353dc0c6b7571c497847b37293377e732f6`).
The QA receiver separately obtained normal notification permission and delivered
one synthetic notification with one PNG attachment. Neither observation proves
that an imported automation fired or carried its Associated Content.

Two newly compiled 7a193ac8 fixtures were signed through the existing Cherri
HubSign route and transferred to the Mac with their source, unsigned and signed
hashes verified. Signed plain fixture SHA256:
`96ff2f78d2470ccfa3be44a1534938db4b4c62e04ff057f4c1b5d2fd1fd707bb`.
Signed notification-input fixture SHA256:
`0bb2080b0ac7d310d9031133dc5db21776cb73930cf0024eb33e8c734ee76c55`.
The plain fixture was genuinely added after exact-name absence, and its unique
library UI check passed. The strict stored-graph gate then failed
`LIBRARY_STORED_ACTIONS`: the cached `ZACTIONCOUNT` is zero although the actual
stored action array has one action and is typed-equal to the emitted source.
No strict-harness runtime was dispatched. This failure also occurs without
triggers and remains open for an original-Apple export comparison; the gate has
not been relaxed. Notification import and automatic-event results remain open.

The native event receiver uses a prearmed exact nonce/name and separate
automation-event endpoint. It rejects malformed, duplicated and decorated
inputs. Its receipt explicitly leaves caller identity and automatic-trigger
verification false; independent native event chronology is required. The three
contract tests passed on QA source
`1f0aaa39ff5ec62bc449488d894c05933b368e07`. A separate UI preparation failed
on an ambiguous navigation selector before new import dispatch. Reviewed
`deddc1a5f30d2bed1c36d01f5a1034d99e3156fe` fixes that selector; its four-test preparation follow-up passed. This preparation
result is separate from the later stored-graph failure.

## Release and consumer work still required

Freeze one clean compiler source, regenerate the original raw505/C0/C1/C2
evidence chain, execute all 56 existing release gates and current full CI, and
complete the applicable native tests. Preserve every original failure and
external boundary. The new trigger reference is included in the five-page
documentation/iOS/Skill consumer contract, with all 39 required artifacts.
Final compiler/docs/Skill pins, installed and public consumer proofs, signed
packages, main/release promotion and rollback verification must refer to their
actual published tuple. No count from the historical 179-case report is updated
by this component checkpoint.

## Frozen-source follow-up: original evidence chain

The later frozen compiler is ed1c242afe3c9150ae667d85297c7df1eac6cd9d
(C_CODE/C0), published on proof/cherri-stage1-ed1c242a-20261130.
Its clean stamped Linux/arm64 compiler SHA-256 is
cb6109b510e6503745f841c1165ef41bd4207fc73bcc3c9c408280eb7597b52e;
the matching migration tool is
bda70be81b971d2fd080b195709642bf6bf5efeb0c862c50bbda221003e926f9.
Both record the actual frozen Git source and vcs.modified=false.

[Original measurements and independent intakes](evidence/p15-trigger-preview-ed1c-20261130/manifest.json)
retain fresh raw505 execution, generation/verification steps and original
failed observations. Fresh raw bytes equaled tracked bytes, so C0 remains
C_CODE without a manufactured no-op commit. The actual chain is:

| Step | Source or adoption | Measured result |
|---|---|---|
| Raw505 / C0 | ed1c242a | 505 entries,497 callable plus8 constructs; seven execution counters505; parameter505/0;925 raw inputs and911 dependencies |
| Seven derived ledgers / C1 | 8ee7c6ae | Actual generator120.79s; all22 original checks passed; independent source/sample review accepted |
| Canonical contract refresh / C2 | 8f942a14 | Actual refresh58.83s on C1;505 rows and14 evidence dimensions; canonical --verify passed after adoption |
| Actual56 / C3 | 192179cd | Measured on C2:55PASS,zeroFAIL,R22 BLOCKED_PLATFORM on Linux; independent24-check intake accepted |
| Metadata verification | clean C3 | Every recorded source is an ancestor and the911-file dependency fingerprint matches |

The dependency fingerprint is
8bc1496e3f3c782b27819aa2d3d22af132efd2cf583f9797aa7b44f11ca1cf6a.
R23 now passes the reviewed protected-iOS evolution check; its earlier failed
baseline is retained. This source observation does not execute iOS.

Documentation d0b97964c05f26ed851fc29d03d38c02e65fc02f was published and
[hosted run46342645822](https://github.com/davidpovarsky/cherrilang.org/actions/runs/46342645822)
passed on that exact Docs/compiler pair:50 runnable and3 diagnostic snippets,
17 Go identities,20 reference controls,14 cache/negative controls,9 rendered
site/search controls,111 local links,28 trigger families and505 actions plus
16 macros. The525 reference-only fragments receive no execution credit.
The Skill manifest now pins that actual tuple and its measured fingerprints.
These are source pins, not a claim of an active installed remote release.

The exact C_CODE plain fixture was genuinely added through Apple UI and its
official x-callback returned the expected32 bytes with SHA-256
0075fa83590ab40ab5c1e0e4c422ca565658a4e9a8198f31a9e9eb64beab50a9.
The receiver self-test was false. The closed native packet retains the
cached-count failures even though stored action payloads match.
The corrected notification specimen uses the existing typeOf action;
getType correctly means Get File of Type and was a fixture-authoring mistake.
This retained checkpoint does not certify subsequent automatic-event work.

Full hosted CI, applicable native events, installed consumers, public release
and rollback remain required. The source-dependent evidence chain is complete;
Stage1 and the historical179 remain open at their actual scope.

## Current CEC7 successor checkpoint

The current compiler qualification source is
`cec7e9d597bae4291cdbb2f02e3ab89c00979eb0`; its documentation source is
`b6578b2a3227e5b7dddfcf4620d289555b45580f`.
The earlier sections and the ed1c packet above are historical observations and
retain their original source identities and failures.

[The CEC7 packet](evidence/p15-trigger-preview-cec7-20261130/README.md)
contains the new original measurements and independent intakes. Its source
chain is C_CODE CEC7, C0 metadata consumer 5719394f, C1 983d4e8b, C2 50f40c36,
and C3 4c4c215d. The raw run was performed on CEC7; C0 adoption reused its exact
deterministic output bytes without manufacturing a no-op evidence commit.

All seven local catalog counters are 505, with 497 callable actions and eight
constructs. The new closure contains 926 raw inputs and 912 dependencies,
fingerprint `092fe31c21421f21cdbb699f41b30e7cbe992a311a6ed74308354749b1cf93c9`.
The seven derived ledgers, three canonical contract outputs, canonical
verification, and actual56 results were independently accepted. All 56 gates
ran on C2 in 170.02 seconds: 55 PASS, zero FAIL, and R22 BLOCKED_PLATFORM on
Linux. The blocked native gate is not counted as a pass. C3 metadata verification
passed with the original ancestry and fingerprint rules.

The macro gate ran all three original steps on clean C3: 22 compiles,
98 causal controls, 12 LABEL graphs, 410 LABEL controls, and 61 verifier cases
passed. Independent intake accepted all 34 joins. This structural result leaves
the 11 full macro requirements OPEN and supplies no Apple runtime credit.

The CEC7 Linux/arm64 compiler SHA-256 is
`a7dd8f6dec5cac9b42dcaf7b869665c2a0d580f0662bdaee6c36f772f78ea4a8`;
the migration tool is
`464845e768679dc2f5cf2a0686edc39179fbfbee27891600209e19f591abd3db`.
Both have the actual clean CEC7 build provenance. The Skill manifest pins CEC7,
D2, and their measured schema, codec, and macro fingerprints. The trigger
catalog is bound by the exact compiler source.

The exact D2 pair passed
[hosted run46372745759](https://github.com/davidpovarsky/cherrilang.org/actions/runs/46372745759):
50 runnable and three diagnostic snippets, 17 Go identities, 20 reference
controls, 14 cache/negative controls, nine rendered-site controls, and 111 links.
The catalog remains 505 actions, 16 macros, and 28 trigger families. Reference-only
fragments receive no execution credit.

Fresh signed S2 notification fixtures have separate actual Apple import/event
packets for V2 and Legacy. The public owned AppEntity observations carry the
exact 781-byte PNG; their independent causal intake remains a distinct release
input. Stored/native action graphs, cached-count discrepancies, normal Apple
permissions, original failed observations, and cleanup are preserved separately.
These fixtures do not prove runtime coverage for all 28 families.

At this source checkpoint, no main merge, release, live remote promotion,
website deployment, or TestFlight delivery is asserted. Full hosted CI on the
final consumer source and actual installed-consumer/rollback qualification
remain necessary. The approved execution plan permits an honestly labeled
isolated preview while unrelated main or physical-device gates remain blocked;
it does not permit reducing those gates or claiming full Stage 1 or final179.
