# Require Boolean action-container hints

This change prevents malformed `actionContainerHint` values from being treated as positive evidence that an accessibility node is an action container. The standalone Inspector now accepts only the literal Boolean `true` at its four existing hint decisions.

Implementation: [`c34716569851ce784d700b231e40d08bda21758c`](https://github.com/davidpovarsky/cherri/commit/c34716569851ce784d700b231e40d08bda21758c), based on `2507fda144880e9891c03eff67da041f7bb0d3d8`. Implementation tree: `5b3e2748edde7324fd5a18fd9682921c55a0a115`.

## Behavior and scope

The actual collector declares the hint as a Boolean. Python previously treated nonempty strings, numbers and containers as true. That affected non-Cell promotion, the exclusion of nested parameter cells, suppression of children by hinted parents, and retention of outer wrappers. The production change consists of four strict Boolean conditions in `editor_inspector.py`.

A real `true` hint retains the existing container policy. Explicit `false`, missing and falsey values keep their prior behavior. Genuine grouping and native action identity remain independent evidence: rejecting a malformed hint does not erase a valid identifier or an observed canvas group. Equal adjacent actions remain distinct. Visibility, geometry, coverage, UUID matching and raw observations are unchanged. No expected action data is used to create an observed identity.

The source-bound intake made 20 synthetic observations on the original implementation. Six exposed the affected paths: two false `PASS`/`MATCH` results, two phantom nested parameter cards, and two wrappers suppressing real child cards. The latter four observations already remained `NEEDS_REVIEW` overall and are not reported as false overall passes. These intake observations are separate from the qualification methods below.

## Actual qualification

One baseline run used only the 14 new methods. One candidate run used those methods together with all 167 existing methods. No previous baseline suite was replayed.

| Lane | Actual methods | Passed | Failed methods | Errors / skips | Child exit |
| --- | ---: | ---: | ---: | --- | ---: |
| Original baseline | 14 | 10 | 4 | 0 / 0 | 1 |
| Candidate | 181 | 181 | 0 | 0 / 0 | 0 |

The four failing baseline methods contain 24 raw subtest/assertion failures. Those original failures and exit code remain unchanged. An expected-negative qualification gate is not a passing result for the baseline tests.

The baseline ran on 2026-12-04 from 16:16:35.008828 to 16:16:35.230200 UTC. The candidate ran from 16:16:45.397244 to 16:17:01.648220 UTC. All 401 input files in each lane matched before and after execution. The four original command streams are retained. The prior 12 complete test files and all 167 method bodies are byte-identical to the baseline. The collector and saved legacy fixture were not modified.

The 14 new methods include four causal methods and ten controls. Controls cover literal Boolean hints, missing hints, independent native identity and grouping, adjacent duplicate actions, exact value evidence, and the existing visibility, geometry and editor-coverage refusals. Full method identities and original receipt hashes are listed in `summary.json`.

## Evidence and independent review

- Baseline original receipt: `e4c282d041f08264fe451329eb7de98516a2f3a4b1556457e8e9dc4219d664e1`.
- Candidate original receipt: `d93b07929ce6c7c1f0849ca397f5b33b314584be4e4ebe8773cc1c456fbcbadc`.
- Independent source and driver review: `da364a533f948efb61b27ddf4f75445fddf4e9269a5b4f989b9dbcc742face91`.
- Independent original-output review: `c07e67e3db725a2bad4e3e57fbaa1f24c7fa40894d362d90dced03d29b7c4da0`. That review checked 817 files, both input maps, original streams and exact test identities without importing the candidate or replaying tests.

A readback-helper regex initially matched “skipped” inside the name of a passing test. Its original preimage and correction to actual outcome suffixes are retained privately. This affected the reviewer’s parser only; no product code, test method, original output or qualification result changed. The earlier capacity refusal before the intake is also retained as a non-execution.

The implementation owner separately verified the canonical parent, branch, all 8,844 tree leaves and both changed source bodies. The owner also verified all 49 members of the private original-evidence archive, SHA-256 `2d7ced3de1fdbbfe2541208d0255b29fc6c08f87eadf6cebcf7f4f8db09a1eaf`, 2,096,560 bytes, and confirmed its durable save. The archive contains 48 original files plus its inventory. Its pre-upload readback record retains its original `PENDING` value; the later successful save receipt is separate. These Git and archive operations are owner verification, not operations replayed by the independent reviewers.

## Limits

This is a local Python component qualification using synthetic hint mutations and the existing saved accessibility fixture. It provides no new Apple capture, XCTest, simulator, compiler, signing, zero-action workflow, full QA, TestFlight, release or combined-integration acceptance. The actual current collector’s Boolean contract informs the fix; no collector or native source was edited.

Only the two source files and these authored summaries are part of the public addition. Raw receipts, accessibility observations, logs, reviewer artifacts and the original archive are retained privately.
