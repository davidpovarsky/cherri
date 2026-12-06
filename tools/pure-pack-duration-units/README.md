# Original Pure Duration units extension

This opt-in component adds the native Calendar Duration units **sec, min, hr,
days**, nonnegative decimal literals, and named producer magnitudes through
the unchanged original Pure quantity encoder. Its callable is
**pureSetEventDurationQuantity(event, qty(magnitude, unit))**.

The older component remains byte-identical and keeps its minute/integer
contract. This is a versioned standalone component awaiting a new package
selection and consumer qualification. It is not an installed or shipped Pack.

## Why the new profile is needed

The original Pure Calendar editEvent declaration sends its new value through
the StartDate parameter even when Duration is selected. The previously
qualified external Duration component supplies the correct native Duration
parameter, but deliberately accepts only minute units and integer-text
magnitudes. Extending that frozen contract would change accepted callers'
evidence. This separate module keeps the original contract available.

A fresh read of macOS 27's WFContentItemSetterAction identified
WFCalendarEventContentItemDuration as a WFDurationQuantityFieldParameter backed
by WFQuantityParameterState. Its actual possibleUnits were sec, min, hr and
days. In particular, the native spelling is plural days; day was not inferred
or substituted.

Five data-only native parameter probes preserved 30 sec, 0.5 min, 1.25 hr,
2.5 days and 0 min exactly, including the three fixed dispatch parameters.
All four supplied parameter validity checks passed for each probe. These are
parameter-state observations. No Calendar event or Shortcut was executed.

## Authoring

Include this module explicitly from your project's chosen extension location:

~~~cherri
#include 'duration_units.cherri'

const requestedHours = 1.25
// event must be an earlier named action result supplied by the caller.
const changed = pureSetEventDurationQuantity(event, qty(requestedHours, "hr"))
~~~

Literal forms include qty(30, "sec"), qty(0.5, "min"), qty(1.25, "hr")
and qty(2.5, "days"). The compiler emits WFQuantityFieldValue and its
Magnitude/Unit payload. The extension does not convert values to minutes,
rewrite source, or introduce a quantity serializer.

The wire validator requires one of the four exact unit strings. Literal
magnitudes must be nonnegative integer or decimal text with an integer part,
without leading zeroes except zero itself. Exponents, negative values,
nonfinite text, numeric plist scalars and extra quantity fields are refused.
This is a bounded authoring contract, not a statement of Apple's complete
numeric range.

Dynamic magnitudes use the original bare ActionOutput representation inside
Magnitude. The existing identity/reference helper requires a unique earlier
producer whose explicit CustomOutputName matches OutputName. The event input
uses the original WFTextTokenAttachment form. Mutable variables, globals,
aggrandized references, forward references and wrapped magnitude references
remain outside this contract. The gate does not evaluate or coerce a dynamic
producer, and does not establish that its eventual runtime value is numeric
or a valid Calendar duration.

## Required validation

Original Pure's enum checker skips non-string quantity arguments. An unsupported
unit and a negative literal therefore still compile successfully in original
Pure. Compiler exit zero is not this component's acceptance gate.

Run verify_duration_units.py on the unsigned output before treating it as
accepted. The existing package registry already has a quantity adapter that
can delegate to this module's quantity_value function after a versioned lock
selects this profile. Until that integration is qualified, standalone users
must call the read-only gate explicitly:

~~~text
python3 tools/pure-pack-duration-units/verify_duration_units.py path/to/unsigned.shortcut
~~~

The gate verifies Duration setters, their exact fixed parameters and referenced
identities throughout the document. Other action parameters are explicitly
unverified. It does not repair an artifact, serialize another artifact, sign
it, publish it or execute it.

## Actual qualification

The preserved Google installation had an ARM64 Linux binary on an x86_64 host.
It was inspected and was not executed. A separately authorized fresh build
used exact original Pure commit bcc0095754e2cc0baaeb4d93dae172b8153b4716,
Go 1.26.5 on macOS arm64, CGO disabled, read-only module mode and an isolated
build cache. All 112 tracked original source files, including dependency
manifests, were unchanged before and after the build and fixture batch.

The newly built binary is pinned independently in manifest.json and the
retained build receipt. It does not inherit qualification from either the
historical ARM64 producer or the separately qualified Linux amd64 producer.

Five compiler processes ran once, with exits 0, 0, 0, 0, 1:

| Fixture | Actual outcome |
| --- | --- |
| acceptance | 19 actions, including 13 Duration setters, compiled |
| original-header | Unextended original Pure metadata baseline compiled |
| reject-unit | Original Pure compiled day; the gate refused the unit |
| reject-negative | Original Pure compiled -1.25 hr; the gate refused the magnitude |
| reject-direct-number | Original Pure rejected a direct number instead of qty |

The acceptance graph contains four integer literal quantities, four decimal
literal quantities and five dynamic magnitudes. It includes zero, repeated
values, all four native units, and a chained event reference. Its 19 producer
identities are unique. The complete authored action sequence, every parameter
and scalar type, every reference, and the baseline document header were
compared. The comparison is not a count-only or subset projection.

Seven comparison methods and 30 named subcases passed: 37 named events, with
zero failures, errors or skips. The comparison runner reused the retained
artifacts and ran no compiler. It also verified the original receipts,
all fixture/output hashes, the frozen helpers and the old minute contract.
No previous accepted cohort was replayed.

## Evidence and limits

The original compiler inputs, unsigned outputs, stdout/stderr, build receipt,
runner bytes, result receipt and comparison result are retained byte-for-byte
in evidence/original-pure-batch-01.tar.gz. qualification.json lists their
hashes and the limits of each claim. Native discovery/probe source, input and
result files remain in native-evidence/. Separate command/exit receipts for the initial definition and five literal probe calls were not retained; independent peer review verifies those retained observations and their consistency, not an independently attested producing process.

An additional data-only native probe of four *combined dynamic* quantity
envelopes timed out after 30 seconds and returned no result. The failed
attempt is retained as TIMEOUT. The successful original compiler graph and
the frozen reference guards do not convert this timeout into native dynamic
parameter validation. No native quantity evaluation, Calendar action runtime,
signing, iPadOS device acceptance, distribution or release credit is claimed.

The synthetic event text in the fixtures is only a wire placeholder. It must
never be executed as a Calendar event.

## Integration handoff

The component is based on the existing 42c97d66aabed22294c633c4cc1cc5586c157e7d
Images assembly lineage, preserving the original acbd7c73 / b351b4f provenance.
Only tools/pure-pack-duration-units is added. Original Pure, old component
files, service, registry, assembler, package locks and consumer locks remain
unchanged.

The integration owner should select this component in a new versioned lock
using manifest shape profiles and the existing quantity adapter, include the
new module, and carry both frozen helper dependencies unchanged. The old and
new Duration profiles have the same native identifier/property key and must
not both be registered: the original registry correctly refuses duplicate
profiles. The owner must choose the version and qualify the resulting assembly
and consumer with their original infrastructure.

Reminder Parent/Subtasks, the Images consumer and Actions formatted-date
work remain with their existing owners. Complex predicate serialization is
still a separate original-Pure gap; this component does not introduce a
WFDictionaryFieldValue substitute or another runtime.
