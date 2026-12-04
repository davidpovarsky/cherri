# Pure textual Calendar Location extension

`location_setter.cherri` adds one opt-in alias, `pureSetEventLocation`, through
Original Cherri's existing action-definition DSL. It writes the actual Calendar
Location parameter while retaining the original compiler and its encoder.

This bounded component passed one original-Pure qualification on 2026-12-04:
five compiler invocations and eleven distinct methods on the actual artifacts.
The complete nine-action graph, all parameters and scalar types, the workflow
header and reference links matched the independent oracle. Native Calendar
execution and physical iPadOS acceptance remain open. Exact results and source
bindings are recorded in `qualification.json`.

## Problem and scope

At upstream commit `bcc0095754e2cc0baaeb4d93dae172b8153b4716`,
`actions/calendar.cherri` includes `Location` in `editEventDetail`, but its
generic `editEvent` declaration maps every `newValue` to
`WFCalendarEventContentItemStartDate`. Selecting `Location` therefore does not
select its actual native value key. The retained original-declaration fixture
tests that behavior without changing it.

The new alias has a fixed property and operation:

| Field | Exact value or input |
| --- | --- |
| Identifier | `is.workflow.actions.setters.calendarevents` |
| `WFInput` | Earlier named action output supplied as `event` |
| `WFContentItemPropertyName` | `Location` |
| `Mode` | `Set` |
| `ValueLabel` | Boolean `true` |
| `WFCalendarEventContentItemLocation` | Text or a supported text-token string supplied as `location` |

The retained native Calendar parameter probe identifies the location field as
`WFTextInputParameter` with `WFVariableStringParameterState`. The matching
native state probes round-trip strings and token strings. It is a textual
Calendar field: this extension does not encode coordinates, structured location
objects, geocoding requests or a `WFLocationParameterState` value.

Empty text and the text `Remove` are ordinary location values. Neither changes
the fixed `Set` operation. The extension supplies no location default, parses no
address, and performs no Unicode, whitespace or URL normalization. It makes no
minimum-OS or native execution claim from the macOS 27 metadata observation.

## Using the module

Include the module with a raw single-quoted path, then pass an existing Calendar
event output from your workflow:

```cherri
#include 'tools/pure-pack-location/location_setter.cherri'

const updatedEvent = pureSetEventLocation(selectedEvent, "Room C / north entrance")
```

`selectedEvent` must be supplied by the surrounding workflow. The module does
not fabricate a Calendar object. It defines a separate alias and leaves the
upstream `editEvent`, original `run`, frozen Apple Actions Pack, other property
extensions and all compiler files unchanged.

The compiler's original encoder creates action UUIDs and references for each
call. The module contains no fixed UUID, serialized workflow, rawAction template
or secondary compiler. Include it once; repeated calls retain distinct action
identities, including otherwise identical calls and references to earlier
setter outputs.

## Bounded wire verification

After compiling with the original compiler, the read-only gate accepts an
unsigned artifact:

```sh
python3 -I -B tools/pure-pack-location/verify_location_setter.py my-script_unsigned.shortcut
```

The gate reuses the unchanged `pure-pack-setters/verify_title_setters.py`
primitives at SHA-256
`a3a4625cabd9411dbbd30b553ac3ff5a843ffcce2c5aaefeac618e3f07c65c2e`.
It checks exact field sets, fixed property and operation, a real Boolean
`ValueLabel`, unique UUIDs, backward references, matching producer names, and
text-token attachment positions measured in UTF-16 code units. It reads the
artifact without rewriting or signing it.

Supported references are deliberately limited to compiler-created named
`ActionOutput` producers with matching `CustomOutputName`. That is this
component's authoring restriction; native Shortcuts can use output labels
without that field. Shortcut Input, mutable named variables, aggrandizements,
unproven global references, structured values and extra operation arguments are
outside this bounded profile. The unchanged compiler may emit some such forms;
the component gate rejects them instead of inventing their semantics.

Every Calendar setter action encountered by this gate must satisfy this one
Location profile. A workflow mixing other Calendar setter properties requires
their own qualification and is not accepted by this gate. Other action
parameters and workflow behavior are not generally certified by its PASS
result. The focused acceptance oracle separately compares all nine actions and
the entire workflow header, including unrelated Text producer fields.

## Original qualification

One bounded original-compiler batch executed these five fixtures once. Each
actual exit matched the expected exit shown below:

| Fixture | Expected compiler exit | Purpose |
| --- | ---: | --- |
| `acceptance` | 0 | Two Text producers and seven Location setters: Unicode literal, duplicate, empty, `Remove`, dynamic output, repeated interpolation and chained output |
| `original-event-location` | 0 | Retain the upstream generic setter's wrong StartDate mapping as an original output |
| `reject-extra-mode` | 1 | Reject a third operation argument |
| `reject-structured-location` | 1 | Reject a dictionary passed to the text parameter |
| `shortcut-input` | 0 | Retain an emitted unsupported global reference, then require the wire gate to reject it |

The independent graph oracle uses the retained native parameter and
serialization probes plus explicitly authored fixture literals. It compares
every field and scalar type of all nine actions, all nine action identities,
all reference links and the whole header from the original-declaration
baseline. Repeated text tokens follow a non-BMP emoji and Hebrew text at UTF-16
offsets 9 and 18. Eleven named methods then passed on these same original artifacts and causal
malformed-value controls, with zero failures, errors or skips. No separate
synthetic test run was performed. The count is eleven distinct methods.

The selected producer is a distinct Linux amd64 build of the exact original
upstream source. Its prior build receipt is pinned to
`98573d54cc3d17739062d77e24c8cebf4400fc2c0dc00d2815971644c50460c3`
and its executable to
`a3a3a3a3e814f0e1b24761bf5e95e597b477bbeb274b1c29c415ad6e55be8f09`.
It is not the historical ARM64 producer. This qualifier performs no build,
Oracle access, signing or native execution.

Run the qualification with explicit, already-verified producer paths and a new
output directory:

```sh
python3 -I -B tools/pure-pack-location/run_original_pure.py \
  --checkout /path/to/exact-original-checkout \
  --binary /path/to/proven-original-amd64-binary \
  --build-receipt /path/to/original-build-receipt.json \
  --process-helper /path/to/verified-process-helper.py \
  --output /path/to/new-private-output
```

The process helper must be the existing pinned implementation recorded in the
manifest, not an arbitrary replacement. The qualifier checks the ordinary Git
checkout and all 112 original source files, executable hash and inode, all 17
component inputs, exclusive output creation and competing uses of that binary.
Its existing process helper owns each child process group and retains original
stdout/stderr with bounded timeouts. A failed compiler invocation, test or
postflight remains a failed receipt. Output snapshots and input membership are
checked after the component tests as well.

The text placeholders in fixtures are for compilation only. They are never run
as Calendar objects. Original-Pure compilation and native metadata roundtrip
observations do not establish Apple Shortcuts execution, physical iPadOS
acceptance, full fifteen-action coverage, or completion of the parent task.

## Source and evidence boundaries

`manifest.json` records native source hashes, the original declaration and
encoder boundaries, the frozen shared verifier, producer identity, exact test
identities and the narrow supported profile. Raw unsigned workflows, compiler
streams and execution receipts belong in the existing private evidence
custody. Only reviewed source and authored sanitized summaries are public.

## Published source and independent review

The exact tested implementation is canonical commit
`013197e67df4a6e109fc402e283f9d0cf293438b` (tree
`5d7e26c693f183a43b4e875168f69908bd2a34f0`). The owner read back all
8,870 tree leaves and the twelve new file bodies. Subsequent delivery changes
update authored summaries and non-circular provenance; the three Python files,
module and five fixtures remain byte-identical to that commit. The original
metadata preimages remain available at the implementation commit.

Independent source/driver review: `f9b15668b5eb9b1877ade463b372d40cf04360b56551859440e977d963776ac0`.
Independent original-output review: `3078119be9d89ff6e220462653d2f7b4957f4600c5a1c45001233d824d7c170d`.
The second review read the retained artifacts without importing or replaying
the compiler or tests. It reconstructed all nine actions and ten backward
named-reference links. Canonical publication and archival custody are separate
owner verification.

The original compile-only receipt is
`482c5c749b5691e867389832b7f61ba02642d4f43b9630515d073e8d00b4a77d`;
its `wireComparisonPassed=false` correctly records the compiler-only phase.
The final receipt
`42d0b900b1a19eb0f33e07c9e9f50b952e25de07e6e5ca6351a9caed3dfcfb5d`
adds the separate whole-graph and eleven-method PASS. An owner-only readback
initially omitted the observed `VariableName` field when inspecting the
unsupported Shortcut Input artifact; that readback assumption was corrected.
The original component had already rejected the complete form with
`E_REFERENCE`; no source, fixture, assertion or execution was changed.

The private evidence archive has 50 original files plus its inventory,
1,192,601 bytes, SHA-256
`a860fd11940184e04576a04772dd5bc174417c8d9d532089b2ae2a9c0d2872f7`.
The owner checked every member, byte count, hash and CRC and received successful
durable-save confirmation. Raw artifacts are excluded from public Git. Later
publication and delivery records are retained in a separate closing addendum.
