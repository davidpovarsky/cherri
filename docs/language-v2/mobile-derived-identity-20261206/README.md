# Opt in to original derived UUIDs through the mobile JSON bridge

The original compiler already supports deterministic generated identities
through `CompileOptions.DeriveUUIDs`. The mobile JSON document route did not
forward that option, so native rebuilds used random UUIDs even when a strict
source-parameter transaction required the complete graph to retain identity.

`CherriCompileDocument` now accepts the optional boolean `deriveUUIDs` and
forwards it to that existing option. Omitted and explicit false requests retain
the previous random-identity behavior. No UUID generator, parser, C symbol,
Pure engine, or Swift-side Plist rewrite is added or changed.

For explicit V2 mapped previews, consumers must send true consistently on
both the initial compile and the edited-source rebuild. A previous random
artifact is not retroactively rebound by this option. The original source-edit
APIs validate and splice source without compiling, so their JSON contracts do
not need another identity-policy field.

## Actual qualification

Three focused new methods passed all 12 named identities with no failures or
skips. They exercise the actual JSON bridge and original compiler:

- Map versions 1, 2 and 3 produce byte-identical repeated Plists and equal
  complete typed roots when opted in. Original source-map identity also matches.
- An exact parameter edit through the original source-edit route changes only
  its one native scalar; every UUID, reference, group and other root field is
  compared without normalization. The V3 case edits a function body and
  separately advances the document revision.
- Omitted and explicit false requests still produce random v4 producer IDs,
  even immediately after a deterministic compilation.
- String, numeric, array and object values are rejected during JSON decoding.

All 1,419 selected source inputs remained unchanged. The original harness
retained 44 request, response and edit artifacts. Exact source hashes, test
identities and original-output hashes are in
[qualification.json](qualification.json). Existing PR50, References, catalog
and Pure cohorts were not replayed. Native core/Swift acceptance remains a
separate phase on the combined source.
