# Native triggers: iOS 27.2 / macOS 27.0 discovery and scoped compiler implementation

Asana: 1220997629973240 (P0); parent 1220635996500993.
Base: ab430222f5f66e43c51faa4b2a3a16da630e56ed.

## Evidence and limits

Read-only WorkflowKit introspection on Scaleway Mac (macOS 27.0 26A428) and an already-booted iOS 27.2 simulator (24B8117) identified 28 registry entries with nonempty parameter definitions on each platform. This is not a proof that all 28 can be created or executed on both platforms. Abstract/obsolete candidates with empty definitions are excluded. The probe is development evidence only; no compiler or shipping app links private frameworks. It does not read a user's shortcuts database.

- native-discovery.json: actual parameter names, classes, enum values and defaults from both platforms. Time of day and location have different date parameter representations. File, folder and disk mount have legacy parameter surfaces; their payloads are not inferred. The time-of-day export probes encountered NSData that the JSON witness could not encode; those errors are retained, not reported as passing.
- notebook-native-witness.json: five app/notification synthetic configuration probes against installed Notebook Hebrew 1.5.0 (2026112904), all five exportWithError calls returned success on iOS 27.2. Apple added display metadata for the installed Notebook app. A single app uses a BundleIdentifier dictionary; multiple apps use an array. The earlier synthetic uninstalled app samples and macOS authorization-denied errors are retained in the discovery report.
- Apple's notification trigger declares WFNotificationContentItem. Associated Content resolution, event routing, signed installation, enablement and actual on-device execution have not been verified. Native export success is not proof of those operations.

## Unified compiler path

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

## Focused tests

Go 1.24.13, Linux arm64, offline existing module/build caches:
```sh
go test -count=1 -timeout=130s -run '^(TestNativeExtendedTriggerAcceptance|TestNativeExtendedTriggerNegativeAndMultiApp|TestNativeTriggerDiscoveryCoverage|TestNativeTriggerCaseFold|TestMETA003_Triggers|TestP15RP32SevenTriggerMigrationAndNativeRoundTrip)$' -v .
```

All six named groups PASS (10.406s). The import oracle tests exact XML/binary hybrid and lossless round trips in both dialects, including a synthetic inventory with all 28 identifiers, as structural preservation only. Existing seven-family regression PASS. The focused tests are not the project's full 179-gate integration. First compiler test attempt was blocked by missing dependencies in the default module cache; rerun used the existing pinned offline cache.

## Remaining gates

14 of 28 families are named-authorable; 14 are inventory-only: alarm, arrive, leave, email, message, nfc, focus, soundRecognition, timeOfDay, wallet, workout, file, folder, diskMount. Rich picker codecs and notification conditions, target availability, enablement and input binding remain open. The seven old families are not newly certified for every native parameter. The existing lossless importer preserves arbitrary trigger metadata, not a named authoring/runtime guarantee.

Integrate through the primary Cherri branch owner after the outstanding native, full-suite, cross-platform, mobile/consumer, and release gates. No package publication, live deployment, signed shortcut distribution or change to Notebook automation in this branch.

## Follow-up: all 28 families have named syntax

The initial checkpoint above is historical. The follow-up adds 14 additional
named families to the same registry. 25 of the 28 now have typed parameter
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

## Advanced typed authoring follow-up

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

Remaining: device-local file/folder/disk resource binding, platform-specific
Mac parameters, enablement/confirmation policy (not portable parameter
state), trigger-input variable integration (native TriggerOutput /
TriggerIdentifier witness established but no authored compiler integration),
confirmed signed import, native runtime and full project/consumer integration.
Do not claim complete project closure from focused compiler tests.

Advanced revision signing gate: exact-file HubSign / Shortcuty Sign
returned a 24057-byte AEA1 artifact for compiler revision 54131fde,
unsigned SHA256 3a66523f6994bd3420e6d95b04cf695b4e4bc0b08c15de1ab3c55dd6a2d89003,
signed SHA256 63b0607a6cada13a0e3adffc548eba635a6625f0bacc9b61686619b8e2f4c76f.
See advanced-signing-manifest.json. This proves the remote signing
service produced an AEA1 artifact, not confirmed device installation.
