# Cherri · שפת קיצורים

<!-- code-atlas-live-sync-20261221 -->
## קטלוג חי לענף הנוכחי (`main`)

- **מאגר:** `davidpovarsky/cherri` · **ענף:** `main` · **בסיס מסונכרן:** `382c20ef2e07` · **תאריך סנכרון:** `2026-12-21`
- **סה״כ נתיבים במעקב (אחרי ניקיון):** `154` · **תיקיות קוד:** `3`
- **קבצי הקטלוג החי:** [תיקיות מימוש](.github/code-atlas/current/MODULES.md) · [עץ מלא](.github/code-atlas/current/TREE.txt) · [מפתח נתיבים](.github/code-atlas/current/paths.tsv) · [הצהרות קוד](.github/code-atlas/current/symbols.tsv)
- **כללי נקיות וראיות:** [`EVIDENCE_ARCHIVE.md`](EVIDENCE_ARCHIVE.md) · [`.github/workflows/evidence-hygiene-guard.yml`](.github/workflows/evidence-hygiene-guard.yml)

### עץ ברמה העליונה (main)

```text
  .agents/  (16)
  .codex/  (7)
  .github/  (9)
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
  actions/  (24)
  actions_std.go
  args.go
  assets/  (1)
  cherri_test.go
  copy_paste.go
  decompile.go
  docs/  (7)
  docs.go
  flake.lock
  flake.nix
  functions.go
  glyphs.go
  go.mod
  go.sum
  import.go
  includes.go
  main.go
  output.go
  packages.go
  parser.go
  raw_actions.go
  references.go
  scripts/  (1)
  search.go
  shortcut.go
  shortcutgen.go
  shortcuts/  (1)
  signing.go
  stdlib.cherri
  tests/  (46)
  token.go
  toolkit.go
  tools/  (1)
  variables.go
  version.go
```

### התפלגות נתיבים (main)

| סוג משוער | כמות | דוגמאות |
|---|---:|---|
| בדיקות | 47 | `cherri_test.go` · `tests/a11y.cherri` |
| משאבים ונכסים | 33 | `.gitignore` · `LICENSE` |
| תיעוד | 32 | `.agents/agents/dana.md` · `.agents/agents/eitan.md` |
| מימוש | 25 | `action.go` · `actions_std.go` |
| בנייה וכלים | 17 | `.codex/agents/dana.toml` · `.codex/agents/eitan.toml` |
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
