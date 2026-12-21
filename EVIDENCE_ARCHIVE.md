# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `final/apple-freeform-workflows-af233cf2` |
| Parent commit | `52e2a67a46a1bf4477c37fd1b344b3493cdadcb8` |
| Files offloaded | 6929 (289,811,461 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/final__apple-freeform-workflows-af233cf2/evidence-delta.tar.zst` |
| Archive SHA256 | `b20dab50995586dfa927c708bb0aad100fa33983e555d609c2006192834b4e72` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/final__apple-freeform-workflows-af233cf2/MANIFEST.tsv` |

Restore any offloaded file: `git checkout 52e2a67a46a1bf4477c37fd1b344b3493cdadcb8 -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
