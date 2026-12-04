# Source parameter interface localization — 2026-12-04

## Product scope

The existing native parameter browser now localizes its interface in English
and Hebrew: collection sections, keys and values, add/remove controls, variable
and type menus, source-expression controls, validation status, and the six known
editor-interface failures. Authored names and values, source bytes, compiler
diagnostics, action metadata, source ranges, draft operations and the complete
source-validation transaction remain unchanged.

Raw Cherri expressions use left-to-right layout inside the surrounding native
right-to-left interface. Plain human text retains its natural text direction.
Remove buttons expose the actual entry value to accessibility. The source editor
has a localized label and hint. Existing accessibility identifiers and English
`Value: ...` labels are preserved; those labels are used by the original nested
parameter UI test. No existing test or original scheme was modified.

The canonical parameter implementation is
`34b1f289107d8e3df50e5989188ea25c019654d4`, tree
`49b35b38b68dab49086baa04f6fe6fc99cc47930`. Its parent includes the accepted
workspace layout `36f129221423e4c16b9f92692b16f35d52022a61`, the layout's separate
evidence child, the collection hit-area fix `c62c1efab3b6607ae4c3360ee796a2f0a0ac9af9`,
and the acceptance-adapter extension `f784438e34cf356b3d4167d74217eba6c472d8fa`.
The native dependency and compiler framework remain the original versions used
by the layout qualification. `publication.json` binds every published product
file to its actual accepted source hash.

## Native Foundation verification

`format-check-02` records eight actual passing checks using Apple's Foundation
on Mac 2, completed at 2026-12-04 07:18:31 UTC. The helper is byte-identical to
the product source. Explicit English and Hebrew resource bundles were loaded;
the checks cover localized interface text, literal percent-format characters
inside authored arguments, readable fallback, preservation of the existing
English accessibility label, and exact decomposed Unicode source bytes.
Both `.strings` files passed `plutil`, and both Swift production files passed a
syntax parse. These checks do not replace the full SwiftUI build or UI acceptance.

The original first attempt is retained under `format-check-01`. Its location-label
assertion failed because Foundation inserts U+2068/U+2069 directional isolation
around a formatted string argument. `inspect-format.stdout` records the actual
Unicode scalars. The location control now allows only that enclosing system pair;
it still requires the complete literal argument and suffix. Accessibility field
labels use the original concatenation instead of `%@` formatting, preserving
their exact existing selector and authored bytes. No arbitrary Unicode stripping,
source normalization or weakened source comparison was introduced.

## Product acceptance route

The dedicated `CherriSourceParameterLocalizationAcceptance` scheme reuses the
original project and the workspace acceptance adapter. The adapter accepts an
optional manifest; its original default and selected workspace tests remain
unchanged. Each manifest must name explicit distinct test methods, and its test
directory must be inside `ios`. Evidence binds the manifest, source directory,
all project specification files, actual built and installed implementation
binaries, exact XCResult test identities, pass/skip counts and original source
bytes. No compiler, dependency, fixture, binary or result gate was removed.

The new case opens the existing exact synthetic document through the original
OS handoff, builds it, enters Dictionary → List → scalar through the production
controls, inspects Hebrew labels and type choices, and reveals the source
expression. It never selects a different type or writes a value. It cancels all
three levels and checks that the complete document bytes and compiled status
remain unchanged. It also checks that no WebView exists.

```sh
python3.12 ios/scripts/run_native_workspace_acceptance.py \
  --manifest NativeSourceParameterLocalizationAcceptance/manifest.json \
  --device OWNED_BOOTED_IPAD_UDID --lane ipad-he-light \
  --profile PREPARED_PROFILE --output /absolute/new/evidence-directory
```

Independent source review of the presentation changes, new test, manifest and
adapter extension completed before the product run. The final native-menu hit
change also received independent source review before execution.

## Actual product result and causal failures

Attempt 04 passed **one explicitly selected product test, zero failures, zero
skips, zero expected failures**, on the owned iPad Air 13-inch (M4) simulator,
iOS 27, in Hebrew/light. It finished at 2026-12-04 08:05:50 UTC. The original
receipt, summary, test tree, full test log, menu AX and source-expression AX are
under `product/parameters-hebrew-acceptance-04/`. The receipt SHA256 is
`b2eb3fc98dd2cf4412e3fd0d1af7a2249bd5f6860dba20871bd24dc044ebc437`.

The installed executable and debug implementation exactly match the built
product, respectively `702d2971c814c62e813d3c45cafcf6039f0f855f46c0fb8ce03bc74bdaee29a3`
and `f55812239235b992f605c3e415c9190bb34858b7b6a0ce559e8d3b772d585de7`.
The original 80-byte source still has SHA256
`48047a3aa9b1b2b871127890c6f76db6845eb77f281a0dc7dc1a3a1bc9a5b95d`.
The test independently checked the complete editor value, unchanged compiled
status, six Hebrew type-menu items, exact authored scalar/source-expression
values, disabled Save for unchanged drafts and zero WebViews. The accepted
source-expression screenshot was also inspected visually; its original path
and hash are recorded in `publication.json` and the attachment manifest.

The preceding failures are preserved as intentionally versioned public
synthetic evidence:

* Attempt 01: a center tap on the source collection's full-width plain button
  did not open the dictionary. Its original AX shows text at opposite ends of
  the button and empty space at the center. Adding `contentShape(Rectangle())`
  inside the original label made the unchanged tap open Dictionary → List →
  scalar in attempts 02, 03 and 04. The fix changes no source callback.
* Attempt 02: the type menu then failed to open. Attempt 03 made name matching
  explicitly check identifier or label and attached the actual UI immediately
  after the tap; this diagnostic change did not repair the failure. The actual
  AX shows a 548-point outer row but a 97-point inner menu button, with no type
  menu after the center tap. Both failures remain failures.
* Attempt 04: the original native menu labels now fill their row and declare
  that full rectangle as their hit shape. The choices, assignments, icons and
  callbacks are unchanged. The exact same test source as attempt 03 now passes
  through all six choices and the remaining source-preservation assertions.
  The identical variable-menu construction receives the same hit-area repair;
  its variable insertion behavior is not separately claimed by this case.

`OriginalUITests-attempts01-02.swift` and
`ParameterBrowser-before-menu-hit-fix.swift` preserve the previous input bytes.
No failed summary was rewritten or promoted. The current product test and
all seven implementation files match the final receipt byte for byte.

This is a focused native UI qualification. Physical VoiceOver, physical
devices, the primary full native suite, original edit/persistence cases,
current compiler qualification, signing and TestFlight remain separate.

An independent final read-only review recorded 23 passing source/evidence
checks in `independent-source-review.original.json` (SHA256
`446a2af7b61f60b2db548a3cb3cb8407d644fa2463784e83293798f55859c38d`).
It verified the canonical GitHub source, all seven accepted input bindings,
the prerequisite preview/runner hashes, exact test identities, binary and
fixture equality, retained failures and preservation of all 77 action and
202 prior infrastructure records. This review ran no tests or builds.
