# Native documentation interface: Hebrew chrome

Implementation: `f9cf64ae6d679f26ceeb7546a86495e879e53879`, based on
`06bc39dd245e7fafb4f641d6eb8035bec01b23cb`.

The native documentation screen previously used English-only interface strings.
It now includes English and Hebrew resources for its title, search prompt,
migration switch, offline/version footer, loading and unavailable states,
Done button, migration badges, and the two known documentation error messages.
The migration switch, result links and Done button also have localized
accessibility hints. The fourteen keys in each language table are interface
text; documentation titles, prose, code examples and search queries remain
original content.

The change preserves `DocumentationIndex`, query/ranking/filter behavior,
query-driven list identity, native `NavigationStack`, `Toggle`, `NavigationLink`,
search field, `ToolbarItem`, dismissal and accessibility identifiers. It uses
the same application-bundle localization pattern as the existing native preview
components. Layout direction continues to follow the original SwiftUI
environment. No documentation export, generated resource, editor dependency,
compiler or catalog changed.

## Focused verification

One actual bounded qualification finished on 2026-12-04 at 11:02:14 UTC.
Xcode 27.0 / Swift 6.4 typechecked the complete original documentation view and
index together with the new helper using iPhoneSimulator27.0 SDK and the
`arm64-apple-ios17.0-simulator` deployment target. Both strings tables passed
`plutil` validation.

Four real Foundation XCTest methods passed, with zero failures or skips:

| Method | Verified behavior |
| --- | --- |
| `testActualResourcesPreserveEnglishAndTranslateHebrewChrome` | Exact original English labels and the Hebrew text read from the production strings files. |
| `testOfflineVersionRemainsExactInBothLanguages` | Version bytes survive Hebrew, percent signs, composed/decomposed Unicode, emoji and a literal placeholder. |
| `testOnlyKnownDocumentationErrorsAreLocalized` | Only the original known documentation errors are translated; other error descriptions retain exact UTF-8 bytes. |
| `testMissingTableFallsBackToReadableEnglish` | Missing localized resources retain readable English interface text. |

The test harness compiled the original `DocumentationIndex` and error type.
It removed exactly one `@testable import Cherri` line so the unchanged four
methods could compile in the same standalone module. The exact production
strings files were placed in a minimal test bundle. All nine recorded input
files matched before and after the run. The original receipt is identified by
SHA256 `1032b9ea318d40c669a283a9be56be845db783019722310ada1e88ad3554a5f4`.

This verifies the component's source, translations and formatting. It does not
claim rendered RTL/VoiceOver acceptance, iPhone/iPad interaction, a full Cherri
app build, or the ordinary native/release suites. Those remain within the
primary native owner's integration work. This isolated successor adds no
waiting condition to that owner's current publication sequence.

## Provenance and custody

`summary.json` is a bounded public summary and hash index, not a replacement for
the original execution receipt. Its implementation identity was established
before this separate metadata commit. The implementation's complete tree and
all five source/test blobs were read back from GitHub and matched the tested
source. A second agent independently read all 22 original command streams,
all nine inputs before/after/live, the exact transformed test and both bundle
resources. The execution review found no mismatch and confirms the four
unique passing methods, with no skip. It did not run the tests again or read
the original executable bytes.

Original command streams, the result, all five outer admission/execution
records, qualification scripts and independent reviews are privately archived.
Repository input copies remain in Git and on the authorized build host; their
exact hashes are retained in the original records. The original executable
remains on that host and is referenced by its producer hash. Transport errors
encountered while collecting records are preserved; they caused no test rerun.
The private text-evidence archive has 43 members and SHA256
`9b1de6af27fe570e6cfd5e5a359f442fce643c36fbfb4295eb76a4f86911890a`.
No raw archive, raster, AX dump, command log, private path or private review is
added by this public metadata delivery.
