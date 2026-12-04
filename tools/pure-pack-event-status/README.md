# Pure Calendar My Status — bounded dynamic setter

This opt-in module adds `pureSetEventStatus(event, status)` through the original
Pure Cherri action DSL. It writes the native Calendar field
`WFCalendarEventContentItemMyStatus`, fixes the operation to `Set`, and retains
the observed Boolean `ValueLabel: true`. It does not change the compiler, the
existing Apple Actions Pack, the original `editEvent`, or any earlier module.

**The bounded original-Pure qualification passed:** six fixture calls and
eleven unique original-artifact methods. The original upstream compiler and
encoder are unchanged. This is wire-output acceptance; no Calendar getter or
setter was executed in Apple Shortcuts.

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

## Executed original-source qualification

One six-fixture batch used the already-built original upstream source
`bcc0095754e2cc0baaeb4d93dae172b8153b4716`, with the distinct Linux amd64 producer
recorded in the manifest. It ran on 2026-12-04 from 18:40:44.809755 to
18:40:45.682718 UTC. There was no compiler rebuild, Oracle access, installation,
signing or native run.

| Fixture | Original compiler exit | Artifact or boundary |
| --- | ---: | --- |
| acceptance | 0 | Eight actions, two original getters and four setters compared in full |
| original-event-status | 0 | Original wrong StartDate field retained; component gate rejects it |
| reject-literal-status | 1 | Original compiler rejects the literal; no unsigned artifact |
| reject-structured-status | 1 | Original compiler rejects the dictionary; no unsigned artifact |
| shortcut-status | 0 | Native ExtensionInput attachment retained; component gate rejects it |
| nil-status | 0 | Original omission retained; component gate rejects it |

Eleven distinct methods passed using the original acceptance artifact, with
zero failures, errors or skips. They were not rerun against a second synthetic
copy. The independent oracle compares all eight actions, two getters, four
setters, every parameter and scalar type, eight distinct UUIDs, ten backward
links, and the complete original baseline header. Expected reference envelopes
come from retained native probes, rather than the new module or verifier.
Causal mutations check types, identities, getter provenance, links and header.
The separate compile-only receipt still records `wireComparisonPassed: false`;
the later graph qualification supplies the actual comparison result.

The existing process helper owns each child process group and its 30-second
timeout. The outer transport drains the driver without a competing timeout.
All 112 original producer files, the compiler, shared helper, eighteen inputs,
seven execution source copies and thirty original output files remained bound
before and after the relevant steps. Independent source and original-output
reviews read the existing evidence without importing or replaying the tests.
See `manifest.json` and `qualification.json` for exact source, producer, result,
review, canonical-publication and private-custody hashes.

A pre-execution draft editing error and a later read-only sparse-path query
error are retained as authoring/readback records. Neither was an actual failed
compiler or test run. The first error was caught and repaired before the frozen
code was reviewed or executed. All original execution results remain unchanged.

Canonical implementation is `11f91f64f9ef484aa49da88241adf8c65d4cf040`.
The follow-up metadata references that existing commit and preserves the tested
code and fixture bytes. Raw receipts, unsigned artifacts, full independent
reviews and failed preparation records are retained separately from public Git.
Canonical readback and archival save are owner verification, distinct from the
independent output review.

This property component cannot complete the historical 15-action task, the
full Pack acceptance, signing, or physical iPadOS requirements. Literal status
values and other unsupported reference forms remain explicitly gated.
