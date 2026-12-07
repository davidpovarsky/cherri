# Preserve named production child output

Hosted run 47859897279 at merge ae43d9534494625da31c337cff15ebb4e0e1237d
retained the complete outer Go event streams. The existing named child runner
returned only the final 8,192 bytes of each failed child process. The actual
catalog migration failure occurred before that tail, so its exact failing leaf
required one separately authorized diagnostic of the original failed parent.

This change adds an optional custody sink for the already collected
exec.Cmd.CombinedOutput bytes. The command, working directory, selected tests,
child and parent time budgets, scanner, discovery requirements and original
success/failure checks remain in place. Every invocation receives a unique
directory, including two invocations of the same selection in one shard.
Original bytes are written exclusively; a custody failure also fails the caller.
The existing short diagnostic remains available in the outer test log.

The workflow reserves one new per-shard directory and uploads only the exact
combined original stream and process metadata. Combined stdout/stderr is labelled
as combined; it is never presented as separate raw streams. No environment,
credentials, or separate acceptance result is recorded. The metadata explicitly
grants no acceptance.

## Qualification plan

The five focused Go controls must prove disabled behavior, exact preservation
beyond the old 8,192-byte tail (including NUL and non-UTF8 bytes), two distinct
captures of an identical command, preservation of an original failure diagnostic,
rejection of absent/relative/file/symlink parents, and refusal to overwrite an
existing original. A real selected infrastructure child must pass with valid custody
and fail its caller when the identical child succeeds but custody is absent.
Source checks must preserve the old command, budgets, parser,
discovery and result conditions and ensure the optional workflow path is reserved,
passed only to the acceptance process, and uploaded under the existing always()
failure-preserving step.

No compiler, catalog, native, release or hosted acceptance is claimed by these
controls. The original failed CI and bounded diagnostic remain immutable.

## Actual qualification

The five focused Go parents and two caller subcases passed on 2026-12-07.
The one actual run exited0 in57.855 seconds with no failure, skip or timeout.
The caller control ran a real selected infrastructure child with valid custody,
then verified that the same successful child cannot make its caller pass when
custody is absent. All runtime/workflow source bytes stayed unchanged.

Exact source reversal restored the original execution and workflow bytes. Five
damaged workflow variants were rejected, and both upload globs found two
distinct invocation pairs. Original Go JSONL, actual empty stderr, controller,
source pins and measurement receipts are retained. qualification.json contains
the source hashes and measured scope; it does not grant hosted/product acceptance.
