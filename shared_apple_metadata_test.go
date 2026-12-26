package main

import (
	"encoding/base64"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"howett.net/plist"
)

// Expected identifiers and keys come from macos-27/{builtin-actions,toolkit-registry,
// parameter-encodings,app-provided-actions}.json, independently of either compiler.
var apple27Actions = []struct{ source, identifier, keys, values string }{
	{`recognizeMusic(false, true)`, "com.apple.musicrecognition.RecognizeMusicIntent", "WFShazamMediaActionShowWhenRun WFShazamMediaActionErrorIfNotRecognized", ""},
	{`showNewsToday(false)`, "com.apple.news.TodayIntent", "ShowWhenRun", ""},
	{`showNewsTopic(ShortcutInput, false)`, "com.apple.news.TagIntent", "tag ShowWhenRun", ""},
	{`showNotesFolder(ShortcutInput, true)`, "com.apple.Notes.ICNotesFolderIntent", "folder ShowWhenRun", ""},
	{`showWeather(ShortcutInput, false)`, "com.apple.weather.WeatherIntent", "location ShowWhenRun", ""},
	{`setBackgroundSoundsTimer("duration", ShortcutInput, nil, true, false)`, "com.apple.UniversalAccess.UASettingsShortcuts.UASetBackgroundSoundsTimerIntent", "interval duration always ShowWhenRun", "interval=duration"},
	{`endWorkout()`, "is.workflow.actions.workout.end", "IntentAppDefinition", ""},
	{`addReminder("Demo", true, nil, "When I Leave")`, "is.workflow.actions.addnewreminder", "WFCalendarItemTitle WFAlertEnabled WFAlertCondition", "WFAlertEnabled=Alert|WFAlertCondition=When I Leave"},
	{`calculate("x^y", 2, 3)`, "is.workflow.actions.math", "WFInput WFScientificMathOperation WFScientificMathOperand WFMathOperation WFMathOperand", "WFScientificMathOperation=x^y"},
	{`ceil(1, "Tens Place")`, "is.workflow.actions.round", "WFInput WFRoundTo WFRoundMode", "WFRoundTo=Tens Place"},
	{`floor(1, "Hundreds Place")`, "is.workflow.actions.round", "WFInput WFRoundTo WFRoundMode", "WFRoundTo=Hundreds Place"},
	{`round(1, "Ones Place")`, "is.workflow.actions.round", "WFInput WFRoundTo WFRoundMode", "WFRoundTo=Ones Place"},
	{`convertImage(ShortcutInput, "Match Input")`, "is.workflow.actions.image.convert", "WFInput WFImageFormat", "WFImageFormat=Match Input"},
	{`measurement("2", "Electric Resistance", "ohm")`, "is.workflow.actions.measurement.create", "WFMeasurementUnitType WFMeasurementUnit", "WFMeasurementUnitType=Electric Resistance"},
	{`convertMeasurement(ShortcutInput, "Electric Resistance", "ohm")`, "is.workflow.actions.measurement.convert", "WFInput WFMeasurementUnitType WFMeasurementUnit", "WFMeasurementUnitType=Electric Resistance"},
	{`encodeVideo(ShortcutInput, "1280x720", "Custom", false, 3)`, "is.workflow.actions.encodemedia", "WFMedia WFMediaSize WFMediaSpeed WFMediaPreserveTransparency WFMediaCustomSpeed", "WFMediaSpeed=Custom|WFMediaCustomSpeed=3"},
	{`fileSize("32", "KB")`, "is.workflow.actions.format.filesize", "WFFileSize WFFileSizeFormat WFFileSizeIncludeUnits", "WFFileSizeFormat=KB"},
	{`getDeviceDetail("System Build Number")`, "is.workflow.actions.getdevicedetails", "WFDeviceDetail", "WFDeviceDetail=System Build Number"},
	{`getEthernetDetail("Interface Name")`, "is.workflow.actions.getwifi", "WFNetworkDetailsNetwork WFEthernetDetail", "WFEthernetDetail=Interface Name"},
	{`getEventDetail(ShortcutInput, "Canceled")`, "is.workflow.actions.properties.calendarevents", "WFInput WFContentItemPropertyName", "WFContentItemPropertyName=Canceled"},
	{`getLocationDetail(ShortcutInput, "Country")`, "is.workflow.actions.properties.locations", "WFInput WFContentItemPropertyName", "WFContentItemPropertyName=Country"},
	{`getMusicDetail(ShortcutInput, "Disc #")`, "is.workflow.actions.properties.music", "WFInput WFContentItemPropertyName", "WFContentItemPropertyName=Disc #"},
	{`getReminderDetail(ShortcutInput, "Parent Reminder")`, "is.workflow.actions.properties.reminders", "WFInput WFContentItemPropertyName", "WFContentItemPropertyName=Parent Reminder"},
	{`getShortcutDetail(ShortcutInput, "Creation Date")`, "is.workflow.actions.properties.workflow", "WFInput WFContentItemPropertyName", "WFContentItemPropertyName=Creation Date"},
	{`getUpcomingEvents(2, "Today", nil, ShortcutInput)`, "is.workflow.actions.getupcomingevents", "WFGetUpcomingItemCount WFDateSpecifier WFGetUpcomingItemCalendar", ""},
	{`listen("After Pause", "he-IL")`, "is.workflow.actions.dictatetext", "WFDictateTextStopListening WFSpeechLanguage", "WFSpeechLanguage=he-IL"},
	{`translate("Hi", "ja_JP", "Detect Language")`, "is.workflow.actions.text.translate", "WFInputText WFSelectedLanguage WFSelectedFromLanguage", "WFSelectedFromLanguage=Detect Language"},
	{`overlayText(ShortcutInput, "A", "Middle Right")`, "is.workflow.actions.overlaytext", "WFImage WFText WFTextPosition", "WFTextPosition=Middle Right"},
	{`setAirdropReceiving("Off")`, "is.workflow.actions.setairdropreceiving", "WFAirDropState", "WFAirDropState=Off"},
	{`splitApps("com.apple.mobilesafari", "com.apple.Maps", "⅔ + ⅓")`, "is.workflow.actions.splitscreen", "WFPrimaryAppIdentifier WFSecondaryAppIdentifier WFAppRatio", "WFAppRatio=⅔ + ⅓"},
	{`formatNumber(5, 3)`, "is.workflow.actions.format.number", "WFNumber WFNumberFormatDecimalPlaces", ""},
	{`getNumbers(ShortcutInput)`, "is.workflow.actions.detect.number", "WFInput", ""},
	{`getName(ShortcutInput, false)`, "is.workflow.actions.getitemname", "WFInput GetWebPageTitle", ""},
	{`makeGIF(ShortcutInput, "0.2")`, "is.workflow.actions.makegif", "WFInput WFMakeGIFActionDelayTime WFMakeGIFActionLoopEnabled WFMakeGIFActionAutoSize", ""},
	{`takeVideo("Back")`, "is.workflow.actions.takevideo", "WFCameraCaptureDevice", "WFCameraCaptureDevice=Back"},
	{`takeScreenshot(true, true)`, "is.workflow.actions.takescreenshot", "WFTakeScreenshotScreenshotType WFTakeScreenshotMainMonitorOnly WFTakeScreenshotIgnoreContextualAssistanceLayers", ""},
	{`sendMessage(ShortcutInput, "Hi", true)`, "is.workflow.actions.sendmessage", "WFSendMessageActionRecipients WFSendMessageContent ShowWhenRun", ""},
	{`newContact("A","B","555","test@example.invalid","C","D",true)`, "is.workflow.actions.addnewcontact", "WFContactFirstName WFContactLastName WFContactPhoneNumbers WFContactEmails WFContactCompany WFContactNotes ShowWhenRun", ""},
	{`appendDropboxFile("a", "b", true)`, "is.workflow.actions.dropbox.appendfile", "WFFilePath WFInput WFAppendOnNewLine", ""},
	{`prependDropboxFile("a", "b", true)`, "is.workflow.actions.dropbox.appendfile", "WFFilePath WFInput WFAppendOnNewLine WFAppendFileWriteMode", ""},
	{`makeQRCode("Example", "Low", color(0.0,0.0,0.0,1.0), color(1.0,1.0,1.0,1.0))`, "is.workflow.actions.generatebarcode", "WFText WFQRErrorCorrectionLevel WFQRForegroundColor WFQRBackgroundColor", ""},
	{`findMessage("Library", {"Sender":"A"}, "date", "Ascending", 2)`, "com.apple.MobileSMS.MessageEntity", "AppIntentDescriptor WFContentItemInputParameter WFContentItemFilter WFCompoundType WFContentItemSortProperty WFContentItemSortOrder WFContentItemLimitEnabled WFContentItemLimitNumber", ""},
	{`findConversation("Library", nil, "dateLastActive", "Ascending", 2)`, "com.apple.MobileSMS.ConversationEntity", "AppIntentDescriptor WFContentItemInputParameter WFContentItemSortProperty WFContentItemSortOrder WFContentItemLimitEnabled WFContentItemLimitNumber", ""},
	{`getAlarms("Library", nil, "hours", "Ascending", 2)`, "com.apple.mobiletimer-framework.MobileTimerIntents.MTGetAlarmsIntent", "AppIntentDescriptor WFContentItemInputParameter WFContentItemSortProperty WFContentItemSortOrder WFContentItemLimitEnabled WFContentItemLimitNumber", ""},
	{`showControlCenter("hide")`, "com.apple.ShortcutsActions.ShowControlCenterAction", "AppIntentDescriptor operation", "operation=hide"},
	{`searchShortcuts("A", ShortcutInput)`, "com.apple.shortcuts.SearchShortcutsAction", "AppIntentDescriptor searchPhrase folder", ""},
	{`openBook(ShortcutInput, "specific")`, "com.apple.iBooksX.OpenBookIntent", "AppIntentDescriptor UUID target mode", "mode=specific"},
	{`playAudiobook(nil, "mostRecent")`, "com.apple.iBooksX.PlayAudiobookIntent", "AppIntentDescriptor UUID mode", "mode=mostRecent"},
	{`createRemindersList("Groceries", "groceries", ShortcutInput, true)`, "com.apple.reminders.TTRCreateListAppIntent", "AppIntentDescriptor UUID name type group OpenWhenRun", "type=groceries"},
	{`deletePhotos(ShortcutInput)`, "is.workflow.actions.deletephotos", "entities", ""},
	{`extractImageText(ShortcutInput, "tables")`, "is.workflow.actions.extracttextfromimage", "imageFile contentType", "contentType=tables"},
	{`getTextFromImage(ShortcutInput, "lists")`, "is.workflow.actions.extracttextfromimage", "imageFile contentType", "contentType=lists"},
	{`removeBackground(ShortcutInput, true)`, "is.workflow.actions.image.removebackground", "imageFiles crop", ""},
	{`generateImage("A", ShortcutInput, "animation", "never")`, "com.apple.GenerativePlaygroundApp.GenerateImageIntent", "AppIntentDescriptor prompt image style saveToLibrary", "saveToLibrary=never"},
	{`openWeatherMoon(ShortcutInput)`, "com.apple.weather.OpenMoonIntent", "AppIntentDescriptor location", ""},
	{`openWeatherNotifications()`, "com.apple.weather.OpenNotificationsConfigurationIntent", "AppIntentDescriptor", ""},
	{`openWeatherSunriseSunset(ShortcutInput)`, "com.apple.weather.OpenSunriseSunsetIntent", "AppIntentDescriptor location", ""},
	{`openWeatherUnits()`, "com.apple.weather.OpenUnitsConfigurationIntent", "AppIntentDescriptor", ""},
	{`openWeatherAirQuality(ShortcutInput, "details")`, "com.apple.weather.OpenWeatherAirQualityIntent", "AppIntentDescriptor location position", ""},
	{`openWeatherCondition(ShortcutInput, "humidity", "actual", ShortcutInput)`, "com.apple.weather.OpenWeatherSpecificConditionIntent", "AppIntentDescriptor location specificCondition temperatureKind date", ""},
	{`openRemindersSmartList(ShortcutInput)`, "com.apple.reminders.TTROpenSmartListAppIntent", "AppIntentDescriptor target", ""},
	{`searchInAppStore("Shortcuts")`, "com.apple.AppStore.SystemSearchIntent", "AppIntentDescriptor criteria", ""},
	{`openTipsCollection(ShortcutInput)`, "com.apple.helpviewer.CollectionOpenIntent", "AppIntentDescriptor collection", ""},
	{`cancelPrintJob("synthetic")`, "com.apple.printcenter.CancelPrintJob", "AppIntentDescriptor jobContextIdentifier", ""},
	{`openPrintCenter("launch")`, "com.apple.printcenter.LaunchPrintCenterAppIntent", "AppIntentDescriptor target", ""},
	{`printDocuments(ShortcutInput, ShortcutInput)`, "com.apple.printcenter.PrintDocuments", "AppIntentDescriptor printer documents", ""},
	{`openMessagesInbox("8")`, "com.apple.MobileSMS.ChangeFilterModeIntent", "AppIntentDescriptor filterMode", ""},
	{`deleteConversations(ShortcutInput)`, "com.apple.MobileSMS.DeleteConversationIntent", "AppIntentDescriptor entities", ""},
	{`deleteMessages(ShortcutInput, ShortcutInput)`, "com.apple.MobileSMS.DeleteMessageIntent", "AppIntentDescriptor entities WFLinkMessagesEntityVariablePickerKey", ""},
	{`setConversationRead(ShortcutInput, "mark", false, false)`, "com.apple.MobileSMS.MarkConversationAsUnreadIntent", "AppIntentDescriptor conversation operation unreadState OpenWhenRun", ""},
	{`searchMessages("sample")`, "com.apple.MobileSMS.SearchMessagesIntent", "AppIntentDescriptor criteria", ""},
	{`sendTapback(ShortcutInput, ShortcutInput, ShortcutInput)`, "com.apple.MobileSMS.SendMessageReactionIntent", "AppIntentDescriptor message reaction WFLinkMessagesEntityVariablePickerKey", ""},
	{`editRemindersList(ShortcutInput, "name", "Demo", "standard", ShortcutInput, ShortcutInput, ShortcutInput)`, "com.apple.reminders.UpdateListAppIntent", "AppIntentDescriptor target propertyToUpdate name type color badge parent", ""},
}

// Use the first source in sharedTriggerSources for each family. The three
// local pickers are intentionally empty. Duo is upstream-only evidence.
var apple27Triggers = map[string]struct{ identifier, keys string }{
	"airplaneMode":     {"WFAirplaneModeTrigger", "WFAirplaneModeType"},
	"alarm":            {"WFAlarmTrigger", "WFAlarmState WFAlarms"},
	"app":              {"WFAppInFocusTrigger", "WFAppState WFSelectedApps"},
	"arrive":           {"WFArriveLocationTrigger", "WFArriveLocation WFArriveTimeRange"},
	"battery":          {"WFBatteryLevelTrigger", "WFBatteryLevel WFBatteryLevelComparison"},
	"bluetooth":        {"WFBluetoothTrigger", "WFBluetoothConnectionType"},
	"carPlay":          {"WFCarPlayConnectionTrigger", "WFCarPlayConnectionType"},
	"charging":         {"WFPlugInTrigger", "WFConnectionType"},
	"diskMount":        {"WFDiskMountTrigger", ""},
	"display":          {"WFExternalDisplayTrigger", "WFConnectionType"},
	"duo":              {"WFMultiTaskingArrangementTrigger", "WFArrangementMode"},
	"email":            {"WFEmailTrigger", "WFEmailSender WFEmailSubjectContains WFEmailAccount"},
	"file":             {"WFFileTrigger", ""},
	"focus":            {"WFUserFocusActivityTrigger", "WFFocusEvent WFFocusMode"},
	"folder":           {"WFFolderTrigger", ""},
	"keyboard":         {"WFKeyboardTrigger", "WFConnectionType"},
	"leave":            {"WFLeaveLocationTrigger", "WFLeaveLocation WFLeaveTimeRange WFLeaveStartTimeComponents WFLeaveEndTimeComponents"},
	"lowPowerMode":     {"WFLowPowerModeTrigger", "WFLowPowerModeType"},
	"message":          {"WFMessageTrigger", "WFMessageConditions"},
	"nfc":              {"WFNFCTrigger", "WFNFCTag"},
	"notification":     {"WFNotificationTrigger", "SelectedApps Conditions"},
	"screenshot":       {"WFScreenshotTrigger", "ScreenshotLocations"},
	"sleep":            {"WFSleepTrigger", "WFSleepMode"},
	"soundRecognition": {"WFSoundRecognitionTrigger", "WFSounds"},
	"stageManager":     {"WFStageManagerTrigger", "WFStageManagerType"},
	"timeOfDay":        {"WFTimeOfDayTrigger", "WFTimeEvent WFTimeComponents WFRecurrence"},
	"wallet":           {"WFWalletTransactionTrigger", "WFWalletCards WFWalletMerchantTypes"},
	"wifi":             {"WFWifiTrigger", "WFConnectionType"},
	"workout":          {"WFWorkoutTrigger", "WFWorkoutEvent WFWorkoutTypes"},
}

func assertAppleKeys(t *testing.T, parameters map[string]any, keys string) {
	t.Helper()
	var want = strings.Fields(keys)
	slices.Sort(want)
	if got := slices.Sorted(maps.Keys(parameters)); !slices.Equal(got, want) {
		t.Errorf("keys %v, want %v", got, want)
	}
}

// Defaults and result types are catalog contracts even when omission delegates
// the default to Shortcuts and the compiled plist has no corresponding field.
func checkApple27Catalog(t *testing.T) {
	t.Helper()
	resetCompilerStateFully()
	defer resetCompilerStateFully()
	relativePath = ""
	resetParser()
	markBuiltins()
	defineRawAction()
	loadStandardActions()
	var entries = make(map[string]catalogActionInfo)
	for _, entry := range buildActionCatalog() {
		entries[entry.Name] = entry
	}
	for name, want := range map[string]string{
		"getNumbers": "array", "getUpcomingEvents": "array", "formatNumber": "text", "getName": "text",
		"findMessage": "array", "findConversation": "array", "getAlarms": "array",
	} {
		if got := entries[name].OutputType; got != want {
			t.Errorf("%s output = %q, want %q", name, got, want)
		}
	}
	for _, test := range []struct{ name, key, want string }{
		{"getName", "GetWebPageTitle", "true"},
		{"newContact", "ShowWhenRun", "true"},
		{"sendMessage", "ShowWhenRun", "false"},
		{"takeVideo", "WFCameraCaptureDevice", "Back"},
		{"makeGIF", "WFMakeGIFActionDelayTime", "0.2"},
		{"makeQRCode", "WFQRBackgroundColor", "[{float 1} {float 1} {float 1} {float 1}]"},
		{"getUpcomingEvents", "WFGetUpcomingItemCount", "1"},
		{"getUpcomingEvents", "WFDateSpecifier", "Any Day"},
		{"encodeVideo", "WFMediaSpeed", "Normal"},
		{"round", "WFRoundTo", "Ones Place"},
		{"ceil", "WFRoundTo", "Ones Place"},
		{"floor", "WFRoundTo", "Ones Place"},
		{"translate", "WFSelectedFromLanguage", "Detect Language"},
		{"appendDropboxFile", "WFAppendOnNewLine", "true"},
		{"prependDropboxFile", "WFAppendOnNewLine", "true"},
	} {
		var got string
		for _, param := range entries[test.name].Parameters {
			if param.Key == test.key && param.Default != nil {
				got = *param.Default
			}
		}
		if got != test.want {
			t.Errorf("%s %s default = %q, want %q", test.name, test.key, got, test.want)
		}
	}
}

func TestSharedApple27Wire(t *testing.T) {
	checkApple27Catalog(t)
	var official = buildOfficialCompiler(t)
	var categories = buildActionIncludeCategoryMap()
	var check = func(t *testing.T, source string, verify func(*testing.T, map[string]any)) {
		t.Helper()
		for _, compiler := range []string{"legacy", "official"} {
			t.Run(compiler, func(t *testing.T) {
				var data []byte
				var err error
				if compiler == "legacy" {
					var response = compileForMobileMode(source, "Apple27", "legacy", false)
					if !response.OK {
						t.Fatalf("%s: %s", source, response.Error)
					}
					data, err = base64.StdEncoding.DecodeString(response.PlistBase64)
				} else {
					data, err = compileOfficial(official, filepath.Join(t.TempDir(), "apple.cherri"), source)
				}
				if err != nil {
					t.Fatal(err)
				}
				var workflow map[string]any
				if _, err = plist.Unmarshal(data, &workflow); err != nil {
					t.Fatal(err)
				}
				verify(t, workflow)
			})
		}
	}
	for _, test := range apple27Actions {
		var name, _, _ = strings.Cut(test.source, "(")
		t.Run(name, func(t *testing.T) {
			var header = ""
			if cat := categories[name]; cat != "" && cat != "basic" {
				header = "#include 'actions/" + cat + "'\n"
			}
			check(t, header+test.source+"\n", func(t *testing.T, w map[string]any) {
				var rows, _ = w["WFWorkflowActions"].([]any)
				if len(rows) != 1 {
					t.Fatalf("expected one action, got %d", len(rows))
				}
				var row = rows[0].(map[string]any)
				if id := row["WFWorkflowActionIdentifier"]; id != test.identifier {
					t.Fatalf("got %v, want %s", id, test.identifier)
				}
				var params, _ = row["WFWorkflowActionParameters"].(map[string]any)
				assertAppleKeys(t, params, test.keys)
				if name == "endWorkout" {
					var app, _ = params["IntentAppDefinition"].(map[string]any)
					assertAppleKeys(t, app, "BundleIdentifier")
					if app["BundleIdentifier"] != "com.apple.SessionTrackerApp" {
						t.Errorf("unexpected workout provider %v", app)
					}
				}
				if test.values != "" {
					for _, pair := range strings.Split(test.values, "|") {
						var key, want, _ = strings.Cut(pair, "=")
						if got := fmt.Sprint(params[key]); got != want {
							t.Errorf("%s=%q, want %q", key, got, want)
						}
					}
				}
			})
		})
	}
	for _, family := range slices.Sorted(maps.Keys(sharedTriggerSources)) {
		t.Run(family, func(t *testing.T) {
			var test, ok = apple27Triggers[family]
			if !ok {
				t.Fatalf("missing trigger expectation for %s", family)
			}
			var source = sharedTriggerSources[family][0]
			if family == "battery" {
				// The bare level delegates equality to Apple. An explicit
				// comparison must survive in the serialized parameters.
				check(t, "#trigger "+source+"\ntext(\"A\")\n", func(t *testing.T, w map[string]any) {
					var rows = w["WFWorkflowTriggers"].([]any)
					if len(rows) != 1 || rows[0].(map[string]any)["WFTriggerIdentifier"] != test.identifier {
						t.Fatalf("unexpected battery trigger %v", rows)
					}
					assertAppleKeys(t, rows[0].(map[string]any)["WFTriggerSerializedParameters"].(map[string]any), "WFBatteryLevel")
				})
				source = "battery >50"
			}
			check(t, "#trigger "+source+"\ntext(\"A\")\n", func(t *testing.T, w map[string]any) {
				var rows, _ = w["WFWorkflowTriggers"].([]any)
				if len(rows) != 1 {
					t.Fatalf("expected one trigger, got %d", len(rows))
				}
				var row = rows[0].(map[string]any)
				if id := row["WFTriggerIdentifier"]; id != test.identifier {
					t.Fatalf("got %v, want %s", id, test.identifier)
				}
				var params, _ = row["WFTriggerSerializedParameters"].(map[string]any)
				assertAppleKeys(t, params, test.keys)
				if family == "battery" && params["WFBatteryLevelComparison"] != "rises_above" {
					t.Errorf("unexpected battery comparison %v", params)
				}
			})
		})
	}
}
