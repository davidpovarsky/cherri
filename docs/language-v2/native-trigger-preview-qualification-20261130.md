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
