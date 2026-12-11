# Focused CI04 intake

The acceptance runner now has a dedicated entry for the original CI04
publication/privacy verifier. It accepts a digest-pinned original record array
and imports only its unique `security` RP43 component at the executing commit.
The existing RP43 validator still checks the complete process receipt, original
Go events, source-file inventory, original deadlines and artifact hashes. This
entry does not execute the six RP43 signing/output parents again.

```sh
go run ./tools/language-acceptance \
  --verify-publication-security \
  --rp43-evidence /ABS/original-record-array.json \
  --rp43-evidence-sha256 INDEPENDENT_SHA256 \
  --out-dir /NEW/ABS/ci04-observation
```

The caller must separately select the original `CHERRI_CI04_EXPECTED`,
`CHERRI_CI04_EXPECTED_SHA256` and `CHERRI_CI04_MANIFEST` context. The complete
implementation/compiler/docs tuple, authenticated publication and workflow
originals, public artifact inventory, known raw-corpus digest inventory,
sanitizer observations and signing-authority requirements remain unchanged.
The final tuple for this continuation has not been selected or accepted.

The input must be the original JSON array of evidence records, with an
independently supplied whole-file SHA-256, at most 4 MiB and 4,096 records.
Other requirements in that array receive no credit. The selected RP43 process
originals must remain at absolute physical paths outside the fresh output.
Historical source SHAs, duplicate security components, malformed records,
changed bytes and redirected original paths fail closed. No source SHA,
artifact, event, assertion or result is rewritten to make an old record current.

The output directory must be new, have a physical existing parent, and sit
outside the executing and independently selected source checkouts. It retains
the exact input record bytes, the original CI04 observation when produced, a
CI04-only evidence array and a separate context result. The original inputs
and clean executing source are revalidated after the producer returns.
Exit `0` means this scoped CI04 observation passed; `2` means it was not run;
`1` means the invocation or observation failed. The normal aggregate runner is
unchanged. No original 179-row report or companion is produced by this entry.

The focused Go contract checks use explicitly synthetic RP43 event inputs and
temporary Git fixtures. They verify intake and isolation behavior, not actual
signing, public-source privacy, Apple runtime, full179 or release acceptance.
Actual CI04 remains pending its independently approved complete context and
authentic same-source RP43 originals.

## Current Build & Test report format

The current workflow retains two ordinary suites and eight acceptance shards
in separate artifacts. Its aggregate proves coverage of those ten originals.
Ordinary `go test -v` stdout is redirected into the artifact, so the job log
contains the original execution marker but not the sanitizer test events.
The legacy single-report `all_packages_executed_once` assertion and `Full Go
Test Suite` step therefore cannot describe this workflow.

For this format, the independently approved sanitizer context supplies
`currentSuite.schema = "cherri-ci04-current-suite/1"`, exactly ten `reports`
entries keyed by the artifact names below, and one separate `aggregate`.
Each entry supplies the original `report` artifact/member reference,
`checkout` job/log/step observation, suite `step` number and exact `stepName`.
The top-level sanitizer selection must exactly match the Linux ordinary entry.

| Original artifact | Exact job | Exact selected step |
| --- | --- | --- |
| `cherri-full-go-suite-build-test-linux` | `build-test-linux` | `Ordinary Go package suite` |
| `cherri-full-go-suite-build-test-macos` | `build-test-macos` | `Ordinary Go package suite` |
| `cherri-full-go-suite-acceptance-ubuntu-latest-0` through `-3` | `Acceptance (ubuntu-latest, shard N)` | `Execute the exact fresh acceptance shard` |
| `cherri-full-go-suite-acceptance-macos-15-intel-0` through `-3` | `Acceptance (macos-15-intel, shard N)` | `Execute the exact fresh acceptance shard` |
| `cherri-go-suite-complete-coverage` | `Complete Go suite coverage` | `Require both ordinary suites and all eight exact current-run shards` |

The first ten members are `cherri-full-go-suite.json`; the aggregate member is
`cherri-full-go-suite-aggregate.json`. Every original stdout, stderr and shard
discovery stream remains mandatory under the existing canonical suite rules.
The adapter pins the reviewed workflow and validator bytes, joins every
original to the same source/run/attempt and successful actual step, checks its
checkout and original execution marker, and recomputes complete coverage
using the unchanged `run_full_go_suite.py` validators. The Linux ordinary
stdout must contain each of the four original sanitizer controls exactly once,
with no failure, skip, duplicate or cached package result.

The pure revalidation helper only reads private disposable copies of selected
original bytes. It never invokes Go, a workflow, discovery or signing. Report
and aggregate pins are checked before and after; missing, stale, changed or
ambiguous input fails closed. An omitted `currentSuite` retains the original
legacy validator; an invalid current-format selection cannot fall back to it.

Local synthetic controls cover both the new route and the affected legacy
wiring. These controls do not supply authentic workflow evidence, RP43 or a
final source/publication tuple. Actual CI04 still requires all of those inputs;
existing acceptance skips remain skips and no full179 or native credit is
inferred from complete Go coverage.
