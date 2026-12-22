# Fork decisions

Deliberate decisions and deviations from upstream, with their reasons. Read this before changing or reverting the behavior described here.

## 2026-12-22: Upstream Cherri is vendored and reported, never merged

**Decision.** Official upstream versions live as isolated modules under `compat/`, and selected fixes are ported to the root by hand. `.github/workflows/upstream-sync.yml` runs `scripts/upstream_report.py`, which only reports new upstream commits. It does not merge, push or open a pull request.

**Reason.** Commit 072c4911 made upstream c50f7fca the merge base although the root lacks most of that content. A root merge therefore silently skips about 312 commits and edits parts of `compat/` through rename detection. `HEAD..upstream/main` undercounts for the same reason.

**Baseline.** New commits are counted from the upstream commit that `compat/README.md` records for the newest `compat/cherri-X.Y`. When vendoring a version, record it there as `compat/cherri-X.Y is electrikmilk/cherri <commit>`; the report fails if that is missing.

**If undone.** The monthly run would merge upstream into a branch and open a pull request that looks complete but is not.
