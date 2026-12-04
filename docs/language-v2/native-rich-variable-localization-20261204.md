# Native rich-variable localization

This change translates the native variable popover and its accessibility hints
into Hebrew. It preserves the original English labels, variable names, property
names, reference identifiers, source expressions and compiler data.

## Scope

The only existing production file changed is
`ios/CherriApp/Preview/NativeRichValueView.swift`. The view uses a new
`NativeRichVariableText` helper and the `RichVariable.strings` English and Hebrew
tables. The original SwiftUI buttons, `Form`, `NavigationStack`, popover and
producer/source-edit callbacks remain in use. No WebView or JavaScript is added.

The variable button retains its exact title and existing identifier. Its
accessibility value adds the translated Type label followed by the original
type bytes. Direct string concatenation avoids format interpretation and
additional directional-isolation characters. UUID text is displayed left to
right without changing its value. Done and UUID text have dedicated identifiers;
all original identifiers remain unchanged.

The wire decoder, shared presentation metadata, compiler, source mappings and
source-edit APIs are unchanged. This does not introduce another type catalog or
translate metadata owned by the compiler/shared presentation source.

## Native layout verification

The existing `NativeReferenceFlow` layout algorithm is unchanged. Its visibility
is internal so a test can host that exact production layout with native measuring
views. SwiftUI can mirror child x positions automatically; a manual RTL reversal
must not be added without a demonstrated failure.

Two focused layout tests are prepared:

- `testProductionFlowMirrorsAndWrapsUsingNativeLayoutDirection` compares real
  UIKit frames in LTR and RTL, including a wrapped row and container bounds. It
  detects missing or double mirroring.
- `testActualLongRichReferenceExpandsForAccessibilityDynamicType` measures the
  real rich-value view with Hebrew, emoji, decomposed accents and an unbroken
  property name at standard and accessibility text sizes. It checks finite width
  and growth in height in both directions.

Two resource tests verify the actual English/Hebrew bundle tables and exact UTF-8
type values, including values that happen to match translation keys.

## Product acceptance

`ios/project-rich-variable-acceptance.yml` extends the original project with one
opt-in UI target; the original Cherri scheme and formal UI inventory are unchanged.
The UI case uses the original `prepare_native_source_ui_fixture.py` OS handoff and
the existing 80-byte `NativeComplexFixture.cherri`. It checks the actual variable
button, Hebrew popover controls, reference UUID, dismissal, native producer jump,
unchanged source and unchanged compiled status. It does not edit the fixture.
The existing source-range guard does not offer an edit closure for this fixture's
reference; the test requires that edit control to remain absent. Translation of
the edit title is covered by the bundle unit test. This UI case does not claim
acceptance of the optional source-edit path.

The baseline parameter row can propagate its accessibility identifier onto the
rich button. The UI case therefore locates the unique native button by its exact
synthetic-fixture label, `settings (age)`, as observed in the original AX capture;
it does not change product accessibility boundaries to satisfy a selector.

## Current evidence boundary

Two independent source reviews found no blocking production issue. The original
pinned presentation/docs generators, framework hash checks, Xcode project
generation and both strings-file lint checks completed in the isolated Mac
workspace. All four exact native unit methods passed with zero failures and zero
skips, including the actual production RTL geometry and Dynamic Type checks.

Product UI attempt 01 opened the real Hebrew popover and verified its title,
accessible type value and producer-action label. It then failed because the new
test incorrectly required the optional source-edit control for this fixture.
The actual AX capture and unchanged source-range guard established that the
control is correctly absent. That original failed result remains preserved;
only the test's unsupported expectation was corrected. The repeat UI result is
recorded separately: attempt 02 passed its one exact method, with zero failures
and zero skips. It verified stable UUID text across two popover presentations,
Hebrew controls, dismissal, native producer navigation, the absent unsupported
edit control, and unchanged source/compiled status. The installed executable and
debug implementation matched the candidate's exact hashes.

The measured long rich reference grew from 289 to 1589.5 points high at width
240, identically in LTR and RTL, when moving from `.large` to `.accessibility5`.
The real layout's measured 150-by-53-point container held both first-row chips
and the wrapped third chip, with mirrored horizontal positions. These checks
justify preserving the existing layout algorithm; they do not claim a visual
audit of every possible input or every text size.

Original JSON receipts, exact test IDs, source bindings and the retained-log
inventory are in
`docs/language-v2/evidence/native-rich-variable-localization-20261204/`.
Historical `sourceCommit` and dirty-overlay fields are unchanged. A separate
source binding connects the measured bytes to the published implementation.
The full logs, screenshots, AX capture, video and xcresult remain on the owned
Mac at the exact paths and hashes in that inventory.

The opt-in product run reused the exact runner from
`f784438e34cf356b3d4167d74217eba6c472d8fa`,
`ios/scripts/run_native_workspace_acceptance.py`, SHA-256
`20fd9d01ac7bdee1fb3b4a7c468caefc3a1b16cc11d25d3dc3ffa747e16dd252`.
Use that existing runner with this branch's
`NativeRichVariableAcceptance/manifest.json`; it is not reimplemented here.
The original fixture helper and original ordinary test scheme remain unchanged.
No physical-device, integrated-source, TestFlight or original formal acceptance
result is implied by these focused checks.
