# Cherri · שפת קיצורים

[חזרה למפת המאגר](../../../CODE_ATLAS.md) · [תיקיות מימוש](MODULES.md) · [עץ מלא](TREE.txt) · [מפתח נתיבים](paths.tsv) · [הצהרות נבחרות](symbols.tsv)

**davidpovarsky/cherri** · [עץ הגרסה](https://github.com/davidpovarsky/cherri/tree/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/) · 502 נתיבים

`agent/cherri-p10-apple-actions-coverage` · `3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b`

מקור ההשוואה — [electrikmilk/cherri](https://github.com/electrikmilk/cherri/tree/c50f7fca4ad075878e4c52cba999b7328ad432ae) · c50f7fca4ad075878e4c52cba999b7328ad432ae

## משימה לדוגמה · תמיכה בתחביר חדש

| תפקיד | מקום בעץ | דוגמה או הצהרה | השוואת הדוגמה |
|---|---|---|---|
| פירוק תחביר | [`internal/language/syntax`](https://github.com/davidpovarsky/cherri/tree/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/syntax) | [`internal/language/syntax/ast.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/syntax/ast.go) [Node](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/syntax/ast.go#L8) | ללא התאמה במקור |
| ניתוח | [`internal/language/analysis`](https://github.com/davidpovarsky/cherri/tree/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/analysis) | [`internal/language/analysis/analyzer.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/analysis/analyzer.go) [Symbol](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/analysis/analyzer.go#L16) | ללא התאמה במקור |
| המרה לייצוג ביניים | [`internal/language/lower`](https://github.com/davidpovarsky/cherri/tree/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/lower) | [`internal/language/lower/lower.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/lower/lower.go) [BindingRef](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/lower/lower.go#L27) | ללא התאמה במקור |
| הפקת פלט | [`internal/language/backend`](https://github.com/davidpovarsky/cherri/tree/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/backend) | [`internal/language/backend/control.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/backend/control.go) [WFMenuItem](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/backend/control.go#L16) | ללא התאמה במקור |
| בדיקת התאמה | [`action_parity_test.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/action_parity_test.go) | ↩ [ActionParityFixture](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/action_parity_test.go#L21) | ללא התאמה במקור |

לשינוי קטלוג מצאו את מחולל הסכמה לפני עדכון פלט. בדקו קיצור קיים וקלט שגוי והצליבו עם אתר התיעוד והתצוגה המקדימה.

## איפה משלבים שינוי

| תפקיד | מקום בעץ | דוגמה או הצהרה | השוואת הדוגמה |
|---|---|---|---|
| סכמות | [`internal/language/schema`](https://github.com/davidpovarsky/cherri/tree/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/schema) | [`internal/language/schema/schema.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/schema/schema.go) [OmissionPolicy](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/schema/schema.go#L20) | ללא התאמה במקור |
| ייצוג פנימי | [`internal/language/ir`](https://github.com/davidpovarsky/cherri/tree/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/ir) | [`internal/language/ir/ir.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/ir/ir.go) [NativeActionNode](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/ir/ir.go#L6) | ללא התאמה במקור |
| כלי עורך | [`internal/language/lsp`](https://github.com/davidpovarsky/cherri/tree/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/lsp) | [`internal/language/lsp/server.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/lsp/server.go) [Server](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/lsp/server.go#L18) | ללא התאמה במקור |
| מעטפת iOS | [`ios/CherriApp`](https://github.com/davidpovarsky/cherri/tree/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/ios/CherriApp) | [`ios/CherriApp/App/CherriApp.swift`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/ios/CherriApp/App/CherriApp.swift) [CherriApp](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/ios/CherriApp/App/CherriApp.swift#L4) | ללא התאמה במקור |
| השוואת קיצורים | [`internal/shortcutcompare`](https://github.com/davidpovarsky/cherri/tree/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/shortcutcompare) | [`internal/shortcutcompare/compare.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/shortcutcompare/compare.go) [Difference](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/shortcutcompare/compare.go#L22) | ללא התאמה במקור |

הטבלה מתארת סדר בדיקה מומלץ. הדוגמאות בתיקיות הן נקודות עיון. התאימו את השינוי למחלקה או לממשק הקיימים לאחר בדיקת הקריאות והבעלות.

## לפני כתיבה ובדיקות

1. בדקו את הענף ואת השינויים המקומיים. קראו את הוראות המאגר והוראות התיקיות החלות על הקובץ. [`AGENTS.md`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/AGENTS.md)
2. השוו את שורות היעד למקור ולהיסטוריה. שמרו את קוד המקור ואת החוזים הקיימים. הרחבה מקומית שייכת לשכבת הפורק. נתיב חדש או שונה אינו הוכחת בעלות.
3. ודאו שהקובץ נכלל ביעד, בחבילה או ברישום הנכון. [`ios/WebPreview/package.json`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/ios/WebPreview/package.json)
4. התחילו בבדיקה הקרובה לפעולה, שחזרו את המקרה המקורי והוסיפו מקרה גבול. [`action_parity_test.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/action_parity_test.go) · [`cherri_test.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/cherri_test.go) · [`native_test.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/native_test.go) · [`modules_test.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/modules_test.go) · [`signing_test.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/signing_test.go)
5. ודאו שההפרש כולל רק את השינוי שלכם. תעדו גרסה, קבצים ובדיקות בפועל.

```sh
git status --short --branch
git rev-parse HEAD
git log -5 --oneline -- "internal/language/syntax"
git diff --check
```

## עץ ברמה העליונה

```text
  .agents/  (16)
  .codex/  (7)
  .github/  (10)
  AGENTS.md
  actions/  (25)
  assets/  (1)
  cmd/  (1)
  docs/  (136)
  internal/  (41)
  ios/  (20)
  scripts/  (3)
  shortcuts/  (1)
  skills/  (16)
  testdata/  (2)
  tests/  (72)
  tools/  (62)
```

## אינדקס לפי שמות ונתיבים

| סוג משוער | כמות | דוגמאות |
|---|---:|---|
| בנייה וכלים | 75 | [`flake.lock`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/flake.lock) · [`ios/project.yml`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/ios/project.yml) |
| בדיקות | 143 | [`action_parity_test.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/action_parity_test.go) · [`internal/shortcutcompare/compare_test.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/shortcutcompare/compare_test.go) |
| מימוש נוסף | 54 | [`internal/shortcutcompare/compare.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/shortcutcompare/compare.go) · [`internal/shortcutcompare/normalize.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/shortcutcompare/normalize.go) |
| מצב ובקרים | 1 | [`compiler_state.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/compiler_state.go) |
| מודלים וחוזים | 6 | [`internal/language/schema/schema.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/schema/schema.go) · [`internal/language/schema/metadata.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/schema/metadata.go) |
| רכיבי ממשק | 2 | [`internal/language/backend/control.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/backend/control.go) · [`shared_control.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/shared_control.go) |
| שירותים וגישור | 8 | [`internal/language/lsp/server.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/internal/language/lsp/server.go) · [`ios_bridge.go`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/ios_bridge.go) |
| מסכים ותצוגה | 4 | [`ios/CherriApp/App/WorkspaceView.swift`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/ios/CherriApp/App/WorkspaceView.swift) · [`ios/CherriApp/Editor/CherriEditorView.swift`](https://github.com/davidpovarsky/cherri/blob/3fdf58c53f9a5acbe09cfbc58ad5770701d5bb3b/ios/CherriApp/Editor/CherriEditorView.swift) |

העץ משקף את גרסת המקור שלפני הוספת המדריך. הסיווג האוטומטי הוא כלי איתור. סימוני ההצהרות נלקחו מסריקה טקסטואלית של קובצי מפתח לפי מזהה Git. היקף הבדיקות במדריך הוא המלצה בלבד.
