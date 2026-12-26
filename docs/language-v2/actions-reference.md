# Cherri Language v2.0 — Action Reference

**Language Version:** 2.0  
**Catalog Schema:** 3.0  
**Schema Fingerprint:** `94c12f0a251417933b24a2d2fdc8e7b770bcfb15f118e0703969e4f6c2a0c72a`  
**Total Actions:** 974  

This documentation is generated automatically from the canonical Cherri v2 ActionSchema registry.

## Table of Modules

- [Basic](#module-basic) (2 actions)
- [Builtin](#module-builtin) (2 actions)
- [Calendar](#module-calendar) (12 actions)
- [Contacts](#module-contacts) (4 actions)
- [Controlflow](#module-controlflow) (7 actions)
- [Device](#module-device) (45 actions)
- [Documents](#module-documents) (59 actions)
- [General](#module-general) (497 actions)
- [Intelligence](#module-intelligence) (1 actions)
- [Itorah](#module-itorah) (181 actions)
- [Location](#module-location) (10 actions)
- [Mac](#module-mac) (1 actions)
- [Math](#module-math) (4 actions)
- [Media](#module-media) (12 actions)
- [Pdf](#module-pdf) (1 actions)
- [Productivity](#module-productivity) (53 actions)
- [Scripting](#module-scripting) (10 actions)
- [Settings](#module-settings) (6 actions)
- [Sharing](#module-sharing) (28 actions)
- [Shortcuts](#module-shortcuts) (6 actions)
- [Text](#module-text) (4 actions)
- [Web](#module-web) (29 actions)

---

## Module: Basic

### `list`

**Title:** List  
**Apple Identifier:** `is.workflow.actions.list`  

Create an immutable array of text.

```cherri
list(listItem: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `listItem` | `Text` | Yes | - | `` | - |

---

### `prompt`

**Title:** Ask for Input  
**Apple Identifier:** `is.workflow.actions.ask`  

Ask for input with prompt, with optional inputType and defaultValue.

```cherri
prompt(prompt: Text, inputType?: Text = "Text", defaultValue?: Text, multiline?: Bool = true, allowsDecimal?: Bool = true, allowsNegative?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | Yes | - | `WFAskActionPrompt` | - |
| `inputType` | `Text` | No | `Text` | `WFInputType` | Text, Number, URL, Date, Time, Date and Time |
| `defaultValue` | `Text` | No | - | `` | - |
| `multiline` | `Bool` | No | `true` | `WFAllowsMultilineText` | - |
| `allowsDecimal` | `Bool` | No | `true` | `WFAskActionAllowsDecimalNumbers` | - |
| `allowsNegative` | `Bool` | No | `true` | `WFAskActionAllowsNegativeNumbers` | - |

---

## Module: Builtin

### `embedFile`

**Title:** Base 64 Embed File  
**Apple Identifier:** `is.workflow.actions.gettext`  

Embed file at path as base 64 text.

```cherri
embedFile(filePath: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `filePath` | `Text` | Yes | - | `` | - |

---

### `makeVCard`

**Title:** Make VCard  
**Apple Identifier:** `is.workflow.actions.gettext`  
```cherri
makeVCard(title: Text, subtitle: Text, base64Image?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `title` | `Text` | Yes | - | `` | - |
| `subtitle` | `Text` | Yes | - | `` | - |
| `base64Image` | `Text` | No | - | `` | - |

---

## Module: Calendar

### `createAlarm`

**Title:** Create Alarm  
**Apple Identifier:** `com.apple.mobiletimer-framework.MobileTimerIntents.MTCreateAlarmIntent`  

Creates an alarm at a specific time with a name, snooze allowance, and applicable weekdays.

```cherri
createAlarm(name: Text, time: Text, allowsSnooze?: Bool = true, repeatWeekdays?: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `name` | - |
| `time` | `Text` | Yes | - | `dateComponents` | - |
| `allowsSnooze` | `Bool` | No | `true` | `allowsSnooze` | - |
| `repeatWeekdays` | `List<AnyContent>` | No | - | `` | - |

**App Intent:** `CreateAlarmIntent` (Bundle: `com.apple.clock`)

---

### `createRemindersList`

**Title:** Create Reminders List  
**Apple Identifier:** `com.apple.reminders.TTRCreateListAppIntent`  

Creates a new list in Reminders.

```cherri
createRemindersList(name?: Text, type?: Text, group?: AnyContent, open?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `type` | `Text` | No | - | `type` | groceries, standard |
| `group` | `AnyContent` | No | - | `group` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `TTRCreateListAppIntent` (Bundle: `com.apple.reminders`)

---

### `deleteAlarm`

**Title:** Delete Alarm  
**Apple Identifier:** `com.apple.clock.DeleteAlarmIntent`  

Deletes an alarm.

```cherri
deleteAlarm(alarm: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `alarm` | `AnyContent` | Yes | - | `entities` | - |

**App Intent:** `DeleteAlarmIntent` (Bundle: `com.apple.clock`)

---

### `editEvent`

**Title:** Edit Event  
**Apple Identifier:** `is.workflow.actions.setters.calendarevents`  

Edit a detail of an event. Provide an event, a detail to modify, and a new value for that detail.

```cherri
editEvent(event: AnyContent, detail: Text, newValue?: AnyContent, mode?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `event` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Start Date, End Date, Is All Day, Location, Duration, My Status, Attendees, URL, Title, Notes, Attachments |
| `newValue` | `AnyContent` | No | - | `WFCalendarEventContentItemStartDate` | - |
| `mode` | `Text` | No | - | `Mode` | Set, Remove |

---

### `editReminder`

**Title:** Edit Reminder  
**Apple Identifier:** `is.workflow.actions.setters.reminders`  

Edit a detail of a reminder. Provide a reminder, a detail to modify, and a new value for that detail.

```cherri
editReminder(reminder: AnyContent, detail: Text, newValue?: AnyContent, mode?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `reminder` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Title, List, Due Date, Priority, Is Completed, Notes, URL, Is Flagged, Images, Parent Reminder, Tags, When Messaging, Subtasks |
| `newValue` | `AnyContent` | No | - | `WFReminderContentItemTitle` | - |
| `mode` | `Text` | No | - | `Mode` | Set, Remove |

---

### `editRemindersList`

**Title:** Edit List  
**Apple Identifier:** `com.apple.reminders.UpdateListAppIntent`  
**Returns:** `AnyContent`  
```cherri
editRemindersList(target: AnyContent, propertyToUpdate: Text, name?: Text, type?: Text, color?: AnyContent, badge?: AnyContent, parent?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |
| `propertyToUpdate` | `Text` | Yes | - | `propertyToUpdate` | badge, color, name, parent, type |
| `name` | `Text` | No | - | `name` | - |
| `type` | `Text` | No | - | `type` | groceries, standard |
| `color` | `AnyContent` | No | - | `color` | - |
| `badge` | `AnyContent` | No | - | `badge` | - |
| `parent` | `AnyContent` | No | - | `parent` | - |

**App Intent:** `UpdateListAppIntent` (Bundle: `com.apple.reminders`)

---

### `openRemindersSmartList`

**Title:** Open List  
**Apple Identifier:** `com.apple.reminders.TTROpenSmartListAppIntent`  
```cherri
openRemindersSmartList(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `TTROpenSmartListAppIntent` (Bundle: `com.apple.reminders`)

---

### `startStopwatch`

**Title:** Start Stopwatch  
**Apple Identifier:** `com.apple.clock.StartStopwatchIntent`  

Starts the stopwatch.

```cherri
startStopwatch()
```

**App Intent:** `StartStopwatchIntent` (Bundle: `com.apple.clock`)

---

### `stopStopwatch`

**Title:** Stop Stopwatch  
**Apple Identifier:** `com.apple.clock.StopStopwatchIntent`  
**Returns:** `Void`  

Stops the stopwatch.

```cherri
stopStopwatch()
```

**App Intent:** `StopStopwatchIntent` (Bundle: `com.apple.clock`)

---

### `toggleAlarm`

**Title:** Toggle Alarm  
**Apple Identifier:** `is.workflow.actions.togglealarm`  

Toggle an alarm.

```cherri
toggleAlarm(alarm: AnyContent, showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `alarm` | `AnyContent` | Yes | - | `alarm` | - |
| `showWhenRun` | `Bool` | No | `true` | `ShowWhenRun` | - |

**App Intent:** `ToggleAlarmIntent` (Bundle: `com.apple.clock`)

---

### `turnOffAlarm`

**Title:** Turn Off Alarm  
**Apple Identifier:** `com.apple.mobiletimer-framework.MobileTimerIntents.MTToggleAlarmIntent`  

Turn off an alarm.

```cherri
turnOffAlarm(alarm: AnyContent, showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `alarm` | `AnyContent` | Yes | - | `alarm` | - |
| `showWhenRun` | `Bool` | No | `true` | `ShowWhenRun` | - |

**App Intent:** `ToggleAlarmIntent` (Bundle: `com.apple.clock`)

---

### `turnOnAlarm`

**Title:** Turn On Alarm  
**Apple Identifier:** `com.apple.mobiletimer-framework.MobileTimerIntents.MTToggleAlarmIntent`  

Turn on an alarm.

```cherri
turnOnAlarm(alarm: AnyContent, showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `alarm` | `AnyContent` | Yes | - | `alarm` | - |
| `showWhenRun` | `Bool` | No | `true` | `ShowWhenRun` | - |

**App Intent:** `ToggleAlarmIntent` (Bundle: `com.apple.clock`)

---

## Module: Contacts

### `emailAddress`

**Title:** Email Address  
**Apple Identifier:** `is.workflow.actions.email`  

Create an email address value.

```cherri
emailAddress(email: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `email` | `Text` | Yes | - | `` | - |

---

### `newContact`

**Title:** Add New Contact  
**Apple Identifier:** `is.workflow.actions.addnewcontact`  

Create a new contact.

```cherri
newContact(firstName: Text, lastName: Text, phoneNumber: Text, emailAddress: Text, company: Text, notes: Text, prompt?: Bool = true, photo?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `firstName` | `Text` | Yes | - | `WFContactFirstName` | - |
| `lastName` | `Text` | Yes | - | `WFContactLastName` | - |
| `phoneNumber` | `Text` | Yes | - | `` | - |
| `emailAddress` | `Text` | Yes | - | `` | - |
| `company` | `Text` | Yes | - | `WFContactCompany` | - |
| `notes` | `Text` | Yes | - | `WFContactNotes` | - |
| `prompt` | `Bool` | No | `true` | `ShowWhenRun` | - |
| `photo` | `AnyContent` | No | - | `WFContactPhoto` | - |

---

### `phoneNumber`

**Title:** Phone Number  
**Apple Identifier:** `is.workflow.actions.phonenumber`  

Create a phone number value.

```cherri
phoneNumber(number: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `number` | `Text` | Yes | - | `` | - |

---

### `updateContact`

**Title:** Update Contact  
**Apple Identifier:** `is.workflow.actions.setters.contacts`  
```cherri
updateContact(contact: AnyContent, detail: Text, value: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contact` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | First Name, Middle Name, Last Name, Birthday, Prefix, Suffix, Nickname, Phonetic First Name, Phonetic Last Name, Phonetic Middle Name, Company, Job Title, Department, File Extension, Creation Date, File Path, Last Modified Date, Name, Random, Phone Numbers, Phone Number, Email Addresses, Email Address, Street Addresses, URLs, Notes, Relationship to Me, Contact Photo, File Size |
| `value` | `Text` | Yes | - | `` | - |

---

## Module: Controlflow

### `appendVariable`

**Title:** Add to Variable  
**Apple Identifier:** `is.workflow.actions.appendvariable`  
```cherri
appendVariable()
```

---

### `conditional`

**Title:** If  
**Apple Identifier:** `is.workflow.actions.conditional`  
```cherri
conditional()
```

---

### `dictionaryValue`

**Title:** Dictionary  
**Apple Identifier:** `is.workflow.actions.dictionary`  
```cherri
dictionaryValue()
```

---

### `menu`

**Title:** Choose from Menu  
**Apple Identifier:** `is.workflow.actions.choosefrommenu`  
```cherri
menu()
```

---

### `repeat`

**Title:** Repeat  
**Apple Identifier:** `is.workflow.actions.repeat.count`  
```cherri
repeat()
```

---

### `repeat.each`

**Title:** Repeat with Each  
**Apple Identifier:** `is.workflow.actions.repeat.each`  
```cherri
repeat.each()
```

---

### `setVariable`

**Title:** Set Variable  
**Apple Identifier:** `is.workflow.actions.setvariable`  
```cherri
setVariable()
```

---

## Module: Device

### `getOnScreenContext`

**Title:** Get What's On Screen  
**Apple Identifier:** `is.workflow.actions.getonscreencontext`  
**Returns:** `List<AnyContent>`  

Finds visible on-screen content of the selected type. Scope is a macOS option. Arguments must be literal values; limit is an integer from 1 through 100. Requires on-screen content access.

```cherri
getOnScreenContext(contentType?: Text = "Images", scope?: Text = "All Visible", limitEnabled?: Bool = false, limit?: Number = 5) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contentType` | `Text` | No | `Images` | `WFOnScreenContextResultType` | Calendar Events, Contacts, Email Addresses, Files, Images, Mail, Messages, Notes, Phone Numbers, Postal Addresses, Reminders, Text, URLs, Voice Memos, Web Pages |
| `scope` | `Text` | No | `All Visible` | `WFOnScreenContextScope` | All Visible, Focused App Only |
| `limitEnabled` | `Bool` | No | `false` | `WFOnScreenContextLimitEnabled` | - |
| `limit` | `Number` | No | `5` | `WFOnScreenContextLimit` | - |

---

### `hideAllApps`

**Title:** Hide Apps  
**Apple Identifier:** `is.workflow.actions.hide.app`  

Hide multiple apps. Allows exception.

```cherri
hideAllApps(except?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `except` | `Text` | No | - | `` | - |

---

### `hideApp`

**Title:** Hide App  
**Apple Identifier:** `is.workflow.actions.hide.app`  

Hide an app.

```cherri
hideApp(appID: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `appID` | `Text` | Yes | - | `` | - |

---

### `killAllApps`

**Title:** Kill All Apps  
**Apple Identifier:** `is.workflow.actions.quit.app`  

Kills all apps. Allows exceptions.

```cherri
killAllApps(except?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `except` | `Text` | No | - | `` | - |

---

### `killApp`

**Title:** Kill App  
**Apple Identifier:** `is.workflow.actions.quit.app`  

Kill an app.

```cherri
killApp(appID: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `appID` | `Text` | Yes | - | `` | - |

---

### `openApp`

**Title:** Open App  
**Apple Identifier:** `is.workflow.actions.openapp`  

Open an app.

```cherri
openApp(appID: Text, slideOver?: Bool, windowingFormat?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `appID` | `Text` | Yes | - | `WFAppIdentifier` | - |
| `slideOver` | `Bool` | No | - | `WFOpenInSlideOver` | - |
| `windowingFormat` | `Text` | No | - | `WFWindowingFormat` | Full Screen, Left, Right, Top, Bottom, Top Leading, Top Trailing, Bottom Leading, Bottom Trailing, Left Third, Middle Third, Right Third |

---

### `pingMyIPhone`

**Title:** Ping My iPhone  
**Apple Identifier:** `com.apple.NanoSettings.NPRFPingMyPhoneIntent`  

Plays a sound on the paired iPhone. Lights controls whether its flashlight pulses.

```cherri
pingMyIPhone(lights: Text, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `lights` | `Text` | Yes | - | `state` | off, on |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `quitAllApps`

**Title:** Quit All Apps  
**Apple Identifier:** `is.workflow.actions.quit.app`  

Quits all apps. Allows exceptions.

```cherri
quitAllApps(except?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `except` | `Text` | No | - | `` | - |

---

### `quitApp`

**Title:** Quit App  
**Apple Identifier:** `is.workflow.actions.quit.app`  

Quit an app.

```cherri
quitApp(appID: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `appID` | `Text` | Yes | - | `` | - |

---

### `searchSpotlight`

**Title:** Search Spotlight  
**Apple Identifier:** `com.apple.Spotlight.SearchSpotlightIntent`  

Opens Spotlight search, optionally with search criteria.

```cherri
searchSpotlight(criteria: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `criteria` | `Text` | Yes | - | `criteria` | - |

**App Intent:** `SearchSpotlightIntent` (Bundle: `com.apple.Spotlight`)

---

### `setMacAccessibilityKeyboard`

**Title:** Set Accessibility Keyboard (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleAccessibilityKeyboardIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacAccessibilityKeyboard(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacAlternatePointerActions`

**Title:** Set Alternative Pointer Actions (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleAlternatePointerActionsIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacAlternatePointerActions(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacAudioDescriptions`

**Title:** Set Audio Descriptions (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleAudioDescriptionsIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacAudioDescriptions(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacBackgroundSounds`

**Title:** Toggle Background Sounds (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleBackgroundSoundsIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacBackgroundSounds(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacCaptions`

**Title:** Set Closed Captions+SDH (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleCaptionsIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacCaptions(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacClassicInvert`

**Title:** Set Classic Invert (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleClassicInvertIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacClassicInvert(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacColorFilters`

**Title:** Set Colour Filters (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleColorFiltersIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacColorFilters(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacContrast`

**Title:** Set Increase Contrast (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleContrastIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacContrast(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacFullKeyboardAccess`

**Title:** Set Full Keyboard Access (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleFullKeyboardAccessIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacFullKeyboardAccess(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacHeadPointer`

**Title:** Set Head Pointer (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleHeadPointerIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacHeadPointer(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacHoverText`

**Title:** Set Hover Text (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleHoverTextIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacHoverText(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacHoverTyping`

**Title:** Set Hover Typing (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleHoverTypingIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacHoverTyping(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacLiveCaptions`

**Title:** Set Live Captions (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleLiveCaptionsIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacLiveCaptions(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacLiveSpeech`

**Title:** Set Live Speech (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleLiveSpeechIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacLiveSpeech(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacMonoAudio`

**Title:** Set Mono Audio (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleMonoAudioIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacMonoAudio(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacMotionCues`

**Title:** Set Motion Cues (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleMotionCuesIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacMotionCues(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacMouseKeys`

**Title:** Set Mouse Keys (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleMouseKeysIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacMouseKeys(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacReduceMotion`

**Title:** Set Reduce Motion (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleReduceMotionIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacReduceMotion(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacReduceTransparency`

**Title:** Set Reduce Transparency (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleTransparencyIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacReduceTransparency(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacSlowKeys`

**Title:** Set Slow Keys (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleSlowKeysIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacSlowKeys(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacSmartInvert`

**Title:** Set Smart Invert (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleSmartInvertIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacSmartInvert(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacStickyKeys`

**Title:** Set Sticky Keys (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleStickyKeysIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacStickyKeys(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacSwitchControl`

**Title:** Set Switch Control (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleSwitchControlIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacSwitchControl(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacVoiceControl`

**Title:** Set Voice Control (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleVoiceControlIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacVoiceControl(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacVoiceOver`

**Title:** Set VoiceOver (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleVoiceOverIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacVoiceOver(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setMacZoom`

**Title:** Set Zoom (Mac)  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UAToggleZoomIntent`  

Sets or toggles this accessibility setting on macOS. Use turn with a Boolean state, or toggle without a state. Omitted state and Show When Run keep the native behavior.

```cherri
setMacZoom(operation: Text, state?: Bool, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `state` | `Bool` | No | - | `state` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setWatchAlwaysOn`

**Title:** Set Always On  
**Apple Identifier:** `com.apple.NanoSettings.NPRFSetAlwaysOnIntent`  

Sets or toggles Always On display on the paired Apple Watch. State applies to the set operation.

```cherri
setWatchAlwaysOn(operation: Text, state?: Text, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | set, toggle |
| `state` | `Text` | No | - | `state` | off, on |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setWatchAutoLaunchAudioApps`

**Title:** Set Auto-Launch Audio Apps  
**Apple Identifier:** `com.apple.NanoSettings.NPRFSetAutoLaunchAudioAppsIntent`  

Sets or toggles Auto-Launch Audio Apps on the paired Apple Watch. State applies to the set operation.

```cherri
setWatchAutoLaunchAudioApps(operation: Text, state?: Text, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | set, toggle |
| `state` | `Text` | No | - | `state` | off, on |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setWatchFlashlight`

**Title:** Set Flashlight  
**Apple Identifier:** `com.apple.NanoSettings.NPRFSetFlashLightIntent`  

Sets or toggles the flashlight on the paired Apple Watch. State applies to the set operation.

```cherri
setWatchFlashlight(operation: Text, state?: Text, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | set, toggle |
| `state` | `Text` | No | - | `state` | off, on |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setWatchSchooltime`

**Title:** Set Schooltime  
**Apple Identifier:** `com.apple.NanoSettings.NPRFSetSchoolTimeIntent`  
**Returns:** `Text`  

Sets or toggles Schooltime on the paired Apple Watch and returns its state as text. State applies to the set operation.

```cherri
setWatchSchooltime(operation: Text, state?: Text, showWhenRun?: Bool) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | set, toggle |
| `state` | `Text` | No | - | `state` | off, on |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setWatchSilentMode`

**Title:** Set Silent Mode  
**Apple Identifier:** `com.apple.NanoSettings.NPRFSetSilentModeIntent`  

Sets or toggles Silent Mode on the paired Apple Watch. State applies to the set operation.

```cherri
setWatchSilentMode(operation: Text, state?: Text, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | set, toggle |
| `state` | `Text` | No | - | `state` | off, on |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setWatchTheaterMode`

**Title:** Set Theater Mode  
**Apple Identifier:** `com.apple.NanoSettings.NPRFSetTheaterModeIntent`  

Sets or toggles Theater Mode on the paired Apple Watch. State applies to the set operation.

```cherri
setWatchTheaterMode(operation: Text, state?: Text, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | set, toggle |
| `state` | `Text` | No | - | `state` | off, on |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setWatchWakeOnWristRaise`

**Title:** Set Wake on Wrist Raise  
**Apple Identifier:** `com.apple.NanoSettings.NPRFSetWakeOnWristRaiseIntent`  

Sets or toggles Wake on Wrist Raise on the paired Apple Watch. State applies to the set operation.

```cherri
setWatchWakeOnWristRaise(operation: Text, state?: Text, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | set, toggle |
| `state` | `Text` | No | - | `state` | off, on |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `setWatchWaterLock`

**Title:** Set Water Lock  
**Apple Identifier:** `com.apple.NanoSettings.NPRFSetWaterLockIntent`  

Sets or toggles Water Lock on the paired Apple Watch. State applies to the set operation.

```cherri
setWatchWaterLock(operation: Text, state?: Text, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | set, toggle |
| `state` | `Text` | No | - | `state` | off, on |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `splitApps`

**Title:** Split Apps  
**Apple Identifier:** `is.workflow.actions.splitscreen`  

Split apps across the screen.

```cherri
splitApps(firstAppID: Text, secondAppID: Text, ratio?: Text = "half")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `firstAppID` | `Text` | Yes | - | `` | - |
| `secondAppID` | `Text` | Yes | - | `` | - |
| `ratio` | `Text` | No | `half` | `WFAppRatio` | half, thirdByTwo, ½ + ½, ⅔ + ⅓ |

---

## Module: Documents

### `appendToDropboxFile`

**Title:** Append to Dropbox Text File  
**Apple Identifier:** `is.workflow.actions.dropbox.appendfile`  
**Returns:** `AnyContent`  

Adds text to a Dropbox file and returns the file. Mode accepts Append or Prepend. Omitting mode or newLine leaves the native defaults Append and true to Apple. If the file does not exist, Apple creates it. Requires a Dropbox account configured in Shortcuts.

```cherri
appendToDropboxFile(path: Text, text: Text, mode?: Text, newLine?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `path` | `Text` | Yes | - | `WFFilePath` | - |
| `text` | `Text` | Yes | - | `WFInput` | - |
| `mode` | `Text` | No | - | `WFAppendFileWriteMode` | Append, Prepend |
| `newLine` | `Bool` | No | - | `WFAppendOnNewLine` | - |

---

### `appendToEvernote`

**Title:** Append to Evernote  
**Apple Identifier:** `is.workflow.actions.evernote.append`  
**Returns:** `AnyContent`  

Finds an Evernote note by title or part of its title and adds content. mode accepts Append or Prepend; omission preserves Apple's Append default. Returns the updated native note. Notebook selection remains available through exact native import.

```cherri
appendToEvernote(content: AnyContent, title?: Text, mode?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `content` | `AnyContent` | Yes | - | `WFInput` | - |
| `title` | `Text` | No | - | `WFEvernoteNotesTitleSearch` | - |
| `mode` | `Text` | No | - | `WFEvernoteWriteMode` | Append, Prepend |

---

### `autoEnhancePreviewDocuments`

**Title:** Auto Enhance Preview Documents  
**Apple Identifier:** `com.apple.Preview.AutoEnhanceIntent`  
**Returns:** `AnyContent`  

Authors the native Preview AutoEnhanceIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
autoEnhancePreviewDocuments(target: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `List<AnyContent>` | Yes | - | `target` | - |

**App Intent:** `AutoEnhanceIntent` (Bundle: `com.apple.Preview`)

---

### `bookmarkPreviewPages`

**Title:** Bookmark Preview Pages  
**Apple Identifier:** `com.apple.Preview.BookmarkIntent`  
**Returns:** `AnyContent`  

Authors the native Preview BookmarkIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
bookmarkPreviewPages(pages: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `pages` | `List<AnyContent>` | Yes | - | `pages` | - |

**App Intent:** `BookmarkIntent` (Bundle: `com.apple.Preview`)

---

### `cancelPrintJob`

**Title:** Cancel Print Job  
**Apple Identifier:** `com.apple.printcenter.CancelPrintJob`  
```cherri
cancelPrintJob(jobContextIdentifier?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `jobContextIdentifier` | `Text` | No | - | `jobContextIdentifier` | - |

**App Intent:** `CancelPrintJob` (Bundle: `com.apple.printcenter`)

---

### `changeBookAppearance`

**Title:** Change Book Appearance  
**Apple Identifier:** `com.apple.iBooksX.BookReaderChangeThemeIntent`  

Changes an appearance setting or theme for the open book. Omit the operation to use the Books default.

```cherri
changeBookAppearance(changeOperation?: Text, setting?: Text = "lightMode")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `changeOperation` | `Text` | No | - | `changeOperation` | disable, enable, toggle |
| `setting` | `Text` | No | `lightMode` | `setting` | lightMode, darkMode, theme1, theme2, theme3, theme4, theme5, theme6 |

**App Intent:** `BookReaderChangeThemeIntent` (Bundle: `com.apple.iBooksX`)

---

### `changeBookTextSize`

**Title:** Change Text Size  
**Apple Identifier:** `com.apple.iBooksX.ChangeFontSizeIntent`  

Changes text size using a supplied Books settings reference and an optional book reference. The settings target remains required; no default book or settings entity is synthesized.

```cherri
changeBookTextSize(changeOperation: Text, target: AnyContent, book?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `changeOperation` | `Text` | Yes | - | `changeOperation` | increase, decrease |
| `target` | `AnyContent` | Yes | - | `target` | - |
| `book` | `AnyContent` | No | - | `book` | - |

**App Intent:** `ChangeFontSizeIntent` (Bundle: `com.apple.iBooksX`)

---

### `changeNotesFolderView`

**Title:** Change Notes Folder View  
**Apple Identifier:** `com.apple.Notes.ChangeFolderSettingLinkAction`  

Enables, disables, or toggles a Notes folder view setting.

```cherri
changeNotesFolderView(changeOperation: Text, setting: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `changeOperation` | `Text` | Yes | - | `changeOperation` | disable, enable, toggle |
| `setting` | `Text` | Yes | - | `setting` | galleryView, listView |

**App Intent:** `ChangeFolderSettingLinkAction` (Bundle: `com.apple.Notes`)

---

### `changeNotesSetting`

**Title:** Change Notes Setting  
**Apple Identifier:** `com.apple.Notes.ChangeSettingLinkAction`  

Enables, disables, or toggles a Notes setting.

```cherri
changeNotesSetting(changeOperation: Text, setting: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `changeOperation` | `Text` | Yes | - | `changeOperation` | disable, enable, toggle |
| `setting` | `Text` | Yes | - | `setting` | autoConvertToTag, autoSortCheckedItems, localAccount, mentionNotifications, resumeLastQuickNote |

**App Intent:** `ChangeSettingLinkAction` (Bundle: `com.apple.Notes`)

---

### `closeNotesView`

**Title:** Close Notes View  
**Apple Identifier:** `com.apple.Notes.CloseAppLocationLinkAction`  

Closes the selected Notes view.

```cherri
closeNotesView(target: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `Text` | Yes | - | `target` | attachmentBrowser, folderList |

**App Intent:** `CloseAppLocationLinkAction` (Bundle: `com.apple.Notes`)

---

### `closePreviewDocuments`

**Title:** Close Preview Documents  
**Apple Identifier:** `com.apple.Preview.CloseIntent`  

Authors the native Preview CloseIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
closePreviewDocuments(documents: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `documents` | `List<AnyContent>` | Yes | - | `documents` | - |

**App Intent:** `CloseIntent` (Bundle: `com.apple.Preview`)

---

### `createDropboxFolder`

**Title:** Create Dropbox Folder  
**Apple Identifier:** `is.workflow.actions.dropbox.createfolder`  

Creates a Dropbox folder at path, such as /Photos/Adventure/. Uses Apple's bundled Dropbox action and requires Dropbox access in Shortcuts. Availability depends on the Shortcuts host; no output type is advertised by the native definition.

```cherri
createDropboxFolder(path: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `path` | `Text` | Yes | - | `WFFilePath` | - |

---

### `createEvernoteNote`

**Title:** Create Evernote Note  
**Apple Identifier:** `is.workflow.actions.evernote.new`  
**Returns:** `AnyContent`  

Creates an Evernote note from content, with an optional title. Requires Evernote access in Shortcuts. Notebook and tag picker fields are preserved by exact native import but are not exposed by this API.

```cherri
createEvernoteNote(content: AnyContent, title?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `content` | `AnyContent` | Yes | - | `WFInput` | - |
| `title` | `Text` | No | - | `WFEvernoteNoteTitle` | - |

---

### `createJournalAudioEntry`

**Title:** Create Audio Journal Entry  
**Apple Identifier:** `com.apple.journal.CreateEntryAudioIntent`  

Opens Journal to create a new audio entry.

```cherri
createJournalAudioEntry()
```

**App Intent:** `CreateEntryAudioIntent` (Bundle: `com.apple.journal`)

---

### `createJournalEntry`

**Title:** Create Entry  
**Apple Identifier:** `com.apple.journal.CreateEntryIntent`  
**Returns:** `AnyContent`  

Creates a new Journal entry. Media items and location require supplied native references; media items also accept an empty array. Dates accept text or a supplied date reference. Available on iOS 18 and macOS 26 or later. Unavailable on tvOS, visionOS and watchOS.

```cherri
createJournalEntry(message: Text, title?: Text, locationName?: Text, mediaItems?: List<AnyContent> = "[]", location?: AnyContent, entryBookmark?: Bool, entryDate?: Text, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `message` | `Text` | Yes | - | `message` | - |
| `title` | `Text` | No | - | `title` | - |
| `locationName` | `Text` | No | - | `locationName` | - |
| `mediaItems` | `List<AnyContent>` | No | `[]` | `mediaItems` | - |
| `location` | `AnyContent` | No | - | `location` | - |
| `entryBookmark` | `Bool` | No | - | `entryBookmark` | - |
| `entryDate` | `Text` | No | - | `entryDate` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `CreateEntryIntent` (Bundle: `com.apple.journal`)

---

### `createNotesFolder`

**Title:** Create Notes Folder  
**Apple Identifier:** `com.apple.Notes.CreateFolderLinkAction`  
**Returns:** `AnyContent`  

Creates a folder in Notes.

```cherri
createNotesFolder(name?: Text, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `CreateFolderLinkAction` (Bundle: `com.apple.Notes`)

---

### `createNotesTag`

**Title:** Create Notes Tag  
**Apple Identifier:** `com.apple.Notes.CreateTagLinkAction`  
**Returns:** `AnyContent`  

Creates a tag in Notes.

```cherri
createNotesTag(name?: Text, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `CreateTagLinkAction` (Bundle: `com.apple.Notes`)

---

### `deleteEvernoteNotes`

**Title:** Delete Evernote Notes  
**Apple Identifier:** `is.workflow.actions.evernote.delete`  

Deletes the native Evernote notes supplied as references when the shortcut is run. Accepts a note variable or an earlier note result. This action has no output.

```cherri
deleteEvernoteNotes(notes: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `notes` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `deletePreviewPages`

**Title:** Delete Preview Pages  
**Apple Identifier:** `com.apple.Preview.DeletePageIntent`  

Authors the native Preview DeletePageIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
deletePreviewPages(entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeletePageIntent` (Bundle: `com.apple.Preview`)

---

### `emphasizeNotesSelection`

**Title:** Emphasize Notes Selection  
**Apple Identifier:** `com.apple.Notes.EmphasisLinkAction`  

Applies an emphasis color to selected text in Notes.

```cherri
emphasizeNotesSelection(color: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `color` | `Text` | Yes | - | `emphasisColor` | body, purple, pink, orange, mint, blue |

**App Intent:** `EmphasisLinkAction` (Bundle: `com.apple.Notes`)

---

### `exportPreviewDocuments`

**Title:** Export Preview Documents  
**Apple Identifier:** `com.apple.Preview.ExportIntent`  
**Returns:** `AnyContent`  

Authors the native Preview ExportIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
exportPreviewDocuments(documents: List<AnyContent>, type?: Text, folder: AnyContent, overwriteIfExists: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `documents` | `List<AnyContent>` | Yes | - | `documents` | - |
| `type` | `Text` | No | - | `type` | jpeg, png, tiff, heic, pdf |
| `folder` | `AnyContent` | Yes | - | `folder` | - |
| `overwriteIfExists` | `Bool` | Yes | - | `overwriteIfExists` | - |

**App Intent:** `ExportIntent` (Bundle: `com.apple.Preview`)

---

### `filterFiles`

**Title:** Filter Files  
**Apple Identifier:** `is.workflow.actions.filter.files`  

Filter the provided files with various filters.

```cherri
filterFiles(files: AnyContent, filter?: AnyContent, limit?: Number, sortBy?: Text, orderBy?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `files` | `AnyContent` | Yes | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | File Size, File Extension, Creation Date, File Path, Last Modified Date, Name, Random |
| `orderBy` | `Text` | No | - | `WFContentItemSortOrder` | Smallest First, Biggest First, Latest First, Oldest First, A to Z, Z to A |

---

### `filterNotes`

**Title:** Filter Notes  
**Apple Identifier:** `is.workflow.actions.filter.notes`  
**Returns:** `List<AnyContent>`  

Get notes from the Notes library, sorted by sortBy in orderBy order, up to limit notes. Preserves the original upstream three-argument API. Use filterNotesNative for the separate explicit native predicate contract.

```cherri
filterNotes(sortBy?: Text, orderBy?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | Creation Date, Folder, Last Modified Date, Name, Random |
| `orderBy` | `Text` | No | - | `WFContentItemSortOrder` | Latest First, Oldest First, A to Z, Z to A, Ascending, Descending |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterNotesNative`

**Title:** Find Notes  
**Apple Identifier:** `is.workflow.actions.filter.notes`  
**Returns:** `AnyContent`  

Finds Notes using a compile-time predicate table. Optional native fields remain omitted unless supplied; compoundType is 0 for Any or 1 for All.

```cherri
filterNotesNative(filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limitEnabled?: Bool, limitNumber?: Number, compoundType?: Text, source?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | Creation Date, Folder, Last Modified Date, Name, Random |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limitEnabled` | `Bool` | No | - | `WFContentItemLimitEnabled` | - |
| `limitNumber` | `Number` | No | - | `WFContentItemLimitNumber` | - |
| `compoundType` | `Text` | No | - | `WFCompoundType` | 0, 1 |
| `source` | `Text` | No | - | `WFContentItemInputParameter` | Library |

**App Intent:** `NoteEntity` (Bundle: `com.apple.mobilenotes`)

---

### `flipPreviewDocuments`

**Title:** Flip Preview Documents  
**Apple Identifier:** `com.apple.Preview.FlipIntent`  
**Returns:** `AnyContent`  

Authors the native Preview FlipIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
flipPreviewDocuments(documents: List<AnyContent>, horizontally: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `documents` | `List<AnyContent>` | Yes | - | `documents` | - |
| `horizontally` | `Bool` | Yes | - | `horizontally` | - |

**App Intent:** `FlipIntent` (Bundle: `com.apple.Preview`)

---

### `getDropboxFile`

**Title:** Get Dropbox File  
**Apple Identifier:** `is.workflow.actions.dropbox.open`  
**Returns:** `AnyContent`  

Gets files from Dropbox. Set showDocumentPicker to false and supply path to retrieve a file directly. Select Multiple applies to the picker; Error If Not Found applies to a path. Omitted fields stay absent; Apple's defaults are picker on, multiple selection off, and error if not found on. Requires a Dropbox account configured in Shortcuts.

```cherri
getDropboxFile(showDocumentPicker?: Bool, selectMultiple?: Bool, path?: Text, initialPath?: Text, errorIfNotFound?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `showDocumentPicker` | `Bool` | No | - | `WFShowFilePicker` | - |
| `selectMultiple` | `Bool` | No | - | `SelectMultiple` | - |
| `path` | `Text` | No | - | `WFGetFilePath` | - |
| `initialPath` | `Text` | No | - | `WFGetFileInitialDirectoryPath` | - |
| `errorIfNotFound` | `Bool` | No | - | `WFFileErrorIfNotFound` | - |

---

### `getEvernoteNoteLink`

**Title:** Get Evernote Note Link  
**Apple Identifier:** `is.workflow.actions.evernote.getlink`  
**Returns:** `AnyContent`  

Gets links for native Evernote note references. inAppLink true requests an evernote:// link; omission preserves Apple's false default. notes accepts a note variable or an earlier note result, not a fabricated note name or dictionary.

```cherri
getEvernoteNoteLink(notes: AnyContent, inAppLink?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `notes` | `AnyContent` | Yes | - | `WFInput` | - |
| `inAppLink` | `Bool` | No | - | `WFEvernoteShareInAppLink` | - |

---

### `getEvernoteNotes`

**Title:** Get Evernote Notes  
**Apple Identifier:** `is.workflow.actions.evernote.get`  
**Returns:** `AnyContent`  

Gets recent native Evernote notes, optionally filtering their titles and specifying a count. Omitted count preserves Apple's default of one. Notebook and tag criteria remain available through exact native import.

```cherri
getEvernoteNotes(title?: Text, count?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `title` | `Text` | No | - | `WFEvernoteNotesTitleSearch` | - |
| `count` | `Number` | No | - | `WFEvernoteNotesCount` | - |

---

### `getFileFromFolder`

**Title:** Get File From Folder  
**Apple Identifier:** `is.workflow.actions.documentpicker.open`  

Get a file from a folder. Prepend path with a `~` to access the home folder on macOS.

```cherri
getFileFromFolder(folder: Text, path: Text, errorIfNotFound?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `folder` | `Text` | Yes | - | `` | - |
| `path` | `Text` | Yes | - | `WFGetFilePath` | - |
| `errorIfNotFound` | `Bool` | No | `true` | `WFFileErrorIfNotFound` | - |

---

### `getPreviewPages`

**Title:** Get Pages in Preview Documents  
**Apple Identifier:** `com.apple.Preview.GetPagesIntent`  
**Returns:** `AnyContent`  

Authors the native Preview GetPagesIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
getPreviewPages(pageSelector: Text, pages?: List<AnyContent>, documents: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `pageSelector` | `Text` | Yes | - | `pageSelector` | current, previous, next, first, last, all, specific |
| `pages` | `List<AnyContent>` | No | - | `pages` | - |
| `documents` | `List<AnyContent>` | Yes | - | `documents` | - |

**App Intent:** `GetPagesIntent` (Bundle: `com.apple.Preview`)

---

### `insertPreviewPages`

**Title:** Insert Pages in Preview  
**Apple Identifier:** `com.apple.Preview.InsertPageIntent`  

Authors the native Preview InsertPageIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
insertPreviewPages(files: List<AnyContent>, isAfter: Bool, page: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `files` | `List<AnyContent>` | Yes | - | `files` | - |
| `isAfter` | `Bool` | Yes | - | `isAfter` | - |
| `page` | `AnyContent` | Yes | - | `page` | - |

**App Intent:** `InsertPageIntent` (Bundle: `com.apple.Preview`)

---

### `labelFile`

**Title:** Label File  
**Apple Identifier:** `is.workflow.actions.file.label`  

Label a file.

```cherri
labelFile(file: AnyContent, color: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFInput` | - |
| `color` | `Text` | Yes | - | `` | none, red, orange, yellow, green, blue, purple, gray |

---

### `openBook`

**Title:** Open Book  
**Apple Identifier:** `com.apple.iBooksX.OpenBookIntent`  
**Returns:** `Void`  

Opens a book in Books. `target` is expected to be a book reference.

```cherri
openBook(target?: AnyContent, mode?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | No | - | `target` | - |
| `mode` | `Text` | No | - | `mode` | mostRecent, specific |

**App Intent:** `OpenBookIntent` (Bundle: `com.apple.iBooksX`)

---

### `openBookTableOfContents`

**Title:** Open Table of Contents  
**Apple Identifier:** `com.apple.iBooksX.OpenTableOfContentsIntent`  

Opens the table of contents for a supplied Books book reference.

```cherri
openBookTableOfContents(book: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `book` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenTableOfContentsIntent` (Bundle: `com.apple.iBooksX`)

---

### `openBooksCollection`

**Title:** Open Books Collection  
**Apple Identifier:** `com.apple.iBooksX.OpenDefaultCollectionIntent`  

Opens a built-in collection in Books.

```cherri
openBooksCollection(target: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `Text` | Yes | - | `target` | libraryAll, wantToRead, finished, books, audiobooks, pdfs, mySamples, downloaded |

**App Intent:** `OpenDefaultCollectionIntent` (Bundle: `com.apple.iBooksX`)

---

### `openBooksView`

**Title:** Open Books View  
**Apple Identifier:** `com.apple.iBooksX.OpenTabBarItemIntent`  

Opens a view in Books.

```cherri
openBooksView(target: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `Text` | Yes | - | `target` | home, library, bookStore, audiobookStore, search, manga |

**App Intent:** `OpenTabBarItemIntent` (Bundle: `com.apple.iBooksX`)

---

### `openInGoodReader`

**Title:** Open in GoodReader  
**Apple Identifier:** `is.workflow.actions.goodreader.open`  
**Returns:** `AnyContent`  

Passes a native file reference to GoodReader, retaining the native input passthrough. Requires the installed GoodReader app and a compatible host; compiling this action does not open the app or send a file.

```cherri
openInGoodReader(file: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `openNotesTopLevelFolder`

**Title:** Open Notes Top-Level Folder  
**Apple Identifier:** `com.apple.Notes.OpenTopLevelFolderLinkAction`  

Opens a built-in top-level folder in Notes.

```cherri
openNotesTopLevelFolder(target: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `Text` | Yes | - | `target` | callNotes, mathNotes, quickNotes, sharedWithYou |

**App Intent:** `OpenTopLevelFolderLinkAction` (Bundle: `com.apple.Notes`)

---

### `openNotesView`

**Title:** Open Notes View  
**Apple Identifier:** `com.apple.Notes.OpenAppLocationLinkAction`  

Opens the selected Notes view.

```cherri
openNotesView(target: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `Text` | Yes | - | `target` | attachmentBrowser, folderList |

**App Intent:** `OpenAppLocationLinkAction` (Bundle: `com.apple.Notes`)

---

### `openPreviewDocuments`

**Title:** Open Preview Documents  
**Apple Identifier:** `com.apple.Preview.OpenIntent`  
**Returns:** `AnyContent`  

Authors the native Preview OpenIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
openPreviewDocuments(files: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `files` | `List<AnyContent>` | Yes | - | `files` | - |

**App Intent:** `OpenIntent` (Bundle: `com.apple.Preview`)

---

### `openPrintCenter`

**Title:** Open Print Center  
**Apple Identifier:** `com.apple.printcenter.LaunchPrintCenterAppIntent`  
```cherri
openPrintCenter(target: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `Text` | Yes | - | `target` | launch |

**App Intent:** `LaunchPrintCenterAppIntent` (Bundle: `com.apple.printcenter`)

---

### `openTipsCollection`

**Title:** Open Collection  
**Apple Identifier:** `com.apple.helpviewer.CollectionOpenIntent`  
```cherri
openTipsCollection(collection: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `collection` | `AnyContent` | Yes | - | `collection` | - |

**App Intent:** `CollectionOpenIntent` (Bundle: `com.apple.helpviewer`)

---

### `playAudiobook`

**Title:** Play Audiobook  
**Apple Identifier:** `com.apple.iBooksX.PlayAudiobookIntent`  
**Returns:** `Void`  

Plays an audiobook in Books. `target` is expected to be a book or audiobook reference.

```cherri
playAudiobook(target?: AnyContent, mode?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | No | - | `target` | - |
| `mode` | `Text` | No | - | `mode` | mostRecent, specific |

**App Intent:** `PlayAudiobookIntent` (Bundle: `com.apple.iBooksX`)

---

### `printDocuments`

**Title:** Print Documents  
**Apple Identifier:** `com.apple.printcenter.PrintDocuments`  
```cherri
printDocuments(printer: AnyContent, documents?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `printer` | `AnyContent` | Yes | - | `printer` | - |
| `documents` | `AnyContent` | No | - | `documents` | - |

**App Intent:** `PrintDocuments` (Bundle: `com.apple.printcenter`)

---

### `removePreviewBackground`

**Title:** Remove Image Background in Preview  
**Apple Identifier:** `com.apple.Preview.RemoveBackgroundIntent`  
**Returns:** `AnyContent`  

Authors the native Preview RemoveBackgroundIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
removePreviewBackground(documents: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `documents` | `List<AnyContent>` | Yes | - | `documents` | - |

**App Intent:** `RemoveBackgroundIntent` (Bundle: `com.apple.Preview`)

---

### `resizePreviewDocuments`

**Title:** Resize Preview Documents  
**Apple Identifier:** `com.apple.Preview.ResizeIntent`  
**Returns:** `AnyContent`  

Authors the native Preview ResizeIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
resizePreviewDocuments(documents: List<AnyContent>, width?: Number, height?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `documents` | `List<AnyContent>` | Yes | - | `documents` | - |
| `width` | `Number` | No | - | `width` | - |
| `height` | `Number` | No | - | `height` | - |

**App Intent:** `ResizeIntent` (Bundle: `com.apple.Preview`)

---

### `revealPreviewDocument`

**Title:** Reveal Preview Document  
**Apple Identifier:** `com.apple.Preview.RevealDocumentIntent`  
**Returns:** `AnyContent`  

Authors the native Preview RevealDocumentIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
revealPreviewDocument(target: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `RevealDocumentIntent` (Bundle: `com.apple.Preview`)

---

### `revealPreviewPage`

**Title:** Reveal Preview Page  
**Apple Identifier:** `com.apple.Preview.RevealPageIntent`  
**Returns:** `AnyContent`  

Authors the native Preview RevealPageIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
revealPreviewPage(target: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `RevealPageIntent` (Bundle: `com.apple.Preview`)

---

### `rotatePreviewDocuments`

**Title:** Rotate Preview Documents  
**Apple Identifier:** `com.apple.Preview.RotateIntent`  
**Returns:** `AnyContent`  

Authors the native Preview RotateIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
rotatePreviewDocuments(documents: List<AnyContent>, isClockwise: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `documents` | `List<AnyContent>` | Yes | - | `documents` | - |
| `isClockwise` | `Bool` | Yes | - | `isClockwise` | - |

**App Intent:** `RotateIntent` (Bundle: `com.apple.Preview`)

---

### `rotatePreviewPages`

**Title:** Rotate Preview Pages  
**Apple Identifier:** `com.apple.Preview.RotatePageIntent`  
**Returns:** `AnyContent`  

Authors the native Preview RotatePageIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
rotatePreviewPages(pages: List<AnyContent>, isClockwise: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `pages` | `List<AnyContent>` | Yes | - | `pages` | - |
| `isClockwise` | `Bool` | Yes | - | `isClockwise` | - |

**App Intent:** `RotatePageIntent` (Bundle: `com.apple.Preview`)

---

### `savePreviewDocuments`

**Title:** Save Preview Documents  
**Apple Identifier:** `com.apple.Preview.SaveIntent`  
**Returns:** `AnyContent`  

Authors the native Preview SaveIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
savePreviewDocuments(documents: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `documents` | `List<AnyContent>` | Yes | - | `documents` | - |

**App Intent:** `SaveIntent` (Bundle: `com.apple.Preview`)

---

### `searchBooks`

**Title:** Search Books  
**Apple Identifier:** `com.apple.iBooksX.SearchBooksIntent`  

Searches Books by title or author.

```cherri
searchBooks(search: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `search` | `Text` | Yes | - | `searchPhrase` | - |

**App Intent:** `SearchBooksIntent` (Bundle: `com.apple.iBooksX`)

---

### `searchInAppStore`

**Title:** Search App Store  
**Apple Identifier:** `com.apple.AppStore.SystemSearchIntent`  
```cherri
searchInAppStore(criteria: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `criteria` | `Text` | Yes | - | `criteria` | - |

**App Intent:** `SystemSearchIntent` (Bundle: `com.apple.AppStore`)

---

### `searchJournalEntries`

**Title:** Search Entries  
**Apple Identifier:** `com.apple.journal.SearchEntriesIntent`  

Searches entries in Journal. Available on iOS 18 and macOS 26 or later. Unavailable on tvOS, visionOS and watchOS.

```cherri
searchJournalEntries(criteria: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `criteria` | `Text` | Yes | - | `criteria` | - |

**App Intent:** `SearchEntriesIntent` (Bundle: `com.apple.journal`)

---

### `searchPreviewDocuments`

**Title:** Search Preview Documents  
**Apple Identifier:** `com.apple.Preview.SearchIntent`  

Authors the native Preview SearchIntent. Document/page entities and files use qualified supplied references; their arrays also accept an explicit empty array. Page selectors and export types follow the original Preview enums. Page-number text arrays preserve the native zero/multiple-value array and singleton text encodings. Numeric dimensions retain integers or fractional values. Omitted optional parameters remain absent. Compilation does not launch Preview, read or modify user documents, or execute the action. Native parameter-state qualification does not establish provider execution or runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
searchPreviewDocuments(documents: List<AnyContent>, criteria: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `documents` | `List<AnyContent>` | Yes | - | `documents` | - |
| `criteria` | `Text` | Yes | - | `criteria` | - |

**App Intent:** `SearchIntent` (Bundle: `com.apple.Preview`)

---

### `setAudiobookSleepTimer`

**Title:** Set Audiobook Sleep Timer  
**Apple Identifier:** `com.apple.iBooksX.AudiobookSleepTimerIntent`  

Sets the audiobook sleep timer in Books. A custom duration uses a finite, nonnegative literal quantity in minutes, such as qty(15, "min"). Omitting duration leaves the original field unset.

```cherri
setAudiobookSleepTimer(option: Text, duration?: Quantity, show?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `option` | `Text` | Yes | - | `option` | timerOff, timerWhenCurrentChapterEnds, timerCustom |
| `duration` | `Quantity` | No | - | `duration` | min |
| `show` | `Bool` | No | - | `ShowWhenRun` | - |

**App Intent:** `AudiobookSleepTimerIntent` (Bundle: `com.apple.iBooksX`)

---

### `setNotesParagraphStyle`

**Title:** Set Notes Paragraph Style  
**Apple Identifier:** `com.apple.Notes.SetParagraphStyleLinkAction`  

Changes the paragraph style of selected text in Notes.

```cherri
setNotesParagraphStyle(style: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `style` | `Text` | Yes | - | `paragraphStyle` | title, heading, subheading, body, fixedWidth, caption, listBullet, listDash, listNumbered, listTodo |

**App Intent:** `SetParagraphStyleLinkAction` (Bundle: `com.apple.Notes`)

---

### `startNotesAudioRecording`

**Title:** Start Audio Recording  
**Apple Identifier:** `com.apple.Notes.StartRecordingLinkAction`  

Opens the audio details screen to record audio in Notes.

```cherri
startNotesAudioRecording()
```

**App Intent:** `StartRecordingLinkAction` (Bundle: `com.apple.Notes`)

---

### `turnBookPage`

**Title:** Turn Book Page  
**Apple Identifier:** `com.apple.iBooksX.BookReaderNavigatePagesIntent`  

Turns a page in the open book. Omit the direction to use the Books default.

```cherri
turnBookPage(direction?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `direction` | `Text` | No | - | `direction` | next, previous |

**App Intent:** `BookReaderNavigatePagesIntent` (Bundle: `com.apple.iBooksX`)

---

## Module: General

### `DNDOff`

**Title:** Turn Off Do Not Disturb  
**Apple Identifier:** `is.workflow.actions.dnd.set`  
```cherri
DNDOff()
```

---

### `DNDOn`

**Title:** Turn On Do Not Disturb  
**Apple Identifier:** `is.workflow.actions.dnd.set`  

Optionally set until with optional arguments for time or event.

```cherri
DNDOn(until?: Text = "Turned Off", time?: Text, event?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `until` | `Text` | No | `Turned Off` | `AssertionType` | Turned Off, Time, I Leave, Event Ends |
| `time` | `Text` | No | - | `Time` | - |
| `event` | `AnyContent` | No | - | `Event` | - |

---

### `addCalendar`

**Title:** Add Calendar  
**Apple Identifier:** `is.workflow.actions.addnewcalendar`  

Create a calendar with `name`.

```cherri
addCalendar(name: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `CalendarName` | - |

---

### `addEvent`

**Title:** Add Event  
**Apple Identifier:** `is.workflow.actions.addnewevent`  

Add a new calendar event. Omit showWhenRun to use the native Show Compose Sheet default (true).

```cherri
addEvent(title: Text, startDate?: AnyContent, endDate?: AnyContent, allDay?: Bool, location?: Text, calendar?: AnyContent, notes?: Text, alertTime?: Text, alertCustomTime?: AnyContent, showWhenRun?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `title` | `Text` | Yes | - | `WFCalendarItemTitle` | - |
| `startDate` | `AnyContent` | No | - | `WFCalendarItemStartDate` | - |
| `endDate` | `AnyContent` | No | - | `WFCalendarItemEndDate` | - |
| `allDay` | `Bool` | No | - | `WFCalendarItemAllDay` | - |
| `location` | `Text` | No | - | `WFCalendarItemLocation` | - |
| `calendar` | `AnyContent` | No | - | `WFCalendarDescriptor` | - |
| `notes` | `Text` | No | - | `WFCalendarItemNotes` | - |
| `alertTime` | `Text` | No | - | `WFAlertTime` | - |
| `alertCustomTime` | `AnyContent` | No | - | `WFAlertCustomTime` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

---

### `addItemToList`

**Title:** Add to List  
**Apple Identifier:** `is.workflow.actions.additemtolist`  
**Returns:** `AnyContent`  

Add an item to a list or variable.

```cherri
addItemToList(item: AnyContent, list: AnyContent, position?: Text = "End", index?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `item` | `AnyContent` | Yes | - | `WFListItem` | - |
| `list` | `AnyContent` | Yes | - | `WFListVariable` | - |
| `position` | `Text` | No | `End` | `WFInsertPosition` | End, Beginning, Index |
| `index` | `Number` | No | - | `WFItemIndex` | - |

---

### `addListItem`

**Title:** Add List Item  
**Apple Identifier:** `is.workflow.actions.additemtolist`  
**Returns:** `List<AnyContent>`  

Returns a new list with `item` added to the end of `list`. The original `list` does not change.

```cherri
addListItem(list: AnyContent, item: Text) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `WFListVariable` | - |
| `item` | `Text` | Yes | - | `WFListItem` | - |

---

### `addQuickReminder`

**Title:** Add Quick Reminder  
**Apple Identifier:** `is.workflow.actions.addquickreminder`  
```cherri
addQuickReminder()
```

---

### `addReminder`

**Title:** Add Reminder  
**Apple Identifier:** `is.workflow.actions.addnewreminder`  

Add a new reminder.

```cherri
addReminder(title: Text, alert?: Bool, list?: AnyContent, alertCondition?: Text, alertLocation?: AnyContent, alertPerson?: AnyContent, alertRadius?: Text, alertTime?: AnyContent, priority?: Text = "None", urgent?: Bool = false, flagged?: Bool = false, url?: Text, images?: AnyContent, parentTask?: AnyContent, tags?: Text, notes?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `title` | `Text` | Yes | - | `WFCalendarItemTitle` | - |
| `alert` | `Bool` | No | - | `WFAlertEnabled` | - |
| `list` | `AnyContent` | No | - | `WFCalendarDescriptor` | - |
| `alertCondition` | `Text` | No | - | `WFAlertCondition` | When I Arrive, When I Leave, At Time, When Arriving, When Leaving, When Messaging |
| `alertLocation` | `AnyContent` | No | - | `WFAlertLocation` | - |
| `alertPerson` | `AnyContent` | No | - | `WFAlertPerson` | - |
| `alertRadius` | `Text` | No | - | `WFAlertLocationRadius` | - |
| `alertTime` | `AnyContent` | No | - | `WFAlertCustomTime` | - |
| `priority` | `Text` | No | `None` | `WFPriority` | None, Low, Medium, High |
| `urgent` | `Bool` | No | `false` | `WFUrgent` | - |
| `flagged` | `Bool` | No | `false` | `WFFlag` | - |
| `url` | `Text` | No | - | `WFURL` | - |
| `images` | `AnyContent` | No | - | `WFImages` | - |
| `parentTask` | `AnyContent` | No | - | `WFParentTask` | - |
| `tags` | `Text` | No | - | `WFTags` | - |
| `notes` | `Text` | No | - | `WFCalendarItemNotes` | - |

---

### `addToBooks`

**Title:** Add to Books  
**Apple Identifier:** `com.apple.iBooksX.openin`  

Add `input` to books. `input` is expected to be a PDF or epub file.

```cherri
addToBooks(input: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `BooksInput` | - |

---

### `addToGIF`

**Title:** Add To GIF  
**Apple Identifier:** `is.workflow.actions.addframetogif`  

Add a frame to a GIF.

```cherri
addToGIF(image: AnyContent, gif: AnyContent, delay?: Text = "0.25", autoSize?: Bool = true, width?: Text, height?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFImage` | - |
| `gif` | `AnyContent` | Yes | - | `WFInputGIF` | - |
| `delay` | `Text` | No | `0.25` | `WFGIFDelayTime` | - |
| `autoSize` | `Bool` | No | `true` | `WFGIFAutoSize` | - |
| `width` | `Text` | No | - | `WFGIFManualSizeWidth` | - |
| `height` | `Text` | No | - | `WFGIFManualSizeHeight` | - |

---

### `addToMusic`

**Title:** Add to Music  
**Apple Identifier:** `is.workflow.actions.addtoplaylist`  

Add music to library.

```cherri
addToMusic(songs: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `songs` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `addToPlaylist`

**Title:** Add to Playlist  
**Apple Identifier:** `is.workflow.actions.addtoplaylist`  
```cherri
addToPlaylist(playlistName: Text, songs: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `playlistName` | `Text` | Yes | - | `WFPlaylistName` | - |
| `songs` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `addWeatherLocation`

**Title:** Add Location to List  
**Apple Identifier:** `com.apple.weather.AddSavedLocationIntent`  

Add a location to Weather app.

```cherri
addWeatherLocation(location: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `placemark` | - |

**App Intent:** `AddSavedLocationIntent` (Bundle: `com.apple.weather`)

---

### `addWorldClock`

**Title:** Add City  
**Apple Identifier:** `com.apple.clock.AddWorldClockIntent`  

Adds `city` to the world clock.

```cherri
addWorldClock(city: Text, showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `city` | `Text` | Yes | - | `` | - |
| `showWhenRun` | `Bool` | No | `true` | `OpenWhenRun` | - |

**App Intent:** `AddWorldClockIntent` (Bundle: `com.apple.clock`)

---

### `adjustDate`

**Title:** Adjust Date  
**Apple Identifier:** `is.workflow.actions.adjustdate`  
**Returns:** `Date`  

Adjust a date or get the start of a time period.

```cherri
adjustDate(date: Date, operation: Text, unit?: Quantity) -> Date
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `date` | `Date` | Yes | - | `WFDate` | - |
| `operation` | `Text` | Yes | - | `WFAdjustOperation` | Add, Subtract, Get Start of Minute, Get Start of Hour, Get Start of Day, Get Start of Week, Get Start of Month, Get Start of Year |
| `unit` | `Quantity` | No | - | `WFDuration` | sec, min, hr, days, weeks, months, yr |

---

### `adjustTextTone`

**Title:** Adjust Text Tone  
**Apple Identifier:** `com.apple.WritingTools.WritingToolsAppIntentsExtension.AdjustToneIntent`  
**Returns:** `Text`  

Adjust the tone of the text using Apple Intelligence Writing Tools.

```cherri
adjustTextTone(text: Text, tone: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |
| `tone` | `Text` | Yes | - | `tone` | friendly, professional, concise |

---

### `airdrop`

**Title:** AirDrop  
**Apple Identifier:** `is.workflow.actions.airdropdocument`  

Prompt the user to AirDrop `input`.

```cherri
airdrop(input: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `alert`

**Title:** Alert  
**Apple Identifier:** `is.workflow.actions.alert`  
**Returns:** `Void`  

Shows an alert with text and optional title and an OK button to proceed.

```cherri
alert(alert: Text, title?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `alert` | `Text` | Yes | - | `WFAlertActionMessage` | - |
| `title` | `Text` | No | - | `WFAlertActionTitle` | - |

---

### `alternatingCase`

**Title:** Alternating Case  
**Apple Identifier:** `is.workflow.actions.text.changecase`  
**Returns:** `Text`  

Capitalizes the text with alternating case.

```cherri
alternatingCase(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `appendDropboxFile`

**Title:** Append to Dropbox File  
**Apple Identifier:** `is.workflow.actions.dropbox.appendfile`  

Append text to a Dropbox text file at `filePath`. Requires user to setup Dropbox account in Shortcuts app.

```cherri
appendDropboxFile(filePath: Text, input: Text, onNewLine?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `filePath` | `Text` | Yes | - | `WFFilePath` | - |
| `input` | `Text` | Yes | - | `WFInput` | - |
| `onNewLine` | `Bool` | No | `true` | `WFAppendOnNewLine` | - |

---

### `appendNote`

**Title:** Append Note  
**Apple Identifier:** `is.workflow.actions.appendnote`  

Append text to a note.

```cherri
appendNote(note: Text, input: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `note` | `Text` | Yes | - | `WFNote` | - |
| `input` | `Text` | Yes | - | `WFInput` | - |

---

### `appendNoteSection`

**Title:** Append Note Section  
**Apple Identifier:** `is.workflow.actions.appendnote`  

Append text to the `section` of a note.

```cherri
appendNoteSection(note: Text, section: Text, input: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `note` | `Text` | Yes | - | `WFNote` | - |
| `section` | `Text` | Yes | - | `section` | - |
| `input` | `Text` | Yes | - | `WFInput` | - |

**App Intent:** `AppendToNoteLinkAction` (Bundle: `com.apple.Notes`)

---

### `appendToFile`

**Title:** Append File  
**Apple Identifier:** `is.workflow.actions.file.append`  

Append text to a file.

```cherri
appendToFile(filePath: Text, text: AnyContent, newLine?: Bool = true, targetFile?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `filePath` | `Text` | Yes | - | `WFFilePath` | - |
| `text` | `AnyContent` | Yes | - | `WFInput` | - |
| `newLine` | `Bool` | No | `true` | `WFAppendOnNewLine` | - |
| `targetFile` | `AnyContent` | No | - | `WFFile` | - |

---

### `askChatGPT`

**Title:** Ask Chat GPT  
**Apple Identifier:** `is.workflow.actions.askllm`  

Ask Chat GPT using a prompt. Follow up will open a follow-up prompt to the model.

```cherri
askChatGPT(prompt: Text, followUp?: Bool = false, resultType?: Text = "Automatic")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | Yes | - | `WFLLMPrompt` | - |
| `followUp` | `Bool` | No | `false` | `FollowUp` | - |
| `resultType` | `Text` | No | `Automatic` | `WFGenerativeResultType` | Text, Number, Date, Boolean, List, Dictionary |

---

### `askCloudLLM`

**Title:** Ask Private Cloud Compute LLM  
**Apple Identifier:** `is.workflow.actions.askllm`  

Ask a private cloud compute LLM using a prompt. Follow up will open a follow-up prompt to the model.

```cherri
askCloudLLM(prompt: Text, followUp?: Bool = false, resultType?: Text = "Automatic")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | Yes | - | `WFLLMPrompt` | - |
| `followUp` | `Bool` | No | `false` | `FollowUp` | - |
| `resultType` | `Text` | No | `Automatic` | `WFGenerativeResultType` | Text, Number, Date, Boolean, List, Dictionary |

---

### `askDeviceModel`

**Title:** Ask On-Device Model  
**Apple Identifier:** `is.workflow.actions.askllm`  

Ask an On-Device LLM using a prompt. Follow up will open a follow-up prompt to the model.

```cherri
askDeviceModel(prompt: Text, followUp?: Bool = false, resultType?: Text = "Automatic")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | Yes | - | `WFLLMPrompt` | - |
| `followUp` | `Bool` | No | `false` | `FollowUp` | - |
| `resultType` | `Text` | No | `Automatic` | `WFGenerativeResultType` | Text, Number, Date, Boolean, List, Dictionary |

---

### `askLLM`

**Title:** Ask LLM  
**Apple Identifier:** `is.workflow.actions.askllm`  

Ask a Cloud AI model using a prompt. Follow up will open a follow-up prompt to the model.

```cherri
askLLM(prompt: Text, model?: Text = "Private Cloud Compute", followUp?: Bool = false, resultType?: Text = "Automatic")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | Yes | - | `WFLLMPrompt` | - |
| `model` | `Text` | No | `Private Cloud Compute` | `WFLLMModel` | Private Cloud Compute, Apple Intelligence on Device, ChatGPT |
| `followUp` | `Bool` | No | `false` | `FollowUp` | - |
| `resultType` | `Text` | No | `Automatic` | `WFGenerativeResultType` | Text, Number, Date, Boolean, List, Dictionary |

---

### `askModel`

**Title:** Ask Cloud Model  
**Apple Identifier:** `is.workflow.actions.askllm`  

Ask a Private Cloud AI model using a prompt. Follow up will open a follow-up prompt to the model. Allow search uses Broad World Knowledge, allowing the model to search the web for up-to-date information.

```cherri
askModel(prompt: Text, followUp?: Bool = false, allowSearch?: Bool = false, resultType?: Text = "Automatic")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | Yes | - | `WFLLMPrompt` | - |
| `followUp` | `Bool` | No | `false` | `FollowUp` | - |
| `allowSearch` | `Bool` | No | `false` | `WFAllowWebSearch` | - |
| `resultType` | `Text` | No | `Automatic` | `WFGenerativeResultType` | Text, Number, Date, Boolean, List, Dictionary |

---

### `askProModel`

**Title:** Ask Cloud Pro Model  
**Apple Identifier:** `is.workflow.actions.askllm`  

Ask a Private Cloud Pro AI model with increased reasoning using a prompt. May require subscription. Follow up will open a follow-up prompt to the model. Allow search uses Broad World Knowledge, allowing the model to search the web for up-to-date information.

```cherri
askProModel(prompt: Text, followUp?: Bool = false, allowSearch?: Bool = false, resultType?: Text = "Automatic")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | Yes | - | `WFLLMPrompt` | - |
| `followUp` | `Bool` | No | `false` | `FollowUp` | - |
| `allowSearch` | `Bool` | No | `false` | `WFAllowWebSearch` | - |
| `resultType` | `Text` | No | `Automatic` | `WFGenerativeResultType` | Text, Number, Date, Boolean, List, Dictionary |

---

### `base64Decode`

**Title:** Base 64 Decode  
**Apple Identifier:** `is.workflow.actions.base64encode`  
**Returns:** `AnyContent`  

Base 64 decodes input.

```cherri
base64Decode(input: AnyContent, lineBreakMode?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |
| `lineBreakMode` | `Text` | No | - | `WFBase64LineBreakMode` | - |

---

### `base64Encode`

**Title:** Base 64 Encode  
**Apple Identifier:** `is.workflow.actions.base64encode`  
**Returns:** `Text`  

Base 64 encodes input.

```cherri
base64Encode(encodeInput: AnyContent, lineBreakMode?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `encodeInput` | `AnyContent` | Yes | - | `WFInput` | - |
| `lineBreakMode` | `Text` | No | - | `WFBase64LineBreakMode` | - |

---

### `calculate`

**Title:** Calculate  
**Apple Identifier:** `is.workflow.actions.math`  
**Returns:** `Number`  

Perform various calculation operations using one or two operands.

```cherri
calculate(operation: Text, operandOne: Number, operandTwo?: Number) -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `WFScientificMathOperation` | cos(x), ln(x), x^3, x^y, x^2, х^3, x^у, e^x, 10^x, In(x), log(x), √x, ∛x, x!, sin(x), cos(X), tan(x), abs(x), Modulus |
| `operandOne` | `Number` | Yes | - | `WFInput` | - |
| `operandTwo` | `Number` | No | - | `WFScientificMathOperand` | - |

---

### `call`

**Title:** Call  
**Apple Identifier:** `com.apple.mobilephone.call`  

Call a contact.

```cherri
call(contact: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contact` | `AnyContent` | Yes | - | `WFCallContact` | - |

---

### `cancelTimer`

**Title:** Cancel Timer  
**Apple Identifier:** `com.apple.clock.CancelTimerIntent`  

Cancels the current timer.

```cherri
cancelTimer()
```

**App Intent:** `CancelTimerIntent` (Bundle: `com.apple.clock`)

---

### `capitalize`

**Title:** Capitalize  
**Apple Identifier:** `is.workflow.actions.text.changecase`  
**Returns:** `Text`  

Capitalizes the text with sentence case.

```cherri
capitalize(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `capitalizeAll`

**Title:** Capitalize All  
**Apple Identifier:** `is.workflow.actions.text.changecase`  
**Returns:** `Text`  

Capitalizes every word in the text.

```cherri
capitalizeAll(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `ceil`

**Title:** Round Up  
**Apple Identifier:** `is.workflow.actions.round`  
**Returns:** `Number`  

Always round a number up to a specified rounding place.

```cherri
ceil(number: Number, roundTo?: Text = "Ones Place", powerOfTen?: Number) -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `number` | `Number` | Yes | - | `WFInput` | - |
| `roundTo` | `Text` | No | `Ones Place` | `WFRoundTo` | 10 ^, Hundred Millionths, Hundred Thousandths, Hundreds Place, Ones Place, Ten Millionths, Ten Thousandths, Tens Place, Millions, Hundred Thousands, Ten Thousands, Thousands, Hundreds, Tens, Integer, Tenths, Hundredths, Thousandths, Ten-Thousandths, Hundred-Thousandths, Millionths, Ten-Millionths, Hundred-Millionths, Billionths, 10^ |
| `powerOfTen` | `Number` | No | - | `TenToThePowerOf` | - |

---

### `chooseFromList`

**Title:** Choose from List  
**Apple Identifier:** `is.workflow.actions.choosefromlist`  

Prompts the user to choose from a list.

```cherri
chooseFromList(list: AnyContent, prompt?: Text, selectMultiple?: Bool = false, selectAll?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `WFInput` | - |
| `prompt` | `Text` | No | - | `WFChooseFromListActionPrompt` | - |
| `selectMultiple` | `Bool` | No | `false` | `WFChooseFromListActionSelectMultiple` | - |
| `selectAll` | `Bool` | No | `false` | `WFChooseFromListActionSelectAll` | - |

---

### `clearUpNext`

**Title:** Clear Up Next  
**Apple Identifier:** `is.workflow.actions.clearupnext`  

Clear the queue.

```cherri
clearUpNext()
```

---

### `combineImages`

**Title:** Combine Images  
**Apple Identifier:** `is.workflow.actions.image.combine`  
```cherri
combineImages(images: AnyContent, mode?: Text = "Horizontally", spacing?: Number = 0)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `images` | `AnyContent` | Yes | - | `WFInput` | - |
| `mode` | `Text` | No | `Horizontally` | `WFImageCombineMode` | Horizontally, Vertically, In a Grid |
| `spacing` | `Number` | No | `0` | `WFImageCombineSpacing` | - |

---

### `comment`

**Title:** Comment  
**Apple Identifier:** `is.workflow.actions.comment`  

Add an explicit comment.

```cherri
comment(text: Unknown)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Unknown` | Yes | - | `WFCommentActionText` | - |

---

### `confirm`

**Title:** Confirm  
**Apple Identifier:** `is.workflow.actions.alert`  

Shows an alert with text and optional title. It displays an OK button to proceed, and a cancel button that stops the Shortcut.

```cherri
confirm(alert: Text, title?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `alert` | `Text` | Yes | - | `WFAlertActionMessage` | - |
| `title` | `Text` | No | - | `WFAlertActionTitle` | - |

---

### `connectToServer`

**Title:** Connect to Server  
**Apple Identifier:** `is.workflow.actions.connecttoservers`  

Connect to file server at `url`.

```cherri
connectToServer(url: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFInput` | - |

---

### `connectedToCharger`

**Title:** Connected to Charger  
**Apple Identifier:** `is.workflow.actions.getbatterylevel`  
**Returns:** `Bool`  

Determines if the device is currently connected to a charger.

```cherri
connectedToCharger() -> Bool
```

---

### `contentGraph`

**Title:** Content Graph  
**Apple Identifier:** `is.workflow.actions.viewresult`  

Display input as a content graph.

```cherri
contentGraph(input: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `convertImage`

**Title:** Convert Image  
**Apple Identifier:** `is.workflow.actions.image.convert`  
**Returns:** `Image`  

Convert image to another format, compression quality, and/or remove metadata.

```cherri
convertImage(image: AnyContent, format: Text, quality?: Number, preserveMetadata?: Bool = true) -> Image
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |
| `format` | `Text` | Yes | - | `WFImageFormat` | JPEG, Match Input, TIFF, GIF, PNG, BMP, PDF, HEIF |
| `quality` | `Number` | No | - | `WFImageCompressionQuality` | - |
| `preserveMetadata` | `Bool` | No | `true` | `WFImagePreserveMetadata` | - |

---

### `convertTimeZone`

**Title:** Convert Time Zone  
**Apple Identifier:** `is.workflow.actions.converttimezone`  
**Returns:** `AnyContent`  

Converts a date from one time zone to another.

```cherri
convertTimeZone(date: AnyContent, sourceTimeZone: Text, destinationTimeZone: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `date` | `AnyContent` | Yes | - | `Date` | - |
| `sourceTimeZone` | `Text` | Yes | - | `SourceTimeZone` | - |
| `destinationTimeZone` | `Text` | Yes | - | `DestinationTimeZone` | - |

---

### `convertToJPEG`

**Title:** Convert to JPEG  
**Apple Identifier:** `is.workflow.actions.image.convert`  

Convert image to a JPEG.

```cherri
convertToJPEG(image: AnyContent, compressionQuality?: Number, preserveMetadata?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |
| `compressionQuality` | `Number` | No | - | `WFImageCompressionQuality` | - |
| `preserveMetadata` | `Bool` | No | `true` | `WFImagePreserveMetadata` | - |

---

### `convertToUSDZ`

**Title:** Convert to USDZ  
**Apple Identifier:** `com.apple.HydraUSDAppIntents.ConvertToUSDZ`  
```cherri
convertToUSDZ(file: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `file` | - |

---

### `correctSpelling`

**Title:** Correct Spelling  
**Apple Identifier:** `is.workflow.actions.correctspelling`  
**Returns:** `Text`  

Corrects the spelling of the provided text.

```cherri
correctSpelling(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `count`

**Title:** Count  
**Apple Identifier:** `is.workflow.actions.count`  
**Returns:** `Number`  

Returns a count of `type` of items in `input`.

```cherri
count(input: AnyContent, type?: Text = "Items") -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `Input` | - |
| `type` | `Text` | No | `Items` | `WFCountType` | Items, Characters, Words, Sentences, Lines |

---

### `createAlbum`

**Title:** Create Album  
**Apple Identifier:** `is.workflow.actions.photos.createalbum`  
```cherri
createAlbum(name: Text, images?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `AlbumName` | - |
| `images` | `AnyContent` | No | - | `WFInput` | - |

---

### `createFolder`

**Title:** Create Folder  
**Apple Identifier:** `is.workflow.actions.file.createfolder`  

Create a folder within the Shortcuts folder or within a `#ref` to a folder.

```cherri
createFolder(path: Text, folder?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `path` | `Text` | Yes | - | `WFFilePath` | - |
| `folder` | `AnyContent` | No | - | `WFFolder` | - |

---

### `createPlaylist`

**Title:** Create Playlist  
**Apple Identifier:** `is.workflow.actions.createplaylist`  

Create a new music playlist.

```cherri
createPlaylist(name: Text, author?: Text, description?: Text, items?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `WFPlaylistName` | - |
| `author` | `Text` | No | - | `WFPlaylistAuthor` | - |
| `description` | `Text` | No | - | `WFPlaylistDescription` | - |
| `items` | `AnyContent` | No | - | `WFPlaylistItems` | - |

---

### `cropImage`

**Title:** Crop Image  
**Apple Identifier:** `is.workflow.actions.image.crop`  
**Returns:** `Image`  
```cherri
cropImage(image: AnyContent, width?: AnyContent = "100", height?: AnyContent = "100", position?: Text = "Center", customPositionX?: AnyContent, customPositionY?: AnyContent) -> Image
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |
| `width` | `AnyContent` | No | `100` | `WFImageCropWidth` | - |
| `height` | `AnyContent` | No | `100` | `WFImageCropHeight` | - |
| `position` | `Text` | No | `Center` | `WFImageCropPosition` | Center, Top Left, Top Right, Bottom Left, Bottom Right, Custom |
| `customPositionX` | `AnyContent` | No | - | `WFImageCropX` | - |
| `customPositionY` | `AnyContent` | No | - | `WFImageCropY` | - |

---

### `currentDate`

**Title:** Current Date  
**Apple Identifier:** `is.workflow.actions.date`  
**Returns:** `Date`  

Get the current date.

```cherri
currentDate() -> Date
```

---

### `currentLocation`

**Title:** Current Location  
**Apple Identifier:** `is.workflow.actions.location`  

Get current user location.

```cherri
currentLocation()
```

---

### `customImageMask`

**Title:** Custom Image Mask  
**Apple Identifier:** `is.workflow.actions.image.mask`  

Mask an image with a custom image mask.

```cherri
customImageMask(image: AnyContent, customMaskImage: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |
| `customMaskImage` | `AnyContent` | Yes | - | `WFCustomMaskImage` | - |

---

### `customImageOverlay`

**Title:** Custom Image Overlay  
**Apple Identifier:** `is.workflow.actions.overlayimageonimage`  

Specify custom image overlay configuration.

```cherri
customImageOverlay(image: AnyContent, overlayImage: AnyContent, width?: Text, height?: Text, rotation?: Text = "0", opacity?: Text = "100", position?: Text = "Center", customPositionX?: Text, customPositionY?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |
| `overlayImage` | `AnyContent` | Yes | - | `WFImage` | - |
| `width` | `Text` | No | - | `WFImageWidth` | - |
| `height` | `Text` | No | - | `WFImageHeight` | - |
| `rotation` | `Text` | No | `0` | `WFRotation` | - |
| `opacity` | `Text` | No | `100` | `WFOverlayImageOpacity` | - |
| `position` | `Text` | No | `Center` | `WFImagePosition` | Center, Top Left, Top Right, Bottom Left, Bottom Right, Custom |
| `customPositionX` | `Text` | No | - | `WFImageX` | - |
| `customPositionY` | `Text` | No | - | `WFImageY` | - |

---

### `darkMode`

**Title:** Set Appearance to Dark  
**Apple Identifier:** `is.workflow.actions.appearance`  
```cherri
darkMode()
```

---

### `date`

**Title:** Date  
**Apple Identifier:** `is.workflow.actions.date`  
**Returns:** `Date`  

Create a date value from `date`. Example: October 5, 2022.

```cherri
date(date: Text) -> Date
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `date` | `Text` | Yes | - | `WFDateActionDate` | - |

---

### `define`

**Title:** Define  
**Apple Identifier:** `is.workflow.actions.showdefinition`  
**Returns:** `Text`  

Returns the definition of the word.

```cherri
define(word: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `word` | `Text` | Yes | - | `Word` | - |

---

### `deleteAlbums`

**Title:** Delete Albums  
**Apple Identifier:** `com.apple.mobileslideshow.DeleteAlbumsIntent`  

Delete albums.

```cherri
deleteAlbums(albums: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `albums` | `AnyContent` | Yes | - | `entities` | - |

**App Intent:** `DeleteAlbumsIntent` (Bundle: `com.apple.mobileslideshow`)

---

### `deleteFiles`

**Title:** Delete Files  
**Apple Identifier:** `is.workflow.actions.file.delete`  

Delete a file or multiple files.

```cherri
deleteFiles(input: AnyContent, immediately?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |
| `immediately` | `Bool` | No | `false` | `WFDeleteImmediatelyDelete` | - |

---

### `deletePhotos`

**Title:** Delete Photos  
**Apple Identifier:** `is.workflow.actions.deletephotos`  
```cherri
deletePhotos(photos: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photos` | `AnyContent` | Yes | - | `entities` | - |

---

### `deleteRemindersGroups`

**Title:** Delete Reminders Groups  
**Apple Identifier:** `com.apple.reminders.DeleteRemindersListGroupsAppIntent`  

Delete groups of reminders lists. Delete sublists also deletes the lists inside the groups.

```cherri
deleteRemindersGroups(groups: AnyContent, deleteSublists?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `groups` | `AnyContent` | Yes | - | `entities` | - |
| `deleteSublists` | `Bool` | No | - | `deleteSublists` | - |

**App Intent:** `DeleteRemindersListGroupsAppIntent` (Bundle: `com.apple.reminders`)

---

### `deleteRemindersSections`

**Title:** Delete Reminders Sections  
**Apple Identifier:** `com.apple.reminders.DeleteSectionsAppIntent`  

Delete sections of a reminders list. Delete reminders also deletes the reminders inside the sections.

```cherri
deleteRemindersSections(sections: AnyContent, deleteReminders?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `sections` | `AnyContent` | Yes | - | `entities` | - |
| `deleteReminders` | `Bool` | No | - | `deleteReminders` | - |

**App Intent:** `DeleteSectionsAppIntent` (Bundle: `com.apple.reminders`)

---

### `deleteStoredValue`

**Title:** Delete Stored Content  
**Apple Identifier:** `is.workflow.actions.deletestoredcontent`  

Delete previously stored content, optionally globally or specific to the Shortcut.

```cherri
deleteStoredValue(key: Text, global?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `key` | `Text` | Yes | - | `WFStoredContentKey` | - |
| `global` | `Bool` | No | `false` | `WFStoredContentGlobalValue` | - |

---

### `detectLanguage`

**Title:** Detect Language  
**Apple Identifier:** `is.workflow.actions.detectlanguage`  
**Returns:** `Text`  

Detect the language of the text in `input`.

```cherri
detectLanguage(input: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `Text` | Yes | - | `WFInput` | - |

---

### `dictionary`

**Title:** Dictionary  
**Apple Identifier:** `is.workflow.actions.dictionary`  
**Returns:** `Map<Text, AnyContent>`  

Make a dictionary from `items`. Use this to bind an import question to a dictionary, otherwise a dictionary literal should be used.

```cherri
dictionary(items: Map<Text, AnyContent>) -> Map<Text, AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `items` | `Map<Text, AnyContent>` | Yes | - | `WFItems` | - |

---

### `dismissSiri`

**Title:** Dismiss Siri  
**Apple Identifier:** `is.workflow.actions.dismisssiri`  

Dismisses Siri.

```cherri
dismissSiri()
```

---

### `displaySleep`

**Title:** Display Sleep  
**Apple Identifier:** `is.workflow.actions.displaysleep`  
**Returns:** `Void`  

Only puts the Mac display to sleep, device remains awake.

```cherri
displaySleep()
```

---

### `downloadURL`

**Title:** Download URL  
**Apple Identifier:** `is.workflow.actions.downloadurl`  
**Returns:** `AnyContent`  

Download the contents of a URL.

```cherri
downloadURL(url: Text, headers?: Map<Text, AnyContent>, showHeaders?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFURL` | - |
| `headers` | `Map<Text, AnyContent>` | No | - | `WFHTTPHeaders` | - |
| `showHeaders` | `Bool` | No | - | `ShowHeaders` | - |

---

### `ejectDisk`

**Title:** Eject Disk  
**Apple Identifier:** `is.workflow.actions.ejectdisk`  

Ejects a disk or mounted image.

```cherri
ejectDisk(disk: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `disk` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `encodeAudio`

**Title:** Encode Audio  
**Apple Identifier:** `is.workflow.actions.encodemedia`  

Encode audio to a different format and/or speed.

```cherri
encodeAudio(audio: AnyContent, format?: Text = "M4A", speed?: Text = "Normal")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `audio` | `AnyContent` | Yes | - | `WFMedia` | - |
| `format` | `Text` | No | `M4A` | `WFMediaAudioFormat` | M4A, AIFF |
| `speed` | `Text` | No | `Normal` | `WFMediaCustomSpeed` | 0.5X, Normal, 2X |

---

### `encodeVideo`

**Title:** Encode Video  
**Apple Identifier:** `is.workflow.actions.encodemedia`  

Encode a video to a different format, size and/or speed.

```cherri
encodeVideo(video: AnyContent, size?: Text = "Passthrough", speed?: Text = "Normal", preserveTransparency?: Bool = false, mediaSpeed?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `video` | `AnyContent` | Yes | - | `WFMedia` | - |
| `size` | `Text` | No | `Passthrough` | `WFMediaSize` | 1280x720, 1920x1080, 3840x2160, 640x480, 960x540, HEVC 1920x1080, Passthrough, 640×480, 960×540, 1280×720, 1920×1080, 3840×2160, HEVC 1920×1080, HEVC 3840x2160, ProRes 422 |
| `speed` | `Text` | No | `Normal` | `WFMediaSpeed` | 1.5X, Custom, 0.5X, Normal, 2X |
| `preserveTransparency` | `Bool` | No | `false` | `WFMediaPreserveTransparency` | - |
| `mediaSpeed` | `Number` | No | - | `WFMediaCustomSpeed` | - |

---

### `endWorkout`

**Title:** End Workout  
**Apple Identifier:** `is.workflow.actions.workout.end`  
```cherri
endWorkout()
```

---

### `enhancePhotos`

**Title:** Enhance Photos  
**Apple Identifier:** `com.apple.mobileslideshow.EnhanceIntent`  

Auto enhance photos.

```cherri
enhancePhotos(photos: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photos` | `AnyContent` | Yes | - | `assets` | - |

**App Intent:** `EnhanceIntent` (Bundle: `com.apple.mobileslideshow`)

---

### `expandURL`

**Title:** Expand URL  
**Apple Identifier:** `is.workflow.actions.url.expand`  

Get the expanded version of a URL. For instance, returns the full URL for a short URL, or the URL which a URL immediately redirects to, etc.

```cherri
expandURL(url: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `URL` | - |

---

### `extractArchive`

**Title:** Extract Archive  
**Apple Identifier:** `is.workflow.actions.unzip`  

Extract files from the archive `file`.

```cherri
extractArchive(file: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFArchive` | - |

---

### `extractImageText`

**Title:** Extract Image Text  
**Apple Identifier:** `is.workflow.actions.extracttextfromimage`  
**Returns:** `Text`  
```cherri
extractImageText(image: AnyContent, contentType?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `imageFile` | - |
| `contentType` | `Text` | No | - | `contentType` | allText, lists, tables |

---

### `facetimeCall`

**Title:** FaceTime Call  
**Apple Identifier:** `com.apple.facetime.facetime`  

Starts a FaceTime audio or video call with the contact.

```cherri
facetimeCall(contact: AnyContent, type?: Text = "Video")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contact` | `AnyContent` | Yes | - | `WFFaceTimeContact` | - |
| `type` | `Text` | No | `Video` | `WFFaceTimeType` | Video, Audio |

---

### `favoritePhotos`

**Title:** Favorite Photos  
**Apple Identifier:** `com.apple.mobileslideshow.FavoriteAssetsIntent`  

Add photos to Favorites.

```cherri
favoritePhotos(photos: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photos` | `AnyContent` | Yes | - | `assets` | - |

**App Intent:** `FavoriteAssetsIntent` (Bundle: `com.apple.mobileslideshow`)

---

### `file`

**Title:** File  
**Apple Identifier:** `is.workflow.actions.file`  
**Returns:** `AnyContent`  

Insert a `#ref` to a file.

```cherri
file(file: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFFile` | - |

---

### `fileRequest`

**Title:** File Request  
**Apple Identifier:** `is.workflow.actions.downloadurl`  

Send a `method` file request to `url` with `body` and optional `headers.

```cherri
fileRequest(url: Text, method?: Text, body?: AnyContent, headers?: Map<Text, AnyContent>, showHeaders?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFURL` | - |
| `method` | `Text` | No | - | `WFHTTPMethod` | POST, PUT, PATCH, DELETE |
| `body` | `AnyContent` | No | - | `WFRequestVariable` | - |
| `headers` | `Map<Text, AnyContent>` | No | - | `WFHTTPHeaders` | - |
| `showHeaders` | `Bool` | No | - | `ShowHeaders` | - |

---

### `fileSize`

**Title:** File Size  
**Apple Identifier:** `is.workflow.actions.format.filesize`  

Returns the size of a file.

```cherri
fileSize(file: Text, format: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `Text` | Yes | - | `WFFileSize` | - |
| `format` | `Text` | Yes | - | `WFFileSizeFormat` | Automatic, EB, GB, KB, MB, PB, TB, YB or Higher, ZB, Closest Unit, Bytes, Kilobytes, Megabytes, Gigabytes, Terabytes, Petabytes, Exabytes, Zettabytes, Yottabytes |

---

### `filterArticles`

**Title:** Filter Articles  
**Apple Identifier:** `is.workflow.actions.filter.articles`  
**Returns:** `List<AnyContent>`  

Filter articles with various filters.

```cherri
filterArticles(articles?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `articles` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterContacts`

**Title:** Filter Contacts  
**Apple Identifier:** `is.workflow.actions.filter.contacts`  
```cherri
filterContacts(contacts?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text = "A to Z", limit?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contacts` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | First Name, Middle Name, Last Name, Birthday, Prefix, Suffix, Nickname, Phonetic First Name, Phonetic Last Name, Phonetic Middle Name, Company, Job Title, Department, File Extension, Creation Date, File Path, Last Modified Date, Name, Random, Phone Numbers, Phone Number, Email Addresses, Email Address, Street Addresses, URLs, Notes, Relationship to Me, Contact Photo, File Size |
| `sortOrder` | `Text` | No | `A to Z` | `WFContentItemSortOrder` | A to Z, Z to A |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterDisplays`

**Title:** Filter Displays  
**Apple Identifier:** `is.workflow.actions.filter.displays`  
**Returns:** `List<AnyContent>`  

Filter connected displays.

```cherri
filterDisplays(displays?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `displays` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterEventAttendees`

**Title:** Filter Event Attendees  
**Apple Identifier:** `is.workflow.actions.filter.eventattendees`  
**Returns:** `List<AnyContent>`  

Filter event attendees with various filters.

```cherri
filterEventAttendees(attendees?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `attendees` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterEvents`

**Title:** Find Events  
**Apple Identifier:** `is.workflow.actions.filter.calendarevents`  
**Returns:** `List<AnyContent>`  

Filter events from calendars.

```cherri
filterEvents(events?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `events` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterImages`

**Title:** Filter Images  
**Apple Identifier:** `is.workflow.actions.filter.images`  
**Returns:** `List<AnyContent>`  

Filter images with various filters.

```cherri
filterImages(images?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `images` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterLocations`

**Title:** Filter Locations  
**Apple Identifier:** `is.workflow.actions.filter.locations`  
**Returns:** `List<AnyContent>`  

Filter locations with various filters.

```cherri
filterLocations(locations?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `locations` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterMusic`

**Title:** Filter Music  
**Apple Identifier:** `is.workflow.actions.filter.music`  
**Returns:** `List<AnyContent>`  

Filter music with various filters.

```cherri
filterMusic(music?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `music` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterPhotos`

**Title:** Find Photos  
**Apple Identifier:** `is.workflow.actions.filter.photos`  
**Returns:** `List<AnyContent>`  

Filter photos from library.

```cherri
filterPhotos(photos?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photos` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterReminders`

**Title:** Find Reminders  
**Apple Identifier:** `is.workflow.actions.filter.reminders`  
**Returns:** `List<AnyContent>`  

Filter reminders from lists.

```cherri
filterReminders(reminders?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `reminders` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `filterVPNs`

**Title:** Filter VPNs  
**Apple Identifier:** `is.workflow.actions.filter.vpns`  
**Returns:** `List<AnyContent>`  

Filter VPN configurations.

```cherri
filterVPNs(vpns?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `vpns` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `findAlbums`

**Title:** Find Albums  
**Apple Identifier:** `com.apple.mobileslideshow.AlbumEntity`  

Find albums, optionally ordered by creation date and limited.

```cherri
findAlbums(orderBy?: Text, limit?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `orderBy` | `Text` | No | - | `WFContentItemSortOrder` | Oldest First, Latest First |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

**App Intent:** `AlbumEntity` (Bundle: `com.apple.mobileslideshow`)

---

### `findConversation`

**Title:** Find Conversation  
**Apple Identifier:** `com.apple.MobileSMS.ConversationEntity`  
**Returns:** `List<AnyContent>`  

Find SMS/iMessage conversation.

```cherri
findConversation(search: Text, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `search` | `Text` | Yes | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

**App Intent:** `ConversationEntity` (Bundle: `com.apple.MobileSMS`)

---

### `findEmail`

**Title:** Find Email  
**Apple Identifier:** `com.apple.mobilemail.MailMessageEntity`  

Find email.

```cherri
findEmail(search: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `search` | `Text` | Yes | - | `WFContentItemInputParameter` | - |

---

### `findMessage`

**Title:** Find Message  
**Apple Identifier:** `com.apple.MobileSMS.MessageEntity`  
**Returns:** `List<AnyContent>`  

Find SMS/iMessage message.

```cherri
findMessage(search: Text, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `search` | `Text` | Yes | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

**App Intent:** `MessageEntity` (Bundle: `com.apple.MobileSMS`)

---

### `findVPNs`

**Title:** Find VPNs  
**Apple Identifier:** `is.workflow.actions.filter.vpns`  

Find VPNs, optionally sorted and limited.

```cherri
findVPNs(sortBy?: Text, orderBy?: Text, limit?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | Name, Random, Server Address |
| `orderBy` | `Text` | No | - | `WFContentItemSortOrder` | A to Z, Z to A |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `flashlightOff`

**Title:** Turn Off Flashlight  
**Apple Identifier:** `is.workflow.actions.flashlight`  

Turn off the flashlight on the device.

```cherri
flashlightOff()
```

---

### `flashlightOn`

**Title:** Turn On Flashlight  
**Apple Identifier:** `is.workflow.actions.flashlight`  

Turn on the flashlight on the device with optional brightness setting.

```cherri
flashlightOn(brightness?: Number = 0.5)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `brightness` | `Number` | No | `0.5` | `WFFlashlightLevel` | - |

---

### `flipImage`

**Title:** Flip Image  
**Apple Identifier:** `is.workflow.actions.image.flip`  
```cherri
flipImage(image: AnyContent, direction: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |
| `direction` | `Text` | Yes | - | `WFImageFlipDirection` | Horizontal, Vertical |

---

### `floor`

**Title:** Round Down  
**Apple Identifier:** `is.workflow.actions.round`  
**Returns:** `Number`  

Always round a number down to a specified rounding place.

```cherri
floor(number: Number, roundTo?: Text = "Ones Place", powerOfTen?: Number) -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `number` | `Number` | Yes | - | `WFInput` | - |
| `roundTo` | `Text` | No | `Ones Place` | `WFRoundTo` | 10 ^, Hundred Millionths, Hundred Thousandths, Hundreds Place, Ones Place, Ten Millionths, Ten Thousandths, Tens Place, Millions, Hundred Thousands, Ten Thousands, Thousands, Hundreds, Tens, Integer, Tenths, Hundredths, Thousandths, Ten-Thousandths, Hundred-Thousandths, Millionths, Ten-Millionths, Hundred-Millionths, Billionths, 10^ |
| `powerOfTen` | `Number` | No | - | `TenToThePowerOf` | - |

---

### `followPodcast`

**Title:** Follow Podcast  
**Apple Identifier:** `is.workflow.actions.podcasts.subscribe`  
**Returns:** `AnyContent`  

Follows a podcast or podcast feed URL. Accepts literal URLs and dynamic podcast input.

```cherri
followPodcast(podcast: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `podcast` | `Text` | Yes | - | `WFInput` | - |

---

### `formRequest`

**Title:** Form Request  
**Apple Identifier:** `is.workflow.actions.downloadurl`  

Send a `method` request to `url` with `body` and optional `headers.

```cherri
formRequest(url: Text, method?: Text, body?: Map<Text, AnyContent>, headers?: Map<Text, AnyContent>, showHeaders?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFURL` | - |
| `method` | `Text` | No | - | `WFHTTPMethod` | POST, PUT, PATCH, DELETE |
| `body` | `Map<Text, AnyContent>` | No | - | `WFFormValues` | - |
| `headers` | `Map<Text, AnyContent>` | No | - | `WFHTTPHeaders` | - |
| `showHeaders` | `Bool` | No | - | `ShowHeaders` | - |

---

### `formatDate`

**Title:** Format Date  
**Apple Identifier:** `is.workflow.actions.format.date`  
**Returns:** `Text`  

Format a date using a standard or custom format.

```cherri
formatDate(date: Date, dateFormat?: Text = "Short", customDateFormat?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `date` | `Date` | Yes | - | `WFDate` | - |
| `dateFormat` | `Text` | No | `Short` | `WFDateFormatStyle` | None, Short, Medium, Long, Relative, RFC 2822, ISO 8601, Custom |
| `customDateFormat` | `Text` | No | - | `WFDateFormat` | - |

---

### `formatNumber`

**Title:** Format Number  
**Apple Identifier:** `is.workflow.actions.format.number`  
**Returns:** `Text`  

Format number based on decimal place.

```cherri
formatNumber(number: Number, decimalPlaces?: Number = 2) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `number` | `Number` | Yes | - | `WFNumber` | - |
| `decimalPlaces` | `Number` | No | `2` | `WFNumberFormatDecimalPlaces` | - |

---

### `formatTime`

**Title:** Format Time  
**Apple Identifier:** `is.workflow.actions.format.date`  
**Returns:** `Text`  

Format a time using a standard or custom format.

```cherri
formatTime(time: Text, timeFormat?: Text = "Short") -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `time` | `Text` | Yes | - | `WFDate` | - |
| `timeFormat` | `Text` | No | `Short` | `WFTimeFormatStyle` | None, Short, Medium, Long, Relative |

---

### `formatTimestamp`

**Title:** Format Timestamp  
**Apple Identifier:** `is.workflow.actions.format.date`  
**Returns:** `Text`  

Format a timestamp using standard formats and/or a custom date format.

```cherri
formatTimestamp(date: Text, dateFormat?: Text = "Short", timeFormat?: Text = "Short", customDateFormat?: Text, iso8601IncludeTime?: Bool, locale?: Text, relativeStyle?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `date` | `Text` | Yes | - | `WFDate` | - |
| `dateFormat` | `Text` | No | `Short` | `WFDateFormatStyle` | None, Short, Medium, Long, Relative, RFC 2822, ISO 8601, Custom |
| `timeFormat` | `Text` | No | `Short` | `WFTimeFormatStyle` | None, Short, Medium, Long, Relative |
| `customDateFormat` | `Text` | No | - | `WFDateFormat` | - |
| `iso8601IncludeTime` | `Bool` | No | - | `WFISO8601IncludeTime` | - |
| `locale` | `Text` | No | - | `WFLocale` | - |
| `relativeStyle` | `Text` | No | - | `WFRelativeDateFormatStyle` | - |

---

### `generateKeyPoints`

**Title:** Summarize Text Key Points  
**Apple Identifier:** `com.apple.WritingTools.WritingToolsAppIntentsExtension.SummarizeTextIntent`  
**Returns:** `Text`  

Generate a summary of key points of text using Apple Intelligence Writing Tools.

```cherri
generateKeyPoints(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `generateList`

**Title:** Make List From Text  
**Apple Identifier:** `com.apple.WritingTools.WritingToolsAppIntentsExtension.FormatListIntent`  
**Returns:** `Text`  

Generate list from text  using Apple Intelligence Writing Tools.

```cherri
generateList(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `generateProofread`

**Title:** Proofread Text  
**Apple Identifier:** `com.apple.WritingTools.WritingToolsAppIntentsExtension.ProofreadIntent`  
**Returns:** `Text`  

Generate a proofread version of text using Apple Intelligence Writing Tools.

```cherri
generateProofread(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `generateRewrite`

**Title:** Rewrite Text  
**Apple Identifier:** `com.apple.WritingTools.WritingToolsAppIntentsExtension.RewriteTextIntent`  
**Returns:** `Text`  

Generate a rewritten version of text using Apple Intelligence Writing Tools.

```cherri
generateRewrite(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `generateSummary`

**Title:** Summarize Text  
**Apple Identifier:** `com.apple.WritingTools.WritingToolsAppIntentsExtension.SummarizeTextIntent`  
**Returns:** `Text`  

Generate a summarized version of text using Apple Intelligence Writing Tools.

```cherri
generateSummary(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `generateTable`

**Title:** Make Table From Text  
**Apple Identifier:** `com.apple.WritingTools.WritingToolsAppIntentsExtension.FormatTableIntent`  
**Returns:** `Text`  

Generate table from text using Apple Intelligence Writing Tools.

```cherri
generateTable(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `getAddresses`

**Title:** Get Addresses  
**Apple Identifier:** `is.workflow.actions.detect.address`  

Get addresses from `input`.

```cherri
getAddresses(input: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getAlarms`

**Title:** Get Alarms  
**Apple Identifier:** `com.apple.mobiletimer-framework.MobileTimerIntents.MTGetAlarmsIntent`  
**Returns:** `List<AnyContent>`  

Returns all of the alarms on the device.

```cherri
getAlarms(input?: Text, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `Text` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

**App Intent:** `AlarmEntity` (Bundle: `com.apple.clock`)

---

### `getAllWallpapers`

**Title:** Get Wallpapers  
**Apple Identifier:** `is.workflow.actions.posters.get`  
**Returns:** `List<AnyContent>`  

Get device wallpapers.

```cherri
getAllWallpapers() -> List<AnyContent>
```

---

### `getAppStoreDetail`

**Title:** Get App Store Detail  
**Apple Identifier:** `is.workflow.actions.properties.appstore`  

Get a detail about an App Store app.

```cherri
getAppStoreDetail(app: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `app` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | - |

---

### `getApps`

**Title:** Get Apps  
**Apple Identifier:** `is.workflow.actions.filter.apps`  
**Returns:** `List<AnyContent>`  

Get list of applications.

```cherri
getApps(apps?: AnyContent, filter?: AnyContent, sortBy?: Text, sortOrder?: Text, limit?: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `apps` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | - |
| `sortOrder` | `Text` | No | - | `WFContentItemSortOrder` | - |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

### `getArticle`

**Title:** Get Article  
**Apple Identifier:** `is.workflow.actions.getarticle`  

Get article from webpage.

```cherri
getArticle(webpage: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `webpage` | `Text` | Yes | - | `WFWebPage` | - |

---

### `getArticleDetail`

**Title:** Get Article Detail  
**Apple Identifier:** `is.workflow.actions.properties.articles`  

Get a detail about an article.

```cherri
getArticleDetail(article: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `article` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | - |

---

### `getBatteryLevel`

**Title:** Get Battery Level  
**Apple Identifier:** `is.workflow.actions.getbatterylevel`  

Get the current level of charge of the device battery.

```cherri
getBatteryLevel()
```

---

### `getCellularDetail`

**Title:** Get Cellular Detail  
**Apple Identifier:** `is.workflow.actions.getwifi`  

Get a detail of the current Cellular network.

```cherri
getCellularDetail(detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `detail` | `Text` | Yes | - | `WFCellularDetail` | Carrier Name, Radio Technology, Country Code, Is Roaming Abroad, Number of Signal Bars |

---

### `getChargeLimit`

**Title:** Charge Limit  
**Apple Identifier:** `is.workflow.actions.getbatterylevel`  
**Returns:** `Number`  

Returns the current charge limit of the device battery.

```cherri
getChargeLimit() -> Number
```

---

### `getCityTime`

**Title:** Get City Time  
**Apple Identifier:** `com.apple.clock.GetTimeForCityIntent`  
**Returns:** `Text`  

Returns the current time in `city`.

```cherri
getCityTime(city: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `city` | `Text` | Yes | - | `` | - |

**App Intent:** `GetTimeForCityIntent` (Bundle: `com.apple.clock`)

---

### `getClipboard`

**Title:** Get Clipboard  
**Apple Identifier:** `is.workflow.actions.getclipboard`  

Get the contents of the clipboard.

```cherri
getClipboard()
```

---

### `getContactDetail`

**Title:** Get Detail of Contact  
**Apple Identifier:** `is.workflow.actions.properties.contacts`  

Get a detail about a contact.

```cherri
getContactDetail(contact: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contact` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | First Name, Middle Name, Last Name, Birthday, Prefix, Suffix, Nickname, Phonetic First Name, Phonetic Last Name, Phonetic Middle Name, Company, Job Title, Department, File Extension, Creation Date, File Path, Last Modified Date, Name, Random, Phone Numbers, Phone Number, Email Addresses, Email Address, Street Addresses, URLs, Notes, Relationship to Me, Contact Photo, File Size |

---

### `getContacts`

**Title:** Get Contacts  
**Apple Identifier:** `is.workflow.actions.detect.contacts`  
**Returns:** `List<AnyContent>`  

Get contacts from input.

```cherri
getContacts(input: AnyContent) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getCurrentApp`

**Title:** Get Current App  
**Apple Identifier:** `is.workflow.actions.getcurrentapp`  
**Returns:** `AnyContent`  

Get the active/current application.

```cherri
getCurrentApp(scope?: Text = "Current") -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `scope` | `Text` | No | `Current` | `WFVisibleAppScope` | - |

---

### `getCurrentLocation`

**Title:** Get Current Location  
**Apple Identifier:** `is.workflow.actions.getcurrentlocation`  
```cherri
getCurrentLocation(accuracy?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `accuracy` | `Text` | No | - | `Accuracy` | - |

---

### `getCurrentSong`

**Title:** Get Current Song  
**Apple Identifier:** `is.workflow.actions.getcurrentsong`  

Gets the currently playing song.

```cherri
getCurrentSong(subject?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `subject` | `Text` | No | - | `Subject` | - |

---

### `getCurrentTimerDetail`

**Title:** Get Current Timer Detail  
**Apple Identifier:** `com.apple.mobiletimer.GetCurrentTimerDetailsIntent`  
**Returns:** `AnyContent`  

Returns the total duration or the remaining time of the current timer.

```cherri
getCurrentTimerDetail(detail: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `detail` | `Text` | Yes | - | `mode` | duration, remainingTime |

**App Intent:** `GetCurrentTimerDetailsIntent` (Bundle: `com.apple.mobiletimer`)

---

### `getCurrentURL`

**Title:** Get Current URL  
**Apple Identifier:** `is.workflow.actions.safari.geturl`  

Get current URL in Safari.

```cherri
getCurrentURL()
```

---

### `getCurrentVPN`

**Title:** Get Current VPN  
**Apple Identifier:** `is.workflow.actions.vpn.get`  

Get the VPN that is currently connected.

```cherri
getCurrentVPN()
```

---

### `getCurrentWeather`

**Title:** Get Current Weather  
**Apple Identifier:** `is.workflow.actions.weather.currentconditions`  

Get the current weather for a location.

```cherri
getCurrentWeather(location?: Text = "Current Location")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `Text` | No | `Current Location` | `WFWeatherCustomLocation` | - |

---

### `getDates`

**Title:** Get Dates  
**Apple Identifier:** `is.workflow.actions.detect.date`  

Get dates from input.

```cherri
getDates(input: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getDeviceDetail`

**Title:** Get Device Detail  
**Apple Identifier:** `is.workflow.actions.getdevicedetails`  

Get a detail about current device.

```cherri
getDeviceDetail(detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `detail` | `Text` | Yes | - | `WFDeviceDetail` | Device Is Locked, System Build Number, Device Name, Device Hostname, Device Model, Device Is Watch, System Version, Screen Width, Screen Height, Current Volume, Current Brightness, Current Appearance |

---

### `getDeviceUsage`

**Title:** Get Website & App Activity  
**Apple Identifier:** `com.apple.intelligenceplatform.IntelligencePlatform.IntelligencePlatformDataActionsAppIntentsExtension.CalculateAppUsageIntent`  
```cherri
getDeviceUsage(usageType?: Text = "all", device?: AnyContent, during?: Text = "today", startTime?: Text, endTime?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `usageType` | `Text` | No | `all` | `activityType` | all, app, website |
| `device` | `AnyContent` | No | - | `selectedDevice` | - |
| `during` | `Text` | No | `today` | `during` | today, yesterday, lastWeek, thisWeek, thisMonth, thisYear, specifiedDay, inBetween |
| `startTime` | `Text` | No | - | `startTime` | - |
| `endTime` | `Text` | No | - | `endTime` | - |

---

### `getDictionary`

**Title:** Get Dictionary  
**Apple Identifier:** `is.workflow.actions.detect.dictionary`  
**Returns:** `Map<Text, AnyContent>`  

Get the dictionary from `input`.

```cherri
getDictionary(input: AnyContent) -> Map<Text, AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getDirections`

**Title:** Get Directions  
**Apple Identifier:** `is.workflow.actions.getdirections`  

Get directions to a destination.

```cherri
getDirections(destination?: AnyContent, app?: Text, mode?: Text, startLocation?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `destination` | `AnyContent` | No | - | `WFDestination` | - |
| `app` | `Text` | No | - | `WFGetDirectionsActionApp` | - |
| `mode` | `Text` | No | - | `WFGetDirectionsActionMode` | - |
| `startLocation` | `AnyContent` | No | - | `WFLocation` | - |

---

### `getDistance`

**Title:** Get Distance  
**Apple Identifier:** `is.workflow.actions.getdistance`  
**Returns:** `Number`  

Get distance to a destination.

```cherri
getDistance(destination?: AnyContent, mode?: Text, unit?: Text, avoidHighways?: Bool = false, avoidTolls?: Bool = false, startLocation?: AnyContent, accuracy?: Text) -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `destination` | `AnyContent` | No | - | `WFGetDistanceDestination` | - |
| `mode` | `Text` | No | - | `WFGetDirectionsActionMode` | - |
| `unit` | `Text` | No | - | `WFDistanceUnit` | - |
| `avoidHighways` | `Bool` | No | `false` | `WFAvoidHighways` | - |
| `avoidTolls` | `Bool` | No | `false` | `WFAvoidTolls` | - |
| `startLocation` | `AnyContent` | No | - | `WFGetDirectionsCustomLocation` | - |
| `accuracy` | `Text` | No | - | `Accuracy` | - |

---

### `getEmails`

**Title:** Get Emails  
**Apple Identifier:** `is.workflow.actions.detect.emailaddress`  
**Returns:** `List<AnyContent>`  

Get emails from input.

```cherri
getEmails(input: Text) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `Text` | Yes | - | `WFInput` | - |

---

### `getEmojiName`

**Title:** Get Name of Emoji  
**Apple Identifier:** `is.workflow.actions.getnameofemoji`  
**Returns:** `Text`  

Detects emoji in the text and returns its name.

```cherri
getEmojiName(emoji: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `emoji` | `Text` | Yes | - | `WFInput` | - |

---

### `getEpisodesForPodcast`

**Title:** Get Episodes of Podcast  
**Apple Identifier:** `is.workflow.actions.getepisodesforpodcast`  
**Returns:** `List<AnyContent>`  

Get episodes of a podcast show.

```cherri
getEpisodesForPodcast(podcast: AnyContent) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `podcast` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getEthernetDetail`

**Title:** Get Ethernet Detail  
**Apple Identifier:** `is.workflow.actions.getwifi`  

Get a detail of the current Ethernet network.

```cherri
getEthernetDetail(detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `detail` | `Text` | Yes | - | `WFEthernetDetail` | Ethernet Standard, Hardware MAC Address, Interface Name, Is Connected, Link Speed, Router IP, Network Name, BSSID, IPv4 Address, IPv6 Address, Subnet Mask, Router |

---

### `getEventAttendeeDetail`

**Title:** Get Event Attendee Detail  
**Apple Identifier:** `is.workflow.actions.properties.eventattendees`  

Get a detail about an event attendee.

```cherri
getEventAttendeeDetail(attendee: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `attendee` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Email Address, Is Me, Name, Role, Status, Type |

---

### `getEventDetail`

**Title:** Get Event Detail  
**Apple Identifier:** `is.workflow.actions.properties.calendarevents`  

Get a detail of an event.

```cherri
getEventDetail(event: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `event` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Canceled, Start Date, End Date, Is All Day, Calendar, Location, Has Alarms, Duration, Is Canceled, My Status, Organizer, Organizer Is Me, Attendees, Number of Attendees, URL, Title, Notes, Attachments, File Size, File Extension, Creation Date, File Path, Last Modified Date, Name |

---

### `getExternalIP`

**Title:** Get External IP  
**Apple Identifier:** `is.workflow.actions.getipaddress`  
**Returns:** `Text`  

Get the users external IP address.

```cherri
getExternalIP(type?: Text = "IPv4") -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `type` | `Text` | No | `IPv4` | `WFIPAddressTypeOption` | IPv4, IPv6 |

---

### `getFile`

**Title:** Get File  
**Apple Identifier:** `is.workflow.actions.documentpicker.open`  
**Returns:** `File`  

Get file from a path in the Shortcuts folder or within a `#ref` to a folder.

```cherri
getFile(path: Text, folder?: AnyContent, errorIfNotFound?: Bool = true, getFolderContents?: Bool = false) -> File
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `path` | `Text` | Yes | - | `WFGetFilePath` | - |
| `folder` | `AnyContent` | No | - | `WFFile` | - |
| `errorIfNotFound` | `Bool` | No | `true` | `WFFileErrorIfNotFound` | - |
| `getFolderContents` | `Bool` | No | `false` | `WFGetFolderContents` | - |

---

### `getFileDetail`

**Title:** Get File Detail  
**Apple Identifier:** `is.workflow.actions.properties.files`  

Get a detail about a file.

```cherri
getFileDetail(file: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | File Size, File Extension, Creation Date, File Path, Last Modified Date, Name |

---

### `getFileLink`

**Title:** Get File Link  
**Apple Identifier:** `is.workflow.actions.file.getlink`  

Get a link for the provided file.

```cherri
getFileLink(file: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFFile` | - |

---

### `getFirstItem`

**Title:** Get First Item  
**Apple Identifier:** `is.workflow.actions.getitemfromlist`  
**Returns:** `AnyContent`  

Get first item in a list.

```cherri
getFirstItem(list: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getFocusMode`

**Title:** Get Focus Mode  
**Apple Identifier:** `is.workflow.actions.dnd.getfocus`  

Get the current Focus Mode.

```cherri
getFocusMode()
```

---

### `getFolderContents`

**Title:** Get Folder Contents  
**Apple Identifier:** `is.workflow.actions.file.getfoldercontents`  

Get contents of a folder.

```cherri
getFolderContents(folder: AnyContent, recursive?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `folder` | `AnyContent` | Yes | - | `WFFolder` | - |
| `recursive` | `Bool` | No | `false` | `Recursive` | - |

---

### `getGifs`

**Title:** Get GIFs from Giphy  
**Apple Identifier:** `is.workflow.actions.giphy`  

Gets a number of GIFs from Giphy for a search query.

```cherri
getGifs(query: Text, gifs?: Number = 1, selectMultiple?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `WFGiphyQuery` | - |
| `gifs` | `Number` | No | `1` | `WFGiphyLimit` | - |
| `selectMultiple` | `Bool` | No | `false` | `WFGiphySelectMultiple` | - |

---

### `getHalfwayPoint`

**Title:** Get Halfway Point  
**Apple Identifier:** `is.workflow.actions.gethalfwaypoint`  

Get the halfway point between two locations.

```cherri
getHalfwayPoint(firstLocation: AnyContent, secondLocation: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `firstLocation` | `AnyContent` | Yes | - | `WFGetHalfwayPointFirstLocation` | - |
| `secondLocation` | `AnyContent` | Yes | - | `WFGetHalfwayPointSecondLocation` | - |

---

### `getHolidayDate`

**Title:** Get Holiday Date  
**Apple Identifier:** `is.workflow.actions.date`  
**Returns:** `Date`  

Get the date of a holiday, optionally specifically for a few past or future years.

```cherri
getHolidayDate(holiday: Text, occurrenceMode?: Text = "Next Occurrence", forYear?: Text) -> Date
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `holiday` | `Text` | Yes | - | `WFDateActionMode` | April Fools' Day, Ash Wednesday, Christmas Day, Christmas Eve, Cinco de Mayo, Columbus Day, Day of the Dead, Daylight Saving Time, Daylight Saving Time End, Diwali, Earth Day, Easter Sunday, Eid al-Adha, Eid al-Fitr, Election Day, Father's Day, First Night of Ramadan, Flag Day, Good Friday, Groundhog Day, Halloween, Holi, Inauguration Day, Independence Day, Indigenous Peoples' Day, Juneteenth, Martin Luther King Jr. Day, Memorial Day, Mother's Day, New Year's Day, New Year's Eve, Palm Sunday, Presidents' Day, St. Patrick's Day, Tax Day, Thanksgiving, Valentine's Day, Veterans Day, Workers' Day |
| `occurrenceMode` | `Text` | No | `Next Occurrence` | `WFEventOccurrenceMode` | Next Occurrence, Specified Year |
| `forYear` | `Text` | No | - | `WFEventOccurrenceSpecifiedYear` | 2023, 2024, 2025, 2026, 2027 |

---

### `getHotspotPassword`

**Title:** Get Hotspot Password  
**Apple Identifier:** `is.workflow.actions.personalhotspot.password.get`  
**Returns:** `Text`  

Get the password for your personal hotspot.

```cherri
getHotspotPassword() -> Text
```

---

### `getImageDetail`

**Title:** Get Image Detail  
**Apple Identifier:** `is.workflow.actions.properties.images`  

Get a detail about an image.

```cherri
getImageDetail(image: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Album, Width, Height, Date Taken, Media Type, Photo Type, Is a Screenshot, Is a Screen Recording, Location, Duration, Frame Rate, Orientation, Camera Make, Camera Model, Metadata Dictionary, Is Favorite, File Size, File Extension, Creation Date, File Path, Last Modified Date, Name |

---

### `getImageFrames`

**Title:** Get Image Frames  
**Apple Identifier:** `is.workflow.actions.getframesfromimage`  

Get frames from a GIF.

```cherri
getImageFrames(image: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFImage` | - |

---

### `getImages`

**Title:** Get Images  
**Apple Identifier:** `is.workflow.actions.detect.images`  
**Returns:** `List<AnyContent>`  

Detect images in input

```cherri
getImages(input: AnyContent) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getKeys`

**Title:** Get Keys from Dictionary  
**Apple Identifier:** `is.workflow.actions.getvalueforkey`  
**Returns:** `List<AnyContent>`  

Get only the keys from the `dictionary`.

```cherri
getKeys(dictionary: Map<Text, AnyContent>) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `dictionary` | `Map<Text, AnyContent>` | Yes | - | `WFInput` | - |

---

### `getLastImport`

**Title:** Get Last Import  
**Apple Identifier:** `is.workflow.actions.getlatestphotoimport`  
```cherri
getLastImport()
```

---

### `getLastItem`

**Title:** Get Last Item  
**Apple Identifier:** `is.workflow.actions.getitemfromlist`  
**Returns:** `AnyContent`  

Get the last item in a list.

```cherri
getLastItem(list: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getLatestBursts`

**Title:** Get Latest Bursts  
**Apple Identifier:** `is.workflow.actions.getlatestbursts`  
```cherri
getLatestBursts(count: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `count` | `Number` | Yes | - | `WFGetLatestPhotoCount` | - |

---

### `getLatestLivePhotos`

**Title:** Get Latest Live Photos  
**Apple Identifier:** `is.workflow.actions.getlatestlivephotos`  
```cherri
getLatestLivePhotos(count: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `count` | `Number` | Yes | - | `WFGetLatestPhotoCount` | - |

---

### `getLatestPhotos`

**Title:** Get Latest Photos  
**Apple Identifier:** `is.workflow.actions.getlastphoto`  
```cherri
getLatestPhotos(count: Number, includeScreenshots?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `count` | `Number` | Yes | - | `WFGetLatestPhotoCount` | - |
| `includeScreenshots` | `Bool` | No | `true` | `WFGetLatestPhotosActionIncludeScreenshots` | - |

---

### `getLatestScreenshots`

**Title:** Get Latest Screenshots  
**Apple Identifier:** `is.workflow.actions.getlastscreenshot`  
```cherri
getLatestScreenshots(count: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `count` | `Number` | Yes | - | `WFGetLatestPhotoCount` | - |

---

### `getLatestVideos`

**Title:** Get Latest Videos  
**Apple Identifier:** `is.workflow.actions.getlastvideo`  
```cherri
getLatestVideos(count: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `count` | `Number` | Yes | - | `WFGetLatestPhotoCount` | - |

---

### `getListItem`

**Title:** Get List Item  
**Apple Identifier:** `is.workflow.actions.getitemfromlist`  
**Returns:** `AnyContent`  

Get item from `list` at `index`. Keep in mind Shortcuts starts counting indexes at 1.

```cherri
getListItem(list: AnyContent, index: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `WFInput` | - |
| `index` | `Number` | Yes | - | `WFItemIndex` | - |

---

### `getListItems`

**Title:** Get List Items  
**Apple Identifier:** `is.workflow.actions.getitemfromlist`  
**Returns:** `List<AnyContent>`  

Get items from a `list` between two indexes. Keep in mind Shortcuts starts counting indexes at 1.

```cherri
getListItems(list: AnyContent, start: Number, end: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `WFInput` | - |
| `start` | `Number` | Yes | - | `WFItemRangeStart` | - |
| `end` | `Number` | Yes | - | `WFItemRangeEnd` | - |

---

### `getLocalIP`

**Title:** Get Local IP  
**Apple Identifier:** `is.workflow.actions.getipaddress`  
**Returns:** `Text`  

Get the users local IP address.

```cherri
getLocalIP(type?: Text = "IPv4") -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `type` | `Text` | No | `IPv4` | `WFIPAddressTypeOption` | IPv4, IPv6 |

---

### `getLocationDetail`

**Title:** Get Location Detail  
**Apple Identifier:** `is.workflow.actions.properties.locations`  

Get a detail about a location.

```cherri
getLocationDetail(location: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Country, Name, URL, Label, Phone Number, Region, ZIP Code, State, City, Street, Altitude, Longitude, Latitude |

---

### `getMapsLink`

**Title:** Get Maps Link  
**Apple Identifier:** `is.workflow.actions.getmapslink`  

Get a link for a location.

```cherri
getMapsLink(location: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getMatchGroup`

**Title:** Get Match Group  
**Apple Identifier:** `is.workflow.actions.text.match.getgroup`  

Get match group at `index` in `matches`.

```cherri
getMatchGroup(matches: AnyContent, index: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `matches` | `AnyContent` | Yes | - | `matches` | - |
| `index` | `Number` | Yes | - | `WFGroupIndex` | - |

---

### `getMatchGroups`

**Title:** Get Match Groups  
**Apple Identifier:** `is.workflow.actions.text.match.getgroup`  

Get all groups in `matches`.

```cherri
getMatchGroups(matches: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `matches` | `AnyContent` | Yes | - | `matches` | - |

---

### `getMultitaskingMode`

**Title:** Get Multitasking Mode  
**Apple Identifier:** `com.apple.ShortcutsActions.GetMultitaskingModeAction`  
**Returns:** `Text`  

Get the current multitasking mode.

```cherri
getMultitaskingMode() -> Text
```

**App Intent:** `GetMultitaskingModeAction` (Bundle: `com.apple.ShortcutsActions`)

---

### `getMusicDetail`

**Title:** Get Music Detail  
**Apple Identifier:** `is.workflow.actions.properties.music`  

Get a detail about a song.

```cherri
getMusicDetail(music: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `music` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Album Track #, Disc #, Title, Album, Artist, Album Artist, Genre, Composer, Date Added, Media Kind, Duration, Play Count, Track Number, Disc Number, Album Artwork, Is Explicit, Lyrics, Release Date, Comments, Is Cloud Item, Skip Count, Last Played Date, Rating, File Path, Name |

---

### `getName`

**Title:** Get Name  
**Apple Identifier:** `is.workflow.actions.getitemname`  
**Returns:** `Text`  

Get the name of an item.

```cherri
getName(item: AnyContent, getWebPageTitle?: Bool = true) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `item` | `AnyContent` | Yes | - | `WFInput` | - |
| `getWebPageTitle` | `Bool` | No | `true` | `GetWebPageTitle` | - |

---

### `getNumbers`

**Title:** Get Numbers  
**Apple Identifier:** `is.workflow.actions.detect.number`  
**Returns:** `List<AnyContent>`  

Get numbers from input.

```cherri
getNumbers(input: AnyContent) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getObjectOfClass`

**Title:** Get Object of Class  
**Apple Identifier:** `is.workflow.actions.getclassaction`  

Get the object of `class` from a variable.

```cherri
getObjectOfClass(class: Text, from: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `class` | `Text` | Yes | - | `Class` | - |
| `from` | `AnyContent` | Yes | - | `Input` | - |

---

### `getOnScreenContent`

**Title:** Get On-Screen Content  
**Apple Identifier:** `is.workflow.actions.getonscreencontent`  

Get the content currently on-screen.

```cherri
getOnScreenContent()
```

---

### `getOrientation`

**Title:** Get Orientation  
**Apple Identifier:** `com.apple.ShortcutsActions.GetOrientationAction`  
**Returns:** `Text`  

Get the current orientation of the device.

```cherri
getOrientation() -> Text
```

**App Intent:** `GetOrientationAction` (Bundle: `com.apple.ShortcutsActions`)

---

### `getParentDirectory`

**Title:** Get Parent Directory  
**Apple Identifier:** `is.workflow.actions.getparentdirectory`  
**Returns:** `File`  

Get the parent directory of the input directory.

```cherri
getParentDirectory(input: AnyContent) -> File
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getParkedCarDetail`

**Title:** Get Details of Parked Car  
**Apple Identifier:** `is.workflow.actions.properties.parkedcar`  

Get a detail about a parked car.

```cherri
getParkedCarDetail(car: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `car` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Date, Location, Name, Notes, Photo, Was Location Set by User |

---

### `getParkedCarLocation`

**Title:** Get Parked Car Location  
**Apple Identifier:** `is.workflow.actions.getparkedcarlocation`  
**Returns:** `AnyContent`  

Get the location of your parked car.

```cherri
getParkedCarLocation() -> AnyContent
```

---

### `getPhoneNumbers`

**Title:** Get Phone Numbers  
**Apple Identifier:** `is.workflow.actions.detect.phonenumber`  
**Returns:** `List<AnyContent>`  

Get phone numbers from input.

```cherri
getPhoneNumbers(input: Text) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `Text` | Yes | - | `WFInput` | - |

---

### `getPlaylistSongs`

**Title:** Get Playlist  
**Apple Identifier:** `is.workflow.actions.get.playlist`  
**Returns:** `List<AnyContent>`  

Gets songs from a playlist

```cherri
getPlaylistSongs(playlistName: AnyContent) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `playlistName` | `AnyContent` | Yes | - | `WFPlaylistName` | - |

---

### `getPodcastDetail`

**Title:** Get Podcast Detail  
**Apple Identifier:** `is.workflow.actions.properties.podcastshow`  
```cherri
getPodcastDetail(podcast: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `podcast` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Feed URL, Genre, Episode Count, Artist, Store ID, Store URL, Artwork, Artwork URL, Name |

---

### `getPodcastEpisodeDetail`

**Title:** Get Details of Podcast Episode  
**Apple Identifier:** `is.workflow.actions.properties.podcast`  

Get a detail about a podcast episode.

```cherri
getPodcastEpisodeDetail(episode: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `episode` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Artwork, Artwork URL, Author, Description, Duration, Genres, Name, Release Date, Store ID, Store URL, Title |

---

### `getPodcasts`

**Title:** Get Podcasts  
**Apple Identifier:** `is.workflow.actions.getpodcastsfromlibrary`  

Get users podcasts.

```cherri
getPodcasts()
```

---

### `getRSS`

**Title:** Get RSS  
**Apple Identifier:** `is.workflow.actions.rss`  

Get RSS feed contents at URL. Limited by number of items.

```cherri
getRSS(items: Number, url: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `items` | `Number` | Yes | - | `WFRSSItemQuantity` | - |
| `url` | `Text` | Yes | - | `WFRSSFeedURL` | - |

---

### `getRSSFeeds`

**Title:** Get RSS Feeds  
**Apple Identifier:** `is.workflow.actions.rss.extract`  

Get feeds from multiple URLs.

```cherri
getRSSFeeds(urls: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `urls` | `Text` | Yes | - | `WFURLs` | - |

---

### `getRandomItem`

**Title:** Get Random Item  
**Apple Identifier:** `is.workflow.actions.getitemfromlist`  
**Returns:** `AnyContent`  

Get random item from list.

```cherri
getRandomItem(list: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getReminderDetail`

**Title:** Get Reminder Detail  
**Apple Identifier:** `is.workflow.actions.properties.reminders`  

Get a detail of a reminder.

```cherri
getReminderDetail(reminder: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `reminder` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | File Extension, File Path, File Size, Has Subtasks, Images, Is Flagged, Parent Reminder, Reminder Location, Subtasks, Tags, Title, List, Due Date, Priority, Is Completed, Completion Date, Has Alarms, Notes, URL, Creation Date, Last Modified Date, Name |

---

### `getRichTextFromHTML`

**Title:** Make Rich Text from HTML  
**Apple Identifier:** `is.workflow.actions.getrichtextfromhtml`  
**Returns:** `Text`  
```cherri
getRichTextFromHTML(html: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `html` | `Text` | Yes | - | `WFHTML` | - |

---

### `getRichTextFromMarkdown`

**Title:** Get Rich Text from Markdown  
**Apple Identifier:** `is.workflow.actions.getrichtextfrommarkdown`  
**Returns:** `Text`  
```cherri
getRichTextFromMarkdown(markdown: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `markdown` | `Text` | Yes | - | `WFInput` | - |

---

### `getSelectedFiles`

**Title:** Get Selected  
**Apple Identifier:** `is.workflow.actions.finder.getselectedfiles`  
```cherri
getSelectedFiles()
```

---

### `getSelectedText`

**Title:** Get Selected Text  
**Apple Identifier:** `is.workflow.actions.getselectedtext`  
**Returns:** `Text`  

Get currently selected text on macOS.

```cherri
getSelectedText() -> Text
```

---

### `getShazamDetail`

**Title:** Get Shazam Detail  
**Apple Identifier:** `is.workflow.actions.properties.shazam`  

Get a detail about a Shazam result.

```cherri
getShazamDetail(input: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Apple Music ID, Artist, Title, Is Explicit, Lyrics Snippet, Lyric Snippet Synced, Artwork, Video URL, Shazam URL, Apple Music URL, Name |

---

### `getShortcutDetail`

**Title:** Get Shortcut Detail  
**Apple Identifier:** `is.workflow.actions.properties.workflow`  

Get a detail about a Shortcut.

```cherri
getShortcutDetail(shortcut: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `shortcut` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Creation Date, File Extension, Folder, Icon, Action Count, File Size, File Extension Creation Date, File Path, Last Modified Date, Name |

---

### `getShortcuts`

**Title:** Get Shortcuts  
**Apple Identifier:** `is.workflow.actions.getmyworkflows`  
**Returns:** `List<AnyContent>`  

Get all of the Shortcuts on the device.

```cherri
getShortcuts(folder?: Text) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `folder` | `Text` | No | - | `Folder` | - |

---

### `getStoredValue`

**Title:** Get Stored Content  
**Apple Identifier:** `is.workflow.actions.getstoredcontent`  

Get previously stored content, optionally globally or specific to the Shortcut.

```cherri
getStoredValue(key: Text, global?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `key` | `Text` | Yes | - | `WFStoredContentKey` | - |
| `global` | `Bool` | No | `false` | `WFStoredContentGlobalValue` | - |

---

### `getText`

**Title:** Get Text  
**Apple Identifier:** `is.workflow.actions.detect.text`  
**Returns:** `Text`  

Get text from input.

```cherri
getText(input: AnyContent) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getTextFromImage`

**Title:** Get Text from Image  
**Apple Identifier:** `is.workflow.actions.extracttextfromimage`  
**Returns:** `Text`  
```cherri
getTextFromImage(image: AnyContent, contentType?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `imageFile` | - |
| `contentType` | `Text` | No | - | `contentType` | allText, lists, tables |

---

### `getTimeBetweenDates`

**Title:** Get Time Between Dates  
**Apple Identifier:** `is.workflow.actions.gettimebetweendates`  
**Returns:** `Number`  

Get the time between two dates.

```cherri
getTimeBetweenDates(startDate?: AnyContent, endDate?: AnyContent, unit?: Text) -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `startDate` | `AnyContent` | No | - | `WFTimeUntilFromDate` | - |
| `endDate` | `AnyContent` | No | - | `WFInput` | - |
| `unit` | `Text` | No | - | `WFTimeUntilUnit` | Minutes, Hours, Days, Weeks, Months, Years, Seconds, Total Time |

---

### `getTravelTime`

**Title:** Get Travel Time  
**Apple Identifier:** `is.workflow.actions.gettraveltime`  

Get travel time to a destination.

```cherri
getTravelTime(destination?: AnyContent, customLocation?: AnyContent, mode?: Text, avoidHighways?: Bool = false, avoidTolls?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `destination` | `AnyContent` | No | - | `WFDestination` | - |
| `customLocation` | `AnyContent` | No | - | `WFGetDirectionsCustomLocation` | - |
| `mode` | `Text` | No | - | `WFGetDirectionsActionMode` | - |
| `avoidHighways` | `Bool` | No | `false` | `WFAvoidHighways` | - |
| `avoidTolls` | `Bool` | No | `false` | `WFAvoidTolls` | - |

---

### `getType`

**Title:** Get File of Type  
**Apple Identifier:** `is.workflow.actions.gettypeaction`  
**Returns:** `File`  

Return file content of the requested UTI from input. May return multiple items; use typeOf to inspect content types.

```cherri
getType(input: AnyContent, fileType?: Text) -> File
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |
| `fileType` | `Text` | No | - | `WFFileType` | - |

---

### `getURLDetail`

**Title:** Get URL Detail  
**Apple Identifier:** `is.workflow.actions.geturlcomponent`  

Get a detail about a URL.

```cherri
getURLDetail(url: Text, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFURL` | - |
| `detail` | `Text` | Yes | - | `WFURLComponent` | Scheme, User, Password, Host, Port, Path, Query, Fragment |

---

### `getURLHeaders`

**Title:** Get URL Headers  
**Apple Identifier:** `is.workflow.actions.url.getheaders`  

Get the headers from a URL.

```cherri
getURLHeaders(url: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFInput` | - |

---

### `getURLs`

**Title:** Get URLs  
**Apple Identifier:** `is.workflow.actions.detect.link`  
**Returns:** `List<AnyContent>`  

Get URLs from `input`.

```cherri
getURLs(input: Text) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `Text` | Yes | - | `WFInput` | - |

---

### `getUpcomingEvents`

**Title:** Get Upcoming Events  
**Apple Identifier:** `is.workflow.actions.getupcomingevents`  
**Returns:** `List<AnyContent>`  

Get upcoming events from the calendars on this device.

```cherri
getUpcomingEvents(count?: Number = 1, dateSpecifier?: Text = "Any Day", specifiedDate?: Text, calendar?: AnyContent) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `count` | `Number` | No | `1` | `WFGetUpcomingItemCount` | - |
| `dateSpecifier` | `Text` | No | `Any Day` | `WFDateSpecifier` | - |
| `specifiedDate` | `Text` | No | - | `WFSpecifiedDate` | - |
| `calendar` | `AnyContent` | No | - | `WFGetUpcomingItemCalendar` | - |

---

### `getUpcomingReminders`

**Title:** Get Upcoming Reminders  
**Apple Identifier:** `is.workflow.actions.getupcomingreminders`  
**Returns:** `List<AnyContent>`  

Get upcoming reminders.

```cherri
getUpcomingReminders(list?: AnyContent, count?: Number = 1) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | No | - | `WFGetUpcomingItemCalendar` | - |
| `count` | `Number` | No | `1` | `WFGetUpcomingItemCount` | - |

---

### `getVPN`

**Title:** Get Current VPN  
**Apple Identifier:** `is.workflow.actions.vpn.get`  
**Returns:** `AnyContent`  

Get the currently active VPN.

```cherri
getVPN() -> AnyContent
```

---

### `getValue`

**Title:** Get Value from Dictionary  
**Apple Identifier:** `is.workflow.actions.getvalueforkey`  
**Returns:** `AnyContent`  

For constants only, otherwise `dictionary['key']` syntax should be used.

```cherri
getValue(dictionary: AnyContent, key: Text, get?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `dictionary` | `AnyContent` | Yes | - | `WFInput` | - |
| `key` | `Text` | Yes | - | `WFDictionaryKey` | - |
| `get` | `Text` | No | - | `WFGetDictionaryValueType` | - |

---

### `getValues`

**Title:** Get Values from Dictionary  
**Apple Identifier:** `is.workflow.actions.getvalueforkey`  
**Returns:** `List<AnyContent>`  

Get only the values from the `dictionary`.

```cherri
getValues(dictionary: AnyContent) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `dictionary` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `getVariable`

**Title:** Get Variable  
**Apple Identifier:** `is.workflow.actions.getvariable`  
**Returns:** `AnyContent`  

Retrieves the value of a variable.

```cherri
getVariable(variable: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `variable` | `AnyContent` | Yes | - | `WFVariable` | - |

---

### `getVisibleApps`

**Title:** Get Current Visible App  
**Apple Identifier:** `is.workflow.actions.getcurrentapp`  

Get the current visible apps.

```cherri
getVisibleApps()
```

---

### `getWallpaper`

**Title:** Get Wallpaper  
**Apple Identifier:** `is.workflow.actions.posters.get`  

Get current device wallpaper.

```cherri
getWallpaper()
```

---

### `getWeatherDetail`

**Title:** Get Weather Detail  
**Apple Identifier:** `is.workflow.actions.properties.weather.conditions`  

Get a detail about a weather forecast.

```cherri
getWeatherDetail(weather: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `weather` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Name, Air Pollutants, Air Quality Category, Air Quality Index, Sunset Time, Sunrise Time, UV Index, Wind Direction, Wind Speed, Precipitation Chance, Precipitation Amount, Pressure, Humidity, Dewpoint, Visibility, Condition, Feels Like, Low, High, Temperature, Location, Date |

---

### `getWeatherForecast`

**Title:** Get Weather Forecast  
**Apple Identifier:** `is.workflow.actions.weather.forecast`  

Get various types of weather forecast for a location.

```cherri
getWeatherForecast(type?: Text = "Daily", location?: Text = "Current Location", customLocation?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `type` | `Text` | No | `Daily` | `WFWeatherForecastType` | Daily, Hourly |
| `location` | `Text` | No | `Current Location` | `WFInput` | - |
| `customLocation` | `Text` | No | - | `WFWeatherCustomLocation` | - |

---

### `getWebPageDetail`

**Title:** Get Webpage Detail  
**Apple Identifier:** `is.workflow.actions.properties.safariwebpage`  

Get a detail about a provided webpage.

```cherri
getWebPageDetail(webpage: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `webpage` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Page Contents, Page Selection, Page URL, Name |

---

### `getWebpageContents`

**Title:** Get Webpage Contents  
**Apple Identifier:** `is.workflow.actions.getwebpagecontents`  

Get contents of Webpage from Safari.

```cherri
getWebpageContents(url: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFInput` | - |

---

### `getWifiDetail`

**Title:** Get WiFi Detail  
**Apple Identifier:** `is.workflow.actions.getwifi`  

Get a detail of the current WiFi network.

```cherri
getWifiDetail(detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `detail` | `Text` | Yes | - | `WFWiFiDetail` | Network Name, BSSID, Wi-Fi Standard, RX Rate, TX Rate, RSSI, Noise, Channel Number, Hardware MAC Address |

---

### `getiTunesArtistDetail`

**Title:** Get iTunes Artist Detail  
**Apple Identifier:** `is.workflow.actions.properties.itunesartist`  
**Returns:** `AnyContent`  

Get a native detail of an iTunes artist.

```cherri
getiTunesArtistDetail(artist: AnyContent, detail: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `artist` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Genre, Type, Store ID, Store URL, Artwork, Artwork URL, Name |

---

### `getiTunesProductDetail`

**Title:** Get iTunes Product Detail  
**Apple Identifier:** `is.workflow.actions.properties.itunesstore`  
**Returns:** `AnyContent`  

Get a native detail of an iTunes Store product.

```cherri
getiTunesProductDetail(product: AnyContent, detail: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `product` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | Artist, Price, Currency Code, Formatted Price, Release Date, Genre, Duration, Streamable, Is Explicit, Description, Store ID, Store URL, Artwork, Artwork URL, Name |

---

### `hash`

**Title:** Hash  
**Apple Identifier:** `is.workflow.actions.hash`  
**Returns:** `Text`  

Generate a hash of type using input.

```cherri
hash(input: AnyContent, type?: Text = "MD5") -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |
| `type` | `Text` | No | `MD5` | `WFHashType` | MD5, SHA1, SHA256, SHA512 |

---

### `hidePhotos`

**Title:** Hide Photos  
**Apple Identifier:** `com.apple.mobileslideshow.HideAssetsIntent`  

Hide photos.

```cherri
hidePhotos(photos: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photos` | `AnyContent` | Yes | - | `assets` | - |

**App Intent:** `HideAssetsIntent` (Bundle: `com.apple.mobileslideshow`)

---

### `homeLocation`

**Title:** Home Location  
**Apple Identifier:** `is.workflow.actions.location`  

Get the home location of whoever runs the shortcut.

```cherri
homeLocation()
```

---

### `importAudioFiles`

**Title:** Import Audio Files into Music  
**Apple Identifier:** `is.workflow.actions.importaudiofiles`  
**Returns:** `List<AnyContent>`  

Imports audio files into Music. The encoder applies when re-encode is enabled.

```cherri
importAudioFiles(files: AnyContent, reencode?: Bool = false, encoder?: Text = "Default") -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `files` | `AnyContent` | Yes | - | `WFInput` | - |
| `reencode` | `Bool` | No | `false` | `WFImportAudioFilesReencode` | - |
| `encoder` | `Text` | No | `Default` | `WFImportAudioFilesEncoder` | Default, AAC, AIFF, Lossless, MP3, WAV |

---

### `insertListItem`

**Title:** Insert List Item  
**Apple Identifier:** `is.workflow.actions.additemtolist`  
**Returns:** `List<AnyContent>`  

Returns a new list with `item` added to `list` at `index`. The original `list` does not change.

```cherri
insertListItem(list: AnyContent, item: Text, index: Number) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `WFListVariable` | - |
| `item` | `Text` | Yes | - | `WFListItem` | - |
| `index` | `Number` | Yes | - | `WFItemIndex` | - |

---

### `intercom`

**Title:** Intercom  
**Apple Identifier:** `is.workflow.actions.intercom`  

Broadcast a message to HomePod or other Home devices.

```cherri
intercom(message: Text, home?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `message` | `Text` | Yes | - | `WFInput` | - |
| `home` | `AnyContent` | No | - | `WFHome` | - |

---

### `isCharging`

**Title:** Is Charging  
**Apple Identifier:** `is.workflow.actions.getbatterylevel`  
**Returns:** `Bool`  

Determines if the device is currently charging.

```cherri
isCharging() -> Bool
```

---

### `isOnline`

**Title:** Is Online  
**Apple Identifier:** `is.workflow.actions.getipaddress`  

Determine if the user is online. Alias for get Get External IP.

```cherri
isOnline()
```

---

### `jsonRequest`

**Title:** JSON Request  
**Apple Identifier:** `is.workflow.actions.downloadurl`  

Send a `method` JSON request to `url` with `body` and optional `headers.

```cherri
jsonRequest(url: Text, method?: Text, body?: Map<Text, AnyContent>, headers?: Map<Text, AnyContent>, showHeaders?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFURL` | - |
| `method` | `Text` | No | - | `WFHTTPMethod` | POST, PUT, PATCH, DELETE |
| `body` | `Map<Text, AnyContent>` | No | - | `WFJSONValues` | - |
| `headers` | `Map<Text, AnyContent>` | No | - | `WFHTTPHeaders` | - |
| `showHeaders` | `Bool` | No | - | `ShowHeaders` | - |

---

### `lapStopwatch`

**Title:** Lap Stopwatch  
**Apple Identifier:** `com.apple.clock.LapStopwatchIntent`  

Laps the stopwatch.

```cherri
lapStopwatch(showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `showWhenRun` | `Bool` | No | `true` | `OpenWhenRun` | - |

**App Intent:** `LapStopwatchIntent` (Bundle: `com.apple.clock`)

---

### `lightMode`

**Title:** Set Appearance to Light  
**Apple Identifier:** `is.workflow.actions.appearance`  
```cherri
lightMode()
```

---

### `listen`

**Title:** Dictation  
**Apple Identifier:** `is.workflow.actions.dictatetext`  
**Returns:** `Text`  

Transcribes user recorded audio to text, optionally in another language.

```cherri
listen(stopListening?: Text = "After Pause", language?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `stopListening` | `Text` | No | `After Pause` | `WFDictateTextStopListening` | After Pause, After Short Pause, On Tap |
| `language` | `Text` | No | - | `WFSpeechLanguage` | ar-SA, ca-ES, cs-CZ, da-DK, de-AT, de-CH, el-GR, en-AE, en-AU, en-CA, en-ID, en-IE, en-IN, en-NZ, en-PH, en-SA, en-SG, en-ZA, es-419, es-CL, es-CO, es-MX, es-US, fi-FI, fr-BE, fr-CA, fr-CH, he-IL, hi-IN, hi-IN-translit, hr-HR, hu-HU, it-CH, ja-JP, ms-MY, nb-NO, nl-BE, pt-PT, ro-RO, sk-SK, sv-SE, uk-UA, vi-VN, wuu-CN, yue-CN, zh-HK, ar-AE, zh-CN, zh-TW, nl-NL, en-GB, en-US, fr-FR, de-DE, id-ID, it-IT, jp-JP, ko-KR, pl-PL, pt-BR, ru-RU, es-ES, th-TH, tr-TR, vn-VN |

---

### `location`

**Title:** Location  
**Apple Identifier:** `is.workflow.actions.location`  

Create a location value.

```cherri
location(location: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `Text` | Yes | - | `WFLocation` | - |

---

### `lockApp`

**Title:** Lock App  
**Apple Identifier:** `is.workflow.actions.lock.app`  

Lock an application.

```cherri
lockApp(app: AnyContent, operation?: Text = "Lock")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `app` | `AnyContent` | Yes | - | `WFApp` | - |
| `operation` | `Text` | No | `Lock` | `WFLockAppOperation` | - |

---

### `lockScreen`

**Title:** Lock Screen  
**Apple Identifier:** `is.workflow.actions.lockscreen`  

Lock the device screen.

```cherri
lockScreen()
```

---

### `logOut`

**Title:** Log Out  
**Apple Identifier:** `is.workflow.actions.logout`  

Log out current user session.

```cherri
logOut()
```

---

### `lowercase`

**Title:** Lowercase  
**Apple Identifier:** `is.workflow.actions.text.changecase`  
**Returns:** `Text`  

Transforms the text to all lowercase.

```cherri
lowercase(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `magnifierDescribe`

**Title:** Describe This  
**Apple Identifier:** `com.apple.Magnifier.DescribeThisIntent`  
```cherri
magnifierDescribe()
```

**App Intent:** `DescribeThisIntent` (Bundle: `com.apple.Magnifier`)

---

### `magnifierPointAndSpeak`

**Title:** Start Point & Speak  
**Apple Identifier:** `com.apple.Magnifier.PointAndSpeakIntent`  
```cherri
magnifierPointAndSpeak()
```

**App Intent:** `PointAndSpeakIntent` (Bundle: `com.apple.Magnifier`)

---

### `magnifierReader`

**Title:** Open Reader  
**Apple Identifier:** `com.apple.Magnifier.ReaderModeIntent`  
```cherri
magnifierReader()
```

**App Intent:** `ReaderModeIntent` (Bundle: `com.apple.Magnifier`)

---

### `makeArchive`

**Title:** Make Archive  
**Apple Identifier:** `is.workflow.actions.makezip`  

Create an archive of `files` named `name` in `format`.

```cherri
makeArchive(files: AnyContent, format?: Text = ".zip", name?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `files` | `AnyContent` | Yes | - | `WFInput` | - |
| `format` | `Text` | No | `.zip` | `WFArchiveFormat` | .zip, .tar.gz, .tar.bz2, .tar.xz, .tar, .gz, .cpio, .iso |
| `name` | `Text` | No | - | `WFZIPName` | - |

---

### `makeDiskImage`

**Title:** Make Disk Image  
**Apple Identifier:** `is.workflow.actions.makediskimage`  
**Returns:** `File`  

Create a new disk image.

```cherri
makeDiskImage(name: Text, contents: AnyContent, encrypt?: Bool = false) -> File
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `VolumeName` | - |
| `contents` | `AnyContent` | Yes | - | `WFInput` | - |
| `encrypt` | `Bool` | No | `false` | `EncryptImage` | - |

---

### `makeGIF`

**Title:** Make GIF  
**Apple Identifier:** `is.workflow.actions.makegif`  
```cherri
makeGIF(input: AnyContent, delay?: Text = "0.2", loops?: Number, width?: Text, height?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |
| `delay` | `Text` | No | `0.2` | `WFMakeGIFActionDelayTime` | - |
| `loops` | `Number` | No | - | `WFMakeGIFActionLoopCount` | - |
| `width` | `Text` | No | - | `WFMakeGIFActionManualSizeWidth` | - |
| `height` | `Text` | No | - | `WFMakeGIFActionManualSizeHeight` | - |

---

### `makeHTML`

**Title:** Make HTML  
**Apple Identifier:** `is.workflow.actions.gethtmlfromrichtext`  
**Returns:** `Text`  

Make HTML from Rich Text.

```cherri
makeHTML(input: Text, makeFullDocument?: Bool = false) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `Text` | Yes | - | `WFInput` | - |
| `makeFullDocument` | `Bool` | No | `false` | `WFMakeFullDocument` | - |

---

### `makeImageFromPDFPage`

**Title:** Make Image from PDF Page  
**Apple Identifier:** `is.workflow.actions.makeimagefrompdfpage`  

Returns an image of the provided PDF.

```cherri
makeImageFromPDFPage(pdf: AnyContent, colorSpace?: Text = "RGB", pageResolution?: Text = "300", format?: Text = "public.png")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `pdf` | `AnyContent` | Yes | - | `WFInput` | - |
| `colorSpace` | `Text` | No | `RGB` | `WFMakeImageFromPDFPageColorspace` | RGB, Gray |
| `pageResolution` | `Text` | No | `300` | `WFMakeImageFromPDFPageResolution` | - |
| `format` | `Text` | No | `public.png` | `WFMakeImageFromPDFPageImageFormat` | - |

---

### `makeImageFromRichText`

**Title:** Make Image from Rich Text  
**Apple Identifier:** `is.workflow.actions.makeimagefromrichtext`  
```cherri
makeImageFromRichText(pdf: AnyContent, width: Text, height: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `pdf` | `AnyContent` | Yes | - | `WFInput` | - |
| `width` | `Text` | Yes | - | `WFWidth` | - |
| `height` | `Text` | Yes | - | `WFHeight` | - |

---

### `makeMarkdown`

**Title:** Make Markdown  
**Apple Identifier:** `is.workflow.actions.getmarkdownfromrichtext`  
**Returns:** `Text`  

Make Markdown from Rich Text.

```cherri
makeMarkdown(richText: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `richText` | `Text` | Yes | - | `WFInput` | - |

---

### `makePDF`

**Title:** Make PDF  
**Apple Identifier:** `is.workflow.actions.makepdf`  

Make a PDF file using the provided input.

```cherri
makePDF(input: AnyContent, includeMargin?: Bool = false, mergeBehavior?: Text = "Append", pages?: Text, singlePage?: Number, rangeStart?: Number, rangeEnd?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |
| `includeMargin` | `Bool` | No | `false` | `WFPDFIncludeMargin` | - |
| `mergeBehavior` | `Text` | No | `Append` | `WFPDFDocumentMergeBehavior` | Append, Shuffle |
| `pages` | `Text` | No | - | `WFPDFIncludedPages` | - |
| `singlePage` | `Number` | No | - | `WFPDFSinglePage` | - |
| `rangeStart` | `Number` | No | - | `WFPDFPageRangeStart` | - |
| `rangeEnd` | `Number` | No | - | `WFPDFPageRangeEnd` | - |

---

### `makeQRCode`

**Title:** Make QR Code  
**Apple Identifier:** `is.workflow.actions.generatebarcode`  
```cherri
makeQRCode(input: Text, errorCorrection?: Text = "Medium", foregroundColor?: Unknown = "[{float 0} {float 0} {float 0} {float 1}]", backgroundColor?: Unknown = "[{float 1} {float 1} {float 1} {float 1}]", rounded?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `Text` | Yes | - | `WFText` | - |
| `errorCorrection` | `Text` | No | `Medium` | `WFQRErrorCorrectionLevel` | Low, Medium, Quartile, High |
| `foregroundColor` | `Unknown` | No | `[{float 0} {float 0} {float 0} {float 1}]` | `WFQRForegroundColor` | - |
| `backgroundColor` | `Unknown` | No | `[{float 1} {float 1} {float 1} {float 1}]` | `WFQRBackgroundColor` | - |
| `rounded` | `Bool` | No | `false` | `WFQRRounded` | - |

---

### `makeRemindersGroup`

**Title:** Make Reminders Group  
**Apple Identifier:** `com.apple.reminders.CreateGroupAppIntent`  

Make a group of reminders lists named `name`, optionally containing `lists`.

```cherri
makeRemindersGroup(name: Text, lists?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `name` | - |
| `lists` | `AnyContent` | No | - | `lists` | - |

**App Intent:** `CreateGroupAppIntent` (Bundle: `com.apple.reminders`)

---

### `makeRemindersSection`

**Title:** Make Reminders Section  
**Apple Identifier:** `com.apple.reminders.CreateSectionAppIntent`  

Make a section named `name`, optionally in `list`.

```cherri
makeRemindersSection(name: Text, list?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `name` | - |
| `list` | `AnyContent` | No | - | `list` | - |

**App Intent:** `CreateSectionAppIntent` (Bundle: `com.apple.reminders`)

---

### `makeSizedDiskImage`

**Title:** Make Sized Disk Image  
**Apple Identifier:** `is.workflow.actions.makediskimage`  
**Returns:** `File`  

Create a new disk image of a specific size.

```cherri
makeSizedDiskImage(name: Text, contents: AnyContent, diskSize?: Quantity = "[{number 1} {text GB}]", encrypt?: Bool = false) -> File
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `VolumeName` | - |
| `contents` | `AnyContent` | Yes | - | `WFInput` | - |
| `diskSize` | `Quantity` | No | `[{number 1} {text GB}]` | `ImageSize` | bytes, KB, MB, GB, TB, PB, EB, ZB, Y |
| `encrypt` | `Bool` | No | `false` | `EncryptImage` | - |

---

### `makeSpokenAudio`

**Title:** Make Spoken Audio  
**Apple Identifier:** `is.workflow.actions.makespokenaudiofromtext`  

Creates custom spoken audio from text with controls for rate and pitch.

```cherri
makeSpokenAudio(text: Text, rate?: Number, pitch?: Number, language?: Text, voice?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `WFInput` | - |
| `rate` | `Number` | No | - | `WFSpeakTextRate` | - |
| `pitch` | `Number` | No | - | `WFSpeakTextPitch` | - |
| `language` | `Text` | No | - | `WFSpeakTextLanguage` | - |
| `voice` | `Text` | No | - | `WFSpeakTextVoice` | - |

---

### `makeVideoFromGIF`

**Title:** Make Video From GIF  
**Apple Identifier:** `is.workflow.actions.makevideofromgif`  
```cherri
makeVideoFromGIF(gif: AnyContent, loops?: Number = 1)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `gif` | `AnyContent` | Yes | - | `WFInputGIF` | - |
| `loops` | `Number` | No | `1` | `WFMakeVideoFromGIFActionLoopCount` | - |

---

### `markup`

**Title:** Markup  
**Apple Identifier:** `is.workflow.actions.avairyeditphoto`  

Opens document in a markup editor.

```cherri
markup(document: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `document` | `AnyContent` | Yes | - | `WFDocument` | - |

---

### `maskImage`

**Title:** Mask Image  
**Apple Identifier:** `is.workflow.actions.image.mask`  

Mask an image with another image.

```cherri
maskImage(image: AnyContent, type: Text, radius?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |
| `type` | `Text` | Yes | - | `WFMaskType` | Rounded Rectangle, Ellipse, Icon |
| `radius` | `Text` | No | - | `WFMaskCornerRadius` | - |

---

### `matchText`

**Title:** Match Text  
**Apple Identifier:** `is.workflow.actions.text.match`  

Use regular expressions to match text. Use raw text (single quotes) to match using an regular expression with braces to avoid conflicts with the regular expression syntax.

```cherri
matchText(regexPattern: Text, text: Text, caseSensitive?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `regexPattern` | `Text` | Yes | - | `WFMatchTextPattern` | - |
| `text` | `Text` | Yes | - | `text` | - |
| `caseSensitive` | `Bool` | No | `true` | `WFMatchTextCaseSensitive` | - |

---

### `mountDiskImage`

**Title:** Mount Disk Image  
**Apple Identifier:** `is.workflow.actions.mountdiskimage`  
**Returns:** `AnyContent`  

Mounts a disk image.

```cherri
mountDiskImage(diskImage: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `diskImage` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `moveFile`

**Title:** Move File  
**Apple Identifier:** `is.workflow.actions.file.move`  
**Returns:** `AnyContent`  

Move a file or folder to a new destination folder.

```cherri
moveFile(file: AnyContent, folder: AnyContent, replaceExisting?: Bool = false) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFFile` | - |
| `folder` | `AnyContent` | Yes | - | `WFFolder` | - |
| `replaceExisting` | `Bool` | No | `false` | `WFReplaceExisting` | - |

---

### `moveWindow`

**Title:** Move Window  
**Apple Identifier:** `is.workflow.actions.movewindow`  

Move a window to a defined position.

```cherri
moveWindow(window: AnyContent, position: Text, bringToFront?: Bool = true, display?: Text, x?: Number, y?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `window` | `AnyContent` | Yes | - | `WFWindow` | - |
| `position` | `Text` | Yes | - | `WFPosition` | Top Left, Top Center, Top Right, Middle Left, Center, Middle Right, Bottom Left, Bottom Center, Bottom Right, Coordinates |
| `bringToFront` | `Bool` | No | `true` | `WFBringToFront` | - |
| `display` | `Text` | No | - | `Display` | - |
| `x` | `Number` | No | - | `WFXCoordinate` | - |
| `y` | `Number` | No | - | `WFYCoordinate` | - |

---

### `mustOutput`

**Title:** Must Output  
**Apple Identifier:** `is.workflow.actions.output`  

Stop and output `output`. Respond with response if there is nowhere to output.

```cherri
mustOutput(output: Text, response: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `output` | `Text` | Yes | - | `WFOutput` | - |
| `response` | `Text` | Yes | - | `WFResponse` | - |

---

### `nothing`

**Title:** Nothing  
**Apple Identifier:** `is.workflow.actions.nothing`  

Clear the current output.

```cherri
nothing()
```

---

### `number`

**Title:** Number  
**Apple Identifier:** `is.workflow.actions.number`  
**Returns:** `Number`  

Create a number value.

```cherri
number(number: AnyContent) -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `number` | `AnyContent` | Yes | - | `WFNumberActionNumber` | - |

---

### `openAlarm`

**Title:** Open Alarm  
**Apple Identifier:** `com.apple.clock.OpenAlarmIntent`  

Opens `alarm` in the Clock app.

```cherri
openAlarm(alarm: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `alarm` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenAlarmIntent` (Bundle: `com.apple.clock`)

---

### `openClockTab`

**Title:** Open Clock Tab  
**Apple Identifier:** `com.apple.clock.OpenTab`  

Opens `tab` in the Clock app.

```cherri
openClockTab(tab: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `tab` | `Text` | Yes | - | `tab` | clock, alarm, stopwatch, timer |

**App Intent:** `OpenTab` (Bundle: `com.apple.clock`)

---

### `openFile`

**Title:** Open File  
**Apple Identifier:** `is.workflow.actions.openin`  
**Returns:** `Void`  

Open a file.

```cherri
openFile(file: AnyContent, askWhenRun?: Bool = false, app?: Text, selectedApp?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFInput` | - |
| `askWhenRun` | `Bool` | No | `false` | `WFOpenInAskWhenRun` | - |
| `app` | `Text` | No | - | `WFAppName` | - |
| `selectedApp` | `AnyContent` | No | - | `WFSelectedApp` | - |

---

### `openInMaps`

**Title:** Open in Maps  
**Apple Identifier:** `is.workflow.actions.searchmaps`  

Open a location in maps.

```cherri
openInMaps(location: AnyContent, app?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `WFInput` | - |
| `app` | `Text` | No | - | `WFSearchMapsActionApp` | - |

---

### `openNote`

**Title:** Open Note  
**Apple Identifier:** `is.workflow.actions.shownote`  

Open note in the Notes app.

```cherri
openNote(note: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `note` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `openPhoto`

**Title:** Open Photo  
**Apple Identifier:** `com.apple.mobileslideshow.OpenAssetIntent`  

Open a photo in the Photos app.

```cherri
openPhoto(photo: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photo` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenAssetIntent` (Bundle: `com.apple.mobileslideshow`)

---

### `openRemindersList`

**Title:** Open Reminders List  
**Apple Identifier:** `is.workflow.actions.reminders.showlist`  
```cherri
openRemindersList(list: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `WFList` | - |

---

### `openURL`

**Title:** Open URL  
**Apple Identifier:** `is.workflow.actions.openurl`  

Open URL in default browser.

```cherri
openURL(url: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFInput` | - |

---

### `openXCallbackURL`

**Title:** Open X-Callback URL  
**Apple Identifier:** `is.workflow.actions.openxcallbackurl`  
```cherri
openXCallbackURL(url: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFXCallbackURL` | - |

---

### `optimizePDF`

**Title:** Optimize PDF  
**Apple Identifier:** `is.workflow.actions.compresspdf`  

Returns a compressed version of the PDF.

```cherri
optimizePDF(pdfFile: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `pdfFile` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `output`

**Title:** Stop and Output  
**Apple Identifier:** `is.workflow.actions.output`  

Stop and output `output`. Do nothing if there is nowhere to output.

```cherri
output(output: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `output` | `Text` | Yes | - | `WFOutput` | - |

---

### `outputOrClipboard`

**Title:** Output or Copy to Clipboard  
**Apple Identifier:** `is.workflow.actions.output`  

Stop and output `output`. Copy to the clipboard if there is nowhere to output.

```cherri
outputOrClipboard(output: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `output` | `Text` | Yes | - | `WFOutput` | - |

---

### `overlayImage`

**Title:** Overlay Image  
**Apple Identifier:** `is.workflow.actions.overlayimageonimage`  

Overlay an image on top of another image.

```cherri
overlayImage(image: AnyContent, overlayImage: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |
| `overlayImage` | `AnyContent` | Yes | - | `WFImage` | - |

---

### `overlayText`

**Title:** Overlay Text  
**Apple Identifier:** `is.workflow.actions.overlaytext`  
**Returns:** `AnyContent`  

Overlay text on top of an image.

```cherri
overlayText(image: AnyContent, text: Text, position?: Text = "Center", font?: Text, fontSize?: Number = 36, alignment?: Text = "Center", x?: Number, y?: Number, percentageX?: Number, percentageY?: Number, offset?: Number, percentageOffset?: Number, percentageFontSize?: Number, color?: AnyContent, rotation?: Number, outlineEnabled?: Bool, strokeWidth?: Number, percentageStrokeWidth?: Number, strokeColor?: AnyContent, boxWidth?: Number, percentageBoxWidth?: Number, sizingMethod?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFImage` | - |
| `text` | `Text` | Yes | - | `WFText` | - |
| `position` | `Text` | No | `Center` | `WFTextPosition` | Bottom Center, Bottom Left, Bottom Right, Center, Custom Position, Middle Left, Middle Right, Top Center, Top Left, Top Right, Custom |
| `font` | `Text` | No | - | `WFFont` | - |
| `fontSize` | `Number` | No | `36` | `WFFontSize` | - |
| `alignment` | `Text` | No | `Center` | `WFTextAlignment` | - |
| `x` | `Number` | No | - | `WFTextX` | - |
| `y` | `Number` | No | - | `WFTextY` | - |
| `percentageX` | `Number` | No | - | `WFPercentageTextX` | - |
| `percentageY` | `Number` | No | - | `WFPercentageTextY` | - |
| `offset` | `Number` | No | - | `WFTextOffset` | - |
| `percentageOffset` | `Number` | No | - | `WFPercentageTextOffset` | - |
| `percentageFontSize` | `Number` | No | - | `WFPercentageFontSize` | - |
| `color` | `AnyContent` | No | - | `WFTextColor` | - |
| `rotation` | `Number` | No | - | `WFTextRotation` | - |
| `outlineEnabled` | `Bool` | No | - | `WFTextOutlineEnabled` | - |
| `strokeWidth` | `Number` | No | - | `WFTextStrokeWidth` | - |
| `percentageStrokeWidth` | `Number` | No | - | `WFPercentageTextStrokeWidth` | - |
| `strokeColor` | `AnyContent` | No | - | `WFTextStrokeColor` | - |
| `boxWidth` | `Number` | No | - | `WFTextBoxWidth` | - |
| `percentageBoxWidth` | `Number` | No | - | `WFPercentageTextBoxWidth` | - |
| `sizingMethod` | `Text` | No | - | `WFSizingMethod` | - |

---

### `pause`

**Title:** Pause  
**Apple Identifier:** `is.workflow.actions.pausemusic`  

Press pause.

```cherri
pause(route?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `route` | `AnyContent` | No | - | `WFMediaRoute` | - |

---

### `pauseTimer`

**Title:** Pause Timer  
**Apple Identifier:** `com.apple.clock.PauseTimerIntent`  

Pauses the current timer.

```cherri
pauseTimer()
```

**App Intent:** `PauseTimerIntent` (Bundle: `com.apple.clock`)

---

### `play`

**Title:** Play  
**Apple Identifier:** `is.workflow.actions.pausemusic`  

Press play.

```cherri
play(route?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `route` | `AnyContent` | No | - | `WFMediaRoute` | - |

---

### `playLater`

**Title:** Play Next  
**Apple Identifier:** `is.workflow.actions.addmusictoupnext`  

Add music to the end of the queue.

```cherri
playLater(music: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `music` | `AnyContent` | Yes | - | `WFMusic` | - |

---

### `playMusic`

**Title:** Play Music  
**Apple Identifier:** `is.workflow.actions.playmusic`  

Set music to play with modes for shuffle and repeat.

```cherri
playMusic(music: AnyContent, shuffle?: Text, repeat?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `music` | `AnyContent` | Yes | - | `WFMediaItems` | - |
| `shuffle` | `Text` | No | - | `WFPlayMusicActionShuffle` | Off, Songs |
| `repeat` | `Text` | No | - | `WFPlayMusicActionRepeat` | None, One, All |

---

### `playNext`

**Title:** Play Next  
**Apple Identifier:** `is.workflow.actions.addmusictoupnext`  

Add music to play next in the queue.

```cherri
playNext(music: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `music` | `AnyContent` | Yes | - | `WFMusic` | - |

---

### `playPodcast`

**Title:** Play Podcast  
**Apple Identifier:** `is.workflow.actions.playpodcast`  
```cherri
playPodcast(podcast: AnyContent, order?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `podcast` | `AnyContent` | Yes | - | `WFPodcastShow` | - |
| `order` | `Text` | No | - | `WFPodcastPlaybackOrder` | - |

---

### `playSound`

**Title:** Play Audio  
**Apple Identifier:** `is.workflow.actions.playsound`  

Play a sound.

```cherri
playSound(input: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `postToSharedAlbum`

**Title:** Post to Shared Album  
**Apple Identifier:** `com.apple.mobileslideshow.StreamShareService`  

Opens the native shared-album posting interface for the supplied photos. Requires Photos and user interaction.

```cherri
postToSharedAlbum(photos: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photos` | `AnyContent` | Yes | - | `ImageInput` | - |

---

### `prependDropboxFile`

**Title:** Prepend to Dropbox File  
**Apple Identifier:** `is.workflow.actions.dropbox.appendfile`  

Prepend text to a Dropbox text file at `filePath`. Requires user to setup Dropbox account in Shortcuts app.

```cherri
prependDropboxFile(filePath: Text, input: Text, onNewLine?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `filePath` | `Text` | Yes | - | `WFFilePath` | - |
| `input` | `Text` | Yes | - | `WFInput` | - |
| `onNewLine` | `Bool` | No | `true` | `WFAppendOnNewLine` | - |

---

### `prependListItem`

**Title:** Prepend List Item  
**Apple Identifier:** `is.workflow.actions.additemtolist`  
**Returns:** `List<AnyContent>`  

Returns a new list with `item` added to the beginning of `list`. The original `list` does not change.

```cherri
prependListItem(list: AnyContent, item: Text) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `WFListVariable` | - |
| `item` | `Text` | Yes | - | `WFListItem` | - |

---

### `prependNoteSection`

**Title:** Prepend Note Section  
**Apple Identifier:** `is.workflow.actions.appendnote`  

Prepend text to the `section` of a note.

```cherri
prependNoteSection(note: Text, section: Text, input: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `note` | `Text` | Yes | - | `WFNote` | - |
| `section` | `Text` | Yes | - | `section` | - |
| `input` | `Text` | Yes | - | `WFInput` | - |

**App Intent:** `AppendToNoteLinkAction` (Bundle: `com.apple.Notes`)

---

### `prependToFile`

**Title:** Prepend File  
**Apple Identifier:** `is.workflow.actions.file.append`  

Prepend text to a file.

```cherri
prependToFile(filePath: Text, text: AnyContent, newLine?: Bool = true, targetFile?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `filePath` | `Text` | Yes | - | `WFFilePath` | - |
| `text` | `AnyContent` | Yes | - | `WFInput` | - |
| `newLine` | `Bool` | No | `true` | `WFAppendOnNewLine` | - |
| `targetFile` | `AnyContent` | No | - | `WFFile` | - |

---

### `print`

**Title:** Print  
**Apple Identifier:** `is.workflow.actions.print`  

Print input to a printer.

```cherri
print(input: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `quicklook`

**Title:** Quick Look  
**Apple Identifier:** `is.workflow.actions.previewdocument`  

Preview `input` in Quick Look.

```cherri
quicklook(input: AnyContent, fullScreen?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |
| `fullScreen` | `Bool` | No | `false` | `WFQuickLookActionFullScreen` | - |

---

### `randomNumber`

**Title:** Random Number  
**Apple Identifier:** `is.workflow.actions.number.random`  
**Returns:** `Number`  

Returns a random number between `min` and `max`.

```cherri
randomNumber(min: Number, max: Number) -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `min` | `Number` | Yes | - | `WFRandomNumberMinimum` | - |
| `max` | `Number` | Yes | - | `WFRandomNumberMaximum` | - |

---

### `rawAction`

**Apple Identifier:** `is.workflow.actions.rawaction`  
**Returns:** `AnyContent`  
```cherri
rawAction(identifier: Text, parameters?: Map<Text, AnyContent>, envelope?: Map<Text, AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `identifier` | `Text` | Yes | - | `` | - |
| `parameters` | `Map<Text, AnyContent>` | No | - | `` | - |
| `envelope` | `Map<Text, AnyContent>` | No | - | `` | - |

---

### `reboot`

**Title:** Reboot  
**Apple Identifier:** `is.workflow.actions.reboot`  

Power off the device, then power it on again.

```cherri
reboot()
```

---

### `recognizeMusic`

**Title:** Recognize Music  
**Apple Identifier:** `com.apple.musicrecognition.RecognizeMusicIntent`  
**Returns:** `AnyContent`  

Identify nearby music using Shazam.

```cherri
recognizeMusic(show?: Bool = true, showError?: Bool = true) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `show` | `Bool` | No | `true` | `WFShazamMediaActionShowWhenRun` | - |
| `showError` | `Bool` | No | `true` | `WFShazamMediaActionErrorIfNotRecognized` | - |

---

### `recordAudio`

**Title:** Record Audio  
**Apple Identifier:** `is.workflow.actions.recordaudio`  

Prompt the user to record audio.

```cherri
recordAudio(quality?: Text = "Normal", start?: Text = "On Tap", end?: Text, interval?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `quality` | `Text` | No | `Normal` | `WFRecordingCompression` | Normal, Very High |
| `start` | `Text` | No | `On Tap` | `WFRecordingStart` | On Tap, Immediately |
| `end` | `Text` | No | - | `WFRecordingEnd` | - |
| `interval` | `Text` | No | - | `WFRecordingTimeInterval` | - |

---

### `removeBackground`

**Title:** Remove Image Background  
**Apple Identifier:** `is.workflow.actions.image.removebackground`  
```cherri
removeBackground(image: AnyContent, crop?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `imageFiles` | - |
| `crop` | `Bool` | No | `false` | `crop` | - |

---

### `removeContactDetail`

**Title:** Remove Contact Detail  
**Apple Identifier:** `is.workflow.actions.setters.contacts`  

Remove a detail from a contact.

```cherri
removeContactDetail(contact: AnyContent, detail: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contact` | `AnyContent` | Yes | - | `WFInput` | - |
| `detail` | `Text` | Yes | - | `WFContentItemPropertyName` | First Name, Middle Name, Last Name, Birthday, Prefix, Suffix, Nickname, Phonetic First Name, Phonetic Last Name, Phonetic Middle Name, Company, Job Title, Department, File Extension, Creation Date, File Path, Last Modified Date, Name, Random, Phone Numbers, Phone Number, Email Addresses, Email Address, Street Addresses, URLs, Notes, Relationship to Me, Contact Photo, File Size |

---

### `removeEvents`

**Title:** Remove Events  
**Apple Identifier:** `is.workflow.actions.removeevents`  

Remove an event.

```cherri
removeEvents(events: AnyContent, includeFutureEvents?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `events` | `AnyContent` | Yes | - | `WFInputEvents` | - |
| `includeFutureEvents` | `Bool` | No | `false` | `WFCalendarIncludeFutureEvents` | - |

---

### `removeFromAlbum`

**Title:** Remove Photo from Album  
**Apple Identifier:** `is.workflow.actions.removefromalbum`  
```cherri
removeFromAlbum(photo: AnyContent, album: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photo` | `AnyContent` | Yes | - | `WFInput` | - |
| `album` | `Text` | Yes | - | `WFRemoveAlbumSelectedGroup` | - |

---

### `removeReminders`

**Title:** Remove Reminders  
**Apple Identifier:** `is.workflow.actions.removereminders`  
```cherri
removeReminders(reminders: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `reminders` | `AnyContent` | Yes | - | `WFInputReminders` | - |

---

### `removeWeatherLocation`

**Title:** Remove Location from List  
**Apple Identifier:** `com.apple.weather.RemoveSavedLocationIntent`  

Remove a location from the Weather app.

```cherri
removeWeatherLocation(location: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `entities` | - |

**App Intent:** `RemoveSavedLocationIntent` (Bundle: `com.apple.weather`)

---

### `removeWorldClock`

**Title:** Remove City  
**Apple Identifier:** `com.apple.clock.RemoveWorldClockIntent`  

Removes `cities`, an array of city names, from the world clock.

```cherri
removeWorldClock(cities: List<AnyContent>, showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `cities` | `List<AnyContent>` | Yes | - | `` | - |
| `showWhenRun` | `Bool` | No | `true` | `OpenWhenRun` | - |

**App Intent:** `RemoveWorldClockIntent` (Bundle: `com.apple.clock`)

---

### `rename`

**Title:** Rename File  
**Apple Identifier:** `is.workflow.actions.file.rename`  
```cherri
rename(file: AnyContent, newName: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFFile` | - |
| `newName` | `Text` | Yes | - | `WFNewFilename` | - |

---

### `renameAlbum`

**Title:** Rename Album  
**Apple Identifier:** `is.workflow.actions.renamealbum`  
```cherri
renameAlbum(album: AnyContent, newTitle: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `album` | `AnyContent` | Yes | - | `album` | - |
| `newTitle` | `Text` | Yes | - | `title` | - |

---

### `replaceText`

**Title:** Replace Text  
**Apple Identifier:** `is.workflow.actions.text.replace`  
**Returns:** `Text`  

Replace `find` in `subject`, optionally using a regular expression or case insensitive search. Use raw text (single quotes) to match using an regular expression with braces to avoid conflicts with the regular expression syntax.

```cherri
replaceText(find: Text, replacement: Text, subject: Text, caseSensitive?: Bool = true, regExp?: Bool = false) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `find` | `Text` | Yes | - | `WFReplaceTextFind` | - |
| `replacement` | `Text` | Yes | - | `WFReplaceTextReplace` | - |
| `subject` | `Text` | Yes | - | `WFInput` | - |
| `caseSensitive` | `Bool` | No | `true` | `WFReplaceTextCaseSensitive` | - |
| `regExp` | `Bool` | No | `false` | `WFReplaceTextRegularExpression` | - |

---

### `resetStopwatch`

**Title:** Reset Stopwatch  
**Apple Identifier:** `com.apple.clock.ResetStopwatchIntent`  

Resets the stopwatch.

```cherri
resetStopwatch(showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `showWhenRun` | `Bool` | No | `true` | `OpenWhenRun` | - |

**App Intent:** `ResetStopwatchIntent` (Bundle: `com.apple.clock`)

---

### `resizeImage`

**Title:** Resize Image  
**Apple Identifier:** `is.workflow.actions.image.resize`  
**Returns:** `Image`  
```cherri
resizeImage(image: AnyContent, width: AnyContent, height?: AnyContent) -> Image
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFImage` | - |
| `width` | `AnyContent` | Yes | - | `WFImageResizeWidth` | - |
| `height` | `AnyContent` | No | - | `WFImageResizeHeight` | - |

---

### `resizeImageByLongestEdge`

**Title:** Resize Image By Longest Edge  
**Apple Identifier:** `is.workflow.actions.image.resize`  
**Returns:** `Image`  
```cherri
resizeImageByLongestEdge(image: AnyContent, length: AnyContent) -> Image
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFImage` | - |
| `length` | `AnyContent` | Yes | - | `WFImageResizeLength` | - |

---

### `resizeImageByPercent`

**Title:** Resize Image By Percent  
**Apple Identifier:** `is.workflow.actions.image.resize`  
**Returns:** `Image`  
```cherri
resizeImageByPercent(image: AnyContent, percentage: AnyContent) -> Image
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFImage` | - |
| `percentage` | `AnyContent` | Yes | - | `WFImageResizePercentage` | - |

---

### `resizeWindow`

**Title:** Resize Window  
**Apple Identifier:** `is.workflow.actions.resizewindow`  

Resize a window to defined size.

```cherri
resizeWindow(window: AnyContent, configuration: Text, bringToFront?: Bool = true, width?: Number, height?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `window` | `AnyContent` | Yes | - | `WFWindow` | - |
| `configuration` | `Text` | Yes | - | `WFConfiguration` | Fit Screen, Top Half, Bottom Half, Left Half, Right Half, Top Left Quarter, Top Right Quarter, Bottom Left Quarter, Bottom Right Quarter, Dimensions |
| `bringToFront` | `Bool` | No | `true` | `WFBringToFront` | - |
| `width` | `Number` | No | - | `WFWidth` | - |
| `height` | `Number` | No | - | `WFHeight` | - |

---

### `resumeTimer`

**Title:** Resume Timer  
**Apple Identifier:** `com.apple.clock.ResumeTimerIntent`  

Resumes the current timer.

```cherri
resumeTimer()
```

**App Intent:** `ResumeTimerIntent` (Bundle: `com.apple.clock`)

---

### `returnToHomescreen`

**Title:** Return to Home Screen  
**Apple Identifier:** `is.workflow.actions.returntohomescreen`  

Returns to the device home screen.

```cherri
returnToHomescreen()
```

---

### `reveal`

**Title:** Reveal in Finder  
**Apple Identifier:** `is.workflow.actions.file.reveal`  
```cherri
reveal(files: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `files` | `AnyContent` | Yes | - | `WFFile` | - |

---

### `rotateMedia`

**Title:** Rotate Media  
**Apple Identifier:** `is.workflow.actions.image.rotate`  

Rotate an image or a video

```cherri
rotateMedia(media: AnyContent, degrees: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `media` | `AnyContent` | Yes | - | `WFImage` | - |
| `degrees` | `Text` | Yes | - | `WFImageRotateAmount` | - |

---

### `round`

**Title:** Round  
**Apple Identifier:** `is.workflow.actions.round`  
**Returns:** `Number`  

Rounds number to specified rounding place.

```cherri
round(number: Number, roundTo?: Text = "Ones Place", powerOfTen?: Number) -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `number` | `Number` | Yes | - | `WFInput` | - |
| `roundTo` | `Text` | No | `Ones Place` | `WFRoundTo` | 10 ^, Hundred Millionths, Hundred Thousandths, Hundreds Place, Ones Place, Ten Millionths, Ten Thousandths, Tens Place, Millions, Hundred Thousands, Ten Thousands, Thousands, Hundreds, Tens, Integer, Tenths, Hundredths, Thousandths, Ten-Thousandths, Hundred-Thousandths, Millionths, Ten-Millionths, Hundred-Millionths, Billionths, 10^ |
| `powerOfTen` | `Number` | No | - | `TenToThePowerOf` | - |

---

### `runAppleScript`

**Title:** Run Apple Script  
**Apple Identifier:** `is.workflow.actions.runapplescript`  
```cherri
runAppleScript(script: Unknown, input?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `script` | `Unknown` | Yes | - | `Script` | - |
| `input` | `AnyContent` | No | - | `Input` | - |

---

### `runJSAutomation`

**Title:** Run JavaScript for Automation  
**Apple Identifier:** `is.workflow.actions.runjavascriptforautomation`  
```cherri
runJSAutomation(script: Text, input?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `script` | `Text` | Yes | - | `Script` | - |
| `input` | `AnyContent` | No | - | `Input` | - |

---

### `runJavaScriptOnWebpage`

**Title:** Run JavaScript on Webpage  
**Apple Identifier:** `is.workflow.actions.runjavascriptonwebpage`  

Run some custom JavaScript on the current webpage in Safari.

```cherri
runJavaScriptOnWebpage(javascript: Text, input?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `javascript` | `Text` | Yes | - | `WFJavaScript` | - |
| `input` | `AnyContent` | No | - | `WFInput` | - |

---

### `runSSHScript`

**Title:** Run SSH Script  
**Apple Identifier:** `is.workflow.actions.runsshscript`  

Run an SSH script using connection details.

```cherri
runSSHScript(script: Text, input: AnyContent, host: Text, port: Text, user: Text, authType: Text, password?: Text, key?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `script` | `Text` | Yes | - | `WFSSHScript` | - |
| `input` | `AnyContent` | Yes | - | `WFInput` | - |
| `host` | `Text` | Yes | - | `WFSSHHost` | - |
| `port` | `Text` | Yes | - | `WFSSHPort` | - |
| `user` | `Text` | Yes | - | `WFSSHUser` | - |
| `authType` | `Text` | Yes | - | `WFSSHAuthenticationType` | Password, SSH Key |
| `password` | `Text` | No | - | `WFSSHPassword` | - |
| `key` | `Text` | No | - | `WFSSHKey` | - |

---

### `runShellScript`

**Title:** Run Shell Script  
**Apple Identifier:** `is.workflow.actions.runshellscript`  
```cherri
runShellScript(script: Text, input?: AnyContent, shell?: Text = "/bin/zsh", inputMode?: Text = "to stdin", runAsRoot?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `script` | `Text` | Yes | - | `Script` | - |
| `input` | `AnyContent` | No | - | `Input` | - |
| `shell` | `Text` | No | `/bin/zsh` | `Shell` | - |
| `inputMode` | `Text` | No | `to stdin` | `InputMode` | - |
| `runAsRoot` | `Bool` | No | `false` | `RunAsRoot` | - |

---

### `saveFile`

**Title:** Save File  
**Apple Identifier:** `is.workflow.actions.documentpicker.save`  

Save `content` to `path`, optionally into a referenced `folder`.

```cherri
saveFile(path: Text, content: AnyContent, overwrite?: Bool = false, folder?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `path` | `Text` | Yes | - | `WFFileDestinationPath` | - |
| `content` | `AnyContent` | Yes | - | `WFInput` | - |
| `overwrite` | `Bool` | No | `false` | `WFSaveFileOverwrite` | - |
| `folder` | `AnyContent` | No | - | `WFFolder` | - |

---

### `saveFilePrompt`

**Title:** Save File Prompt  
**Apple Identifier:** `is.workflow.actions.documentpicker.save`  

Prompt the user to choose a location to save the file.

```cherri
saveFilePrompt(file: AnyContent, overwrite?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFInput` | - |
| `overwrite` | `Bool` | No | `false` | `WFSaveFileOverwrite` | - |

---

### `savePhoto`

**Title:** Save Photo to Album  
**Apple Identifier:** `is.workflow.actions.savetocameraroll`  
```cherri
savePhoto(image: AnyContent, album?: Text = "Recents")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |
| `album` | `Text` | No | `Recents` | `WFCameraRollSelectedGroup` | - |

---

### `saveToDropbox`

**Title:** Save File to Dropbox  
**Apple Identifier:** `is.workflow.actions.dropbox.savefile`  

Save a file to Dropbox. Requires user to setup Dropbox account in Shortcuts app.

```cherri
saveToDropbox(file: AnyContent, path: Text, overwrite?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFInput` | - |
| `path` | `Text` | Yes | - | `WFFileDestinationPath` | - |
| `overwrite` | `Bool` | No | `false` | `WFSaveFileOverwrite` | - |

---

### `saveToDropboxPrompt`

**Title:** Save File to Dropbox Prompt  
**Apple Identifier:** `is.workflow.actions.dropbox.savefile`  

Prompt to save a file to Dropbox. Requires user to setup Dropbox account in Shortcuts app.

```cherri
saveToDropboxPrompt(file: AnyContent, overwrite?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `file` | `AnyContent` | Yes | - | `WFInput` | - |
| `overwrite` | `Bool` | No | `false` | `WFSaveFileOverwrite` | - |

---

### `scanBarcode`

**Title:** Scan Barcode  
**Apple Identifier:** `is.workflow.actions.scanbarcode`  
**Returns:** `List<AnyContent>`  

Scan or extract a barcode or QR code from an image or camera.

```cherri
scanBarcode(extract?: Bool = false, image?: AnyContent) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `extract` | `Bool` | No | `false` | `WFScanCodeActionMode` | - |
| `image` | `AnyContent` | No | - | `imageFile` | - |

---

### `scanCode`

**Title:** Scan QR or Barcode  
**Apple Identifier:** `is.workflow.actions.scanbarcode`  
**Returns:** `AnyContent`  

Scan a QR code or barcode using the camera.

```cherri
scanCode() -> AnyContent
```

---

### `scanCodeInImage`

**Title:** Scan QR or Barcode in Image  
**Apple Identifier:** `is.workflow.actions.scanbarcode`  
**Returns:** `AnyContent`  

Scan a QR code or barcode in `image`.

```cherri
scanCodeInImage(image: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `imageFile` | - |

---

### `search`

**Title:** Search/Spotlight  
**Apple Identifier:** `is.workflow.actions.spotlightsearch`  
**Returns:** `List<AnyContent>`  

Get results from search on iOS or iPadOS, and Spotlight on macOS.

```cherri
search(query: Text, limit?: Number = 5, resultType?: List<AnyContent> = "[Calendar Events Contacts Mail Messages Notes Photos Reminders Voice Recordings Bookmarks]") -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `WFInputText` | - |
| `limit` | `Number` | No | `5` | `WFSpotlightSearchLimit` | - |
| `resultType` | `List<AnyContent>` | No | `[Calendar Events Contacts Mail Messages Notes Photos Reminders Voice Recordings Bookmarks]` | `WFSpotlightSearchResultType` | - |

---

### `searchAppStore`

**Title:** Search App Store  
**Apple Identifier:** `is.workflow.actions.searchappstore`  
```cherri
searchAppStore(query: Text, country?: Text, attribute?: Text, entity?: Text, limit?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `WFSearchTerm` | - |
| `country` | `Text` | No | - | `WFCountry` | - |
| `attribute` | `Text` | No | - | `WFAttribute` | - |
| `entity` | `Text` | No | - | `WFEntity` | - |
| `limit` | `Number` | No | - | `WFItemLimit` | - |

---

### `searchGiphy`

**Title:** Search Giphy  
**Apple Identifier:** `is.workflow.actions.giphy`  

Gets GIFs from Giphy for a search query.

```cherri
searchGiphy(query: Text, selectMultiple?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `WFGiphyQuery` | - |
| `selectMultiple` | `Bool` | No | `false` | `WFGiphySelectMultiple` | - |

---

### `searchPasswords`

**Title:** Search Passwords  
**Apple Identifier:** `is.workflow.actions.openpasswords`  

Searches passwords in the Passwords app.

```cherri
searchPasswords(query: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `WFShowPasswordsSearchTerm` | - |

---

### `searchPhotos`

**Title:** Search Photos  
**Apple Identifier:** `com.apple.mobileslideshow.PhotosSearchAssistantIntent`  
**Returns:** `List<AnyContent>`  
```cherri
searchPhotos(criteria: Text) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `criteria` | `Text` | Yes | - | `criteria` | - |

---

### `searchPodcasts`

**Title:** Search Podcasts  
**Apple Identifier:** `is.workflow.actions.searchpodcasts`  
```cherri
searchPodcasts(query: Text, country?: Text, attribute?: Text, entity?: Text, limit?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `WFSearchTerm` | - |
| `country` | `Text` | No | - | `WFCountry` | - |
| `attribute` | `Text` | No | - | `WFAttribute` | - |
| `entity` | `Text` | No | - | `WFEntity` | - |
| `limit` | `Number` | No | - | `WFItemLimit` | - |

---

### `searchShortcuts`

**Title:** Search Shortcuts  
**Apple Identifier:** `com.apple.shortcuts.SearchShortcutsAction`  

Search the users Shortcuts.

```cherri
searchShortcuts(query: Text, folder?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `searchPhrase` | - |
| `folder` | `AnyContent` | No | - | `folder` | - |

**App Intent:** `SearchShortcutsAction` (Bundle: `com.apple.shortcuts`)

---

### `searchWeb`

**Title:** Search Web  
**Apple Identifier:** `is.workflow.actions.searchweb`  

Search the web using a provided search engine and query.

```cherri
searchWeb(engine: Text, query: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `engine` | `Text` | Yes | - | `WFSearchWebDestination` | Amazon, Bing, DuckDuckGo, eBay, Google, Reddit, Twitter, Yahoo!, YouTube |
| `query` | `Text` | Yes | - | `WFInputText` | - |

---

### `searchiTunes`

**Title:** Search iTunes  
**Apple Identifier:** `is.workflow.actions.searchitunes`  

Search for music or media on iTunes.

```cherri
searchiTunes(query: Text, limit?: Number, country?: Text, attribute?: Text, entity?: Text, mediaType?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `WFSearchTerm` | - |
| `limit` | `Number` | No | - | `WFItemLimit` | - |
| `country` | `Text` | No | - | `WFCountry` | - |
| `attribute` | `Text` | No | - | `WFAttribute` | - |
| `entity` | `Text` | No | - | `WFEntity` | - |
| `mediaType` | `Text` | No | - | `WFMediaType` | - |

---

### `seek`

**Title:** Seek  
**Apple Identifier:** `is.workflow.actions.seek`  

Seek the currently playing media.

```cherri
seek(timeInterval?: Quantity = "[{number 0} {text sec}]", behavior?: Text = "To Time", route?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `timeInterval` | `Quantity` | No | `[{number 0} {text sec}]` | `WFTimeInterval` | hr, min, sec |
| `behavior` | `Text` | No | `To Time` | `WFSeekBehavior` | To Time, Forward By, Backward By |
| `route` | `AnyContent` | No | - | `WFMediaRoute` | - |

---

### `selectContact`

**Title:** Select Contact  
**Apple Identifier:** `is.workflow.actions.selectcontacts`  

Prompt the user to select a contact or multiple contacts. Returns selected contact.

```cherri
selectContact(multiple?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `multiple` | `Bool` | No | `false` | `WFSelectMultiple` | - |

---

### `selectContacts`

**Title:** Contacts  
**Apple Identifier:** `is.workflow.actions.contacts`  

Select contacts or specify a contact.

```cherri
selectContacts(contact?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contact` | `AnyContent` | No | - | `WFContact` | - |

---

### `selectDropboxFile`

**Title:** Select Dropbox File  
**Apple Identifier:** `is.workflow.actions.dropbox.open`  

Prompt the user to select one or optionally multiple files from Dropbox, starting at `initialPath`. Requires user to setup Dropbox account in Shortcuts app.

```cherri
selectDropboxFile(initialPath?: Text, selectMultiple?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `initialPath` | `Text` | No | - | `WFGetFileInitialDirectoryPath` | - |
| `selectMultiple` | `Bool` | No | `false` | `SelectMultiple` | - |

---

### `selectEmailAddress`

**Title:** Select Email Address  
**Apple Identifier:** `is.workflow.actions.selectemail`  

Prompt the user to select an email address from their contacts.

```cherri
selectEmailAddress()
```

---

### `selectFile`

**Title:** Select File  
**Apple Identifier:** `is.workflow.actions.file.select`  

Prompt the user to select one or optionally multiple files.

```cherri
selectFile(selectMultiple?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `selectMultiple` | `Bool` | No | `false` | `SelectMultiple` | - |

---

### `selectFolder`

**Title:** Select Folder  
**Apple Identifier:** `is.workflow.actions.file.select`  
**Returns:** `File`  

Prompt the user to select one or optionally multiple folders.

```cherri
selectFolder(selectMultiple?: Bool = false) -> File
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `selectMultiple` | `Bool` | No | `false` | `SelectMultiple` | - |

---

### `selectMusic`

**Title:** Select Music  
**Apple Identifier:** `is.workflow.actions.exportsong`  

Prompt the user to select music.

```cherri
selectMusic(selectMultiple?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `selectMultiple` | `Bool` | No | `false` | `WFExportSongActionSelectMultiple` | - |

---

### `selectPhoneNumber`

**Title:** Select Phone Number  
**Apple Identifier:** `is.workflow.actions.selectphone`  

Prompt the user to select a phone number from their contacts.

```cherri
selectPhoneNumber()
```

---

### `selectPhotos`

**Title:** Select Photos  
**Apple Identifier:** `is.workflow.actions.selectphoto`  

Prompt the user to select from their photo library.

```cherri
selectPhotos(selectMultiple?: Bool = false, types?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `selectMultiple` | `Bool` | No | `false` | `WFSelectMultiplePhotos` | - |
| `types` | `Text` | No | - | `WFPhotoPickerTypes` | - |

---

### `sendEmail`

**Title:** Send Email  
**Apple Identifier:** `is.workflow.actions.sendemail`  

Send an email to a contact.

```cherri
sendEmail(contact: AnyContent, from: Text, subject: Text, body: Text, prompt?: Bool = true, draft?: Bool = false, cc?: AnyContent, bcc?: AnyContent, account?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contact` | `AnyContent` | Yes | - | `WFSendEmailActionToRecipients` | - |
| `from` | `Text` | Yes | - | `WFSendEmailActionFrom` | - |
| `subject` | `Text` | Yes | - | `WFSendEmailActionSubject` | - |
| `body` | `Text` | Yes | - | `WFSendEmailActionInputAttachments` | - |
| `prompt` | `Bool` | No | `true` | `WFSendEmailActionShowComposeSheet` | - |
| `draft` | `Bool` | No | `false` | `WFSendEmailActionSaveAsDraft` | - |
| `cc` | `AnyContent` | No | - | `WFSendEmailActionCcRecipients` | - |
| `bcc` | `AnyContent` | No | - | `WFSendEmailActionBccRecipients` | - |
| `account` | `AnyContent` | No | - | `WFEmailAccountActionSelectedAccount` | - |

---

### `sendMessage`

**Title:** Send Message  
**Apple Identifier:** `is.workflow.actions.sendmessage`  

Send an SMS/iMessage to a contact.

```cherri
sendMessage(contact: AnyContent, message: Text, prompt?: Bool = false, prefix?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contact` | `AnyContent` | Yes | - | `WFSendMessageActionRecipients` | - |
| `message` | `Text` | Yes | - | `WFSendMessageContent` | - |
| `prompt` | `Bool` | No | `false` | `ShowWhenRun` | - |
| `prefix` | `Text` | No | - | `WFSendMessagePrefix` | - |

---

### `setAirdropReceiving`

**Title:** Set AirDrop Receiving  
**Apple Identifier:** `is.workflow.actions.setairdropreceiving`  

Set the AirDrop receiving setting.

```cherri
setAirdropReceiving(state?: Text = "Everyone")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `state` | `Text` | No | `Everyone` | `WFAirDropState` | Off, No One, Contacts Only, Everyone |

---

### `setAirplaneMode`

**Title:** Set Airplane Mode  
**Apple Identifier:** `is.workflow.actions.airplanemode.set`  
```cherri
setAirplaneMode(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setAlarmVolume`

**Title:** Set Alarm Volume  
**Apple Identifier:** `is.workflow.actions.setvolume`  

Set the volume of alarms and timers.

```cherri
setAlarmVolume(volume: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `volume` | `Number` | Yes | - | `WFVolume` | - |

---

### `setAlertVolume`

**Title:** Set Alert Volume  
**Apple Identifier:** `is.workflow.actions.setvolume`  

Set the volume of alerts and system sounds.

```cherri
setAlertVolume(volume: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `volume` | `Number` | Yes | - | `WFVolume` | - |

---

### `setAlwaysOnDisplay`

**Title:** Set Always On Display  
**Apple Identifier:** `is.workflow.actions.display.always-on.set`  

Set or toggle Always On Display on a supported iPhone. Show When Run keeps the native default.

```cherri
setAlwaysOnDisplay(status: Bool, showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |
| `showWhenRun` | `Bool` | No | `true` | `ShowWhenRun` | - |

---

### `setAnnounceNotifications`

**Title:** Set Announce Notifications  
**Apple Identifier:** `is.workflow.actions.announcenotifications.set`  

Turn announce notifications on or off.

```cherri
setAnnounceNotifications(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setAutoAnswerCalls`

**Title:** Set Auto Answer Calls  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleAutoAnswerCallsIntent`  
```cherri
setAutoAnswerCalls(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setBackgroundSound`

**Title:** Set Background Sound  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UASetBackgroundSoundIntent`  

Set the background sound that plays.

```cherri
setBackgroundSound(sound?: Text = "BalancedNoise")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `sound` | `Text` | No | `BalancedNoise` | `backgroundSound` | BalancedNoise, BrightNoise, DarkNoise, Ocean, Rain, Stream, Babble, Steam, Airplane, Boat, Bus, Train, RainOnRoof, QuietNight, Fire, Night |

---

### `setBackgroundSounds`

**Title:** Set Background Sounds  
**Apple Identifier:** `com.apple.UniversalAccess.AXSettingsShortcuts.AXToggleBackgroundSoundsIntent`  
```cherri
setBackgroundSounds(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setBackgroundSoundsTimer`

**Title:** Set Background Sounds Timer Interval  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UASetBackgroundSoundsTimerIntent`  
```cherri
setBackgroundSoundsTimer(interval?: Text = "duration", duration?: AnyContent, endInterval?: AnyContent, always?: Bool = false, showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `interval` | `Text` | No | `duration` | `interval` | duration, endInterval |
| `duration` | `AnyContent` | No | - | `duration` | - |
| `endInterval` | `AnyContent` | No | - | `endInterval` | - |
| `always` | `Bool` | No | `false` | `always` | - |
| `showWhenRun` | `Bool` | No | `true` | `ShowWhenRun` | - |

---

### `setBackgroundSoundsVolume`

**Title:** Set Background Sound Volume  
**Apple Identifier:** `com.apple.UniversalAccess.UASettingsShortcuts.UASetBackgroundSoundsVolumeIntent`  
```cherri
setBackgroundSoundsVolume(volume: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `volume` | `Number` | Yes | - | `volumeValue` | - |

---

### `setBluetooth`

**Title:** Set Bluetooth  
**Apple Identifier:** `is.workflow.actions.bluetooth.set`  
```cherri
setBluetooth(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setBrightness`

**Title:** Set Brightness  
**Apple Identifier:** `is.workflow.actions.setbrightness`  
```cherri
setBrightness(brightness: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `brightness` | `Number` | Yes | - | `WFBrightness` | - |

---

### `setCellularData`

**Title:** Set Cellular Data  
**Apple Identifier:** `is.workflow.actions.cellulardata.set`  
```cherri
setCellularData(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setClassicInvert`

**Title:** Set Classic Invert  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleClassicInvertIntent`  
```cherri
setClassicInvert(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setClipboard`

**Title:** Set Clipboard  
**Apple Identifier:** `is.workflow.actions.setclipboard`  

Set the contents of the clipboard.

```cherri
setClipboard(value: AnyContent, local?: Bool = false, expire?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `value` | `AnyContent` | Yes | - | `WFInput` | - |
| `local` | `Bool` | No | `false` | `WFLocalOnly` | - |
| `expire` | `Text` | No | - | `WFExpirationDate` | - |

---

### `setClosedCaptionsSDH`

**Title:** Set Closed Captions SDH  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleCaptionsIntent`  
```cherri
setClosedCaptionsSDH(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setColorFilters`

**Title:** Set Color Filters  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleColorFiltersIntent`  
```cherri
setColorFilters(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setContrast`

**Title:** Set Contrast  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleContrastIntent`  
```cherri
setContrast(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setHotspot`

**Title:** Set Personal Hotspot  
**Apple Identifier:** `is.workflow.actions.personalhotspot.set`  
```cherri
setHotspot(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setHotspotPassword`

**Title:** Set Personal Hotspot Password  
**Apple Identifier:** `is.workflow.actions.personalhotspot.password.set`  

Update the password to your personal hotspot.

```cherri
setHotspotPassword(newPassword: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `newPassword` | `Text` | Yes | - | `WFInput` | - |

---

### `setLEDFlash`

**Title:** Set LED Flash  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleLEDFlashIntent`  
```cherri
setLEDFlash(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setLeftRightBalance`

**Title:** Set Left-Right Balance  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXSetLeftRightBalanceIntent`  
```cherri
setLeftRightBalance(status: Bool, value?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |
| `value` | `Number` | No | - | `value` | - |

---

### `setLiveCaptions`

**Title:** Set Live Captions  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleLiveCaptionsIntent`  
```cherri
setLiveCaptions(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setLowPowerMode`

**Title:** Set Low Power Mode  
**Apple Identifier:** `is.workflow.actions.lowpowermode.set`  
```cherri
setLowPowerMode(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setMediaBackgroundSounds`

**Title:** Set Media Background Sounds  
**Apple Identifier:** `com.apple.UniversalAccess.AXSettingsShortcuts.AXToggleBackgroundSoundsIntent`  
```cherri
setMediaBackgroundSounds(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setMetadata`

**Title:** Set Media Metadata  
**Apple Identifier:** `is.workflow.actions.encodemedia`  
```cherri
setMetadata(media: AnyContent, artwork?: AnyContent, title?: Text, artist?: Text, album?: Text, genre?: Text, year?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `media` | `AnyContent` | Yes | - | `WFMedia` | - |
| `artwork` | `AnyContent` | No | - | `WFMetadataArtwork` | - |
| `title` | `Text` | No | - | `WFMetadataTitle` | - |
| `artist` | `Text` | No | - | `WFMetadataArtist` | - |
| `album` | `Text` | No | - | `WFMetadataAlbum` | - |
| `genre` | `Text` | No | - | `WFMetadataGenre` | - |
| `year` | `Text` | No | - | `WFMetadataYear` | - |

---

### `setMonoAudio`

**Title:** Set Mono Audio  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleMonoAudioIntent`  
```cherri
setMonoAudio(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setName`

**Title:** Set Name  
**Apple Identifier:** `is.workflow.actions.setitemname`  

Set the name of an item.

```cherri
setName(item: AnyContent, name: Text, includeFileExtension?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `item` | `AnyContent` | Yes | - | `WFInput` | - |
| `name` | `Text` | Yes | - | `WFName` | - |
| `includeFileExtension` | `Bool` | No | `false` | `WFDontIncludeFileExtension` | - |

---

### `setNightShift`

**Title:** Set Night Shift  
**Apple Identifier:** `is.workflow.actions.nightshift.set`  
```cherri
setNightShift(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setNoiseControlMode`

**Title:** Set Noise Control Mode  
**Apple Identifier:** `is.workflow.actions.listeningmode.set`  

Set AirPods noise control / listening mode.

```cherri
setNoiseControlMode(mode: Text, route?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `mode` | `Text` | Yes | - | `WFListeningMode` | - |
| `route` | `AnyContent` | No | - | `WFRoute` | - |

---

### `setOrientationLock`

**Title:** Set Orientation Lock  
**Apple Identifier:** `is.workflow.actions.orientationlock.set`  
```cherri
setOrientationLock(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setParkedCar`

**Title:** Set Parked Car  
**Apple Identifier:** `is.workflow.actions.setparkedcar`  
**Returns:** `AnyContent`  

Set the location and notes for your parked car.

```cherri
setParkedCar(location: AnyContent, notes?: Text, photo?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `WFLocation` | - |
| `notes` | `Text` | No | - | `WFSetParkedCarNotes` | - |
| `photo` | `AnyContent` | No | - | `WFImage` | - |

---

### `setPlaybackDestination`

**Title:** Set Playback Destination  
**Apple Identifier:** `is.workflow.actions.setplaybackdestination`  

Route audio to a playback destination.

```cherri
setPlaybackDestination(route: AnyContent, operation?: Text = "Set")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `route` | `AnyContent` | Yes | - | `WFMediaRoute` | - |
| `operation` | `Text` | No | `Set` | `WFMediaRouteOperation` | - |

---

### `setReduceMotion`

**Title:** Set Reduce Motion  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleReduceMotionIntent`  
```cherri
setReduceMotion(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setReduceTransparency`

**Title:** Set Reduce Transparency  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleTransparencyIntent`  
```cherri
setReduceTransparency(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setRingtoneVolume`

**Title:** Set Ringtone Volume  
**Apple Identifier:** `is.workflow.actions.setvolume`  
```cherri
setRingtoneVolume(volume: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `volume` | `Number` | Yes | - | `WFVolume` | - |

---

### `setSilenceUnknownCallers`

**Title:** Set Silence Unknown Callers  
**Apple Identifier:** `is.workflow.actions.silenceunknowncallers.set`  

Turn silence unknown callers on or off.

```cherri
setSilenceUnknownCallers(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setSmartInvert`

**Title:** Set Smart Invert  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleSmartInvertIntent`  
```cherri
setSmartInvert(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setSoundRecognition`

**Title:** Set Sound Recognition  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleSoundDetectionIntent`  
```cherri
setSoundRecognition(operation?: Text = "activate")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | No | `activate` | `operation` | pause, activate, toggle |

---

### `setStageManager`

**Title:** Set Stage Manager  
**Apple Identifier:** `is.workflow.actions.stagemanager.set`  
```cherri
setStageManager(status: Bool, showDock?: Bool = true, showRecentApps?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |
| `showDock` | `Bool` | No | `true` | `showDock` | - |
| `showRecentApps` | `Bool` | No | `true` | `showRecentApps` | - |

---

### `setSwitchControl`

**Title:** Set Switch Control  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleSwitchControlIntent`  
```cherri
setSwitchControl(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setTextSize`

**Title:** Set Text Size  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXSetLargeTextIntent`  

Sets the system text size.

```cherri
setTextSize(size: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `size` | `Text` | Yes | - | `textSize` | Accessibility Extra Extra Extra Large, Accessibility Extra Extra Large, Accessibility Extra Large, Accessibility Large, Accessibility Medium, Extra Extra Extra Large, Extra Extra Large, Extra Large, Default, Medium, Small, Extra Small |

---

### `setTrueTone`

**Title:** Set True Tone  
**Apple Identifier:** `is.workflow.actions.truetone.set`  
```cherri
setTrueTone(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setVPN`

**Title:** Set VPN  
**Apple Identifier:** `is.workflow.actions.vpn.set`  

Connect, disconnect, or toggle a VPN configuration.

```cherri
setVPN(operation: Text, vpn?: AnyContent, onDemand?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `WFVPNOperation` | Connect, Disconnect, Set On Demand, Toggle, Toggle On Demand |
| `vpn` | `AnyContent` | No | - | `WFVPN` | - |
| `onDemand` | `Bool` | No | - | `WFOnDemandValue` | - |

---

### `setValue`

**Title:** Set Value in Dictionary  
**Apple Identifier:** `is.workflow.actions.setvalueforkey`  
**Returns:** `Map<Text, AnyContent>`  

Set the value of `key` to `value` in `dictionary`.

```cherri
setValue(dictionary: AnyContent, key: Text, value: Text) -> Map<Text, AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `dictionary` | `AnyContent` | Yes | - | `WFDictionary` | - |
| `key` | `Text` | Yes | - | `WFDictionaryKey` | - |
| `value` | `Text` | Yes | - | `WFDictionaryValue` | - |

---

### `setVoiceControl`

**Title:** Set Voice Control  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleVoiceControlIntent`  
```cherri
setVoiceControl(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setVolume`

**Title:** Set Volume  
**Apple Identifier:** `is.workflow.actions.setvolume`  
```cherri
setVolume(volume: Number, setting?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `volume` | `Number` | Yes | - | `WFVolume` | - |
| `setting` | `Text` | No | - | `WFVolumeSetting` | - |

---

### `setWallpaper`

**Title:** Set Wallpaper  
**Apple Identifier:** `is.workflow.actions.wallpaper.set`  

Sets the device wallpaper to `input`.

```cherri
setWallpaper(input: AnyContent, poster?: AnyContent, location?: Text, legibilityBlur?: Bool, perspectiveZoom?: Bool, showPreview?: Bool, smartCrop?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |
| `poster` | `AnyContent` | No | - | `WFSelectedPoster` | - |
| `location` | `Text` | No | - | `WFWallpaperLocation` | - |
| `legibilityBlur` | `Bool` | No | - | `WFWallpaperLegibilityBlur` | - |
| `perspectiveZoom` | `Bool` | No | - | `WFWallpaperPerspectiveZoom` | - |
| `showPreview` | `Bool` | No | - | `WFWallpaperShowPreview` | - |
| `smartCrop` | `Bool` | No | - | `WFWallpaperSmartCrop` | - |

---

### `setWhitePoint`

**Title:** Set White Point  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleWhitePointIntent`  
```cherri
setWhitePoint(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `setWifi`

**Title:** Set Wifi  
**Apple Identifier:** `is.workflow.actions.wifi.set`  
```cherri
setWifi(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `OnValue` | - |

---

### `setZoom`

**Title:** Set Zoom  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleZoomIntent`  
```cherri
setZoom(status: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `Bool` | Yes | - | `state` | - |

---

### `share`

**Title:** Share  
**Apple Identifier:** `is.workflow.actions.share`  

Prompt the user to share `input`.

```cherri
share(input: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `show`

**Title:** Show Result  
**Apple Identifier:** `is.workflow.actions.showresult`  
**Returns:** `Void`  

Show `input`.

```cherri
show(input: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `Text` | - |

---

### `showControlCenter`

**Title:** Show Control Center  
**Apple Identifier:** `com.apple.ShortcutsActions.ShowControlCenterAction`  

Open the control center on the device.

```cherri
showControlCenter(operation?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | No | - | `operation` | hide, show, toggle |

**App Intent:** `ShowControlCenterAction` (Bundle: `com.apple.ShortcutsActions`)

---

### `showInCalendar`

**Title:** Open Event in Calendar  
**Apple Identifier:** `is.workflow.actions.showincalendar`  

Show `event` in the calendar app.

```cherri
showInCalendar(event: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `event` | `AnyContent` | Yes | - | `WFEvent` | - |

---

### `showIniTunes`

**Title:** Show In iTunes  
**Apple Identifier:** `is.workflow.actions.showinstore`  
```cherri
showIniTunes(product: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `product` | `AnyContent` | Yes | - | `WFProduct` | - |

---

### `showNewsToday`

**Title:** Show Today Feed  
**Apple Identifier:** `com.apple.news.TodayIntent`  
```cherri
showNewsToday(showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `showWhenRun` | `Bool` | No | `true` | `ShowWhenRun` | - |

---

### `showNewsTopic`

**Title:** Show Topic  
**Apple Identifier:** `com.apple.news.TagIntent`  
```cherri
showNewsTopic(tag: AnyContent, showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `tag` | `AnyContent` | Yes | - | `tag` | - |
| `showWhenRun` | `Bool` | No | `true` | `ShowWhenRun` | - |

---

### `showNotesFolder`

**Title:** Show Notes Folder  
**Apple Identifier:** `com.apple.Notes.ICNotesFolderIntent`  
```cherri
showNotesFolder(folder: AnyContent, showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `folder` | `AnyContent` | Yes | - | `folder` | - |
| `showWhenRun` | `Bool` | No | `true` | `ShowWhenRun` | - |

---

### `showNotification`

**Title:** Show Notification  
**Apple Identifier:** `is.workflow.actions.notification`  

Shows a custom notification message.

```cherri
showNotification(body: Text, title?: Text, playSound?: Bool = true, attachment?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `body` | `Text` | Yes | - | `WFNotificationActionBody` | - |
| `title` | `Text` | No | - | `WFNotificationActionTitle` | - |
| `playSound` | `Bool` | No | `true` | `WFNotificationActionSound` | - |
| `attachment` | `AnyContent` | No | - | `WFInput` | - |

---

### `showQuickNote`

**Title:** Show Quick Note  
**Apple Identifier:** `com.apple.mobilenotes.ShowQuickNoteIntent`  

Show quick note.

```cherri
showQuickNote()
```

---

### `showWeather`

**Title:** Show Weather  
**Apple Identifier:** `com.apple.weather.WeatherIntent`  
```cherri
showWeather(location: AnyContent, showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `location` | - |
| `showWhenRun` | `Bool` | No | `true` | `ShowWhenRun` | - |

---

### `showWebpage`

**Title:** Show Webpage  
**Apple Identifier:** `is.workflow.actions.showwebpage`  

Show webpage using Safari.

```cherri
showWebpage(url: Text, useReader?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFURL` | - |
| `useReader` | `Bool` | No | - | `WFEnterSafariReader` | - |

---

### `shutdown`

**Title:** Shut Down  
**Apple Identifier:** `is.workflow.actions.reboot`  

Power off the device.

```cherri
shutdown()
```

---

### `skipBack`

**Title:** Skip Back  
**Apple Identifier:** `is.workflow.actions.skipback`  

Go to the previous song.

```cherri
skipBack(route?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `route` | `AnyContent` | No | - | `WFMediaRoute` | - |

---

### `skipFwd`

**Title:** Skip Forward  
**Apple Identifier:** `is.workflow.actions.skipforward`  

Go to the next song.

```cherri
skipFwd(route?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `route` | `AnyContent` | No | - | `WFMediaRoute` | - |

---

### `sleep`

**Title:** Sleep  
**Apple Identifier:** `is.workflow.actions.sleep`  
**Returns:** `Void`  

Puts the Mac to sleep.

```cherri
sleep()
```

---

### `speak`

**Title:** Speak  
**Apple Identifier:** `is.workflow.actions.speaktext`  

Speaks the provided text, optionally in another language.

```cherri
speak(prompt: Text, waitUntilFinished?: Bool = true, language?: Text, rate?: Number, pitch?: Number, voice?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | Yes | - | `WFText` | - |
| `waitUntilFinished` | `Bool` | No | `true` | `WFSpeakTextWait` | - |
| `language` | `Text` | No | - | `WFSpeakTextLanguage` | - |
| `rate` | `Number` | No | - | `WFSpeakTextRate` | - |
| `pitch` | `Number` | No | - | `WFSpeakTextPitch` | - |
| `voice` | `Text` | No | - | `WFSpeakTextVoice` | - |

---

### `splitPDF`

**Title:** Split PDF  
**Apple Identifier:** `is.workflow.actions.splitpdf`  
**Returns:** `List<AnyContent>`  

Splits a PDF into pages.

```cherri
splitPDF(pdf: AnyContent) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `pdf` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `startScreensaver`

**Title:** Start Screensaver  
**Apple Identifier:** `is.workflow.actions.startscreensaver`  
**Returns:** `Void`  
```cherri
startScreensaver()
```

---

### `startShazam`

**Title:** Start Shazam  
**Apple Identifier:** `is.workflow.actions.shazamMedia`  

Prompt the user to play music for Shazam to recognize. Returns Shazam result.

```cherri
startShazam(show?: Bool = true, showError?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `show` | `Bool` | No | `true` | `WFShazamMediaActionShowWhenRun` | - |
| `showError` | `Bool` | No | `true` | `WFShazamMediaActionErrorIfNotRecognized` | - |

---

### `startTimer`

**Title:** Start Timer  
**Apple Identifier:** `is.workflow.actions.timer.start`  

Creates a new timer.

```cherri
startTimer(duration?: Quantity = "[{number 0} {text min}]")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `duration` | `Quantity` | No | `[{number 0} {text min}]` | `WFDuration` | hr, min, sec |

---

### `statistic`

**Title:** Statistic  
**Apple Identifier:** `is.workflow.actions.statistics`  

Perform a statistical operation on `input`.

```cherri
statistic(operation: Text, input: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `WFStatisticsOperation` | Average, Minimum, Maximum, Sum, Median, Mode, Range, Standard Deviation |
| `input` | `AnyContent` | Yes | - | `Input` | - |

---

### `stop`

**Title:** Stop Shortcut  
**Apple Identifier:** `is.workflow.actions.exit`  

Stops the shortcut.

```cherri
stop()
```

---

### `storeValue`

**Title:** Store Content  
**Apple Identifier:** `is.workflow.actions.setstoredcontent`  

Store content by a key, optionally globally or specific to the Shortcut.

```cherri
storeValue(key: Text, value: Text, global?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `key` | `Text` | Yes | - | `WFStoredContentKey` | - |
| `value` | `Text` | Yes | - | `WFInput` | - |
| `global` | `Bool` | No | `false` | `WFStoredContentGlobalValue` | - |

---

### `streetAddress`

**Title:** Street Address  
**Apple Identifier:** `is.workflow.actions.address`  

Create a location value with an address.

```cherri
streetAddress(addressLine1: Text, addressLine2: Text, city: Text, state: Text, country: Text, zipCode: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `addressLine1` | `Text` | Yes | - | `WFAddressLine1` | - |
| `addressLine2` | `Text` | Yes | - | `WFAddressLine2` | - |
| `city` | `Text` | Yes | - | `WFCity` | - |
| `state` | `Text` | Yes | - | `WFState` | - |
| `country` | `Text` | Yes | - | `WFCountry` | - |
| `zipCode` | `Number` | Yes | - | `WFPostalCode` | - |

---

### `stripImageMetadata`

**Title:** Strip Image Metadata  
**Apple Identifier:** `is.workflow.actions.image.convert`  
```cherri
stripImageMetadata(image: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `stripMediaMetadata`

**Title:** Strip Media Metadata  
**Apple Identifier:** `is.workflow.actions.encodemedia`  
```cherri
stripMediaMetadata(media: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `media` | `AnyContent` | Yes | - | `WFMedia` | - |

---

### `switchWallpaper`

**Title:** Switch Between Wallpapers  
**Apple Identifier:** `is.workflow.actions.posters.switch`  

Switches to a supplied Lock Screen wallpaper on devices that support wallpaper switching. A linked Focus is activated too.

```cherri
switchWallpaper(wallpaper: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `wallpaper` | `AnyContent` | Yes | - | `WFPoster` | - |

---

### `takeInteractiveScreenshot`

**Title:** Take Interactive Screenshot  
**Apple Identifier:** `is.workflow.actions.takescreenshot`  
**Returns:** `Image`  
```cherri
takeInteractiveScreenshot(selection?: Text = "Window") -> Image
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `selection` | `Text` | No | `Window` | `WFTakeScreenshotActionInteractiveSelectionType` | Window, Custom |

---

### `takePhoto`

**Title:** Take Photo  
**Apple Identifier:** `is.workflow.actions.takephoto`  

Prompt the user to take one or more photos.

```cherri
takePhoto(count?: Number = 1, showPreview?: Bool = true, camera?: Text = "Back")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `count` | `Number` | No | `1` | `WFPhotoCount` | - |
| `showPreview` | `Bool` | No | `true` | `WFCameraCaptureShowPreview` | - |
| `camera` | `Text` | No | `Back` | `WFCameraCaptureDevice` | Front, Back |

---

### `takeScreenshot`

**Title:** Take Screenshot  
**Apple Identifier:** `is.workflow.actions.takescreenshot`  
```cherri
takeScreenshot(mainMonitorOnly?: Bool = false, ignoreAssistanceLayers?: Bool = false)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `mainMonitorOnly` | `Bool` | No | `false` | `WFTakeScreenshotMainMonitorOnly` | - |
| `ignoreAssistanceLayers` | `Bool` | No | `false` | `WFTakeScreenshotIgnoreContextualAssistanceLayers` | - |

---

### `takeVideo`

**Title:** Take Photo  
**Apple Identifier:** `is.workflow.actions.takevideo`  

Prompt the user to start recording a video.

```cherri
takeVideo(camera?: Text = "Back", quality?: Text = "High", recordingStart?: Text = "Immediately")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `camera` | `Text` | No | `Back` | `WFCameraCaptureDevice` | Front, Back |
| `quality` | `Text` | No | `High` | `WFCameraCaptureQuality` | Low, Medium, High |
| `recordingStart` | `Text` | No | `Immediately` | `WFRecordingStart` | On Tap, Immediately |

---

### `text`

**Apple Identifier:** `is.workflow.actions.gettext`  
**Returns:** `Text`  
```cherri
text(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `WFTextActionText` | - |

---

### `titleCase`

**Title:** Title Case  
**Apple Identifier:** `is.workflow.actions.text.changecase`  
**Returns:** `Text`  

Capitalizes the text with Title Case.

```cherri
titleCase(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `toggleAirplaneMode`

**Title:** Toggle Airplane Mode  
**Apple Identifier:** `is.workflow.actions.airplanemode.set`  
```cherri
toggleAirplaneMode()
```

---

### `toggleAlwaysOnDisplay`

**Title:** Toggle Always On Display  
**Apple Identifier:** `is.workflow.actions.display.always-on.set`  

Set or toggle Always On Display on a supported iPhone. Show When Run keeps the native default.

```cherri
toggleAlwaysOnDisplay(showWhenRun?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `showWhenRun` | `Bool` | No | `true` | `ShowWhenRun` | - |

---

### `toggleAnnounceNotifications`

**Title:** Toggle Announce Notifications  
**Apple Identifier:** `is.workflow.actions.announcenotifications.set`  

Turn announce notifications on or off.

```cherri
toggleAnnounceNotifications()
```

---

### `toggleAppearance`

**Title:** Toggle Appearance  
**Apple Identifier:** `is.workflow.actions.appearance`  
```cherri
toggleAppearance()
```

---

### `toggleAutoAnswerCalls`

**Title:** Toggle Auto Answer Calls  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleAutoAnswerCallsIntent`  
```cherri
toggleAutoAnswerCalls()
```

---

### `toggleBackgroundSounds`

**Title:** Toggle Background Sounds  
**Apple Identifier:** `com.apple.UniversalAccess.AXSettingsShortcuts.AXToggleBackgroundSoundsIntent`  
```cherri
toggleBackgroundSounds()
```

---

### `toggleBluetooth`

**Title:** Toggle Bluetooth  
**Apple Identifier:** `is.workflow.actions.bluetooth.set`  
```cherri
toggleBluetooth()
```

---

### `toggleCellularData`

**Title:** Toggle Cellular Data  
**Apple Identifier:** `is.workflow.actions.cellulardata.set`  
```cherri
toggleCellularData()
```

---

### `toggleClassicInvert`

**Title:** Toggle Classic Invert  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleClassicInvertIntent`  
```cherri
toggleClassicInvert()
```

---

### `toggleClosedCaptionsSDH`

**Title:** Toggle Closed Captions SDH  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleCaptionsIntent`  
```cherri
toggleClosedCaptionsSDH()
```

---

### `toggleColorFilters`

**Title:** Toggle Color Filters  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleColorFiltersIntent`  
```cherri
toggleColorFilters()
```

---

### `toggleContrast`

**Title:** Toggle Contrast  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleContrastIntent`  
```cherri
toggleContrast()
```

---

### `toggleDND`

**Title:** Toggle Do Not Disturb  
**Apple Identifier:** `is.workflow.actions.dnd.set`  
```cherri
toggleDND()
```

---

### `toggleFlashlight`

**Title:** Toggle On Flashlight  
**Apple Identifier:** `is.workflow.actions.flashlight`  

Toggle the flashlight on the device with optional brightness setting.

```cherri
toggleFlashlight(brightness?: Number = 0.5)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `brightness` | `Number` | No | `0.5` | `WFFlashlightLevel` | - |

---

### `toggleHotspot`

**Title:** Toggle Personal Hotspot  
**Apple Identifier:** `is.workflow.actions.personalhotspot.set`  
```cherri
toggleHotspot()
```

---

### `toggleLEDFlash`

**Title:** Toggle LED Flash  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleLEDFlashIntent`  
```cherri
toggleLEDFlash()
```

---

### `toggleLeftRightBalance`

**Title:** Toggle Left-Right Balance  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXSetLeftRightBalanceIntent`  
```cherri
toggleLeftRightBalance(value?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `value` | `Number` | No | - | `value` | - |

---

### `toggleLiveCaptions`

**Title:** Toggle Live Captions  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleLiveCaptionsIntent`  
```cherri
toggleLiveCaptions()
```

---

### `toggleLowPowerMode`

**Title:** Toggle Low Power Mode  
**Apple Identifier:** `is.workflow.actions.lowpowermode.set`  
```cherri
toggleLowPowerMode()
```

---

### `toggleMediaBackgroundSounds`

**Title:** Toggle Media Background Sounds  
**Apple Identifier:** `com.apple.UniversalAccess.AXSettingsShortcuts.AXToggleBackgroundSoundsIntent`  
```cherri
toggleMediaBackgroundSounds()
```

---

### `toggleMonoAudio`

**Title:** Toggle Mono Audio  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleMonoAudioIntent`  
```cherri
toggleMonoAudio()
```

---

### `toggleNightShift`

**Title:** Toggle Night Shift  
**Apple Identifier:** `is.workflow.actions.nightshift.set`  
```cherri
toggleNightShift()
```

---

### `toggleOrientationLock`

**Title:** Toggle Orientation Lock  
**Apple Identifier:** `is.workflow.actions.orientationlock.set`  
```cherri
toggleOrientationLock()
```

---

### `togglePlayPause`

**Title:** Toggle Play/Pause  
**Apple Identifier:** `is.workflow.actions.pausemusic`  
```cherri
togglePlayPause(route?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `route` | `AnyContent` | No | - | `WFMediaRoute` | - |

---

### `toggleReduceMotion`

**Title:** Toggle Reduce Motion  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleReduceMotionIntent`  
```cherri
toggleReduceMotion()
```

---

### `toggleReduceTransparency`

**Title:** Toggle Reduce Transparency  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleTransparencyIntent`  
```cherri
toggleReduceTransparency()
```

---

### `toggleSilenceUnknownCallers`

**Title:** Toggle Silence Unknown Callers  
**Apple Identifier:** `is.workflow.actions.silenceunknowncallers.set`  

Turn silence unknown callers on or off.

```cherri
toggleSilenceUnknownCallers()
```

---

### `toggleSleepAlarm`

**Title:** Toggle Sleep Alarm  
**Apple Identifier:** `com.apple.mobiletimer.EditSleepAlarmIntent`  

Skips, unskips or toggles the next sleep alarm. Requires a Sleep schedule set up in the Health app.

```cherri
toggleSleepAlarm(operation: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | skip, unskip, toggle |

**App Intent:** `EditSleepAlarmIntent` (Bundle: `com.apple.mobiletimer`)

---

### `toggleSmartInvert`

**Title:** Toggle Smart Invert  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleSmartInvertIntent`  
```cherri
toggleSmartInvert()
```

---

### `toggleStageManager`

**Title:** Toggle Stage Manager  
**Apple Identifier:** `is.workflow.actions.stagemanager.set`  
```cherri
toggleStageManager(showDock?: Bool = true, showRecentApps?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `showDock` | `Bool` | No | `true` | `showDock` | - |
| `showRecentApps` | `Bool` | No | `true` | `showRecentApps` | - |

---

### `toggleSwitchControl`

**Title:** Toggle Switch Control  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleSwitchControlIntent`  
```cherri
toggleSwitchControl()
```

---

### `toggleTrueTone`

**Title:** Toggle True Tone  
**Apple Identifier:** `is.workflow.actions.truetone.set`  
```cherri
toggleTrueTone()
```

---

### `toggleVoiceControl`

**Title:** Toggle Voice Control  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleVoiceControlIntent`  
```cherri
toggleVoiceControl()
```

---

### `toggleWhitePoint`

**Title:** Toggle White Point  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleWhitePointIntent`  
```cherri
toggleWhitePoint()
```

---

### `toggleWifi`

**Title:** Toggle Wifi  
**Apple Identifier:** `is.workflow.actions.wifi.set`  
```cherri
toggleWifi()
```

---

### `toggleZoom`

**Title:** Toggle Zoom  
**Apple Identifier:** `com.apple.AccessibilityUtilities.AXSettingsShortcuts.AXToggleZoomIntent`  
```cherri
toggleZoom()
```

---

### `translate`

**Title:** Translate  
**Apple Identifier:** `is.workflow.actions.text.translate`  
**Returns:** `Text`  

Translate text.

```cherri
translate(text: Text, to: Text, from?: Text = "Detect Language") -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `WFInputText` | - |
| `to` | `Text` | Yes | - | `WFSelectedLanguage` | hi_IN, ja_JP, uk_UA, vi_VN, ar_AE, zh_CN, zh_TW, nl_NL, en_GB, en_US, fr_FR, de_DE, id_ID, it_IT, jp_JP, ko_KR, pl_PL, pt_BR, ru_RU, es_ES, th_TH, tr_TR, vn_VN |
| `from` | `Text` | No | `Detect Language` | `WFSelectedFromLanguage` | Detect Language, ar_AE, de_DE, en_GB, en_US, es_ES, fr_FR, hi_IN, id_ID, it_IT, ja_JP, ko_KR, nl_NL, pl_PL, pt_BR, ru_RU, th_TH, tr_TR, uk_UA, vi_VN, zh_CN, zh_TW, jp_JP, vn_VN |

---

### `trimVideo`

**Title:** Trim Video  
**Apple Identifier:** `is.workflow.actions.trimvideo`  

Prompts the user to trim the video.

```cherri
trimVideo(video: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `video` | `AnyContent` | Yes | - | `WFInputMedia` | - |

---

### `trimWhitespace`

**Title:** Trim Whitespace  
**Apple Identifier:** `is.workflow.actions.text.trimwhitespace`  
**Returns:** `Text`  

Trim any whitespace from the start and end of `text`.

```cherri
trimWhitespace(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `WFInput` | - |

---

### `typeOf`

**Title:** Get Type  
**Apple Identifier:** `is.workflow.actions.getitemtype`  
**Returns:** `Text`  

Get the type of input.

```cherri
typeOf(input: AnyContent) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `AnyContent` | Yes | - | `WFInput` | - |

---

### `unenhancePhotos`

**Title:** Unenhance Photos  
**Apple Identifier:** `com.apple.mobileslideshow.EnhanceIntent`  

Remove the auto enhancement from photos.

```cherri
unenhancePhotos(photos: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photos` | `AnyContent` | Yes | - | `assets` | - |

**App Intent:** `EnhanceIntent` (Bundle: `com.apple.mobileslideshow`)

---

### `unfavoritePhotos`

**Title:** Unfavorite Photos  
**Apple Identifier:** `com.apple.mobileslideshow.FavoriteAssetsIntent`  

Remove photos from Favorites.

```cherri
unfavoritePhotos(photos: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photos` | `AnyContent` | Yes | - | `assets` | - |

**App Intent:** `FavoriteAssetsIntent` (Bundle: `com.apple.mobileslideshow`)

---

### `unhidePhotos`

**Title:** Unhide Photos  
**Apple Identifier:** `com.apple.mobileslideshow.HideAssetsIntent`  

Unhide photos.

```cherri
unhidePhotos(photos: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photos` | `AnyContent` | Yes | - | `assets` | - |

**App Intent:** `HideAssetsIntent` (Bundle: `com.apple.mobileslideshow`)

---

### `uppercase`

**Title:** Uppercase  
**Apple Identifier:** `is.workflow.actions.text.changecase`  
**Returns:** `Text`  

Transforms the text to all uppercase.

```cherri
uppercase(text: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

---

### `urlDecode`

**Title:** URL Decode  
**Apple Identifier:** `is.workflow.actions.urlencode`  
**Returns:** `Text`  

Decode text from URL encoding.

```cherri
urlDecode(input: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `Text` | Yes | - | `WFInput` | - |

---

### `urlEncode`

**Title:** URL Encode  
**Apple Identifier:** `is.workflow.actions.urlencode`  
**Returns:** `Text`  

Encode text for a URL.

```cherri
urlEncode(input: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `input` | `Text` | Yes | - | `WFInput` | - |

---

### `vibrate`

**Title:** Vibrate Device  
**Apple Identifier:** `is.workflow.actions.vibrate`  
**Returns:** `Void`  

Vibrate the device. Only applies to Apple devices with the haptic engine.

```cherri
vibrate(hapticType?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `hapticType` | `Text` | No | - | `WFVibrateHapticType` | - |

---

### `wait`

**Title:** Wait  
**Apple Identifier:** `is.workflow.actions.delay`  
**Returns:** `Void`  

Wait a specified number of seconds.

```cherri
wait(seconds: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `seconds` | `Number` | Yes | - | `WFDelayTime` | - |

---

### `waitToReturn`

**Title:** Wait to Return  
**Apple Identifier:** `is.workflow.actions.waittoreturn`  
**Returns:** `Void`  

Wait for the user to return to Shortcuts.

```cherri
waitToReturn()
```

---

### `workLocation`

**Title:** Work Location  
**Apple Identifier:** `is.workflow.actions.location`  

Get the work location of whoever runs the shortcut.

```cherri
workLocation()
```

---

## Module: Intelligence

### `generateImage`

**Title:** Create Image using Image Playground  
**Apple Identifier:** `com.apple.GenerativePlaygroundApp.GenerateImageIntent`  

Generate an Image with a prompt using the Image Playground app.

```cherri
generateImage(prompt: Text, image?: AnyContent, style?: Text = "animation", saveToPlayground?: Text = "always")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | Yes | - | `prompt` | - |
| `image` | `AnyContent` | No | - | `image` | - |
| `style` | `Text` | No | `animation` | `` | animation, illustration, sketch, chatgpt, chatgpt_oil_painting, chatgpt_watercolor, chatgpt_vector, chatgpt_anime, chatgpt_print |
| `saveToPlayground` | `Text` | No | `always` | `saveToLibrary` | always, askWhenRun, never |

**App Intent:** `GenerateImageIntent` (Bundle: `com.apple.GenerativePlaygroundApp`)

---

## Module: Itorah

### `gsdCompleteTask`

**Title:** CompleteTaskIntent  
**Apple Identifier:** `com.itorah.gsd.CompleteTaskIntent`  
```cherri
gsdCompleteTask(task: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `CompleteTaskIntent` (Bundle: `com.itorah.gsd`)

---

### `gsdCreateTask`

**Title:** CreateTaskIntent  
**Apple Identifier:** `com.itorah.gsd.CreateTaskIntent`  
```cherri
gsdCreateTask(taskTitle: Text, quadrant?: AnyContent, dueDate?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `taskTitle` | `Text` | Yes | - | `taskTitle` | - |
| `quadrant` | `AnyContent` | No | - | `quadrant` | - |
| `dueDate` | `AnyContent` | No | - | `dueDate` | - |

**App Intent:** `CreateTaskIntent` (Bundle: `com.itorah.gsd`)

---

### `gsdDraftTask`

**Title:** DraftTaskIntent  
**Apple Identifier:** `com.itorah.gsd.DraftTaskIntent`  
```cherri
gsdDraftTask(taskTitle: Text, sourceURL?: Text, dueDate?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `taskTitle` | `Text` | Yes | - | `taskTitle` | - |
| `sourceURL` | `Text` | No | - | `sourceURL` | - |
| `dueDate` | `AnyContent` | No | - | `dueDate` | - |

**App Intent:** `DraftTaskIntent` (Bundle: `com.itorah.gsd`)

---

### `gsdOpenGSD`

**Title:** OpenGSDIntent  
**Apple Identifier:** `com.itorah.gsd.OpenGSDIntent`  
```cherri
gsdOpenGSD(destination?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `destination` | `AnyContent` | No | - | `destination` | - |

**App Intent:** `OpenGSDIntent` (Bundle: `com.itorah.gsd`)

---

### `hanlinAskHanlin`

**Title:** AskHanlinIntent  
**Apple Identifier:** `com.itorah.chavrusachat.AskHanlinIntent`  
**Returns:** `AnyContent`  
```cherri
hanlinAskHanlin(prompt?: Text, files?: AnyContent, urls?: AnyContent, model?: AnyContent, conversationID?: Text, conversationStorage?: AnyContent, responseMode?: AnyContent, toolMode?: AnyContent, capabilities?: AnyContent, search?: Bool, knowledge?: Bool, reasoning?: Bool, thinkingLength?: Number, temperature?: Number, topP?: Number, maxTokens?: Number, systemMessage?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | No | - | `prompt` | - |
| `files` | `AnyContent` | No | - | `files` | - |
| `urls` | `AnyContent` | No | - | `urls` | - |
| `model` | `AnyContent` | No | - | `model` | - |
| `conversationID` | `Text` | No | - | `conversationID` | - |
| `conversationStorage` | `AnyContent` | No | - | `conversationStorage` | - |
| `responseMode` | `AnyContent` | No | - | `responseMode` | - |
| `toolMode` | `AnyContent` | No | - | `toolMode` | - |
| `capabilities` | `AnyContent` | No | - | `capabilities` | - |
| `search` | `Bool` | No | - | `search` | - |
| `knowledge` | `Bool` | No | - | `knowledge` | - |
| `reasoning` | `Bool` | No | - | `reasoning` | - |
| `thinkingLength` | `Number` | No | - | `thinkingLength` | - |
| `temperature` | `Number` | No | - | `temperature` | - |
| `topP` | `Number` | No | - | `topP` | - |
| `maxTokens` | `Number` | No | - | `maxTokens` | - |
| `systemMessage` | `Text` | No | - | `systemMessage` | - |

**App Intent:** `AskHanlinIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinEnableChavrusaNotifications`

**Title:** EnableChavrusaNotificationsIntent  
**Apple Identifier:** `com.itorah.chavrusachat.EnableChavrusaNotificationsIntent`  
```cherri
hanlinEnableChavrusaNotifications()
```

**App Intent:** `EnableChavrusaNotificationsIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinHanlinAwaitInvocationResult`

**Title:** HanlinAwaitInvocationResultIntent  
**Apple Identifier:** `com.itorah.chavrusachat.HanlinAwaitInvocationResultIntent`  
**Returns:** `Text`  
```cherri
hanlinHanlinAwaitInvocationResult(invocationID: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `invocationID` | `Text` | Yes | - | `invocationID` | - |

**App Intent:** `HanlinAwaitInvocationResultIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinHanlinCancelInvocation`

**Title:** HanlinCancelInvocationIntent  
**Apple Identifier:** `com.itorah.chavrusachat.HanlinCancelInvocationIntent`  
**Returns:** `Text`  
```cherri
hanlinHanlinCancelInvocation(invocationID: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `invocationID` | `Text` | Yes | - | `invocationID` | - |

**App Intent:** `HanlinCancelInvocationIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinHanlinGetInvocationResult`

**Title:** HanlinGetInvocationResultIntent  
**Apple Identifier:** `com.itorah.chavrusachat.HanlinGetInvocationResultIntent`  
**Returns:** `AnyContent`  
```cherri
hanlinHanlinGetInvocationResult(invocationID: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `invocationID` | `Text` | Yes | - | `invocationID` | - |

**App Intent:** `HanlinGetInvocationResultIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinHanlinInvokeScriptAction`

**Title:** HanlinInvokeScriptActionIntent  
**Apple Identifier:** `com.itorah.chavrusachat.HanlinInvokeScriptActionIntent`  
**Returns:** `Text`  
```cherri
hanlinHanlinInvokeScriptAction(installedPackageID: Text, packageID: Text, generation: Number, entrypointID: Text, actionName: Text, parametersJSON: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `installedPackageID` | `Text` | Yes | - | `installedPackageID` | - |
| `packageID` | `Text` | Yes | - | `packageID` | - |
| `generation` | `Number` | Yes | - | `generation` | - |
| `entrypointID` | `Text` | Yes | - | `entrypointID` | - |
| `actionName` | `Text` | Yes | - | `actionName` | - |
| `parametersJSON` | `Text` | Yes | - | `parametersJSON` | - |

**App Intent:** `HanlinInvokeScriptActionIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinHanlinOpenInstalledMiniApp`

**Title:** HanlinOpenInstalledMiniAppIntent  
**Apple Identifier:** `com.itorah.chavrusachat.HanlinOpenInstalledMiniAppIntent`  
```cherri
hanlinHanlinOpenInstalledMiniApp(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `HanlinOpenInstalledMiniAppIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinHanlinPrepareMiniAppShare`

**Title:** HanlinPrepareMiniAppShareIntent  
**Apple Identifier:** `com.itorah.chavrusachat.HanlinPrepareMiniAppShareIntent`  
**Returns:** `AnyContent`  
```cherri
hanlinHanlinPrepareMiniAppShare(miniApp: AnyContent, text?: Text, parametersJSON?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `miniApp` | `AnyContent` | Yes | - | `miniApp` | - |
| `text` | `Text` | No | - | `text` | - |
| `parametersJSON` | `Text` | No | - | `parametersJSON` | - |

**App Intent:** `HanlinPrepareMiniAppShareIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinHanlinRefreshInvocationSnippet`

**Title:** HanlinRefreshInvocationSnippetIntent  
**Apple Identifier:** `com.itorah.chavrusachat.HanlinRefreshInvocationSnippetIntent`  
```cherri
hanlinHanlinRefreshInvocationSnippet(invocationID: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `invocationID` | `Text` | Yes | - | `invocationID` | - |

**App Intent:** `HanlinRefreshInvocationSnippetIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinHanlinRunScriptAction`

**Title:** HanlinRunScriptActionIntent  
**Apple Identifier:** `com.itorah.chavrusachat.HanlinRunScriptActionIntent`  
**Returns:** `Text`  
```cherri
hanlinHanlinRunScriptAction(action: AnyContent, input?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `action` | `AnyContent` | Yes | - | `action` | - |
| `input` | `Text` | No | - | `input` | - |

**App Intent:** `HanlinRunScriptActionIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinHanlinShowMiniAppSnippet`

**Title:** HanlinShowMiniAppSnippetIntent  
**Apple Identifier:** `com.itorah.chavrusachat.HanlinShowMiniAppSnippetIntent`  
**Returns:** `Text`  
```cherri
hanlinHanlinShowMiniAppSnippet(miniApp: AnyContent, text?: Text, parametersJSON?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `miniApp` | `AnyContent` | Yes | - | `miniApp` | - |
| `text` | `Text` | No | - | `text` | - |
| `parametersJSON` | `Text` | No | - | `parametersJSON` | - |

**App Intent:** `HanlinShowMiniAppSnippetIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinOpenVision`

**Title:** OpenVisionIntent  
**Apple Identifier:** `com.itorah.chavrusachat.OpenVisionIntent`  
```cherri
hanlinOpenVision()
```

**App Intent:** `OpenVisionIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `hanlinScheduleChavrusaAlarm`

**Title:** ScheduleChavrusaAlarmIntent  
**Apple Identifier:** `com.itorah.chavrusachat.ScheduleChavrusaAlarmIntent`  
```cherri
hanlinScheduleChavrusaAlarm(hour: Number, minute: Number, alarmTitle: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `hour` | `Number` | Yes | - | `hour` | - |
| `minute` | `Number` | Yes | - | `minute` | - |
| `alarmTitle` | `Text` | Yes | - | `alarmTitle` | - |

**App Intent:** `ScheduleChavrusaAlarmIntent` (Bundle: `com.itorah.chavrusachat`)

---

### `kitGetConnectedDevices`

**Title:** GetConnectedDevicesIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.GetConnectedDevicesIntent`  
**Returns:** `AnyContent`  
```cherri
kitGetConnectedDevices() -> AnyContent
```

**App Intent:** `GetConnectedDevicesIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahAskDuration`

**Title:** iTorahAskDurationIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahAskDurationIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahAskDuration(duration: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `duration` | `AnyContent` | Yes | - | `duration` | - |

**App Intent:** `iTorahAskDurationIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahAskText`

**Title:** iTorahAskTextIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahAskTextIntent`  
**Returns:** `Text`  
```cherri
kitITorahAskText(prompt?: Text, text?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | No | - | `prompt` | - |
| `text` | `Text` | No | - | `text` | - |

**App Intent:** `iTorahAskTextIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahBridge`

**Title:** iTorahBridgeIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahBridgeIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahBridge(operation?: AnyContent, request: AnyContent, reference?: Text, removeNotification?: Bool, action?: Text, notificationTitle?: Text, notificationSubtitle?: Text, notificationBody?: Text, delivery?: AnyContent, sound?: Bool, delay?: Number, agent?: Text, avatarImage?: AnyContent, preview?: Bool, shortcutName?: Text, shortcutInputKind?: AnyContent, text?: Text, richText?: AnyContent, json?: Text, integer?: Number, decimal?: Number, boolean?: Bool, dateValue?: AnyContent, duration?: AnyContent, urls?: AnyContent, contacts?: AnyContent, locations?: AnyContent, objects?: AnyContent, files?: AnyContent, reason?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `AnyContent` | No | - | `operation` | - |
| `request` | `AnyContent` | Yes | - | `request` | - |
| `reference` | `Text` | No | - | `reference` | - |
| `removeNotification` | `Bool` | No | - | `removeNotification` | - |
| `action` | `Text` | No | - | `action` | - |
| `notificationTitle` | `Text` | No | - | `notificationTitle` | - |
| `notificationSubtitle` | `Text` | No | - | `notificationSubtitle` | - |
| `notificationBody` | `Text` | No | - | `notificationBody` | - |
| `delivery` | `AnyContent` | No | - | `delivery` | - |
| `sound` | `Bool` | No | - | `sound` | - |
| `delay` | `Number` | No | - | `delay` | - |
| `agent` | `Text` | No | - | `agent` | - |
| `avatarImage` | `AnyContent` | No | - | `avatarImage` | - |
| `preview` | `Bool` | No | - | `preview` | - |
| `shortcutName` | `Text` | No | - | `shortcutName` | - |
| `shortcutInputKind` | `AnyContent` | No | - | `shortcutInputKind` | - |
| `text` | `Text` | No | - | `text` | - |
| `richText` | `AnyContent` | No | - | `richText` | - |
| `json` | `Text` | No | - | `json` | - |
| `integer` | `Number` | No | - | `integer` | - |
| `decimal` | `Number` | No | - | `decimal` | - |
| `boolean` | `Bool` | No | - | `boolean` | - |
| `dateValue` | `AnyContent` | No | - | `dateValue` | - |
| `duration` | `AnyContent` | No | - | `duration` | - |
| `urls` | `AnyContent` | No | - | `urls` | - |
| `contacts` | `AnyContent` | No | - | `contacts` | - |
| `locations` | `AnyContent` | No | - | `locations` | - |
| `objects` | `AnyContent` | No | - | `objects` | - |
| `files` | `AnyContent` | No | - | `files` | - |
| `reason` | `Text` | No | - | `reason` | - |

**App Intent:** `iTorahBridgeIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahChooseContact`

**Title:** iTorahChooseContactIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahChooseContactIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahChooseContact(contact: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contact` | `AnyContent` | Yes | - | `contact` | - |

**App Intent:** `iTorahChooseContactIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahCreateLinkMetadata`

**Title:** iTorahCreateLinkMetadataIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahCreateLinkMetadataIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahCreateLinkMetadata(url: Text, linkTitle?: Text, cover?: AnyContent, icon?: AnyContent, legacy?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `url` | - |
| `linkTitle` | `Text` | No | - | `linkTitle` | - |
| `cover` | `AnyContent` | No | - | `cover` | - |
| `icon` | `AnyContent` | No | - | `icon` | - |
| `legacy` | `Bool` | No | - | `legacy` | - |

**App Intent:** `iTorahCreateLinkMetadataIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahCreateMixedMenu`

**Title:** iTorahCreateMixedMenuIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahCreateMixedMenuIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahCreateMixedMenu(json: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `json` | `Text` | Yes | - | `json` | - |

**App Intent:** `iTorahCreateMixedMenuIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahCreateNativeValues`

**Title:** iTorahCreateNativeValuesIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahCreateNativeValuesIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahCreateNativeValues(json: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `json` | `Text` | Yes | - | `json` | - |

**App Intent:** `iTorahCreateNativeValuesIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahCreateUnifiedItems`

**Title:** iTorahCreateUnifiedItemsIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahCreateUnifiedItemsIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahCreateUnifiedItems(json: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `json` | `Text` | Yes | - | `json` | - |

**App Intent:** `iTorahCreateUnifiedItemsIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahIndexSearchItems`

**Title:** iTorahIndexSearchItemsIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahIndexSearchItemsIntent`  
**Returns:** `Number`  
```cherri
kitITorahIndexSearchItems(json: Text) -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `json` | `Text` | Yes | - | `json` | - |

**App Intent:** `iTorahIndexSearchItemsIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahListSharedDrafts`

**Title:** iTorahListSharedDraftsIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahListSharedDraftsIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahListSharedDrafts() -> AnyContent
```

**App Intent:** `iTorahListSharedDraftsIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahPruneSessions`

**Title:** iTorahPruneSessionsIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahPruneSessionsIntent`  
**Returns:** `Number`  
```cherri
kitITorahPruneSessions() -> Number
```

**App Intent:** `iTorahPruneSessionsIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahReadDiagnostics`

**Title:** iTorahReadDiagnosticsIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahReadDiagnosticsIntent`  
**Returns:** `Text`  
```cherri
kitITorahReadDiagnostics() -> Text
```

**App Intent:** `iTorahReadDiagnosticsIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahReadSharedDraft`

**Title:** iTorahReadSharedDraftIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahReadSharedDraftIntent`  
**Returns:** `Text`  
```cherri
kitITorahReadSharedDraft(draftID: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `draftID` | `Text` | Yes | - | `draftID` | - |

**App Intent:** `iTorahReadSharedDraftIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahReadSnippetChoice`

**Title:** iTorahReadSnippetChoiceIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahReadSnippetChoiceIntent`  
**Returns:** `Text`  
```cherri
kitITorahReadSnippetChoice(session: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `session` | `Text` | Yes | - | `session` | - |

**App Intent:** `iTorahReadSnippetChoiceIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahRemoveSearchIndex`

**Title:** iTorahRemoveSearchIndexIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahRemoveSearchIndexIntent`  
```cherri
kitITorahRemoveSearchIndex()
```

**App Intent:** `iTorahRemoveSearchIndexIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahSelectRichItem`

**Title:** iTorahSelectRichItemIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahSelectRichItemIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahSelectRichItem(item: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `item` | `AnyContent` | Yes | - | `item` | - |

**App Intent:** `iTorahSelectRichItemIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahSharedDraftFiles`

**Title:** iTorahSharedDraftFilesIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahSharedDraftFilesIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahSharedDraftFiles(draftID: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `draftID` | `Text` | Yes | - | `draftID` | - |

**App Intent:** `iTorahSharedDraftFilesIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahShowMixedMenu`

**Title:** iTorahShowMixedMenuIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahShowMixedMenuIntent`  
**Returns:** `Text`  
```cherri
kitITorahShowMixedMenu(json: Text, selectedItem?: AnyContent) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `json` | `Text` | Yes | - | `json` | - |
| `selectedItem` | `AnyContent` | No | - | `selectedItem` | - |

**App Intent:** `iTorahShowMixedMenuIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahShowSnippet`

**Title:** iTorahShowSnippetIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahShowSnippetIntent`  
**Returns:** `Text`  
```cherri
kitITorahShowSnippet(json: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `json` | `Text` | Yes | - | `json` | - |

**App Intent:** `iTorahShowSnippetIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahUnifiedPicker`

**Title:** iTorahUnifiedPickerIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahUnifiedPickerIntent`  
**Returns:** `AnyContent`  
```cherri
kitITorahUnifiedPicker(json: Text, selectedItem?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `json` | `Text` | Yes | - | `json` | - |
| `selectedItem` | `AnyContent` | No | - | `selectedItem` | - |

**App Intent:** `iTorahUnifiedPickerIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `kitITorahUpdateSnippet`

**Title:** iTorahUpdateSnippetIntent  
**Apple Identifier:** `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate.iTorahUpdateSnippetIntent`  
```cherri
kitITorahUpdateSnippet(session: Text, json: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `session` | `Text` | Yes | - | `session` | - |
| `json` | `Text` | Yes | - | `json` | - |

**App Intent:** `iTorahUpdateSnippetIntent` (Bundle: `il.itorah.shortcuts.qa.spotlightcancel.s3be487f3.candidate`)

---

### `lorvexAddLorvexChecklistItem`

**Title:** AddLorvexChecklistItemIntent  
**Apple Identifier:** `com.itorah.lorvex.AddLorvexChecklistItemIntent`  
```cherri
lorvexAddLorvexChecklistItem(task: AnyContent, text: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |
| `text` | `Text` | Yes | - | `text` | - |

**App Intent:** `AddLorvexChecklistItemIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexAddLorvexHabitReminder`

**Title:** AddLorvexHabitReminderIntent  
**Apple Identifier:** `com.itorah.lorvex.AddLorvexHabitReminderIntent`  
```cherri
lorvexAddLorvexHabitReminder(habit: AnyContent, reminderTime: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habit` | `AnyContent` | Yes | - | `habit` | - |
| `reminderTime` | `AnyContent` | Yes | - | `reminderTime` | - |

**App Intent:** `AddLorvexHabitReminderIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexAddLorvexTaskRecurrenceException`

**Title:** AddLorvexTaskRecurrenceExceptionIntent  
**Apple Identifier:** `com.itorah.lorvex.AddLorvexTaskRecurrenceExceptionIntent`  
```cherri
lorvexAddLorvexTaskRecurrenceException(task: AnyContent, exceptionDate: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |
| `exceptionDate` | `AnyContent` | Yes | - | `exceptionDate` | - |

**App Intent:** `AddLorvexTaskRecurrenceExceptionIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexAddLorvexTaskReminder`

**Title:** AddLorvexTaskReminderIntent  
**Apple Identifier:** `com.itorah.lorvex.AddLorvexTaskReminderIntent`  
```cherri
lorvexAddLorvexTaskReminder(task: AnyContent, reminderAt: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |
| `reminderAt` | `AnyContent` | Yes | - | `reminderAt` | - |

**App Intent:** `AddLorvexTaskReminderIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexAmendLorvexDailyReview`

**Title:** AmendLorvexDailyReviewIntent  
**Apple Identifier:** `com.itorah.lorvex.AmendLorvexDailyReviewIntent`  
```cherri
lorvexAmendLorvexDailyReview(date: AnyContent, summary?: Text, mood?: Number, energy?: Number, wins?: Text, blockers?: Text, learnings?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `date` | `AnyContent` | Yes | - | `date` | - |
| `summary` | `Text` | No | - | `summary` | - |
| `mood` | `Number` | No | - | `mood` | - |
| `energy` | `Number` | No | - | `energy` | - |
| `wins` | `Text` | No | - | `wins` | - |
| `blockers` | `Text` | No | - | `blockers` | - |
| `learnings` | `Text` | No | - | `learnings` | - |

**App Intent:** `AmendLorvexDailyReviewIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexAppendLorvexTaskBody`

**Title:** AppendLorvexTaskBodyIntent  
**Apple Identifier:** `com.itorah.lorvex.AppendLorvexTaskBodyIntent`  
```cherri
lorvexAppendLorvexTaskBody(task: AnyContent, text: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |
| `text` | `Text` | Yes | - | `text` | - |

**App Intent:** `AppendLorvexTaskBodyIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexBatchCompleteLorvexHabits`

**Title:** BatchCompleteLorvexHabitsIntent  
**Apple Identifier:** `com.itorah.lorvex.BatchCompleteLorvexHabitsIntent`  
```cherri
lorvexBatchCompleteLorvexHabits(habits: AnyContent, date?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habits` | `AnyContent` | Yes | - | `habits` | - |
| `date` | `AnyContent` | No | - | `date` | - |

**App Intent:** `BatchCompleteLorvexHabitsIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexBatchCompleteLorvexTasks`

**Title:** BatchCompleteLorvexTasksIntent  
**Apple Identifier:** `com.itorah.lorvex.BatchCompleteLorvexTasksIntent`  
```cherri
lorvexBatchCompleteLorvexTasks(tasks: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `tasks` | `AnyContent` | Yes | - | `tasks` | - |

**App Intent:** `BatchCompleteLorvexTasksIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexBatchCreateLorvexTasks`

**Title:** BatchCreateLorvexTasksIntent  
**Apple Identifier:** `com.itorah.lorvex.BatchCreateLorvexTasksIntent`  
```cherri
lorvexBatchCreateLorvexTasks(titles: Text, notes?: Text, list?: AnyContent, priority?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `titles` | `Text` | Yes | - | `titles` | - |
| `notes` | `Text` | No | - | `notes` | - |
| `list` | `AnyContent` | No | - | `list` | - |
| `priority` | `AnyContent` | No | - | `priority` | - |

**App Intent:** `BatchCreateLorvexTasksIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexBatchDeferLorvexTasks`

**Title:** BatchDeferLorvexTasksIntent  
**Apple Identifier:** `com.itorah.lorvex.BatchDeferLorvexTasksIntent`  
```cherri
lorvexBatchDeferLorvexTasks(tasks: AnyContent, until: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `tasks` | `AnyContent` | Yes | - | `tasks` | - |
| `until` | `AnyContent` | Yes | - | `until` | - |

**App Intent:** `BatchDeferLorvexTasksIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexBatchMoveLorvexTasks`

**Title:** BatchMoveLorvexTasksIntent  
**Apple Identifier:** `com.itorah.lorvex.BatchMoveLorvexTasksIntent`  
```cherri
lorvexBatchMoveLorvexTasks(tasks: AnyContent, list: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `tasks` | `AnyContent` | Yes | - | `tasks` | - |
| `list` | `AnyContent` | Yes | - | `list` | - |

**App Intent:** `BatchMoveLorvexTasksIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexBatchReopenLorvexTasks`

**Title:** BatchReopenLorvexTasksIntent  
**Apple Identifier:** `com.itorah.lorvex.BatchReopenLorvexTasksIntent`  
```cherri
lorvexBatchReopenLorvexTasks(tasks: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `tasks` | `AnyContent` | Yes | - | `tasks` | - |

**App Intent:** `BatchReopenLorvexTasksIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexCancelLorvexTask`

**Title:** CancelLorvexTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.CancelLorvexTaskIntent`  
```cherri
lorvexCancelLorvexTask(task: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `CancelLorvexTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexCaptureLorvexTask`

**Title:** CaptureLorvexTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.CaptureLorvexTaskIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexCaptureLorvexTask(title: Text, notes?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `title` | `Text` | Yes | - | `title` | - |
| `notes` | `Text` | No | - | `notes` | - |

**App Intent:** `CaptureLorvexTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexCompleteLorvexHabit`

**Title:** CompleteLorvexHabitIntent  
**Apple Identifier:** `com.itorah.lorvex.CompleteLorvexHabitIntent`  
```cherri
lorvexCompleteLorvexHabit(habit: AnyContent, date?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habit` | `AnyContent` | Yes | - | `habit` | - |
| `date` | `AnyContent` | No | - | `date` | - |

**App Intent:** `CompleteLorvexHabitIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexCompleteLorvexSetup`

**Title:** CompleteLorvexSetupIntent  
**Apple Identifier:** `com.itorah.lorvex.CompleteLorvexSetupIntent`  
```cherri
lorvexCompleteLorvexSetup(dayStart?: AnyContent, dayEnd?: AnyContent, defaultList?: AnyContent, timezone?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `dayStart` | `AnyContent` | No | - | `dayStart` | - |
| `dayEnd` | `AnyContent` | No | - | `dayEnd` | - |
| `defaultList` | `AnyContent` | No | - | `defaultList` | - |
| `timezone` | `Text` | No | - | `timezone` | - |

**App Intent:** `CompleteLorvexSetupIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexCompleteLorvexTask`

**Title:** CompleteLorvexTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.CompleteLorvexTaskIntent`  
```cherri
lorvexCompleteLorvexTask(task: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `CompleteLorvexTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexCreateLorvexCalendarEvent`

**Title:** CreateLorvexCalendarEventIntent  
**Apple Identifier:** `com.itorah.lorvex.CreateLorvexCalendarEventIntent`  
```cherri
lorvexCreateLorvexCalendarEvent(title: Text, startDate?: AnyContent, startTime?: AnyContent, endTime?: AnyContent, allDay: Bool, location?: Text, notes?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `title` | `Text` | Yes | - | `title` | - |
| `startDate` | `AnyContent` | No | - | `startDate` | - |
| `startTime` | `AnyContent` | No | - | `startTime` | - |
| `endTime` | `AnyContent` | No | - | `endTime` | - |
| `allDay` | `Bool` | Yes | - | `allDay` | - |
| `location` | `Text` | No | - | `location` | - |
| `notes` | `Text` | No | - | `notes` | - |

**App Intent:** `CreateLorvexCalendarEventIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexCreateLorvexHabit`

**Title:** CreateLorvexHabitIntent  
**Apple Identifier:** `com.itorah.lorvex.CreateLorvexHabitIntent`  
```cherri
lorvexCreateLorvexHabit(name: Text, cue?: Text, targetCount?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `name` | - |
| `cue` | `Text` | No | - | `cue` | - |
| `targetCount` | `Number` | No | - | `targetCount` | - |

**App Intent:** `CreateLorvexHabitIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexCreateLorvexList`

**Title:** CreateLorvexListIntent  
**Apple Identifier:** `com.itorah.lorvex.CreateLorvexListIntent`  
```cherri
lorvexCreateLorvexList(name: Text, listDescription?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `name` | - |
| `listDescription` | `Text` | No | - | `listDescription` | - |

**App Intent:** `CreateLorvexListIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexCreateLorvexSiriList`

**Title:** CreateLorvexSiriListIntent  
**Apple Identifier:** `com.itorah.lorvex.CreateLorvexSiriListIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexCreateLorvexSiriList() -> AnyContent
```

**App Intent:** `CreateLorvexSiriListIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexCreateLorvexSiriTask`

**Title:** CreateLorvexSiriTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.CreateLorvexSiriTaskIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexCreateLorvexSiriTask() -> AnyContent
```

**App Intent:** `CreateLorvexSiriTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexDeferLorvexTask`

**Title:** DeferLorvexTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.DeferLorvexTaskIntent`  
```cherri
lorvexDeferLorvexTask(task: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `DeferLorvexTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexDeleteLorvexCalendarEvent`

**Title:** DeleteLorvexCalendarEventIntent  
**Apple Identifier:** `com.itorah.lorvex.DeleteLorvexCalendarEventIntent`  
```cherri
lorvexDeleteLorvexCalendarEvent(event: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `event` | `AnyContent` | Yes | - | `event` | - |

**App Intent:** `DeleteLorvexCalendarEventIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexDeleteLorvexHabit`

**Title:** DeleteLorvexHabitIntent  
**Apple Identifier:** `com.itorah.lorvex.DeleteLorvexHabitIntent`  
```cherri
lorvexDeleteLorvexHabit(habit: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habit` | `AnyContent` | Yes | - | `habit` | - |

**App Intent:** `DeleteLorvexHabitIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexDeleteLorvexHabitReminder`

**Title:** DeleteLorvexHabitReminderIntent  
**Apple Identifier:** `com.itorah.lorvex.DeleteLorvexHabitReminderIntent`  
```cherri
lorvexDeleteLorvexHabitReminder(reminder: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `reminder` | `AnyContent` | Yes | - | `reminder` | - |

**App Intent:** `DeleteLorvexHabitReminderIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexDeleteLorvexList`

**Title:** DeleteLorvexListIntent  
**Apple Identifier:** `com.itorah.lorvex.DeleteLorvexListIntent`  
```cherri
lorvexDeleteLorvexList(list: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `list` | - |

**App Intent:** `DeleteLorvexListIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexDeleteLorvexMemory`

**Title:** DeleteLorvexMemoryIntent  
**Apple Identifier:** `com.itorah.lorvex.DeleteLorvexMemoryIntent`  
```cherri
lorvexDeleteLorvexMemory(memory: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `memory` | `AnyContent` | Yes | - | `memory` | - |

**App Intent:** `DeleteLorvexMemoryIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexDeleteLorvexSiriTasks`

**Title:** DeleteLorvexSiriTasksIntent  
**Apple Identifier:** `com.itorah.lorvex.DeleteLorvexSiriTasksIntent`  
```cherri
lorvexDeleteLorvexSiriTasks()
```

**App Intent:** `DeleteLorvexSiriTasksIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexExportLorvexCalendarICS`

**Title:** ExportLorvexCalendarICSIntent  
**Apple Identifier:** `com.itorah.lorvex.ExportLorvexCalendarICSIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexExportLorvexCalendarICS(from?: AnyContent, to?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `from` | `AnyContent` | No | - | `from` | - |
| `to` | `AnyContent` | No | - | `to` | - |

**App Intent:** `ExportLorvexCalendarICSIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexExportLorvexData`

**Title:** ExportLorvexDataIntent  
**Apple Identifier:** `com.itorah.lorvex.ExportLorvexDataIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexExportLorvexData(format: AnyContent, entities: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `format` | `AnyContent` | Yes | - | `format` | - |
| `entities` | `AnyContent` | Yes | - | `entities` | - |

**App Intent:** `ExportLorvexDataIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexFindLorvexTasksByTag`

**Title:** FindLorvexTasksByTagIntent  
**Apple Identifier:** `com.itorah.lorvex.FindLorvexTasksByTagIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexFindLorvexTasksByTag(tag: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `tag` | `Text` | Yes | - | `tag` | - |

**App Intent:** `FindLorvexTasksByTagIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexListLorvexTags`

**Title:** ListLorvexTagsIntent  
**Apple Identifier:** `com.itorah.lorvex.ListLorvexTagsIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexListLorvexTags() -> AnyContent
```

**App Intent:** `ListLorvexTagsIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexListLorvexTasks`

**Title:** ListLorvexTasksIntent  
**Apple Identifier:** `com.itorah.lorvex.ListLorvexTasksIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexListLorvexTasks(status?: AnyContent, list?: AnyContent, priority?: AnyContent, text?: Text, limit?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `status` | `AnyContent` | No | - | `status` | - |
| `list` | `AnyContent` | No | - | `list` | - |
| `priority` | `AnyContent` | No | - | `priority` | - |
| `text` | `Text` | No | - | `text` | - |
| `limit` | `Number` | No | - | `limit` | - |

**App Intent:** `ListLorvexTasksIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexOpenLorvex`

**Title:** OpenLorvexIntent  
**Apple Identifier:** `com.itorah.lorvex.OpenLorvexIntent`  
```cherri
lorvexOpenLorvex(destination: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `destination` | `AnyContent` | Yes | - | `destination` | - |

**App Intent:** `OpenLorvexIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexOpenLorvexTask`

**Title:** OpenLorvexTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.OpenLorvexTaskIntent`  
```cherri
lorvexOpenLorvexTask(task: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `OpenLorvexTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexPauseLorvexTask`

**Title:** PauseLorvexTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.PauseLorvexTaskIntent`  
```cherri
lorvexPauseLorvexTask(task: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `PauseLorvexTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexPlanLorvexTaskForToday`

**Title:** PlanLorvexTaskForTodayIntent  
**Apple Identifier:** `com.itorah.lorvex.PlanLorvexTaskForTodayIntent`  
```cherri
lorvexPlanLorvexTaskForToday(task: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `PlanLorvexTaskForTodayIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexPrepareLorvexTaskDraft`

**Title:** PrepareLorvexTaskDraftIntent  
**Apple Identifier:** `com.itorah.lorvex.PrepareLorvexTaskDraftIntent`  
```cherri
lorvexPrepareLorvexTaskDraft(text: Text, source?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |
| `source` | `Text` | No | - | `source` | - |

**App Intent:** `PrepareLorvexTaskDraftIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexProposeLorvexDayTimes`

**Title:** ProposeLorvexDayTimesIntent  
**Apple Identifier:** `com.itorah.lorvex.ProposeLorvexDayTimesIntent`  
```cherri
lorvexProposeLorvexDayTimes(date?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `date` | `AnyContent` | No | - | `date` | - |

**App Intent:** `ProposeLorvexDayTimesIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexCalendarTimeline`

**Title:** ReadLorvexCalendarTimelineIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexCalendarTimelineIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexCalendarTimeline(from: AnyContent, to: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `from` | `AnyContent` | Yes | - | `from` | - |
| `to` | `AnyContent` | Yes | - | `to` | - |

**App Intent:** `ReadLorvexCalendarTimelineIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexDayTimes`

**Title:** ReadLorvexDayTimesIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexDayTimesIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexDayTimes(date?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `date` | `AnyContent` | No | - | `date` | - |

**App Intent:** `ReadLorvexDayTimesIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexDeferredTasks`

**Title:** ReadLorvexDeferredTasksIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexDeferredTasksIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexDeferredTasks(list?: AnyContent, limit?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | No | - | `list` | - |
| `limit` | `Number` | No | - | `limit` | - |

**App Intent:** `ReadLorvexDeferredTasksIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexDependencyGraph`

**Title:** ReadLorvexDependencyGraphIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexDependencyGraphIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexDependencyGraph(rootTask?: AnyContent, list?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `rootTask` | `AnyContent` | No | - | `rootTask` | - |
| `list` | `AnyContent` | No | - | `list` | - |

**App Intent:** `ReadLorvexDependencyGraphIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexDueTaskReminders`

**Title:** ReadLorvexDueTaskRemindersIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexDueTaskRemindersIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexDueTaskReminders(asOf?: AnyContent, limit?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `asOf` | `AnyContent` | No | - | `asOf` | - |
| `limit` | `Number` | No | - | `limit` | - |

**App Intent:** `ReadLorvexDueTaskRemindersIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexHabitCompletions`

**Title:** ReadLorvexHabitCompletionsIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexHabitCompletionsIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexHabitCompletions(habit: AnyContent, from?: AnyContent, to?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habit` | `AnyContent` | Yes | - | `habit` | - |
| `from` | `AnyContent` | No | - | `from` | - |
| `to` | `AnyContent` | No | - | `to` | - |

**App Intent:** `ReadLorvexHabitCompletionsIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexHabitReminders`

**Title:** ReadLorvexHabitRemindersIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexHabitRemindersIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexHabitReminders(habit: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habit` | `AnyContent` | Yes | - | `habit` | - |

**App Intent:** `ReadLorvexHabitRemindersIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexHabitStats`

**Title:** ReadLorvexHabitStatsIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexHabitStatsIntent`  
**Returns:** `Number`  
```cherri
lorvexReadLorvexHabitStats(habit: AnyContent) -> Number
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habit` | `AnyContent` | Yes | - | `habit` | - |

**App Intent:** `ReadLorvexHabitStatsIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexLinkedEventsForTask`

**Title:** ReadLorvexLinkedEventsForTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexLinkedEventsForTaskIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexLinkedEventsForTask(task: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `ReadLorvexLinkedEventsForTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexLinkedTasksForEvent`

**Title:** ReadLorvexLinkedTasksForEventIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexLinkedTasksForEventIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexLinkedTasksForEvent(event: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `event` | `AnyContent` | Yes | - | `event` | - |

**App Intent:** `ReadLorvexLinkedTasksForEventIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexListHealth`

**Title:** ReadLorvexListHealthIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexListHealthIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexListHealth() -> AnyContent
```

**App Intent:** `ReadLorvexListHealthIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexLists`

**Title:** ReadLorvexListsIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexListsIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexLists() -> AnyContent
```

**App Intent:** `ReadLorvexListsIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexMemory`

**Title:** ReadLorvexMemoryIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexMemoryIntent`  
**Returns:** `Text`  
```cherri
lorvexReadLorvexMemory(memory: AnyContent) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `memory` | `AnyContent` | Yes | - | `memory` | - |

**App Intent:** `ReadLorvexMemoryIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexOverview`

**Title:** ReadLorvexOverviewIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexOverviewIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexOverview() -> AnyContent
```

**App Intent:** `ReadLorvexOverviewIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexReviewHistory`

**Title:** ReadLorvexReviewHistoryIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexReviewHistoryIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexReviewHistory(from?: AnyContent, to?: AnyContent, limit?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `from` | `AnyContent` | No | - | `from` | - |
| `to` | `AnyContent` | No | - | `to` | - |
| `limit` | `Number` | No | - | `limit` | - |

**App Intent:** `ReadLorvexReviewHistoryIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexTask`

**Title:** ReadLorvexTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexTaskIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexTask(task: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `ReadLorvexTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexUpcomingTaskReminders`

**Title:** ReadLorvexUpcomingTaskRemindersIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexUpcomingTaskRemindersIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexUpcomingTaskReminders(hoursAhead?: Number, limit?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `hoursAhead` | `Number` | No | - | `hoursAhead` | - |
| `limit` | `Number` | No | - | `limit` | - |

**App Intent:** `ReadLorvexUpcomingTaskRemindersIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexUpcomingTasks`

**Title:** ReadLorvexUpcomingTasksIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexUpcomingTasksIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexUpcomingTasks(daysAhead?: Number, limit?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `daysAhead` | `Number` | No | - | `daysAhead` | - |
| `limit` | `Number` | No | - | `limit` | - |

**App Intent:** `ReadLorvexUpcomingTasksIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReadLorvexWeeklyReview`

**Title:** ReadLorvexWeeklyReviewIntent  
**Apple Identifier:** `com.itorah.lorvex.ReadLorvexWeeklyReviewIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexReadLorvexWeeklyReview(weekOf?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `weekOf` | `AnyContent` | No | - | `weekOf` | - |

**App Intent:** `ReadLorvexWeeklyReviewIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexRemoveLorvexChecklistItem`

**Title:** RemoveLorvexChecklistItemIntent  
**Apple Identifier:** `com.itorah.lorvex.RemoveLorvexChecklistItemIntent`  
```cherri
lorvexRemoveLorvexChecklistItem(item: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `item` | `AnyContent` | Yes | - | `item` | - |

**App Intent:** `RemoveLorvexChecklistItemIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexRemoveLorvexTaskRecurrence`

**Title:** RemoveLorvexTaskRecurrenceIntent  
**Apple Identifier:** `com.itorah.lorvex.RemoveLorvexTaskRecurrenceIntent`  
```cherri
lorvexRemoveLorvexTaskRecurrence(task: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `RemoveLorvexTaskRecurrenceIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexRemoveLorvexTaskRecurrenceException`

**Title:** RemoveLorvexTaskRecurrenceExceptionIntent  
**Apple Identifier:** `com.itorah.lorvex.RemoveLorvexTaskRecurrenceExceptionIntent`  
```cherri
lorvexRemoveLorvexTaskRecurrenceException(task: AnyContent, exceptionDate: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |
| `exceptionDate` | `AnyContent` | Yes | - | `exceptionDate` | - |

**App Intent:** `RemoveLorvexTaskRecurrenceExceptionIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexRemoveLorvexTaskReminder`

**Title:** RemoveLorvexTaskReminderIntent  
**Apple Identifier:** `com.itorah.lorvex.RemoveLorvexTaskReminderIntent`  
```cherri
lorvexRemoveLorvexTaskReminder(reminder: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `reminder` | `AnyContent` | Yes | - | `reminder` | - |

**App Intent:** `RemoveLorvexTaskReminderIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexRenameLorvexTag`

**Title:** RenameLorvexTagIntent  
**Apple Identifier:** `com.itorah.lorvex.RenameLorvexTagIntent`  
```cherri
lorvexRenameLorvexTag(oldTag: Text, newTag: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `oldTag` | `Text` | Yes | - | `oldTag` | - |
| `newTag` | `Text` | Yes | - | `newTag` | - |

**App Intent:** `RenameLorvexTagIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexReopenLorvexTask`

**Title:** ReopenLorvexTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.ReopenLorvexTaskIntent`  
```cherri
lorvexReopenLorvexTask(task: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `ReopenLorvexTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexResetLorvexHabit`

**Title:** ResetLorvexHabitIntent  
**Apple Identifier:** `com.itorah.lorvex.ResetLorvexHabitIntent`  
```cherri
lorvexResetLorvexHabit(habit: AnyContent, date?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habit` | `AnyContent` | Yes | - | `habit` | - |
| `date` | `AnyContent` | No | - | `date` | - |

**App Intent:** `ResetLorvexHabitIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexSaveLorvexDailyReview`

**Title:** SaveLorvexDailyReviewIntent  
**Apple Identifier:** `com.itorah.lorvex.SaveLorvexDailyReviewIntent`  
```cherri
lorvexSaveLorvexDailyReview(summary: Text, date?: AnyContent, mood?: Number, energy?: Number, wins?: Text, blockers?: Text, learnings?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `summary` | `Text` | Yes | - | `summary` | - |
| `date` | `AnyContent` | No | - | `date` | - |
| `mood` | `Number` | No | - | `mood` | - |
| `energy` | `Number` | No | - | `energy` | - |
| `wins` | `Text` | No | - | `wins` | - |
| `blockers` | `Text` | No | - | `blockers` | - |
| `learnings` | `Text` | No | - | `learnings` | - |

**App Intent:** `SaveLorvexDailyReviewIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexSaveLorvexDayTimes`

**Title:** SaveLorvexDayTimesIntent  
**Apple Identifier:** `com.itorah.lorvex.SaveLorvexDayTimesIntent`  
```cherri
lorvexSaveLorvexDayTimes(date?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `date` | `AnyContent` | No | - | `date` | - |

**App Intent:** `SaveLorvexDayTimesIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexSaveLorvexMemory`

**Title:** SaveLorvexMemoryIntent  
**Apple Identifier:** `com.itorah.lorvex.SaveLorvexMemoryIntent`  
```cherri
lorvexSaveLorvexMemory(key: Text, content: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `key` | `Text` | Yes | - | `key` | - |
| `content` | `Text` | Yes | - | `content` | - |

**App Intent:** `SaveLorvexMemoryIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexSearchLorvexCalendarEvents`

**Title:** SearchLorvexCalendarEventsIntent  
**Apple Identifier:** `com.itorah.lorvex.SearchLorvexCalendarEventsIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexSearchLorvexCalendarEvents(query: Text, from?: AnyContent, to?: AnyContent, limit?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `query` | - |
| `from` | `AnyContent` | No | - | `from` | - |
| `to` | `AnyContent` | No | - | `to` | - |
| `limit` | `Number` | No | - | `limit` | - |

**App Intent:** `SearchLorvexCalendarEventsIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexSearchLorvexTasks`

**Title:** SearchLorvexTasksIntent  
**Apple Identifier:** `com.itorah.lorvex.SearchLorvexTasksIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexSearchLorvexTasks(query: Text, status?: AnyContent, limit?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `query` | - |
| `status` | `AnyContent` | No | - | `status` | - |
| `limit` | `Number` | No | - | `limit` | - |

**App Intent:** `SearchLorvexTasksIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexSetLorvexTaskRecurrence`

**Title:** SetLorvexTaskRecurrenceIntent  
**Apple Identifier:** `com.itorah.lorvex.SetLorvexTaskRecurrenceIntent`  
```cherri
lorvexSetLorvexTaskRecurrence(task: AnyContent, frequency: AnyContent, interval?: Number, weekdays?: AnyContent, until?: AnyContent, count?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |
| `frequency` | `AnyContent` | Yes | - | `frequency` | - |
| `interval` | `Number` | No | - | `interval` | - |
| `weekdays` | `AnyContent` | No | - | `weekdays` | - |
| `until` | `AnyContent` | No | - | `until` | - |
| `count` | `Number` | No | - | `count` | - |

**App Intent:** `SetLorvexTaskRecurrenceIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexSetLorvexTaskReminders`

**Title:** SetLorvexTaskRemindersIntent  
**Apple Identifier:** `com.itorah.lorvex.SetLorvexTaskRemindersIntent`  
```cherri
lorvexSetLorvexTaskReminders(task: AnyContent, reminders: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |
| `reminders` | `AnyContent` | Yes | - | `reminders` | - |

**App Intent:** `SetLorvexTaskRemindersIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexSkipLorvexHabit`

**Title:** SkipLorvexHabitIntent  
**Apple Identifier:** `com.itorah.lorvex.SkipLorvexHabitIntent`  
```cherri
lorvexSkipLorvexHabit(habit: AnyContent, date?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habit` | `AnyContent` | Yes | - | `habit` | - |
| `date` | `AnyContent` | No | - | `date` | - |

**App Intent:** `SkipLorvexHabitIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexStartLorvexTask`

**Title:** StartLorvexTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.StartLorvexTaskIntent`  
```cherri
lorvexStartLorvexTask(task: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |

**App Intent:** `StartLorvexTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexToggleLorvexChecklistItem`

**Title:** ToggleLorvexChecklistItemIntent  
**Apple Identifier:** `com.itorah.lorvex.ToggleLorvexChecklistItemIntent`  
```cherri
lorvexToggleLorvexChecklistItem(item: AnyContent, completed: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `item` | `AnyContent` | Yes | - | `item` | - |
| `completed` | `Bool` | Yes | - | `completed` | - |

**App Intent:** `ToggleLorvexChecklistItemIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexUnskipLorvexHabit`

**Title:** UnskipLorvexHabitIntent  
**Apple Identifier:** `com.itorah.lorvex.UnskipLorvexHabitIntent`  
```cherri
lorvexUnskipLorvexHabit(habit: AnyContent, date?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habit` | `AnyContent` | Yes | - | `habit` | - |
| `date` | `AnyContent` | No | - | `date` | - |

**App Intent:** `UnskipLorvexHabitIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexUpdateLorvexCalendarEvent`

**Title:** UpdateLorvexCalendarEventIntent  
**Apple Identifier:** `com.itorah.lorvex.UpdateLorvexCalendarEventIntent`  
```cherri
lorvexUpdateLorvexCalendarEvent(event: AnyContent, title?: Text, startDate?: AnyContent, startTime?: AnyContent, endTime?: AnyContent, allDay?: Bool, location?: Text, notes?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `event` | `AnyContent` | Yes | - | `event` | - |
| `title` | `Text` | No | - | `title` | - |
| `startDate` | `AnyContent` | No | - | `startDate` | - |
| `startTime` | `AnyContent` | No | - | `startTime` | - |
| `endTime` | `AnyContent` | No | - | `endTime` | - |
| `allDay` | `Bool` | No | - | `allDay` | - |
| `location` | `Text` | No | - | `location` | - |
| `notes` | `Text` | No | - | `notes` | - |

**App Intent:** `UpdateLorvexCalendarEventIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexUpdateLorvexChecklistItem`

**Title:** UpdateLorvexChecklistItemIntent  
**Apple Identifier:** `com.itorah.lorvex.UpdateLorvexChecklistItemIntent`  
```cherri
lorvexUpdateLorvexChecklistItem(item: AnyContent, text: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `item` | `AnyContent` | Yes | - | `item` | - |
| `text` | `Text` | Yes | - | `text` | - |

**App Intent:** `UpdateLorvexChecklistItemIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexUpdateLorvexHabit`

**Title:** UpdateLorvexHabitIntent  
**Apple Identifier:** `com.itorah.lorvex.UpdateLorvexHabitIntent`  
```cherri
lorvexUpdateLorvexHabit(habit: AnyContent, name?: Text, cue?: Text, targetCount?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `habit` | `AnyContent` | Yes | - | `habit` | - |
| `name` | `Text` | No | - | `name` | - |
| `cue` | `Text` | No | - | `cue` | - |
| `targetCount` | `Number` | No | - | `targetCount` | - |

**App Intent:** `UpdateLorvexHabitIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexUpdateLorvexHabitReminder`

**Title:** UpdateLorvexHabitReminderIntent  
**Apple Identifier:** `com.itorah.lorvex.UpdateLorvexHabitReminderIntent`  
```cherri
lorvexUpdateLorvexHabitReminder(reminder: AnyContent, reminderTime?: AnyContent, enabled?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `reminder` | `AnyContent` | Yes | - | `reminder` | - |
| `reminderTime` | `AnyContent` | No | - | `reminderTime` | - |
| `enabled` | `Bool` | No | - | `enabled` | - |

**App Intent:** `UpdateLorvexHabitReminderIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexUpdateLorvexList`

**Title:** UpdateLorvexListIntent  
**Apple Identifier:** `com.itorah.lorvex.UpdateLorvexListIntent`  
```cherri
lorvexUpdateLorvexList(list: AnyContent, name?: Text, listDescription?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `list` | `AnyContent` | Yes | - | `list` | - |
| `name` | `Text` | No | - | `name` | - |
| `listDescription` | `Text` | No | - | `listDescription` | - |

**App Intent:** `UpdateLorvexListIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexUpdateLorvexSiriTask`

**Title:** UpdateLorvexSiriTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.UpdateLorvexSiriTaskIntent`  
**Returns:** `AnyContent`  
```cherri
lorvexUpdateLorvexSiriTask() -> AnyContent
```

**App Intent:** `UpdateLorvexSiriTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `lorvexUpdateLorvexTask`

**Title:** UpdateLorvexTaskIntent  
**Apple Identifier:** `com.itorah.lorvex.UpdateLorvexTaskIntent`  
```cherri
lorvexUpdateLorvexTask(task: AnyContent, title?: Text, notes?: Text, priority?: AnyContent, estimatedMinutes?: Number, plannedDate?: AnyContent, removesPlannedDate?: Bool, tags?: Text, dependsOn?: AnyContent, removesDependencies?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `task` | `AnyContent` | Yes | - | `task` | - |
| `title` | `Text` | No | - | `title` | - |
| `notes` | `Text` | No | - | `notes` | - |
| `priority` | `AnyContent` | No | - | `priority` | - |
| `estimatedMinutes` | `Number` | No | - | `estimatedMinutes` | - |
| `plannedDate` | `AnyContent` | No | - | `plannedDate` | - |
| `removesPlannedDate` | `Bool` | No | - | `removesPlannedDate` | - |
| `tags` | `Text` | No | - | `tags` | - |
| `dependsOn` | `AnyContent` | No | - | `dependsOn` | - |
| `removesDependencies` | `Bool` | No | - | `removesDependencies` | - |

**App Intent:** `UpdateLorvexTaskIntent` (Bundle: `com.itorah.lorvex`)

---

### `maktabahAddMaktabahNote`

**Title:** AddMaktabahNoteIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.AddMaktabahNoteIntent`  
**Returns:** `Text`  
```cherri
maktabahAddMaktabahNote(passage: AnyContent, note: Text, selectedText?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `passage` | `AnyContent` | Yes | - | `passage` | - |
| `note` | `Text` | Yes | - | `note` | - |
| `selectedText` | `Text` | No | - | `selectedText` | - |

**App Intent:** `AddMaktabahNoteIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahAskMaktabahPassage`

**Title:** AskMaktabahPassageIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.AskMaktabahPassageIntent`  
**Returns:** `Text`  
```cherri
maktabahAskMaktabahPassage(question: Text, passage: AnyContent, connection: AnyContent) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `question` | `Text` | Yes | - | `question` | - |
| `passage` | `AnyContent` | Yes | - | `passage` | - |
| `connection` | `AnyContent` | Yes | - | `connection` | - |

**App Intent:** `AskMaktabahPassageIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahFilterLibrary`

**Title:** FilterLibraryIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.FilterLibraryIntent`  
```cherri
maktabahFilterLibrary(query: Text, category?: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `query` | - |
| `category` | `AnyContent` | No | - | `category` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `FilterLibraryIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahFindMaktabahBooks`

**Title:** FindMaktabahBooksIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.FindMaktabahBooksIntent`  
**Returns:** `AnyContent`  
```cherri
maktabahFindMaktabahBooks(library?: AnyContent, query: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `library` | `AnyContent` | No | - | `library` | - |
| `query` | `Text` | Yes | - | `query` | - |

**App Intent:** `FindMaktabahBooksIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahGetMaktabahContents`

**Title:** GetMaktabahContentsIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.GetMaktabahContentsIntent`  
**Returns:** `AnyContent`  
```cherri
maktabahGetMaktabahContents(book: AnyContent, limit?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `book` | `AnyContent` | Yes | - | `book` | - |
| `limit` | `Number` | No | - | `limit` | - |

**App Intent:** `GetMaktabahContentsIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahGetMaktabahPassageText`

**Title:** GetMaktabahPassageTextIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.GetMaktabahPassageTextIntent`  
**Returns:** `Text`  
```cherri
maktabahGetMaktabahPassageText(passage: AnyContent, maximumSegments?: Number) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `passage` | `AnyContent` | Yes | - | `passage` | - |
| `maximumSegments` | `Number` | No | - | `maximumSegments` | - |

**App Intent:** `GetMaktabahPassageTextIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahGetMaktabahRelatedSources`

**Title:** GetMaktabahRelatedSourcesIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.GetMaktabahRelatedSourcesIntent`  
**Returns:** `AnyContent`  
```cherri
maktabahGetMaktabahRelatedSources(passage: AnyContent, limit?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `passage` | `AnyContent` | Yes | - | `passage` | - |
| `limit` | `Number` | No | - | `limit` | - |

**App Intent:** `GetMaktabahRelatedSourcesIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahGetOriginalSearchLink`

**Title:** GetOriginalSearchLinkIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.GetOriginalSearchLinkIntent`  
**Returns:** `Text`  
```cherri
maktabahGetOriginalSearchLink(target: AnyContent) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `GetOriginalSearchLinkIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahListMaktabahBooks`

**Title:** ListMaktabahBooksIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.ListMaktabahBooksIntent`  
**Returns:** `AnyContent`  
```cherri
maktabahListMaktabahBooks(library?: AnyContent, limit?: Number, offset?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `library` | `AnyContent` | No | - | `library` | - |
| `limit` | `Number` | No | - | `limit` | - |
| `offset` | `Number` | No | - | `offset` | - |

**App Intent:** `ListMaktabahBooksIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahLoadNextOriginalSearchPage`

**Title:** LoadNextOriginalSearchPageIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.LoadNextOriginalSearchPageIntent`  
```cherri
maktabahLoadNextOriginalSearchPage(page: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `page` | `AnyContent` | Yes | - | `page` | - |

**App Intent:** `LoadNextOriginalSearchPageIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenAnnotationEditor`

**Title:** OpenAnnotationEditorIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenAnnotationEditorIntent`  
```cherri
maktabahOpenAnnotationEditor(annotation: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `annotation` | `AnyContent` | Yes | - | `annotation` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `OpenAnnotationEditorIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenBookAtLocation`

**Title:** OpenBookAtLocationIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenBookAtLocationIntent`  
```cherri
maktabahOpenBookAtLocation(book: AnyContent, location: AnyContent, window: AnyContent, newTab?: Bool, commentaryBook?: AnyContent, proposedNote?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `book` | `AnyContent` | Yes | - | `book` | - |
| `location` | `AnyContent` | Yes | - | `location` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |
| `newTab` | `Bool` | No | - | `newTab` | - |
| `commentaryBook` | `AnyContent` | No | - | `commentaryBook` | - |
| `proposedNote` | `Text` | No | - | `proposedNote` | - |

**App Intent:** `OpenBookAtLocationIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenCommentaryAtLocation`

**Title:** OpenCommentaryAtLocationIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenCommentaryAtLocationIntent`  
```cherri
maktabahOpenCommentaryAtLocation(book: AnyContent, location: AnyContent, commentaryBook: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `book` | `AnyContent` | Yes | - | `book` | - |
| `location` | `AnyContent` | Yes | - | `location` | - |
| `commentaryBook` | `AnyContent` | Yes | - | `commentaryBook` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `OpenCommentaryAtLocationIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenLibraryBookInformation`

**Title:** OpenLibraryBookInformationIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenLibraryBookInformationIntent`  
```cherri
maktabahOpenLibraryBookInformation(book: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `book` | `AnyContent` | Yes | - | `book` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `OpenLibraryBookInformationIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenNativeDestination`

**Title:** OpenNativeDestinationIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenNativeDestinationIntent`  
```cherri
maktabahOpenNativeDestination(destination: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `destination` | `AnyContent` | Yes | - | `destination` | - |

**App Intent:** `OpenNativeDestinationIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenReaderContents`

**Title:** OpenReaderContentsIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenReaderContentsIntent`  
```cherri
maktabahOpenReaderContents(contents: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contents` | `AnyContent` | Yes | - | `contents` | - |

**App Intent:** `OpenReaderContentsIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenReaderTab`

**Title:** OpenReaderTabIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenReaderTabIntent`  
```cherri
maktabahOpenReaderTab(tab: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `tab` | `AnyContent` | Yes | - | `tab` | - |

**App Intent:** `OpenReaderTabIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenReadingHistory`

**Title:** OpenReadingHistoryIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenReadingHistoryIntent`  
```cherri
maktabahOpenReadingHistory(window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `OpenReadingHistoryIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenSettingsSection`

**Title:** OpenSettingsSectionIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenSettingsSectionIntent`  
```cherri
maktabahOpenSettingsSection(section: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `section` | `AnyContent` | Yes | - | `section` | - |

**App Intent:** `OpenSettingsSectionIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenStudyProfile`

**Title:** OpenStudyProfileIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenStudyProfileIntent`  
```cherri
maktabahOpenStudyProfile(selection: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `selection` | `AnyContent` | Yes | - | `selection` | - |

**App Intent:** `OpenStudyProfileIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahOpenStudyTabGroup`

**Title:** OpenStudyTabGroupIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.OpenStudyTabGroupIntent`  
```cherri
maktabahOpenStudyTabGroup(selection: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `selection` | `AnyContent` | Yes | - | `selection` | - |

**App Intent:** `OpenStudyTabGroupIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahPrepareReaderNoteDraft`

**Title:** PrepareReaderNoteDraftIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.PrepareReaderNoteDraftIntent`  
```cherri
maktabahPrepareReaderNoteDraft(book: AnyContent, location: AnyContent, window: AnyContent, proposedNote?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `book` | `AnyContent` | Yes | - | `book` | - |
| `location` | `AnyContent` | Yes | - | `location` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |
| `proposedNote` | `Text` | No | - | `proposedNote` | - |

**App Intent:** `PrepareReaderNoteDraftIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahResolveMaktabahReference`

**Title:** ResolveMaktabahReferenceIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.ResolveMaktabahReferenceIntent`  
**Returns:** `AnyContent`  
```cherri
maktabahResolveMaktabahReference(library?: AnyContent, reference: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `library` | `AnyContent` | No | - | `library` | - |
| `reference` | `Text` | Yes | - | `reference` | - |

**App Intent:** `ResolveMaktabahReferenceIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahResumeHistoryReading`

**Title:** ResumeHistoryReadingIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.ResumeHistoryReadingIntent`  
```cherri
maktabahResumeHistoryReading(entry: AnyContent, window: AnyContent, newTab?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entry` | `AnyContent` | Yes | - | `entry` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |
| `newTab` | `Bool` | No | - | `newTab` | - |

**App Intent:** `ResumeHistoryReadingIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahRevealAnnotation`

**Title:** RevealAnnotationIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.RevealAnnotationIntent`  
```cherri
maktabahRevealAnnotation(annotation: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `annotation` | `AnyContent` | Yes | - | `annotation` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `RevealAnnotationIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahRevealFavoriteRecord`

**Title:** RevealFavoriteRecordIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.RevealFavoriteRecordIntent`  
```cherri
maktabahRevealFavoriteRecord(favorite: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `favorite` | `AnyContent` | Yes | - | `favorite` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `RevealFavoriteRecordIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahRevealHistoryEntry`

**Title:** RevealHistoryEntryIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.RevealHistoryEntryIntent`  
```cherri
maktabahRevealHistoryEntry(entry: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entry` | `AnyContent` | Yes | - | `entry` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `RevealHistoryEntryIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahRevealInspectorSelection`

**Title:** RevealInspectorSelectionIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.RevealInspectorSelectionIntent`  
```cherri
maktabahRevealInspectorSelection(selection: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `selection` | `AnyContent` | Yes | - | `selection` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `RevealInspectorSelectionIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahRevealLibraryItem`

**Title:** RevealLibraryItemIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.RevealLibraryItemIntent`  
```cherri
maktabahRevealLibraryItem(item: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `item` | `AnyContent` | Yes | - | `item` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `RevealLibraryItemIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahRevealLoadedSearchResult`

**Title:** RevealLoadedSearchResultIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.RevealLoadedSearchResultIntent`  
```cherri
maktabahRevealLoadedSearchResult(result: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `result` | `AnyContent` | Yes | - | `result` | - |

**App Intent:** `RevealLoadedSearchResultIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahRevealSavedResult`

**Title:** RevealSavedResultIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.RevealSavedResultIntent`  
```cherri
maktabahRevealSavedResult(result: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `result` | `AnyContent` | Yes | - | `result` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `RevealSavedResultIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahRevealSavedResultsFolder`

**Title:** RevealSavedResultsFolderIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.RevealSavedResultsFolderIntent`  
```cherri
maktabahRevealSavedResultsFolder(folder: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `folder` | `AnyContent` | Yes | - | `folder` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `RevealSavedResultsFolderIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahSearchMaktabahLibrary`

**Title:** SearchMaktabahLibraryIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.SearchMaktabahLibraryIntent`  
**Returns:** `AnyContent`  
```cherri
maktabahSearchMaktabahLibrary(library?: AnyContent, text: Text, mode?: AnyContent, limit?: Number, wordDistance?: Number, book?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `library` | `AnyContent` | No | - | `library` | - |
| `text` | `Text` | Yes | - | `text` | - |
| `mode` | `AnyContent` | No | - | `mode` | - |
| `limit` | `Number` | No | - | `limit` | - |
| `wordDistance` | `Number` | No | - | `wordDistance` | - |
| `book` | `AnyContent` | No | - | `book` | - |

**App Intent:** `SearchMaktabahLibraryIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahSetMaktabahBookFavorite`

**Title:** SetMaktabahBookFavoriteIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.SetMaktabahBookFavoriteIntent`  
**Returns:** `Bool`  
```cherri
maktabahSetMaktabahBookFavorite(book: AnyContent, favorite?: Bool) -> Bool
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `book` | `AnyContent` | Yes | - | `book` | - |
| `favorite` | `Bool` | No | - | `favorite` | - |

**App Intent:** `SetMaktabahBookFavoriteIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahSetMaktabahPassageFavorite`

**Title:** SetMaktabahPassageFavoriteIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.SetMaktabahPassageFavoriteIntent`  
**Returns:** `Bool`  
```cherri
maktabahSetMaktabahPassageFavorite(passage: AnyContent, favorite?: Bool) -> Bool
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `passage` | `AnyContent` | Yes | - | `passage` | - |
| `favorite` | `Bool` | No | - | `favorite` | - |

**App Intent:** `SetMaktabahPassageFavoriteIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `maktabahShowSearchResults`

**Title:** ShowSearchResultsIntent  
**Apple Identifier:** `com.davidpovarsky.chavrusatext.ShowSearchResultsIntent`  
```cherri
maktabahShowSearchResults(query: Text, books?: AnyContent, mode?: AnyContent, sort?: AnyContent, window: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `query` | - |
| `books` | `AnyContent` | No | - | `books` | - |
| `mode` | `AnyContent` | No | - | `mode` | - |
| `sort` | `AnyContent` | No | - | `sort` | - |
| `window` | `AnyContent` | Yes | - | `window` | - |

**App Intent:** `ShowSearchResultsIntent` (Bundle: `com.davidpovarsky.chavrusatext`)

---

### `miniappsHanlinAwaitInvocationResult`

**Title:** HanlinAwaitInvocationResultIntent  
**Apple Identifier:** `com.itorah.hanlinminiapps.HanlinAwaitInvocationResultIntent`  
**Returns:** `Text`  
```cherri
miniappsHanlinAwaitInvocationResult(invocationID: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `invocationID` | `Text` | Yes | - | `invocationID` | - |

**App Intent:** `HanlinAwaitInvocationResultIntent` (Bundle: `com.itorah.hanlinminiapps`)

---

### `miniappsHanlinCancelInvocation`

**Title:** HanlinCancelInvocationIntent  
**Apple Identifier:** `com.itorah.hanlinminiapps.HanlinCancelInvocationIntent`  
**Returns:** `Text`  
```cherri
miniappsHanlinCancelInvocation(invocationID: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `invocationID` | `Text` | Yes | - | `invocationID` | - |

**App Intent:** `HanlinCancelInvocationIntent` (Bundle: `com.itorah.hanlinminiapps`)

---

### `miniappsHanlinGetInvocationResult`

**Title:** HanlinGetInvocationResultIntent  
**Apple Identifier:** `com.itorah.hanlinminiapps.HanlinGetInvocationResultIntent`  
**Returns:** `AnyContent`  
```cherri
miniappsHanlinGetInvocationResult(invocationID: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `invocationID` | `Text` | Yes | - | `invocationID` | - |

**App Intent:** `HanlinGetInvocationResultIntent` (Bundle: `com.itorah.hanlinminiapps`)

---

### `miniappsHanlinInvokeScriptAction`

**Title:** HanlinInvokeScriptActionIntent  
**Apple Identifier:** `com.itorah.hanlinminiapps.HanlinInvokeScriptActionIntent`  
**Returns:** `Text`  
```cherri
miniappsHanlinInvokeScriptAction(installedPackageID: Text, packageID: Text, generation: Number, entrypointID: Text, actionName: Text, parametersJSON: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `installedPackageID` | `Text` | Yes | - | `installedPackageID` | - |
| `packageID` | `Text` | Yes | - | `packageID` | - |
| `generation` | `Number` | Yes | - | `generation` | - |
| `entrypointID` | `Text` | Yes | - | `entrypointID` | - |
| `actionName` | `Text` | Yes | - | `actionName` | - |
| `parametersJSON` | `Text` | Yes | - | `parametersJSON` | - |

**App Intent:** `HanlinInvokeScriptActionIntent` (Bundle: `com.itorah.hanlinminiapps`)

---

### `miniappsHanlinPrepareMiniAppShare`

**Title:** HanlinPrepareMiniAppShareIntent  
**Apple Identifier:** `com.itorah.hanlinminiapps.HanlinPrepareMiniAppShareIntent`  
**Returns:** `AnyContent`  
```cherri
miniappsHanlinPrepareMiniAppShare(miniApp: AnyContent, text?: Text, parametersJSON?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `miniApp` | `AnyContent` | Yes | - | `miniApp` | - |
| `text` | `Text` | No | - | `text` | - |
| `parametersJSON` | `Text` | No | - | `parametersJSON` | - |

**App Intent:** `HanlinPrepareMiniAppShareIntent` (Bundle: `com.itorah.hanlinminiapps`)

---

### `miniappsHanlinRefreshInvocationSnippet`

**Title:** HanlinRefreshInvocationSnippetIntent  
**Apple Identifier:** `com.itorah.hanlinminiapps.HanlinRefreshInvocationSnippetIntent`  
```cherri
miniappsHanlinRefreshInvocationSnippet(invocationID: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `invocationID` | `Text` | Yes | - | `invocationID` | - |

**App Intent:** `HanlinRefreshInvocationSnippetIntent` (Bundle: `com.itorah.hanlinminiapps`)

---

### `miniappsHanlinRunMiniAppShortcut`

**Title:** HanlinRunMiniAppShortcutIntent  
**Apple Identifier:** `com.itorah.hanlinminiapps.HanlinRunMiniAppShortcutIntent`  
**Returns:** `AnyContent`  
```cherri
miniappsHanlinRunMiniAppShortcut(action: AnyContent, inputType?: AnyContent, input?: Text, jsonFile?: AnyContent, allowLongRunning?: Bool, textItems?: AnyContent, integerItems?: AnyContent, numberItems?: AnyContent, booleanItems?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `action` | `AnyContent` | Yes | - | `action` | - |
| `inputType` | `AnyContent` | No | - | `inputType` | - |
| `input` | `Text` | No | - | `input` | - |
| `jsonFile` | `AnyContent` | No | - | `jsonFile` | - |
| `allowLongRunning` | `Bool` | No | - | `allowLongRunning` | - |
| `textItems` | `AnyContent` | No | - | `textItems` | - |
| `integerItems` | `AnyContent` | No | - | `integerItems` | - |
| `numberItems` | `AnyContent` | No | - | `numberItems` | - |
| `booleanItems` | `AnyContent` | No | - | `booleanItems` | - |

**App Intent:** `HanlinRunMiniAppShortcutIntent` (Bundle: `com.itorah.hanlinminiapps`)

---

### `miniappsHanlinRunScriptAction`

**Title:** HanlinRunScriptActionIntent  
**Apple Identifier:** `com.itorah.hanlinminiapps.HanlinRunScriptActionIntent`  
**Returns:** `Text`  
```cherri
miniappsHanlinRunScriptAction(action: AnyContent, input?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `action` | `AnyContent` | Yes | - | `action` | - |
| `input` | `Text` | No | - | `input` | - |

**App Intent:** `HanlinRunScriptActionIntent` (Bundle: `com.itorah.hanlinminiapps`)

---

### `miniappsHanlinShowMiniAppSnippet`

**Title:** HanlinShowMiniAppSnippetIntent  
**Apple Identifier:** `com.itorah.hanlinminiapps.HanlinShowMiniAppSnippetIntent`  
**Returns:** `Text`  
```cherri
miniappsHanlinShowMiniAppSnippet(miniApp: AnyContent, text?: Text, parametersJSON?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `miniApp` | `AnyContent` | Yes | - | `miniApp` | - |
| `text` | `Text` | No | - | `text` | - |
| `parametersJSON` | `Text` | No | - | `parametersJSON` | - |

**App Intent:** `HanlinShowMiniAppSnippetIntent` (Bundle: `com.itorah.hanlinminiapps`)

---

### `nivOpenNivTemplateLibrary`

**Title:** OpenNivTemplateLibraryIntent  
**Apple Identifier:** `com.itorah.niv.OpenNivTemplateLibraryIntent`  
```cherri
nivOpenNivTemplateLibrary(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenNivTemplateLibraryIntent` (Bundle: `com.itorah.niv`)

---

### `notebookAppleNotesNotification`

**Title:** AppleNotesNotificationIntent  
**Apple Identifier:** `com.davidpovarsky.NotebookHebrew.AppleNotesNotificationIntent`  
**Returns:** `Text`  
```cherri
notebookAppleNotesNotification(request: AnyContent) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `request` | `AnyContent` | Yes | - | `request` | - |

**App Intent:** `AppleNotesNotificationIntent` (Bundle: `com.davidpovarsky.NotebookHebrew`)

---

### `notebookAppleNotesSync`

**Title:** AppleNotesSyncIntent  
**Apple Identifier:** `com.davidpovarsky.NotebookHebrew.AppleNotesSyncIntent`  
**Returns:** `Text`  
```cherri
notebookAppleNotesSync(action?: AnyContent, files?: AnyContent, payload?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `action` | `AnyContent` | No | - | `action` | - |
| `files` | `AnyContent` | No | - | `files` | - |
| `payload` | `Text` | No | - | `payload` | - |

**App Intent:** `AppleNotesSyncIntent` (Bundle: `com.davidpovarsky.NotebookHebrew`)

---

### `notebookITorahBridge`

**Title:** iTorahBridgeIntent  
**Apple Identifier:** `com.davidpovarsky.NotebookHebrew.iTorahBridgeIntent`  
**Returns:** `AnyContent`  
```cherri
notebookITorahBridge(operation?: AnyContent, request: AnyContent, reference?: Text, removeNotification?: Bool, action?: Text, notificationTitle?: Text, notificationSubtitle?: Text, notificationBody?: Text, delivery?: AnyContent, sound?: Bool, delay?: Number, agent?: Text, avatarImage?: AnyContent, preview?: Bool, shortcutName?: Text, shortcutInputKind?: AnyContent, text?: Text, richText?: AnyContent, json?: Text, integer?: Number, decimal?: Number, boolean?: Bool, dateValue?: AnyContent, duration?: AnyContent, urls?: AnyContent, contacts?: AnyContent, locations?: AnyContent, objects?: AnyContent, files?: AnyContent, reason?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `AnyContent` | No | - | `operation` | - |
| `request` | `AnyContent` | Yes | - | `request` | - |
| `reference` | `Text` | No | - | `reference` | - |
| `removeNotification` | `Bool` | No | - | `removeNotification` | - |
| `action` | `Text` | No | - | `action` | - |
| `notificationTitle` | `Text` | No | - | `notificationTitle` | - |
| `notificationSubtitle` | `Text` | No | - | `notificationSubtitle` | - |
| `notificationBody` | `Text` | No | - | `notificationBody` | - |
| `delivery` | `AnyContent` | No | - | `delivery` | - |
| `sound` | `Bool` | No | - | `sound` | - |
| `delay` | `Number` | No | - | `delay` | - |
| `agent` | `Text` | No | - | `agent` | - |
| `avatarImage` | `AnyContent` | No | - | `avatarImage` | - |
| `preview` | `Bool` | No | - | `preview` | - |
| `shortcutName` | `Text` | No | - | `shortcutName` | - |
| `shortcutInputKind` | `AnyContent` | No | - | `shortcutInputKind` | - |
| `text` | `Text` | No | - | `text` | - |
| `richText` | `AnyContent` | No | - | `richText` | - |
| `json` | `Text` | No | - | `json` | - |
| `integer` | `Number` | No | - | `integer` | - |
| `decimal` | `Number` | No | - | `decimal` | - |
| `boolean` | `Bool` | No | - | `boolean` | - |
| `dateValue` | `AnyContent` | No | - | `dateValue` | - |
| `duration` | `AnyContent` | No | - | `duration` | - |
| `urls` | `AnyContent` | No | - | `urls` | - |
| `contacts` | `AnyContent` | No | - | `contacts` | - |
| `locations` | `AnyContent` | No | - | `locations` | - |
| `objects` | `AnyContent` | No | - | `objects` | - |
| `files` | `AnyContent` | No | - | `files` | - |
| `reason` | `Text` | No | - | `reason` | - |

**App Intent:** `iTorahBridgeIntent` (Bundle: `com.davidpovarsky.NotebookHebrew`)

---

### `notebookNewNote`

**Title:** NewNoteIntent  
**Apple Identifier:** `com.davidpovarsky.NotebookHebrew.NewNoteIntent`  
```cherri
notebookNewNote(text?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | No | - | `text` | - |

**App Intent:** `NewNoteIntent` (Bundle: `com.davidpovarsky.NotebookHebrew`)

---

### `settingsGetPendingSMCPRequest`

**Title:** GetPendingSMCPRequestIntent  
**Apple Identifier:** `com.itorah.settings.GetPendingSMCPRequestIntent`  
**Returns:** `Text`  
```cherri
settingsGetPendingSMCPRequest(jobID?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `jobID` | `Text` | No | - | `jobID` | - |

**App Intent:** `GetPendingSMCPRequestIntent` (Bundle: `com.itorah.settings`)

---

### `settingsITorahBridge`

**Title:** iTorahBridgeIntent  
**Apple Identifier:** `com.itorah.settings.iTorahBridgeIntent`  
**Returns:** `AnyContent`  
```cherri
settingsITorahBridge(operation?: AnyContent, request: AnyContent, reference?: Text, removeNotification?: Bool, action?: Text, notificationTitle?: Text, notificationSubtitle?: Text, notificationBody?: Text, delivery?: AnyContent, sound?: Bool, delay?: Number, agent?: Text, avatarImage?: AnyContent, preview?: Bool, shortcutName?: Text, shortcutInputKind?: AnyContent, text?: Text, richText?: AnyContent, json?: Text, integer?: Number, decimal?: Number, boolean?: Bool, dateValue?: AnyContent, duration?: AnyContent, urls?: AnyContent, contacts?: AnyContent, locations?: AnyContent, objects?: AnyContent, files?: AnyContent, reason?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `AnyContent` | No | - | `operation` | - |
| `request` | `AnyContent` | Yes | - | `request` | - |
| `reference` | `Text` | No | - | `reference` | - |
| `removeNotification` | `Bool` | No | - | `removeNotification` | - |
| `action` | `Text` | No | - | `action` | - |
| `notificationTitle` | `Text` | No | - | `notificationTitle` | - |
| `notificationSubtitle` | `Text` | No | - | `notificationSubtitle` | - |
| `notificationBody` | `Text` | No | - | `notificationBody` | - |
| `delivery` | `AnyContent` | No | - | `delivery` | - |
| `sound` | `Bool` | No | - | `sound` | - |
| `delay` | `Number` | No | - | `delay` | - |
| `agent` | `Text` | No | - | `agent` | - |
| `avatarImage` | `AnyContent` | No | - | `avatarImage` | - |
| `preview` | `Bool` | No | - | `preview` | - |
| `shortcutName` | `Text` | No | - | `shortcutName` | - |
| `shortcutInputKind` | `AnyContent` | No | - | `shortcutInputKind` | - |
| `text` | `Text` | No | - | `text` | - |
| `richText` | `AnyContent` | No | - | `richText` | - |
| `json` | `Text` | No | - | `json` | - |
| `integer` | `Number` | No | - | `integer` | - |
| `decimal` | `Number` | No | - | `decimal` | - |
| `boolean` | `Bool` | No | - | `boolean` | - |
| `dateValue` | `AnyContent` | No | - | `dateValue` | - |
| `duration` | `AnyContent` | No | - | `duration` | - |
| `urls` | `AnyContent` | No | - | `urls` | - |
| `contacts` | `AnyContent` | No | - | `contacts` | - |
| `locations` | `AnyContent` | No | - | `locations` | - |
| `objects` | `AnyContent` | No | - | `objects` | - |
| `files` | `AnyContent` | No | - | `files` | - |
| `reason` | `Text` | No | - | `reason` | - |

**App Intent:** `iTorahBridgeIntent` (Bundle: `com.itorah.settings`)

---

### `settingsRegisterSMCPShortcut`

**Title:** RegisterSMCPShortcutIntent  
**Apple Identifier:** `com.itorah.settings.RegisterSMCPShortcutIntent`  
**Returns:** `Text`  
```cherri
settingsRegisterSMCPShortcut(shortcutName?: Text, shortcutVersion?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `shortcutName` | `Text` | No | - | `shortcutName` | - |
| `shortcutVersion` | `Text` | No | - | `shortcutVersion` | - |

**App Intent:** `RegisterSMCPShortcutIntent` (Bundle: `com.itorah.settings`)

---

### `settingsSubmitSMCPResult`

**Title:** SubmitSMCPResultIntent  
**Apple Identifier:** `com.itorah.settings.SubmitSMCPResultIntent`  
**Returns:** `Text`  
```cherri
settingsSubmitSMCPResult(jobID: Text, response?: Text, success?: Bool, errorCode?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `jobID` | `Text` | Yes | - | `jobID` | - |
| `response` | `Text` | No | - | `response` | - |
| `success` | `Bool` | No | - | `success` | - |
| `errorCode` | `Text` | No | - | `errorCode` | - |

**App Intent:** `SubmitSMCPResultIntent` (Bundle: `com.itorah.settings`)

---

### `settingsSyncSMCPManifest`

**Title:** SyncSMCPManifestIntent  
**Apple Identifier:** `com.itorah.settings.SyncSMCPManifestIntent`  
**Returns:** `Text`  
```cherri
settingsSyncSMCPManifest(servers: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `servers` | `Text` | Yes | - | `servers` | - |

**App Intent:** `SyncSMCPManifestIntent` (Bundle: `com.itorah.settings`)

---

### `settingsSyncSMCPServer`

**Title:** SyncSMCPServerIntent  
**Apple Identifier:** `com.itorah.settings.SyncSMCPServerIntent`  
**Returns:** `Text`  
```cherri
settingsSyncSMCPServer(serverName: Text, definitions: Text, modified?: Text) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `serverName` | `Text` | Yes | - | `serverName` | - |
| `definitions` | `Text` | Yes | - | `definitions` | - |
| `modified` | `Text` | No | - | `modified` | - |

**App Intent:** `SyncSMCPServerIntent` (Bundle: `com.itorah.settings`)

---

### `zmanimGetZmanim`

**Title:** GetZmanimIntent  
**Apple Identifier:** `com.itorah.zmanim.GetZmanimIntent`  
**Returns:** `Text`  
```cherri
zmanimGetZmanim() -> Text
```

**App Intent:** `GetZmanimIntent` (Bundle: `com.itorah.zmanim`)

---

### `zmanimOpenZmanim`

**Title:** OpenZmanimIntent  
**Apple Identifier:** `com.itorah.zmanim.OpenZmanimIntent`  
```cherri
zmanimOpenZmanim()
```

**App Intent:** `OpenZmanimIntent` (Bundle: `com.itorah.zmanim`)

---

## Module: Location

### `findPlaces`

**Title:** Find Places  
**Apple Identifier:** `is.workflow.actions.searchlocalbusinesses`  
**Returns:** `List<AnyContent>`  

Finds nearby places using Maps. Omitting location uses the current location; omitting radius preserves the native locale-dependent default. Radius applies when sorting by distance.

```cherri
findPlaces(query: Text, location?: AnyContent, radius?: Quantity, sortBy?: Text = "Relevance") -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `query` | `Text` | Yes | - | `WFSearchQuery` | - |
| `location` | `AnyContent` | No | - | `WFInput` | - |
| `radius` | `Quantity` | No | - | `WFSearchRadius` | Mm, km, hm, dam, m, dm, cm, mm, µm, nm, pm, in, ft, yd, mi, smi, ly, NM, ftm, fur, ua, pc |
| `sortBy` | `Text` | No | `Relevance` | `WFSearchSortOrder` | Relevance, Distance |

---

### `openWeatherAirQuality`

**Title:** Open Air Quality Details  
**Apple Identifier:** `com.apple.weather.OpenWeatherAirQualityIntent`  
```cherri
openWeatherAirQuality(location: AnyContent, position: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `location` | - |
| `position` | `Text` | Yes | - | `position` | details, top |

**App Intent:** `OpenWeatherAirQualityIntent` (Bundle: `com.apple.weather`)

---

### `openWeatherCondition`

**Title:** Open Weather Condition Details  
**Apple Identifier:** `com.apple.weather.OpenWeatherSpecificConditionIntent`  
```cherri
openWeatherCondition(location: AnyContent, specificCondition: Text, temperatureKind?: Text, date?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `location` | - |
| `specificCondition` | `Text` | Yes | - | `specificCondition` | conditions, humidity, precipitation, pressure, uvi, visibility, wind |
| `temperatureKind` | `Text` | No | - | `temperatureKind` | actual, apparent |
| `date` | `AnyContent` | No | - | `date` | - |

**App Intent:** `OpenWeatherSpecificConditionIntent` (Bundle: `com.apple.weather`)

---

### `openWeatherMoon`

**Title:** Open Moon Details  
**Apple Identifier:** `com.apple.weather.OpenMoonIntent`  
```cherri
openWeatherMoon(location: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `location` | - |

**App Intent:** `OpenMoonIntent` (Bundle: `com.apple.weather`)

---

### `openWeatherNotifications`

**Title:** Open Notifications Configuration  
**Apple Identifier:** `com.apple.weather.OpenNotificationsConfigurationIntent`  
```cherri
openWeatherNotifications()
```

**App Intent:** `OpenNotificationsConfigurationIntent` (Bundle: `com.apple.weather`)

---

### `openWeatherSunriseSunset`

**Title:** Open Sunrise and Sunset Details  
**Apple Identifier:** `com.apple.weather.OpenSunriseSunsetIntent`  
```cherri
openWeatherSunriseSunset(location: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `location` | `AnyContent` | Yes | - | `location` | - |

**App Intent:** `OpenSunriseSunsetIntent` (Bundle: `com.apple.weather`)

---

### `openWeatherUnits`

**Title:** Open Units Configuration  
**Apple Identifier:** `com.apple.weather.OpenUnitsConfigurationIntent`  
```cherri
openWeatherUnits()
```

**App Intent:** `OpenUnitsConfigurationIntent` (Bundle: `com.apple.weather`)

---

### `showPlacesInMaps`

**Title:** Show Places in Maps  
**Apple Identifier:** `com.apple.Maps.MapsShowPlacesInAppIntent`  

Authors the Maps Show Places intent. places uses native PlaceEntity/CurrentLocationEntity references; attributes uses native PlaceAttributeEnum array references. Explicit empty arrays and original language text are preserved. Array arguments currently accept qualified native references or explicit empty arrays. Omitted optional values stay absent. Requires Maps and suitable native inputs at runtime; compilation does not launch Maps, query locations or navigate. Parameter-state qualification does not prove provider execution or implicit entity conversion. OpenWhenRun remains available through exact native import.

```cherri
showPlacesInMaps(places: List<AnyContent>, attributes: List<AnyContent>, languageId: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `places` | `List<AnyContent>` | Yes | - | `places` | - |
| `attributes` | `List<AnyContent>` | Yes | - | `attributes` | - |
| `languageId` | `Text` | Yes | - | `languageId` | - |

**App Intent:** `MapsShowPlacesInAppIntent` (Bundle: `com.apple.Maps`)

---

### `startMapsNavigation`

**Title:** Start Maps Navigation  
**Apple Identifier:** `com.apple.Maps.StartNavigationIntent`  
**Returns:** `AnyContent`  

Authors the Maps Start Navigation intent with native origin/destination references and an observed transportation choice or reference. Optional preferences retains Apple's declared empty-array default by omission. Array arguments currently accept qualified native references or explicit empty arrays. Omitted optional values stay absent. Requires Maps and suitable native inputs at runtime; compilation does not launch Maps, query locations or navigate. Parameter-state qualification does not prove provider execution or implicit entity conversion. OpenWhenRun remains available through exact native import.

```cherri
startMapsNavigation(origin: AnyContent, destinations: List<AnyContent>, transportationType: Text, preferences?: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `origin` | `AnyContent` | Yes | - | `origin` | - |
| `destinations` | `List<AnyContent>` | Yes | - | `destinations` | - |
| `transportationType` | `Text` | Yes | - | `transportationType` | driving, walking, transit, cycling, any |
| `preferences` | `List<AnyContent>` | No | - | `preferences` | - |

**App Intent:** `StartNavigationIntent` (Bundle: `com.apple.Maps`)

---

### `updateMapsNavigation`

**Title:** Update Maps Navigation  
**Apple Identifier:** `com.apple.Maps.UpdateNavigationIntent`  
**Returns:** `AnyContent`  

Authors the Maps Update Navigation intent with a native NavigationSessionEntity reference and native waypoint references. Its native result is another NavigationSessionEntity. Array arguments currently accept qualified native references or explicit empty arrays. Omitted optional values stay absent. Requires Maps and suitable native inputs at runtime; compilation does not launch Maps, query locations or navigate. Parameter-state qualification does not prove provider execution or implicit entity conversion. OpenWhenRun remains available through exact native import.

```cherri
updateMapsNavigation(navigation: AnyContent, waypoints: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `navigation` | `AnyContent` | Yes | - | `navigation` | - |
| `waypoints` | `List<AnyContent>` | Yes | - | `waypoints` | - |

**App Intent:** `UpdateNavigationIntent` (Bundle: `com.apple.Maps`)

---

## Module: Mac

### `getWindows`

**Title:** Get Windows  
**Apple Identifier:** `is.workflow.actions.filter.windows`  
```cherri
getWindows(windows?: AnyContent, filter?: AnyContent, sortBy?: Text, orderBy?: Text, limit?: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `windows` | `AnyContent` | No | - | `WFContentItemInputParameter` | - |
| `filter` | `AnyContent` | No | - | `WFContentItemFilter` | - |
| `sortBy` | `Text` | No | - | `WFContentItemSortProperty` | Title, App Name, Width, Height, X Position, Y Position, Window Index, Name, Random |
| `orderBy` | `Text` | No | - | `WFContentItemSortOrder` | asc, desc |
| `limit` | `Number` | No | - | `WFContentItemLimitNumber` | - |

---

## Module: Math

### `calculateExpression`

**Title:** Calculate Expression  
**Apple Identifier:** `is.workflow.actions.calculateexpression`  
```cherri
calculateExpression()
```

---

### `convertMeasurement`

**Title:** Convert Measurement  
**Apple Identifier:** `is.workflow.actions.measurement.convert`  
```cherri
convertMeasurement(measurement: AnyContent, unitType: Text, unit: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `measurement` | `AnyContent` | Yes | - | `WFInput` | - |
| `unitType` | `Text` | Yes | - | `WFMeasurementUnitType` | Acceleration, Angle, Area, Concentration Mass, Dispersion, Duration, Electric Charge, Electric Current, Electric Potential Difference, Electric Resistance, V Electric Resistance, Energy, Frequency, Fuel Efficiency, Illuminance, Information Storage, Length, Mass, Power, Pressure, Speed, Temperature, Volume |
| `unit` | `Text` | Yes | - | `` | - |

---

### `measurement`

**Title:** Create Measurement  
**Apple Identifier:** `is.workflow.actions.measurement.create`  
```cherri
measurement(magnitude: Text, unitType: Text, unit: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `magnitude` | `Text` | Yes | - | `` | - |
| `unitType` | `Text` | Yes | - | `WFMeasurementUnitType` | Acceleration, Angle, Area, Concentration Mass, Dispersion, Duration, Electric Charge, Electric Current, Electric Potential Difference, Electric Resistance, V Electric Resistance, Energy, Frequency, Fuel Efficiency, Illuminance, Information Storage, Length, Mass, Power, Pressure, Speed, Temperature, Volume |
| `unit` | `Text` | Yes | - | `` | - |

---

### `openCalculator`

**Title:** Open Calculator  
**Apple Identifier:** `com.apple.calculator.LaunchCalculatorOpenIntent`  

Opens the Calculator app.

```cherri
openCalculator(target?: Text = "app")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `Text` | No | `app` | `target` | app |

**App Intent:** `LaunchCalculatorOpenIntent` (Bundle: `com.apple.calculator`)

---

## Module: Media

### `changeVoiceMemoPlaybackSetting`

**Title:** Change Voice Memo Playback Setting  
**Apple Identifier:** `com.apple.VoiceMemos.ChangeRecordingPlaybackSetting`  

Enables, disables, or toggles a Voice Memos playback setting.

```cherri
changeVoiceMemoPlaybackSetting(changeOperation: Text, setting: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `changeOperation` | `Text` | Yes | - | `changeOperation` | disable, enable, toggle |
| `setting` | `Text` | Yes | - | `setting` | enhanceRecording, skipSilence, studioVoice |

**App Intent:** `ChangeRecordingPlaybackSetting` (Bundle: `com.apple.VoiceMemos`)

---

### `convertImageInFinder`

**Title:** Convert Image in Finder  
**Apple Identifier:** `is.workflow.actions.image.convert.finder`  
**Returns:** `AnyContent`  

Authors the native Finder image-conversion variant with its own format, size and metadata fields. Apple marks this action Discoverable:false; this explicit API does not make it a discoverable action. Omitted options stay absent, and false remains explicit. Qualified on macOS; no execution or cross-platform availability is implied.

```cherri
convertImageInFinder(image: AnyContent, format?: Text, size?: Text, preserveMetadata?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `image` | `AnyContent` | Yes | - | `WFImage` | - |
| `format` | `Text` | No | - | `WFFileFormat` | JPEG, PNG, HEIF |
| `size` | `Text` | No | - | `WFSize` | Small, Medium, Large, Original |
| `preserveMetadata` | `Bool` | No | - | `WFPreserveMetadata` | - |

---

### `createVoiceMemosFolder`

**Title:** Create Voice Memos Folder  
**Apple Identifier:** `com.apple.VoiceMemos.CreateFolder`  
**Returns:** `AnyContent`  

Creates a folder in Voice Memos.

```cherri
createVoiceMemosFolder(name?: Text, showWhenRun?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `showWhenRun` | `Bool` | No | - | `ShowWhenRun` | - |

**App Intent:** `CreateFolder` (Bundle: `com.apple.VoiceMemos`)

---

### `deleteVoiceMemos`

**Title:** Delete Voice Memos  
**Apple Identifier:** `com.apple.VoiceMemos.DeleteRecording`  

Deletes the supplied Voice Memos recordings. Accepts a native collection reference or an explicit empty array.

```cherri
deleteVoiceMemos(recordings: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `recordings` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteRecording` (Bundle: `com.apple.VoiceMemos`)

---

### `deleteVoiceMemosFolders`

**Title:** Delete Voice Memos Folders  
**Apple Identifier:** `com.apple.VoiceMemos.DeleteFolder`  

Deletes the supplied Voice Memos folders. Accepts a native collection reference or an explicit empty array. Unavailable on watchOS.

```cherri
deleteVoiceMemosFolders(folders: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `folders` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteFolder` (Bundle: `com.apple.VoiceMemos`)

---

### `importToLightroom`

**Title:** Import to Lightroom  
**Apple Identifier:** `is.workflow.actions.lightroom.import`  
**Returns:** `AnyContent`  

Imports native photo references to Lightroom and preserves the input passthrough. Optional fields stay absent; inactive fields are retained. presetGroup accepts an observed literal choice or Ask, because other references are replaced by Color on the observed host. preset accepts a native reference to the opaque preset value; static INObject selections remain available through exact native import. Requires Lightroom and its provider.

```cherri
importToLightroom(photos: AnyContent, applyPreset?: Bool, presetGroup?: Text, preset?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `photos` | `AnyContent` | Yes | - | `WFInput` | - |
| `applyPreset` | `Bool` | No | - | `applyPreset` | - |
| `presetGroup` | `Text` | No | - | `presetGroup` | B&W, Color, Creative, Curve, Grain, Sharpening, Vignetting |
| `preset` | `AnyContent` | No | - | `preset` | - |

---

### `openVoiceMemosFolder`

**Title:** Open Voice Memos Folder  
**Apple Identifier:** `com.apple.VoiceMemos.OpenFolder`  

Opens the supplied folder in Voice Memos. Requires an existing native entity reference. Unavailable on watchOS.

```cherri
openVoiceMemosFolder(folder: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `folder` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenFolder` (Bundle: `com.apple.VoiceMemos`)

---

### `playVoiceMemo`

**Title:** Play Recording  
**Apple Identifier:** `com.apple.VoiceMemos.PlaybackVoiceMemoIntent`  

Plays a recording in Voice Memos.

```cherri
playVoiceMemo(playbackType?: Text, recording?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `playbackType` | `Text` | No | - | `playbackType` | - |
| `recording` | `AnyContent` | No | - | `entity` | - |

**App Intent:** `PlaybackVoiceMemoIntent` (Bundle: `com.apple.VoiceMemos`)

---

### `recordVoiceMemo`

**Title:** Create Recording  
**Apple Identifier:** `com.apple.VoiceMemos.RecordVoiceMemoIntent`  

Creates a new recording in Voice Memos.

```cherri
recordVoiceMemo(name?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |

**App Intent:** `RecordVoiceMemoIntent` (Bundle: `com.apple.VoiceMemos`)

---

### `searchVoiceMemos`

**Title:** Search Voice Memos  
**Apple Identifier:** `com.apple.VoiceMemos.SearchRecordings`  
**Returns:** `List<AnyContent>`  

Searches recordings in Voice Memos.

```cherri
searchVoiceMemos(search: Text) -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `search` | `Text` | Yes | - | `searchPhrase` | - |

**App Intent:** `SearchRecordings` (Bundle: `com.apple.VoiceMemos`)

---

### `selectVoiceMemo`

**Title:** Select Voice Memo  
**Apple Identifier:** `com.apple.VoiceMemos.SelectRecording`  

Opens the supplied recording in Voice Memos. Requires an existing native entity reference. Unavailable on watchOS.

```cherri
selectVoiceMemo(recording: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `recording` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `SelectRecording` (Bundle: `com.apple.VoiceMemos`)

---

### `stopVoiceMemoRecording`

**Title:** Stop Recording  
**Apple Identifier:** `com.apple.VoiceMemos.StopRecording`  

Stops the current recording in Voice Memos.

```cherri
stopVoiceMemoRecording()
```

**App Intent:** `StopRecording` (Bundle: `com.apple.VoiceMemos`)

---

## Module: Pdf

### `getPDFText`

**Title:** Get PDF Text  
**Apple Identifier:** `is.workflow.actions.gettextfrompdf`  

Get text from PDF.

```cherri
getPDFText(pdfFile: AnyContent, richText?: Bool = false, combinePages?: Bool = true, headerText?: Text, footerText?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `pdfFile` | `AnyContent` | Yes | - | `WFInput` | - |
| `richText` | `Bool` | No | `false` | `` | - |
| `combinePages` | `Bool` | No | `true` | `WFCombinePages` | - |
| `headerText` | `Text` | No | - | `WFGetTextFromPDFPageHeader` | - |
| `footerText` | `Text` | No | - | `WFGetTextFromPDFPageFooter` | - |

---

## Module: Productivity

### `addFileToNote`

**Title:** Add File to Note  
**Apple Identifier:** `com.apple.Notes.AddFileAttachmentLinkAction`  
**Returns:** `AnyContent`  

Adds an attachment into a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
addFileToNote(name?: Text, file?: AnyContent, note: AnyContent, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `file` | `AnyContent` | No | - | `file` | - |
| `note` | `AnyContent` | Yes | - | `note` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `AddFileAttachmentLinkAction` (Bundle: `com.apple.Notes`)

---

### `addFreeformFiles`

**Title:** Add Files to Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLInsertFilesToBoardIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLInsertFilesToBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. 

```cherri
addFreeformFiles(board: AnyContent, files: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `board` | `AnyContent` | Yes | - | `board` | - |
| `files` | `List<AnyContent>` | Yes | - | `files` | - |

**App Intent:** `CRLInsertFilesToBoardIntent` (Bundle: `com.apple.freeform`)

---

### `addFreeformItem`

**Title:** Add Item to Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLAddItemToBoardIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLAddItemToBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. 

```cherri
addFreeformItem(target: AnyContent, itemType?: Text, text?: Text, mediaItems: List<AnyContent>, url?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |
| `itemType` | `Text` | No | - | `itemType` | circle, line, roundedRectangle, square, stickyNote, star, textBox, triangle, url, media |
| `text` | `Text` | No | - | `text` | - |
| `mediaItems` | `List<AnyContent>` | Yes | - | `mediaItems` | - |
| `url` | `Text` | No | - | `url` | - |

**App Intent:** `CRLAddItemToBoardIntent` (Bundle: `com.apple.freeform`)

---

### `addFreeformPhotos`

**Title:** Add Photos to Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLInsertPhotosToBoardIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLInsertPhotosToBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. 

```cherri
addFreeformPhotos(board: AnyContent, images: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `board` | `AnyContent` | Yes | - | `board` | - |
| `images` | `List<AnyContent>` | Yes | - | `images` | - |

**App Intent:** `CRLInsertPhotosToBoardIntent` (Bundle: `com.apple.freeform`)

---

### `addFreeformShape`

**Title:** Add Shape to Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLInsertShapeToBoardIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLInsertShapeToBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. The original metadata marks this intent deprecated. Apple names CRLAddItemToBoardIntent as its replacement.

```cherri
addFreeformShape(board: AnyContent, shapes: Text, string?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `board` | `AnyContent` | Yes | - | `board` | - |
| `shapes` | `Text` | Yes | - | `shapes` | circle, line, roundedRectangle, square, star, triangle |
| `string` | `Text` | No | - | `string` | - |

**App Intent:** `CRLInsertShapeToBoardIntent` (Bundle: `com.apple.freeform`)

---

### `addFreeformStickyNote`

**Title:** Add Sticky Note to Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLAddStickyNoteToBoardIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLAddStickyNoteToBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. The original metadata marks this intent deprecated. Apple names CRLAddItemToBoardIntent as its replacement.

```cherri
addFreeformStickyNote(board: AnyContent, string?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `board` | `AnyContent` | Yes | - | `board` | - |
| `string` | `Text` | No | - | `string` | - |

**App Intent:** `CRLAddStickyNoteToBoardIntent` (Bundle: `com.apple.freeform`)

---

### `addFreeformText`

**Title:** Add Text to Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLAddTextToBoardIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLAddTextToBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. The original metadata marks this intent deprecated. Apple names CRLAddItemToBoardIntent as its replacement.

```cherri
addFreeformText(board: AnyContent, string?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `board` | `AnyContent` | Yes | - | `board` | - |
| `string` | `Text` | No | - | `string` | - |

**App Intent:** `CRLAddTextToBoardIntent` (Bundle: `com.apple.freeform`)

---

### `addFreeformURL`

**Title:** Add Link to Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLInsertURLToBoardIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLInsertURLToBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. The original metadata marks this intent deprecated. Apple names CRLAddItemToBoardIntent as its replacement.

```cherri
addFreeformURL(board: AnyContent, url: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `board` | `AnyContent` | Yes | - | `board` | - |
| `url` | `Text` | Yes | - | `url` | - |

**App Intent:** `CRLInsertURLToBoardIntent` (Bundle: `com.apple.freeform`)

---

### `addLinkToNote`

**Title:** Add Link  
**Apple Identifier:** `com.apple.Notes.AddLinkAttachmentLinkAction`  
**Returns:** `AnyContent`  

Adds a link into a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
addLinkToNote(name?: Text, url?: Text, note: AnyContent, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `url` | `Text` | No | - | `url` | - |
| `note` | `AnyContent` | Yes | - | `note` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `AddLinkAttachmentLinkAction` (Bundle: `com.apple.Notes`)

---

### `addNotesChecklistItem`

**Title:** Append Checklist Item  
**Apple Identifier:** `com.apple.Notes.CreateChecklistItemLinkAction`  
**Returns:** `AnyContent`  

Adds a checklist item to the end of a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
addNotesChecklistItem(name?: Text, noteEntity?: AnyContent, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `noteEntity` | `AnyContent` | No | - | `noteEntity` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `CreateChecklistItemLinkAction` (Bundle: `com.apple.Notes`)

---

### `addTableToNote`

**Title:** Add Table to Note  
**Apple Identifier:** `com.apple.Notes.CreateTableLinkAction`  
**Returns:** `AnyContent`  

Adds a table into a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
addTableToNote(name?: Text, csvString?: Text, note: AnyContent, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `csvString` | `Text` | No | - | `csvString` | - |
| `note` | `AnyContent` | Yes | - | `note` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `CreateTableLinkAction` (Bundle: `com.apple.Notes`)

---

### `addTagsToNotes`

**Title:** Add Tags to Notes  
**Apple Identifier:** `com.apple.Notes.AddTagsToNotesLinkAction`  
**Returns:** `AnyContent`  

Adds tags to notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
addTagsToNotes(notes: List<AnyContent>, tags: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `notes` | `List<AnyContent>` | Yes | - | `notes` | - |
| `tags` | `List<AnyContent>` | Yes | - | `tags` | - |

**App Intent:** `AddTagsToNotesLinkAction` (Bundle: `com.apple.Notes`)

---

### `appendTextToNote`

**Title:** Append to Note  
**Apple Identifier:** `is.workflow.actions.appendnote`  
**Returns:** `AnyContent`  

Adds text to the end of a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
appendTextToNote(operation: Text, entity: AnyContent, text: Text, section?: Text, ignoreWhitespace: Bool, interpretAsMarkdown: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | append, prepend |
| `entity` | `AnyContent` | Yes | - | `entity` | - |
| `text` | `Text` | Yes | - | `text` | - |
| `section` | `Text` | No | - | `section` | - |
| `ignoreWhitespace` | `Bool` | Yes | - | `ignoreWhitespace` | - |
| `interpretAsMarkdown` | `Bool` | Yes | - | `interpretAsMarkdown` | - |

**App Intent:** `AppendToNoteLinkAction` (Bundle: `com.apple.Notes`)

---

### `changeNoteLock`

**Title:** Add or Remove Note Lock  
**Apple Identifier:** `com.apple.Notes.AddOrRemoveNoteLockLinkAction`  
**Returns:** `AnyContent`  

Lock the given note so that viewing it requires a password, passcode, or biometric authentication, or remove the lock to allow unrestricted access. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
changeNoteLock(operation: Text, target?: AnyContent, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | add, remove, toggle |
| `target` | `AnyContent` | No | - | `target` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `AddOrRemoveNoteLockLinkAction` (Bundle: `com.apple.Notes`)

---

### `changeNotesTagSelection`

**Title:** Change Tag Selection  
**Apple Identifier:** `com.apple.Notes.ChangeTagSelectionIntent`  

Changes the selected tags in the tag browser. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on watchos.

```cherri
changeNotesTagSelection(includedTags: List<AnyContent>, excludedTags: List<AnyContent>, selectionOperator: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `includedTags` | `List<AnyContent>` | Yes | - | `includedTags` | - |
| `excludedTags` | `List<AnyContent>` | Yes | - | `excludedTags` | - |
| `selectionOperator` | `Text` | Yes | - | `selectionOperator` | any, all |

**App Intent:** `ChangeTagSelectionIntent` (Bundle: `com.apple.Notes`)

---

### `closeNote`

**Title:** Close Note  
**Apple Identifier:** `com.apple.Notes.CloseNoteLinkAction`  

Closes an open note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
closeNote(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `CloseNoteLinkAction` (Bundle: `com.apple.Notes`)

---

### `deleteFreeformBoards`

**Title:** Delete Freeform Boards  
**Apple Identifier:** `com.apple.freeform.CRLDeleteBoardIntent`  

Authors the original Freeform CRLDeleteBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. 

```cherri
deleteFreeformBoards(entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `CRLDeleteBoardIntent` (Bundle: `com.apple.freeform`)

---

### `deleteNotes`

**Title:** Delete Notes  
**Apple Identifier:** `com.apple.Notes.DeleteNotesLinkAction`  

Delete notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
deleteNotes(entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteNotesLinkAction` (Bundle: `com.apple.Notes`)

---

### `deleteNotesAttachments`

**Title:** Delete Attachments  
**Apple Identifier:** `com.apple.Notes.DeleteAttachmentsLinkAction`  

Deletes attachments from a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
deleteNotesAttachments(entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteAttachmentsLinkAction` (Bundle: `com.apple.Notes`)

---

### `deleteNotesChecklistItems`

**Title:** Delete Checklist Items  
**Apple Identifier:** `com.apple.Notes.DeleteChecklistItemsLinkAction`  

Deletes checklist items from a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
deleteNotesChecklistItems(entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteChecklistItemsLinkAction` (Bundle: `com.apple.Notes`)

---

### `deleteNotesFolders`

**Title:** Delete Folders  
**Apple Identifier:** `com.apple.Notes.DeleteFoldersLinkAction`  

Deletes folders from Notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
deleteNotesFolders(entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteFoldersLinkAction` (Bundle: `com.apple.Notes`)

---

### `deleteNotesTables`

**Title:** Delete Tables  
**Apple Identifier:** `com.apple.Notes.DeleteTablesLinkAction`  

Delete tables from a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
deleteNotesTables(entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteTablesLinkAction` (Bundle: `com.apple.Notes`)

---

### `deleteNotesTags`

**Title:** Delete Tags  
**Apple Identifier:** `com.apple.Notes.DeleteTagsLinkAction`  

Delete tags from Notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on watchos.

```cherri
deleteNotesTags(entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteTagsLinkAction` (Bundle: `com.apple.Notes`)

---

### `getLinkedNotes`

**Title:** Get Linked Notes  
**Apple Identifier:** `com.apple.Notes.GetLinkedNotesLinkAction`  
**Returns:** `AnyContent`  

Creates a list of notes that are linked to from the specified note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
getLinkedNotes(entity: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entity` | `AnyContent` | Yes | - | `entity` | - |

**App Intent:** `GetLinkedNotesLinkAction` (Bundle: `com.apple.Notes`)

---

### `insertMentionInNote`

**Title:** Insert Mention  
**Apple Identifier:** `com.apple.Notes.InsertMentionLinkAction`  
**Returns:** `AnyContent`  

Mentions another participant or all participants in a shared note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Mention uses the observed dynamic-option reference carrier; arbitrary mention text literals are unsupported.

```cherri
insertMentionInNote(target?: AnyContent, mentionText: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | No | - | `target` | - |
| `mentionText` | `AnyContent` | Yes | - | `mentionText` | - |

**App Intent:** `InsertMentionLinkAction` (Bundle: `com.apple.Notes`)

---

### `insertNoteLink`

**Title:** Insert Note Link  
**Apple Identifier:** `com.apple.Notes.InsertNoteLinkLinkAction`  
**Returns:** `AnyContent`  

Adds a link to a note in a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
insertNoteLink(linkedNote: AnyContent, target?: AnyContent, useNoteTitleAsName: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `linkedNote` | `AnyContent` | Yes | - | `linkedNote` | - |
| `target` | `AnyContent` | No | - | `target` | - |
| `useNoteTitleAsName` | `Bool` | Yes | - | `useNoteTitleAsName` | - |

**App Intent:** `InsertNoteLinkLinkAction` (Bundle: `com.apple.Notes`)

---

### `makeFreeformBoard`

**Title:** Make Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLCreateBoardIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLCreateBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. 

```cherri
makeFreeformBoard(title?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `title` | `Text` | No | - | `title` | - |

**App Intent:** `CRLCreateBoardIntent` (Bundle: `com.apple.freeform`)

---

### `makeFreeformBoardIOS`

**Title:** Make Freeform Board with Deprecated iOS Intent  
**Apple Identifier:** `com.apple.freeform.CRLiOSCreateBoardIntent`  

Authors the original Freeform CRLiOSCreateBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple marks this deprecated intent as introduced in iOS 17.0 and obsoleted on macOS. The original metadata marks this intent deprecated. Apple names CRLCreateBoardIntent as its replacement.

```cherri
makeFreeformBoardIOS()
```

**App Intent:** `CRLiOSCreateBoardIntent` (Bundle: `com.apple.freeform`)

---

### `makeNote`

**Title:** Create Note  
**Apple Identifier:** `com.apple.mobilenotes.SharingExtension`  
**Returns:** `AnyContent`  

Creates a new note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
makeNote(name?: Text, contents?: Text, folder?: AnyContent, interpretAsMarkdown: Bool, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `contents` | `Text` | No | - | `contents` | - |
| `folder` | `AnyContent` | No | - | `folder` | - |
| `interpretAsMarkdown` | `Bool` | Yes | - | `interpretAsMarkdown` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `CreateNoteLinkAction` (Bundle: `com.apple.mobilenotes`)

---

### `mentionAllInNote`

**Title:** Insert All Mention  
**Apple Identifier:** `com.apple.Notes.InsertAllMentionLinkAction`  
**Returns:** `AnyContent`  

Insert an all mention into the provided target note, notifying all collaborators. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
mentionAllInNote(target?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | No | - | `target` | - |

**App Intent:** `InsertAllMentionLinkAction` (Bundle: `com.apple.Notes`)

---

### `moveNotesToFolder`

**Title:** Move Notes to Folder  
**Apple Identifier:** `com.apple.Notes.MoveNotesToFolderLinkAction`  

Moves notes into a folder in Notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on watchos.

```cherri
moveNotesToFolder(container: AnyContent, entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `container` | `AnyContent` | Yes | - | `container` | - |
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `MoveNotesToFolderLinkAction` (Bundle: `com.apple.Notes`)

---

### `openFreeformBoard`

**Title:** Open Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLOpenBoardIntent`  

Authors the original Freeform CRLOpenBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. 

```cherri
openFreeformBoard(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `CRLOpenBoardIntent` (Bundle: `com.apple.freeform`)

---

### `openFreeformBoardIOS`

**Title:** Open Freeform Board with Deprecated iOS Intent  
**Apple Identifier:** `com.apple.freeform.CRLiOSOpenBoardIntent`  

Authors the original Freeform CRLiOSOpenBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple marks this deprecated intent as introduced in iOS 17.0 and obsoleted on macOS. The original metadata marks this intent deprecated. Apple names CRLOpenBoardIntent as its replacement.

```cherri
openFreeformBoardIOS(board: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `board` | `AnyContent` | Yes | - | `board` | - |

**App Intent:** `CRLiOSOpenBoardIntent` (Bundle: `com.apple.freeform`)

---

### `openNotesAccount`

**Title:** Open Account  
**Apple Identifier:** `com.apple.Notes.OpenAccountLinkAction`  

Opens an existing account in Notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on watchos.

```cherri
openNotesAccount(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenAccountLinkAction` (Bundle: `com.apple.Notes`)

---

### `openNotesAttachment`

**Title:** Open Attachment  
**Apple Identifier:** `com.apple.Notes.OpenAttachmentLinkAction`  

Opens an attachment that’s in a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on watchos.

```cherri
openNotesAttachment(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenAttachmentLinkAction` (Bundle: `com.apple.Notes`)

---

### `openNotesChecklistItem`

**Title:** Reveal Checklist Item  
**Apple Identifier:** `com.apple.Notes.OpenChecklistItemLinkAction`  

Opens the note that contains the specified checklist item. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on watchos.

```cherri
openNotesChecklistItem(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenChecklistItemLinkAction` (Bundle: `com.apple.Notes`)

---

### `openNotesFolder`

**Title:** Open Folder  
**Apple Identifier:** `com.apple.Notes.OpenFolderLinkAction`  

Opens an existing folder in Notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on watchos.

```cherri
openNotesFolder(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenFolderLinkAction` (Bundle: `com.apple.Notes`)

---

### `openNotesNote`

**Title:** Open Note  
**Apple Identifier:** `is.workflow.actions.shownote`  

Opens the specified note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
openNotesNote(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenNoteLinkAction` (Bundle: `com.apple.Notes`)

---

### `openNotesTable`

**Title:** Reveal Table  
**Apple Identifier:** `com.apple.Notes.OpenTableLinkAction`  

Opens the note that contains the chosen table. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on watchos.

```cherri
openNotesTable(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenTableLinkAction` (Bundle: `com.apple.Notes`)

---

### `openNotesTag`

**Title:** Open Tag  
**Apple Identifier:** `com.apple.Notes.OpenTagLinkAction`  

Opens a list of notes that contain a specific tag. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on watchos.

```cherri
openNotesTag(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenTagLinkAction` (Bundle: `com.apple.Notes`)

---

### `pinNotes`

**Title:** Pin or Unpin Notes  
**Apple Identifier:** `com.apple.Notes.PinNotesLinkAction`  
**Returns:** `AnyContent`  

Pins or unpins notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
pinNotes(operation: Text, entities: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | add, remove |
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `PinNotesLinkAction` (Bundle: `com.apple.Notes`)

---

### `removeTagsFromNotes`

**Title:** Remove Tags from Notes  
**Apple Identifier:** `com.apple.Notes.RemoveTagsFromNotesLinkAction`  
**Returns:** `AnyContent`  

Removes tags from notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
removeTagsFromNotes(notes: List<AnyContent>, tags: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `notes` | `List<AnyContent>` | Yes | - | `notes` | - |
| `tags` | `List<AnyContent>` | Yes | - | `tags` | - |

**App Intent:** `RemoveTagsFromNotesLinkAction` (Bundle: `com.apple.Notes`)

---

### `renameNotesFolder`

**Title:** Rename Folder  
**Apple Identifier:** `com.apple.Notes.RenameFolderLinkAction`  
**Returns:** `AnyContent`  

Renames a folder in Notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
renameNotesFolder(entity: AnyContent, name: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entity` | `AnyContent` | Yes | - | `entity` | - |
| `name` | `Text` | Yes | - | `name` | - |

**App Intent:** `RenameFolderLinkAction` (Bundle: `com.apple.Notes`)

---

### `replaceNotesSelection`

**Title:** Replace Selected Text  
**Apple Identifier:** `com.apple.Notes.ReplaceSelectionLinkAction`  

Replaces selected text with new text in a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on watchos.

```cherri
replaceNotesSelection(text: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |

**App Intent:** `ReplaceSelectionLinkAction` (Bundle: `com.apple.Notes`)

---

### `searchNotes`

**Title:** Show Note and Attachment Search Result  
**Apple Identifier:** `com.apple.Notes.ShowNotesAppSearchResultsLinkAction`  

Searches for notes and attachments in Notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
searchNotes(criteria: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `criteria` | `Text` | Yes | - | `criteria` | - |

**App Intent:** `ShowNotesAppSearchResultsLinkAction` (Bundle: `com.apple.Notes`)

---

### `setFreeformDotGrid`

**Title:** Show or Hide Freeform Dot Grid  
**Apple Identifier:** `com.apple.freeform.CRLChangeBoardCanvasGridIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLChangeBoardCanvasGridIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. 

```cherri
setFreeformDotGrid(entity: AnyContent, operation: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entity` | `AnyContent` | Yes | - | `entity` | - |
| `operation` | `Text` | Yes | - | `operation` | show, hide, toggle |

**App Intent:** `CRLChangeBoardCanvasGridIntent` (Bundle: `com.apple.freeform`)

---

### `setFreeformFavorite`

**Title:** Favorite or Unfavorite Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLFavoriteBoardIntent_v2`  

Authors the original Freeform CRLFavoriteBoardIntent_v2. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. 

```cherri
setFreeformFavorite(entity: AnyContent, operation: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entity` | `AnyContent` | Yes | - | `entity` | - |
| `operation` | `Text` | Yes | - | `operation` | favorite, unfavorite, toggle |

**App Intent:** `CRLFavoriteBoardIntent_v2` (Bundle: `com.apple.freeform`)

---

### `setFreeformObjectConnectors`

**Title:** Show or Hide Freeform Object Connectors  
**Apple Identifier:** `com.apple.freeform.CRLChangeBoardObjectConnectorsIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLChangeBoardObjectConnectorsIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. 

```cherri
setFreeformObjectConnectors(entity: AnyContent, operation: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entity` | `AnyContent` | Yes | - | `entity` | - |
| `operation` | `Text` | Yes | - | `operation` | show, hide, toggle |

**App Intent:** `CRLChangeBoardObjectConnectorsIntent` (Bundle: `com.apple.freeform`)

---

### `setNotesAttachmentSize`

**Title:** Set Attachment Size  
**Apple Identifier:** `com.apple.Notes.SetAttachmentSizeLinkAction`  

Sets the size of an attachment in a note. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
setNotesAttachmentSize(target: AnyContent, attachmentSize: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |
| `attachmentSize` | `Text` | Yes | - | `attachmentSize` | defaultSize, small, medium, large |

**App Intent:** `SetAttachmentSizeLinkAction` (Bundle: `com.apple.Notes`)

---

### `setNotesChecklistItemsChecked`

**Title:** Set Checklist Items Checked  
**Apple Identifier:** `com.apple.Notes.SetChecklistItemCheckedLinkActionv2`  
**Returns:** `AnyContent`  

Checks or unchecks items in a checklist. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
setNotesChecklistItemsChecked(changeOperation: Text, entities: List<AnyContent>, note?: AnyContent, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `changeOperation` | `Text` | Yes | - | `changeOperation` | check, uncheck, toggle |
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |
| `note` | `AnyContent` | No | - | `note` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `SetChecklistItemCheckedLinkActionv2` (Bundle: `com.apple.Notes`)

---

### `showNotesQuickNote`

**Title:** Show Quick Note  
**Apple Identifier:** `com.apple.Notes.ShowQuickNoteIntent`  

Opens the Quick Note editor view. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately. Apple marks this intent unavailable on visionos, watchos.

```cherri
showNotesQuickNote()
```

**App Intent:** `ShowQuickNoteIntent` (Bundle: `com.apple.Notes`)

---

### `updateFreeformBoard`

**Title:** Update Freeform Board  
**Apple Identifier:** `com.apple.freeform.CRLUpdateBoardIntent`  
**Returns:** `AnyContent`  

Authors the original Freeform CRLUpdateBoardIntent. Board entities and file collections use qualified supplied references; array fields also accept an explicit empty array. Text and URLs retain native text-token carriers. Shape options retain the original identifier/value envelope. Optional fields remain absent; native UI defaults are not injected. Compilation does not launch Freeform, query user boards, change feature flags, or execute an action. Metadata/state acceptance does not establish provider execution or compatible runtime entities. Apple requires FeatureFlag Freeform/AppIntents=true for this intent. The compiler does not enable or prove that capability; target runtime availability remains conditional. 

```cherri
updateFreeformBoard(target: AnyContent, title?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |
| `title` | `Text` | No | - | `title` | - |

**App Intent:** `CRLUpdateBoardIntent` (Bundle: `com.apple.freeform`)

---

### `updateNote`

**Title:** Update Note  
**Apple Identifier:** `com.apple.Notes.UpdateNoteIntent`  
**Returns:** `AnyContent`  

Updates a note in Notes. Authors the original Notes intent; supplied entity/file references are required, and collection fields also accept an explicit empty array. Optional parameters remain absent and native UI defaults are not injected. Compilation does not query user notes, launch Notes, or execute the action. Native enum context and compatible runtime entities are qualified separately.

```cherri
updateNote(name?: Text, attachments?: List<AnyContent>, isPinned?: Bool, target: AnyContent, folder?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `attachments` | `List<AnyContent>` | No | - | `attachments` | - |
| `isPinned` | `Bool` | No | - | `isPinned` | - |
| `target` | `AnyContent` | Yes | - | `target` | - |
| `folder` | `AnyContent` | No | - | `folder` | - |

**App Intent:** `UpdateNoteIntent` (Bundle: `com.apple.Notes`)

---

## Module: Scripting

### `addShortcutToHomeScreen`

**Title:** Add Shortcut to Home Screen  
**Apple Identifier:** `com.apple.shortcuts.AddShortcutToHomeScreenAction`  

Adds an existing shortcut to the Home Screen, with a required custom title and an optional JPEG or PNG image reference. Apple introduces this intent in iOS 18 and marks it unavailable on macOS, watchOS, tvOS and visionOS. The original title field remains required even though its native UI default is empty.

```cherri
addShortcutToHomeScreen(shortcut: AnyContent, title: Text, image?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `shortcut` | `AnyContent` | Yes | - | `shortcut` | - |
| `title` | `Text` | Yes | - | `title` | - |
| `image` | `AnyContent` | No | - | `image` | - |

**App Intent:** `AddShortcutToHomeScreenAction` (Bundle: `com.apple.shortcuts`)

---

### `changeShortcutIcon`

**Title:** Change Shortcut Icon  
**Apple Identifier:** `com.apple.shortcuts.ChangeShortcutIconAction`  

Opens the icon editor for the supplied shortcut. Apple's original action exposes only the shortcut reference; icon and color are chosen in the native editor.

```cherri
changeShortcutIcon(shortcut: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `shortcut` | `AnyContent` | Yes | - | `shortcut` | - |

**App Intent:** `ChangeShortcutIconAction` (Bundle: `com.apple.shortcuts`)

---

### `deleteShortcuts`

**Title:** Delete Shortcuts  
**Apple Identifier:** `com.apple.shortcuts.DeleteWorkflowAction`  

Deletes shortcuts from a shortcut-producing action output. Literal entities and lists are not supported.

```cherri
deleteShortcuts(shortcuts: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `shortcuts` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteWorkflowAction` (Bundle: `com.apple.shortcuts`)

---

### `generateShortcut`

**Title:** Generate Shortcut  
**Apple Identifier:** `com.apple.shortcuts.GenerateShortcutAction`  
**Returns:** `AnyContent`  

Generates a new shortcut from a text description using Apple Intelligence.

```cherri
generateShortcut(prompt: Text, answer?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `prompt` | `Text` | Yes | - | `prompt` | - |
| `answer` | `Text` | No | - | `answer` | - |

**App Intent:** `GenerateShortcutAction` (Bundle: `com.apple.shortcuts`)

---

### `getShortcutAttribute`

**Title:** Get Shortcut Attributes  
**Apple Identifier:** `com.apple.shortcuts.GetShortcutAttributesAction`  
**Returns:** `Bool`  

Gets one original shortcut setting and returns a Boolean value.

```cherri
getShortcutAttribute(attribute: Text, shortcut: AnyContent) -> Bool
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `attribute` | `Text` | Yes | - | `attribute` | receivesInputFromSearch, showInShareSheet, showOnWatch, pinInMenuBar, onScreenContent, quickActions, allowWhenLocked |
| `shortcut` | `AnyContent` | Yes | - | `shortcut` | - |

**App Intent:** `GetShortcutAttributesAction` (Bundle: `com.apple.shortcuts`)

---

### `moveShortcutsToFolder`

**Title:** Move Shortcut  
**Apple Identifier:** `com.apple.shortcuts.MoveShortcutToFolderAction`  

Moves supplied shortcuts to an existing Shortcuts folder. Shortcut and folder entities must be supplied references; a folder name is not a folder entity.

```cherri
moveShortcutsToFolder(shortcuts: List<AnyContent>, folder: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `shortcuts` | `List<AnyContent>` | Yes | - | `shortcuts` | - |
| `folder` | `AnyContent` | Yes | - | `folder` | - |

**App Intent:** `MoveShortcutToFolderAction` (Bundle: `com.apple.shortcuts`)

---

### `openShortcutsFolder`

**Title:** Open Folder  
**Apple Identifier:** `com.apple.shortcuts.OpenNavigationDestinationAction`  

Opens the supplied page or folder within Shortcuts using Apple's original navigation destination reference.

```cherri
openShortcutsFolder(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenNavigationDestinationAction` (Bundle: `com.apple.shortcuts`)

---

### `renameShortcut`

**Title:** Rename Shortcut  
**Apple Identifier:** `com.apple.shortcuts.RenameShortcutAction`  
**Returns:** `AnyContent`  

Renames the supplied shortcut and returns the updated shortcut reference.

```cherri
renameShortcut(shortcut: AnyContent, name: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `shortcut` | `AnyContent` | Yes | - | `shortcut` | - |
| `name` | `Text` | Yes | - | `name` | - |

**App Intent:** `RenameShortcutAction` (Bundle: `com.apple.shortcuts`)

---

### `setShortcutAttribute`

**Title:** Set Shortcut Attributes  
**Apple Identifier:** `com.apple.shortcuts.SetShortcutAttributesAction`  

Turns or toggles one original shortcut setting. Operation, attribute, shortcut and Boolean state remain explicit required fields from Apple's contract, including when the native toggle summary hides state.

```cherri
setShortcutAttribute(operation: Text, attribute: Text, shortcut: AnyContent, state: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `operation` | `Text` | Yes | - | `operation` | turn, toggle |
| `attribute` | `Text` | Yes | - | `attribute` | receivesInputFromSearch, showInShareSheet, showOnWatch, pinInMenuBar, onScreenContent, quickActions, allowWhenLocked |
| `shortcut` | `AnyContent` | Yes | - | `shortcut` | - |
| `state` | `Bool` | Yes | - | `state` | - |

**App Intent:** `SetShortcutAttributesAction` (Bundle: `com.apple.shortcuts`)

---

### `stopRunningShortcut`

**Title:** Stop Running Shortcut  
**Apple Identifier:** `com.apple.shortcuts.StopWorkflowAction`  

Stops a running shortcut in the macOS Shortcuts app, optionally identifying its running context.

```cherri
stopRunningShortcut(context?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `context` | `Text` | No | - | `runningContextIdentifier` | - |

**App Intent:** `StopWorkflowAction` (Bundle: `com.apple.shortcuts`)

---

## Module: Settings

### `setFocusMode`

**Title:** Set Focus Mode  
**Apple Identifier:** `is.workflow.actions.dnd.set`  

Turn a focus mode on. Optionally set until with optional arguments for time or event.

```cherri
setFocusMode(focusMode?: Text = "Do Not Disturb", until?: Text = "Turned Off", time?: Text, event?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `focusMode` | `Text` | No | `Do Not Disturb` | `` | Do Not Disturb, Personal, Work, Sleep, Driving |
| `until` | `Text` | No | `Turned Off` | `AssertionType` | Turned Off, Time, I Leave, Event Ends |
| `time` | `Text` | No | - | `Time` | - |
| `event` | `AnyContent` | No | - | `Event` | - |

---

### `setSilentMode`

**Title:** Set Silent Mode  
**Apple Identifier:** `com.apple.ShortcutsActions.SetSilentModeAction`  
**Returns:** `Void`  

Turns silent mode on or off.

```cherri
setSilentMode(state: Number)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `state` | `Number` | Yes | - | `state` | - |

**App Intent:** `SetSilentModeAction` (Bundle: `com.apple.ShortcutsActions`)

---

### `setStageManagerMultitasking`

**Title:** Set Stage Manager Multitasking Mode  
**Apple Identifier:** `com.apple.ShortcutsActions.SetMultitaskingModeAction`  

Set the multitasking mode to Stage Manager. Applies to iPadOS and macOS only.

```cherri
setStageManagerMultitasking(automaticallyShowAndHideDock?: Bool, showRecentApps?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `automaticallyShowAndHideDock` | `Bool` | No | - | `automaticallyShowAndHideDock` | - |
| `showRecentApps` | `Bool` | No | - | `showRecentApps` | - |

**App Intent:** `SetMultitaskingModeAction` (Bundle: `com.apple.ShortcutsActions`)

---

### `setWindowedMultitasking`

**Title:** Set Windowed Multitasking Mode  
**Apple Identifier:** `com.apple.ShortcutsActions.SetMultitaskingModeAction`  

Set the multitasking mode to windowed. Applies to iPadOS and macOS only.

```cherri
setWindowedMultitasking(automaticallyShowAndHideDock?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `automaticallyShowAndHideDock` | `Bool` | No | - | `automaticallyShowAndHideDock` | - |

**App Intent:** `SetMultitaskingModeAction` (Bundle: `com.apple.ShortcutsActions`)

---

### `toggleFocusMode`

**Title:** Toggle Focus Mode  
**Apple Identifier:** `is.workflow.actions.dnd.set`  

Toggle a focus mode.

```cherri
toggleFocusMode(focusMode?: Text = "Do Not Disturb")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `focusMode` | `Text` | No | `Do Not Disturb` | `` | Do Not Disturb, Personal, Work, Sleep, Driving |

---

### `turnFocusOff`

**Title:** Turn Focus Off  
**Apple Identifier:** `is.workflow.actions.dnd.set`  

Turn a focus mode off.

```cherri
turnFocusOff(focusMode?: Text = "Do Not Disturb")
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `focusMode` | `Text` | No | `Do Not Disturb` | `` | Do Not Disturb, Personal, Work, Sleep, Driving |

---

## Module: Sharing

### `addTrelloCard`

**Title:** Add Trello Card  
**Apple Identifier:** `is.workflow.actions.trello.add.card`  
**Returns:** `AnyContent`  

Creates a card in the supplied native Trello board and list references. dueDate accepts date text or a date variable through Apple's date text state. Optional position, attachments, and description remain absent when omitted; position then uses Apple's Top default. Returns the native card.

```cherri
addTrelloCard(name: Text, board: AnyContent, list: AnyContent, dueDate?: Text, position?: Text, attachments?: AnyContent, description?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `WFTrelloName` | - |
| `board` | `AnyContent` | Yes | - | `WFTrelloBoard` | - |
| `list` | `AnyContent` | Yes | - | `WFTrelloList` | - |
| `dueDate` | `Text` | No | - | `WFTrelloDueDate` | - |
| `position` | `Text` | No | - | `WFTrelloCardPosition` | Top, Bottom |
| `attachments` | `AnyContent` | No | - | `WFTrelloAttachments` | - |
| `description` | `Text` | No | - | `WFTrelloDescription` | - |

---

### `archiveMailMessages`

**Title:** Archive Mail Messages  
**Apple Identifier:** `com.apple.mail.ArchiveMessageIntent`  
**Returns:** `AnyContent`  

Authors Apple's Archive Message intent for native Mail message references. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
archiveMailMessages(messages: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `messages` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `ArchiveMessageIntent` (Bundle: `com.apple.mail`)

---

### `composeMailDraft`

**Title:** Compose Mail Draft  
**Apple Identifier:** `com.apple.mail.ComposeMessageIntent`  
**Returns:** `AnyContent`  

Authors Apple's Compose Message intent. Its recipients and attachments have native empty-array defaults; omission preserves those defaults. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
composeMailDraft(to?: AnyContent, cc?: AnyContent, bcc?: AnyContent, subject?: Text, body?: Text, account?: AnyContent, attachments?: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `to` | `AnyContent` | No | - | `to` | - |
| `cc` | `AnyContent` | No | - | `cc` | - |
| `bcc` | `AnyContent` | No | - | `bcc` | - |
| `subject` | `Text` | No | - | `subject` | - |
| `body` | `Text` | No | - | `body` | - |
| `account` | `AnyContent` | No | - | `account` | - |
| `attachments` | `List<AnyContent>` | No | - | `attachments` | - |

**App Intent:** `ComposeMessageIntent` (Bundle: `com.apple.mail`)

---

### `createTrelloBoard`

**Title:** Create Trello Board  
**Apple Identifier:** `is.workflow.actions.trello.add.board`  
**Returns:** `AnyContent`  

Creates a Trello board with name and an optional description. Returns the native board for createTrelloList, addTrelloCard, or getTrelloItems. Requires Trello access in Shortcuts.

```cherri
createTrelloBoard(name: Text, description?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `WFTrelloName` | - |
| `description` | `Text` | No | - | `WFTrelloDescription` | - |

---

### `createTrelloList`

**Title:** Create Trello List  
**Apple Identifier:** `is.workflow.actions.trello.add.list`  
**Returns:** `AnyContent`  

Creates a list in a native Trello board reference and returns the list. board accepts a board variable or an earlier board result, not a board name. Omitted position preserves Apple's Top default.

```cherri
createTrelloList(name: Text, board: AnyContent, position?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | Yes | - | `WFTrelloName` | - |
| `board` | `AnyContent` | Yes | - | `WFTrelloBoard` | - |
| `position` | `Text` | No | - | `WFTrelloPosition` | Top, Bottom |

---

### `deleteConversations`

**Title:** Delete Conversations  
**Apple Identifier:** `com.apple.MobileSMS.DeleteConversationIntent`  
```cherri
deleteConversations(entities: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `AnyContent` | Yes | - | `entities` | - |

**App Intent:** `DeleteConversationIntent` (Bundle: `com.apple.MobileSMS`)

---

### `deleteMailDrafts`

**Title:** Delete Mail Drafts  
**Apple Identifier:** `com.apple.mail.DeleteDraftIntent`  

Authors Apple's Delete Draft intent for native draft references. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
deleteMailDrafts(drafts: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `drafts` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteDraftIntent` (Bundle: `com.apple.mail`)

---

### `deleteMailMessages`

**Title:** Delete Mail Messages  
**Apple Identifier:** `com.apple.mail.DeleteMessageIntent`  
**Returns:** `AnyContent`  

Authors Apple's Delete Message intent for native Mail message references. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
deleteMailMessages(messages: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `messages` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteMessageIntent` (Bundle: `com.apple.mail`)

---

### `deleteMessages`

**Title:** Delete Messages  
**Apple Identifier:** `com.apple.MobileSMS.DeleteMessageIntent`  
```cherri
deleteMessages(entities: AnyContent, picker?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `AnyContent` | Yes | - | `entities` | - |
| `picker` | `AnyContent` | No | - | `WFLinkMessagesEntityVariablePickerKey` | - |

**App Intent:** `DeleteMessageIntent` (Bundle: `com.apple.MobileSMS`)

---

### `forwardMailMessage`

**Title:** Forward Mail Message  
**Apple Identifier:** `com.apple.mail.ForwardMessageIntent`  
**Returns:** `AnyContent`  

Authors Apple's Forward Message intent for a native MailMessageEntity reference. Recipients and attachments retain Apple's declared empty defaults. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
forwardMailMessage(message: AnyContent, to?: AnyContent, cc?: AnyContent, bcc?: AnyContent, subject?: Text, body?: Text, account?: AnyContent, attachments?: List<AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `message` | `AnyContent` | Yes | - | `target` | - |
| `to` | `AnyContent` | No | - | `to` | - |
| `cc` | `AnyContent` | No | - | `cc` | - |
| `bcc` | `AnyContent` | No | - | `bcc` | - |
| `subject` | `Text` | No | - | `subject` | - |
| `body` | `Text` | No | - | `body` | - |
| `account` | `AnyContent` | No | - | `account` | - |
| `attachments` | `List<AnyContent>` | No | - | `attachments` | - |

**App Intent:** `ForwardMessageIntent` (Bundle: `com.apple.mail`)

---

### `getDetailsOfTrelloItem`

**Title:** Get Details of Trello Item  
**Apple Identifier:** `is.workflow.actions.properties.trello`  
**Returns:** `AnyContent`  

Gets the selected native property of Trello board, list, or card input. Card Due Date and Card Attachments apply to cards. The output content depends on the selected property; unknown future property names remain available through exact native import.

```cherri
getDetailsOfTrelloItem(item: AnyContent, property: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `item` | `AnyContent` | Yes | - | `WFInput` | - |
| `property` | `Text` | Yes | - | `WFContentItemPropertyName` | Description, URL, Card Due Date, Card Attachments, Name |

---

### `getTrelloItems`

**Title:** Get Trello Items  
**Apple Identifier:** `is.workflow.actions.trello.get`  
**Returns:** `AnyContent`  

Gets native Trello Boards, Lists, or Cards. Omitted itemType preserves Apple's Boards default. board applies to Lists and Cards; list applies to Cards. Inactive or omitted options are preserved without normalization. Results can feed other Trello actions and item details.

```cherri
getTrelloItems(itemType?: Text, board?: AnyContent, list?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `itemType` | `Text` | No | - | `WFTrelloItemType` | Boards, Lists, Cards |
| `board` | `AnyContent` | No | - | `WFTrelloBoard` | - |
| `list` | `AnyContent` | No | - | `WFTrelloList` | - |

---

### `openMessagesInbox`

**Title:** Open Inbox  
**Apple Identifier:** `com.apple.MobileSMS.ChangeFilterModeIntent`  
```cherri
openMessagesInbox(filterMode: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `filterMode` | `Text` | Yes | - | `filterMode` | 1, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 2, 20, 21, 22, 23, 24, 25, 26, 3, 4, 5, 6, 7, 8, 9 |

**App Intent:** `ChangeFilterModeIntent` (Bundle: `com.apple.MobileSMS`)

---

### `postToTumblr`

**Title:** Post to Tumblr  
**Apple Identifier:** `is.workflow.actions.tumblr.post`  
**Returns:** `AnyContent`  

Publishes a native content reference to Tumblr and returns its native URL. Optional fields stay absent; blog and postType are opaque text or native references. Inactive title, source, caption and description fields are retained. Literal composeInApp:true is outside this API's observed macOS contract because that host changes it to false; the exact native import path preserves platform-specific wire. This restriction does not assert iOS invalidity. Requires Tumblr access in Shortcuts.

```cherri
postToTumblr(content: AnyContent, composeInApp?: Bool, blog?: Text, postType?: Text, state?: Text, title?: Text, source?: Text, caption?: Text, tags?: Text, description?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `content` | `AnyContent` | Yes | - | `WFInput` | - |
| `composeInApp` | `Bool` | No | - | `WFComposeInApp` | - |
| `blog` | `Text` | No | - | `WFBlogName` | - |
| `postType` | `Text` | No | - | `WFPostType` | - |
| `state` | `Text` | No | - | `WFPostState` | Post Now, Add to Queue, Save as Draft, Post Privately |
| `title` | `Text` | No | - | `WFPostTitle` | - |
| `source` | `Text` | No | - | `WFPostSource` | - |
| `caption` | `Text` | No | - | `WFPostCaption` | - |
| `tags` | `Text` | No | - | `WFPostTags` | - |
| `description` | `Text` | No | - | `WFPostDescription` | - |

---

### `postToWordPress`

**Title:** Post to WordPress  
**Apple Identifier:** `is.workflow.actions.wordpress.post`  
**Returns:** `AnyContent`  

Creates a WordPress post from a content reference and returns its native URL. Optional fields remain absent when omitted. Account and blog are supplied literal values; postType, format, status, categories, tags and template accept opaque text or native references. advanced and showCustomFields are literal Boolean controls; fields are preserved even when a control is false or absent. customFields accepts a flat literal dictionary of text values. Requires WordPress access in Shortcuts.

```cherri
postToWordPress(content: AnyContent, title?: Text, account?: Text, blog?: Text, postType?: Text, format?: Text, status?: Text, categories?: Text, tags?: Text, advanced?: Bool, allowComments?: Bool, slug?: Text, excerpt?: Text, date?: Text, template?: Text, featuredImage?: AnyContent, showCustomFields?: Bool, customFields?: Map<Text, AnyContent>) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `content` | `AnyContent` | Yes | - | `WFInput` | - |
| `title` | `Text` | No | - | `Title` | - |
| `account` | `Text` | No | - | `WFAccount` | - |
| `blog` | `Text` | No | - | `Blog` | - |
| `postType` | `Text` | No | - | `Type` | - |
| `format` | `Text` | No | - | `Format` | - |
| `status` | `Text` | No | - | `Status` | - |
| `categories` | `Text` | No | - | `Categories` | - |
| `tags` | `Text` | No | - | `Tags` | - |
| `advanced` | `Bool` | No | - | `Advanced` | - |
| `allowComments` | `Bool` | No | - | `AllowComments` | - |
| `slug` | `Text` | No | - | `Slug` | - |
| `excerpt` | `Text` | No | - | `Excerpt` | - |
| `date` | `Text` | No | - | `Date` | - |
| `template` | `Text` | No | - | `Template` | - |
| `featuredImage` | `AnyContent` | No | - | `ThumbnailImage` | - |
| `showCustomFields` | `Bool` | No | - | `ShowCustomFields` | - |
| `customFields` | `Map<Text, AnyContent>` | No | - | `CustomFields` | - |

---

### `replyToMailMessage`

**Title:** Reply to Mail Message  
**Apple Identifier:** `com.apple.mail.ReplyMessageIntent`  
**Returns:** `AnyContent`  

Authors Apple's Reply Message intent for a native MailMessageEntity reference. Omitted replyAll retains Apple's declared default; false remains explicit. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
replyToMailMessage(message: AnyContent, to?: AnyContent, cc?: AnyContent, bcc?: AnyContent, subject?: Text, body?: Text, account?: AnyContent, attachments?: List<AnyContent>, replyAll?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `message` | `AnyContent` | Yes | - | `target` | - |
| `to` | `AnyContent` | No | - | `to` | - |
| `cc` | `AnyContent` | No | - | `cc` | - |
| `bcc` | `AnyContent` | No | - | `bcc` | - |
| `subject` | `Text` | No | - | `subject` | - |
| `body` | `Text` | No | - | `body` | - |
| `account` | `AnyContent` | No | - | `account` | - |
| `attachments` | `List<AnyContent>` | No | - | `attachments` | - |
| `replyAll` | `Bool` | No | - | `isReplyAll` | - |

**App Intent:** `ReplyMessageIntent` (Bundle: `com.apple.mail`)

---

### `saveMailDraft`

**Title:** Save Mail Draft  
**Apple Identifier:** `com.apple.mail.SaveDraftIntent`  
**Returns:** `AnyContent`  

Authors Apple's Save Draft intent from a native DraftMessageEntity reference. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
saveMailDraft(draft: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `draft` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `SaveDraftIntent` (Bundle: `com.apple.mail`)

---

### `searchMessages`

**Title:** Search in Messages  
**Apple Identifier:** `com.apple.MobileSMS.SearchMessagesIntent`  
```cherri
searchMessages(criteria: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `criteria` | `Text` | Yes | - | `criteria` | - |

**App Intent:** `SearchMessagesIntent` (Bundle: `com.apple.MobileSMS`)

---

### `sendMailDraft`

**Title:** Send Mail Draft  
**Apple Identifier:** `com.apple.mail.SendDraftIntent`  

Authors Apple's Send Draft intent. scheduledAt accepts a native date reference through the original text-token date field carrier. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
sendMailDraft(draft: AnyContent, scheduledAt?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `draft` | `AnyContent` | Yes | - | `target` | - |
| `scheduledAt` | `Text` | No | - | `sendLaterDate` | - |

**App Intent:** `SendDraftIntent` (Bundle: `com.apple.mail`)

---

### `sendMailMessage`

**Title:** Send Mail Message  
**Apple Identifier:** `com.apple.mail.SendMail`  

Authors Apple's distinct Send an Email intent. to, cc and bcc require native MailAddresseeEntity references or explicit empty arrays; account uses MailAccountEntity and inReplyTo uses MailMessage. These differ from the draft-composer entity types. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
sendMailMessage(to: List<AnyContent>, cc: List<AnyContent>, bcc: List<AnyContent>, attachments: List<AnyContent>, subject?: Text, body?: Text, account?: AnyContent, inReplyTo?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `to` | `List<AnyContent>` | Yes | - | `to` | - |
| `cc` | `List<AnyContent>` | Yes | - | `cc` | - |
| `bcc` | `List<AnyContent>` | Yes | - | `bcc` | - |
| `attachments` | `List<AnyContent>` | Yes | - | `attachments` | - |
| `subject` | `Text` | No | - | `subject` | - |
| `body` | `Text` | No | - | `body` | - |
| `account` | `AnyContent` | No | - | `account` | - |
| `inReplyTo` | `AnyContent` | No | - | `inReplyTo` | - |

**App Intent:** `SendMail` (Bundle: `com.apple.mail`)

---

### `sendTapback`

**Title:** Send Tapback  
**Apple Identifier:** `com.apple.MobileSMS.SendMessageReactionIntent`  
**Returns:** `AnyContent`  
```cherri
sendTapback(message: AnyContent, reaction: AnyContent, picker?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `message` | `AnyContent` | Yes | - | `message` | - |
| `reaction` | `AnyContent` | Yes | - | `reaction` | - |
| `picker` | `AnyContent` | No | - | `WFLinkMessagesEntityVariablePickerKey` | - |

**App Intent:** `SendMessageReactionIntent` (Bundle: `com.apple.MobileSMS`)

---

### `setConversationRead`

**Title:** Mark as Read  
**Apple Identifier:** `com.apple.MobileSMS.MarkConversationAsUnreadIntent`  
```cherri
setConversationRead(conversation: AnyContent, operation: Text, unreadState?: Bool, open?: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `conversation` | `AnyContent` | Yes | - | `conversation` | - |
| `operation` | `Text` | Yes | - | `operation` | mark, toggle |
| `unreadState` | `Bool` | No | - | `unreadState` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `MarkConversationAsUnreadIntent` (Bundle: `com.apple.MobileSMS`)

---

### `setMailMessageRead`

**Title:** Set Mail Message Read  
**Apple Identifier:** `com.apple.mail.SetMailMessageIsRead`  

Authors Apple's Mark Email Read intent for a native MailMessage reference and an explicit Boolean or native Boolean reference. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
setMailMessageRead(message: AnyContent, read: Bool)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `message` | `AnyContent` | Yes | - | `message` | - |
| `read` | `Bool` | Yes | - | `read` | - |

**App Intent:** `SetMailMessageIsRead` (Bundle: `com.apple.mail`)

---

### `shareWithApps`

**Title:** Share with Apps  
**Apple Identifier:** `is.workflow.actions.runextension`  
**Returns:** `AnyContent`  

Shares a native content reference using another app's extension. Optional appID is an opaque literal bundle identifier supplied by the author; omission stays absent. The native host may enrich the app descriptor with its own name and team. Rich or reference-valued app descriptors retain exact native import fallback. Requires user interaction and a compatible installed sharing extension.

```cherri
shareWithApps(content: AnyContent, appID?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `content` | `AnyContent` | Yes | - | `WFInput` | - |
| `appID` | `Text` | No | - | `WFApp` | - |

---

### `undoSendMail`

**Title:** Undo Send Mail  
**Apple Identifier:** `com.apple.mail.UndoSendMessageIntent`  

Requests Mail to undo sending its current eligible message.

```cherri
undoSendMail()
```

**App Intent:** `UndoSendMessageIntent` (Bundle: `com.apple.mail`)

---

### `unsubscribeMailMessages`

**Title:** Unsubscribe Mail Messages  
**Apple Identifier:** `com.apple.mail.UnsubscribeMessageIntent`  

Authors Apple's Unsubscribe Message intent for native MailMessageEntity references. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
unsubscribeMailMessages(messages: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `messages` | `List<AnyContent>` | Yes | - | `messages` | - |

**App Intent:** `UnsubscribeMessageIntent` (Bundle: `com.apple.mail`)

---

### `updateMailMessages`

**Title:** Update Mail Messages  
**Apple Identifier:** `com.apple.mail.UpdateMessageIntent`  
**Returns:** `AnyContent`  

Authors Apple's Update Message intent with independent read, flag, junk, native flag-color and mailbox fields. Inactive fields and explicit false values are preserved. Optional arguments stay absent. Composer recipient literals are supplied through the original emailAddress action output. Entity literals are not synthesized. Requires the Mail app and suitable native inputs at runtime; compilation does not execute or send anything. Parameter-state qualification is documented separately from provider execution.

```cherri
updateMailMessages(messages: List<AnyContent>, read?: Bool, flagged?: Bool, junk?: Bool, flagColor?: Text, mailbox?: AnyContent) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `messages` | `List<AnyContent>` | Yes | - | `target` | - |
| `read` | `Bool` | No | - | `isRead` | - |
| `flagged` | `Bool` | No | - | `isFlagged` | - |
| `junk` | `Bool` | No | - | `isJunk` | - |
| `flagColor` | `Text` | No | - | `flagColor` | red, orange, yellow, green, blue, purple, gray, defaultColor |
| `mailbox` | `AnyContent` | No | - | `mailbox` | - |

**App Intent:** `UpdateMessageIntent` (Bundle: `com.apple.mail`)

---

### `uploadToImgur`

**Title:** Upload to Imgur  
**Apple Identifier:** `is.workflow.actions.imgur.upload`  
**Returns:** `AnyContent`  

Uploads images to Imgur and returns their URLs. directLink applies to individual images; albumLayout and albumPrivacy apply when createAlbum is true. Omitted options stay absent, preserving Apple's defaults (anonymous on, album off, Blog layout and Hidden privacy). Requires Imgur and network access in Shortcuts.

```cherri
uploadToImgur(images: AnyContent, anonymous?: Bool, directLink?: Bool, createAlbum?: Bool, albumLayout?: Text, albumPrivacy?: Text, title?: Text, description?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `images` | `AnyContent` | Yes | - | `WFInput` | - |
| `anonymous` | `Bool` | No | - | `WFImgurAnonymous` | - |
| `directLink` | `Bool` | No | - | `WFImgurDirectLink` | - |
| `createAlbum` | `Bool` | No | - | `WFImgurAlbum` | - |
| `albumLayout` | `Text` | No | - | `WFImgurAlbumLayout` | Blog, Grid, Horizontal, Vertical |
| `albumPrivacy` | `Text` | No | - | `WFImgurAlbumPrivacy` | Public, Hidden, Secret |
| `title` | `Text` | No | - | `WFImgurTitle` | - |
| `description` | `Text` | No | - | `WFImgurDescription` | - |

---

## Module: Shortcuts

### `createShortcutLink`

**Title:** Create Shortcut Link  
**Apple Identifier:** `com.apple.shortcuts.CreateShortcutiCloudLinkAction`  
```cherri
createShortcutLink(shortcut: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `shortcut` | `AnyContent` | Yes | - | `shortcut` | - |

**App Intent:** `CreateShortcutiCloudLinkAction` (Bundle: `com.apple.shortcuts`)

---

### `createShortcutsFolder`

**Title:** Create Shortcuts Folder  
**Apple Identifier:** `com.apple.shortcuts.CreateFolderAction`  
**Returns:** `AnyContent`  

Creates a folder in Shortcuts.

```cherri
createShortcutsFolder(name?: Text, open?: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `open` | `Bool` | No | - | `OpenWhenRun` | - |

**App Intent:** `CreateFolderAction` (Bundle: `com.apple.shortcuts`)

---

### `makeShortcut`

**Title:** Make Shortcut  
**Apple Identifier:** `com.apple.shortcuts.CreateWorkflowAction`  

Creates a shortcut. The name may be omitted to use the native prompt.

```cherri
makeShortcut(name?: Text, open?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `open` | `Bool` | No | `true` | `OpenWhenRun` | - |

**App Intent:** `CreateWorkflowAction` (Bundle: `com.apple.shortcuts`)

---

### `openShortcut`

**Title:** Open Shortcut  
**Apple Identifier:** `com.apple.shortcuts.OpenWorkflowAction`  

Open a shortcut in the Shortcuts app.

```cherri
openShortcut(shortcutName: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `shortcutName` | `Text` | Yes | - | `` | - |

**App Intent:** `OpenWorkflowAction` (Bundle: `com.apple.shortcuts`)

---

### `run`

**Title:** Run Shortcut  
**Apple Identifier:** `is.workflow.actions.runworkflow`  

Run a shortcut from this shortcut, with optional input.

```cherri
run(shortcutName: Text, input?: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `shortcutName` | `Text` | Yes | - | `WFWorkflowName` | - |
| `input` | `AnyContent` | No | - | `WFInput` | - |

---

### `runSelf`

**Title:** Run Self  
**Apple Identifier:** `is.workflow.actions.runworkflow`  

Run the current Shortcut with optional output.

```cherri
runSelf(output: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `output` | `AnyContent` | Yes | - | `WFInput` | - |

---

## Module: Text

### `containsText`

**Title:** Contains Text  
**Apple Identifier:** `is.workflow.actions.text.match`  

Uses Match Text to check if text is within subject.

```cherri
containsText(subject: Text, text: Text, caseSensitive?: Bool = true)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `subject` | `Text` | Yes | - | `text` | - |
| `text` | `Text` | Yes | - | `WFMatchTextPattern` | - |
| `caseSensitive` | `Bool` | No | `true` | `WFMatchTextCaseSensitive` | - |

---

### `joinText`

**Title:** Join Text  
**Apple Identifier:** `is.workflow.actions.text.combine`  
**Returns:** `Text`  

Join text by a combiner.

```cherri
joinText(text: AnyContent, glue?: Text = "\n") -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `AnyContent` | Yes | - | `text` | - |
| `glue` | `Text` | No | `
` | `` | - |

---

### `splitText`

**Title:** Split Text  
**Apple Identifier:** `is.workflow.actions.text.split`  
**Returns:** `List<AnyContent>`  

Split text by a separator.

```cherri
splitText(text: Text, separator?: Text = "\n") -> List<AnyContent>
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `text` | `Text` | Yes | - | `text` | - |
| `separator` | `Text` | No | `
` | `` | - |

---

### `transcribeText`

**Title:** Transcribe Audio  
**Apple Identifier:** `com.apple.ShortcutsActions.TranscribeAudioAction`  
**Returns:** `Text`  

Transcribes text from the provided audio.

```cherri
transcribeText(audio: AnyContent) -> Text
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `audio` | `AnyContent` | Yes | - | `audioFile` | - |

**App Intent:** `TranscribeAudioAction` (Bundle: `com.apple.ShortcutsActions`)

---

## Module: Web

### `addSafariBookmark`

**Title:** Add Safari Bookmark  
**Apple Identifier:** `com.apple.Safari.CreateNewBookmark`  

Authors the native Safari Add Safari Bookmark. Its original metadata declares no output value. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
addSafariBookmark(name?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |

**App Intent:** `CreateNewBookmark` (Bundle: `com.apple.Safari`)

---

### `addToInstapaper`

**Title:** Add to Instapaper  
**Apple Identifier:** `is.workflow.actions.instapaper.add`  
**Returns:** `AnyContent`  

Saves URL text or native URL text references to Instapaper and preserves the native input passthrough. Optional folder stays absent when omitted. Folder values are supplied, not discovered or normalized by the compiler. Requires Instapaper access in Shortcuts.

```cherri
addToInstapaper(url: Text, folder?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFInputURL` | - |
| `folder` | `Text` | No | - | `WFInstapaperFolder` | - |

---

### `addToReadingList`

**Title:** Add to Reading List  
**Apple Identifier:** `is.workflow.actions.readinglist`  

Add a link to the reading list.

```cherri
addToReadingList(url: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `` | - |

---

### `bookmarkSafariTab`

**Title:** Bookmark Safari Tab  
**Apple Identifier:** `com.apple.Safari.BookmarkTabIntent`  
**Returns:** `AnyContent`  

Authors the native Safari Bookmark Safari Tab. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
bookmarkSafariTab(tab: AnyContent, name?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `tab` | `AnyContent` | Yes | - | `tab` | - |
| `name` | `Text` | No | - | `name` | - |

**App Intent:** `BookmarkTabIntent` (Bundle: `com.apple.Safari`)

---

### `bookmarkSafariURL`

**Title:** Bookmark Safari URL  
**Apple Identifier:** `com.apple.Safari.BookmarkURLIntent`  
**Returns:** `AnyContent`  

Authors the native Safari Bookmark Safari URL. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
bookmarkSafariURL(url: Text, name?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `url` | - |
| `name` | `Text` | No | - | `name` | - |

**App Intent:** `BookmarkURLIntent` (Bundle: `com.apple.Safari`)

---

### `closeSafariTab`

**Title:** Close Safari Tab  
**Apple Identifier:** `com.apple.Safari.CloseTab`  

Authors the native Safari Close Safari Tab. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
closeSafariTab(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `CloseTab` (Bundle: `com.apple.Safari`)

---

### `closeSafariView`

**Title:** Close Safari View  
**Apple Identifier:** `com.apple.Safari.CloseView`  

Authors the native Safari Close Safari View. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
closeSafariView(target: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `Text` | Yes | - | `target` | bookmarks, history, readingList, sharedWithYou, sidebar, startPage, tabOverview, localTabGroup, privateTabGroup |

**App Intent:** `CloseView` (Bundle: `com.apple.Safari`)

---

### `closeSafariWindows`

**Title:** Close Safari Windows  
**Apple Identifier:** `com.apple.Safari.CloseWindowsIntent`  

Authors the native Safari Close Safari Windows. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
closeSafariWindows(target: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `List<AnyContent>` | Yes | - | `target` | - |

**App Intent:** `CloseWindowsIntent` (Bundle: `com.apple.Safari`)

---

### `createSafariReadingListItem`

**Title:** Create Safari Reading List Item  
**Apple Identifier:** `com.apple.Safari.CreateReadingListItem`  
**Returns:** `AnyContent`  

Authors the native Safari Create Safari Reading List Item. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
createSafariReadingListItem(name?: Text, title?: Text, url: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `name` | `Text` | No | - | `name` | - |
| `title` | `Text` | No | - | `title` | - |
| `url` | `Text` | Yes | - | `url` | - |

**App Intent:** `CreateReadingListItem` (Bundle: `com.apple.Safari`)

---

### `createSafariTab`

**Title:** Create Safari Tab  
**Apple Identifier:** `com.apple.Safari.CreateNewTab`  
**Returns:** `AnyContent`  

Authors the native Safari Create Safari Tab. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
createSafariTab() -> AnyContent
```

**App Intent:** `CreateNewTab` (Bundle: `com.apple.Safari`)

---

### `createSafariTabGroup`

**Title:** Create Safari Tab Group  
**Apple Identifier:** `com.apple.Safari.CreateNewTabGroup`  
**Returns:** `AnyContent`  

Authors the native Safari Create Safari Tab Group. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
createSafariTabGroup(contents?: List<AnyContent>, name?: Text) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `contents` | `List<AnyContent>` | No | - | `contents` | - |
| `name` | `Text` | No | - | `name` | - |

**App Intent:** `CreateNewTabGroup` (Bundle: `com.apple.Safari`)

---

### `createSafariWindow`

**Title:** Create Safari Window  
**Apple Identifier:** `com.apple.Safari.CreateNewWindow`  
**Returns:** `AnyContent`  

Authors the native Safari Create Safari Window. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
createSafariWindow(isPrivate: Bool) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `isPrivate` | `Bool` | Yes | - | `isPrivate` | - |

**App Intent:** `CreateNewWindow` (Bundle: `com.apple.Safari`)

---

### `deleteSafariBookmarks`

**Title:** Delete Safari Bookmarks  
**Apple Identifier:** `com.apple.Safari.DeleteBookmarks`  

Authors the native Safari Delete Safari Bookmarks. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
deleteSafariBookmarks(entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteBookmarks` (Bundle: `com.apple.Safari`)

---

### `deleteSafariTabGroups`

**Title:** Delete Safari Tab Groups  
**Apple Identifier:** `com.apple.Safari.DeleteTabGroups`  

Authors the native Safari Delete Safari Tab Groups. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
deleteSafariTabGroups(entities: List<AnyContent>)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |

**App Intent:** `DeleteTabGroups` (Bundle: `com.apple.Safari`)

---

### `findInSafariPage`

**Title:** Find in Safari Page  
**Apple Identifier:** `com.apple.Safari.FindOnPage`  

Authors the native Safari Find in Safari Page. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
findInSafariPage(searchPhrase: Text, tab: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `searchPhrase` | `Text` | Yes | - | `searchPhrase` | - |
| `tab` | `AnyContent` | Yes | - | `tab` | - |

**App Intent:** `FindOnPage` (Bundle: `com.apple.Safari`)

---

### `getInstapaperBookmarks`

**Title:** Get Instapaper Bookmarks  
**Apple Identifier:** `is.workflow.actions.instapaper.get`  
**Returns:** `AnyContent`  

Gets native bookmark URLs from Instapaper. Optional folder and count stay absent when omitted. Folder values are supplied by the author or a native reference; no provider choices are invented. Requires Instapaper access in Shortcuts.

```cherri
getInstapaperBookmarks(folder?: Text, count?: Number) -> AnyContent
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `folder` | `Text` | No | - | `WFInstapaperFolder` | - |
| `count` | `Number` | No | - | `WFBookmarkCount` | - |

---

### `loadURLInSafariTab`

**Title:** Load URL in Safari Tab  
**Apple Identifier:** `com.apple.Safari.LoadURLInTab`  

Authors the native Safari Load URL in Safari Tab. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
loadURLInSafariTab(url: Text, tab: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `url` | - |
| `tab` | `AnyContent` | Yes | - | `tab` | - |

**App Intent:** `LoadURLInTab` (Bundle: `com.apple.Safari`)

---

### `moveSafariTabsToGroup`

**Title:** Move Safari Tabs to Group  
**Apple Identifier:** `com.apple.Safari.MoveTabsToTabGroup`  

Authors the native Safari Move Safari Tabs to Group. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
moveSafariTabsToGroup(entities: List<AnyContent>, container: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |
| `container` | `AnyContent` | Yes | - | `container` | - |

**App Intent:** `MoveTabsToTabGroup` (Bundle: `com.apple.Safari`)

---

### `moveSafariTabsToWindow`

**Title:** Move Safari Tabs to Window  
**Apple Identifier:** `com.apple.Safari.MoveTabsToWindowIntent`  

Authors the native Safari Move Safari Tabs to Window. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
moveSafariTabsToWindow(entities: List<AnyContent>, container: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `entities` | `List<AnyContent>` | Yes | - | `entities` | - |
| `container` | `AnyContent` | Yes | - | `container` | - |

**App Intent:** `MoveTabsToWindowIntent` (Bundle: `com.apple.Safari`)

---

### `openCustomXCallbackURL`

**Title:** Open Custom X-Callback URL  
**Apple Identifier:** `is.workflow.actions.openxcallbackurl`  
```cherri
openCustomXCallbackURL(url: Text, successKey?: Text, cancelKey?: Text, errorKey?: Text, successURL?: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `WFXCallbackURL` | - |
| `successKey` | `Text` | No | - | `WFXCallbackCustomSuccessKey` | - |
| `cancelKey` | `Text` | No | - | `WFXCallbackCustomCancelKey` | - |
| `errorKey` | `Text` | No | - | `WFXCallbackCustomErrorKey` | - |
| `successURL` | `Text` | No | - | `WFXCallbackCustomSuccessURL` | - |

---

### `openSafariBookmark`

**Title:** Open Safari Bookmark  
**Apple Identifier:** `com.apple.Safari.OpenBookmark`  

Authors the native Safari Open Safari Bookmark. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
openSafariBookmark(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenBookmark` (Bundle: `com.apple.Safari`)

---

### `openSafariReadingListItem`

**Title:** Open Safari Reading List Item  
**Apple Identifier:** `com.apple.Safari.OpenReadingListItem`  

Authors the native Safari Open Safari Reading List Item. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
openSafariReadingListItem(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenReadingListItem` (Bundle: `com.apple.Safari`)

---

### `openSafariTab`

**Title:** Open Safari Tab  
**Apple Identifier:** `com.apple.Safari.OpenTab`  

Authors the native Safari Open Safari Tab. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
openSafariTab(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenTab` (Bundle: `com.apple.Safari`)

---

### `openSafariTabGroup`

**Title:** Open Safari Tab Group  
**Apple Identifier:** `com.apple.Safari.OpenTabGroup`  

Authors the native Safari Open Safari Tab Group. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
openSafariTabGroup(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `OpenTabGroup` (Bundle: `com.apple.Safari`)

---

### `openSafariView`

**Title:** Open Safari View  
**Apple Identifier:** `com.apple.Safari.OpenView`  

Authors the native Safari Open Safari View. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
openSafariView(target: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `Text` | Yes | - | `target` | bookmarks, history, readingList, sharedWithYou, sidebar, startPage, tabOverview, localTabGroup, privateTabGroup |

**App Intent:** `OpenView` (Bundle: `com.apple.Safari`)

---

### `searchSafariTabs`

**Title:** Search Safari Tabs  
**Apple Identifier:** `com.apple.Safari.SearchTabs`  

Authors the native Safari Search Safari Tabs. This opens the native tab-search interface; it does not return a tab-query result. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
searchSafariTabs(criteria: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `criteria` | `Text` | Yes | - | `criteria` | - |

**App Intent:** `SearchTabs` (Bundle: `com.apple.Safari`)

---

### `searchSafariWebsite`

**Title:** Search Safari Website  
**Apple Identifier:** `com.apple.Safari.QuickWebsiteSearchIntent`  

Authors the native Safari Search Safari Website. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
searchSafariWebsite(term: Text, website: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `term` | `Text` | Yes | - | `term` | - |
| `website` | `AnyContent` | Yes | - | `website` | - |

**App Intent:** `QuickWebsiteSearchIntent` (Bundle: `com.apple.Safari`)

---

### `showSafariWindow`

**Title:** Show Safari Window  
**Apple Identifier:** `com.apple.Safari.ShowWindowIntent`  

Authors the native Safari Show Safari Window. Native entities and arrays use supplied references. Omitted optional values retain native defaults. Compilation does not launch Safari, inspect browser data or execute this action. Native parameter-state qualification is separate from runtime entity compatibility. OpenWhenRun remains available through exact native import.

```cherri
showSafariWindow(target: AnyContent)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `target` | `AnyContent` | Yes | - | `target` | - |

**App Intent:** `ShowWindowIntent` (Bundle: `com.apple.Safari`)

---

### `url`

**Title:** URL  
**Apple Identifier:** `is.workflow.actions.url`  

Create a URL value.

```cherri
url(url: Text)
```

| Parameter | Type | Required | Default | Wire Key | Choices |
|-----------|------|----------|---------|----------|---------|
| `url` | `Text` | Yes | - | `` | - |

---

## Compiler macros

**Compiler Macro Fingerprint:** `3fad0d0043c6a91e57d440e1dae4f9a2419701a99ff0aad6b6a632c6b766509b`

**Compiler Macros:** 17

These compiler expansions are listed separately from the native Apple catalog. Signatures below describe V2 named arguments; Legacy uses its existing positional forms. Each scoped construct describes its supported dialects and body result below. A metadata entry does not certify Apple runtime behavior.

Build profile `--build-profile=debug|release` defaults to debug. Release removes explicitly diagnostic expansions, preserves body effects and semantic guards, and rejects consumed diagnostic outputs.

Square brackets around a scoped body mark an optional body; omit the brackets when writing source. Block input names such as `input1` are examples; their ordered types come from the shared block signature.

### `cache`

Scoped block with no block parameters. Its value body uses lazy iOS27 Stored Content persistence. Existing v1 scalar/Date and v2 structural archives retain their exact type/scope/TTL identities. V2 admits source-proven recursive Map<Text,T>/List<T>, Optional<T> and JsonNull with Text/Number/Bool/JsonNull leaves. Optional presence is independent from false, zero and empty values, including typed None; private cells are granted by source types, not marker-looking user Maps. Persistent type identity follows declared source contracts and captured aliases, independently of path-local presence narrowing. Native List cells and inline Dictionary arrays retain distinct recursive layouts and complete reconstruction checks. Legacy admits scalar/Date plus homogeneous immutable literal containers with fully inferred leaves, but cannot manufacture Optional/native-cell provenance from coarse array/dictionary types. Legacy also consumes source-owned paginateSelect results through their authenticated typed carrier; coarse container types alone grant no selector layout. File, Date collection leaves, untyped None, unions, Record and unknown native values remain explicit boundaries. Path-free nonempty Unicode Map keys, captured input, once-only lazy body, ttl0 bypass, post-body expiry, privacy, rollback and policy misses are preserved. Unsupported runtime keys/leaves skip persistence and return the body value. Date retains exact epoch-offset reconstruction guards. Native parser/conversion/storage errors, atomic compare-and-set and native/iPad acceptance remain outside this source implementation.

```cherri
cache(key: Text, ttl: Number, global?: Bool, sensitive?: Bool, allowSensitive?: Bool) { <#body#> } -> AnyContent
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `key` | `Text` | false | true | - |
| `ttl` | `Number` | false | true | - |
| `global` | `Bool` | true | true | - |
| `sensitive` | `Bool` | true | true | - |
| `allowSensitive` | `Bool` | true | true | - |

### `debugAssert`

Stop the Shortcut with a message when the condition is false.

```cherri
debugAssert(condition: bool, message?: text = "Assertion failed")
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `condition` | `bool` | false | false | - |
| `message` | `text` | true | false | Assertion failed |

### `debugClearLogs`

Reset the execution-local debug log to an empty value.

```cherri
debugClearLogs()
```

### `debugExport`

Return one local JSON or text artifact without saving, sharing or uploading. Payloads stay fully redacted by default. Explicit redactSensitive:false exports Text, native Number display text, ISO 8601 Dates and bounded Dictionary field diagnostics. Native item rows never guess source Bool, null or List boundaries. When analyzed Bool or flat homogeneous List log events are present, a separate sourceEvents section carries compiler-bound source contracts and checked append ranges, including empty events. Unproven Optional presence, private null/nested cells and heterogeneous list layouts remain unsupported. Nonempty literal redactKeys opts into structural field filtering, including credential and URL/query keys; with redactSensitive:true Text and all non-Dictionary top-level payloads stay redacted. Empty keys do not widen default disclosure. Unsupported native or nested values have explicit statuses. Dates/labels remain separately opt-in. Native File-class acceptance is separate.

```cherri
debugExport(format?: Text = "json", includeDates?: Bool = false, includeTypes?: Bool = true, redactSensitive?: Bool = true, includeLabels?: Bool = false, redactKeys?: List<Text>) -> File
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `format` | `Text` | true | true | json |
| `includeDates` | `Bool` | true | true | false |
| `includeTypes` | `Bool` | true | true | true |
| `redactSensitive` | `Bool` | true | true | true |
| `includeLabels` | `Bool` | true | true | false |
| `redactKeys` | `List<Text>` | true | true | - |

### `debugExportTrace`

Combine the execution-local QA trace buffer into a deterministic JSON envelope for QA inspection or callback export without mutating __cherri_debug_log.

```cherri
debugExportTrace(runId?: text = "cherri-qa-run") -> text
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `runId` | `text` | true | false | cherri-qa-run |

### `debugFinish`

Preview native objects with optional Creation Date names or display text with showLogsAsText.

```cherri
debugFinish(withDates?: bool = false, showLogsAsText?: bool = false)
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `withDates` | `bool` | true | false | false |
| `showLogsAsText` | `bool` | true | false | false |

### `debugLog`

Append previous native output without coercion. Optional withDates captures original Creation Date at source; showLogs previews native objects (with Set Name by Creation Date when enabled); showLogsAsText opts into Combine Text or dated text rows. A literal label stores separate scalar metadata and names preview copies; raw objects stay unchanged.

```cherri
debugLog(withDates?: bool = false, showLogs?: bool = false, showLogsAsText?: bool = false, label?: text) -> text
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `withDates` | `bool` | true | false | false |
| `showLogs` | `bool` | true | false | false |
| `showLogsAsText` | `bool` | true | false | false |
| `label` | `text` | true | false | - |

### `debugLogPrevious`

Alias for debugLog with optional withDates/showLogs/showLogsAsText and a literal per-entry label.

```cherri
debugLogPrevious(withDates?: bool = false, showLogs?: bool = false, showLogsAsText?: bool = false, label?: text) -> text
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `withDates` | `bool` | true | false | false |
| `showLogs` | `bool` | true | false | false |
| `showLogsAsText` | `bool` | true | false | false |
| `label` | `text` | true | false | - |

### `debugShowLogs`

Preview native objects, naming items by Creation Date when enabled; use showLogsAsText for text formatting.

```cherri
debugShowLogs(withDates?: bool = false, showLogsAsText?: bool = false)
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `withDates` | `bool` | true | false | false |
| `showLogsAsText` | `bool` | true | false | false |

### `debugStartTimer`

Remember the current time under a compile-time label.

```cherri
debugStartTimer(label: text)
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `label` | `text` | false | false | - |

### `debugStopTimer`

Measure elapsed seconds and append the result to the execution-local log.

```cherri
debugStopTimer(label: text) -> number
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `label` | `text` | false | false | - |

### `debugTrace`

Append current time followed by a value to the execution-local debug log.

```cherri
debugTrace(value: text) -> text
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `value` | `text` | false | false | - |

### `debugTraceEvent`

Append a structured JSONL trace record (stage, label, step sequence, and CurrentDate timestamp) to the execution-local QA trace buffer without mutating __cherri_debug_log.

```cherri
debugTraceEvent(stage: text, label?: text = "") -> text
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `stage` | `text` | false | false | - |
| `label` | `text` | true | false | "" |

### `measure`

Legacy and V2 scoped block with no block parameters. Evaluate the body exactly once in Debug and Release. A value body returns its original typed value; a Void body has no result and cannot be bound or consumed. The signature below illustrates the value form. Debug records elapsed seconds; Release preserves body effects without timer actions. A workflow-stopping action can prevent the final timer action from running; this is not a finally or cancellation guarantee. Runtime timing accuracy remains platform-dependent.

```cherri
measure(label: text) { <#body#> } -> AnyContent
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `label` | `text` | false | true | - |

### `paginate`

Traverse native Dictionary page bodies with ordered Dictionary items and a body next marker. Default URL mode accepts same-origin absolute URLs or simple sibling filenames. Optional cursor/page/offset modes use a fixed authored URL and replace one configured query value; cursor Text is encoded and roundtrip-checked, numeric next markers are exact bounded integers. Query byte order and unrelated query values remain unchanged. Exact marker and resolved-URL hash cycles, absent/empty next and literal caps stop traversal; either zero cap emits no GET. Optional headers use the native HTTP Dictionary codec with runtime leaf values. An optional { page in ... } body receives the immutable native page Dictionary once per validated page, preserves lexical captured writes and must be Void; either zero cap skips it. Optional itemKey selects a required Dictionary field and itemType determines List<Dictionary>, List<Text>, List<Number> or List<Bool> with native singleton/type guards. Values keep their original native reference. Number and Boolean modes fail before any GET when native Boolean and Number witnesses are indistinguishable. Empty/absent values and standalone nested Lists are not declared lossless result shapes. Link parsing, HTTP status verification, retry and transport timeout remain separate contracts. Native runtime acceptance remains required.

```cherri
paginate(startURL: Text, itemsKey?: Text = "items", nextKey?: Text = "next", maxPages?: Number = 20, maxItems?: Number = 1000, headers?: Map<Text, AnyContent>, mode?: Text = "url", queryKey?: Text, itemKey?: Text, itemType?: Text = "dictionary") [{ input1: Map<Text, AnyContent> in <#body#> }] -> List<Map<Text, AnyContent>>
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `startURL` | `Text` | false | true | - |
| `itemsKey` | `Text` | true | true | items |
| `nextKey` | `Text` | true | true | next |
| `maxPages` | `Number` | true | true | 20 |
| `maxItems` | `Number` | true | true | 1000 |
| `headers` | `Map<Text, AnyContent>` | true | true | - |
| `mode` | `Text` | true | true | url |
| `queryKey` | `Text` | true | true | - |
| `itemKey` | `Text` | true | true | - |
| `itemType` | `Text` | true | true | dictionary |

### `paginateSelect`

Legacy and V2 scoped block with one immutable validated item parameter and a required { item in ... yield value } selector. Reuse the original bounded GET traversal, input guards and four traversal modes; either zero cap emits no GET and evaluates no selector. Each admitted item evaluates the selector exactly once and retains one logical result, including None, false, zero, empty Text and nested empty Lists. The result is List<T>, with T inferred from the authored selector; compiler-owned value cells preserve presence and recursive layout without changing logical element types. Authored nested loops retain their effects and parameter shadowing; a selector cannot return from its enclosing invocation or escape its parameter. Supported List consumers and cache codecs must retain the actual source-owned layout; ambiguous mixed layouts do not acquire a codec through an annotation. Arbitrary native, File and escaping-closure conversion require a separate contract. The optional Void page callback belongs to paginate and is unchanged. Link parsing, HTTP status verification, retry and transport timeout remain separate contracts. Native runtime acceptance remains required.

```cherri
paginateSelect(startURL: Text, itemsKey?: Text = "items", nextKey?: Text = "next", maxPages?: Number = 20, maxItems?: Number = 1000, headers?: Map<Text, AnyContent>, mode?: Text = "url", queryKey?: Text, itemKey?: Text, itemType?: Text = "dictionary") { input1: Map<Text, AnyContent> in <#body#> } -> List<Unknown>
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `startURL` | `Text` | false | true | - |
| `itemsKey` | `Text` | true | true | items |
| `nextKey` | `Text` | true | true | next |
| `maxPages` | `Number` | true | true | 20 |
| `maxItems` | `Number` | true | true | 1000 |
| `headers` | `Map<Text, AnyContent>` | true | true | - |
| `mode` | `Text` | true | true | url |
| `queryKey` | `Text` | true | true | - |
| `itemKey` | `Text` | true | true | - |
| `itemType` | `Text` | true | true | dictionary |

### `require`

Require a source-proved Boolean condition, or validate text, number or dictionary native content and optional nonempty character/key/item count, then return the original value. Type and nonEmpty are compile-time literals.

```cherri
require(value: AnyContent, type?: Text, nonEmpty?: Bool, message?: Text) -> AnyContent
```

| Parameter | Type | Optional | Literal required | Default |
|---|---|---|---|---|
| `value` | `AnyContent` | false | false | - |
| `type` | `Text` | true | true | - |
| `nonEmpty` | `Bool` | true | true | - |
| `message` | `Text` | true | false | - |

