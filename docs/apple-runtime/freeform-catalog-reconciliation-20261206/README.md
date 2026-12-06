# Freeform candidate catalog reconciliation

These are outputs from the unchanged original comparison tool against the captured 15 October 2026 macOS27.0.1/26A434 inventories. They do not describe a fresh device inventory or runtime acceptance.

| Population | Covered | Total | Missing |
| --- | ---: | ---: | ---: |
| Discoverable Apple App Intents | 82 | 184 | 102 |
| All extracted first-party intents | 82 | 258 | 176 |
| ToolKit Apple runnable entries | 130 | 956 | 826 |
| Bundled action definitions | 383 | 434 | 51 |
| dyld action identifiers | 349 | 411 | 62 |

The current candidate has 667 callable definitions and 551 distinct identifiers. These populations overlap and must not be added. Sixteen Freeform source additions overlap ten runnable ToolKit records in this frozen source. Some missing discoverable records are widget, assistant, internal or test operations and require eligibility assessment before implementation. Zero modeled open bundled parameter keys applies only to the comparison tool's existing bundled-parameter model, not every App Intent parameter or runtime state. Source-boundary.json pins the original inputs and exact output bytes.
