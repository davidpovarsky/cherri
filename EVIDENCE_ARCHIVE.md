# Evidence archive

This repository holds product code, tests and real documentation only.
Agent evidence, validation captures, QA run outputs and logs are stored outside the code repository.

| | |
|---|---|
| Enforcement date | 2026-12-21 |
| Branch | `final/skill-runtime-acceptance-af233cf2` |
| Parent commit | `68180187729315d2e13db38540db5373c9733d25` |
| Files offloaded | 6898 (289,211,813 bytes) |
| Server archive | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/final__skill-runtime-acceptance-af233cf2/evidence-delta.tar.zst` |
| Archive SHA256 | `0ee494142e26479cc63c35e0a2febe92cc4aad8666387756a65214bd512467c9` |
| Manifest | `/mnt/development/projects/agent-evidence/repo-offload-20261221/cherri/final__skill-runtime-acceptance-af233cf2/MANIFEST.tsv` |

Restore any offloaded file: `git checkout 68180187729315d2e13db38540db5373c9733d25 -- <path>` (history is unchanged), or extract the archive.

Files referenced by code, scripts, CI workflows, Xcode/SPM/build manifests or agent instructions,
team docs (`ai-team`), license/provenance files, top-level guides and every path that exists in the
upstream project are kept in place.

New evidence and logs: write them to `/mnt/development/projects/agent-evidence/cherri/<task>/` or to the
untracked `.reports/` folder of your worktree, and reference them from Asana by path and SHA256.
`.gitignore` and `.github/workflows/evidence-hygiene-guard.yml` (on both `pull_request` and `push`) enforce this.

See [`CODE_ATLAS.md`](CODE_ATLAS.md) and `.github/code-atlas/current/` for the live repository catalog.
