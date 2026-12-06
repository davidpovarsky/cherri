# Complete source inventory for the original R22 observer

The original workflow run [47694285613](https://github.com/davidpovarsky/cherri/actions/runs/47694285613), source `2bb075eb82bdc7fcb90023d79f00c90166c5f13d`, stopped before either the original gate or native script was invoked. The runtime preflight recorded the exact clean source head and tree before and after its inventory.

A physical audit of that exact source reproduced the observer's 10,000-member bound: the tree contains 10,294 tracked files, and the first capacity rejection occurs at member index 10,000. All preceding physical blobs and executable modes matched Git. The encrypted originals from the failed run remain retained; the failure is not counted as an Apple Shortcuts execution.

The observer now admits at most 16,384 source members. It checks that bound before reading an additional member and reports a separate capacity rejection. Every tracked file still undergoes the original path, type, executable-mode and Git-blob checks. No source subtree is omitted. The original 2 MiB child-stream, 24 MiB private-original, 9 MiB encrypted-archive, 3,600-second native and 3,900-second owner limits remain unchanged.

The original gate, native script, workflow, five public fixtures, signing authorization, process cleanup and publication conditions are unchanged.

## Focused verification

All 26 existing observation controls and five new physical-source controls passed (31 tests, 5.691 seconds). The new controls use actual temporary Git repositories and files:

- Complete physical inventory of 10,001 files, with every retained content hash checked.
- Rejection before an extra member exceeds the finite capacity.
- Changed physical bytes rejected even when Git's assume-unchanged flag hides them from status.
- Tracked symlink rejection.
- Physical executable-mode mismatch rejection when Git file-mode observation is disabled.

These are observer controls and do not establish native runtime, release or whole-product acceptance. A new original R22 workflow run is required after review.
