# Official Cherri v2.4.0 integration audit — 2026-11-30

Upstream: electrikmilk/cherri v2.4.0, `2afd41f96988ca4a20aa0afcbf763251e4b20fb7`.
Fork integration base: `ed1c242afe3c9150ae667d85297c7df1eac6cd9d`.
Official v2.3.0 to v2.4.0 contains 38 commits; 34 were absent by ancestry, not necessarily by implementation. The fork previously incorporated upstream through a66db15b via 19de2ca8 (manual sync), and rawAction through 88e906e1. The merge is not a release promotion.

## Source review and conflict choices

- `automations.go`, `token.go`: retain shared schema and typed 28-family native trigger extensions (upstream has seven shorthand families); retain existing shorthand paths. Do not remove supported app triggers merely because upstream disabled its incomplete implementation.
- `action.go`, `shortcutgen.go`: retain generation-time question resolution, zero ActionIndex, post-injection index remapping, platform/version/literal metadata and fork extensions. Upstream fixes 007e8791 and c8a6c6c9 are already present in functional form; do not replace the broader implementation.
- `actions_std.go`, `cherri_test.go`: retain fork action implementations, test harness and explicit empty custom separator behavior; the storage and AI definitions and upstream capture fixture are present.
- `includes.go`, `parser.go`: retain stdfunc with stdlib compatibility, native workspace/source mapping, comma-list validation, error column handling and fork parser extensions.
- `shortcut.go`: retain shared schema metadata, v27 defaults, typed questions/triggers and fork-specific omission choices; do not replace native metadata wholesale without actual platform evidence.
- `AGENTS.md`: preserve project operating contract and incorporate upstream attribution rule. `version.go`: preserve staged preview identity; upstream ancestry is not a claim of release readiness.
- Non-conflicting files are retained from the actual three-way merge. The only non-conflicting source delta relative to the fork is the exact upstream ToolKit query correction 87c9811c, selecting columns by name instead of SELECT *. The old SQLite scan fails when the macOS 27 columns are inserted; the new query correctly selects the 13 expected columns in both schema shapes. The new Go test exercises getActions directly, including a nonmatching row and field-by-field values. Full native Apple, compiler CI, consumer provenance and publication gates remain open; a focused synthetic test cannot establish full product equivalence.
- The official v2.4.0 tag tree has no shortcuts-sync Skill files. Keep the existing Pure Original branch immutable.

No active worktree or main is changed by this candidate. The merge has both actual parent histories and requires acceptance on its exact source before promotion.
