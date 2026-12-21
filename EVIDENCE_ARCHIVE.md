# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `next/native-nested-ui-4343abda` |
| Parent commit | `06fb7ff9f7a4b79bf1727eca8491611c9c209c6e` |
| Files offloaded | 6415 (265,302,022 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/next__native-nested-ui-4343abda/evidence-delta.tar.zst` |
| Archive SHA256 | `ccbae600c681463d0f1f06dd132dd7c1bad61decf534ea630913ac62d106bf4e` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/next__native-nested-ui-4343abda/MANIFEST.tsv` |

Restore any offloaded file: `git checkout 06fb7ff9f7a4b79bf1727eca8491611c9c209c6e -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
