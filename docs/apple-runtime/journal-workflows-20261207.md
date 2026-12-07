# Journal workflows from original Apple metadata

The two public registrations `com.apple.journal.CreateEntryIntent` and
`com.apple.journal.SearchEntriesIntent` are exposed as `createJournalEntry`
and `searchJournalEntries` through the existing Cherri action factory and
serializers. The previous `createJournalAudioEntry` remains unchanged.

## Original sources and limits

The retained installed Journal 3.0 (99.1.2) metadata, independent ToolKit
registrations, and one bounded observation on Mac 2 supply the contract.
The native observation requested two descriptors and eight parameter helpers.
It attempted forty synthetic states: thirty-seven constructed, validated and
serialized exactly; three direct attachment states for `entryDate` were
refused. The original failures remain in the fixture.

No Journal action, content query, entity-options query, shortcut read or
provider action execution occurred. These are metadata and parameter-carrier
observations. They do not establish device or workflow runtime acceptance.

The observed descriptor contains `Name=Journal`,
`BundleIdentifier=com.apple.journal`, the exact intent identifier, and
`TeamIdentifier=0000000000`. No installation flag or account identity is
inferred.

Both action declarations introduce iOS 18.0 and macOS 26.0 and explicitly
exclude tvOS, visionOS and watchOS. The installed app package's macOS 27
minimum is separate from these action API declarations.

## Parameters

| Callable | Wire field | Cherri input | Original contract |
| --- | --- | --- | --- |
| createJournalEntry | message | Text | Required rich text; native text-token carrier |
| createJournalEntry | title | Text | Optional; absence retained |
| createJournalEntry | locationName | Text | Optional; absence retained |
| createJournalEntry | mediaItems | Array or native reference | Original nonoptional file array with empty-array default; omission is permitted without injecting a field |
| createJournalEntry | location | Native reference | Optional GeoToolbox.PlaceDescriptorEntity; no fabricated location dictionaries |
| createJournalEntry | entryBookmark | Boolean | Optional; native Boolean substitute carrier |
| createJournalEntry | entryDate | Text or native reference | Optional; dates use the observed text-token carrier, not a direct attachment |
| createJournalEntry | OpenWhenRun | Boolean, label open | Separate optional ToolKit UI field; not an App Intent field or one of the eight observed helpers |
| searchJournalEntries | criteria | Text | Required string search criteria; empty text is native-valid |

Native file metadata lists `public.image` and `public.movie` as supported
media types. Opaque supplied references remain subject to Apple's runtime
type and availability checks. Cherri does not fabricate file or entity
instances. An explicit empty media array retains its native empty array form.

The create action declares `JournalEntity` output and uses Cherri's existing
opaque variable carrier. The search action has no output. Its native
`openAppWhenRun=true` declaration is app behavior, not a serialized
`OpenWhenRun` parameter. No unregistered search field is added.

## Source and component acceptance

The pinned installed source, registrations and complete native output are
under `testdata/apple-journal-workflows-native/`. Their hashes and original
observation identity are recorded in `qualification.json`.

The isolated candidate has 719 definitions. Original catalog and schema
generators preserved all 717 previous exported action objects exactly and
added only these two definitions. The original canonical action-reference
generator and its freshness check passed. Its schema fingerprint is
`d66674e5fa940b1b49a5a1f4a791c58ea04ff5b712bb219f1c99314ef37f9e79`.

Eight focused component parents passed with 501 distinct named test
successes. They cover source identity, catalog metadata, the original valid
native carriers, defaults and absence, invalid arguments, platform
boundaries, unknown metadata and the original six-dimension catalog
executor for these two entries. The original four failed Legacy text
fixture cases remain retained. Their input adapter used JSON HTML escapes;
the corrected adapter follows the existing Notes `strconv.Quote` route.
Expected native text, assertions, negative controls and production
serialization were unchanged. The continuation rebuilt only the test
binary and ran the failed or previously unexecuted parents.

The actual CLI accepted 34 strict compile/import/recompile commands and
16 complete typed-root comparisons across XML/binary, hybrid/lossless and
Legacy/V2. The two synthetic workflows preserve all workflow headers and
parameter types. Their native input references are `ShortcutInput`; these
particular CLI examples have no action-output edges. The separate native
component cases cover the observed action-output carriers.

## Open semantic header defect

Full semantic acceptance is **blocked**. Legacy-to-Legacy and
Legacy-to-V2 semantic comparisons passed. The original V2-to-Legacy
comparison failed at exactly `WFWorkflowClientVersion`: the input string
`18.0` became the Legacy default string `5037.0.17`. All other compared
workflow and action values matched. The final V2-to-V2 command pair was
not run after this failure.

The valid authored `minVersion: "18.0"`, full-root comparator, expected
header and original failure are unchanged. The shared semantic metadata
renderer omits this header; the original strict native-header transport
already retains it. The compiler lane owns the separate repair under
Asana task `1221253682798753`. This candidate does not contain that repair,
and publication does not establish semantic acceptance.

## Original receipts and remaining gates

The retained evidence root is
`/mnt/development/cherri-continuous-apple-journal-11243ca6/evidence`.

| Original scope | Receipt SHA-256 | Result |
| --- | --- | --- |
| Initial compiler and component run | `4cc2979305c56343bebc563a66a9c26c41676c9d86e4e4ae84abd2ebe0c76117` | Original four Legacy fixture failures retained |
| Reviewed component continuation | `3d961ae85a70652fc1ca7159c2311f195918912d60b4676be3c0d5170a375e99` | Eight parents, 501 distinct named successes across the two original runs |
| Strict CLI and full typed roots | `2394845752cc343dcae09931c3936de07911b78709118ba72d11278cf3c2a104` | 34 commands and 16 complete comparisons passed |
| Semantic CLI | `ad5c1b14880e2e89f2d539e6b9b2cb44ef4e87a690b89b28e9df7fb71636b727` | Six commands; two comparisons passed, one failed, final pair not run |
| Independent CLI source/failure review | `aac215f63af54b89767ad6d83519c9390e8729d80c40e576d7ad8db1febc348f` | Source and failure review only; no producer replay |

The 2,103 compiler qualification source pins remain retained. The
publication adds this factual acceptance note and separate noncircular
provenance; it does not change qualified implementation or fixtures.
The original Linux qualification binary reports its actual dirty
candidate source identity, not a clean integrated release identity.

Journal remains separate from the accepted 717-action Notes/Voice
source and consumer tuple. The shared header repair, affected semantic
comparisons, final integrated consumers, encrypted evidence custody and
root integration remain open. Native action/device/UI execution and
release are separate requirements. No Notes, Voice Memos or global
migration cohort was replayed to publish this source candidate.
