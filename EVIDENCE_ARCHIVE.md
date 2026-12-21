# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `qa/shani-core-source-impact-2eac-555c9cb6` |
| Parent commit | `d47cb6a86f6b9f62ee488bc99c27b280b4f22a00` |
| Files offloaded | 7060 (293,784,687 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/qa__shani-core-source-impact-2eac-555c9cb6/evidence-delta.tar.zst` |
| Archive SHA256 | `79fa24af102353b46a8ce0813113c3d4a2e7eb76e7b44756031272ad0cc824e2` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/qa__shani-core-source-impact-2eac-555c9cb6/MANIFEST.tsv` |

Restore any offloaded file: `git checkout d47cb6a86f6b9f62ee488bc99c27b280b4f22a00 -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
