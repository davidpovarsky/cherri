# Native triggers: iOS 27.2 / macOS 27.0 discovery and scoped compiler implementation

Asana: 1220997629973240 (P0); parent 1220635996500993.
## Source qualification — 2026-12-01

This qualification applies to compiler source
`e346c3a1ad9fe8d8f831b922cd89a96142e9b983` (tree
`a9e37d689ae70c7d1ae8a9e375d8434086368b0d`). The dated checkpoints below
retain their original sources, observations and failures.

The [shared registry](../../../internal/language/schema/trigger_native.go)
exposes **28 named families: 25 typed parameter configurations and three
on-device placeholders**. The [generated trigger reference](../../language-v2/triggers-reference.md)
describes syntax and native keys; its choices and matching iOS/macOS columns
are not an availability or runtime matrix. Discovery of 28 nonempty definitions
on both OS versions does not prove that every family can be configured, enabled
or executed on either platform.

The [shared input registry](../../../internal/language/schema/trigger_inputs.go)
and [compiler input integration](../../../native_trigger_input.go) implement
native `TriggerOutput` references for nine witnessed input families: app,
display, screenshot, notification, email, message, wallet, file and diskMount.
`TriggerIdentifier` identifies the family, not an individual automation UUID.
Notification `Associated Content` authoring is implemented. These are source
capabilities; the input still requires the matching actual automation context.
Ordinary manual execution does not supply event input or verify AppEntity
delivery.

Two authoring qualifications apply even when a family appears in the reference:

- **Wi-Fi:** `both` is retained for bare compatibility with the original Legacy
  surface. It is not a witnessed combined native Wi-Fi configuration. The
  [shared codec](../../../internal/language/schema/trigger_fields.go) rejects
  `both` whenever `networks` or `runAfterInterruption` is supplied, including
  `runAfterInterruption: false`. Use separate `joined` and `disconnected`
  declarations for configured networks or interruption policy.
- **Local resources:** `file`, `folder` and `diskMount` require
  `configureOnDevice: true`. Their declarations remain unconfigured
  placeholders until the resource is selected and access authorized through
  ordinary Apple Shortcuts UI on the applicable device. They do not provide
  portable permissions, fabricated security-scoped bookmarks or complete
  natural authoring of a configured resource.

The retained all-28 Legacy/V2 natural/hybrid test passed on component
`884de3b` over G (`4f1d28e7`); its eight recorded source/dependency hashes
match e346. It was not rerun against the whole e346 tree. Exact e346 separately
passed the bounded location integration checks. Keep **Source verified,
Compiled, Signed, Imported, Executed, Native runtime verified and Physical
device verified** as separate evidence tiers.

**No automatic-trigger family has qualifying exact-e346 native execution
evidence in the reconciled set.** Four e346 macOS named-call cases returned
their exact outputs after ordinary permission; the original two caller
failures remain retained. Those calls provide no automatic-event, iOS or
physical-device credit. Fresh Notebook producers, app-open/app-close events,
notification input/output and normal local-resource enrollment remain native
gates. Required physical iPad acceptance remains `BLOCKED_DEVICE` when the
device is unavailable; this does not assert iPad applicability for every family.

### Historical qualification and event evidence

The [2026-11-30 preview](../../language-v2/native-trigger-preview-qualification-20261130.md)
labels its CEC7 successor checkpoint current relative to that day's source
`cec7e9d597bae4291cdbb2f02e3ab89c00979eb0`. It is historical relative to
e346. Its raw505/C0/C1/C2/C3 results retain their original source qualification;
catalogue or component results confer no automatic-trigger execution credit
and do not qualify a later frozen release source.

The retained [trigger task](https://app.asana.com/0/0/1220997629973240)
reports separate historical notification observations on
`ed1c242afe3c9150ae667d85297c7df1eac6cd9d`:

| Historical observation | Reported result | Preserved limit |
|---|---|---|
| Legacy fixture `a021`, iOS 27.2 Simulator | Actual trigger → BackgroundShortcutRunner → receiver; exact 781-byte AppEntity PNG; full 90-second observer with XCTest exit 0 and normal OFF cleanup | Original causal packet was not acquired in the reconciliation; this is an attributed historical result, not exact-e346 runtime qualification. |
| V2 fixture `1960`, iOS Simulator | Separate 17-check causal intake reported PASS with the exact PNG | Original import failure and event XCTest exit 65 remain FAIL. This does not establish a passing full import/event harness. |

The reconciliation retained the task snapshot and fixture preparation manifests,
not the missing original causal packets. Stronger independent reuse requires
those packets and their original intake receipts. Signing, a preview, an
object export or a synthetic event receiver is insufficient evidence that an
automatic trigger fired.

Evidence custody: the retained private handoff
`evidence/trigger28-evidence-reconciliation-01` contains the 28-row
`trigger28-matrix.json` (SHA256
`2cfea20b10ebe214c8c0a4882a32ac70fd4b0da3c10d2ec4816661f6a5163923`)
and `manifest.json` (SHA256
`cfce496874ae4c0d63009490e98c6e50ac46abac8e693ce5cfa3aa126ecc84c4`).
Its pinned task snapshot is
`c1497356abf4d2ec9723d504249100c7c932eca5fd03f5841efd967bb96505d6`.
This documentation correction performs no new compiler, catalogue or native run.

## Historical discovery and 14-family checkpoint — 2026-11-29

Recorded by `410b412dd90b992c525d12de4734856b52ef0241` on base
`ab430222f5f66e43c51faa4b2a3a16da630e56ed`. The next four subsections
describe this initial checkpoint, not current e346 coverage.

### Evidence and limits

Read-only WorkflowKit introspection on Scaleway Mac (macOS 27.0 26A428) and an already-booted iOS 27.2 simulator (24B8117) identified 28 registry entries with nonempty parameter definitions on each platform. This is not a proof that all 28 can be created or executed on both platforms. Abstract/obsolete candidates with empty definitions are excluded. The probe is development evidence only; no compiler or shipping app links private frameworks. It does not read a user's shortcuts database.

- native-discovery.json: actual parameter names, classes, enum values and defaults from both platforms. Time of day and location have different date parameter representations. File, folder and disk mount have legacy parameter surfaces; their payloads are not inferred. The time-of-day export probes encountered NSData that the JSON witness could not encode; those errors are retained, not reported as passing.
- notebook-native-witness.json: five app/notification synthetic configuration probes against installed Notebook Hebrew 1.5.0 (2026112904), all five exportWithError calls returned success on iOS 27.2. Apple added display metadata for the installed Notebook app. A single app uses a BundleIdentifier dictionary; multiple apps use an array. The earlier synthetic uninstalled app samples and macOS authorization-denied errors are retained in the discovery report.
- Apple's notification trigger declares WFNotificationContentItem. At this discovery checkpoint, Associated Content resolution, event routing, signed installation, enablement and actual on-device execution had not been verified. Native export success is not proof of those operations; later attributed event observations are qualified above.

### Unified compiler path

Both Legacy and V2 new trigger paths use the common schema parameter encoder in internal/language/schema/trigger_native.go; Legacy migration shares its JSON argument decoder. Seven existing families preserve the previously tested M05 wire behavior. Seven additional named families compile: app, notification, airplaneMode, lowPowerMode, carPlay, keyboard, sleep. Discovery-only entries remain rejected in named authoring until their native payload semantics are tested. Unknown parameters, duplicates, invalid events and invalid/missing app identifiers fail closed. V2 formatting preserves literal trigger configuration.

V2:

```cherri
shortcut "Notebook trigger specimen" {
    trigger app(event: .closed, apps: ["com.apple.mobilenotes"])
    trigger app(event: .opened, apps: ["com.davidpovarsky.NotebookHebrew"])
    trigger notification(apps: ["com.davidpovarsky.NotebookHebrew"])
}
quicklook("Synthetic only")
```

Legacy (one directive per line):

```cherri
#trigger app {"event":"closed","apps":["com.apple.mobilenotes"]}
#trigger app {"event":"opened","apps":"com.davidpovarsky.NotebookHebrew"}
#trigger notification {"apps":"com.davidpovarsky.NotebookHebrew"}
text("Synthetic only")
```

These specimens describe metadata, not an installed Notebook sync shortcut. The app triggers and notification trigger can be placed in separate shortcuts as appropriate. No auto-enabling or permission bypass is attempted.

### Focused tests

Go 1.24.13, Linux arm64, offline existing module/build caches:
```sh
go test -count=1 -timeout=130s -run '^(TestNativeExtendedTriggerAcceptance|TestNativeExtendedTriggerNegativeAndMultiApp|TestNativeTriggerDiscoveryCoverage|TestNativeTriggerCaseFold|TestMETA003_Triggers|TestP15RP32SevenTriggerMigrationAndNativeRoundTrip)$' -v .
```

All six named groups PASS (10.406s). The import oracle tests exact XML/binary hybrid and lossless round trips in both dialects, including a synthetic inventory with all 28 identifiers, as structural preservation only. Existing seven-family regression PASS. The focused tests are not the project's full 179-gate integration. First compiler test attempt was blocked by missing dependencies in the default module cache; rerun used the existing pinned offline cache.

### Remaining gates

14 of 28 families are named-authorable; 14 are inventory-only: alarm, arrive, leave, email, message, nfc, focus, soundRecognition, timeOfDay, wallet, workout, file, folder, diskMount. Rich picker codecs and notification conditions, target availability, enablement and input binding remain open. The seven old families are not newly certified for every native parameter. The existing lossless importer preserves arbitrary trigger metadata, not a named authoring/runtime guarantee.

Integrate through the primary Cherri branch owner after the outstanding native, full-suite, cross-platform, mobile/consumer, and release gates. No package publication, live deployment, signed shortcut distribution or change to Notebook automation in this branch.

## All-28 named-syntax checkpoint — 2026-11-29

Commit `e4ce15686b78ff60f637de52453898f31162cb59` added 14 additional
named families to the same registry after the initial checkpoint. 25 of the 28 now have typed parameter
authoring; file, folder and diskMount have explicit configureOnDevice
declarations. Local security-scoped bookmarks and legacy trigger state live
in the Apple database, so the compiler does not fabricate portable resource
bindings. These three declarations are deliberately unconfigured; resource
selection and device authorization are still required.

Examples (V2, inside a shortcut header):
```cherri
trigger alarm(event: .stopped, alarms: {alarmID:"10000000-0000-4000-8000-000000000001", cachedDescription:"Synthetic", isSleepAlarm:false})
trigger arrive(location: {name:"Synthetic", latitude:0, longitude:0})
trigger leave(location: {name:"Synthetic", latitude:0, longitude:0}, start:"08:30", end:"17:00")
trigger email(senders:["test@example.invalid"], subject:"Synthetic")
trigger message(senders:["+12025550100"], contains:"Synthetic")
trigger nfc(tag:{identifier:"synthetic-test", name:"Synthetic"})
trigger focus(event:.both, mode:{identifier:"synthetic-test",name:"Synthetic"})
trigger soundRecognition(sounds:["dog","doorbell"])
trigger timeOfDay(event:.time, time:"08:30", recurrence:{frequency:3,interval:1})
trigger wallet(merchantTypes:[1])
trigger workout(event:.both, types:[13,37])
trigger file(configureOnDevice:true)
trigger folder(configureOnDevice:true)
trigger diskMount(configureOnDevice:true)
```
Legacy uses the same aliases and equivalent literal JSON arguments after
the #trigger family directive. Migration preserves the literal types.
The schema shares the field codecs, contact envelopes, one/many selection
shape, coordinate/clock range checks, recurrence frequency/interval, and
per-trigger minimum client version 5114 for date components. No runtime
action is generated for trigger configuration. Complex imported native
predicate rows and recurrence/picker representations outside the verified
authoring subset remain available through the existing exact native.workflow
path; no guessed codecs are advertised. The older seven authored families
retain their M05 compatibility and are not newly certified for every parameter.
Native evidence is iOS 27.2; platform-specific availability and macOS date
variants are not an execution guarantee.

Evidence:
- parameter-witness.json: native synthetic picker, NFC/focus, sound and time samples.
- location-contact-witness.json: Apple-generated location and contact-field values.
- extra-witness.json: deterministic coordinate date, email account, recurrence,
  and empty notification predicate shape.
- compiled-remaining-witness.json: actual compiled 14-row synthetic shortcut
  loaded into WFNewTrigger and exported on iOS 27.2 (24B8117): 14/14 returned
  successfully, every authored parameter key retained, every identifier,
  UUID and minimum version retained. Resource placeholders have no bindings.
- remaining-test.log: eight named focused Go test groups, 20.121s,
  PASS; Legacy, V2, migration, formatting, positive and negative tests,
  exact binary/XML hybrid/lossless round trips; original seven-family M05
  regression. First attempt caught contextual keyword contains in a trigger
  label, fixed in the parser and rerun.
- unsigned fixture SHA256 d944227f3be4f17f3a0bc1bae90fd4afa0b0c6b819572b5e5f397cb1d6ee011d.
- native macOS shortcuts sign failed with explicit iCloud sign-in requirement.
  No signed install, physical trigger firing, associated notification content,
  or complete project release gate is inferred from native export success.

The 28 family registry/authoring coverage is complete at the named compiler
surface. Advanced native fields, physical/device-dependent behavior and
consumer/integration release gates are tracked separately and remain open.

## Advanced typed-authoring checkpoint — 2026-11-29

Source: `54131fde571b3b9b9e03860fb5b18add80a74ede`.

The old seven V2 trigger families now use the same schema encoder as the
21 extensions. Legacy original shorthand is retained for compatibility;
all 28 families also accept the explicit named JSON argument directive.
New field codecs cover Wi-Fi network selections/interruption, Bluetooth
UUID selections, battery comparison, screenshot location lists, and the
subject-specific condition tables of notification, message and email.
Named source is not a plist pass-through. For example:

```cherri
trigger notification(apps:["com.davidpovarsky.NotebookHebrew"], conditions:{
    match:"all", rows:[{field:"title",value:"Synthetic"},{field:"body",value:"body"}]
})
trigger wifi(event:.joined,networks:["Synthetic A","Synthetic B"],runAfterInterruption:true)
trigger bluetooth(event:.both,devices:["10000000-0000-4000-8000-000000000001"])
trigger battery(level:65,comparison:"rises_above")
trigger timeOfDay(time:"08:30",recurrence:{
    frequency:4,interval:2,weekdays:["mon","fri"],end:{count:5}
})
```

Recurrence also has typed months, weekday ordinals, days of month/year,
weeks, hours/minutes/seconds, positions, end date/count, matching and
repeated-time policies, and authored calendar/timezone settings. Foundation
and native LinkMetadata recurrence bridge probes established the field
encodings. Native compound condition probes demonstrate both logical
prefixes and all 9 exposed notification/email/message subject definitions.
The native probe rejects a configured Wi-Fi 'both' variant (use separate
joined/disconnected triggers); legacy bare syntax remains compatible.
The existing import lossless mechanism remains independent; it is not
used to author these new typed parameters.

Verification: eight earlier focused groups PASS 13.516s, and two new
advanced groups PASS 4.281s including both dialects, migration, typed
wire comparisons, exact XML/binary hybrid/lossless roundtrips and negative
controls. The final combined advanced fixture SHA256 is
3a66523f6994bd3420e6d95b04cf695b4e4bc0b08c15de1ab3c55dd6a2d89003.
Advanced native individual parameter witnesses: advanced-witness.json
and tools/shortcut-runtime/trigger_advanced_probe.m.
The combined advanced fixture has not been revalidated end-to-end in
Apple WorkflowKit; the attempted validator invocation was blocked before
execution. Calendar variants and full advanced recurrence runtime remain
unverified.

Signing: the previous 14-row compiler fixture (e4ce1568) was signed using
the existing project's exact-file HubSign path (Shortcuty Sign), AEA1
23797 bytes, SHA256 f41ce57f6f660c09dfaae35b89370abfac513ed971d012863235de4d007be4b0.
The signed file opened the authentic Add Shortcut import preview on the
Notebook iOS 27.2 test simulator. It was not confirmed/added, nor were any
automations activated. The manifest is included. A new signed artifact
for this revision is a separate gate.

At this advanced checkpoint, device-local file/folder/disk resource binding,
platform-specific Mac parameters, enablement/confirmation policy, authored
trigger-input integration, confirmed signed import, native runtime and full
project/consumer integration remained open. The then-unintegrated
`TriggerOutput` / `TriggerIdentifier` witness was subsequently implemented
for the nine input families qualified above; that source work does not close
the remaining actual-event or device gates. Focused compiler tests do not
establish complete project closure.

Advanced revision signing gate: exact-file HubSign / Shortcuty Sign
returned a 24057-byte AEA1 artifact for compiler revision 54131fde,
unsigned SHA256 3a66523f6994bd3420e6d95b04cf695b4e4bc0b08c15de1ab3c55dd6a2d89003,
signed SHA256 63b0607a6cada13a0e3adffc548eba635a6625f0bacc9b61686619b8e2f4c76f.
See advanced-signing-manifest.json. This proves the remote signing
service produced an AEA1 artifact, not confirmed device installation.
