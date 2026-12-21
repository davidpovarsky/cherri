# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `coverage/actions-occurrences-ca9ecd5f` |
| Parent commit | `278b8eb4724ff55e2084dc364280b3c4f5b9c318` |
| Files offloaded | 5909 (261,651,234 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/coverage__actions-occurrences-ca9ecd5f/evidence-delta.tar.zst` |
| Archive SHA256 | `39a590e5a9863b433c1bafe895b21370238fea06a660a033940163f1cc91836b` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/coverage__actions-occurrences-ca9ecd5f/MANIFEST.tsv` |

Restore any offloaded file: `git checkout 278b8eb4724ff55e2084dc364280b3c4f5b9c318 -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
