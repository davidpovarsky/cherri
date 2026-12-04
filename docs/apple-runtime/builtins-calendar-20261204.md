# Add Event compose-sheet parameter

The existing `addEvent` callable now accepts an optional tenth argument,
`showWhenRun`, mapped to Apple's `ShowWhenRun` Boolean.

## Compatibility and native default

All nine existing parameter positions, types and defaults remain unchanged.
Omitting `showWhenRun`, or supplying `nil`, keeps the native field absent.
The declaration intentionally has no Cherri default value. The observed Apple
provider definition declares a native default of `true`; Apple applies that
default when the field is absent. Explicit `false` and `true` are encoded by
the original Boolean serializer.

V2:

```cherri
addEvent("Review", showWhenRun: false)
```

Legacy:

```cherri
#include 'actions/calendar'
addEvent("Review", nil, nil, nil, nil, nil, nil, nil, nil, false)
```

These examples create unsigned workflow definitions during compiler tests.
No Calendar event is created by the tests.

## Evidence and scope

The native action identifier is `is.workflow.actions.addnewevent`, class
`WFAddNewEventAction`. Its `ShowWhenRun` parameter is a
`WFSwitchParameter`, labeled “Show Compose Sheet”, with native default `true`.

The bounded fixture in
`tests/apple-builtin-calendar-metadata-20261204.json` is projected from the
original macOS 27.0 (26A428) provider inventory, SHA-256
`26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3`.
The same fixture retains the previous nine-parameter canonical record from
source `ffa37ee1a03047ed5a904e563d04485cecc147f4`, catalog SHA-256
`ae688ec325c5e61d24f6917d59d3cc6dd3c1d5d43c781ca1894084d77f2ce7f3`.

This is provider-metadata evidence. This action was not constructed through
Apple's serializer for this change, and no Calendar access, signing, native
import, action execution or device acceptance was performed.

The focused tests check the previous nine parameter contracts, exact omission,
explicit Boolean values, invalid arguments, and complete XML/binary Plist
import/recompile in Legacy and V2 using the existing compiler and importer.
The generated registry and downstream consumer artifacts are produced once by
the integration owner from the shared action definitions.

## Qualification

On 2026-12-04 the original compiler build, catalog extraction, schema generator
and focused Go gate all exited 0. The gate passed 101 distinct named cases
(3 parent tests and 98 subcases), with zero failures, skips or unterminated
tests. It covered 10 authored Legacy/V2 variants, 80 strict XML/binary
round-trip cells, and 8 invalid-argument cases. All supported variants retained
named addEvent imports; every omitted or explicit-nil ShowWhenRun field stayed
absent through the complete tree comparison.

The test used a derived registry overlay in an external evidence directory; no
tracked generated registry was edited. The candidate contained 537 total
catalog entries (529 named callables and 8 compiler constructs); this parameter
extension adds no action name. An independent source peer verified the native
fixture and previous canonical record. Source files stayed unchanged during
the gate. Native Calendar runtime acceptance remains unperformed.

Original gate receipt SHA-256:
`a13f4c85b3e8a63cfac7281c2084bb681a8de64b66483a21813a460998f1e2b2`.
Original test-log SHA-256:
`842f0f9146c2066e1c3b32c3d0948819d84b0189af95203d4fefc11ed3bf8e29`.
