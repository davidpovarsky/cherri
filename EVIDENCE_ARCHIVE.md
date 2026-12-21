# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `supplementary/native-navigation-reattach-67096aab` |
| Parent commit | `324237b5ac7bd3a4628bfe959361f4faadbd9151` |
| Files offloaded | 6297 (263,927,508 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/supplementary__native-navigation-reattach-67096aab/evidence-delta.tar.zst` |
| Archive SHA256 | `9dd35ed6c330013ac3e42f220d7b281febbd72b322e77357d7206ce3edf538ce` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/supplementary__native-navigation-reattach-67096aab/MANIFEST.tsv` |

Restore any offloaded file: `git checkout 324237b5ac7bd3a4628bfe959361f4faadbd9151 -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
