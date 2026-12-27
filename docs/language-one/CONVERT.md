# Convert a Shortcut to One

```sh
cherri convert Morning.cherri --from=original-3
cherri convert Morning.cherri --from=legacy --write
cherri convert Morning.cherri --from=v2 --output=Review.cherri --json
cherri debug Review.cherri --edition=one --release --no-apple
```

Use the source edition in `cherri.editions.json` or specify `--from`. Unmarked
files use V2. Conflicting selections fail. Original 3 needs the matching
`cherri-3.0` executable beside `cherri`. Both classic compilers run unsigned
with the entry directory as their working directory. Supply the same includes
and assets the original compilation used.

The default prints a preview to stdout and the verdict to stderr. `--json`
combines them, including original line numbers for the draft. `--write`
creates `Morning.one.cherri`. Both write options require a new destination.
Mark it as One when invoking other commands. No source is replaced.

- **Converted and verified equal** means both release builds have the same
  checked graph under the rules below.
- **Converted, with a listed difference** gives each changed path and any
  inserted checks or conversions. Review before using it, especially
  `require` on a path that could be empty. Both successful states exit 0.
- **Not convertible here** exits 1 with a reason and source line. File-wide
  failures use line 1. No partial preview or destination is produced.

The writer preserves classic and native action positions. A modern V2 list
position starts at zero. Its One position starts at one. Reading the same
counter as a value subtracts one. Dynamic positions without a proven bound
stop conversion. A V2 `??` stays lazy and absence-based.

## Verification

The JSON `class` field and terminal verdict distinguish three cases.

- **same graph** compares ordered actions, producer and control identities
  by role, typed parameters, trigger IDs and setup targets. Only the client
  version and top-level empty strings, data, arrays or dictionaries omitted
  on the other side are disregarded. Zero and false remain significant.
- **same behaviour in simulation** retains the graph differences. Both
  workflows produced the same typed result, displays, prompts, cancellation,
  effects and order across the explored choices. Branches are paired by
  visit, including repeated visits. The default clock is fixed. Supply
  `--scenarios=FILE` for additional paired inputs and samples.
- **different** identifies a mismatch or an incomplete comparison. Inspect
  `simulation.reason` and the zero-based choice path. Extra guards, failed
  simulations, shortened traces and exploration beyond the path budget
  cannot establish equivalence.

Simulation covers a finite set of inputs. Forced alternatives may include
unreachable paths. Device placeholders cannot establish real effects.

For an archival copy of a valid original use `--archive --write`. This
explicit mode requires identical decoded plist values after rebuilding the
One `native.workflow` payload. Keep its private `.sources.json` companion.
It contains the original source and captured dependencies, their hashes,
compiler digest, profile, catalog and target. An archive preserves the
workflow without claiming readable source conversion or runtime coverage.
