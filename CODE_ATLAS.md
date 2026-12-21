# cherri · מפת קוד וקטלוג מאגר

<!-- code-atlas-live-sync-20261221 -->
## קטלוג חי לענף הנוכחי (`final/apple-shortcuts-workflows-af233cf2`)

- **מאגר:** `davidpovarsky/cherri` · **ענף:** `final/apple-shortcuts-workflows-af233cf2` · **בסיס מסונכרן:** `5a62f8d61af9` · **תאריך סנכרון:** `2026-12-21`
- **סה״כ נתיבים במעקב (אחרי ניקיון):** `3,411` · **תיקיות קוד:** `92`
- **קבצי הקטלוג החי:** [תיקיות מימוש](.github/code-atlas/current/MODULES.md) · [עץ מלא](.github/code-atlas/current/TREE.txt) · [מפתח נתיבים](.github/code-atlas/current/paths.tsv) · [הצהרות קוד](.github/code-atlas/current/symbols.tsv)
- **כללי נקיות וראיות:** [`EVIDENCE_ARCHIVE.md`](EVIDENCE_ARCHIVE.md) · [`.github/workflows/evidence-hygiene-guard.yml`](.github/workflows/evidence-hygiene-guard.yml)

### עץ ברמה העליונה (final/apple-shortcuts-workflows-af233cf2)

```text
  .agents/  (16)
  .codex/  (7)
  .gitattributes
  .github/  (27)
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
  actions_apple_freeform_workflows.go
  actions_apple_mail_workflows.go
  actions_apple_maps_navigation.go
  actions_apple_preview_workflows.go
  actions_apple_safari_workflows.go
  actions_apple_shortcuts_workflows.go
  actions_apple_watch_sirikit.go
  actions_apple_watch_sirikit_additional.go
  actions_builtin_content_delivery.go
  actions_builtin_coverage.go
  actions_builtin_dropbox.go
  actions_builtin_evernote.go
  actions_builtin_openapp.go
  actions_builtin_reading_publishing.go
  actions_builtin_sharing.go
  actions_builtin_trello.go
  actions_builtin_wordpress.go
  actions_catalog.go
  actions_catalog_test.go
  actions_macos_accessibility_sirikit.go
  actions_std.go
  app_intent_test.go
  apple_app_intents_delete_shortcuts_test.go
  apple_app_intents_followup_test.go
  apple_app_intents_native_test.go
  apple_freeform_catalog_execution_test.go
  apple_freeform_factory_identity_test.go
  apple_freeform_workflows_native_test.go
  apple_mail_workflow_reference_boundary_test.go
  apple_mail_workflows_native_test.go
  apple_maps_navigation_native_test.go
  apple_preview_catalog_execution_test.go
  apple_preview_workflows_native_test.go
  apple_safari_workflow_carriers_test.go
  apple_safari_workflows_native_test.go
  apple_shortcuts_catalog_execution_test.go
  apple_shortcuts_factory_identity_test.go
  apple_shortcuts_workflows_native_test.go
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
  builtin_evernote_native_test.go
  builtin_openapp_windowing_native_test.go
  builtin_sharing_native_test.go
  builtin_trello_native_test.go
  cache_blocks_legacy.go
  cache_values_legacy.go
  cache_values_legacy_test.go
  catalog_completion_propagation_test.go
  ... (+593 more)
```

### התפלגות נתיבים (final/apple-shortcuts-workflows-af233cf2)

| סוג משוער | כמות | דוגמאות |
|---|---:|---|
| בדיקות | 1217 | `action_parity_test.go` · `actions_catalog_test.go` |
| מימוש | 875 | `action.go` · `actions_apple_app_intents.go` |
| משאבים ונכסים | 574 | `.gitattributes` · `.gitignore` |
| שירותים וליבה | 249 | `docs/ai-team/evidence/20261121-ai-provider-controls/bindings.json` · `docs/ai-team/evidence/20261121-ai-provider-controls/originals.zip` |
| תיעוד | 217 | `.agents/agents/dana.md` · `.agents/agents/eitan.md` |
| מודלים וחוזים | 113 | `cmd/cherri-migrate/install_identity.go` · `docs/apple-runtime/p10/coverage-evidence.schema.json` |
| מסכים וממשק | 92 | `actions_apple_preview_workflows.go` · `docs/ai-team/evidence/20261121-ai-provider-root-review/original-review.zip` |
| בנייה וכלים | 74 | `.codex/agents/dana.toml` · `.codex/agents/eitan.toml` |
<!-- /code-atlas-live-sync-20261221 -->

## לפני כתיבה ובדיקות

1. בדקו את הענף ואת השינויים המקומיים (`git status --short --branch` ו־`git rev-parse HEAD`).
2. קראו את `AGENTS.md` / `CLAUDE.md` ואת `EVIDENCE_ARCHIVE.md` לפני הוספת קבצים.
3. שמרו על הפרדת Upstream/Downstream; אל תשמרו ראיות, לוגים או `.xcresult` בתוך המאגר (שמרו תחת `/mnt/development/projects/agent-evidence/cherri/` או `.reports/`).
4. ודאו שכל קובץ קוד חדש רשום ב־`Package.swift` / `.xcodeproj` / מניפסט הבנייה המתאים.
