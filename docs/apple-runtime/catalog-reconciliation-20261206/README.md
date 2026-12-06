# Catalog reconciliation — 6 December 2026

This report compares the exact 634-action Safari candidate (implementation `ab8a4fce45bd913fe75391db4ea055729002c0cb`) with the original captured Apple inventories using the repository's unchanged `tools/shortcut-runtime/compare_cherri.py`. The catalog has 518 distinct native identifiers. [source-boundary.json](source-boundary.json) pins every input and output; the catalog SHA-256 is `a6eaad91b11610814ae76eae9c6049e02b8545008060f29deb11ebc6d5b6c10f`.

The compared Apple inventories were captured on **15 October 2026, macOS 27.0.1, build 26A434**. This is a new comparison of retained sources, not a newly extracted installed-device inventory or native runtime acceptance.

| Original source population | Covered identifiers | Source total | Missing identifiers |
|---|---:|---:|---:|
| Bundled action definitions | 383 | 434 | 51 |
| Discoverable installed first-party App Intents | 49 | 184 | 135 |
| All installed first-party App Intents | 49 | 258 | 209 |
| ToolKit `apple_link_runnable` records | 103 | 956 | 853 |
| dyld identifiers | 349 | 411 | 62 |

These populations overlap and must not be summed. The historic 118 missing built-ins (316/434) and 173 missing discoverable installed intents (11/184) refer to earlier catalog comparisons. They are preserved as history and replaced by the measured counts above for this specific catalog and frozen source snapshot.

The 184 discoverable installed records include widget and configuration intents. A missing record is not automatically an eligible callable action. The 24 newer Safari IDs are absent from this frozen installed-app inventory, so they are not subtracted from its denominator. ToolKit has a different and broader source population; its 853 missing runnable records are not additional disjoint actions.

The parameter comparison reports zero `OPEN_USER_PARAMETER` dispositions within its modeled built-in surface. It also retains one `NEEDS_RUNTIME_EVIDENCE` disposition. This is not a claim that all Apple App Intent parameters, all platforms, or all runtime behavior are covered.

The missing-ID files and [parameter-dispositions.json](parameter-dispositions.json) are exact original-tool outputs. Further implementation must establish current platform eligibility, original native contracts and actual parameter behavior before adding a callable. Apple Preview.app's 17 document/page intents are a candidate family for that separate work; this report does not implement or qualify them.
