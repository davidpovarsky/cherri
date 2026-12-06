# Candidate Preview catalog coverage

These measurements use the exact original comparison tool and captured
15 October 2026 macOS 27.0.1 / 26A434 inventories. They describe the candidate
651-definition source cohort, separate from the accepted 634-definition
integration. They do not refresh an installed device inventory or establish
native runtime acceptance.

| Population | Covered | Total | Missing |
| --- | ---: | ---: | ---: |
| Bundled Apple definitions | 383 | 434 | 51 |
| Discoverable installed first-party App Intents | 66 | 184 | 118 |
| All installed first-party App Intents | 66 | 258 | 192 |
| ToolKit Apple runnable entries | 120 | 956 | 836 |
| dyld action identifiers | 349 | 411 | 62 |

The candidate has 651 definitions and 535 distinct identifiers. All 17
Preview identifiers occur in the frozen source populations, unlike some
other newer families. These overlapping populations are never added
together. Discoverability also includes some widget/configuration intents;
it does not establish runnable target eligibility.

The zero OPEN_USER_PARAMETER and one NEEDS_RUNTIME_EVIDENCE result describe
only the comparison tool's modeled bundled parameter surface. They do not
cover every App Intent or close Preview's twelve refused native enum states.
See the sibling Preview qualification and open-gate records. Every generated
file retains the original generator bytes; source-boundary.json pins its
actual inputs and outputs.
