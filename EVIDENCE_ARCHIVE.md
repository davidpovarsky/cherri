# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `agent/cherri-ci04-intake-a6320985` |
| Parent commit | `e9064bb0a31764fccd84b40216d042965dfa1699` |
| Files offloaded | 7052 (293,651,313 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/agent__cherri-ci04-intake-a6320985/evidence-delta.tar.zst` |
| Archive SHA256 | `925dbd86f591c51e34dc181ca55627154a58413957d5910396f41a04979a7280` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/agent__cherri-ci04-intake-a6320985/MANIFEST.tsv` |

Restore any offloaded file: `git checkout e9064bb0a31764fccd84b40216d042965dfa1699 -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
