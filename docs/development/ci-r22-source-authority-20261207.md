# Original R22 producer source authority recovery

## Observed failure

GitHub Actions run 47720800090 at c0a2bbd169b3b387b3b9f0346e9e2147bd8e3d39
failed the four original R22 publication-security parent families because the
approved producer inventory still pinned the historical observer bytes.
The complete original failed log is retained outside the repository at
/mnt/development/projects/cherri-continuous-ci-11243ca6/evidence/failed-log.original.txt
(SHA-256 2474bc3fce94f8b22861fbd6a03dfad56e6cf518ff61f3ec009f1f0a713a414a).

## Authority correction

Commit 5c74919ec3c4202d58a71289c9f2a93cf15634b7 increased the finite source
inventory bound from 10,000 to 16,384 because the integrated source exceeded
10,000 physical members. The change separates the source-count diagnostic
from the unchanged physical Git-blob identity check. Encryption, private
capture budgets, original gate invocation and runtime scripts remain unchanged.

The pre-existing independent review at
/mnt/development/projects/agent-evidence/cherri-final-compiler-af233cf2/r22-capacity-independent-review/receipt.json
records PASS_BOUNDED_CAPACITY_REPAIR and 31 controls, including all 26 previous
controls. This change binds the publication validator to those reviewed exact
observer bytes: 22,983 bytes, SHA-256
968163cdcc13adf12d3e9cb2fbb235be569842355cdc6debe54049a40586256e.

The new integrated-observer controls accept the actual reviewed bytes and
reject the exact historical 22,802-byte observer after complete synthetic
Git, provider, summary and source-inventory rebinding. Existing assertions,
expected security failure categories and original R22 controls are unchanged.

## Focused validation and scope

The original command
go test -count=1 -timeout=180s -json -run '^TestPublicationSecurityR22' ./tools/language-acceptance
passed all 85 emitted test events on the isolated c0a source plus this change.
Original stdout SHA-256:
ae5961447a718b911c5c90f5a33db3ed4e949c77c1656fadc85fc3a2a6ad8699.
Receipt and original streams:
/mnt/development/projects/cherri-continuous-ci-11243ca6/evidence/r22-source-controls01.

This is publication-validator acceptance only. It is not a new Apple runtime
execution, a full CI pass, all 56 gates, all 179 requirements, native UI
acceptance, or release acceptance. The separate RP52 failure and aggregate
CI execution budget remain under investigation.
