# Native editor chrome localization — source only

Two default localization entries now cover the existing action launcher and the dismissal buttons for hover and signature information. This isolated component is **SOURCE_ONLY**: no Swift compilation, SDK typecheck, bundle lookup or native UI test was performed.

## Change

| Existing key / unchanged English value | Hebrew value | Existing consumers |
| --- | --- | --- |
| Dismiss | סגירה | Hover and signature information buttons |
| Actions | פעולות | Action palette launcher |

Only these files change:

- `ios/CherriApp/Resources/en.lproj/Localizable.strings`
- `ios/CherriApp/Resources/he.lproj/Localizable.strings`

Each table retains the complete byte prefix and all 26 entries from the previous Rename component. Exactly two entries are appended, giving 28 unique keys in matching order per language. Every English value remains equal to its original key.

The three existing consumers in `CherriEditorView.swift` use literal SwiftUI `Button` or `Label` titles. The existing identifiers `dismissHoverButton`, `dismissSignatureButton` and `actionsButton`, button actions, layout, source text and compiler responses remain unchanged. Definition navigation and palette chrome continue to use their dedicated tables.

Build, Options and the Clear Document dialog remain outside this change because the previously recorded UI selector dependencies still need owner coordination. Protected structural error messages and dynamic source/action-name strings are also unchanged.

## Source and ownership

Implementation: `167e97b704d8b1758f2282149157c63f96971f44`

Tree: `88090abbe200dfdf2bfb7c170a67f98505c66c82`

Parent: `2abb2749a4d7fa8aea502abfdceb2b77cf2489a9`

Branch: `supplementary/native-editor-chrome-localization-67096aab`

The current public native source `1d64b2f7e6a53ae2509eaaa606392a745176509e` was inspected for the actual consumers and test selectors. Its 9,356 leaf identities were reconstructed to the exact published tree. A bounded read of 47 app Swift files, 16 UI Swift files and the project declaration matched the corresponding 64 bodies in the active 9,412-file owner source map; none of that proposal's 59 changed paths was under `ios/`.

The isolated component inherits the older Session body from its exact parent. The primary owner's later Session API correction is separate. This handoff supplies the two resource changes for coordinated adoption and does not claim to be the current integrated app.

Seven references in the current UI tests select these controls by identifier. The two observed test cohorts also explicitly launch English. No UI helper, test body, Swift file or project configuration was edited.

## Validation and limits

Owner static inspection completed 214 source/resource checks across 67 file reads. It verified exact append inverses, key uniqueness and language order, unchanged English values, the three consumers, identifiers, existing body hashes and the two-path Git delta. These are static checks, not executed XCTest methods.

Independent source/Hebrew review `451472c94679f21df823599c123a6ed4355ffd3660f163816ef2c3752bc24152` completed 125 checks and 71 reads with no findings. The reviewer accepted both Hebrew terms, old-entry preservation and the selector boundaries. Its exploratory sparse-search limitations remain recorded; bounded actual consumer, test and helper bodies were then read directly.

Owner GitHub readback `176bca25de6970dafe5bb1d141ee434b082b53ce0642e85842322444e5c503ec` independently verified all 9,326 component path/mode/object identities, both changed resource bodies, the parent and branch ref. Identity comparison does not mean every unchanged repository blob body was fetched. The exact canonical commit was imported locally only after reproducing its Git hash.

The unchanged project declaration includes the resource directory, and Apple's documented localized-title/default-table APIs support the source-level approach. This lane did not generate an Xcode project, inspect a built app bundle or resolve Swift overloads with an SDK.

| Validation category | Result |
| --- | --- |
| Resource syntax, preservation and source mapping | Static checks passed |
| Independent source and Hebrew review | Passed, no findings |
| New or executed test methods | 0 |
| Swift / SDK / Foundation bundle lookup | Not run |
| Native UI / VoiceOver / RTL / visual acceptance | Not run |
| Main merge, release or primary integration | Not performed |

Original read-helper and sparse-materialization failures remain preserved. Preparation first stopped before resource edits because the parent checkout patterns omitted its two already-published Rename summaries. A continuation materialized exactly those Git-bound parent files and then applied the resource append; no product execution was involved.

## Evidence custody and adoption

The owner verified and saved one private original archive: SHA-256 `80a1646f8fac438314a65741dd1e2d0707843dd2142c590f9ac51154ad8d3efb`, 4,282,917 bytes, 53 original records plus one inventory member. It contains the exact source peer/helper, original intake and preparation records, static maps and publication readbacks. The pre-save record remains unchanged; the later provider result separately confirms successful saving.

Archive and canonical-publication verification are owner actions, distinct from the independent source review. Public Git contains the two resource files and bounded authored summaries. Raw provider responses, ownership records and review artifacts remain outside the public change.

Native qualification and integration remain with the existing primary owner. This component adds no release or S-delivery gate.
