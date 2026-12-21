# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `continuous/inspector-launcher-11243ca6` |
| Parent commit | `ff956455fe4ac0cdb3a52dfe844c9f25d307335d` |
| Files offloaded | 5994 (262,519,692 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/continuous__inspector-launcher-11243ca6/evidence-delta.tar.zst` |
| Archive SHA256 | `64b5f1a59c6e971ccbd79a8dff5c90b8098915d9635f073371cf269a2aaff7d4` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/continuous__inspector-launcher-11243ca6/MANIFEST.tsv` |

Restore any offloaded file: `git checkout ff956455fe4ac0cdb3a52dfe844c9f25d307335d -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
