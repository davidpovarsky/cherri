# Opt-in Pure Date-field setters

This module adds two bounded `Set` aliases to original Pure's existing action
DSL. It extends the partial `editEvent` / `editReminder` coverage in Asana
`1220107249344724`; it does not complete the fifteen-action task.

| Callable | Native property | Native value key |
| --- | --- | --- |
| `pureSetEventEndDate(event, dateText)` | `End Date` | `WFCalendarEventContentItemEndDate` |
| `pureSetReminderDueDate(reminder, dateText)` | `Due Date` | `WFReminderContentItemDueDate` |

```cherri
#include 'actions/calendar'
#include 'tools/pure-pack-dates/date_setters.cherri'
// event and reminder must come from the caller's actual earlier native actions.
const requestedDate = date("December 4, 2026")
const changedEvent = pureSetEventEndDate(event, "{requestedDate}")
const changedReminder = pureSetReminderDueDate(reminder, "2026-12-04T18:45:00+02:00")
```

The unchanged original Pure binary compiles these declarations directly. There
is no additional runtime engine. Both aliases require a `text` value, fix the
property and `Mode = Set`, and keep the observed Calendar `ValueLabel = true`
default. The Reminder declaration omits that field, which is absent from the
retained native metadata. The module does not parse, validate, reformat or
evaluate date strings, select a locale or time zone, or change the original
`date()` action.

## Native evidence and scope

The four original macOS 27 native probe files identified in `manifest.json`
associate the two value keys with `WFDateFieldParameter` and
`WFDateFieldParameterState`. Their string and token-string forms roundtrip.
Raw ActionOutput or Variable attachments, numbers, Booleans and wrapped subjects
are rejected by the retained Date-field state probes. The observed parameter
default is null; the module's required argument is an authoring contract, not
an inferred native requirement or default.

The observed Date-field ActionOutput value is a `WFTextTokenString` with an
attachment at a UTF-16 replacement-character range. Its envelope matches the
retained native text-state envelope, although the Date-field state is a
different native class. The read-only gate therefore reuses the unchanged,
pinned Title component's exact token-range and reference guards. It does not
infer Date-field support from Title metadata alone.

A named Text producer can be passed as the text argument. To use an original
Date action output, explicitly interpolate it as `"{requestedDate}"`; that
requests the native token-string shape rather than a raw ActionOutput
attachment. No Date-output conversion or evaluation is performed by this
module. Passing the Date producer directly is outside this verified profile.

The original Pure calendar enum includes `End Date`, but its generic
`editEvent` declaration binds the value to the Start Date key for every enum
choice. The frozen Pack calendar enum includes `Due Date` but provides no
matching Reminder setter callable. The aliases leave these sources and
existing behavior unchanged. The manifest records exact source hashes and
declaration excerpts; qualification retains the original wrong-key output as
a separate negative control.

These are source and wire-shape claims. Native Calendar/Reminders execution,
date interpretation, locale/time-zone behavior, iOS availability, minimum OS
versions, signing, release and physical iPadOS acceptance are not established.

## Read-only wire gate

```sh
python3 -B tools/pure-pack-dates/verify_date_setters.py path/to/unsigned.shortcut
```

The gate reads the bytes once and reports their digest, the actual action count
and checked indices. It requires the exact property/key/mode shapes, observed
string/token-string forms, intact UTF-16 attachment ranges, unique UUIDs and
references to earlier named producers. No artifact is rewritten. A matching
explicit `CustomOutputName` is a conservative authoring restriction; it is not
an Apple requirement, and ordinary native output labels may exist without it.

An empty string or the literal `"Remove"` remains an authored string with
`Mode = Set`; neither is silently converted into a removal request. Accepting
its wire shape does not assert that it is a valid date or has a successful
Calendar/Reminders runtime interpretation. Structured values, raw attachments,
global/mutable/aggrandized references, external or forward producers, and
unproven reference fields fail closed. Shortcut Input remains unsupported
because original Pure adds `VariableName`, a field not established by these
retained probes.

The gate verifies only these two setter profiles. A different property of the
same native setter identifier, including a mixed Title/Notes/Boolean workflow,
is rejected rather than implicitly verified. Other actions are still counted,
while their parameters are explicitly reported as unverified.

## Focused qualification

`test_date_setters.py` contains nine distinct component methods. In synthetic
mode they check the source bindings, wire shapes and negative controls. With
`--originals`, the same methods consume the one retained original-binary batch;
an independent oracle first compares the entire 18-action graph, every
parameter and type, the original baseline header, all unique per-call UUIDs
and exact earlier-producer links. The oracle uses retained native probe
envelopes and authored expected values, not the module or verifier to generate
its expectations.

The positive fixture has three synthetic Text producers and the unchanged
original `date()` action. Each alias is called seven times: literal, empty
string, `"Remove"` string, named Text output, explicitly interpolated Date
output, two Hebrew/emoji text attachments, and a chained setter input. These
are compile-only placeholders and must never be executed as Calendar or
Reminder objects. The empty, Remove and interpolated-string cases establish
preservation only, not valid date interpretation.

Five original-binary invocations cover the positive fixture, the
original `editEvent(..., "End Date", ...)` baseline, two deliberate source
failures (extra mode argument and dictionary instead of text), and unsupported
Shortcut Input. Compiler exit alone never constitutes wire proof.

The runner imports the unchanged, pinned Notes custody primitives. It requires
the existing ARM64 UID1002 route, clean ordinary original Git source, the
original binary digest, unchanged protected installation files and no
competing Pure process. It writes only a fresh output directory, preserves
partial streams on timeout and records postflight read failures. It performs
no build, shared-cache mutation, installation change or signing call.

```sh
python3 -B tools/pure-pack-dates/test_date_setters.py
python3 -B tools/pure-pack-dates/run_original_pure.py \
  --installation /path/to/existing/pure-upstream --output /path/to/existing/pure-upstream/outputs/new-run
python3 -B tools/pure-pack-dates/test_date_setters.py --originals /path/to/existing/pure-upstream/outputs/new-run
```

### Actual result

On 2026-12-04 at 12:20:48 UTC, one bounded batch used the unchanged original
ARM64 binary `f1f4396d` and clean source `bcc0095`. All five invocations returned
the expected results, without timeouts:

| Fixture | Original compiler exit | Wire result |
| --- | --- | --- |
| Two aliases, seven calls each | 0 | Complete 18-action graph passes |
| Original `editEvent` End Date baseline | 0 | Wrong StartDate key rejected |
| Extra mode argument | 1 | Original compiler rejects input |
| Dictionary instead of text | 1 | Original compiler rejects input |
| Shortcut Input | 0 | Unproven additional reference field rejected |

The comparison checks every parameter and type in all 18 actions, including
the three Text producers, unchanged original Date producer, all 14 setter
calls, original baseline header, unique per-call UUIDs and exact earlier
producer links. The Date output is preserved inside native token strings;
UTF-16 ranges for both Hebrew/emoji attachments remain exact. The original
Date producer's declaration and generated values are compared independently.

All nine component methods passed against these actual artifacts, with zero
failures, errors or skips. The same nine methods also passed once earlier on
synthetic controls; these are nine distinct methods, not eighteen. All 17
content inputs and 21 original output files remained exact throughout the
comparison. All 43 protected installed files, original source, binary and
shared runner were unchanged by the compile batch.

`qualification.json` records exact source, fixture, stream, artifact and receipt
hashes. Original compile receipt:
`424fb82d2e9640fdd0adf475a063d0fd5ad51b71a955f4ac1d8c41b67fd32976`.
Original-artifact comparison receipt:
`cdc3d8f42381022615b6a0d2ce358db85083d3a9a0c0df11d6a95b1040c23be2`.
The original evidence custody contains 33 transferred files and 69,568 bytes,
plus a separately created transfer inventory. Raw logs and unsigned output
are retained separately from public source and sanitized summary metadata.

This is partial wire-authoring coverage for the fifteen-action task. Native
Calendar/Reminders execution, date interpretation and physical iPadOS remain
unqualified. No compiler, frozen Pack, existing module or installed wrapper
was changed.
