# cherri · מפת קוד וקטלוג מאגר

<!-- code-atlas-live-sync-20261221 -->
## קטלוג חי לענף הנוכחי (`agent/cherri-p10r15-native-actions-generated-20261204`)

- **מאגר:** `davidpovarsky/cherri` · **ענף:** `agent/cherri-p10r15-native-actions-generated-20261204` · **בסיס מסונכרן:** `16068fa0fb40` · **תאריך סנכרון:** `2026-12-21`
- **סה״כ נתיבים במעקב (אחרי ניקיון):** `3,181` · **תיקיות קוד:** `89`
- **קבצי הקטלוג החי:** [תיקיות מימוש](.github/code-atlas/current/MODULES.md) · [עץ מלא](.github/code-atlas/current/TREE.txt) · [מפתח נתיבים](.github/code-atlas/current/paths.tsv) · [הצהרות קוד](.github/code-atlas/current/symbols.tsv)
- **כללי נקיות וראיות:** [`EVIDENCE_ARCHIVE.md`](EVIDENCE_ARCHIVE.md) · [`.github/workflows/evidence-hygiene-guard.yml`](.github/workflows/evidence-hygiene-guard.yml)

### עץ ברמה העליונה (agent/cherri-p10r15-native-actions-generated-20261204)

```text
  .agents/  (16)
  .codex/  (7)
  .gitattributes
  .github/  (26)
  .gitignore
  AGENTS.md
  CLAUDE.md
  CODE_OF_CONDUCT.md
  CONTRIBUTING.md
  EVIDENCE_ARCHIVE.md
  GEMINI.md
  LICENSE
  PROJECT_BOARD.md
  ReadMe.md
  action.go
  action_parity_test.go
  actions/  (25)
  actions_apple_app_intents.go
  actions_apple_watch_sirikit.go
  actions_apple_watch_sirikit_additional.go
  actions_builtin_coverage.go
  actions_builtin_dropbox.go
  actions_builtin_openapp.go
  actions_catalog.go
  actions_catalog_test.go
  actions_std.go
  app_intent_test.go
  apple_app_intents_delete_shortcuts_test.go
  apple_app_intents_followup_test.go
  apple_app_intents_native_test.go
  apple_watch_sirikit_additional_test.go
  apple_watch_sirikit_test.go
  architecture_cutover_test.go
  archive_format_codec.go
  archive_format_codec_test.go
  args.go
  assets/  (1)
  automations.go
  backend_recovery_red_test.go
  build_profile.go
  build_profile_test.go
  builtin_actions_context_test.go
  builtin_actions_media_settings_test.go
  builtin_actions_native_test.go
  builtin_calendar_compose_test.go
  builtin_dropbox_native_test.go
  builtin_openapp_windowing_native_test.go
  cache_blocks_legacy.go
  cache_values_legacy.go
  cache_values_legacy_test.go
  catalog_completion_propagation_test.go
  catalog_consumer_identity_test.go
  cherri_test.go
  cmd/  (3)
  codec_matrix_test.go
  compiler_isolation_test.go
  compiler_state.go
  control_flow_matrix_test.go
  copy_paste.go
  core_variant_test.go
  date_field_codec.go
  debug_export.go
  debug_export_metadata.go
  debug_export_payload.go
  debug_export_source_events.go
  debug_labels.go
  debug_labels_test.go
  debug_source_events.go
  debug_source_provenance.go
  debug_stdlib.go
  debug_stdlib_test.go
  debug_timer_native_test.go
  decomp_includes_test.go
  decompile.go
  defects_repro_test.go
  derived_uuid_test.go
  docs/  (371)
  docs.go
  docs_examples_test.go
  edit_cli_adapter.go
  ... (+539 more)
```

### התפלגות נתיבים (agent/cherri-p10r15-native-actions-generated-20261204)

| סוג משוער | כמות | דוגמאות |
|---|---:|---|
| בדיקות | 1089 | `action_parity_test.go` · `actions_catalog_test.go` |
| מימוש | 841 | `action.go` · `actions_apple_app_intents.go` |
| משאבים ונכסים | 553 | `.gitattributes` · `.gitignore` |
| שירותים וליבה | 224 | `docs/ai-team/evidence/20261121-ai-provider-controls/bindings.json` · `docs/ai-team/evidence/20261121-ai-provider-controls/originals.zip` |
| תיעוד | 212 | `.agents/agents/dana.md` · `.agents/agents/eitan.md` |
| מודלים וחוזים | 112 | `cmd/cherri-migrate/install_identity.go` · `docs/apple-runtime/p10/coverage-evidence.schema.json` |
| מסכים וממשק | 83 | `docs/ai-team/evidence/20261121-ai-provider-root-review/original-review.zip` · `docs/ai-team/evidence/20261121-ai-provider-root-review/receipt.json` |
| בנייה וכלים | 67 | `.codex/agents/dana.toml` · `.codex/agents/eitan.toml` |
<!-- /code-atlas-live-sync-20261221 -->

## לפני כתיבה ובדיקות

1. בדקו את הענף ואת השינויים המקומיים (`git status --short --branch` ו־`git rev-parse HEAD`).
2. קראו את `AGENTS.md` / `CLAUDE.md` ואת `EVIDENCE_ARCHIVE.md` לפני הוספת קבצים.
3. שמרו על הפרדת Upstream/Downstream; אל תשמרו ראיות, לוגים או `.xcresult` בתוך המאגר (שמרו תחת `/mnt/development/projects/agent-evidence/cherri/` או `.reports/`).
4. ודאו שכל קובץ קוד חדש רשום ב־`Package.swift` / `.xcodeproj` / מניפסט הבנייה המתאים.
