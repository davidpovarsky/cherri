# Opt-in Pure Boolean setters

This module adds three bounded `Set` aliases to original Pure's existing action
DSL. It extends the partial `editEvent` / `editReminder` coverage in Asana
`1220107249344724`; it does not complete the fifteen-action task.

| Callable | Native property | Native value key |
| --- | --- | --- |
| `pureSetEventAllDay(event, enabled)` | `Is All Day` | `WFCalendarEventContentItemIsAllDay` |
| `pureSetReminderCompleted(reminder, completed)` | `Is Completed` | `WFReminderContentItemIsCompleted` |
| `pureSetReminderFlagged(reminder, flagged)` | `Is Flagged` | `WFReminderContentItemIsFlagged` |

```cherri
#include 'tools/pure-pack-switches/switch_setters.cherri'
// event and reminder must come from the caller's actual earlier native actions.
const changedEvent = pureSetEventAllDay(event, false)
const changedReminder = pureSetReminderCompleted(reminder, true)
const flaggedReminder = pureSetReminderFlagged(changedReminder, false)
```

The module contains no runtime engine. The unchanged original Pure binary
compiles it directly. Every value is a required `bool` parameter; the property
and `Mode = Set` are fixed. False must remain an actual Boolean value instead of
being omitted, converted to a number, or dispatched as a removal operation.
Calendar retains the observed `ValueLabel = true` default. Reminders omits that
field because it is absent in the retained native metadata.

## Evidence and limits

The source-bound manifest identifies four existing macOS 27 native probe files.
They associate all three keys with `WFSwitchParameter` and
`WFBooleanSubstitutableState`. Native Boolean and ActionOutput attachment forms
roundtrip. String states change during serialization and token strings are
rejected. Numeric states also roundtrip in those probes, but are deliberately
outside this Boolean-only authoring profile; `1` is not treated as `true`.
The native Boolean probe contains a true value. Compiling both authored values
does not constitute execution of either value in Calendar or Reminders.

The original Pure calendar module includes `Is All Day` in its property enum,
but its generic setter binds a **text** value to the Start Date key for every
property. The frozen Pack calendar module supplies Reminder property enums but
does not supply these setter callables. The new aliases leave both sources and
their existing behavior unchanged. The manifest records exact original source
hashes, and qualification retains a separate original-setter baseline.

No minimum OS version, iOS availability, requiredness beyond this module's own
contract, or native action runtime result is inferred from metadata. There is
no signing, release or physical iPadOS acceptance claim.

## Read-only wire gate

```sh
python3 -B tools/pure-pack-switches/verify_switch_setters.py path/to/unsigned.shortcut
```

The gate reads bytes once and reports their digest, actual action count and
checked action indices. It never rewrites an artifact. It requires exact
property/key/mode shapes, real Boolean literals or the observed native
ActionOutput attachment form, unique UUIDs, and references to earlier named
producers. The unchanged Title component supplies UUID, attachment and
reference validation; its exact hash is checked before loading it.

Matching `CustomOutputName` is a conservative authoring restriction, not an
Apple requirement: native output labels may exist without that field. Global,
mutable, aggrandized, forward, external or unproven references fail closed.
Shortcut Input remains outside this bounded profile because original Pure's
additional `VariableName` has not been established by the retained probe.

This verifier checks these three setter profiles only. A different property of
the same native setter identifier, including a mixed Title or Notes workflow,
is rejected rather than implicitly declared verified. Other action parameters
are explicitly reported as unverified; their presence is still counted.

## Focused qualification

`test_switch_setters.py` contains ten component methods. With `--originals`, it
also reads the retained output of `run_original_pure.py` and compares the whole
19-action graph, every parameter and type, exact producer links and the original
baseline header. The independent oracle uses native probe envelopes and authored
expected values; it does not derive expectations from the module or wire gate.

The positive fixture contains two synthetic Text placeholders, two Boolean
constants (represented by original Pure's own Number actions), and five calls
to each alias: literal true/false, references to both constants, and a chained
input. These are compile-only placeholders and must never be run as Calendar
or Reminder objects. Three deliberate source failures exercise string, number
and extra-mode inputs. Original-setter wrong-key output and Shortcut Input are
retained as separate unsupported wire controls.

The runner imports the unchanged, pinned Notes runner custody primitives. It
requires the existing ARM64 UID1002 route, clean ordinary original Git source,
the original binary digest, unchanged protected installation files and no
competing Pure process. It writes only a fresh output directory, preserves
partial streams on timeout and records postflight read failures. No compiler
build, shared Go cache, existing installation change or external signing is
performed. The six-invocation batch is retained separately from the complete wire comparison;
command exit alone is never wire proof.

```sh
python3 -B tools/pure-pack-switches/test_switch_setters.py
python3 -B tools/pure-pack-switches/run_original_pure.py \
  --installation /path/to/existing/pure-upstream --output /path/to/existing/pure-upstream/outputs/new-run
python3 -B tools/pure-pack-switches/test_switch_setters.py --originals /path/to/existing/pure-upstream/outputs/new-run
```

### Actual result

On 2026-12-04 at 11:51:08 UTC, one bounded batch used the unchanged original
ARM64 binary `f1f4396d` and clean source `bcc0095`. All six invocations returned
the expected results, without timeouts:

| Fixture | Original compiler exit | Wire result |
| --- | --- | --- |
| Three aliases, five calls each | 0 | Complete 19-action graph passes |
| Original `editEvent` Boolean-as-text baseline | 0 | Wrong StartDate key rejected |
| String instead of Boolean | 1 | Original compiler rejects input |
| Number instead of Boolean | 1 | Original compiler rejects input |
| Extra mode argument | 1 | Original compiler rejects input |
| Shortcut Input | 0 | Unproven additional reference field rejected |

The comparison checks every parameter and type across all 19 actions, including
the four producer actions, all 15 setter calls, the original baseline header,
unique per-call UUIDs and exact earlier-producer references. Literal `false`
remains a Boolean. Original Pure's Boolean constant actions retain their own
`"1"` / `"0"` representation; references are not rewritten or evaluated.

All ten component methods passed against those actual artifacts, with zero
failures, errors or skips. The same ten methods also passed once earlier on
synthetic controls; these are ten distinct methods, not twenty. The 18 content
inputs and 24 original output files remained exact throughout the artifact
comparison. All 43 protected installed files, the original source, binary and
shared runner were unchanged by the compile batch.

`qualification.json` records exact source, fixture, stream, artifact and receipt
hashes. Original compile receipt:
`00b211d85a8d3c2297821d19042f64fb204deec160dc5c8adaf4e80799ee2061`.
Original-artifact comparison receipt:
`c79676ddc62507c1a4fa5e3e3da409b1d61b318d6d9bb5f780e6ae9020f400ad`.
Raw logs and unsigned output remain in restricted project evidence custody;
only authored source, minimal synthetic fixtures and this summary metadata are
published. An initial Windows command-length refusal is retained separately;
it occurred before remote process creation and before any compiler invocation.
The successful transfer used identical source bytes in a compressed envelope.

This is partial wire-authoring coverage for the fifteen-action task. Native
Calendar/Reminders execution, physical iPadOS acceptance and the other missing
profiles remain unqualified. No compiler, Pack, existing module or installed
wrapper was changed.
