# Apple built-in authoring coverage — 4 December 2026

This component adds named `followPodcast` and `importAudioFiles`
actions to the original standard-library definitions and repairs the existing
`openRemindersList` identifier to `is.workflow.actions.reminders.showlist`.

The native source is the installed Apple provider on macOS 27.0 (26A428),
captured on 4 December 2026 with the existing ShortcutKit extractor pinned to
`ee52c32937053268e4a035eba4b372fe77ec6411`. The complete native JSON has
SHA-256 `26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3`.
The bounded public projection in
[the metadata fixture](../../tests/apple-builtin-metadata-20261204.json)
contains only the three relevant system definitions. No user Shortcut or
account, library, list, or device content is included.

## Changed behavior

- `followPodcast` uses Apple's `podcasts.subscribe` identifier and its
  `WFInput` text field. Literal feed URLs and dynamic input use the existing
  Text codec. Its output is the native input passthrough.
- `importAudioFiles` is macOS-only, matching Apple's disabled Phone, Pad and
  Watch platforms. It accepts a file input, optional re-encoding, and exactly
  the native Default, AAC, AIFF, Lossless, MP3 and WAV encoder choices.
  Native defaults remain false and Default.
- `openRemindersList` retains its public name and `WFList` input. Its former
  `is.workflow.actions.showlist` wire identifier was absent from the current
  native registry; it now emits the verified Reminders identifier.

Definitions in `actions/*.cherri` remain authoritative. The test metadata is
an independent evidence fixture and is never used to build a product catalog.

## Refreshed inventory boundary

The clean baseline
`0ad88122d5ad35cd939f5e1a47fcedaae460a819` exposes 505 catalog entries:
497 named callables and eight compiler constructs. Their identifier fields have
390 distinct values, 382 among named callables. Those catalog field values are
not independently verified native identities merely because they are present.
The installed provider contains 432 definitions: 392 bundled-provider and 40
legacy intent-provider definitions. Of those, 316 native identifiers are
represented in the baseline: 308 by named callables and eight by compiler
constructs. The remaining 116 are unrepresented; 78 belong to the bundled
provider and 38 to the legacy intent provider.

The historical 118 gap is therefore not the current raw comparison. The
116 comparison also includes third-party integrations, discontinued actions,
non-discoverable system actions, and legacy intents. It is not a count of
eligible first-party additions. This snapshot describes the installed macOS
registry; it does not prove a complete iOS 27 census or device compatibility.

## Verification

The isolated component was verified on the baseline above before committing.
The recorded source hashes pin the three changed definition files, the test
file and the metadata fixture. All four steps passed:

1. Build the original compiler and export its live catalog (507 entries:
   499 named callables and eight compiler constructs).
2. Run the original `tools/language-schema` generator against that live
   catalog, writing its derived output to an evidence directory.
3. Supply that generated registry through Go's file overlay mechanism, without
   modifying a tracked generated file.
4. Run `go test -count=1 -json -overlay=<overlay.json> -run '^TestAppleBuiltin' .`.

The suite produced 108 named pass events: three parent tests and 105 subcases.
The subcases comprise three metadata contracts, ten authored compilation
scenarios, eighty strict import/round-trip cells, and twelve invalid-argument
checks. The strict cells cover XML and binary plists, Legacy and V2 import,
and hybrid and lossless fidelity. They preserve the complete original tree,
UUIDs and field presence, and verify recovery of the named callable in hybrid
imports. V2's existing terminal Nothing is checked without changing its
semantics. Missing inputs, unsupported encoder values, wrong switch types and
extra arguments are rejected.

The pre-generation catalog binary SHA-256 is
`512c49ee9c119e25546615a7673c576aa365f6f77eb492e684f159d63914dd85`;
it is evidence for catalog extraction, not a release binary. The test receipt
is retained in the coordinated GCP workspace under
`evidence/builtins/component01/receipt.json`, alongside the exact logs,
source hashes, generated test registry and overlay. The run finished at
2026-12-04 14:14:24 UTC.

These are compiler, metadata and structural import tests. Apple signed
execution, runtime permissions, actual Music/Podcasts/Reminders behavior,
combined consumer regeneration and release acceptance remain separate gates.
The coordinator regenerates shared committed outputs once after integrating
the independent component branches. The broad coverage task remains open.
