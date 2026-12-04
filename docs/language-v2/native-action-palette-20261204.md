# Native action palette search and Hebrew

This component extends the existing SwiftUI `ActionPaletteView` on source
`06bc39dd245e7fafb4f641d6eb8035bec01b23cb`. It consumes the same
`CherriCompiler.actionCatalog()` rows supplied by the document workspace and the
existing verified Actions provider projection. It introduces no action catalog,
compiler, source serializer, provider declarations or availability rules.

## Behavior

The palette searches the original callable name, Shortcuts identifier, title,
description, category, subcategory and App Intent metadata. Every query word
must match at least one supplied field. Exact names rank first, followed by exact
identifiers, exact titles and prefixes. Original array indices break ties.
Different callable names sharing a Shortcuts identifier remain separate rows.

With an empty search, rows are grouped by the exact category in the compiler
catalog, in first-seen order. The translated label for a missing category
explicitly says that the catalog did not provide one. Search results use their
ranked order. Compiler and provider counts identify their catalogs; these are
never represented as counts of actions in the compiled document.

Case, width and diacritics are folded only for matching. Foundation retained
Hebrew pointing in the actual test environment. Lookup therefore also ignores
Unicode nonspacing marks in the Hebrew block. The original metadata remains
byte-for-byte unchanged, including Hebrew letters, punctuation, category labels,
emoji and code. The rule uses the system's Unicode general category, without a
second table of characters. See the Unicode Standard's
[Hebrew block](https://www.unicode.org/charts/nameslist/c_0590.html) and
[Hebrew script description](https://www.unicode.org/versions/Unicode16.0.0/core-spec/chapter-9/).

Return adds a result only when the combined compiler and provider search has
exactly one row. An unavailable discovery row still counts when deciding whether
the search is ambiguous. Empty queries and marks that normalize to zero tokens
never submit a singleton catalog. Provider submission rechecks the original live insertion
guard before invoking the existing callback. Escape uses SwiftUI's native
cancel shortcut; the native search toolbar remains visible where supported.

The new `ActionPalette.strings` tables localize interface chrome into Hebrew and
preserve every existing English label and accessibility identifier. Metadata is
displayed with `Text(verbatim:)`. Code uses left-to-right layout, while controls
inherit the system's direction. Accessibility Dynamic Type removes the normal
two-line limit on descriptions and signatures. Empty results are a list row, so
provider import and activation controls remain reachable.

## Preserved boundaries

- `canActivateProvider` and `providerSelectionAllowed` retain their original
  bytes and conditions. The provider resource, inventory validation and
  declaration contract are unchanged.
- Selection uses the original `onSelect`/`onProviderSelect` callbacks. Source,
  cursor and document-generation validation remain in `CherriEditorView`.
- `WorkspaceView`, `CherriEditorView`, the original `CodeEditorView`, preview
  structures, parameter editing and compiler files are unchanged.
- No actions, including `Nothing`, are removed or synthesized. No output mode,
  action parameters, availability, language semantics or generated output change.
- This component uses native SwiftUI controls and adds no WebView or JavaScript.

## Verification and retained failures

The existing Linux compiler binary at the exact source pin, SHA256
`5e00dd522bf129d4d484fa6e82e7e23efa3f8043c454fadf11d38d79f7df99b1`,
ran `--actions-json` once. It returned 505 rows, all with original identifiers.
Its complete output is retained with SHA256
`db38d60757f43274bafb1ce75ce3801eea2b1bfbd27fb69018e997a519344966`.
No compiler build or compilation-semantic test was duplicated.

The coordinated Mac 2 Foundation window used the actual production search and
localization Swift sources plus the new XCTest files. It ran no app build,
simulator, native shortcut, signing or TestFlight action.

| Attempt | Observed result | Treatment |
| --- | --- | --- |
| 01 | Harness compilation failed because the manual invocation omitted the XCTest Swift overlay search path | Original diagnostics retained; no tests ran |
| 02 | 12 tests ran: 11 passed, one Hebrew pointing search failed | Actual failing assertion retained; production lookup corrected |
| 03 | All 10 search tests passed, including all 505 original identifiers and aliases | Search-only rerun after the normalization change; no localization rerun |
| 04 | The final async real-catalog case passed, 1 test, 0 failures and 0 skips | Only this case reran after adding the hosted compiler path and removing the standalone skip |

The three localization tests passed in attempt 02 and their source and
production helper remained unchanged in attempt 03. They validate real English
and Hebrew tables, format placeholders and verbatim percent/Unicode metadata.
The search cases cover ranking, aliases, multi-field queries, missing metadata,
exact categories, punctuation, empty normalized queries and cross-provider
ambiguity. The real-catalog case compares every original index and each
identifier's aliases, instead of asserting only an exit code or result count.

The hosted form of the real-catalog test calls `CherriCompiler.actionCatalog()`
directly; the standalone form consumes the retained CLI response. Missing
standalone input is an assertion failure, not a skip. Hosted localization tests
read application bundle resources; only the standalone runner reads source
resource paths.

Original streams, command arguments, SDK/compiler versions, input hashes and
the preceding failures are in
[`evidence/native-action-palette-20261204/foundation-public-originals.zip`](evidence/native-action-palette-20261204/foundation-public-originals.zip),
with a per-member SHA256 manifest alongside it. The independent source review
is retained separately and does not claim that it reran these tests.

The actual iOS simulator SDK also typechecked the final view and helpers against
the existing `Cherri.swiftmodule`. The validation file adds only an explicit
testable import before a byte-identical copy of the view. The original compiler
and provider source files were hash-matched to the base source; no model or
availability guard was stubbed. The first command incorrectly included both
device and simulator C-header slices and failed with a module redefinition.
Selecting only the original simulator slice passed without any source change.
Both command receipts, the module/source hashes and the final catalog test are
in `foundation-final-and-ios-typecheck.zip` with its own per-member manifest.

## Remaining native acceptance

The opt-in `ios/project-action-palette-acceptance.yml` adds only a separate UI
test target. Its manifest lists a read-only search/focus/count/empty-state case
for iPhone and iPad, plus an iPad native Escape case. Both require the exact
original synthetic document and leave its source untouched. Insertion and
Return acceptance must use a distinct document created through the real
document browser, because the original fixture helper has no filename override.
The shared fixture is never edited and restored for these tests.

Foundation results establish search and localization behavior. They do not
establish that the SwiftUI search field keeps focus while `.id(query)` resets
the list, that Return/Escape work through the app's actual responder chain, or
that iPhone/iPad rendering and insertion callbacks preserve the document.
Those require the coordinated native acceptance run on the integrated app.
The original stale-source guards and full product/release gates remain in force.
