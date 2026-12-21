# cherri · מפת קוד וקטלוג מאגר

<!-- code-atlas-live-sync-20261221 -->
## קטלוג חי לענף הנוכחי (`fix/lumen-empty-registry-itorah07`)

- **מאגר:** `davidpovarsky/cherri` · **ענף:** `fix/lumen-empty-registry-itorah07` · **בסיס מסונכרן:** `97b806254d54` · **תאריך סנכרון:** `2026-12-21`
- **סה״כ נתיבים במעקב (אחרי ניקיון):** `165` · **תיקיות קוד:** `5`
- **קבצי הקטלוג החי:** [תיקיות מימוש](.github/code-atlas/current/MODULES.md) · [עץ מלא](.github/code-atlas/current/TREE.txt) · [מפתח נתיבים](.github/code-atlas/current/paths.tsv) · [הצהרות קוד](.github/code-atlas/current/symbols.tsv)
- **כללי נקיות וראיות:** [`EVIDENCE_ARCHIVE.md`](EVIDENCE_ARCHIVE.md) · [`.github/workflows/evidence-hygiene-guard.yml`](.github/workflows/evidence-hygiene-guard.yml)

### עץ ברמה העליונה (fix/lumen-empty-registry-itorah07)

```text
  .agents/  (16)
  .codex/  (7)
  .github/  (11)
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
  tests/  (56)
  token.go
  toolkit.go
  tools/  (1)
  variables.go
  version.go
```

### התפלגות נתיבים (fix/lumen-empty-registry-itorah07)

| סוג משוער | כמות | דוגמאות |
|---|---:|---|
| בדיקות | 57 | `cherri_test.go` · `tests/a11y.cherri` |
| משאבים ונכסים | 33 | `.gitignore` · `LICENSE` |
| תיעוד | 31 | `.agents/agents/dana.md` · `.agents/agents/eitan.md` |
| מימוש | 25 | `action.go` · `actions_std.go` |
| בנייה וכלים | 19 | `.codex/agents/dana.toml` · `.codex/agents/eitan.toml` |
<!-- /code-atlas-live-sync-20261221 -->

## לפני כתיבה ובדיקות

1. בדקו את הענף ואת השינויים המקומיים (`git status --short --branch` ו־`git rev-parse HEAD`).
2. קראו את `AGENTS.md` / `CLAUDE.md` ואת `EVIDENCE_ARCHIVE.md` לפני הוספת קבצים.
3. שמרו על הפרדת Upstream/Downstream; אל תשמרו ראיות, לוגים או `.xcresult` בתוך המאגר (שמרו תחת `/mnt/development/projects/agent-evidence/cherri/` או `.reports/`).
4. ודאו שכל קובץ קוד חדש רשום ב־`Package.swift` / `.xcodeproj` / מניפסט הבנייה המתאים.
