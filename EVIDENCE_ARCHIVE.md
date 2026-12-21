# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `supplementary/native-source-parameter-dynamic-type-67096aab` |
| Parent commit | `fc7953a3bb5af4b4c6f1de449522d5202bbbf981` |
| Files offloaded | 6295 (263,912,832 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/supplementary__native-source-parameter-dynamic-type-67096aab/evidence-delta.tar.zst` |
| Archive SHA256 | `15e35bf582f57b83dbaff6dd3dc6c45eb968b09784749a519625516b12041339` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/supplementary__native-source-parameter-dynamic-type-67096aab/MANIFEST.tsv` |

Restore any offloaded file: `git checkout fc7953a3bb5af4b4c6f1de449522d5202bbbf981 -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
