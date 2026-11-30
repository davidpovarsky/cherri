# Stage 1 native observations — 2026-11-30

These observations are from Apple's installed WorkflowKit and Shortcuts, using synthetic data. They are separate gates: native metadata and parameter restoration, signed import, editor rendering, and actual event execution.

## Native metadata and state gates

The iOS probe ran on a dedicated iPhone 17 simulator using iOS 27.2 (24B8117), compiled with the installed iPhoneSimulator 27.0 SDK. The macOS date probe ran on macOS 27.0 (26A428). No probe installs triggers, accesses personal content, changes authorization, or writes the Shortcuts database.

The shared compiler schema supplied the 28 family identifiers. Apple's WFTriggerInputVariable exposes non-nil content classes for exactly nine families: display, screenshot, app, notification, email, message, wallet, file, and diskMount. The remaining 19 have no witnessed native input class. The canonical reference uses Type=TriggerOutput and the native family identifier in TriggerIdentifier, rather than the automation instance UUID.

The notification property catalog contains Title, Subtitle, Body, App, Is Time Sensitive, Date, Sender, Recipients, and Associated Content. Apple's native property aggrandizement uses the exact PropertyName and Type=WFPropertyVariableAggrandizement. Associated Content has valueItemClass=WFContentItem and AllowsMultipleValues=1. It must preserve native content items and collections unless the authored code requests a conversion.

Six direct/inline state cases were constructed and restored by Apple's parameter classes: plain notification input, Associated Content, and Associated Content followed by text coercion. Every state restored to the same native serialization. The embedded variable after an astral emoji and a space uses UTF-16 range {3, 1}. This proves parameter restoration, not receipt of a notification event.

On macOS, WFArriveStartTime, WFArriveEndTime, WFLeaveStartTime, WFLeaveEndTime, and WFTime use WFDatePickerParameter and WFDateSubstitutableState. The serialized value is an NSDate directly, not a WFSerializationType/Value wrapper. The witness includes the actual native XML plist with date elements and a second native trigger restoration with equality=true. The synthetic 2001-01-01 08:30 UTC and 17:00 UTC anchors are serialization specimens; they do not establish local wall-clock firing behavior in another time zone.

Native default-state observation found enabled defaults true but actual unconfigured state false. No activation, notification, or confirmation toggles were authored by the probes. Native export returning WFProgramFunctionCallNode is an export witness, not event execution.

## Native Foundation fractional-date gate

A separate Foundation-only probe tested the actual plist wire format on macOS 27.0. The parser accepted whole-second UTC XML dates, but rejected fractional .125 and .123456789 timestamps and a +02:00 offset (NSCocoaErrorDomain 3840). Apple's own XML writer truncated an NSDate carrying .125 seconds; the subsequent native value was not equal. The native binary plist writer and parser preserved that same .125-second value exactly. Use the binary path for a representable fractional NSDate; accepting a source timestamp in a language parser does not prove that Apple's XML reader accepts it. See native-foundation-date-wire-witness.jsonl and trigger_date_plist_probe.m.

## Evidence files and sources

- native-date-state-witness.jsonl — five date states, four native trigger restoration/export rows, and native XML.
- native-input-state-witness.jsonl — six parameter restoration cases and actual native content-class results.
- native-notification-property-metadata.jsonl — native property definitions, classes, multiplicity, and serialized references.
- native-observation-manifest.json — exact hashes, source hashes, environments, and scope.
- The compiler input lane separately retains input-witness.jsonl and input-property-witness.jsonl.

Source probes live under tools/shortcut-runtime: trigger_input_probe.m, trigger_input_property_probe.m, trigger_input_state_probe.m, and trigger_platform_probe.m. These are diagnostic tools; they are not linked into the compiler or distributed applications. Supply the family JSON generated from NativeTriggerSpecs to trigger_input_probe.m. Compile dynamic init-family probes without ARC; the initial ARC attempt of the macOS helper crashed in ownership cleanup, and its corrected MRC witness is retained separately.

## Signed import and native editor observations

The existing advanced fixture was signed by the established Cherri HubSign service. Signed SHA-256:
63b0607a6cada13a0e3adffc548eba635a6625f0bacc9b61686619b8e2f4c76f.

Its manifest records compiler SHA 54131fde571b3b9b9e03860fb5b18add80a74ede. It is a prior-artifact diagnostic, not acceptance of the current staged compiler revision.

The existing QAImportedShortcutObserver verified the native signed import sheet, tapped Add, returned through Apple's editor navigation, and verified one current exact-name library cell. XCTest exited 0. The editor was then opened through genuine native Edit and Editor controls. It displayed eight trigger cards and their conditions, with automation disabled. A separate native scroll test displayed the Text action and the exact text SYNTHETIC_TRIGGER_ADVANCED. Both editor tests passed.

The library nevertheless reported No actions. A query-only, exact-name read using the existing shortcut_library_identity.py helper found ZACTIONCOUNT=0 while the stored action blob contained the original one-element gettext array. Its strict LIBRARY_STORED_ACTIONS gate correctly rejected the mismatch. Opening the editor did not change the stored count. No database values were modified or normalized.

A second diagnostic import added another same-name synthetic record rather than replacing the first. The unique-name gate rejected the ambiguity before runtime. Those records were not used for runtime-by-name evidence.

The native editor also marked the advanced fixture's Battery Level card incompatible with this iPhone. Its notification app selector displayed an unbound App token. These observations remain platform/configuration gaps; successful export does not resolve them.

Original UI AX, screenshots, XCTest logs/results, signed manifests, and stored synthetic action blobs are retained in the dedicated native evidence packet on the approved hosts. Exact source and evidence hashes accompany the packet. No actual trigger event or associated-content delivery has been established by these observations.

## Public UI entry points

Apple documents shortcuts://create-shortcut and shortcuts://open-shortcut?name= for creating and opening shortcuts:
https://support.apple.com/en-gb/guide/shortcuts/apda283236d7/ios

These entry points and native XCTest controls are used for subsequent controls and configuration. Permission prompts and device-local activation remain Apple's own UI operations.


## Real native control runtime and notification-source preflight

A separate control was created entirely in the native Shortcuts editor using one Text action. Its unique name is `cherri-native-text-control-20261130`. The native library displayed one action and the existing query-only helper confirmed the stored one-action graph and matching action count. This differs from the prior signed advanced fixture, whose stored action graph was present but whose count stayed zero.

The native control executed through Apple's documented Shortcuts x-callback interface. The existing QA receiver recorded a real `shortcuts-x-callback` success with `receiverSelfTest=false`, the exact unique name and nonce, and the expected 38-byte UTF-8 marker `CHERRI_QA_NATIVE_TEXT_CONTROL_20261130`. The existing strict classifier passed its marker, byte count, and SHA-256 checks. Apple's Open and Always Allow consent controls were observed and tapped by the existing runtime UI harness. This establishes the simulator runtime and callback control; it does not validate a compiler-generated trigger event.

The same QA receiver requested normal notification authorization using UNUserNotificationCenter. XCTest recorded the native permission alert naming Cherri QA Receiver and tapped its unique Allow button. The receiver observed authorization status 2, scheduled exactly one synthetic notification, and moved to the home screen. A later native getDeliveredNotifications call found exactly the same request identifier, title, body, and one PNG attachment. The delivery timestamp was 2026-11-30T01:21:05Z. The 781-byte generated attachment has SHA-256 d8c55e88690d6d4fe54f23a4b818129064c2075051a56b98aa069daa1891dfa8.

The notification test's completed xcresult reports one passed test and zero failures. Its outer SSH wrapper expired before the native test finished; the completed native result and log were read after verifying no running xcodebuild remained. The test was not repeated or reclassified from timing alone.

The committed native-ui-control-manifest.json binds the exact runtime, consent, native delivery, and XCTest result originals. Every notification-source receipt explicitly keeps shortcutsEventVerified=false. Notification delivery is a source prerequisite; current-source signed import, native trigger configuration, and actual associated-content execution remain separate gates.


## Automation-event receiver contract

The existing synthetic QA receiver has a separate `cherriqa://automation-event` endpoint for a test shortcut's authored output URL. It never enters the ordinary x-callback result store. Before a run, launch the receiver with `--trigger-event-nonce <32 lowercase hex>` and `--trigger-event-shortcut <unique cherri- name>`. It preserves a context file and arms that exact context. Do not open the endpoint manually with the real run nonce: parser tests use isolated in-memory inputs and write no event receipts.

Required query fields are `nonce`, `shortcut`, `title`, `body`, `associatedType`, and `associatedCount`. The only optional field is `associatedSHA256`. Every native value must be URL-encoded by the authored shortcut. The title must equal `CHERRI_QA_TRIGGER_TITLE_<nonce>` and the body must equal `CHERRI_QA_TRIGGER_BODY_<nonce>`. Duplicate, unknown, absent, or mismatching fields are rejected. The count is a bounded unsigned decimal; the optional hash is exactly 64 lowercase hexadecimal characters. The output file is `Documents/trigger-automation-event-<nonce>.json`, created once; replay does not overwrite it.

A syntactically valid receipt records the actual type, count, and optional hash. One attachment is expected for this synthetic fixture, and count/hash agreement is recorded separately so a wrong payload remains visible. The receipt explicitly records `xCallbackVerified=false`, `callerIdentityVerified=false`, and `automaticTriggerVerified=false`: a custom URL alone cannot prove caller identity or automatic firing. Acceptance also needs the native configuration, source notification delivery, event timing, and observed Shortcuts execution. The endpoint does not grant permissions, enable triggers, or write Shortcuts storage.
