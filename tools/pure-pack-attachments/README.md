# Pure Calendar Attachments extension

This opt-in external module adds a bounded Calendar Attachments setter to the
unchanged original Pure compiler. It uses the original action-definition DSL
and variable encoder. It does not replace `editEvent`, the frozen Apple Actions
Pack, or any existing extension.

Include `attachment_setter.cherri` from your source, then pass an earlier named
event output and an earlier named attachment output to `pureSetEventAttachments`.
The fixed operation is `Set`; this module does not expose Remove or infer a
special operation from a value. The complete declaration is in the module.

## Evidence and supported authoring scope

The retained Apple native snapshot maps both `WFInput` and
`WFCalendarEventContentItemAttachments` to `WFVariablePickerParameter` with
`WFVariableParameterState`. The actual same-class output-variable probe uses
`WFTextTokenAttachment` with `Type`, `OutputName`, and `OutputUUID`. Its roundtrip
record accepts output-variable attachments and rejects strings, token strings,
numbers, Booleans, and wrapped subjects. Native parameter metadata records
`Mode` default `Set` and a Boolean `ValueLabel` default of `true`.

The read-only gate reuses the exact reference primitives from
`tools/pure-pack-setters/verify_title_setters.py`. Its accepted profile requires
unique valid UUIDs, backward references, and exact output-name matches to
compiler-created named producers. This is a conservative extension authoring
restriction. It is not a claim that Apple rejects its other observed variable
types or ordinary unnamed output labels. Global, mutable, aggrandized, nil,
literal, list, and dictionary forms are outside this profile and fail closed.

The gate validates the setter's wire shape and reference identity, not the
runtime content type of a producer. A named text output cannot be certified as
a Calendar event or File merely because its reference is structurally valid.
The fixture's event is explicitly synthetic. Its original Select File actions
use explicit Boolean `false` and `true` arguments; they are compiled only.
No file picker is opened, no files are selected, and no Calendar is modified.

The original upstream `editEvent` declaration includes `Attachments` in its
enum but routes every `newValue` to `WFCalendarEventContentItemStartDate` as text.
The baseline fixture preserves that original behavior. The extension uses the
native Attachments key and variable state without changing the original source.
Source and native probe hashes are recorded in `manifest.json`.

## Qualification

Current status: **EXECUTED_PASS** for this bounded original-compiler component.
Canonical implementation `9dd990ceea0155e4843bbfe288a2e1e626d21727` contains
exactly the source bytes that were qualified. The source and original outputs
were independently reviewed without a second compiler or test run.

One batch on 2026-12-04 executed seven distinct fixtures with the expected exits
`0, 0, 1, 1, 1, 0, 0`: the acceptance graph, unchanged upstream baseline, three
compiler rejection cases, and two compiler-accepted forms that the wire gate
rejected. `nil` omission and `ShortcutInput` remain unsupported even when the
compiler exits successfully. The actual diagnostics and all original outcomes
are retained; no result is substituted for a failed preparation step.

The independent oracle matched every parameter and scalar type in all seven
actions: one synthetic Text producer, two original File pickers, and four setter
calls. All seven UUIDs, eight backward named references and the entire original
baseline header matched. Repeated calls kept distinct UUIDs and identical payloads;
the chained event referenced its actual earlier setter. Ten distinct methods then
passed against that same original artifact, with no failure, error or skip.
There was no second synthetic-method run. The compiler-phase receipt deliberately
keeps `wireComparisonPassed: false`; the later artifact qualification supplies
whole-graph credit.

The 19 component inputs, 112 original producer source files, binary and process
helper remained unchanged. The original 34 output files were unchanged across the
ten-method phase. `qualification.json` records exact receipts, tests, independent
review hashes and the owner-verified canonical tree/custody boundaries. Preparation
and readback helper issues are retained separately from the passing component run.
Raw outputs and reviews are privately preserved; the public branch contains only
authored source, synthetic fixtures and summaries. Git-backed source copies remain
recoverable from the canonical commit.

The driver requires explicit paths to the separately verified original upstream
checkout, its existing amd64 binary, its build receipt, and the unchanged process
helper. It uses private process groups, bounded calls, complete original streams,
and before/after hashes. It does not build a compiler or access Oracle. The
historical ARM64 producer remains a separate evidence lane.

```sh
python3 -I -B tools/pure-pack-attachments/run_original_pure.py \
  --checkout /absolute/original-pure-source \
  --binary /absolute/original-pure-binary \
  --build-receipt /absolute/original-build-receipt.json \
  --process-helper /absolute/pinned-process-helper.py \
  --output /absolute/new-private-output
```

Compilation and exact wire qualification do not establish native Calendar/File
execution, signing, physical iPadOS acceptance, minimum OS availability, or the
completion of the historical 15-action task. No default compiler semantics,
output mode, Nothing action, source maps, or other consumers are changed.
