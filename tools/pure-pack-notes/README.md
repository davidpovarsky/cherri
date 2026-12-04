# Opt-in Notes setters for Original Cherri

This small external module adds two fixed **Notes / Set** aliases through
Original Cherri's existing `action` declaration syntax. It expands the partial
`editEvent` / `editReminder` coverage tracked in Asana `1220107249344724`.
It does not complete the 15-action task or Apple/device acceptance.

```cherri
#include 'notes_setters.cherri'

// Pass a real earlier Calendar Event or Reminder output in an actual Shortcut.
const updated = pureSetEventNotes(event, "New notes")
const next = pureSetReminderNotes(reminder, "שלום {notes}")
```

Copy `notes_setters.cherri` beside the authored source, or include its actual
relative path. Original Pure resolves includes against the process working
directory, so run the compiler from the source directory. The `.cherri` module
is portable: compiling it requires the unchanged original compiler, not this
fork, Python, a new engine, or the frozen Apple Actions Pack. The optional wire
verification tool runs separately during authoring/qualification.

Both aliases preserve literal, empty, multiline and tokenized text. The literal
`"Remove"` is Notes text: these aliases have no property/mode argument or hidden
dispatch. Multiple calls rely on Pure's normal output UUID generation; the
module contains no fixed UUID and does not refer to an external producer.

## Evidence and boundaries

The manifest binds the retained macOS 27 native metadata and parameter-state
serialization probes. They identify `WFCalendarEventContentItemNotes` and
`WFReminderContentItemNotes` as `WFVariableStringParameterState`, whose retained
string/token-string forms round-trip. The same probes establish the input
attachment state, native `Set` default and Calendar's `ValueLabel = true`.
The fixed property label `Notes` also exists in Original Cherri's inherited
`editEventDetail` enum and the existing verified Cherri setter mapping.

These are metadata and wire-format observations. They are **not execution of
Calendar/Reminders actions**, a guarantee of all OS versions, or evidence that
the compile-only Text placeholders are valid Event/Reminder runtime values.
The fixtures are never run as Shortcuts.

Original Pure's generic `editEvent` declaration binds its value to
`WFCalendarEventContentItemStartDate`, including when its property is `Notes`.
The original source and the frozen Pack remain unchanged; these explicit aliases
select the observed Notes keys instead. The previously published Title module
and its source/receipt history remain unchanged as well.

`verify_notes_setters.py` reuses the exact published Title verifier's UUID,
input-attachment, named-producer and UTF-16 text-range primitives. It adds only
the fixed Notes key/property/mode checks. Its inherited `E_TITLE_*` error codes
identify the shared text-state validator; they do not change the selected field.

The verifier accepts only earlier Action Output references with an explicit
matching `CustomOutputName`. This is a conservative authoring restriction for
compiler-created named producers, not a claim that native Shortcuts requires
custom output names. Mutable variables, aggrandizements, Shortcut Input,
external/forward references, non-text values and other setter properties fail
closed. A workflow mixing other Calendar/Reminder setter properties also falls
outside this bounded verifier. It reports other actions as unverified, and does
not rewrite or sign any workflow.

## Reproducible checks

Synthetic component controls use the retained independent native probe forms:

```sh
python3 -B tools/pure-pack-notes/test_notes_setters.py
```

Actual qualification uses only the existing original ARM64 binary and a new
output child. Coordinate the host first; the runner also refuses an observed
concurrent Pure process, checks the clean original Git source/binary, and checks
installed files before/after. It uses no Go cache, signing service or installer:

```sh
python3 -B tools/pure-pack-notes/run_original_pure.py \
  --installation /path/to/pure-upstream \
  --output /path/to/pure-upstream/outputs/new-notes-qualification

python3 -B tools/pure-pack-notes/test_notes_setters.py \
  --originals /path/to/pure-upstream/outputs/new-notes-qualification
```

The second command compares all 15 authored actions, every parameter and type,
all repeated references and unique output identities, plus the complete
header against the independently compiled original control. It verifies the
original process/source hashes and expected dictionary/extra-mode rejections.
The original wrong-key result and unsupported Shortcut Input result must both
be rejected by the wire gate even though their compilation exits successfully.
The synthetic-only command grants no original-compiler execution credit.

Original logs and unsigned artifacts remain in restricted project evidence
custody. Only reviewed source, bounded summaries and custody hashes are eligible
for publication. No raw archive is required by this module or its test runner.
The first GCP attempt refused the ARM64 binary on x86_64 before any compiler
process started; that failure is retained separately rather than called a test
pass.

## Observed qualification, 4 December 2026

The unchanged original binary compiled the five bounded sources once on ARM64.
The positive graph matched all 15 authored actions and every parameter/type;
the 12 setter outputs had distinct UUIDs and correct earlier references. Empty,
literal `"Remove"`, multiline and repeated Hebrew/emoji token values were
preserved. The original Notes-to-StartDate output and direct Shortcut Input
were both rejected by the wire gate. Extra mode and dictionary Notes were
rejected by the original compiler itself. All 43 protected installed files and
the original clean Git source remained unchanged.

Twelve component methods passed with the actual original artifact, including
forward/duplicate reference, UTF-16 range, type, mode and custody controls. The
same twelve methods also passed once earlier with synthetic input; these are
12 distinct methods, not 24. `qualification.json` binds the original receipts,
source hashes and native evidence. The implementation/test/fixture bytes remain
exact; the final manifest and this prose add results metadata after that run.
No Calendar/Reminders runtime, signing or physical iPadOS result is claimed.
