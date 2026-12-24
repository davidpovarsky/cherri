# Cherri · שפת קיצורים

<!-- code-atlas-live-sync-20261221 -->
## קטלוג חי לענף הנוכחי (`upstream-sync/cherri-20261222`)

- **מאגר:** `davidpovarsky/cherri` · **ענף:** `upstream-sync/cherri-20261222` · **בסיס מסונכרן:** `823a4130fea6` · **תאריך סנכרון:** `2026-12-22`
- **סה״כ נתיבים במעקב (אחרי ניקיון):** `4,367` · **תיקיות קוד:** `111`
- **קבצי הקטלוג החי:** [תיקיות מימוש](.github/code-atlas/current/MODULES.md) · [עץ מלא](.github/code-atlas/current/TREE.txt) · [מפתח נתיבים](.github/code-atlas/current/paths.tsv) · [הצהרות קוד](.github/code-atlas/current/symbols.tsv)
- **כללי נקיות וראיות:** [`EVIDENCE_ARCHIVE.md`](EVIDENCE_ARCHIVE.md) · [`.github/workflows/evidence-hygiene-guard.yml`](.github/workflows/evidence-hygiene-guard.yml)

### עץ ברמה העליונה (upstream-sync/cherri-20261222)

```text
  .agents/  (16)
  .codex/  (7)
  .gitattributes
  .github/  (28)
  .gitignore
  AGENTS.md
  CLAUDE.md
  CODE_ATLAS.md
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
  actions_apple_books_workflows.go
  actions_apple_freeform_workflows.go
  actions_apple_journal_workflows.go
  actions_apple_mail_workflows.go
  actions_apple_maps_navigation.go
  actions_apple_notes_workflows.go
  actions_apple_preview_workflows.go
  actions_apple_safari_workflows.go
  actions_apple_shortcuts_workflows.go
  actions_apple_voicememos_workflows.go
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
  actions_notes_filter.go
  actions_notes_library_filter.go
  actions_std.go
  app_intent_test.go
  apple_app_intents_delete_shortcuts_test.go
  apple_app_intents_followup_test.go
  apple_app_intents_native_test.go
  apple_books_catalog_execution_test.go
  apple_books_workflows_native_test.go
  apple_freeform_catalog_execution_test.go
  apple_freeform_factory_identity_test.go
  apple_freeform_workflows_native_test.go
  apple_journal_catalog_execution_test.go
  apple_journal_workflows_native_test.go
  apple_mail_workflow_reference_boundary_test.go
  apple_mail_workflows_native_test.go
  apple_maps_navigation_native_test.go
  apple_notes_catalog_execution_test.go
  apple_notes_descriptor_dispatch_test.go
  apple_notes_factory_identity_test.go
  apple_notes_filter_metadata_capability_test.go
  apple_notes_filter_native_test.go
  apple_notes_upstream_filter_test.go
  apple_notes_workflows_native_test.go
  apple_preview_catalog_execution_test.go
  apple_preview_workflows_native_test.go
  apple_safari_workflow_carriers_test.go
  apple_safari_workflows_native_test.go
  apple_shortcuts_catalog_execution_test.go
  apple_shortcuts_factory_identity_test.go
  apple_shortcuts_workflows_native_test.go
  apple_voicememos_workflows_native_test.go
  apple_watch_sirikit_additional_test.go
  apple_watch_sirikit_test.go
  architecture_cutover_test.go
  archive_format_codec.go
  archive_format_codec_test.go
  ... (+652 more)
```

### התפלגות נתיבים (upstream-sync/cherri-20261222)

| סוג משוער | כמות | דוגמאות |
|---|---:|---|
| בדיקות | 1486 | `action_parity_test.go` · `actions_catalog_test.go` |
| מימוש | 1037 | `action.go` · `actions_apple_app_intents.go` |
| משאבים ונכסים | 983 | `.gitattributes` · `.gitignore` |
| תיעוד | 265 | `.agents/agents/dana.md` · `.agents/agents/eitan.md` |
| שירותים וליבה | 263 | `compat/cherri-2.4/signing_service.go` · `compat/cherri-3.0/signing_service.go` |
| מסכים וממשק | 125 | `actions_apple_preview_workflows.go` · `docs/ai-team/evidence/20261121-ai-provider-root-review/original-review.zip` |
| מודלים וחוזים | 121 | `cmd/cherri-migrate/install_identity.go` · `docs/apple-runtime/p10/coverage-evidence.schema.json` |
| בנייה וכלים | 87 | `.codex/agents/dana.toml` · `.codex/agents/eitan.toml` |
<!-- /code-atlas-live-sync-20261221 -->

[תיקיות מימוש](.github/code-atlas/MODULES.md) · [עץ מלא](.github/code-atlas/TREE.txt) · [מפתח נתיבים](.github/code-atlas/paths.tsv) · [הצהרות נבחרות](.github/code-atlas/symbols.tsv)

**בחירת גרסה** · המדריך להלן מתייחס לענף ברירת המחדל `main`. לפני עריכה השוו את ענף העבודה ואת מזהה הגרסה. המפה מתעדת את מבנה הפרויקט ואינה מעניקה הרשאות כתיבה.

מדריכים נוספים למבנים אחרים באותו מאגר

- [`agent/cherri-p10-apple-actions-coverage` · 3fdf58c53f](.github/code-atlas/product/GUIDE.md)

**davidpovarsky/cherri** · [עץ הגרסה](https://github.com/davidpovarsky/cherri/tree/a35312a7435e5648989234c45ed6f478e3ded6e6/) · 151 נתיבים

`main` · `a35312a7435e5648989234c45ed6f478e3ded6e6`

מקור ההשוואה — [electrikmilk/cherri](https://github.com/electrikmilk/cherri/tree/c50f7fca4ad075878e4c52cba999b7328ad432ae) · c50f7fca4ad075878e4c52cba999b7328ad432ae

## משימה לדוגמה · מעקב מקלט עד קיצור

| תפקיד | מקום בעץ | דוגמה או הצהרה | השוואת הדוגמה |
|---|---|---|---|
| כניסה | [`main.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/main.go) | ↩  | נתיב משותף שהשתנה |
| ניתוח | [`parser.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/parser.go) | ↩  | נתיב משותף שהשתנה |
| פעולות | [`action.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/action.go) | ↩  | נתיב משותף שהשתנה |
| יצירת קיצור | [`shortcutgen.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/shortcutgen.go) | ↩  | נתיב משותף שהשתנה |
| בדיקות | [`cherri_test.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/cherri_test.go) | ↩  | נתיב משותף שהשתנה |

המבנה כאן מבוסס על קובצי Go בשורש. לסכמות ולשכבות החדשות עברו למדריך ענף העבודה.

## קטלוג אחד לשני המהדרים

פעולה או טריגר מוגדרים פעם אחת, ו-`scripts/sync-shared-compiler` מעביר אותם לשני המהדרים, לרישום העורך ולתיעוד. ההסבר המלא ב-[`compat/README.md`](compat/README.md).

- `shared_compiler_catalog_test.go` ו-`compat/cherri-3.0/shared_*_generated.go`: משלנו אל המקורי.
- `official_actions.go` ו-`official_actions.json`: מהמקורי אלינו.
- `shared_compiler_*_test.go`: בדיקות שנכשלות כשצד אחד מפגר, והשוואת התוצאה של כל פעולה, טריגר וייבוא.

## איפה משלבים שינוי

| תפקיד | מקום בעץ | דוגמה או הצהרה | השוואת הדוגמה |
|---|---|---|---|
| ארגומנטים | [`args.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/args.go) | ↩  | נתיב משותף שהשתנה |
| אסימונים | [`token.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/token.go) | ↩  | נתיב משותף שהשתנה |
| משתנים | [`variables.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/variables.go) | ↩  | נתיב משותף שהשתנה |
| פענוח | [`decompile.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/decompile.go) | ↩  | נתיב משותף שהשתנה |

הטבלה מתארת סדר בדיקה מומלץ. הדוגמאות בתיקיות הן נקודות עיון. התאימו את השינוי למחלקה או לממשק הקיימים לאחר בדיקת הקריאות והבעלות.

## לפני כתיבה ובדיקות

1. בדקו את הענף ואת השינויים המקומיים. קראו את הוראות המאגר והוראות התיקיות החלות על הקובץ. [`AGENTS.md`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/AGENTS.md)
2. השוו את שורות היעד למקור ולהיסטוריה. שמרו את קוד המקור ואת החוזים הקיימים. הרחבה מקומית שייכת לשכבת הפורק. נתיב חדש או שונה אינו הוכחת בעלות.
3. ודאו שהקובץ נכלל ביעד, בחבילה או ברישום הנכון. אתרו את הוראות הבנייה במאגר ובצרכן.
4. התחילו בבדיקה הקרובה לפעולה, שחזרו את המקרה המקורי והוסיפו מקרה גבול. [`cherri_test.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/cherri_test.go) · [`tests/lumen/kilo_smoke.py`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/tests/lumen/kilo_smoke.py) · [`tests/lumen/kilo_compare.py`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/tests/lumen/kilo_compare.py)
5. ודאו שההפרש כולל רק את השינוי שלכם. תעדו גרסה, קבצים ובדיקות בפועל.

```sh
git status --short --branch
git rev-parse HEAD
git log -5 --oneline -- "main.go"
git diff --check
```

## עץ ברמה העליונה

```text
  .agents/  (16)
  .codex/  (7)
  .github/  (8)
  AGENTS.md
  actions/  (24)
  assets/  (1)
  docs/  (7)
  scripts/  (1)
  shortcuts/  (1)
  tests/  (46)
  tools/  (1)
```

## אינדקס לפי שמות ונתיבים

| סוג משוער | כמות | דוגמאות |
|---|---:|---|
| בנייה וכלים | 9 | [`flake.lock`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/flake.lock) · [`.github/FUNDING.yml`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/.github/FUNDING.yml) |
| בדיקות | 47 | [`cherri_test.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/cherri_test.go) · [`tests/ai.cherri`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/tests/ai.cherri) |
| מימוש נוסף | 24 | [`args.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/args.go) · [`docs.go`](https://github.com/davidpovarsky/cherri/blob/a35312a7435e5648989234c45ed6f478e3ded6e6/docs.go) |

העץ משקף את גרסת המקור שלפני הוספת המדריך. הסיווג האוטומטי הוא כלי איתור. סימוני ההצהרות נלקחו מסריקה טקסטואלית של קובצי מפתח לפי מזהה Git. היקף הבדיקות במדריך הוא המלצה בלבד.
