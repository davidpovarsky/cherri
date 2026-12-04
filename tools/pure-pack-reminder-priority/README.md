# Pure Reminder Priority: literal enum extension

This opt-in module supplies `pureSetReminderPriority(reminder, priority)` through
the original Pure Cherri action DSL and value encoder. It edits the observed
Reminder `Priority` field with the exact string IDs `High`, `Low`, `Medium`, and
`None`. The input and priority are required; the module adds no default.

**Qualification status: NOT_RUN.** Source metadata and the compiler contract
have been inspected. Original compiler calls and the focused artifact checks
are planned, not claimed as passed. See [qualification.json](qualification.json)
for the current component result.

## Use the real module

Keep this directory beside the unchanged `tools/pure-pack-setters` directory,
which provides its pinned reference validator. From a script in this directory:

```cherri
#include 'reminder_priority_setter.cherri'

// A real application supplies a named earlier action result containing a
// Reminder. The synthetic placeholder below is for compilation only.
const reminder = "public synthetic reminder"
const edited = pureSetReminderPriority(reminder, "High")
```

Compile using the original Pure executable and validate its exact output:

```sh
cherri example.cherri --no-ansi --skip-sign
python3 -I -B verify_reminder_priority.py example_unsigned.shortcut
```

The verifier reads the output and prints its SHA-256 and the checked action
indices. It never rewrites the script or output. Successful compilation alone
is insufficient: both commands must succeed. A script containing other Reminder
setter profiles is outside this standalone verifier's accepted scope. Its
unrelated actions remain present and counted, but their semantics are not
certified by this component.

The `pureReminderPriority` enum has a distinct name because frozen
AppleActionsPack0.1.1 already has a `reminderPriority` enum for
`addReminderAdvanced`. The frozen package has no `setters.reminders` edit action.
This module is a separate includable source component. It is **not installed,
indexed, or selected automatically by the frozen Pack141b9 wrapper or manifest**.
The previously delivered Title, Duration, URL, Location, Attachments, and My
Status modules have the same separate-component boundary. Additive package
integration requires its own ownership check and qualification; publication of
these modules does not establish package installation or end-to-end deployment.

## Native source contract

The retained native Toolkit registry contains
`is.workflow.actions.setters.reminders` at `tools[1984]`. Its parameter[4]
declares `WFReminderContentItemPriority` with `kind: "string"`, enum type, and
the following exact case IDs:

| Wire string | Evidence |
| --- | --- |
| `High` | Native enum case `id`, not inferred from its display title |
| `Low` | Native enum case `id`, not inferred from its display title |
| `Medium` | Native enum case `id`, not inferred from its display title |
| `None` | Native enum case `id`; remains a string under `Mode=Set` |

The Reminder property getter at `tools[1930].parameters[0].type.cases[16]`
independently names `Priority`. The native parameter probe agrees with the
snapshot: the priority is a `WFEnumerationParameter` backed by
`WFStringSubstitutableState`. The original state probe preserves a literal
string and its roundtrip probe rejects Boolean, number, and token-string forms.
These joins establish the bounded string encoding. They do not represent a new
execution of the Reminder setter in Apple Shortcuts.

The module fixes `WFContentItemPropertyName` to `Priority` and uses the observed
`Mode` default `Set`. There is no `ValueLabel` parameter in the native Reminder
setter records, so none is invented. `None` does not select a remove branch.
No minimum OS, future enum domain, numeric priority mapping, or alternate
capitalization is inferred.

The input is a native `WFTextTokenAttachment` containing an earlier
`ActionOutput`. Its UUID must identify one earlier producer, and its nonempty
output name must match that producer's name. Names need not be globally unique.
The existing pinned Title reference guard supplies that check. This is an
extension authoring restriction, not a claim that Apple requires custom output
names for every Reminder input. Chained setter outputs remain ordinary
backward references; repeated calls receive distinct identities.

## Unsupported forms fail closed

The original Pure source has no `editReminder` action. Its enum collector maps
the new enum parameter to the existing string type. Literal unknown strings and
incompatible numeric/Boolean arguments use its existing validation. The source
also shows that enum checks skip variable arguments and allow `nil` through
type checking. Under its original encoder a dynamic string becomes a token
string, and `nil` omits the parameter. The companion verifier rejects both for
this literal profile. The pending qualification retains their actual outcomes;
the original compiler will not be modified to impose a different rule.

Unknown or differently cased strings, extra whitespace, lookalike Unicode,
numeric or Boolean values, dynamic values, nil, global or mutable inputs,
aggrandizements, extra envelope keys, duplicate UUIDs, forward references,
missing or fabricated producer names, alternate dispatch modes, and extra
setter parameters fail this profile. Native dynamic enumeration capabilities
remain outside its scope; this does not declare those capabilities invalid in
Apple Shortcuts.

## Focused qualification

`run_original_pure.py` reuses the separately proven original source build at
`bcc0095754e2cc0baaeb4d93dae172b8153b4716`, with its pinned Linux amd64 binary,
original 112-source map, build receipt, and existing process helper. Explicit
paths are required. It creates a fresh output directory and invokes no compiler
build, service installation, external signature, Oracle route, or native action.

The eight planned fixture calls cover the accepted script, an unchanged
two-producer/header baseline, the missing original action, three invalid literal
types/values, a dynamic priority, and nil. Twelve distinct component methods
then consume the retained original acceptance bytes. Their independent oracle
compares all eight actions, six setters, exact parameter/scalar types, eight
unique UUIDs, six backward input links, and the complete original header.
It also checks the full unsupported dynamic and nil action graphs, original
diagnostics/artifact absence, mutation controls, and read-only CLI behavior.

All original outputs, stdout/stderr, failure statuses, source maps, and process
cleanup records are preserved. The compile-only receipt deliberately keeps
`wireComparisonPassed: false`; a separate original-artifact comparison must
earn the final component result. Synthetic mutation controls are not additional
compiler calls or native executions.

The source, existing Pack, and compiler remain unchanged outside this new
component and its later provenance metadata. Runtime Reminder types, edits to
real reminders, native Shortcuts execution, signing, physical iPadOS acceptance,
full Pack installation, and completion of all fifteen Go-only actions remain
unverified by this component.
