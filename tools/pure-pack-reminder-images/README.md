# Pure Reminder Images extension

This opt-in module adds pureSetReminderImages(reminder, images) through the
original Pure action DSL. Both arguments use the original variable attachment
encoder. The companion validator checks the resulting Images setter and its
references; it never repairs or rewrites a Shortcut.

**Focused result: 11 original-artifact methods passed, with no failures, errors
or skips.** The corrected seven-fixture batch produced the expected compiler
exits. An artifact-only continuation checked those same four original unsigned
files without another compiler invocation. Both earlier failed attempts remain
retained, as described below and in qualification.json.

## Native contract and scope

The retained native records identify is.workflow.actions.setters.reminders
and WFReminderContentItemImages as a WFVariablePickerParameter using
WFVariableParameterState. The same state is used for WFInput.
The original state probe accepts an ActionOutput attachment without changing
its structure. Scalar strings, numbers, Booleans, token strings and wrapped
subjects were rejected by that probe.

Images is the original property case **id**, read from the native Reminder
property enumeration. It also appears in the frozen Pack's setter enum. It is
not inferred from a display label or the spelling of the parameter key.
The module fixes WFContentItemPropertyName to Images and Mode to Set.
The Reminder parameter record has no ValueLabel, so the module emits none.

The two arguments must refer to earlier named action outputs with unique UUIDs
and matching nonempty output names. Output names themselves need not be globally
unique. This is the extension's bounded authoring contract; it is narrower than
the full variable forms accepted by Apple. Literal values, nil, ShortcutInput,
mutable-variable envelopes, extra fields and unproven aggrandizements fail the
companion gate.

The validator does not inspect image bytes, check the runtime type of a Reminder,
or determine whether an output actually contains images. The original
selectPhotos(false/true) declarations and native Boolean parameters are
exercised as producer wire controls, with no Photos picker execution. The
compiled acceptance fixture labels its Reminder targets as synthetic text
placeholders and must not be treated as a usable native Reminder workflow.

## Include and validate

Include reminder_images_setter.cherri from your own source, using a path relative
to the entry file. Supply named outputs from prior actions:

    #include 'path/to/reminder_images_setter.cherri'
    #include 'actions/photos'
    const images = selectPhotos(true)
    const edited = pureSetReminderImages(reminder, images)

This is a call-site fragment: reminder must already be a named action output
that provides the intended Reminder at runtime. The two native content types are
not established by this fragment or by the wire validator.

Compile with the unchanged original Pure compiler, then validate the unsigned
file before using it:

    cherri path/to/source.cherri --no-ansi --skip-sign
    python3 -I -B tools/pure-pack-reminder-images/verify_reminder_images.py path/to/source_unsigned.shortcut

The module and tools/pure-pack-setters/verify_title_setters.py must retain their
sibling layout. The latter is the pinned existing reference implementation; it
is not copied into this component. The gate reads the full document, builds one
producer map and checks every Reminder setter in it against the Images-only
contract. It preserves ordinary actions, including original Nothing with an
omitted parameter dictionary. Present invalid maps and missing setter maps fail.
Other action parameter semantics are explicitly unverified.

## Package and consumer boundary

This standalone include module is not installed and is not yet included in the
closed 30-module, 16-profile composed package. The closed consumer pins the exact
70-file release and will reject an unrecognized Images property.

The existing registry already supports the profiles manifest representation
and attachment value adapter. A subsequent, separately qualified additive
release may pin this component and update package/consumer release locks.
No existing component, integration, consumer, service or launcher is changed
here. Do not label this component alone as a 31-module or 17-profile installation.

## Bounded qualification and retained failures

The corrected batch executed seven fixture invocations: acceptance and the original producer
baseline; the original missing editReminder action; rejected string and
dictionary literals; and retained ShortcutInput/nil outputs that the wire gate
must reject. The actual compiler exits are 0/0/1/1/1/0/0.

The corrected batch used a new output directory. The chronology contains eight
actual compiler calls: the original parser failure plus seven new calls.
The artifact-only continuation ran the eleven methods for the first time;
it did not run the compiler. Both earlier failed qualification results remain.

The eleven focused methods used those same original artifacts. The complete
oracle compared every action, parameter and scalar type, the entire original
header, eight unique UUIDs and eight backward references. The acceptance graph
contains nine actions: two synthetic target producers, two original photo
selectors, four Images setters and original Nothing. Repeated and chained
setters are separate occurrences. Mutation controls cover key/dispatch changes,
unsupported value forms, reference corruption, Boolean types and omitted fields.

The qualifier uses the already proven original bcc0095754e2cc0baaeb4d93dae172b8153b4716
source build for Linux/amd64, binary a3a3a3a3e814f0e1b24761bf5e95e597b477bbeb274b1c29c415ad6e55be8f09.
It does not rebuild Pure or claim equivalence to the historical ARM64 producer.
Each compiler/test process is bounded by the existing owned-process helper;
the private admission wrapper drains the child without a competing timeout.
All source, producer, fixture copies, streams and failed outcomes are retained.

Native Reminder/Photos execution, signing, physical iPadOS, dynamic image content,
the remaining special actions and whole-project acceptance remain open.

### Original chronology

| Attempt | Actual work | Original outcome |
| --- | --- | --- |
| Initial qualification | One acceptance compiler invocation | Exit 1: the fixture explicitly included actions/basic, which original Pure prepends automatically. No artifact or named test method was produced; six cases were not started. |
| Corrected qualification | Seven compiler invocations | Exits 0/0/1/1/1/0/0. Four unsigned artifacts were retained. The artifact preflight then failed before the eleven methods because the old oracle expected the baseline false header flag for ShortcutInput. |
| Artifact continuation | Zero compiler invocations; eleven first-time methods against the same four files | 11 PASS, zero failures/errors/skips; original source and output bytes stayed unchanged. |

The first correction removed only the duplicate basic include from two fixtures.
The second corrected only the expected ShortcutInput header to the original
Boolean true and added an explicit immutable source snapshot for authenticating
the old compiler receipt. The original encoder sets this flag when ShortcutInput
is referenced. The module, wire gate, seven corrected fixtures and all eleven
method bodies stayed unchanged during the artifact continuation.

The compile receipt retains its original wireComparisonPassed: false because
compilation alone did not establish wire acceptance. The later artifact result
records its separate successful comparison. Eight actual compiler calls include
the first failed call; this is not eight successful compilations or a new native
execution.

## Source and evidence attribution

Implementation commit: acbd7c73aa11b37f47d6ed3331d086c7a51704bb. The canonical tree
readback matched all 8,948 leaves and all fourteen component bodies. This is owner
publication verification, separate from the independent original-output review.
The latter checked 402 conditions across 287 full-file reads without importing
or replaying the product, compiler or tests. Raw originals are retained outside
the public repository; the published qualification file is an authored summary.

The private original archive was read back byte-for-byte and durably saved. It
contains 158 original evidence files plus its inventory. Forty-four exact
Git-backed source copies are indexed by canonical source identity instead
of duplicated; all unique preimages, process receipts, streams, unsigned
outputs and full independent reviews are preserved. Archival custody and
canonical publication are owner verification, separate from the output peer.
