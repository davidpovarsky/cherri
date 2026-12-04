# Pure Reminder Priority: literal enum extension

This opt-in module supplies `pureSetReminderPriority(reminder, priority)` through
the original Pure Cherri action DSL and value encoder. It edits the observed
Reminder `Priority` field with the exact string IDs `High`, `Low`, `Medium`, and
`None`. The input and priority are required; the module adds no default.

**Qualification status: PASS for the bounded original-Pure component.** One
eight-call batch completed with the expected outcomes, and twelve distinct
original-artifact methods passed with no failures, errors, or skips. Independent
source and original-output reviews are closed. See
[qualification.json](qualification.json) for exact receipts and scope.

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
this literal profile. The actual qualification retained both emitted graphs:
the dynamic form fails with `E_PRIORITY_VALUE`, and the omitted nil field fails
with `E_SETTER_KEYS`. The original compiler remains unchanged.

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

The eight actual fixture calls covered the accepted script, an unchanged
two-producer/header baseline, the missing original action, three invalid literal
types/values, a dynamic priority, and nil. Twelve distinct component methods
then consumed the retained original acceptance bytes. Their independent oracle
compares all eight actions, six setters, exact parameter/scalar types, eight
unique UUIDs, six backward input links, and the complete original header.
It also checks the full unsupported dynamic and nil action graphs, original
diagnostics/artifact absence, mutation controls, and read-only CLI behavior.

All original outputs, stdout/stderr, failure statuses, source maps, and process
cleanup records are preserved. The compile-only receipt deliberately keeps
`wireComparisonPassed: false`; the separate original-artifact comparison
earned the final bounded component PASS. Synthetic mutation controls are not additional
compiler calls or native executions.

The source, existing Pack, and compiler remain unchanged outside this new
component and its later provenance metadata. Runtime Reminder types, edits to
real reminders, native Shortcuts execution, signing, physical iPadOS acceptance,
full Pack installation, and completion of all fifteen Go-only actions remain
unverified by this component.

## Delivered evidence

Canonical implementation: `8321d0ac2ae283145ddc332b90faec8b9fbf7b59`.
The one original-source Linux amd64 batch ran on 2026-12-04 from
19:31:04.925986 to 19:31:05.884028 UTC, including its original-artifact checks.

| Fixture | Original compiler exit | Bounded outcome |
| --- | ---: | --- |
| acceptance | 0 | Eight actions, six Priority setters; full typed graph and header match |
| original-baseline | 0 | Original two-producer baseline retained and compared |
| original-missing-action | 1 | Original `editReminder` remains undefined |
| reject-unknown-priority | 1 | Lowercase `high` is rejected by the original enum check |
| reject-number-priority | 1 | Numeric argument rejected by the original compiler |
| reject-boolean-priority | 1 | Boolean argument rejected by the original compiler |
| dynamic-priority | 0 | Original token-string output retained; component rejects it |
| nil-priority | 0 | Original omitted-key output retained; component rejects it |

These are four compiled artifacts and four expected compiler rejections. The
twelve unique methods are a separate original-artifact test invocation, not
twelve further compiler calls. The accepted graph preserves all eight UUIDs
and six backward input links. The independent output reviewer reconstructed all
four unsigned documents, including the unsupported dynamic/nil graphs, without
importing the candidate or replaying tests.

Final original result SHA-256:
`e8c13e5aa1dce2022c1f2fe9037d0c84998e4ee3d8fb17cd02721b117b25c45d`.
Source/driver peer: 394 checks, 169 files, SHA-256
`ed0cbb0d48300cbdb0b7dc0b09baf6c4c5f8fbbc08a6f4736279efea0fcd73aa`.
Original-output peer: 480 checks, 185 files, SHA-256
`32baa2ecc145e86cf0fb439392ef1554bb4f93b45a5d44ac391d298facd9cdec`.

The owner verified all 8,912 canonical tree leaves and 15 implementation bodies.
Private original evidence has 94 retained records plus an inventory, 95 archive
members in total, with all bytes and CRC read back. The 732,750-byte archive
SHA-256 is `50c5119a1f9b9b647f809a4d02733bed3521f733e1e9eaf38047d283d497177d`;
its later provider save succeeded. The earlier pending-save seal remains intact.
These Git and custody checks are owner verification, separate from the
independent source/output review. Raw outputs, logs and private identifiers are
not part of this public delivery.

Pre-execution authoring and review corrections are retained and distinguished
from the eight actual outcomes. They include the corrected native-state lookup,
the outer wrapper's failure return after a custody error, and precise UUID/name
wording. Earlier coordination write failures and a later read-only display error
are not counted as product failures or successful coordination writes. No
repeated compiler batch was needed.
