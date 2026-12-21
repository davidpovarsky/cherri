# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `final/native-integration-af233cf2` |
| Parent commit | `c81b468113182a1ce08821dfb3a42c3f8ca26f87` |
| Files offloaded | 7022 (293,176,215 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/final__native-integration-af233cf2/evidence-delta.tar.zst` |
| Archive SHA256 | `b9a7d78ddaaed09d2118c206062df6db5ddff64c426de72c446854261b720a92` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/final__native-integration-af233cf2/MANIFEST.tsv` |

Restore any offloaded file: `git checkout c81b468113182a1ce08821dfb3a42c3f8ca26f87 -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
