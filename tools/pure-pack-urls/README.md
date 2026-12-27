# Pure URL setters through the original text encoder

## Original compiler qualification

The [December 4 report](https://github.com/davidpovarsky/cherri/blob/c05e9005/docs/language-v2/pure-url-local-producer-20261204.md)
and [verification summary](https://github.com/davidpovarsky/cherri/blob/c05e9005/docs/language-v2/pure-url-local-producer-verification.json)
cover two binaries built from upstream Cherri
`bcc0095754e2cc0baaeb4d93dae172b8153b4716`. The initial ARM64 batch remains
**FAIL**. Acceptance compiled once, then the baseline failed at its include.
`qualification.json` records that earlier checkpoint. The ARM64 continuation
never ran.

On linux/amd64, the corrected `original-event-url` exited 0,
`reject-extra-mode` exited 1, `reject-structured-url` exited 1 and
`shortcut-input` exited 0, all as expected. The report records 11 passing
original-artifact checks across both batches, including comparison of the
17-action graph and header. It reuses the first acceptance output.
Signed execution and physical iPadOS checks remain open.

This opt-in module adds `pureSetEventURL` and `pureSetReminderURL` to the
unchanged original Cherri action DSL. It extends one property of the partial
`editEvent` / `editReminder` coverage in Asana `1220107249344724`.

Original Pure's `editEventDetail` includes `URL`, but its generic `editEvent`
binds the new value to `WFCalendarEventContentItemStartDate`. The original
Calendar module has no Reminder setter or Reminder property enum. The frozen
Apple Actions Pack supplies a Reminder enum containing `URL`, but no matching
setter. These aliases supply the correct two native keys without replacing
original names, modifying Pure, changing the frozen Pack, or creating another
compiler.

## Native contract and limits

| Alias | Native identifier | URL parameter |
|---|---|---|
| `pureSetEventURL` | `is.workflow.actions.setters.calendarevents` | `WFCalendarEventContentItemURL` |
| `pureSetReminderURL` | `is.workflow.actions.setters.reminders` | `WFReminderContentItemURL` |

Both parameters are `WFURLParameter` using `WFURLStringParameterState` in the
retained original macOS 27 metadata. The native state probes preserve strings
and `WFTextTokenString`; raw output/variable attachments, numbers, Booleans and
wrapped subjects are rejected. The URL class is distinct from the text class,
although its observed text/token envelopes are identical. The verifier reuses
the frozen UTF-16/range/reference guard on those proven envelopes. The native
state records, their exact parameter joins and all four source hashes are
listed in `manifest.json`.

Both aliases fix `WFContentItemPropertyName` to `URL` and `Mode` to `Set`.
Calendar includes native `ValueLabel = true`; Reminder does not invent that
parameter. The URL argument is required by this module. The observed URL
default is null; this does not establish a default URL or an empty URL's runtime
effect.

Literal strings are preserved exactly, including Unicode, decomposed combining
marks, percent escapes, query/fragment text, an empty string and `"Remove"`.
`"Remove"` remains a value under `Mode = Set`; it never selects another action
mode. This module does not normalize, validate, percent-decode, add a URI scheme,
fetch a URL or interpret the contents. Passing the wire gate says nothing about
whether Apple will accept a particular URL at action execution time.

## Use the original compiler

```cherri
#include 'urls_setters.cherri'

// Supply an actual Calendar Event or Reminder from an earlier action.
const updatedEvent = pureSetEventURL(event, "https://example.test/details")
const updatedReminder = pureSetReminderURL(reminder, "https://example.test/task")
```

`event` and `reminder` above stand for real values supplied by the caller; this
snippet is not a standalone data-source fixture. The module itself is portable
original DSL. It needs no fork, new serializer or runtime preprocessing engine.

After compilation with original Pure and `--skip-sign`, qualify the unsigned
artifact separately:

```sh
python3 -B tools/pure-pack-urls/verify_url_setters.py generated_unsigned.shortcut
```

The verifier reads the original bytes, returns their SHA-256 and never rewrites,
signs, imports or executes them. A bounded profile PASS requires exact setter
keys, property/mode, input attachment, output identities and URL value forms.
Every action remains counted; unrelated action parameters are not certified by
this narrow verifier.

Supported dynamic values are token strings referencing an earlier unique
ActionOutput UUID with an explicitly matching `CustomOutputName`. That explicit
name restriction is inherited from the existing adapter. It is not asserted as
an Apple requirement. References must preserve all attachment positions in
UTF-16; missing/overlapping/out-of-range markers, forward/duplicate UUIDs,
fabricated names, mutable/global/aggrandized references and unknown envelope
keys fail closed. The shared verifier retains its existing `E_TITLE_*` error
codes for the reused string/range primitive.

`ShortcutInput` stays unsupported by this strict module verifier because
original Pure adds a `VariableName` field not established by the retained
native input probe. It is not silently rewritten. Other setter properties,
mixed property scripts, AppIntent descriptors and nested filter tables are
outside this component. Existing separate components remain available within
their own explicit contracts.

## Qualification design

The source packet contains five original-compiler fixtures: a full acceptance
script, the original wrong-key baseline, two deliberate source failures, and
the unsupported ShortcutInput boundary. Only the include quotes changed in
the corrected baseline.

The acceptance script has three named Text producers and fourteen setter
calls, seventeen actions in total. It includes both native action IDs, identical
repeated calls with distinct output UUIDs, exact Unicode/percent-encoded literal
text, empty/Remove values, direct dynamic output tokens, two-token interpolation
whose UTF-16 offsets are 30 and 39, and chaining to an earlier setter result.
The Text placeholders are for compilation only; they are never executed as real
Calendar Event or Reminder values.

The independent oracle derives serialization envelopes from the original URL
state probes and fixes ordering/values separately from the module. It compares
the entire graph, every parameter and scalar type, all output names/UUID links,
and the full header against the original baseline. Percent decoding, Unicode
normalization, an unobserved parameter/header or a dropped duplicate action
must fail this comparison. There is no ignore list for action parameters.

The original-binary qualifier reuses the frozen Notes runner's source/Git,
binary, process, protected-file, partial-timeout and postflight primitives. It
creates only a new output directory and preserves each command, original
stdout/stderr, exit and source/artifact hashes. It does not build Pure, write a
Go cache, install anything, change wrappers or invoke signing/native execution.

```sh
python3 -B tools/pure-pack-urls/test_url_setters.py
python3 -B tools/pure-pack-urls/test_url_setters.py --originals FIRST_OUTPUT_DIRECTORY --continuation SECOND_OUTPUT_DIRECTORY
```

The first mode uses synthetic component controls. The second binds the same
method identities to the actual original-Pure artifacts and complete graph.
They are not additive counts of different tests. Native Calendar/Reminders
execution, URL interpretation, minimum OS support, physical iPadOS acceptance,
and completion of the full fifteen-action task remain open.

## Retained initial fixture failure

The first original batch stopped after two invocations: acceptance exited 0,
then the baseline exited 1 at its include statement. Original Pure requires a
single-quoted raw include; the baseline mistakenly used double quotes. The
module, wire gate and successful acceptance fixture did not change. The initial
source review also missed that fixture error; its source-only status is not
recast as compiler acceptance.

The qualifier now accepts an explicit ordered `--cases` subset, rejects unknown
or duplicate cases, retains its full five-case default, and requires fresh
output custody. The two producers made six calls for five fixture
identities, including the initial parser failure.
