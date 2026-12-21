# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `next/native-control-wrap-4343abda` |
| Parent commit | `cb9d782916a923b915970b0cc0e1cd8323b0312d` |
| Files offloaded | 6407 (265,251,993 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/next__native-control-wrap-4343abda/evidence-delta.tar.zst` |
| Archive SHA256 | `fe7c4e7675db0acd5c96fcac3247ea48b1897b3a1f6bb978745511e407c80695` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/next__native-control-wrap-4343abda/MANIFEST.tsv` |

Restore any offloaded file: `git checkout cb9d782916a923b915970b0cc0e1cd8323b0312d -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
