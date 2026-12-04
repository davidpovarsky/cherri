# Pure Calendar My Status — bounded dynamic setter

This opt-in module adds `pureSetEventStatus(event, status)` through the original
Pure Cherri action DSL. It writes the native Calendar field
`WFCalendarEventContentItemMyStatus`, fixes the operation to `Set`, and retains
the observed Boolean `ValueLabel: true`. It does not change the compiler, the
existing Apple Actions Pack, the original `editEvent`, or any earlier module.

**Qualification is pending.** The source and planned acceptance below must not
be reported as executed tests or Calendar runtime acceptance.

## Usage and value provenance

Include the original Calendar definitions and this module. Obtain the status
from the existing `getEventDetail` action and assign both outputs to constants:

```cherri
#include 'actions/calendar'
#include '../event_status_setter.cherri'

// event is an earlier named Calendar event output in the caller's script.
const previousStatus = getEventDetail(event, "My Status")
const editedEvent = pureSetEventStatus(event, previousStatus)
```

The supplied fixtures use clearly synthetic Text placeholders for events and
are compiled only. They are not examples of a valid Calendar event at runtime.
No Calendar getter or setter is executed during this component qualification.

Run `verify_event_status_setter.py` against the produced unsigned artifact before
adopting it. The original compiler accepts some variable forms that this
bounded profile deliberately rejects. The verifier reads the original bytes
and does not rewrite, sign or execute them.

## Native evidence and limits

The existing macOS 27 parameter snapshots identify My Status as
`WFEnumerationParameter` with `WFStringSubstitutableState`. The state-class
serialization and roundtrip probes preserve an ActionOutput in an exact
`WFTextTokenAttachment` envelope. They also accept plain strings, but they do
not establish the complete My Status enum domain. This module therefore does
not invent literal enum values, a default status, an availability range, or a
minimum OS version. Token strings are rejected by that native state probe.

The original Pure `actions/calendar.cherri` contains `"My Status"` in both the
getter and setter property enums and provides `getEventDetail` unchanged. The
generic original `editEvent` binds its text value to
`WFCalendarEventContentItemStartDate` for every property. A retained baseline
compiles that original definition with My Status and records its wrong field;
this module supplies a separate correct field without changing that source.

The manifest binds the exact four native evidence files, the original source
declaration and encoder ranges, and the existing shared reference guard. These
are metadata and state-serialization observations, not a native Calendar
setter execution or a promise that arbitrary upstream output is a valid event.

## Bounded authoring contract

The verifier requires an earlier uniquely named ActionOutput for the event.
The status must be an earlier uniquely named original
`properties.calendarevents` action with property exactly `My Status`, exactly
the two original getter parameters, and its own valid backward event reference.
Each name must match the producer's `CustomOutputName`; UUID identity, ordering,
and envelope keys use the unchanged shared reference guard. These requirements
are conservative authoring restrictions, not the complete Apple input universe.

Repeated calls retain distinct action UUIDs. A later event input can refer to an
earlier setter output; the status remains a verified getter result. The gate
rejects fabricated names, duplicate/forward/malformed UUIDs, an arbitrary text
producer presented as status, a getter for another property, wrong parameter
keys, `Remove`, non-Boolean `ValueLabel`, global/mutable/aggrandized references,
literal values, lists, dictionaries, token strings, and omitted values.

Every Calendar setter in an artifact passed to this component gate must match
this profile. Other action parameters, runtime Calendar object types, and the
literal status enum domain remain unverified. Runtime calendars, account
permissions, event existence, and external application behavior are outside
this component's acceptance.

## Planned original-source qualification

One six-fixture batch will use the already-built original upstream source
`bcc0095754e2cc0baaeb4d93dae172b8153b4716`, with the distinct Linux amd64 producer
recorded in the manifest. No compiler rebuild, Oracle access, installation,
signing or native run is part of that batch.

Expected exits are `0/0/1/1/0/0`: the acceptance fixture, unchanged wrong-key
baseline, rejected literal and structured values, and compiled-but-gated
ShortcutInput and nil forms. Eleven unique methods will use the original
acceptance artifact. The independent oracle compares all eight actions, two
getters, four setters, every parameter and scalar type, eight distinct UUIDs,
ten backward links, and the complete original baseline header. Its expected
reference envelopes come from the retained native probes, not the new module
or verifier. It also checks causal mutations of types, identities, getter
provenance, links and the header.

The driver reuses the pinned process helper, authenticates all 112 original
producer files, requires ordinary Git objects without alternates, and binds
the compiler, source copies, full component inputs and original outputs before
and after execution. Each compiler/test child owns its process group and
30-second timeout; the transport drains the driver without a competing timeout.
Actual results and any failed attempt must be retained separately from this
plan. This property component cannot complete the historical 15-action task,
the full Pack acceptance, signing, or physical iPadOS requirements.
