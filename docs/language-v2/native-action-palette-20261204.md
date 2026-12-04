# Native action palette search and Hebrew

## Frozen native checkpoint: acceptance incomplete

The latest native candidate is frozen for review and reproduction. The original
single-Escape assertion still fails. It is not an accepted Escape fix or a
release-ready palette. The final comparative state retains both the owned
field command and the existing Done button's cancellation shortcut; this is a
diagnostic checkpoint, not a decision to ship two cancellation routes.

The earlier search/localization implementation remains published at
`0e4c66b7cfa4d652f47c58a390b85ed3cd531294`, with its metadata child
`6594d42ceccddb810db7f3d139e82fec1bd23d84`. The later native source and
evidence are kept on a separate checkpoint branch. No iPhone execution,
insertion/persistence acceptance, full native qualification or TestFlight
promotion is credited to this checkpoint. See `native-checkpoint.json` in the
evidence directory for the exact frozen inputs and remaining gates.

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
guard before invoking the existing callback. The native search control remains
outside the result list's changing identity. Escape cancellation is subject to the native results
below; a source-level key command alone is not proof that the focused search
field delivers the key or that the palette dismisses.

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
- This component uses native SwiftUI and UIKit controls and adds no WebView or JavaScript.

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

The actual iOS simulator SDK also typechecked the prior search/localization view
and helpers published at `0e4c66b7cfa4d652f47c58a390b85ed3cd531294`, against
the existing `Cherri.swiftmodule`. This historical manual typecheck does not
apply to the later native checkpoint view; its separate actual build receipts
are listed below. The validation file adds only an explicit
testable import before a byte-identical copy of the view. The original compiler
and provider source files were hash-matched to the base source; no model or
availability guard was stubbed. The first command incorrectly included both
device and simulator C-header slices and failed with a module redefinition.
Selecting only the original simulator slice passed without any source change.
Both command receipts, the module/source hashes and the final catalog test are
in `foundation-final-and-ios-typecheck.zip` with its own per-member manifest.

## Native acceptance and retained failures

The opt-in `ios/project-action-palette-acceptance.yml` adds only a separate UI
test target. Its manifest lists a read-only search/focus/count/empty-state case
for iPhone and iPad, plus an iPad native Escape case. Both require the exact
original synthetic document and leave its source untouched. Insertion and
Return acceptance must use a distinct document created through the real
document browser, because the original fixture helper has no filename override.
The shared fixture is never edited and restored for these tests.

Foundation results establish search and localization behavior. The actual iPad
search case additionally verifies uninterrupted two-part identifier typing,
the original 505-to-1 count, a zero-result state, reachable provider controls,
native Done dismissal and unchanged source. The same source and product must
also pass the independent Escape case before the iPad receipt can pass.
Return/insertion and the iPhone lane require their own recorded execution.
The original stale-source guards and full product/release gates remain in force.

| Native attempt | Actual result | Retained meaning |
| --- | --- | --- |
| iPad 01 | App/test build passed; 0 passed, 2 failed, 0 skipped | The empty-state assertion incorrectly required a static label to be a hit target; the following case inherited that open sheet. The second case did not reach Escape. The original shared source remained unchanged. |
| iPad 02 | App/test build passed; search passed, Escape failed, 0 skipped | The focused search retained its query and the palette remained present after the original single Escape. Full app/source/XCTest product binding passed, but the overall receipt remains failed. |
| iPad 03 | App/test build passed; search passed, Escape failed, 0 skipped | A scoped priority key-command candidate preserved search behavior but did not resolve the observed Escape failure. This is not an accepted keyboard fix. |
| Keyboard controls 01 | App/test build passed; Command-A and Left Arrow both passed, 0 skipped | Query replacement and caret movement were observed on the same native search path. These controls do not establish Escape delivery or dismissal. |
| iPad 04 | App/test build passed; search, Command-A and Left Arrow passed; Escape failed, 0 skipped | A palette-owned UISearchBar preserved the other behavior but did not pass the unchanged one-Escape case. The receipt and artifact sidecar remain overall failures. |
| Responder preflight 01 | App/test build passed; the Arrow case failed before focus or typing | The standalone UISearchTextField appeared as a generic AX TextField. The original `app.searchFields` query therefore found no element. This run provides no key-routing observation. |
| Responder preflight 02 | Arrow passed, 0 failures/skips; source/app/XCTest closure and fresh responder binding passed | The actual standalone field was first responder with one priority Escape command, self target and positive eligibility. This establishes the observed route and eligibility, not successful Escape dispatch. |
| iPad 05 | App/test build passed; search, Command-A and Left Arrow passed; Escape failed, 0 skipped | The direct first-responder candidate still failed the original one-Escape assertion. Post-failure AX retained `workflow`, keyboard focus and Done. Full product/source bindings matched, but the overall receipt remains failed and insertion remains gated. |
| Escape delivery diagnostic 01 | Build passed; the unchanged Escape case failed, 0 skipped | The bound DEBUG log recorded only one editing-start marker. It recorded neither ordinary `workflow` typing nor Escape in the selected public hooks. This does not identify or exclude the actual delivery path. |
| Toolbar cancellation control 01 | Build passed; the unchanged Escape case failed, 0 skipped | Adding the documented cancellation shortcut to the existing Done button did not pass the original assertion. The field command was temporarily retained to isolate the two-modifier comparison. Source/app/test bindings matched; the receipt and sidecar remain failed. |

The original iPad 01 receipt and focused review archive are retained in the
authorized evidence custody as
`palette-ipad-01-review-originals.zip`, SHA256
`52b4e8ed70a61ea08495b738f741907608c5306a528b434f2686ec82de14d25c`.
The later read-only responder inspection is diagnostic evidence only. It found
the palette controller and its enabled priority Escape command on the native
search responder path. That establishes command availability, not dispatch or
successful dismissal. No diagnostic breakpoint or debugger invocation earns
native acceptance credit.

### Exact native execution and document binding

The opt-in tests use the original common acceptance runner from
`f784438e34cf356b3d4167d74217eba6c472d8fa` as an integration prerequisite. Its
bytes must match SHA256 `20fd9d01ac7bdee1fb3b4a7c468caefc3a1b16cc11d25d3dc3ffa747e16dd252`.
`NativeActionPaletteAcceptance/test_artifact_closure.py` invokes that unchanged
runner and writes a separate sidecar. It binds the original receipt to the full
built and installed XCTest runner bundle, including the test bundle, debug
libraries and embedded runtime dependencies, plus the generated xctestrun and
the actual project/scheme files. Its first snapshot must finish before the
original runner creates `selected-product-tests.log`; a late observation fails
closed. The original receipt is never edited to add this evidence.

The insertion case is deliberately separate from the read-only manifest. It
requires that passing same-source iPad receipt and artifact sidecar. It uses
the existing native Back/Browse/Create Document route, requires an exactly empty
new editor before typing, and closes it through the original browser to save.
The observed Files local-provider group is resolved from `simctl`, rather than
assuming that DocumentGroup saves new documents under the app's Documents
directory. Both locations are snapshotted before and after. Every preexisting
regular `.cherri` file must remain byte-identical, and exactly one new local
file must contain the nine UTF-8 bytes `nothing()`. Other file types are outside
this document snapshot. No fixture is edited and restored, and the Python
adapter never writes a document or substitutes a callback for UI input.

The insertion adapter reuses the accepted managed `test-without-building`
command. It requires unchanged membership and bytes for the complete app
Swift/strings input set and every acceptance input, and unchanged test products
before and after execution. The original shared navigation UI04 result remains
an overall persistence failure: its UI assertions passed, but it did not take
the Files group before snapshot. It provides the observed UI route only, not a
passing persistence baseline for this component.

Actual native receipts, when present, apply only to their recorded app, source,
test products, device and catalog expectations. In particular, the reused
original compiler framework is not a qualification of the newer Go compiler.

### Bounded Escape diagnosis

The retained native failures were investigated on the same recorded app/PID,
without changing the original one-Escape assertion. Original read-only
responder observations found the palette controller and its priority command
on the search responder chain. A matching target class establishes availability;
it is not proof of pointer identity or dispatch. Entry breakpoints did not
observe the palette cancellation handler in the recorded diagnostic execution.

The successful command-list collector then recorded 22 validation entries,
all for `paste:`, not the palette command. Separate public eligibility probes
at those points returned `true` for the one attached palette controller. Six
observed `UIApplication.sendEvent` calls contained touch events. That bounded
observation does not cover every possible key-command dispatch path and does
not establish that XCTest failed to deliver a hardware key. A subsequent
passive breakpoint on the search cancellation selector already observed in
the responder data produced no matching entry. No private action was invoked.
The original post-failure AX still showed the exact query `workflow`, keyboard
focus, Done and 417 of 505 results.

All diagnostic setup failures are retained alongside successful observations.
The first read-only inspections detached explicitly. Later command-list
observations required terminating only their exact owned LLDB process after
the test finished; the app's original PID was then observed running normally.
Neither a debugger observation nor that cleanup is native acceptance credit.

The following names and hashes identify originals in the authorized evidence
custody. This checkpoint change adds none of these archives, raw AX dumps,
logs or screenshots. They are evidence references, not sanitized
public payloads. The existing publication policy quarantines archives and
raster media regardless of synthetic fixture intent; the original staging
attempt also failed `SYNTHETIC_PROVENANCE_MISSING`. No publisher PASS is claimed.

| Custody archive | SHA256 | Included files |
| --- | --- | --- |
| `palette-ipad-02-03-originals.zip` | `97ff6573ac39960a7757a863b4f38914f457d36b79d209172be390e6a5043e0c` | 56 original streams, receipts, product/source bindings and candidate input files |
| `escape-diagnostics-pre06-originals.zip` | `2954b9aca9359c4aa6b7ed04404cae73586b6f08a9a057ce901e5faa1c1cfd05` | 40 files, including failed preparations and their cleanup |
| `escape-diagnostics-06-07-originals.zip` | `136f18081e04f7da191ee7550821f4d7ce8500fccdacc8aa0b4d558cdaa3f9e2` | 24 original files and the exported AX text for the final passive observation |
| `palette-keyboard-controls-01-originals.zip` | `4934a0170aea95678a3cae1b7965e32e632317e853a5c194c5979592871790ff` | 27 files binding the two passing controls to their exact app, tests and source |
| `palette-ipad-04-originals.zip` | `60a7813e6db73457287d4f19a51b3f72741bdc6c6ba8d3d002686e192522d4bc` | 29 files binding the failed UISearchBar candidate, including its exact source |
| `palette-search-responder-preflight-01-public-originals.zip` | `ecc7ff4bafb70ac61c13a48ce88ea10dd3dd503f8c28b9ce0c5354b2ab25b7e4` | 33 original inputs, receipts, streams and AX evidence for the pre-focus accessibility failure |
| `palette-search-responder-preflight-02-originals.zip` | `4b1a3587822b2e6254dadb734d7d815a15454e6b7506e80a315f5d6077f102a6` | 32 original files binding the passing Arrow preflight and fresh native responder observation |
| `palette-ipad-05-originals.zip` | `4efce00d40dbc607106a7f55f097f6e97cb5607fef23b3da51c6068063786c09` | 44 files retaining the direct-responder candidate's 3-pass/1-Escape-failure result and actual AX |
| `palette-escape-delivery-01-originals.zip` | `41d4c0d04b136306cfc97151954b6cc4657ca65b293ad476770a093c5ccc0bd1` | 41 original files binding the unchanged Escape failure, public-entry-point observation and actual AX |
| `palette-toolbar-cancel-control-01-originals.zip` | `1dc3103b0c96385b5a6bb9ad1f69297f4b5f894287dc8cc722ff298f9ac98056` | 41 original files binding the failed two-modifier Done control, complete source/product maps and exported AX |

Each custody archive contains a per-member byte count and SHA256 manifest.
Full native result bundles and media remain at the authorized Mac paths
recorded in the original receipts. `native-checkpoint.json` exposes bounded
metadata and content hashes only. Exact custody paths and the rejected staging
inventory are retained separately from the public checkpoint.
The separate `keyboard-diagnostic-manifest.json` selects two read-only controls
for Command-A query replacement and Left Arrow caret movement. It also has a
one-case responder preflight that reuses the Arrow control. These controls do
not replace or relax the original Escape requirement.

The frozen candidate uses a standalone palette-owned `UISearchTextField`.
Apple documents [standalone search-field usage](https://developer.apple.com/documentation/uikit/uisearchtextfield)
and the public [key-command priority property](https://developer.apple.com/documentation/uikit/uikeycommand/wantspriorityoversystembehavior).
No readonly UISearchBar property is replaced, and no global handler, private
selector, focus transfer or second ancestor command is added. A DEBUG-only
observation records responder class, process, focus and public command/target
eligibility when native editing starts. It records no query or document text.
The observed generic AX role is corrected by inserting the public
[`searchField` accessibility trait](https://developer.apple.com/documentation/uikit/uiaccessibilitytraits/searchfield)
while retaining the field's other traits. The original test selector is unchanged.
The preflight requires a newly written observation from its execution window,
the actual installed app process, and exact source/app/test artifact binding.
This source review and preflight are separate from the unchanged Escape test.
The subsequent iPad 05 result failed that test. With its hierarchy frozen,
one DEBUG-only delivery observation examined the owned field's public
`pressesBegan`, `pressesEnded` and `insertText` entry points and its cancellation
selector. Every override preserves the original superclass call. Only Escape
HID codes are retained; other key events record counts/types without their
character codes, and text insertion records only an Escape-match Boolean.
No observation may replace the native result or permit insertion past its gate.

The actual delivery diagnostic recorded only `editingDidBegin`, with no cap
overflow. The original XCTest trace and AX nevertheless showed that `workflow`
was typed and remained focused after Escape. Thus even the known ordinary text
entry was outside these observed method calls in this run. No `insertText`
behavior change or claim of OS consumption is justified by that absence.

The final authorized comparative control added SwiftUI's documented
[`keyboardShortcut(.cancelAction)`](https://developer.apple.com/documentation/swiftui/keyboardshortcut/cancelaction)
to the existing Done toolbar button and disables that button during the existing
provider importer/confirmation. Search, focus, the button action, and the
original Escape assertion remain unchanged. The existing field command is
temporarily retained to isolate this two-modifier change. The original single
Escape case again failed, with zero skipped tests. The exported post-failure
AX still shows the exact query `workflow`, keyboard focus, Done and 417 of 505
results. The bound observation again recorded only editing start, so it cannot
identify the delivery path. This comparison is distinct from a final
implementation with one cancellation route and its required native acceptance.

The diagnostic uses documented UIKit entry points:
[`pressesBegan`](https://developer.apple.com/documentation/uikit/uiresponder/pressesbegan(_:with:)),
[`UIKeyInput.insertText`](https://developer.apple.com/documentation/uikit/uikeyinput/inserttext(_:))
and [`keyboardEscape`](https://developer.apple.com/documentation/uikit/uikeyboardhidusage/keyboardescape).
The event log keeps at most 64 samples per field instance and keeps its sequence
across renewed editing. It does not record other character HID codes or text
lengths. An absent event can establish only that the observed entry point did
not record it within that field's bounded lifetime. It cannot establish that
the OS consumed the key, or that no upstream delivery occurred.

The delivery observer's independent source review compares the exact iPad 05
source with the candidate after removing complete DEBUG blocks. The remaining
4,544 bytes are identical, SHA256
`fb26e05c3af552dca0ecb1fb2ceac942014efef680bd7986144f6dc2676c3ba1`.
This is a source comparison, not a Release binary build. The diagnostic driver
retains the original XCTest result, returns its actual exit code, and requires
fresh cache snapshots, the actual process path, unchanged complete source
membership, and matching installed/build app and test products before drawing
any conclusions from its metadata.

### Resume point and resource handoff

At 10:40:14 UTC, read-only discovery found no running Simulator or Device Hub
window process on Mac 2. The owned iPad UDID remained booted and its recorded
Cherri PID remained present, but `/dev/console` belonged to `root`; the existing
Sentinel Python process reported both AX trust and event-posting permission as
false. Neither connected Desktop Commander account exposed an identified Mac 2
device. These observations are preserved under custody key
`palette-independent-keyboard-path-discovery.original.json`. They establish no
verified existing independent keyboard input path in this session, not a claim
that independent keyboard input is impossible in every environment.

No keyboard event was sent through that discovery, no GUI was opened, and no
TCC, security or global keyboard settings were changed. Further hierarchy
rewrites and repeated versions of the same Escape test stopped. The owned Mac
build/UI window was returned to the coordinating primary; no owned build,
XCTest or LLDB process was left running by this worker.

The next owner can reproduce the exact failure from the original test and
recorded source/product closure. A separately verified physical or host-keyboard
route may help distinguish product behavior from the unresolved XCTest dispatch
boundary, but must not replace the original assertion or grant its acceptance.
After a justified fix, pass the unchanged search/Escape/control lane with the
same accepted product, then the separate new-document insertion/persistence
contract. Run the iPhone lane on its own recorded product. Preserve all failed
attempts and obtain the ordinary full native/release gates before promotion.
