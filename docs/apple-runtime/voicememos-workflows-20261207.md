# Voice Memos folder and recording workflows

Four public native workflows extend the shared Cherri action factory and its
generated schema/catalog/documentation. The existing 713 catalog objects remain
exact; the candidate catalog contains 717 definitions.

| Cherri call | Original outer action identifier | Required wire parameter |
| --- | --- | --- |
| deleteVoiceMemosFolders(folders) | com.apple.VoiceMemos.DeleteFolder | entities: array of RCFolderEntity |
| deleteVoiceMemos(recordings) | com.apple.VoiceMemos.DeleteRecording | entities: array of RCRecordingEntity |
| openVoiceMemosFolder(folder) | com.apple.VoiceMemos.OpenFolder | target: RCFolderEntity |
| selectVoiceMemo(recording) | com.apple.VoiceMemos.SelectRecording | target: RCRecordingEntity |

The public call names and labels are Cherri API names. Native identifiers and
wire keys are the exact installed declarations and ToolKit registrations.
All four parameters are required. No output, parameter default, installation
flag or numeric platform minimum is invented. DeleteFolder, OpenFolder and
SelectRecording reject an explicit watchOS target, matching the original
obsoletedVersion annotation.

## Native input contract

The original finite Mac observation accepted four descriptors and fourteen
parameter states. Each parameter accepts supplied ActionOutput, ExtensionInput
or Variable attachments; the two collection fields also accept an explicit
empty array. The compiler rejects missing/nil parameters, text masquerading as
a native identity, nonempty fabricated entity arrays, dictionaries and
unqualified dynamic references. The existing six Voice Memos definitions retain
their original contracts.

Source, registration, helper class, descriptor, state and custody pins are in
[testdata/apple-voicememos-workflows-native/README.md](../../testdata/apple-voicememos-workflows-native/README.md).
This observation used synthetic carriers. It executed no action and queried no
recording/folder data.

## Qualification on 2026-12-07

The original Go compiler, schema generator and documentation generator passed.
All 713 prior catalog objects were compared exactly. The 717-action catalog
SHA-256 is 974207e8763c04454cc7f66e3b859768d84076afb8799e88f82532c2c30d34c9.

Eight focused parent tests passed, with 344 distinct named pass events, no
failure, no skip, and no replay of the accepted Notes suite. They cover the
pinned original evidence, canonical/generated metadata, all three reference
kinds, explicit empty arrays, invalid values, availability, unknown metadata
preservation and the unchanged original C0 per-entry executor.

Actual CLI qualification performed 34 commands and 16 strict full typed-root
comparisons: two authoring modes, XML and binary input, hybrid and lossless
import, and Legacy/V2 output. All four native actions received NATURAL_VERIFIED
in the applicable hybrid plans. An additional eight CLI commands passed four
semantic whole-graph comparisons. The original comparator permits only UUID
bijection and nonsemantic output-label normalization for semantic imports; it
does not omit headers, parameters, action order, types or other root data.
The source example retains one earlier-producer edge and two native-field
ShortcutInput references. Legacy emits five total actions; V2 also retains its
original Nothing action. The full graphs, including that action, are compared.

Build01 compiled its preschema CLI and emitted the catalog successfully, then
failed in the orchestration audit because the JSON envelope was read as an
array. Build02 corrected that controller input reader and reused the exact
existing catalog and producer output. The initial failure is retained; no
product assertion, expected graph, compiler timeout or test selection was
weakened.

Original receipts are retained under
/mnt/development/cherri-continuous-apple-voicememos-11243ca6/evidence.

| Receipt | Actual status | SHA-256 |
| --- | --- | --- |
| build01 | FAILED | ce2b6166856b7d161b0281c993697ee1c9c1a2f5fff2693a64e7bffeeaa0341c |
| build02 | PASS | 5844793793a870f90ea776a18fd723b70db5dc64cc658e50398400bdd9905070 |
| scoped01 | PASS | 4b374eedb785b4a84990c86c281fb9a127f3556e7694c4bcf2fc19645543319b |
| final-cli01 | PASS | 7aea516a4d55a19b2bcf8c1bd19a4217601913c5c2d794554be9e4f7e97f2b60 |
| semantic-cli01 | PASS | 4fc35f7b27356c558d667f7190114f16df0f0641779e0ed5747fcb87cff8753a |

The exact compiled source is bound by 2,085 file hashes. Native and compiler
qualification are separate from Apple action execution, full native specimen
export, iOS device acceptance, native UI or release. The C0 native specimen
status remains NeedsEvidence and Apple runtime status remains BLOCKED_DEVICE.

## Examples

The scoped source fixtures are:

- tests/apple-voicememos-workflows-20261207/legacy.cherri
- tests/apple-voicememos-workflows-20261207/v2.cherri

Compile these with their explicit original frontend modes and --skip-sign.
They are authoring/import fixtures. No test runs the represented delete actions.

Asana: https://app.asana.com/0/1219603572114432/1221236650373839
