# Opt-in title setters for Original Cherri

This module adds `pureSetEventTitle(event, title)` and
`pureSetReminderTitle(reminder, title)` to unchanged Original Cherri. Each edits
one fixed property, Title, in Set mode and returns the action's output. The
aliases use the original action DSL and its original text/variable serializers.
They contain no native dictionaries, fixed UUIDs, new compiler or runtime engine.

The current upstream `editEvent` declaration maps every new value to
`WFCalendarEventContentItemStartDate`. A retained real Pure invocation reproduces
that incorrect mapping for `editEvent(event, "Title", "Remove")`. The new alias
selects `WFCalendarEventContentItemTitle` directly. The existing upstream
declaration and every existing action, including `run`, remain unchanged.

## Use

Copy `title_setters.cherri` beside a caller and include it explicitly. After an
earlier action has produced a Calendar Event in `event`, edit that output:

```cherri
#include './title_setters.cherri'

const edited = pureSetEventTitle(event, "Meeting")
```

Pass an actual Calendar Event or Reminder as the first argument in a real
workflow. Pure's `variable` type does not prove the runtime content type. Text
placeholders in the committed acceptance fixture are only compile controls and
must not be executed as Calendar or Reminder inputs.

Run Original Cherri from the caller's directory; its local includes resolve
against the working directory. For the committed synthetic acceptance fixture:

```sh
cd tools/pure-pack-setters/fixtures
/path/to/original/cherri acceptance.cherri --no-ansi --skip-sign
python3 ../verify_title_setters.py acceptance_unsigned.shortcut
```

Treat a nonzero verifier exit as unsupported and stop before importing or
signing that output. The verifier reads and hashes one byte snapshot. It never
rewrites a plist, invokes a compiler or signer, or publishes an artifact. Its
receipt applies to the reported SHA256, not to a path that another process may
later change. The independent Pure CLI installation and frozen Apple Actions
Pack 0.1.1 are not replaced or automatically augmented by this opt-in module.

`"Remove"` and `""` are ordinary titles, with `Mode = "Set"` in both cases.
There is no hidden mode or property dispatch. A title may also be a constant
action output or interpolated text. The original serializer emits the native
`WFTextTokenString` envelope for these values, including correct UTF-16 offsets
after emoji and Hebrew text. Output references retain the UUID assigned by the
original compiler; two calls do not share a fixed UUID.

## Evidence and boundaries

`manifest.json` pins the unchanged Pure source and binary, module bytes, four
existing native probe files and every retained original evidence member. The
native sources are `docs/apple-runtime/macos-27/parameter-encodings.json`,
`encoding-table.json`, `encoding-roundtrips.json` and
`apple-runtime-snapshot.json` at the recorded repository commit. They establish
the native action identifiers, parameter keys, text/variable state classes and
accepted wire forms. `ValueLabel = true` is native metadata for the Calendar
setter; the Reminder profile does not add that undocumented key.

The verifier accepts only these two Title/Set profiles. It checks exact parameter
keys and types, input attachment envelopes, token-string ranges in UTF-16 code
units, unique producer UUIDs, earlier references and matching output names.
Action-output references require an explicit matching `CustomOutputName`; this
is a conservative restriction for compiler-created producers, not a native
Apple requirement. Direct Shortcut Input is unsupported: Original Pure emits
an additional `VariableName` field that the retained native probe does not
establish. Its real compiled output is retained and rejected. Mutable named
variables, aggrandizements and unsupported parameter shapes also fail
closed. Other action parameters in the same workflow receive no validation
credit. The reported total action count includes every actual action.

The retained real Pure output has 13 actions: three Text producers and ten
title setters covering literal `Remove`, empty text, dynamic text, Hebrew/emoji
interpolation and chaining from each setter's earlier output. All parameter
values, types, references and action order are checked by an independent full
graph oracle using the retained native probe forms. The first include attempt
used the wrong working directory and failed before compilation; its original
receipt is retained, and the corrected invocation used unchanged source bytes.
Additional actual Pure invocations rejected an extra mode argument, a dictionary
title and the unsupported `startStopwatch()` AppIntent call before producing an
artifact. The Shortcut Input control compiled but failed the native-shape gate;
it is retained as unsupported, not counted as a successful source route.

These are native metadata/probe and Pure compilation results. No Calendar or
Reminder mutation, Shortcuts runtime execution, external signing or physical
iPadOS acceptance has occurred. The unsupported dispositions remain explicit:

| Original task group | This module's scope |
| --- | --- |
| `run` | Already upstream; untouched |
| `editEvent`, `editReminder` | Title/Set only through the two new aliases |
| Twelve AppIntent actions | Not declared; descriptor emission remains unsupported |
| General setters, Remove and other properties | Not supplied by this module |

The existing fifteen-action task remains open. This extension does not claim
full Pure/P10 parity, a new OS availability matrix, or completion of the complex
predicate pack. Never substitute a fabricated AppIntentDescriptor, a static
UUID or a guessed Apple identifier for an unsupported action.

## Focused verification

```sh
python3 -m unittest discover -s tools/pure-pack-setters -p 'test_title_setters.py' -v
```

The tests consume the actual retained unsigned outputs and original native
probe files. They do not rebuild Pure, repeat the compiler suite or run Apple
actions. Causal corruptions exercise wrong keys/modes, mistyped values, damaged
UTF-16 ranges, duplicate/future UUID references and fabricated output names.
