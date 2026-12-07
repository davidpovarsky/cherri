# Aggregate corpus CI test budget

The original Shortcut Corpus Analysis run 47717178874 ended with
`panic: test timed out after 10m0s`. Its running-test report identified
`TestNumberWireActualProductionEvidence (1s)`: the package-wide deadline
expired after earlier tests consumed the default aggregate budget.

The compiled test inventory contains 452 top-level tests in
`./tools/language-acceptance`. Inventory was obtained with `go test -list`;
that inspection executed no tests. Original CI output and the complete log
archive are retained, including the timeout and all preceding results.

The workflow now gives `go test ./tools/...` an explicit 20-minute aggregate
budget and the complete job 30 minutes. All selected packages, individual test
functions, assertions, child-process deadlines, output caps, source and artifact
checks, required tiers, and later compiler/corpus steps are unchanged. No test is
excluded, retried, or treated as passing because its parent budget changed.

This addresses the demonstrated aggregate scheduling failure. A subsequent
original GitHub Actions execution is still required; this source change alone
does not establish passing CI or complete compiler acceptance.
