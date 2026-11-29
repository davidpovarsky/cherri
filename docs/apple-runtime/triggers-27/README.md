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
