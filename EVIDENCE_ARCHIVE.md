# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Offload date | 2026-12-15 |
| Branch | `dev/nadav-v5-successor-e7c1ae98` |
| Last commit that still contained the offloaded files | `3f1ab99d3e1291fb825bf3fabd53b12051ada921` |
| Files offloaded | 7104 (299,407,161 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261215/cherri/dev__nadav-v5-successor-e7c1ae98/evidence.tar.zst` |
| Archive SHA256 | `f3c2f6320863184a89a62242c85b8802ab4d7788272d86e41384ce58711af7c6` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261215/cherri/dev__nadav-v5-successor-e7c1ae98/MANIFEST.tsv` |

Restore a file: `git checkout 3f1ab99d3e1291fb825bf3fabd53b12051ada921 -- <path>` (history is unchanged), or extract the archive.

Files that are referenced by code, scripts, CI workflows, Xcode/SPM manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project were kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/<repo>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` enforce this.

`CODE_ATLAS.md` maps describe their recorded reference versions; offloaded evidence paths listed there
are available at the commit above.

<!-- hygiene-guard-v2-20261221 -->
Guard upgraded on `2026-12-21`: `.github/workflows/evidence-hygiene-guard.yml` now enforces cleanliness on both `pull_request` and `push` (blocking new evidence/logs, `* (2).*` duplicates, and new top-level case collisions).

<!-- hygiene-guard-v2-20261221 -->
Guard upgraded on `2026-12-21`: `.github/workflows/evidence-hygiene-guard.yml` now enforces cleanliness on both `pull_request` and `push` (blocking new evidence/logs, `* (2).*` duplicates, and new top-level case collisions).

<!-- hygiene-guard-v2-20261221 -->
Guard upgraded on `2026-12-22`: `.github/workflows/evidence-hygiene-guard.yml` now enforces cleanliness on both `pull_request` and `push` (blocking new evidence/logs, `* (2).*` duplicates, and new top-level case collisions).
