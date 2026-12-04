# Opt-in original-Pure Calendar Duration quantity setter

This external module adds `pureSetEventDuration(event, qty(magnitude, "min"))`
using the original Pure action DSL and its existing quantity encoder. It fills
one bounded part of the generic `editEvent` gap: the original Calendar enum
includes `Duration`, but the original setter sends its text argument to
`WFCalendarEventContentItemStartDate` regardless of the selected property.

The new alias fixes the property to `Duration`, `Mode` to `Set`, and
`ValueLabel` to the observed Boolean `true`. Its required quantity argument
maps to the native `WFCalendarEventContentItemDuration` key. It does not replace
`editEvent`, `run`, any existing alias, the compiler, or the frozen Pack.

## Usage and verification contract

```cherri
#include 'duration_setter.cherri'

// Supply an actual earlier Calendar-event output in a real script.
const minutes = 15
const updated = pureSetEventDuration(event, qty(minutes, "min"))
```

The compiler supplies both action identities and the quantity envelope. The
module contains no fixed UUID, reference to an external producer, serializer,
runtime dependency on another compiler, or synthetic reconstruction of source.
Its enum declares only `min`, but the original Pure enum checker skips a
quantity's non-string value and does not enforce that inner unit. The read-only
wire gate is therefore a required part of this component's minutes-only
contract. This is not a claim about every unit supported by Apple or Pure.
The original `qty` path declares an Integer magnitude; its existing type checker
also allows Float arguments. The gate, rather than an invented compiler rule,
enforces this component's canonical integer-text literal contract.

Compile using the unchanged original Pure binary, then require the read-only gate
against the complete unsigned artifact:

```sh
cherri example.cherri --no-ansi --skip-sign
python3 -B verify_duration_setter.py example_unsigned.shortcut
```

The gate requires the exact native envelope and a `Unit` of `min`. It accepts
either canonical nonnegative integer **text** as `Magnitude`, or the observed
bare `ActionOutput` magnitude reference to an earlier uniquely identified,
explicitly named producer. The literal spelling restriction is an authoring
contract; no upper bound, native numeric range or Calendar semantics is inferred.
Dynamic references are checked for identity, ordering and name, but their
runtime value is not evaluated or clamped. Other action parameters are counted
but remain unverified by this standalone gate. The qualification test separately
compares the complete authored graph, including the Number producers and header.

Explicit matching `CustomOutputName` is a conservative restriction for our
compiler-produced references. It is not an Apple requirement: native outputs
may use normal output labels. The gate does not accept unproven global/mutable
references, forward references, aggrandizements, or `ShortcutInput` emitted with
an extra `VariableName` by this original compiler.

## Exact evidence boundary

`manifest.json` pins the four retained native metadata/probe files and the
original Pure source call chain. These are distinct observations:

1. Native Calendar metadata declares the Duration key as
   `WFDurationQuantityFieldParameter` / `WFQuantityParameterState`. Its default
   is `{"Value":{"Unit":"min"},"WFSerializationType":"WFQuantityFieldValue"}`;
   it does **not** provide a magnitude default.
2. A native Background Sounds Timer parameter of the same class has the
   observed literal default `Magnitude: "15", Unit: "min"`. That supplies a
   real literal envelope/type example; it is not a Calendar execution result.
3. The native quantity-state ActionOutput probe stores a **bare** output
   reference under `Value.Magnitude`, without a Unit in that probe. The original
   Pure `makeQuantityFieldValue` joins magnitude and unit using its normal
   encoder. The expected combined dynamic quantity is derived from these
   separate observations and then compared against actual compiler output.

The retained top-level attachment/token-string experiments reserialize to an
empty quantity `Value`; they are not lossless quantity roundtrips and are not
accepted as substitute envelopes here. Direct string, number, Boolean and
wrapped-subject forms were rejected by that native state probe.

Original Pure `collectQtyValue` declares an Integer magnitude and literal String
unit; original `typeCheck` permits Float for Integer and `checkEnum` returns
without checking non-string quantity values. `collectEnumerationType` supplies
the existing `#enum` quantity parameter,
and `makeQuantityFieldValue` serializes literals through `fmt.Sprintf` while
calling `variableValueWithSerialization(..., "")` for a bare variable magnitude.
The original `WFQuantityValue` / `WFQuantityFieldValue` types perform Plist
emission. No alternative encoder is supplied by this module or verifier.
The separate original `makeIntValue` Number producer preserves the authored
numeric scalar; its `15` and `0` are integers. They are not the string `"1"` / `"0"`
produced by original `makeBoolValue`, nor the integer-text magnitude inside a
quantity envelope. The graph oracle distinguishes all these types.

These observations come from the retained macOS 27 snapshot. They do not prove
minimum OS availability, the full native unit universe, arithmetic/conversion,
negative-value behavior, Calendar mutation, or physical iPadOS acceptance.

## Qualification scope

**Qualified for the bounded original-Pure wire scope.** Nine distinct component
methods passed against the actual output, with zero failures, errors or skips.
Every field/type/header/reference in the nine-action acceptance graph matched
the independent oracle. All 18 qualification inputs and 34 retained artifact
files remained byte-identical during the controls. `qualification.json` records
the source, receipts, statuses and limits.

The first original-Pure attempt remains **FAIL**: it executed three fixtures and
stopped because `sec` unexpectedly compiled successfully. The initial strict
oracle also exposed its incorrect assumption that Number producers would be
strings; original source and output show integers. The module and wire gate did
not change. The corrected source-bound oracle reused those three original
artifacts, and a separately recorded continuation compiled only the three
unstarted fixtures. Across both attempts there were six unique compiler
invocations. The original failure, scalar mismatch and input
preimages remain preserved.

One intermediate transport observation failed before creating its stage or
spawning the compiler because a function-name prefix matched two source
functions. Its exact-anchor correction was reviewed; that attempt contributes
zero compiler invocations. Both actual compiler phases preserved the original
source, binary and all 43 protected installed files. There were no compiler
builds, signing calls or native Shortcut executions.

The bounded original batch consists of six distinct compiler invocations:

| Fixture | Expected outcome |
| --- | --- |
| `acceptance` | Compile nine actions: three original producers and six setter calls; four literal quantities and two referenced magnitudes. |
| `original-event-duration` | Compile the unchanged original generic setter and retain its incorrect StartDate binding as the causal baseline. |
| `reject-unit` | Original compiler accepts `sec`; the unchanged wire gate must reject the generated artifact with `E_DURATION_UNIT`. |
| `reject-direct-number` | Reject a raw number where the alias requires a quantity. |
| `reject-dictionary` | Reject an authored dictionary where the alias requires a quantity. |
| `shortcut-input` | Retain the compiler output, then reject its unproven input-reference shape in the wire gate. |

The acceptance graph includes two identical literal calls with distinct generated
UUIDs, zero and fifteen Number producers, and a later setter whose input is the
earlier setter output. The independent oracle compares every action, parameter,
scalar type and reference, plus the complete header against the original baseline.
It is deliberately stricter than exit-code success. The nine component methods
are the same controls in synthetic and actual-artifact modes; their counts are
not added together. The initial synthetic pass did not establish compiler scalar
types; the actual graph comparison exposed that error and remains retained.

The runner can select an explicit ordered `--cases` subset. The continuation
uses only `reject-direct-number reject-dictionary shortcut-input`; it does not
recompile the three existing original artifacts. The artifact verifier accepts
that history only with the exact pinned failed receipt, its original three
steps and source identities, followed by exactly those three new steps. The
failed first receipt is never rewritten or described as a passing batch.

All fixtures contain public synthetic placeholders and are compile-only. None
is a real Calendar event, and no fixture is executed as a Shortcut. The runner
reuses frozen custody/process/hash/timeout primitives, uses only a new output
directory and records zero compiler builds, signing calls and native executions.

## Remaining unsupported scope

Dynamic property or mode dispatch, `Remove`, non-minute units, fractional or negative
literal wire magnitudes, runtime validation of dynamic quantities, raw dictionary
encoding, AppIntent descriptors, nested filter payloads, other/mixed Calendar
setter properties, signing and native runtime remain outside this module.
This is a partial extension of the remaining action/complex-parameter work,
not completion of the 15-action task or the 505-action acceptance matrix.
