# Native group layout parity — bounded Foundation proof

The native decoder now derives group depth from the existing generated group
contracts. An opaque action containing `WFControlFlowMode` and
`GroupingIdentifier` no longer causes following cards to become children.
Real If, Menu, Repeat Count and Repeat Each markers remain visible, retain their
original indices and parameters, and keep the expected nested depth.

Implementation: [`7bf3eff1aa0b227e9c3208db3e2e548b9e398dbe`](https://github.com/davidpovarsky/cherri/commit/7bf3eff1aa0b227e9c3208db3e2e548b9e398dbe),
tree `bc33eda4209fa0f9b304d56427cea6d4838889e9`, on
`supplementary/native-layout-parity-67096aab`, from
`d637de748bc11fcdd56bff87f4e342e8d5bb3e71`.
The implementation changes only `NativeShortcutPresentation.swift` and adds
`NativeShortcutLayoutParityTests.swift`. This separate metadata child records
the stable implementation without changing its source.

## Actual result and scope

On 2026-12-04 at 09:22:48–09:22:57 UTC, Mac1 compiled and executed the actual
production decoder with Darwin Foundation and XCTest. Both Swift compilations
exited 0. The original decoder produced five failed methods and one passing
method; the candidate produced six passing methods. Both executions contained
the same six distinct identities and zero skips. The original run has six
assertion failures because its opaque/non-group method contains two failing
assertions. The valid 16-row nested case passes on both sources.

| Method in `NativeShortcutLayoutParityTests` | Original | Candidate |
| --- | --- | --- |
| `testOpaqueAndNonGroupFieldsDoNotIndentFollowingActions` | FAIL | PASS |
| `testDifferentActionFamilyCannotCloseOrBranchAnOpenGroup` | FAIL | PASS |
| `testUnsupportedBranchesDuplicateAndMissingIdentitiesDoNotInventGroups` | FAIL | PASS |
| `testBooleanControlModesRemainRawValuesWithoutChangingHierarchy` | FAIL | PASS |
| `testNestedIfMenuAndBothRepeatsPreserveEveryMarkerAndReference` | PASS | PASS |
| `testGroupIdentityUsesExactUTF8AndMalformedRowsRemainVisible` | FAIL | PASS |

The original test process exited 1; the candidate exited 0. These outcomes are
preserved in the [original result receipt](originals/evidence/attempt02/result.original.json)
and the original stdout/stderr files beside it. The receipt SHA256 is
`363055afbd5f792db33b54702f96fd716093d3c1a00da5b1bca3a84a06b537eb`.

This is a causal production-model check with the real Foundation plist parser,
generated resource and XCTest. It establishes the bounded group-depth and
stack behavior covered by these methods. It does not establish an iOS app
build, visual acceptance, new role/title/diagnostic parity, Cherri compiler
execution, performance improvement or a full native suite. The historical
receipt field `compilerExecution: false` refers to the Cherri compiler; the
Swift compiler genuinely ran twice, with its complete commands and successful
exit codes recorded in that same unmodified receipt.

## Shared contract and preservation

`NativeShortcutPresentation.group(for:)` uses the generated `actions` entry
and its `layout.kind == "group"` contract. The fallback `defaultHeader` cannot
create a group. The existing `is.workflow.actions.` prefix normalization is
shared with ordinary descriptor lookup. There is no second action catalog or
new list of hard-coded group families.

The stack accepts a nonempty group identity only once while it is open. A
middle or end marker must match both the normalized action identifier and the
current open group identity. Identities compare exact UTF-8 bytes, so different
Unicode spellings are not silently merged. A middle marker requires a nonempty
generated middle template; the repeat contracts therefore cannot invent an
Otherwise branch. Boolean plist values cannot act as integer control modes.
Invalid or unmatched fields leave the stack unchanged while the original row
and its raw parameters remain present.

The tests serialize synthetic workflows to binary plist and use the original
`NativeShortcutAction.decode` entry point. They check every returned index,
identifier, parameter dictionary and original `controlMode`, including raw
UUID references, unknown rows, repeated Nothing actions, nested end markers,
Hebrew, emoji and distinct Unicode byte sequences. No source text, source map,
compiler output, language semantics or Nothing behavior changes.

The shared layout reference is preview-shortcut
[`d6b4dae19ce7ec5c9bddf2f55beab3196d5ec5d0`](https://github.com/davidpovarsky/preview-shortcut/commit/d6b4dae19ce7ec5c9bddf2f55beab3196d5ec5d0),
`src/action-layout.ts` SHA256
`6bddf203506e1ba518ddf9f75198268b5a6e8b4735acbd74ef3068b74d163fd2`.
The native generated resource remains pinned to
`3c8e19cb2c331d0572394fcbd3a1b385dfaaf3a3`, with unchanged SHA256
`e5d7c9b0350feff5af8524fdd9f82f7be8e88f59cb566c62b3e885093410c1bf`.
Its four existing group templates already express this contract; no resource,
extractor, source pin or website deployment was changed.

## Exact source and execution binding

| Input | SHA256 |
| --- | --- |
| Original production decoder | `b1c1398e8e5875330116d16096eebf8ba9f3a0ffea8047af3b6263c6f03c9b80` |
| Candidate production decoder | `b7189e5fc1681f9a0d775c032e1d57cb30b4551cf050f8bb673ecf3d08c73e1b` |
| Same six-method XCTest source | `b2742ff4eaae11dcf8950e6c08f431e39d06b2a6efbec2fb6a4797aac910c6b3` |
| Same generated presentation resource | `e5d7c9b0350feff5af8524fdd9f82f7be8e88f59cb566c62b3e885093410c1bf` |
| Final input manifest | `db7b42b17aa43d0a430014e5df727e1a6ed501de27cbb74a74bf65953c9724b5` |

The [input manifest](originals/source/proof-v2/input-manifest.json),
[driver](originals/source/proof-v2/proof_driver.py) and
[Darwin entry point](originals/source/proof-v2/inputs/main.swift) are exact
copies of the executed files. The only input difference between the two
compilations is the production model source. Both use the same test source,
Swift flags and generated resource. Each executable has its own actual
`Bundle.main` resource at `Contents/Resources/ShortcutPresentation/presentation.json`.
No decoder stub, replacement resource loader or alternate test assertion was
used. The standalone compile flag only excludes the hosted target's module
import. All six source inputs were checked before and after execution.

The local implementation commit `47dce4d63000225dd511218b783ee520349decf5`
and canonical commit have the same complete tree.
[Source binding](source-binding.json) and
[publication readback](publication-record.json) record that relation. The
canonical commit, parent, full tree and both source blobs were read back.

## Preserved setup failures and admission

The managed Mac1 wrapper attempt exited 64 before any Swift compile or test:
its `build` path invoked `xcodebuild`, which rejected the supplied command
without a scheme. The wrapper, command, stdout/stderr and actual exit code
remain retained. The later direct attempt01 compiled without the Darwin XCTest
Swift overlay, exited 1, and remains `INCOMPLETE`; it ran no test. Correcting
the harness to use the installed XCTest overlay and `defaultTestSuite` did not
change the production, test or generated-resource bytes.

A subsequent local preflight rejected all compiler processes globally. Its
original provider failure is retained as
[blocked-preflight02.provider-record.json](blocked-preflight02.provider-record.json).
It is a captured provider record, not a raw host file. The rejected check did
not record the matched process identity. A later read-only snapshot is a
separate observation and must not be treated as that missing evidence. The
overbroad admission rule was corrected to allow independently isolated work
with sufficient resources; no other process was stopped or modified.

The successful direct route used the task's own workspace lock and module
cache, with a 1 GiB budget plus 2 GiB disk margin. Its immediate preflight
recorded 56,275,402,752 bytes free disk, 45% memory-pressure free status and
3,834,937,344 bytes of free/inactive/speculative memory pages. The retained task
workspace measured 136,223,768 bytes. This was a small Foundation proof, with
no simulator, shared build cache or Mac2 build activity. These observations
describe resource admission, not performance claims.

## Independent review and evidence custody

The independent source review
[`native-shortcut-layout-parity-source-review.json`](native-shortcut-layout-parity-source-review.json)
has SHA256 `c359ba885738bd79b751d3e583823c0f8991550550e9849842f8728e73ff1a7b`.
Its one draft finding about an empty middle template was fixed before the
final source and run. Its historical execution-pending status is unchanged.

The independent execution review
[`native-shortcut-layout-parity-execution-review.json`](native-shortcut-layout-parity-execution-review.json)
has SHA256 `9582e501bf2704a2b6cb4f20511e0f5c9a9ff74ae4cdce252a479a1c5bd670ce`.
It verified both complete method sets and outcomes, six input bindings,
16 original command streams, two executables and both resource copies through
read-only access. The reviewer performed no additional run.

[Public text inventory](public-text-inventory.json) identifies 49 exact original
host text files, the two unchanged reviews and the captured provider record.
The [retained original inventory](originals/evidence/retained-inventory.original.json)
also binds the executables, source copies and original storage wrapper that
remain on Mac1 under
`/Users/m1/builds/cherri-native-layout-parity-67096aab`.
The raw later process snapshot remains there because it contains an unrelated
workspace path; its original hash is retained rather than publishing a
modified substitute. Capture-time text eligibility is not publication approval.

The explicit public-text check initially rejected contact fields in the derived
Git publication record. The public record now selects the canonical commit,
tree, parents, dates, subject and source readback; the exact complete provider
record remains in private review custody with its hash. No execution receipt,
test log or outcome was modified. The final text check invokes the existing
JSON duplicate-key/decoded-data checks and canary expression for every new
proof text file; it is not a claim of full release or publication staging.

## Integration boundary

This successor was explicitly excluded from the four frozen supplementary UI
scopes. Primary final S does not depend on it. Adoption, matching-source iOS
qualification, the shared preview pin, website deployment and final S/D/C
remain with the existing primary owners. This branch neither merges main nor
changes any TestFlight release.
