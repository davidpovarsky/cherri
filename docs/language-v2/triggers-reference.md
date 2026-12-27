# Cherri native trigger reference

**Trigger Fingerprint:** 6763c09bd3ba0d91d021641aa08420cbfe7cc50f4856c9a9165c27a0a2ec9145

Generated from the same registry and field codecs used by Legacy, V2 and the compiler capabilities protocol. Registry authoring support does not certify event availability or execution on every Apple platform.

Legacy uses one `#trigger family {JSON arguments}` directive per line. V2 uses `trigger family(named: value)` in the shortcut header. Options below include typed authoring controls and native parameter names; invalid values are rejected by the shared compiler.

`platform` defaults to `ios`; use `macos` for native Date parameters. On macOS, HH:MM is an explicit 2001-01-01 UTC reference time; a complete RFC3339 date expresses an instant and preserves native imported dates. Apple timezone/event interpretation must be considered when choosing an instant. iOS uses hour/minute components. `uuid` is optional and preserves an imported automation identity.

Notification input supports the native `Associated Content` property: `NotificationInput['Associated Content']` in Legacy and `NotificationInput["Associated Content"]` in V2. Native event inputs require an actual matching automation context. They are not supplied by ordinary manual shortcut execution.

## airplaneMode

Native identifier: `WFAirplaneModeTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFAirplaneModeType | WFAirplaneModeType | on, off, both |

## alarm

Native identifier: `WFAlarmTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFAlarmState | WFAlarmState | firing, snoozed, stopped |
| `alarms` | parameter | WFAlarms | WFAlarms |  |

## app

Native identifier: `WFAppInFocusTrigger`.

Event input: `AppInput` (`WFAppContentItem`).

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFAppState | WFAppState | opened, closed, both |
| `apps` | parameter | WFSelectedApps | WFSelectedApps |  |

## arrive

Native identifier: `WFArriveLocationTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `location` | parameter | WFArriveLocation | WFArriveLocation |  |
| `start` | parameter | WFArriveStartTimeComponents | WFArriveStartTime |  |
| `end` | parameter | WFArriveEndTimeComponents | WFArriveEndTime |  |

## battery

Native identifier: `WFBatteryLevelTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `level` | parameter | WFBatteryLevel | WFBatteryLevel |  |
| `comparison` | parameter | WFBatteryLevelComparison | WFBatteryLevelComparison | equals, rises_above, falls_below |

## bluetooth

Native identifier: `WFBluetoothTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFBluetoothConnectionType | WFBluetoothConnectionType | connect, disconnect, both |
| `devices` | parameter | WFSelectedDevices | WFSelectedDevices |  |

## carPlay

Native identifier: `WFCarPlayConnectionTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFCarPlayConnectionType | WFCarPlayConnectionType | connect, disconnect, both |

## charging

Native identifier: `WFPlugInTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFConnectionType | WFConnectionType | connect, disconnect, both |

## diskMount

Native identifier: `WFDiskMountTrigger`.

Event input: `DiskMountInput` (`WFDiskContentItem`).

Requires `configureOnDevice: true`. Select the local resource and authorize access in Apple Shortcuts. The compiler does not create transferable permissions or security-scoped bookmarks.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `configureOnDevice` | deviceConfiguration |  |  |  |

## display

Native identifier: `WFExternalDisplayTrigger`.

Event input: `DisplayInput` (`WFDisplayContentItem`).

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFConnectionType | WFConnectionType | connect, disconnect, both |

## duo

Native identifier: `WFMultiTaskingArrangementTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFArrangementMode | WFArrangementMode | open, closed, both |

## email

Native identifier: `WFEmailTrigger`.

Event input: `EmailInput` (`WFEmailContentItem`).

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `senders` | parameter | WFEmailSender | WFEmailSender |  |
| `recipients` | parameter | WFEmailRecipient | WFEmailRecipient |  |
| `subject` | parameter | WFEmailSubjectContains | WFEmailSubjectContains |  |
| `accounts` | parameter | WFEmailAccount | WFEmailAccount |  |
| `conditions` | parameter | WFEmailConditions | WFEmailConditions |  |

## file

Native identifier: `WFFileTrigger`.

Event input: `FileInput` (`WFGenericFileContentItem`).

Requires `configureOnDevice: true`. Select the local resource and authorize access in Apple Shortcuts. The compiler does not create transferable permissions or security-scoped bookmarks.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `configureOnDevice` | deviceConfiguration |  |  |  |

## focus

Native identifier: `WFUserFocusActivityTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFFocusEvent | WFFocusEvent | enable, disable, both |
| `mode` | parameter | WFFocusMode | WFFocusMode |  |

## folder

Native identifier: `WFFolderTrigger`.

Requires `configureOnDevice: true`. Select the local resource and authorize access in Apple Shortcuts. The compiler does not create transferable permissions or security-scoped bookmarks.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `configureOnDevice` | deviceConfiguration |  |  |  |

## keyboard

Native identifier: `WFKeyboardTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFConnectionType | WFConnectionType | connect, disconnect, both |

## leave

Native identifier: `WFLeaveLocationTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `location` | parameter | WFLeaveLocation | WFLeaveLocation |  |
| `start` | parameter | WFLeaveStartTimeComponents | WFLeaveStartTime |  |
| `end` | parameter | WFLeaveEndTimeComponents | WFLeaveEndTime |  |

## lowPowerMode

Native identifier: `WFLowPowerModeTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFLowPowerModeType | WFLowPowerModeType | on, off, both |

## message

Native identifier: `WFMessageTrigger`.

Event input: `MessageInput` (`WFMessageContentItem`).

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `senders` | parameter | WFMessageSender | WFMessageSender |  |
| `contains` | parameter | WFMessageContains | WFMessageContains |  |
| `conditions` | parameter | WFMessageConditions | WFMessageConditions |  |

## nfc

Native identifier: `WFNFCTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `tag` | parameter | WFNFCTag | WFNFCTag |  |

## notification

Native identifier: `WFNotificationTrigger`.

Event input: `NotificationInput` (`WFNotificationContentItem`).

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `apps` | parameter | SelectedApps | SelectedApps |  |
| `title` | parameter | Title | Title |  |
| `subtitle` | parameter | Subtitle | Subtitle |  |
| `body` | parameter | Body | Body |  |
| `conditions` | parameter | Conditions | Conditions |  |

## screenshot

Native identifier: `WFScreenshotTrigger`.

Event input: `ScreenshotInput` (`WFImageContentItem`).

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `locations` | parameter | ScreenshotLocations | ScreenshotLocations | photos, files, clipboard |

## sleep

Native identifier: `WFSleepTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFSleepMode | WFSleepMode | wind_down, bedtime, wake_up |

## soundRecognition

Native identifier: `WFSoundRecognitionTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `sounds` | parameter | WFSounds | WFSounds |  |

## stageManager

Native identifier: `WFStageManagerTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFStageManagerType | WFStageManagerType | on, off, both |

## timeOfDay

Native identifier: `WFTimeOfDayTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFTimeEvent | WFTimeEvent | time, sunrise, sunset |
| `time` | parameter | WFTimeComponents | WFTime |  |
| `offset` | parameter | WFTimeOffset | WFTimeOffset | 4_hours_before, 3_hours_before, 2_hours_before, 1_hour_before, 45_mins_before, 30_mins_before, 15_mins_before, at_time, 15_mins_after, 30_mins_after, 45_mins_after, 1_hour_after, 2_hours_after, 3_hours_after, 4_hours_after |
| `recurrence` | parameter | WFRecurrence | WFRecurrence |  |

## wallet

Native identifier: `WFWalletTransactionTrigger`.

Event input: `WalletInput` (`WFWalletTransactionContentItem`).

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `cards` | parameter | WFWalletCards | WFWalletCards |  |
| `merchantTypes` | parameter | WFWalletMerchantTypes | WFWalletMerchantTypes |  |
| `merchants` | parameter | WFWalletMerchants | WFWalletMerchants |  |
| `all` | authoring |  |  |  |

## wifi

Native identifier: `WFWifiTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFConnectionType | WFConnectionType | joined, disconnected, both |
| `networks` | parameter | WFNetworks | WFNetworks |  |
| `runAfterInterruption` | parameter | WFRunAfterConnectionInterruption | WFRunAfterConnectionInterruption |  |

## workout

Native identifier: `WFWorkoutTrigger`.

| Option | Scope | iOS key | macOS key | Choices |
|---|---|---|---|---|
| `uuid` | identity | WFTriggerUUID | WFTriggerUUID |  |
| `platform` | authoring |  |  | ios, macos |
| `event` | parameter | WFWorkoutEvent | WFWorkoutEvent | start, end, both |
| `types` | parameter | WFWorkoutTypes | WFWorkoutTypes |  |

