/*
 * Copyright (c) Cherri
 */

package main

import (
	"encoding/base64"
	"fmt"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/electrikmilk/args-parser"
	"github.com/electrikmilk/cherri/internal/language/schema"
)

const SetVariableIdentifier = "is.workflow.actions.setvariable"
const AppendVariableIdentifier = "is.workflow.actions.appendvariable"

var weekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

var fileLabelsMap = map[string]int{
	"none":   0,
	"red":    6,
	"orange": 7,
	"yellow": 5,
	"green":  2,
	"blue":   4,
	"purple": 3,
	"gray":   1,
}

var toggleAlarmIntent = appleAppIntent("Clock", "com.apple.clock", "ToggleAlarmIntent")

var createShortcutiCloudLinkIntent = appleAppIntent("Shortcuts", "com.apple.shortcuts", "CreateShortcutiCloudLinkAction")

var setMultitaskingModeIntent = appleAppIntent("ShortcutsActions", "com.apple.ShortcutsActions", "SetMultitaskingModeAction")

var setSilentModeIntent = appleAppIntent("ShortcutsActions", "com.apple.ShortcutsActions", "SetSilentModeAction")

var searchSpotlightIntent = appleAppIntent("Spotlight", "com.apple.Spotlight", "SearchSpotlightIntent")

var createRemindersListIntent = appleAppIntent("Reminders", "com.apple.reminders", "TTRCreateListAppIntent")

var startStopwatchIntent = appleAppIntent("Clock", "com.apple.clock", "StartStopwatchIntent")

var stopStopwatchIntent = appleAppIntent("Clock", "com.apple.clock", "StopStopwatchIntent")

var playAudiobookIntent = appleAppIntent("Books", "com.apple.iBooksX", "PlayAudiobookIntent")

var openBookIntent = appleAppIntent("Books", "com.apple.iBooksX", "OpenBookIntent")

var transcribeAudioIntent = appleAppIntent("ShortcutsActions", "com.apple.ShortcutsActions", "TranscribeAudioAction")

var startNotesAudioRecordingIntent = appleAppIntent("Notes", "com.apple.Notes", "StartRecordingLinkAction")

var recordVoiceMemoIntent = appleAppIntent("Voice Memos", "com.apple.VoiceMemos", "RecordVoiceMemoIntent")

var stopVoiceMemoRecordingIntent = appleAppIntent("Voice Memos", "com.apple.VoiceMemos", "StopRecording")

var playVoiceMemoIntent = appleAppIntent("Voice Memos", "com.apple.VoiceMemos", "PlaybackVoiceMemoIntent")

// actionInstanceUUID mirrors real-device exports, which stamp every App Intent
// action with a per-instance UUID parameter. Shortcuts regenerates these
// freely; a generated placeholder keeps the emitted shape faithful without
// pretending to know Apple's value.
func actionInstanceUUID() map[string]any {
	return map[string]any{"UUID": nextGeneratedUUID("app-intent")}
}

// actions is the data structure that determines every action the compiler knows about.
// The key determines the identifier of the identifier that must be used in the syntax, it's value defines its behavior, etc. using an actionDefinition.
var actions = map[string]*actionDefinition{
	// macos-27/app-provided-actions.json and toolkit-registry.json agree on
	// these identities. The provider's "not set" is not a team identifier.
	"openWeatherMoon": {
		doc:                selfDoc{title: "Open Moon Details", category: "location"},
		overrideIdentifier: "com.apple.weather.OpenMoonIntent",
		appIntent:          appIntent{name: "Weather", bundleIdentifier: "com.apple.weather", appIntentIdentifier: "OpenMoonIntent", requiresAppInstallation: requiresAppInstallation(true)},
		parameters: []parameterDefinition{
			{name: "location", key: "location", validType: Variable},
		},
	},
	"openWeatherNotifications": {
		doc:                selfDoc{title: "Open Notifications Configuration", category: "location"},
		overrideIdentifier: "com.apple.weather.OpenNotificationsConfigurationIntent",
		appIntent:          appIntent{name: "Weather", bundleIdentifier: "com.apple.weather", appIntentIdentifier: "OpenNotificationsConfigurationIntent", requiresAppInstallation: requiresAppInstallation(true)},
	},
	"openWeatherSunriseSunset": {
		doc:                selfDoc{title: "Open Sunrise and Sunset Details", category: "location"},
		overrideIdentifier: "com.apple.weather.OpenSunriseSunsetIntent",
		appIntent:          appIntent{name: "Weather", bundleIdentifier: "com.apple.weather", appIntentIdentifier: "OpenSunriseSunsetIntent", requiresAppInstallation: requiresAppInstallation(true)},
		parameters: []parameterDefinition{
			{name: "location", key: "location", validType: Variable},
		},
	},
	"openWeatherUnits": {
		doc:                selfDoc{title: "Open Units Configuration", category: "location"},
		overrideIdentifier: "com.apple.weather.OpenUnitsConfigurationIntent",
		appIntent:          appIntent{name: "Weather", bundleIdentifier: "com.apple.weather", appIntentIdentifier: "OpenUnitsConfigurationIntent", requiresAppInstallation: requiresAppInstallation(true)},
	},
	"openWeatherAirQuality": {
		doc:                selfDoc{title: "Open Air Quality Details", category: "location"},
		overrideIdentifier: "com.apple.weather.OpenWeatherAirQualityIntent",
		appIntent:          appIntent{name: "Weather", bundleIdentifier: "com.apple.weather", appIntentIdentifier: "OpenWeatherAirQualityIntent", requiresAppInstallation: requiresAppInstallation(true)},
		parameters: []parameterDefinition{
			{name: "location", key: "location", validType: Variable},
			{name: "position", key: "position", validType: String, enum: "openWeatherAirQualityPosition"},
		},
	},
	"openWeatherCondition": {
		doc:                selfDoc{title: "Open Weather Condition Details", category: "location"},
		overrideIdentifier: "com.apple.weather.OpenWeatherSpecificConditionIntent",
		appIntent:          appIntent{name: "Weather", bundleIdentifier: "com.apple.weather", appIntentIdentifier: "OpenWeatherSpecificConditionIntent", requiresAppInstallation: requiresAppInstallation(true)},
		parameters: []parameterDefinition{
			{name: "location", key: "location", validType: Variable},
			{name: "specificCondition", key: "specificCondition", validType: String, enum: "openWeatherConditionSpecificCondition"},
			{name: "temperatureKind", key: "temperatureKind", validType: String, optional: true, enum: "openWeatherConditionTemperatureKind"},
			{name: "date", key: "date", validType: Variable, optional: true},
		},
	},
	"openRemindersSmartList": {
		doc:                selfDoc{title: "Open List", category: "calendar"},
		overrideIdentifier: "com.apple.reminders.TTROpenSmartListAppIntent",
		appIntent:          appIntent{name: "Reminders", bundleIdentifier: "com.apple.reminders", appIntentIdentifier: "TTROpenSmartListAppIntent", requiresAppInstallation: requiresAppInstallation(true)},
		parameters: []parameterDefinition{
			{name: "target", key: "target", validType: Variable},
		},
	},
	"searchInAppStore": {
		doc:                selfDoc{title: "Search App Store", category: "documents"},
		overrideIdentifier: "com.apple.AppStore.SystemSearchIntent",
		appIntent:          appIntent{name: "App Store", bundleIdentifier: "com.apple.AppStore", appIntentIdentifier: "SystemSearchIntent", requiresAppInstallation: requiresAppInstallation(true)},
		parameters: []parameterDefinition{
			{name: "criteria", key: "criteria", validType: String},
		},
	},
	"openTipsCollection": {
		doc:                selfDoc{title: "Open Collection", category: "documents"},
		overrideIdentifier: "com.apple.helpviewer.CollectionOpenIntent",
		appIntent:          appIntent{name: "Tips", bundleIdentifier: "com.apple.helpviewer", appIntentIdentifier: "CollectionOpenIntent", requiresAppInstallation: requiresAppInstallation(true)},
		parameters: []parameterDefinition{
			{name: "collection", key: "collection", validType: Variable},
		},
	},
	"cancelPrintJob": {
		doc:                selfDoc{title: "Cancel Print Job", category: "documents"},
		overrideIdentifier: "com.apple.printcenter.CancelPrintJob",
		appIntent:          appIntent{name: "Print Center", bundleIdentifier: "com.apple.printcenter", appIntentIdentifier: "CancelPrintJob", requiresAppInstallation: requiresAppInstallation(true)},
		parameters: []parameterDefinition{
			{name: "jobContextIdentifier", key: "jobContextIdentifier", validType: String, optional: true},
		},
	},
	"openPrintCenter": {
		doc:                selfDoc{title: "Open Print Center", category: "documents"},
		overrideIdentifier: "com.apple.printcenter.LaunchPrintCenterAppIntent",
		appIntent:          appIntent{name: "Print Center", bundleIdentifier: "com.apple.printcenter", appIntentIdentifier: "LaunchPrintCenterAppIntent", requiresAppInstallation: requiresAppInstallation(true)},
		parameters: []parameterDefinition{
			{name: "target", key: "target", validType: String, enum: "openPrintCenterTarget"},
		},
	},
	"printDocuments": {
		doc:                selfDoc{title: "Print Documents", category: "documents"},
		overrideIdentifier: "com.apple.printcenter.PrintDocuments",
		appIntent:          appIntent{name: "Print Center", bundleIdentifier: "com.apple.printcenter", appIntentIdentifier: "PrintDocuments", requiresAppInstallation: requiresAppInstallation(true)},
		parameters: []parameterDefinition{
			{name: "printer", key: "printer", validType: Variable},
			{name: "documents", key: "documents", validType: Variable, optional: true},
		},
	},
	// Apple lists these Messages and Reminders actions in its 27 release
	// notes. ToolKit supplies their action IDs, intent IDs and parameter keys.
	"openMessagesInbox": {
		doc:                selfDoc{title: "Open Inbox", category: "sharing"},
		overrideIdentifier: "com.apple.MobileSMS.ChangeFilterModeIntent",
		appIntent:          appleAppIntent("Messages", "com.apple.MobileSMS", "ChangeFilterModeIntent"),
		parameters: []parameterDefinition{
			{name: "filterMode", key: "filterMode", validType: String, enum: "openMessagesInboxFilterMode"},
		},
	},
	"deleteConversations": {
		doc:                selfDoc{title: "Delete Conversations", category: "sharing"},
		overrideIdentifier: "com.apple.MobileSMS.DeleteConversationIntent",
		appIntent:          appleAppIntent("Messages", "com.apple.MobileSMS", "DeleteConversationIntent"),
		parameters: []parameterDefinition{
			{name: "entities", key: "entities", validType: Variable},
		},
	},
	"deleteMessages": {
		doc:                selfDoc{title: "Delete Messages", category: "sharing"},
		overrideIdentifier: "com.apple.MobileSMS.DeleteMessageIntent",
		appIntent:          appleAppIntent("Messages", "com.apple.MobileSMS", "DeleteMessageIntent"),
		parameters: []parameterDefinition{
			{name: "entities", key: "entities", validType: Variable},
			{name: "picker", key: "WFLinkMessagesEntityVariablePickerKey", validType: Variable, optional: true},
		},
	},
	"setConversationRead": {
		doc:                selfDoc{title: "Mark as Read", category: "sharing"},
		overrideIdentifier: "com.apple.MobileSMS.MarkConversationAsUnreadIntent",
		appIntent:          appleAppIntent("Messages", "com.apple.MobileSMS", "MarkConversationAsUnreadIntent"),
		parameters: []parameterDefinition{
			{name: "conversation", key: "conversation", validType: Variable},
			{name: "operation", key: "operation", validType: String, enum: "setConversationReadOperation"},
			{name: "unreadState", key: "unreadState", validType: Bool, optional: true},
			{name: "open", key: "OpenWhenRun", validType: Bool, optional: true},
		},
	},
	"searchMessages": {
		doc:                selfDoc{title: "Search in Messages", category: "sharing"},
		overrideIdentifier: "com.apple.MobileSMS.SearchMessagesIntent",
		appIntent:          appleAppIntent("Messages", "com.apple.MobileSMS", "SearchMessagesIntent"),
		parameters: []parameterDefinition{
			{name: "criteria", key: "criteria", validType: String},
		},
	},
	"sendTapback": {
		doc:                selfDoc{title: "Send Tapback", category: "sharing"},
		overrideIdentifier: "com.apple.MobileSMS.SendMessageReactionIntent",
		appIntent:          appleAppIntent("Messages", "com.apple.MobileSMS", "SendMessageReactionIntent"),
		parameters: []parameterDefinition{
			{name: "message", key: "message", validType: Variable},
			{name: "reaction", key: "reaction", validType: Variable},
			{name: "picker", key: "WFLinkMessagesEntityVariablePickerKey", validType: Variable, optional: true},
		},
		outputType: Variable,
	},
	"editRemindersList": {
		doc:                selfDoc{title: "Edit List", category: "calendar"},
		overrideIdentifier: "com.apple.reminders.UpdateListAppIntent",
		appIntent:          appleAppIntent("Reminders", "com.apple.reminders", "UpdateListAppIntent"),
		parameters: []parameterDefinition{
			{name: "target", key: "target", validType: Variable},
			{name: "propertyToUpdate", key: "propertyToUpdate", validType: String, enum: "editRemindersListPropertyToUpdate"},
			{name: "name", key: "name", validType: String, optional: true},
			{name: "type", key: "type", validType: String, optional: true, enum: "remindersListKind"},
			{name: "color", key: "color", validType: Variable, optional: true},
			{name: "badge", key: "badge", validType: Variable, optional: true},
			{name: "parent", key: "parent", validType: Variable, optional: true},
		},
		outputType: Variable,
	},
	// Original Notes App Intents, with their actual registered outer aliases.
	"addFileToNote":                 newAppleNotesWorkflowAction("AddFileAttachmentLinkAction"),
	"addLinkToNote":                 newAppleNotesWorkflowAction("AddLinkAttachmentLinkAction"),
	"changeNoteLock":                newAppleNotesWorkflowAction("AddOrRemoveNoteLockLinkAction"),
	"addTagsToNotes":                newAppleNotesWorkflowAction("AddTagsToNotesLinkAction"),
	"appendTextToNote":              newAppleNotesWorkflowAction("AppendToNoteLinkAction"),
	"changeNotesTagSelection":       newAppleNotesWorkflowAction("ChangeTagSelectionIntent"),
	"closeNote":                     newAppleNotesWorkflowAction("CloseNoteLinkAction"),
	"addNotesChecklistItem":         newAppleNotesWorkflowAction("CreateChecklistItemLinkAction"),
	"makeNote":                      newAppleNotesWorkflowAction("CreateNoteLinkAction"),
	"addTableToNote":                newAppleNotesWorkflowAction("CreateTableLinkAction"),
	"deleteNotesAttachments":        newAppleNotesWorkflowAction("DeleteAttachmentsLinkAction"),
	"deleteNotesChecklistItems":     newAppleNotesWorkflowAction("DeleteChecklistItemsLinkAction"),
	"deleteNotesFolders":            newAppleNotesWorkflowAction("DeleteFoldersLinkAction"),
	"deleteNotes":                   newAppleNotesWorkflowAction("DeleteNotesLinkAction"),
	"deleteNotesTables":             newAppleNotesWorkflowAction("DeleteTablesLinkAction"),
	"deleteNotesTags":               newAppleNotesWorkflowAction("DeleteTagsLinkAction"),
	"getLinkedNotes":                newAppleNotesWorkflowAction("GetLinkedNotesLinkAction"),
	"mentionAllInNote":              newAppleNotesWorkflowAction("InsertAllMentionLinkAction"),
	"insertMentionInNote":           newAppleNotesWorkflowAction("InsertMentionLinkAction"),
	"insertNoteLink":                newAppleNotesWorkflowAction("InsertNoteLinkLinkAction"),
	"moveNotesToFolder":             newAppleNotesWorkflowAction("MoveNotesToFolderLinkAction"),
	"openNotesAccount":              newAppleNotesWorkflowAction("OpenAccountLinkAction"),
	"openNotesAttachment":           newAppleNotesWorkflowAction("OpenAttachmentLinkAction"),
	"openNotesChecklistItem":        newAppleNotesWorkflowAction("OpenChecklistItemLinkAction"),
	"openNotesFolder":               newAppleNotesWorkflowAction("OpenFolderLinkAction"),
	"openNotesNote":                 newAppleNotesWorkflowAction("OpenNoteLinkAction"),
	"openNotesTable":                newAppleNotesWorkflowAction("OpenTableLinkAction"),
	"openNotesTag":                  newAppleNotesWorkflowAction("OpenTagLinkAction"),
	"pinNotes":                      newAppleNotesWorkflowAction("PinNotesLinkAction"),
	"removeTagsFromNotes":           newAppleNotesWorkflowAction("RemoveTagsFromNotesLinkAction"),
	"renameNotesFolder":             newAppleNotesWorkflowAction("RenameFolderLinkAction"),
	"replaceNotesSelection":         newAppleNotesWorkflowAction("ReplaceSelectionLinkAction"),
	"setNotesAttachmentSize":        newAppleNotesWorkflowAction("SetAttachmentSizeLinkAction"),
	"setNotesChecklistItemsChecked": newAppleNotesWorkflowAction("SetChecklistItemCheckedLinkActionv2"),
	"searchNotes":                   newAppleNotesWorkflowAction("ShowNotesAppSearchResultsLinkAction"),
	"showNotesQuickNote":            newAppleNotesWorkflowAction("ShowQuickNoteIntent"),
	"updateNote":                    newAppleNotesWorkflowAction("UpdateNoteIntent"),

	"addShortcutToHomeScreen": newAppleShortcutsWorkflowAction("AddShortcutToHomeScreenAction"),
	"changeShortcutIcon":      newAppleShortcutsWorkflowAction("ChangeShortcutIconAction"),
	"getShortcutAttribute":    newAppleShortcutsWorkflowAction("GetShortcutAttributesAction"),
	"moveShortcutsToFolder":   newAppleShortcutsWorkflowAction("MoveShortcutToFolderAction"),
	"openShortcutsFolder":     newAppleShortcutsWorkflowAction("OpenNavigationDestinationAction"),
	"renameShortcut":          newAppleShortcutsWorkflowAction("RenameShortcutAction"),
	"setShortcutAttribute":    newAppleShortcutsWorkflowAction("SetShortcutAttributesAction"),

	"addFreeformItem":             newAppleFreeformWorkflowAction("CRLAddItemToBoardIntent"),
	"addFreeformStickyNote":       newAppleFreeformWorkflowAction("CRLAddStickyNoteToBoardIntent"),
	"addFreeformText":             newAppleFreeformWorkflowAction("CRLAddTextToBoardIntent"),
	"setFreeformDotGrid":          newAppleFreeformWorkflowAction("CRLChangeBoardCanvasGridIntent"),
	"setFreeformObjectConnectors": newAppleFreeformWorkflowAction("CRLChangeBoardObjectConnectorsIntent"),
	"makeFreeformBoard":           newAppleFreeformWorkflowAction("CRLCreateBoardIntent"),
	"deleteFreeformBoards":        newAppleFreeformWorkflowAction("CRLDeleteBoardIntent"),
	"setFreeformFavorite":         newAppleFreeformWorkflowAction("CRLFavoriteBoardIntent_v2"),
	"addFreeformFiles":            newAppleFreeformWorkflowAction("CRLInsertFilesToBoardIntent"),
	"addFreeformPhotos":           newAppleFreeformWorkflowAction("CRLInsertPhotosToBoardIntent"),
	"addFreeformShape":            newAppleFreeformWorkflowAction("CRLInsertShapeToBoardIntent"),
	"addFreeformURL":              newAppleFreeformWorkflowAction("CRLInsertURLToBoardIntent"),
	"openFreeformBoard":           newAppleFreeformWorkflowAction("CRLOpenBoardIntent"),
	"updateFreeformBoard":         newAppleFreeformWorkflowAction("CRLUpdateBoardIntent"),
	"makeFreeformBoardIOS":        newAppleFreeformWorkflowAction("CRLiOSCreateBoardIntent"),
	"openFreeformBoardIOS":        newAppleFreeformWorkflowAction("CRLiOSOpenBoardIntent"),

	"autoEnhancePreviewDocuments": newApplePreviewWorkflowAction("AutoEnhanceIntent"),
	"bookmarkPreviewPages":        newApplePreviewWorkflowAction("BookmarkIntent"),
	"closePreviewDocuments":       newApplePreviewWorkflowAction("CloseIntent"),
	"deletePreviewPages":          newApplePreviewWorkflowAction("DeletePageIntent"),
	"exportPreviewDocuments":      newApplePreviewWorkflowAction("ExportIntent"),
	"flipPreviewDocuments":        newApplePreviewWorkflowAction("FlipIntent"),
	"getPreviewPages":             newApplePreviewWorkflowAction("GetPagesIntent"),
	"insertPreviewPages":          newApplePreviewWorkflowAction("InsertPageIntent"),
	"openPreviewDocuments":        newApplePreviewWorkflowAction("OpenIntent"),
	"removePreviewBackground":     newApplePreviewWorkflowAction("RemoveBackgroundIntent"),
	"resizePreviewDocuments":      newApplePreviewWorkflowAction("ResizeIntent"),
	"revealPreviewDocument":       newApplePreviewWorkflowAction("RevealDocumentIntent"),
	"revealPreviewPage":           newApplePreviewWorkflowAction("RevealPageIntent"),
	"rotatePreviewDocuments":      newApplePreviewWorkflowAction("RotateIntent"),
	"rotatePreviewPages":          newApplePreviewWorkflowAction("RotatePageIntent"),
	"savePreviewDocuments":        newApplePreviewWorkflowAction("SaveIntent"),
	"searchPreviewDocuments":      newApplePreviewWorkflowAction("SearchIntent"),
	"bookmarkSafariTab":           newAppleSafariWorkflowAction("BookmarkTabIntent"),
	"bookmarkSafariURL":           newAppleSafariWorkflowAction("BookmarkURLIntent"),
	"closeSafariTab":              newAppleSafariWorkflowAction("CloseTab"),
	"closeSafariView":             newAppleSafariWorkflowAction("CloseView"),
	"closeSafariWindows":          newAppleSafariWorkflowAction("CloseWindowsIntent"),
	"addSafariBookmark":           newAppleSafariWorkflowAction("CreateNewBookmark"),
	"createSafariTab":             newAppleSafariWorkflowAction("CreateNewTab"),
	"createSafariTabGroup":        newAppleSafariWorkflowAction("CreateNewTabGroup"),
	"createSafariWindow":          newAppleSafariWorkflowAction("CreateNewWindow"),
	"createSafariReadingListItem": newAppleSafariWorkflowAction("CreateReadingListItem"),
	"deleteSafariBookmarks":       newAppleSafariWorkflowAction("DeleteBookmarks"),
	"deleteSafariTabGroups":       newAppleSafariWorkflowAction("DeleteTabGroups"),
	"findInSafariPage":            newAppleSafariWorkflowAction("FindOnPage"),
	"loadURLInSafariTab":          newAppleSafariWorkflowAction("LoadURLInTab"),
	"moveSafariTabsToGroup":       newAppleSafariWorkflowAction("MoveTabsToTabGroup"),
	"moveSafariTabsToWindow":      newAppleSafariWorkflowAction("MoveTabsToWindowIntent"),
	"openSafariBookmark":          newAppleSafariWorkflowAction("OpenBookmark"),
	"openSafariReadingListItem":   newAppleSafariWorkflowAction("OpenReadingListItem"),
	"openSafariTab":               newAppleSafariWorkflowAction("OpenTab"),
	"openSafariTabGroup":          newAppleSafariWorkflowAction("OpenTabGroup"),
	"openSafariView":              newAppleSafariWorkflowAction("OpenView"),
	"searchSafariWebsite":         newAppleSafariWorkflowAction("QuickWebsiteSearchIntent"),
	"searchSafariTabs":            newAppleSafariWorkflowAction("SearchTabs"),
	"showSafariWindow":            newAppleSafariWorkflowAction("ShowWindowIntent"),
	"showPlacesInMaps":            newAppleMapsNavigationAction("MapsShowPlacesInAppIntent"),
	"startMapsNavigation":         newAppleMapsNavigationAction("StartNavigationIntent"),
	"updateMapsNavigation":        newAppleMapsNavigationAction("UpdateNavigationIntent"),
	"archiveMailMessages":         newAppleMailWorkflowAction("ArchiveMessageIntent"),
	"composeMailDraft":            newAppleMailWorkflowAction("ComposeMessageIntent"),
	"deleteMailDrafts":            newAppleMailWorkflowAction("DeleteDraftIntent"),
	"deleteMailMessages":          newAppleMailWorkflowAction("DeleteMessageIntent"),
	"forwardMailMessage":          newAppleMailWorkflowAction("ForwardMessageIntent"),
	"replyToMailMessage":          newAppleMailWorkflowAction("ReplyMessageIntent"),
	"saveMailDraft":               newAppleMailWorkflowAction("SaveDraftIntent"),
	"sendMailDraft":               newAppleMailWorkflowAction("SendDraftIntent"),
	"sendMailMessage":             newAppleMailWorkflowAction("SendMail"),
	"setMailMessageRead":          newAppleMailWorkflowAction("SetMailMessageIsRead"),
	"unsubscribeMailMessages":     newAppleMailWorkflowAction("UnsubscribeMessageIntent"),
	"updateMailMessages":          newAppleMailWorkflowAction("UpdateMessageIntent"),
	"shareWithApps":               newShareWithAppsAction(),
	"importToLightroom":           newImportToLightroomAction(),
	"openInGoodReader":            newOpenInGoodReaderAction(),
	"convertImageInFinder":        newConvertImageInFinderAction(),
	"setMacAccessibilityKeyboard": newMacOSAccessibilitySiriKitAction(
		"UAToggleAccessibilityKeyboardIntent", "Set Accessibility Keyboard"),
	"setMacAlternatePointerActions": newMacOSAccessibilitySiriKitAction(
		"UAToggleAlternatePointerActionsIntent", "Set Alternative Pointer Actions"),
	"setMacAudioDescriptions": newMacOSAccessibilitySiriKitAction(
		"UAToggleAudioDescriptionsIntent", "Set Audio Descriptions"),
	"setMacBackgroundSounds": newMacOSAccessibilitySiriKitAction(
		"UAToggleBackgroundSoundsIntent", "Toggle Background Sounds"),
	"setMacCaptions": newMacOSAccessibilitySiriKitAction(
		"UAToggleCaptionsIntent", "Set Closed Captions+SDH"),
	"setMacClassicInvert": newMacOSAccessibilitySiriKitAction(
		"UAToggleClassicInvertIntent", "Set Classic Invert"),
	"setMacColorFilters": newMacOSAccessibilitySiriKitAction(
		"UAToggleColorFiltersIntent", "Set Colour Filters"),
	"setMacContrast": newMacOSAccessibilitySiriKitAction(
		"UAToggleContrastIntent", "Set Increase Contrast"),
	"setMacFullKeyboardAccess": newMacOSAccessibilitySiriKitAction(
		"UAToggleFullKeyboardAccessIntent", "Set Full Keyboard Access"),
	"setMacHeadPointer": newMacOSAccessibilitySiriKitAction(
		"UAToggleHeadPointerIntent", "Set Head Pointer"),
	"setMacHoverText": newMacOSAccessibilitySiriKitAction(
		"UAToggleHoverTextIntent", "Set Hover Text"),
	"setMacHoverTyping": newMacOSAccessibilitySiriKitAction(
		"UAToggleHoverTypingIntent", "Set Hover Typing"),
	"setMacLiveCaptions": newMacOSAccessibilitySiriKitAction(
		"UAToggleLiveCaptionsIntent", "Set Live Captions"),
	"setMacLiveSpeech": newMacOSAccessibilitySiriKitAction(
		"UAToggleLiveSpeechIntent", "Set Live Speech"),
	"setMacMonoAudio": newMacOSAccessibilitySiriKitAction(
		"UAToggleMonoAudioIntent", "Set Mono Audio"),
	"setMacMotionCues": newMacOSAccessibilitySiriKitAction(
		"UAToggleMotionCuesIntent", "Set Motion Cues"),
	"setMacMouseKeys": newMacOSAccessibilitySiriKitAction(
		"UAToggleMouseKeysIntent", "Set Mouse Keys"),
	"setMacReduceMotion": newMacOSAccessibilitySiriKitAction(
		"UAToggleReduceMotionIntent", "Set Reduce Motion"),
	"setMacSlowKeys": newMacOSAccessibilitySiriKitAction(
		"UAToggleSlowKeysIntent", "Set Slow Keys"),
	"setMacSmartInvert": newMacOSAccessibilitySiriKitAction(
		"UAToggleSmartInvertIntent", "Set Smart Invert"),
	"setMacStickyKeys": newMacOSAccessibilitySiriKitAction(
		"UAToggleStickyKeysIntent", "Set Sticky Keys"),
	"setMacSwitchControl": newMacOSAccessibilitySiriKitAction(
		"UAToggleSwitchControlIntent", "Set Switch Control"),
	"setMacReduceTransparency": newMacOSAccessibilitySiriKitAction(
		"UAToggleTransparencyIntent", "Set Reduce Transparency"),
	"setMacVoiceControl": newMacOSAccessibilitySiriKitAction(
		"UAToggleVoiceControlIntent", "Set Voice Control"),
	"setMacVoiceOver": newMacOSAccessibilitySiriKitAction(
		"UAToggleVoiceOverIntent", "Set VoiceOver"),
	"setMacZoom": newMacOSAccessibilitySiriKitAction(
		"UAToggleZoomIntent", "Set Zoom"),
	"setWatchAlwaysOn": newAppleWatchSiriKitAction(
		"NPRFSetAlwaysOnIntent", "Set Always On",
		"Sets or toggles Always On display on the paired Apple Watch. State applies to the set operation.", true),
	"setWatchAutoLaunchAudioApps": newAppleWatchSiriKitAction(
		"NPRFSetAutoLaunchAudioAppsIntent", "Set Auto-Launch Audio Apps",
		"Sets or toggles Auto-Launch Audio Apps on the paired Apple Watch. State applies to the set operation.", true),
	"setWatchFlashlight": newAppleWatchSiriKitAction(
		"NPRFSetFlashLightIntent", "Set Flashlight",
		"Sets or toggles the flashlight on the paired Apple Watch. State applies to the set operation.", true),
	"setWatchSchooltime": newAppleWatchSchooltimeAction(),
	"setWatchSilentMode": newAppleWatchSiriKitAction(
		"NPRFSetSilentModeIntent", "Set Silent Mode",
		"Sets or toggles Silent Mode on the paired Apple Watch. State applies to the set operation.", true),
	"setWatchWakeOnWristRaise": newAppleWatchSiriKitAction(
		"NPRFSetWakeOnWristRaiseIntent", "Set Wake on Wrist Raise",
		"Sets or toggles Wake on Wrist Raise on the paired Apple Watch. State applies to the set operation.", true),
	"setWatchTheaterMode": newAppleWatchSiriKitAction(
		"NPRFSetTheaterModeIntent", "Set Theater Mode",
		"Sets or toggles Theater Mode on the paired Apple Watch. State applies to the set operation.", true),
	"setWatchWaterLock": newAppleWatchSiriKitAction(
		"NPRFSetWaterLockIntent", "Set Water Lock",
		"Sets or toggles Water Lock on the paired Apple Watch. State applies to the set operation.", true),
	"pingMyIPhone": newAppleWatchSiriKitAction(
		"NPRFPingMyPhoneIntent", "Ping My iPhone",
		"Plays a sound on the paired iPhone. Lights controls whether its flashlight pulses.", false),
	"createJournalEntry":      newAppleJournalWorkflowAction("CreateEntryIntent"),
	"searchJournalEntries":    newAppleJournalWorkflowAction("SearchEntriesIntent"),
	"setAudiobookSleepTimer":  newAppleBooksWorkflowAction("AudiobookSleepTimerIntent"),
	"changeBookTextSize":      newAppleBooksWorkflowAction("ChangeFontSizeIntent"),
	"openBookTableOfContents": newAppleBooksWorkflowAction("OpenTableOfContentsIntent"),
	"createJournalAudioEntry": {
		doc: selfDoc{
			title:       "Create Audio Journal Entry",
			description: "Opens Journal to create a new audio entry.",
			category:    "documents",
			subcategory: "Journal",
		},
		appIdentifier: "com.apple.journal",
		identifier:    "CreateEntryAudioIntent",
		appIntent:     appleAppIntent("Journal", "com.apple.journal", "CreateEntryAudioIntent"),
		minVersion:    18,
		platformVersions: map[string]schema.PlatformVersionBounds{
			"ios":   {MinVersion: "18.0"},
			"macos": {MinVersion: "26.0"},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"generateShortcut": {
		doc: selfDoc{
			title:       "Generate Shortcut",
			description: "Generates a new shortcut from a text description using Apple Intelligence.",
			category:    "scripting",
			subcategory: "Shortcuts",
		},
		appIdentifier: "com.apple.shortcuts",
		identifier:    "GenerateShortcutAction",
		appIntent:     appleAppIntent("Shortcuts", "com.apple.shortcuts", "GenerateShortcutAction"),
		parameters: []parameterDefinition{
			{name: "prompt", key: "prompt", validType: String},
			{name: "answer", key: "answer", validType: String, optional: true},
		},
		outputType:       Variable,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"deleteShortcuts": {
		doc: selfDoc{
			title:       "Delete Shortcuts",
			description: "Deletes shortcuts from a shortcut-producing action output. Literal entities and lists are not supported.",
			category:    "scripting",
			subcategory: "Shortcuts",
		},
		appIdentifier: "com.apple.shortcuts",
		identifier:    "DeleteWorkflowAction",
		appIntent:     appleAppIntent("Shortcuts", "com.apple.shortcuts", "DeleteWorkflowAction"),
		parameters: []parameterDefinition{
			{name: "shortcuts", key: "entities", validType: Arr},
		},
		check: func(args []actionArgument, _ *actionDefinition) {
			if len(args) == 0 {
				return
			}
			const unsupported = "deleteShortcuts expects the output of a shortcut-producing action, such as getShortcuts(). Literal entities, lists and Ask are not supported."
			modified := func(reference varValue) bool {
				return reference.getAs != "" || reference.coerce != "" || reference.coerceFirst || reference.selected != nil
			}
			plainOutput := func(descriptor *ReferenceDescriptor) bool {
				return descriptor.Kind == "ActionOutput" && descriptor.OutputUUID != "" &&
					descriptor.OutputName != "" && descriptor.VariableName == "" &&
					descriptor.TriggerIdentifier == "" && descriptor.Prompt == "" &&
					len(descriptor.Aggrandizements) == 0
			}
			argument := args[0]
			seen := map[string]bool{}
			for argument.valueType == Variable {
				reference, ok := argument.value.(varValue)
				if !ok || modified(reference) {
					parserError(unsupported)
					return
				}
				if reference.descriptor != nil {
					if !plainOutput(reference.descriptor) {
						parserError(unsupported)
					}
					return
				}
				name, named := reference.value.(string)
				source, found := variables[name]
				if !named || !found || seen[name] || !source.constant || modified(source) {
					parserError(unsupported)
					return
				}
				seen[name] = true
				if source.descriptor != nil {
					if !plainOutput(source.descriptor) {
						parserError(unsupported)
					}
					return
				}
				argument = actionArgument{valueType: source.valueType, value: source.value}
			}
			if _, ok := argument.value.(action); argument.valueType != Action || !ok {
				parserError(unsupported)
			}
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"stopRunningShortcut": {
		doc: selfDoc{
			title:       "Stop Running Shortcut",
			description: "Stops a running shortcut in the macOS Shortcuts app, optionally identifying its running context.",
			category:    "scripting",
			subcategory: "Shortcuts",
		},
		appIdentifier: "com.apple.shortcuts",
		identifier:    "StopWorkflowAction",
		appIntent:     appleAppIntent("Shortcuts", "com.apple.shortcuts", "StopWorkflowAction"),
		macOnly:       true,
		parameters: []parameterDefinition{
			{name: "context", key: "runningContextIdentifier", validType: String, optional: true},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"changeBookAppearance": {
		doc: selfDoc{
			title:       "Change Book Appearance",
			description: "Changes an appearance setting or theme for the open book. Omit the operation to use the Books default.",
			category:    "documents",
			subcategory: "Books",
		},
		appIdentifier: "com.apple.iBooksX",
		identifier:    "BookReaderChangeThemeIntent",
		appIntent:     appleAppIntent("Books", "com.apple.iBooksX", "BookReaderChangeThemeIntent"),
		parameters: []parameterDefinition{
			{
				name:      "changeOperation",
				key:       "changeOperation",
				validType: String,
				enum:      "appleAppIntentChangeOperation",
				optional:  true,
			},
			{
				name:         "setting",
				key:          "setting",
				validType:    String,
				enum:         "appleBookTheme",
				optional:     true,
				defaultValue: "lightMode",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"turnBookPage": {
		doc: selfDoc{
			title:       "Turn Book Page",
			description: "Turns a page in the open book. Omit the direction to use the Books default.",
			category:    "documents",
			subcategory: "Books",
		},
		appIdentifier: "com.apple.iBooksX",
		identifier:    "BookReaderNavigatePagesIntent",
		appIntent:     appleAppIntent("Books", "com.apple.iBooksX", "BookReaderNavigatePagesIntent"),
		parameters: []parameterDefinition{
			{
				name:      "direction",
				key:       "direction",
				validType: String,
				enum:      "appleBookPageDirection",
				optional:  true,
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"openBooksCollection": {
		doc: selfDoc{
			title:       "Open Books Collection",
			description: "Opens a built-in collection in Books.",
			category:    "documents",
			subcategory: "Books",
		},
		appIdentifier: "com.apple.iBooksX",
		identifier:    "OpenDefaultCollectionIntent",
		appIntent:     appleAppIntent("Books", "com.apple.iBooksX", "OpenDefaultCollectionIntent"),
		parameters: []parameterDefinition{
			{
				name:      "target",
				key:       "target",
				validType: String,
				enum:      "appleBooksCollection",
				literal:   true,
			},
		},
		makeParams:       appleBooksDynamicTargetParams,
		decomp:           decompAppleBooksDynamicTarget,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"openBooksView": {
		doc: selfDoc{
			title:       "Open Books View",
			description: "Opens a view in Books.",
			category:    "documents",
			subcategory: "Books",
		},
		appIdentifier: "com.apple.iBooksX",
		identifier:    "OpenTabBarItemIntent",
		appIntent:     appleAppIntent("Books", "com.apple.iBooksX", "OpenTabBarItemIntent"),
		parameters: []parameterDefinition{
			{
				name:      "target",
				key:       "target",
				validType: String,
				enum:      "appleBooksView",
				literal:   true,
			},
		},
		makeParams:       appleBooksDynamicTargetParams,
		decomp:           decompAppleBooksDynamicTarget,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"searchBooks": {
		doc: selfDoc{
			title:       "Search Books",
			description: "Searches Books by title or author.",
			category:    "documents",
			subcategory: "Books",
		},
		appIdentifier: "com.apple.iBooksX",
		identifier:    "SearchBooksIntent",
		appIntent:     appleAppIntent("Books", "com.apple.iBooksX", "SearchBooksIntent"),
		parameters: []parameterDefinition{
			{
				name:      "search",
				key:       "searchPhrase",
				validType: String,
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"openCalculator": {
		doc: selfDoc{
			title:       "Open Calculator",
			description: "Opens the Calculator app.",
			category:    "math",
		},
		appIdentifier: "com.apple.calculator",
		identifier:    "LaunchCalculatorOpenIntent",
		appIntent:     appleAppIntent("Calculator", "com.apple.calculator", "LaunchCalculatorOpenIntent"),
		parameters: []parameterDefinition{
			{
				name:         "target",
				key:          "target",
				validType:    String,
				enum:         "appleCalculatorView",
				optional:     true,
				defaultValue: "app",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"undoSendMail": {
		doc: selfDoc{
			title:       "Undo Send Mail",
			description: "Requests Mail to undo sending its current eligible message.",
			category:    "sharing",
			subcategory: "Mail",
		},
		appIdentifier:    "com.apple.mail",
		identifier:       "UndoSendMessageIntent",
		appIntent:        appleAppIntent("Mail", "com.apple.mail", "UndoSendMessageIntent"),
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"filterNotes":       newNotesLibraryFilterAction(),
	"filterNotesNative": newNotesFilterAction(),
	"changeNotesFolderView": {
		doc: selfDoc{
			title:       "Change Notes Folder View",
			description: "Enables, disables, or toggles a Notes folder view setting.",
			category:    "documents",
			subcategory: "Notes",
		},
		appIdentifier: "com.apple.Notes",
		identifier:    "ChangeFolderSettingLinkAction",
		appIntent:     appleAppIntent("Notes", "com.apple.Notes", "ChangeFolderSettingLinkAction"),
		minVersion:    16,
		platformVersions: map[string]schema.PlatformVersionBounds{
			"ios":      {MinVersion: "16.0"},
			"macos":    {MinVersion: "13.0"},
			"visionos": {MinVersion: "1.0"},
		},
		parameters: []parameterDefinition{
			{
				name:      "changeOperation",
				key:       "changeOperation",
				validType: String,
				enum:      "appleAppIntentChangeOperation",
			},
			{
				name:      "setting",
				key:       "setting",
				validType: String,
				enum:      "appleNotesFolderView",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"changeNotesSetting": {
		doc: selfDoc{
			title:       "Change Notes Setting",
			description: "Enables, disables, or toggles a Notes setting.",
			category:    "documents",
			subcategory: "Notes",
		},
		appIdentifier: "com.apple.Notes",
		identifier:    "ChangeSettingLinkAction",
		appIntent:     appleAppIntent("Notes", "com.apple.Notes", "ChangeSettingLinkAction"),
		parameters: []parameterDefinition{
			{
				name:      "changeOperation",
				key:       "changeOperation",
				validType: String,
				enum:      "appleAppIntentChangeOperation",
			},
			{
				name:      "setting",
				key:       "setting",
				validType: String,
				enum:      "appleNotesSetting",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"closeNotesView": {
		doc: selfDoc{
			title:       "Close Notes View",
			description: "Closes the selected Notes view.",
			category:    "documents",
			subcategory: "Notes",
		},
		appIdentifier: "com.apple.Notes",
		identifier:    "CloseAppLocationLinkAction",
		appIntent:     appleAppIntent("Notes", "com.apple.Notes", "CloseAppLocationLinkAction"),
		parameters: []parameterDefinition{
			{
				name:      "target",
				key:       "target",
				validType: String,
				enum:      "appleNotesView",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"createNotesFolder": {
		doc: selfDoc{
			title:       "Create Notes Folder",
			description: "Creates a folder in Notes.",
			category:    "documents",
			subcategory: "Notes",
		},
		appIdentifier: "com.apple.Notes",
		identifier:    "CreateFolderLinkAction",
		appIntent:     appleAppIntent("Notes", "com.apple.Notes", "CreateFolderLinkAction"),
		outputType:    Variable,
		parameters: []parameterDefinition{
			{
				name:      "name",
				key:       "name",
				validType: String,
				optional:  true,
			},
			{
				name:      "open",
				key:       "OpenWhenRun",
				validType: Bool,
				optional:  true,
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"createNotesTag": {
		doc: selfDoc{
			title:       "Create Notes Tag",
			description: "Creates a tag in Notes.",
			category:    "documents",
			subcategory: "Notes",
		},
		appIdentifier: "com.apple.Notes",
		identifier:    "CreateTagLinkAction",
		appIntent:     appleAppIntent("Notes", "com.apple.Notes", "CreateTagLinkAction"),
		outputType:    Variable,
		parameters: []parameterDefinition{
			{
				name:      "name",
				key:       "name",
				validType: String,
				optional:  true,
			},
			{
				name:      "open",
				key:       "OpenWhenRun",
				validType: Bool,
				optional:  true,
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"emphasizeNotesSelection": {
		doc: selfDoc{
			title:       "Emphasize Notes Selection",
			description: "Applies an emphasis color to selected text in Notes.",
			category:    "documents",
			subcategory: "Notes",
		},
		appIdentifier: "com.apple.Notes",
		identifier:    "EmphasisLinkAction",
		appIntent:     appleAppIntent("Notes", "com.apple.Notes", "EmphasisLinkAction"),
		minVersion:    18,
		platformVersions: map[string]schema.PlatformVersionBounds{
			"ios":      {MinVersion: "18.0"},
			"macos":    {MinVersion: "15.0"},
			"visionos": {MinVersion: "2.0"},
		},
		parameters: []parameterDefinition{
			{
				name:      "color",
				key:       "emphasisColor",
				validType: String,
				enum:      "appleNotesEmphasisColor",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"openNotesView": {
		doc: selfDoc{
			title:       "Open Notes View",
			description: "Opens the selected Notes view.",
			category:    "documents",
			subcategory: "Notes",
		},
		appIdentifier: "com.apple.Notes",
		identifier:    "OpenAppLocationLinkAction",
		appIntent:     appleAppIntent("Notes", "com.apple.Notes", "OpenAppLocationLinkAction"),
		minVersion:    16,
		platformVersions: map[string]schema.PlatformVersionBounds{
			"ios":      {MinVersion: "16.0"},
			"macos":    {MinVersion: "13.0"},
			"visionos": {MinVersion: "1.0"},
		},
		parameters: []parameterDefinition{
			{
				name:      "target",
				key:       "target",
				validType: String,
				enum:      "appleNotesView",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"openNotesTopLevelFolder": {
		doc: selfDoc{
			title:       "Open Notes Top-Level Folder",
			description: "Opens a built-in top-level folder in Notes.",
			category:    "documents",
			subcategory: "Notes",
		},
		appIdentifier: "com.apple.Notes",
		identifier:    "OpenTopLevelFolderLinkAction",
		appIntent:     appleAppIntent("Notes", "com.apple.Notes", "OpenTopLevelFolderLinkAction"),
		minVersion:    18,
		platformVersions: map[string]schema.PlatformVersionBounds{
			"ios":      {MinVersion: "18.0"},
			"macos":    {MinVersion: "15.0"},
			"visionos": {MinVersion: "2.0"},
		},
		parameters: []parameterDefinition{
			{
				name:      "target",
				key:       "target",
				validType: String,
				enum:      "appleNotesTopLevelFolder",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"setNotesParagraphStyle": {
		doc: selfDoc{
			title:       "Set Notes Paragraph Style",
			description: "Changes the paragraph style of selected text in Notes.",
			category:    "documents",
			subcategory: "Notes",
		},
		appIdentifier: "com.apple.Notes",
		identifier:    "SetParagraphStyleLinkAction",
		appIntent:     appleAppIntent("Notes", "com.apple.Notes", "SetParagraphStyleLinkAction"),
		minVersion:    18,
		platformVersions: map[string]schema.PlatformVersionBounds{
			"ios":      {MinVersion: "18.0"},
			"macos":    {MinVersion: "15.0"},
			"visionos": {MinVersion: "2.0"},
		},
		parameters: []parameterDefinition{
			{
				name:      "style",
				key:       "paragraphStyle",
				validType: String,
				enum:      "appleNotesParagraphStyle",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"createShortcutsFolder": {
		doc: selfDoc{
			title:       "Create Shortcuts Folder",
			description: "Creates a folder in Shortcuts.",
			category:    "shortcuts",
		},
		appIdentifier: "com.apple.shortcuts",
		identifier:    "CreateFolderAction",
		appIntent:     appleAppIntent("Shortcuts", "com.apple.shortcuts", "CreateFolderAction"),
		outputType:    Variable,
		parameters: []parameterDefinition{
			{
				name:      "name",
				key:       "name",
				validType: String,
				optional:  true,
			},
			{
				name:      "open",
				key:       "OpenWhenRun",
				validType: Bool,
				optional:  true,
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"makeShortcut": {
		doc: selfDoc{
			title:       "Make Shortcut",
			description: "Creates a shortcut. The name may be omitted to use the native prompt.",
			category:    "shortcuts",
		},
		appIdentifier: "com.apple.shortcuts",
		identifier:    "CreateWorkflowAction",
		appIntent:     appleAppIntent("Shortcuts", "com.apple.shortcuts", "CreateWorkflowAction"),
		minVersion:    16.4,
		parameters: []parameterDefinition{
			{
				name:      "name",
				key:       "name",
				validType: String,
				optional:  true,
			},
			{
				name:         "open",
				key:          "OpenWhenRun",
				validType:    Bool,
				optional:     true,
				defaultValue: true,
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"changeVoiceMemoPlaybackSetting": {
		doc: selfDoc{
			title:       "Change Voice Memo Playback Setting",
			description: "Enables, disables, or toggles a Voice Memos playback setting.",
			category:    "media",
			subcategory: "Voice Memos",
		},
		appIdentifier: "com.apple.VoiceMemos",
		identifier:    "ChangeRecordingPlaybackSetting",
		appIntent:     appleAppIntent("Voice Memos", "com.apple.VoiceMemos", "ChangeRecordingPlaybackSetting"),
		parameters: []parameterDefinition{
			{
				name:      "changeOperation",
				key:       "changeOperation",
				validType: String,
				enum:      "appleAppIntentChangeOperation",
			},
			{
				name:      "setting",
				key:       "setting",
				validType: String,
				enum:      "appleVoiceMemoPlaybackSetting",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"deleteVoiceMemosFolders": newAppleVoiceMemosWorkflowAction("DeleteFolder"),
	"deleteVoiceMemos":        newAppleVoiceMemosWorkflowAction("DeleteRecording"),
	"openVoiceMemosFolder":    newAppleVoiceMemosWorkflowAction("OpenFolder"),
	"selectVoiceMemo":         newAppleVoiceMemosWorkflowAction("SelectRecording"),
	"createVoiceMemosFolder": {
		doc: selfDoc{
			title:       "Create Voice Memos Folder",
			description: "Creates a folder in Voice Memos.",
			category:    "media",
			subcategory: "Voice Memos",
		},
		appIdentifier: "com.apple.VoiceMemos",
		identifier:    "CreateFolder",
		appIntent:     appleAppIntent("Voice Memos", "com.apple.VoiceMemos", "CreateFolder"),
		outputType:    Variable,
		parameters: []parameterDefinition{
			{
				name:      "name",
				key:       "name",
				validType: String,
				optional:  true,
			},
			{
				name:      "showWhenRun",
				key:       "ShowWhenRun",
				validType: Bool,
				optional:  true,
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"searchVoiceMemos": {
		doc: selfDoc{
			title:       "Search Voice Memos",
			description: "Searches recordings in Voice Memos.",
			category:    "media",
			subcategory: "Voice Memos",
		},
		appIdentifier: "com.apple.VoiceMemos",
		identifier:    "SearchRecordings",
		appIntent:     appleAppIntent("Voice Memos", "com.apple.VoiceMemos", "SearchRecordings"),
		outputType:    Arr,
		parameters: []parameterDefinition{
			{
				name:      "search",
				key:       "searchPhrase",
				validType: String,
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
	},
	"transcribeText": {
		doc: selfDoc{
			title:       "Transcribe Audio",
			description: "Transcribes text from the provided audio.",
			category:    "text",
		},
		appIdentifier: "com.apple.ShortcutsActions",
		identifier:    "TranscribeAudioAction",
		appIntent:     transcribeAudioIntent,
		minVersion:    17,
		outputType:    String,
		parameters: []parameterDefinition{
			{
				name:      "audio",
				validType: Variable,
				key:       "audioFile",
			},
		},
	},
	"createAlarm": {
		doc: selfDoc{
			title:       "Create Alarm",
			description: "Creates an alarm at a specific time with a name, snooze allowance, and applicable weekdays.",
			category:    "calendar",
			subcategory: "Alarms",
		},
		appIdentifier: "com.apple.mobiletimer-framework",
		identifier:    "MobileTimerIntents.MTCreateAlarmIntent",
		parameters: []parameterDefinition{
			{
				name:      "name",
				validType: String,
				key:       "name",
			},
			{
				name:      "time",
				validType: String,
				key:       "dateComponents",
			},
			{
				name:         "allowsSnooze",
				validType:    Bool,
				key:          "allowsSnooze",
				defaultValue: true,
				optional:     true,
			},
			{
				name:      "repeatWeekdays",
				validType: Arr,
				optional:  true,
			},
		},
		appIntent: appleAppIntent("Clock", "com.apple.clock", "CreateAlarmIntent"),
		check: func(args []actionArgument, _ *actionDefinition) {
			if len(args) < 4 {
				return
			}

			var repeatDays = getArgValue(args[3])
			for _, day := range repeatDays.([]interface{}) {
				if !slices.Contains(weekdays, strings.ToLower(day.(string))) {
					parserError(fmt.Sprintf("Invalid repeat weekday for alarm '%s'", day))
				}
			}
		},
		appendParamsFunc: func(args []actionArgument) (params map[string]any) {
			if len(args) < 4 {
				return
			}

			var repeatDays = getArgValue(args[3])
			var repeats []map[string]any
			for _, day := range repeatDays.([]interface{}) {
				var dayStr = day.(string)
				var dayLower = strings.ToLower(dayStr)
				var dayCap = capitalize(dayStr)

				repeats = append(repeats, map[string]any{
					"identifier": dayLower,
					"value":      dayLower,
					"title": map[string]string{
						"key": dayCap,
					},
					"subtitle": map[string]string{
						"key": dayCap,
					},
				})
			}

			return map[string]any{
				"repeats": repeats,
			}
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			var params = action.WFWorkflowActionParameters
			arguments = append(arguments, decompValue(params["name"]), decompValue(params["dateComponents"]))
			var repeats, _ = params["repeats"].([]any)
			if params["allowsSnooze"] != nil {
				arguments = append(arguments, decompValue(params["allowsSnooze"]))
			} else if len(repeats) != 0 {
				arguments = append(arguments, "true")
			}
			if len(repeats) != 0 {
				var days []any
				for _, repeat := range repeats {
					days = append(days, repeat.(map[string]any)["identifier"])
				}
				arguments = append(arguments, decompValue(days))
			}
			return
		},
		emittedKeys: []string{"repeats"},
	},
	"deleteAlarm": {
		doc: selfDoc{
			title:       "Delete Alarm",
			description: "Deletes an alarm.",
			category:    "calendar",
			subcategory: "Alarms",
		},
		appIdentifier: "com.apple.clock",
		identifier:    "DeleteAlarmIntent",
		appIntent:     appleAppIntent("Clock", "com.apple.clock", "DeleteAlarmIntent"),
		parameters: []parameterDefinition{
			{
				name:      "alarm",
				validType: Variable,
				key:       "entities",
			},
		},
	},
	"turnOnAlarm": {
		doc: selfDoc{
			title:       "Turn On Alarm",
			description: "Turn on an alarm.",
			category:    "calendar",
			subcategory: "Alarms",
		},
		appIdentifier: "com.apple.mobiletimer-framework",
		identifier:    "MobileTimerIntents.MTToggleAlarmIntent",
		appIntent:     toggleAlarmIntent,
		parameters: []parameterDefinition{
			{
				name:      "alarm",
				validType: Variable,
				key:       "alarm",
			},
			{
				name:         "showWhenRun",
				validType:    Bool,
				key:          "ShowWhenRun",
				defaultValue: true,
				optional:     true,
			},
		},
		appendParams: map[string]any{
			"state": 1,
		},
		defaultAction: true,
	},
	"turnOffAlarm": {
		doc: selfDoc{
			title:       "Turn Off Alarm",
			description: "Turn off an alarm.",
			category:    "calendar",
			subcategory: "Alarms",
		},
		appIdentifier: "com.apple.mobiletimer-framework",
		identifier:    "MobileTimerIntents.MTToggleAlarmIntent",
		appIntent:     toggleAlarmIntent,
		parameters: []parameterDefinition{
			{
				name:      "alarm",
				validType: Variable,
				key:       "alarm",
			},
			{
				name:         "showWhenRun",
				validType:    Bool,
				key:          "ShowWhenRun",
				defaultValue: true,
				optional:     true,
			},
		},
		appendParams: map[string]any{
			"state": 0,
		},
	},
	"toggleAlarm": {
		doc: selfDoc{
			title:       "Toggle Alarm",
			description: "Toggle an alarm.",
			category:    "calendar",
			subcategory: "Alarms",
		},
		parameters: []parameterDefinition{
			{
				name:      "alarm",
				validType: Variable,
				key:       "alarm",
			},
			{
				name:         "showWhenRun",
				validType:    Bool,
				key:          "ShowWhenRun",
				defaultValue: true,
				optional:     true,
			},
		},
		appIntent: toggleAlarmIntent,
		appendParams: map[string]any{
			"operation": "Toggle",
		},
	},
	"setSilentMode": {
		doc: selfDoc{
			title:       "Set Silent Mode",
			description: "Turns silent mode on or off.",
			category:    "settings",
			subcategory: "Silent Mode",
		},
		appIdentifier: "com.apple.ShortcutsActions",
		identifier:    "SetSilentModeAction",
		appIntent:     setSilentModeIntent,
		parameters: []parameterDefinition{
			{
				name:      "state",
				validType: Integer,
				key:       "state",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any {
			params := map[string]any{"operation": "turn"}
			maps.Copy(params, actionInstanceUUID())
			return params
		},
		emittedKeys: []string{"operation", "UUID"},
	},
	"searchSpotlight": {
		doc: selfDoc{
			title:       "Search Spotlight",
			description: "Opens Spotlight search, optionally with search criteria.",
			category:    "device",
			subcategory: "Spotlight",
		},
		appIdentifier: "com.apple.Spotlight",
		identifier:    "SearchSpotlightIntent",
		appIntent:     searchSpotlightIntent,
		parameters: []parameterDefinition{
			{
				name:      "criteria",
				validType: String,
				key:       "criteria",
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any {
			return actionInstanceUUID()
		},
		emittedKeys: []string{"UUID"},
	},
	"createRemindersList": {
		doc: selfDoc{
			title:       "Create Reminders List",
			description: "Creates a new list in Reminders.",
			category:    "calendar",
			subcategory: "Reminders",
		},
		appIdentifier: "com.apple.reminders",
		identifier:    "TTRCreateListAppIntent",
		appIntent:     createRemindersListIntent,
		parameters: []parameterDefinition{
			{name: "name", key: "name", validType: String, optional: true},
			{name: "type", key: "type", validType: String, enum: "remindersListKind", optional: true},
			{name: "group", key: "group", validType: Variable, optional: true},
			{name: "open", key: "OpenWhenRun", validType: Bool, optional: true},
		},
		appendParamsFunc: func([]actionArgument) map[string]any {
			return actionInstanceUUID()
		},
		emittedKeys: []string{"UUID"},
	},
	"startStopwatch": {
		doc: selfDoc{
			title:       "Start Stopwatch",
			description: "Starts the stopwatch.",
			category:    "calendar",
			subcategory: "Stopwatch",
		},
		appIdentifier: "com.apple.clock",
		identifier:    "StartStopwatchIntent",
		appIntent:     startStopwatchIntent,
		appendParamsFunc: func([]actionArgument) map[string]any {
			return actionInstanceUUID()
		},
		emittedKeys: []string{"UUID"},
	},
	"stopStopwatch": {
		doc: selfDoc{
			title:       "Stop Stopwatch",
			description: "Stops the stopwatch.",
			category:    "calendar",
			subcategory: "Stopwatch",
		},
		appIdentifier: "com.apple.clock",
		identifier:    "StopStopwatchIntent",
		appIntent:     stopStopwatchIntent,
		appendParamsFunc: func([]actionArgument) map[string]any {
			return actionInstanceUUID()
		},
		emittedKeys: []string{"UUID"},
	},
	"startNotesAudioRecording": {
		doc: selfDoc{
			title:       "Start Audio Recording",
			description: "Opens the audio details screen to record audio in Notes.",
			category:    "documents",
			subcategory: "Notes",
		},
		appIdentifier: "com.apple.Notes",
		identifier:    "StartRecordingLinkAction",
		appIntent:     startNotesAudioRecordingIntent,
		appendParamsFunc: func([]actionArgument) map[string]any {
			return actionInstanceUUID()
		},
		emittedKeys: []string{"UUID"},
	},
	"recordVoiceMemo": {
		doc: selfDoc{
			title:       "Create Recording",
			description: "Creates a new recording in Voice Memos.",
			category:    "media",
			subcategory: "Voice Memos",
		},
		appIdentifier: "com.apple.VoiceMemos",
		identifier:    "RecordVoiceMemoIntent",
		appIntent:     recordVoiceMemoIntent,
		parameters: []parameterDefinition{
			{
				name:      "name",
				validType: String,
				key:       "name",
				optional:  true,
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any {
			return actionInstanceUUID()
		},
		emittedKeys: []string{"UUID"},
	},
	"stopVoiceMemoRecording": {
		doc: selfDoc{
			title:       "Stop Recording",
			description: "Stops the current recording in Voice Memos.",
			category:    "media",
			subcategory: "Voice Memos",
		},
		appIdentifier: "com.apple.VoiceMemos",
		identifier:    "StopRecording",
		appIntent:     stopVoiceMemoRecordingIntent,
		appendParamsFunc: func([]actionArgument) map[string]any {
			return actionInstanceUUID()
		},
		emittedKeys: []string{"UUID"},
	},
	"playVoiceMemo": {
		doc: selfDoc{
			title:       "Play Recording",
			description: "Plays a recording in Voice Memos.",
			category:    "media",
			subcategory: "Voice Memos",
		},
		appIdentifier: "com.apple.VoiceMemos",
		identifier:    "PlaybackVoiceMemoIntent",
		appIntent:     playVoiceMemoIntent,
		parameters: []parameterDefinition{
			{
				name:      "playbackType",
				validType: String,
				key:       "playbackType",
				optional:  true,
			},
			{
				name:      "recording",
				validType: Variable,
				key:       "entity",
				optional:  true,
			},
		},
		appendParamsFunc: func([]actionArgument) map[string]any {
			return actionInstanceUUID()
		},
		emittedKeys: []string{"UUID"},
	},
	"playAudiobook": {
		doc: selfDoc{
			title:       "Play Audiobook",
			description: "Plays an audiobook in Books. `target` is expected to be a book or audiobook reference.",
			category:    "documents",
			subcategory: "Books",
		},
		appIdentifier: "com.apple.iBooksX",
		identifier:    "PlayAudiobookIntent",
		appIntent:     playAudiobookIntent,
		parameters: []parameterDefinition{
			{
				name:      "target",
				validType: Variable,
				key:       "target",
				optional:  true,
			},
			{name: "mode", key: "mode", validType: String, enum: "bookTargetMode", optional: true},
		},
		appendParamsFunc: func([]actionArgument) map[string]any {
			return actionInstanceUUID()
		},
		emittedKeys: []string{"UUID"},
	},
	"openBook": {
		doc: selfDoc{
			title:       "Open Book",
			description: "Opens a book in Books. `target` is expected to be a book reference.",
			category:    "documents",
			subcategory: "Books",
		},
		appIdentifier: "com.apple.iBooksX",
		identifier:    "OpenBookIntent",
		appIntent:     openBookIntent,
		parameters: []parameterDefinition{
			{
				name:      "target",
				validType: Variable,
				key:       "target",
				optional:  true,
			},
			{name: "mode", key: "mode", validType: String, enum: "bookTargetMode", optional: true},
		},
		appendParamsFunc: func([]actionArgument) map[string]any {
			return actionInstanceUUID()
		},
		emittedKeys: []string{"UUID"},
	},
	"emailAddress": {
		doc: selfDoc{
			title:       "Email Address",
			description: "Create an email address value.",
			category:    "contacts",
			subcategory: "Email",
		},
		identifier: "email",
		parameters: []parameterDefinition{
			{
				name:      "email",
				validType: String,
				infinite:  true,
			},
		},
		check: func(args []actionArgument, _ *actionDefinition) {
			checkVariadicVariableMixture(args)
		},
		makeParams: func(args []actionArgument) map[string]any {
			return makeVariadicContactValue("WFEmailAddress", emailAddress, args)
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			return decompContactValue(action, "WFEmailAddress", emailAddress)
		},
		emittedKeys: []string{"WFEmailAddress"},
	},
	"phoneNumber": {
		doc: selfDoc{
			title:       "Phone Number",
			description: "Create a phone number value.",
			category:    "contacts",
			subcategory: "Phone",
		},
		parameters: []parameterDefinition{
			{
				name:      "number",
				validType: String,
				infinite:  true,
			},
		},
		check: func(args []actionArgument, _ *actionDefinition) {
			checkVariadicVariableMixture(args)
		},
		makeParams: func(args []actionArgument) map[string]any {
			return makeVariadicContactValue("WFPhoneNumber", phoneNumber, args)
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			return decompContactValue(action, "WFPhoneNumber", phoneNumber)
		},
		emittedKeys: []string{"WFPhoneNumber"},
	},
	"newContact": {
		doc: selfDoc{
			title:       "Add New Contact",
			description: "Create a new contact.",
			category:    "contacts",
		},
		identifier: "addnewcontact",
		parameters: []parameterDefinition{
			{
				name:      "firstName",
				validType: String,
				key:       "WFContactFirstName",
			},
			{
				name:      "lastName",
				validType: String,
				key:       "WFContactLastName",
			},
			{
				name:      "phoneNumber",
				validType: String,
			},
			{
				name:      "emailAddress",
				validType: String,
			},
			{
				name:      "company",
				validType: String,
				key:       "WFContactCompany",
			},
			{
				name:      "notes",
				validType: String,
				key:       "WFContactNotes",
			},
			{
				name:         "prompt",
				validType:    Bool,
				key:          "ShowWhenRun",
				defaultValue: true,
				optional:     true,
			},
			{
				name:      "photo",
				validType: Variable,
				key:       "WFContactPhoto",
				optional:  true,
			},
		},
		appendParamsFunc: func(args []actionArgument) (params map[string]any) {
			params = make(map[string]any)
			if len(args) >= 3 {
				if args[2].valueType == Variable {
					params["WFContactPhoneNumbers"] = argumentValue(args, 2)
				} else {
					params["WFContactPhoneNumbers"] = contactValue(phoneNumber, []actionArgument{args[2]})
				}
			}

			if len(args) >= 4 {
				if args[3].valueType == Variable {
					params["WFContactEmails"] = argumentValue(args, 3)
				} else {
					params["WFContactEmails"] = contactValue(emailAddress, []actionArgument{args[3]})
				}
			}

			return
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			params := action.WFWorkflowActionParameters
			arguments = append(arguments, decompValue(params["WFContactFirstName"]))
			arguments = append(arguments, decompValue(params["WFContactLastName"]))
			phoneArgs := decompContactValue(action, "WFContactPhoneNumbers", phoneNumber)
			if len(phoneArgs) > 0 {
				arguments = append(arguments, phoneArgs[0])
			} else {
				arguments = append(arguments, `""`)
			}
			emailArgs := decompContactValue(action, "WFContactEmails", emailAddress)
			if len(emailArgs) > 0 {
				arguments = append(arguments, emailArgs[0])
			} else {
				arguments = append(arguments, `""`)
			}
			arguments = append(arguments, decompValue(params["WFContactCompany"]))
			arguments = append(arguments, decompValue(params["WFContactNotes"]))
			if params["ShowWhenRun"] != nil {
				arguments = append(arguments, decompValue(params["ShowWhenRun"]))
			}
			if params["WFContactPhoto"] != nil {
				if params["ShowWhenRun"] == nil {
					arguments = append(arguments, "false")
				}
				arguments = append(arguments, decompValue(params["WFContactPhoto"]))
			}
			return
		},
		emittedKeys: []string{"WFContactPhoneNumbers", "WFContactEmails"},
	},
	"labelFile": {
		doc: selfDoc{
			title:       "Label File",
			description: "Label a file.",
			category:    "documents",
			subcategory: "Files & Folders",
		},
		identifier: "file.label",
		parameters: []parameterDefinition{
			{
				name:      "file",
				validType: Variable,
				key:       "WFInput",
			},
			{
				name:      "color",
				validType: String,
				optional:  false,
				enum:      "fileLabel",
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return map[string]any{}
			}

			var color = strings.ToLower(getArgValue(args[1]).(string))

			return map[string]any{
				"WFLabelColorNumber": fileLabelsMap[color],
			}
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			arguments = append(arguments, decompValue(action.WFWorkflowActionParameters["WFInput"]))
			colorNum := action.WFWorkflowActionParameters["WFLabelColorNumber"]
			colorName := "red"
			for k, v := range fileLabelsMap {
				if fmt.Sprint(v) == fmt.Sprint(colorNum) {
					colorName = k
					break
				}
			}
			arguments = append(arguments, fmt.Sprintf("%q", colorName))
			return
		},
		emittedKeys: []string{"WFLabelColorNumber"},
	},
	"editEvent": {
		doc: selfDoc{
			title:       "Edit Event",
			description: "Edit a detail of an event. Provide an event, a detail to modify, and a new value for that detail.",
			category:    "calendar",
			subcategory: "Calendars",
		},
		identifier: "setters.calendarevents",
		parameters: []parameterDefinition{
			{
				name:      "event",
				validType: Variable,
				key:       "WFInput",
			},
			{
				name:      "detail",
				validType: String,
				key:       "WFContentItemPropertyName",
				enum:      "editEventDetail",
			},
			{
				name:      "newValue",
				validType: Variable,
				key:       "WFCalendarEventContentItemStartDate",
				optional:  true,
			},
			{
				name:      "mode",
				validType: String,
				key:       "Mode",
				enum:      "setterMode",
				optional:  true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			params := map[string]any{
				"Mode":       "Set",
				"ValueLabel": true,
			}
			if len(args) < 2 {
				return params
			}
			detail := fmt.Sprint(getArgValue(args[1]))

			// Detail validation must happen before Set/Remove mode branching
			switch detail {
			case "Start Date", "End Date", "Is All Day", "Location", "Duration", "My Status", "Attendees", "URL", "Title", "Notes", "Attachments":
				params["WFContentItemPropertyName"] = detail
			default:
				if detail != "" && detail != "<nil>" {
					panic(fmt.Sprintf("invalid detail property %q for editEvent; valid choices: Start Date, End Date, Is All Day, Location, Duration, My Status, Attendees, URL, Title, Notes, Attachments", detail))
				}
			}

			mode := "Set"
			if len(args) >= 4 && args[3].value != nil && args[3].valueType != Nil {
				modeStr := fmt.Sprint(getArgValue(args[3]))
				if strings.EqualFold(modeStr, "Remove") {
					mode = "Remove"
				} else if strings.EqualFold(modeStr, "Set") {
					mode = "Set"
				} else {
					panic(fmt.Sprintf("invalid setter mode %q for editEvent; valid choices: Set, Remove", modeStr))
				}
			} else if len(args) == 3 && strings.EqualFold(fmt.Sprint(getArgValue(args[2])), "Remove") {
				mode = "Remove"
			}

			if mode == "Remove" {
				params["Mode"] = "Remove"
				delete(params, "ValueLabel")
				if len(args) >= 3 && (len(args) >= 4 || !strings.EqualFold(fmt.Sprint(getArgValue(args[2])), "Remove")) && args[2].value != nil && args[2].valueType != Nil {
					params["RemoveSpecifiedValue"] = setterArgValue(args[2])
				}
				return params
			}

			var val any
			if len(args) >= 3 {
				val = setterArgValue(args[2])
			}
			switch detail {
			case "Start Date":
				params["WFCalendarEventContentItemStartDate"] = val
			case "End Date":
				params["WFCalendarEventContentItemEndDate"] = val
			case "Is All Day":
				params["WFCalendarEventContentItemIsAllDay"] = val
			case "Location":
				params["WFCalendarEventContentItemLocation"] = val
			case "Duration":
				params["WFCalendarEventContentItemDuration"] = val
			case "My Status":
				params["WFCalendarEventContentItemMyStatus"] = val
			case "Attendees":
				params["WFCalendarEventContentItemAttendees"] = val
			case "URL":
				params["WFCalendarEventContentItemURL"] = val
			case "Title":
				params["WFCalendarEventContentItemTitle"] = val
			case "Notes":
				params["WFCalendarEventContentItemNotes"] = val
			case "Attachments":
				params["WFCalendarEventContentItemAttachments"] = val
			}
			return params
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			params := action.WFWorkflowActionParameters
			arguments = append(arguments, decompValue(params["WFInput"]))
			detail, _ := params["WFContentItemPropertyName"].(string)
			arguments = append(arguments, fmt.Sprintf("%q", detail))
			mode, _ := params["Mode"].(string)
			if strings.EqualFold(mode, "Remove") {
				if remVal, ok := params["RemoveSpecifiedValue"]; ok && remVal != nil {
					arguments = append(arguments, decompValue(remVal))
				}
				arguments = append(arguments, `"Remove"`)
				return
			}
			keyMap := map[string]string{
				"Start Date":  "WFCalendarEventContentItemStartDate",
				"End Date":    "WFCalendarEventContentItemEndDate",
				"Is All Day":  "WFCalendarEventContentItemIsAllDay",
				"Location":    "WFCalendarEventContentItemLocation",
				"Duration":    "WFCalendarEventContentItemDuration",
				"My Status":   "WFCalendarEventContentItemMyStatus",
				"Attendees":   "WFCalendarEventContentItemAttendees",
				"URL":         "WFCalendarEventContentItemURL",
				"Title":       "WFCalendarEventContentItemTitle",
				"Notes":       "WFCalendarEventContentItemNotes",
				"Attachments": "WFCalendarEventContentItemAttachments",
			}
			if valKey, ok := keyMap[detail]; ok {
				if val, exists := params[valKey]; exists && val != nil {
					arguments = append(arguments, decompValue(val))
				}
			}
			if mode != "" && (len(arguments) >= 3 || !strings.EqualFold(mode, "Set")) {
				arguments = append(arguments, fmt.Sprintf("%q", mode))
			}
			return
		},
		emittedKeys: []string{
			"Mode",
			"ValueLabel",
			"RemoveSpecifiedValue",
			"WFCalendarEventContentItemStartDate",
			"WFCalendarEventContentItemEndDate",
			"WFCalendarEventContentItemIsAllDay",
			"WFCalendarEventContentItemLocation",
			"WFCalendarEventContentItemDuration",
			"WFCalendarEventContentItemMyStatus",
			"WFCalendarEventContentItemAttendees",
			"WFCalendarEventContentItemURL",
			"WFCalendarEventContentItemTitle",
			"WFCalendarEventContentItemNotes",
			"WFCalendarEventContentItemAttachments",
		},
	},
	"editReminder": {
		doc: selfDoc{
			title:       "Edit Reminder",
			description: "Edit a detail of a reminder. Provide a reminder, a detail to modify, and a new value for that detail.",
			category:    "calendar",
			subcategory: "Reminders",
		},
		identifier: "setters.reminders",
		parameters: []parameterDefinition{
			{
				name:      "reminder",
				validType: Variable,
				key:       "WFInput",
			},
			{
				name:      "detail",
				validType: String,
				key:       "WFContentItemPropertyName",
				enum:      "editReminderDetail",
			},
			{
				name:      "newValue",
				validType: Variable,
				key:       "WFReminderContentItemTitle",
				optional:  true,
			},
			{
				name:      "mode",
				validType: String,
				key:       "Mode",
				enum:      "setterMode",
				optional:  true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			params := map[string]any{
				"Mode":       "Set",
				"ValueLabel": true,
			}
			if len(args) < 2 {
				return params
			}
			detail := fmt.Sprint(getArgValue(args[1]))

			// Detail validation must happen before Set/Remove mode branching
			switch detail {
			case "Title", "List", "Due Date", "Priority", "Is Completed", "Notes", "URL", "Is Flagged", "Images", "Parent Reminder", "Tags", "When Messaging", "Subtasks":
				params["WFContentItemPropertyName"] = detail
			default:
				if detail != "" && detail != "<nil>" {
					panic(fmt.Sprintf("invalid detail property %q for editReminder; valid choices: Title, List, Due Date, Priority, Is Completed, Notes, URL, Is Flagged, Images, Parent Reminder, Tags, When Messaging, Subtasks", detail))
				}
			}

			mode := "Set"
			if len(args) >= 4 && args[3].value != nil && args[3].valueType != Nil {
				modeStr := fmt.Sprint(getArgValue(args[3]))
				if strings.EqualFold(modeStr, "Remove") {
					mode = "Remove"
				} else if strings.EqualFold(modeStr, "Set") {
					mode = "Set"
				} else {
					panic(fmt.Sprintf("invalid setter mode %q for editReminder; valid choices: Set, Remove", modeStr))
				}
			} else if len(args) == 3 && strings.EqualFold(fmt.Sprint(getArgValue(args[2])), "Remove") {
				mode = "Remove"
			}

			if mode == "Remove" {
				params["Mode"] = "Remove"
				delete(params, "ValueLabel")
				if len(args) >= 3 && (len(args) >= 4 || !strings.EqualFold(fmt.Sprint(getArgValue(args[2])), "Remove")) && args[2].value != nil && args[2].valueType != Nil {
					params["RemoveSpecifiedValue"] = setterArgValue(args[2])
				}
				return params
			}

			var val any
			if len(args) >= 3 {
				val = setterArgValue(args[2])
			}
			switch detail {
			case "Title":
				params["WFReminderContentItemTitle"] = val
			case "List":
				params["WFReminderContentItemList"] = val
			case "Due Date":
				params["WFReminderContentItemDueDate"] = val
			case "Priority":
				params["WFReminderContentItemPriority"] = val
			case "Is Completed":
				params["WFReminderContentItemIsCompleted"] = val
			case "Notes":
				params["WFReminderContentItemNotes"] = val
			case "URL":
				params["WFReminderContentItemURL"] = val
			case "Is Flagged":
				params["WFReminderContentItemIsFlagged"] = val
			case "Images":
				params["WFReminderContentItemImages"] = val
			case "Parent Reminder":
				params["WFReminderContentItemParentReminder"] = val
			case "Tags":
				params["WFReminderContentItemTags"] = val
			case "When Messaging":
				params["WFReminderContentItemWhenMessagingPerson"] = val
			case "Subtasks":
				params["WFReminderContentItemSubtasks"] = val
			}
			return params
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			params := action.WFWorkflowActionParameters
			arguments = append(arguments, decompValue(params["WFInput"]))
			detail, _ := params["WFContentItemPropertyName"].(string)
			arguments = append(arguments, fmt.Sprintf("%q", detail))
			mode, _ := params["Mode"].(string)
			if strings.EqualFold(mode, "Remove") {
				if remVal, ok := params["RemoveSpecifiedValue"]; ok && remVal != nil {
					arguments = append(arguments, decompValue(remVal))
				}
				arguments = append(arguments, `"Remove"`)
				return
			}
			keyMap := map[string]string{
				"Title":           "WFReminderContentItemTitle",
				"List":            "WFReminderContentItemList",
				"Due Date":        "WFReminderContentItemDueDate",
				"Priority":        "WFReminderContentItemPriority",
				"Is Completed":    "WFReminderContentItemIsCompleted",
				"Notes":           "WFReminderContentItemNotes",
				"URL":             "WFReminderContentItemURL",
				"Is Flagged":      "WFReminderContentItemIsFlagged",
				"Images":          "WFReminderContentItemImages",
				"Parent Reminder": "WFReminderContentItemParentReminder",
				"Tags":            "WFReminderContentItemTags",
				"When Messaging":  "WFReminderContentItemWhenMessagingPerson",
				"Subtasks":        "WFReminderContentItemSubtasks",
			}
			if valKey, ok := keyMap[detail]; ok {
				if val, exists := params[valKey]; exists && val != nil {
					arguments = append(arguments, decompValue(val))
				}
			}
			if mode != "" && (len(arguments) >= 3 || !strings.EqualFold(mode, "Set")) {
				arguments = append(arguments, fmt.Sprintf("%q", mode))
			}
			return
		},
		emittedKeys: []string{
			"Mode",
			"ValueLabel",
			"RemoveSpecifiedValue",
			"WFReminderContentItemTitle",
			"WFReminderContentItemList",
			"WFReminderContentItemDueDate",
			"WFReminderContentItemPriority",
			"WFReminderContentItemIsCompleted",
			"WFReminderContentItemNotes",
			"WFReminderContentItemURL",
			"WFReminderContentItemIsFlagged",
			"WFReminderContentItemImages",
			"WFReminderContentItemParentReminder",
			"WFReminderContentItemTags",
			"WFReminderContentItemWhenMessagingPerson",
			"WFReminderContentItemSubtasks",
		},
	},
	"filterFiles": {
		doc: selfDoc{
			title:       "Filter Files",
			description: "Filter the provided files with various filters.",
			category:    "documents",
			subcategory: "Files & Folders",
		},
		identifier: "filter.files",
		parameters: []parameterDefinition{
			{
				name:      "files",
				validType: Variable,
				key:       "WFContentItemInputParameter",
			},
			{
				name:      "filter",
				validType: Variable,
				key:       "WFContentItemFilter",
				optional:  true,
			},
			{
				name:      "limit",
				validType: Integer,
				key:       "WFContentItemLimitNumber",
				optional:  true,
			},
			{
				name:      "sortBy",
				validType: String,
				key:       "WFContentItemSortProperty",
				enum:      "filesSortBy",
				optional:  true,
			},
			{
				name:      "orderBy",
				validType: String,
				key:       "WFContentItemSortOrder",
				enum:      "fileOrderings",
				optional:  true,
			},
		},
		appendParamsFunc: func(args []actionArgument) (params map[string]any) {
			params = make(map[string]any)
			if len(args) > 2 && args[2].value != nil && args[2].valueType != Nil {
				params["WFContentItemLimitEnabled"] = true
			}
			return params
		},
		emittedKeys: []string{"WFContentItemLimitEnabled", "WFCompoundType"},
	},
	"getPDFText": {
		doc: selfDoc{
			title:       "Get PDF Text",
			description: "Get text from PDF.",
			category:    "pdf",
		},
		identifier: "gettextfrompdf",
		parameters: []parameterDefinition{
			{
				name:      "pdfFile",
				validType: Variable,
				key:       "WFInput",
			},
			{
				name:         "richText",
				validType:    Bool,
				defaultValue: false,
				optional:     true,
			},
			{
				name:         "combinePages",
				validType:    Bool,
				key:          "WFCombinePages",
				defaultValue: true,
				optional:     true,
			},
			{
				name:      "headerText",
				validType: String,
				key:       "WFGetTextFromPDFPageHeader",
				optional:  true,
			},
			{
				name:      "footerText",
				validType: String,
				key:       "WFGetTextFromPDFPageFooter",
				optional:  true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return map[string]any{}
			}

			if len(args) > 1 && args[1].value != nil {
				if richText, ok := getArgValue(args[1]).(bool); ok && richText {
					return map[string]any{
						"WFGetTextFromPDFTextType": "Rich Text",
					}
				}
			}

			return map[string]any{
				"WFGetTextFromPDFTextType": "Text",
			}
		},
		emittedKeys: []string{"WFGetTextFromPDFTextType"},
	},
	"containsText": {
		doc: selfDoc{
			title:       "Contains Text",
			description: "Uses Match Text to check if text is within subject.",
			category:    "text",
			subcategory: "Text Editing",
		},
		identifier: "text.match",
		parameters: []parameterDefinition{
			{
				name:      "subject",
				validType: String,
				key:       "text",
			},
			{
				name:      "text",
				key:       "WFMatchTextPattern",
				validType: String,
			},
			{
				name:         "caseSensitive",
				validType:    Bool,
				key:          "WFMatchTextCaseSensitive",
				defaultValue: true,
				optional:     true,
			},
		},
		check: func(args []actionArgument, _ *actionDefinition) {
			var textArg = args[1]
			if textArg.valueType == Variable {
				args[1] = actionArgument{
					valueType: String,
					value:     fmt.Sprintf("^{%s}", textArg.value),
				}
			} else {
				args[1].value = fmt.Sprintf("^%s", textArg.value)
			}
		},
	},
	"getInstapaperBookmarks": newGetInstapaperBookmarksAction(),
	"addToInstapaper":        newAddToInstapaperAction(),
	"postToTumblr":           newPostToTumblrAction(),
	"postToWordPress":        newPostToWordPressAction(),
	"getDropboxFile":         newGetDropboxFileAction(),
	"appendToDropboxFile":    newAppendToDropboxFileAction(),
	"createDropboxFolder":    newCreateDropboxFolderAction(),
	"uploadToImgur":          newUploadToImgurAction(),
	"createEvernoteNote":     newCreateEvernoteNoteAction(),
	"appendToEvernote":       newAppendToEvernoteAction(),
	"getEvernoteNotes":       newGetEvernoteNotesAction(),
	"getEvernoteNoteLink":    newGetEvernoteNoteLinkAction(),
	"deleteEvernoteNotes":    newDeleteEvernoteNotesAction(),
	"createTrelloBoard":      newCreateTrelloBoardAction(),
	"createTrelloList":       newCreateTrelloListAction(),
	"addTrelloCard":          newAddTrelloCardAction(),
	"getTrelloItems":         newGetTrelloItemsAction(),
	"getDetailsOfTrelloItem": newGetDetailsOfTrelloItemAction(),
	"getFileFromFolder": {
		doc: selfDoc{
			title:       "Get File From Folder",
			description: "Get a file from a folder. Prepend path with a `~` to access the home folder on macOS.",
			category:    "documents",
			subcategory: "Files & Folders",
		},
		identifier: "documentpicker.open",
		parameters: []parameterDefinition{
			{
				name:      "folder",
				validType: String,
			},
			{
				name:      "path",
				validType: String,
				key:       "WFGetFilePath",
			},
			{
				name:         "errorIfNotFound",
				validType:    Bool,
				key:          "WFFileErrorIfNotFound",
				defaultValue: true,
				optional:     true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return map[string]any{}
			}
			var folderPath = getArgValue(args[0])
			var pathParts = strings.Split(folderPath.(string), "/")
			var fileLocationType = pathParts[0]

			var filename = end(pathParts)
			// Shortcuts stores the subpath relative to the location root, with every
			// folder on the way: only the last one names a different folder.
			folderPath = strings.Trim(strings.Join(pathParts[1:], "/"), "/")
			var fileLocation = map[string]any{
				"relativeSubpath": folderPath,
			}

			if fileLocationType == "~" {
				fileLocation["WFFileLocationType"] = "Home"
			}

			return map[string]any{
				"WFFile": map[string]any{
					"fileLocation": fileLocation,
					"filename":     filename,
					"displayName":  filename,
				},
			}
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			params := action.WFWorkflowActionParameters
			folder := ""
			if wfFile, ok := params["WFFile"].(map[string]any); ok {
				fn, _ := wfFile["filename"].(string)
				var sub string
				var locType string
				if fl, ok := wfFile["fileLocation"].(map[string]any); ok {
					sub, _ = fl["relativeSubpath"].(string)
					locType, _ = fl["WFFileLocationType"].(string)
				}
				var parts []string
				if locType == "Home" {
					parts = append(parts, "~")
				} else if sub != "" {
					// The first part names the location, which is only read when it is the home folder.
					// A folder without a path to it is only its name.
					parts = append(parts, "Shortcuts")
				}
				if sub != "" {
					parts = append(parts, sub)
				}
				if fn != "" && sub != fn && !strings.HasSuffix(sub, "/"+fn) {
					parts = append(parts, fn)
				}
				folder = strings.Join(parts, "/")
			}
			arguments = append(arguments, fmt.Sprintf("%q", folder))
			arguments = append(arguments, decompValue(params["WFGetFilePath"]))
			if params["WFFileErrorIfNotFound"] != nil {
				arguments = append(arguments, decompValue(params["WFFileErrorIfNotFound"]))
			}
			return
		},
		emittedKeys: []string{"WFFile"},
	},
	"splitText": {
		doc: selfDoc{
			title:       "Split Text",
			description: "Split text by a separator.",
			category:    "text",
			subcategory: "Text Editing",
		},
		identifier: "text.split",
		parameters: []parameterDefinition{
			{
				name:      "text",
				key:       "text",
				validType: String,
			},
			{
				name:         "separator",
				validType:    String,
				defaultValue: "\n",
			},
		},
		appendParamsFunc: textParts,
		decomp:           decompTextParts,
		outputType:       Arr,
		emittedKeys:      []string{"Show-text", "WFTextSeparator", "WFTextCustomSeparator"},
	},
	"joinText": {
		doc: selfDoc{
			title:       "Join Text",
			description: "Join text by a combiner.",
			category:    "text",
			subcategory: "Text Editing",
		},
		identifier: "text.combine",
		parameters: []parameterDefinition{
			{
				name:      "text",
				key:       "text",
				validType: Variable,
			},
			{
				name:         "glue",
				validType:    String,
				defaultValue: "\n",
			},
		},
		appendParamsFunc: textParts,
		decomp:           decompTextParts,
		outputType:       String,
		emittedKeys:      []string{"Show-text", "WFTextSeparator", "WFTextCustomSeparator"},
	},
	"url": {
		doc: selfDoc{
			title:       "URL",
			description: "Create a URL value.",
			category:    "web",
			subcategory: "URLs",
		},
		parameters: []parameterDefinition{
			{
				name:      "url",
				validType: String,
				infinite:  true,
			},
		},
		makeParams: func(args []actionArgument) map[string]any {
			var urlItems []any
			for _, item := range args {
				urlItems = append(urlItems, paramValue(item, String))
			}

			return map[string]any{
				"Show-WFURLActionURL": true,
				"WFURLActionURL":      urlItems,
			}
		},
		decomp:      decompInfiniteURLAction,
		emittedKeys: []string{"Show-WFURLActionURL", "WFURLActionURL"},
	},
	"addToReadingList": {
		doc: selfDoc{
			title:       "Add to Reading List",
			description: "Add a link to the reading list.",
			category:    "web",
			subcategory: "Safari",
		},
		identifier: "readinglist",
		parameters: []parameterDefinition{
			{
				name:      "url",
				validType: String,
				infinite:  true,
			},
		},
		makeParams: func(args []actionArgument) map[string]any {
			var urlItems []any
			for _, item := range args {
				urlItems = append(urlItems, paramValue(item, String))
			}

			return map[string]any{
				"Show-WFURLActionURL": true,
				"WFURL":               urlItems,
			}
		},
		decomp:      decompInfiniteURLAction,
		emittedKeys: []string{"Show-WFURLActionURL", "WFURL"},
	},
	"prompt": {
		doc: selfDoc{
			title:       "Ask for Input",
			description: "Ask for input with prompt, with optional inputType and defaultValue.",
			category:    "basic",
			subcategory: "Notifications",
		},
		identifier: "ask",
		parameters: []parameterDefinition{
			{
				name:      "prompt",
				validType: String,
				key:       "WFAskActionPrompt",
			},
			{
				name:         "inputType",
				validType:    String,
				key:          "WFInputType",
				enum:         "inputType",
				optional:     true,
				defaultValue: "Text",
			},
			{
				name:      "defaultValue",
				validType: String,
				optional:  true,
			},
			{
				name:         "multiline",
				validType:    Bool,
				key:          "WFAllowsMultilineText",
				optional:     true,
				defaultValue: true,
			},
			{
				name:         "allowsDecimal",
				validType:    Bool,
				key:          "WFAskActionAllowsDecimalNumbers",
				optional:     true,
				defaultValue: true,
			},
			{
				name:         "allowsNegative",
				validType:    Bool,
				key:          "WFAskActionAllowsNegativeNumbers",
				optional:     true,
				defaultValue: true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) < 3 || args[2].valueType == Nil || args[2].value == nil {
				return map[string]any{}
			}
			val := argumentValue(args, 2)
			switch getArgValue(args[1]) {
			case "Number":
				return map[string]any{
					"WFAskActionDefaultAnswerNumber": paramValue(args[2], Integer),
				}
			case "URL":
				return map[string]any{
					"WFAskActionDefaultAnswerURL": val,
				}
			case "Date":
				return map[string]any{
					"WFAskActionDefaultAnswerDate": val,
				}
			case "Time":
				return map[string]any{
					"WFAskActionDefaultAnswerTime": val,
				}
			case "Date and Time":
				return map[string]any{
					"WFAskActionDefaultAnswerDateAndTime": val,
				}
			default:
				return map[string]any{
					"WFAskActionDefaultAnswer": val,
				}
			}
		},
		emittedKeys: []string{
			"WFAskActionDefaultAnswer",
			"WFAskActionDefaultAnswerNumber",
			"WFAskActionDefaultAnswerURL",
			"WFAskActionDefaultAnswerDate",
			"WFAskActionDefaultAnswerTime",
			"WFAskActionDefaultAnswerDateAndTime",
		},
	},
	"openApp": {
		doc: selfDoc{
			title:       "Open App",
			description: "Open an app.",
			category:    "device",
			subcategory: "Apps",
		},
		defaultAction: true,
		parameters: []parameterDefinition{
			{
				name:      "appID",
				validType: String,
				key:       "WFAppIdentifier",
			},
			{
				name:      "slideOver",
				validType: Bool,
				key:       "WFOpenInSlideOver",
				optional:  true,
			},
			openAppWindowingFormatParameter(),
		},
		check: func(args []actionArgument, definition *actionDefinition) {
			// Only appID is an application identifier; windowingFormat is a native enum.
			if len(args) > 0 {
				replaceAppIDs(args[:1], definition)
			}
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return map[string]any{}
			}
			if args[0].valueType == Variable || args[0].valueType == Question {
				return map[string]any{
					"WFSelectedApp": argumentValue(args, 0),
				}
			}

			return map[string]any{
				"WFSelectedApp": map[string]any{
					"BundleIdentifier": argumentValue(args, 0),
				},
			}
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			var appArguments = decompAppAction("WFAppIdentifier", action)
			switch slideOver := action.WFWorkflowActionParameters["WFOpenInSlideOver"].(type) {
			case bool:
				if slideOver {
					appArguments = append(appArguments, "true")
				}
			case uint64:
				if slideOver == 1 {
					appArguments = append(appArguments, "true")
				}
			}
			return appArguments
		},
		emittedKeys: []string{"WFSelectedApp", "WFAppName", "WFWindowingFormat"},
	},
	"hideApp": {
		doc: selfDoc{
			title:       "Hide App",
			description: "Hide an app.",
			category:    "device",
			subcategory: "Apps",
		},
		identifier:    "hide.app",
		defaultAction: true,
		parameters: []parameterDefinition{
			{
				name:      "appID",
				validType: String,
			},
		},
		check: func(args []actionArgument, definition *actionDefinition) {
			replaceAppIDs(args, definition)
		},
		makeParams: func(args []actionArgument) map[string]any {
			if args[0].valueType == Variable {
				return map[string]any{
					"WFApp": argumentValue(args, 0),
				}
			}

			return map[string]any{
				"WFApp": map[string]any{
					"BundleIdentifier": argumentValue(args, 0),
				},
			}
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			return decompAppAction("WFApp", action)
		},
		emittedKeys: []string{"WFApp"},
	},
	"hideAllApps": {
		doc: selfDoc{
			title:       "Hide Apps",
			description: "Hide multiple apps. Allows exception.",
			category:    "device",
			subcategory: "Apps",
		},
		identifier: "hide.app",
		parameters: []parameterDefinition{
			{
				name:      "except",
				validType: String,
				optional:  true,
				infinite:  true,
			},
		},
		check:      replaceAppIDs,
		makeParams: makeAllAppsAction,
		appendParams: map[string]any{
			"WFHideAppMode": "All Apps",
		},
		emittedKeys: []string{"WFAppsExcept"},
		decomp: func(action *ShortcutAction) (arguments []string) {
			return decompAppAction("WFAppsExcept", action)
		},
	},
	"quitApp": {
		doc: selfDoc{
			title:       "Quit App",
			description: "Quit an app.",
			category:    "device",
			subcategory: "Apps",
		},
		identifier:    "quit.app",
		defaultAction: true,
		parameters: []parameterDefinition{
			{
				name:      "appID",
				validType: String,
			},
		},
		check: func(args []actionArgument, definition *actionDefinition) {
			replaceAppIDs(args, definition)
		},
		makeParams: func(args []actionArgument) map[string]any {
			if args[0].valueType == Variable {
				return map[string]any{
					"WFApp": argumentValue(args, 0),
				}
			}

			return map[string]any{
				"WFApp": map[string]any{
					"BundleIdentifier": argumentValue(args, 0),
				},
			}
		},
		emittedKeys: []string{"WFApp"},
		decomp: func(action *ShortcutAction) (arguments []string) {
			return decompAppAction("WFApp", action)
		},
	},
	"quitAllApps": {
		doc: selfDoc{
			title:       "Quit All Apps",
			description: "Quits all apps. Allows exceptions.",
			category:    "device",
			subcategory: "Apps",
		},
		identifier: "quit.app",
		parameters: []parameterDefinition{
			{
				name:      "except",
				validType: String,
				optional:  true,
				infinite:  true,
			},
		},
		check:      replaceAppIDs,
		makeParams: makeAllAppsAction,
		appendParams: map[string]any{
			"WFQuitAppMode": "All Apps",
		},
		emittedKeys: []string{"WFAppsExcept"},
		decomp: func(action *ShortcutAction) (arguments []string) {
			return decompAppAction("WFAppsExcept", action)
		},
	},
	"killApp": {
		doc: selfDoc{
			title:       "Kill App",
			description: "Kill an app.",
			warning:     "This will not ask to save changes!",
			category:    "device",
			subcategory: "Apps",
		},
		identifier: "quit.app",
		parameters: []parameterDefinition{
			{
				name:      "appID",
				validType: String,
			},
		},
		check: func(args []actionArgument, definition *actionDefinition) {
			replaceAppIDs(args, definition)
		},
		appendParams: map[string]any{
			"WFAskToSaveChanges": false,
		},
		makeParams: func(args []actionArgument) (params map[string]any) {
			params = make(map[string]any)

			if args[0].valueType == Variable {
				params["WFApp"] = argumentValue(args, 0)
				return
			}

			params["WFApp"] = map[string]any{
				"BundleIdentifier": argumentValue(args, 0),
			}

			return
		},
		emittedKeys: []string{"WFApp", "WFAskToSaveChanges"},
		decomp: func(action *ShortcutAction) (arguments []string) {
			return decompAppAction("WFApp", action)
		},
	},
	"killAllApps": {
		doc: selfDoc{
			title:       "Kill All Apps",
			description: "Kills all apps. Allows exceptions.",
			warning:     "This will quit all the apps running on the device without asking to save changes!",
			category:    "device",
			subcategory: "Apps",
		},
		identifier: "quit.app",
		parameters: []parameterDefinition{
			{
				name:      "except",
				validType: String,
				optional:  true,
				infinite:  true,
			},
		},
		check: replaceAppIDs,
		appendParams: map[string]any{
			"WFQuitAppMode":      "All Apps",
			"WFAskToSaveChanges": false,
		},
		makeParams:  makeAllAppsAction,
		emittedKeys: []string{"WFAppsExcept"},
		decomp: func(action *ShortcutAction) (arguments []string) {
			return decompAppAction("WFAppsExcept", action)
		},
	},
	"splitApps": {
		doc: selfDoc{
			title:       "Split Apps",
			description: "Split apps across the screen.",
			category:    "device",
			subcategory: "Apps",
		},
		identifier: "splitscreen",
		parameters: []parameterDefinition{
			{
				name:      "firstAppID",
				validType: String,
			},
			{
				name:      "secondAppID",
				validType: String,
			},
			{
				name:         "ratio",
				key:          "WFAppRatio",
				validType:    String,
				optional:     true,
				enum:         "appSplitRatio",
				defaultValue: "half",
			},
		},
		check: func(args []actionArgument, _ *actionDefinition) {
			if args[0].valueType != Variable {
				args[0].value = replaceAppID(getArgValue(args[0]).(string))
			}
			if args[1].valueType != Variable {
				args[1].value = replaceAppID(getArgValue(args[1]).(string))
			}
			if len(args) > 2 {
				if args[2].valueType == Variable {
					return
				}
				switch args[2].value {
				case "half":
					// Shortcuts matches these texts exactly.
					args[2].value = "½ + ½"
				case "thirdByTwo":
					args[2].value = "⅓ + ⅔"
				}
			}
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			var params = make(map[string]any)
			if len(args) == 0 {
				return params
			}
			if args[0].valueType == Variable {
				params["WFPrimaryAppIdentifier"] = argumentValue(args, 0)
			} else {
				params["WFPrimaryAppIdentifier"] = map[string]any{
					"BundleIdentifier": argumentValue(args, 0),
				}
			}

			if len(args) > 1 {
				if args[1].valueType == Variable {
					params["WFSecondaryAppIdentifier"] = argumentValue(args, 1)
				} else {
					params["WFSecondaryAppIdentifier"] = map[string]any{
						"BundleIdentifier": argumentValue(args, 1),
					}
				}
			}

			return params
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			arguments = append(arguments, decompAppAction("WFPrimaryAppIdentifier", action)...)
			arguments = append(arguments, decompAppAction("WFSecondaryAppIdentifier", action)...)

			if action.WFWorkflowActionParameters["WFAppRatio"] != nil {
				var splitRatio = strings.Trim(decompValue(action.WFWorkflowActionParameters["WFAppRatio"]), "\"")
				var ratio = "half"
				switch splitRatio {
				case "⅔ + ⅓":
					ratio = splitRatio
				case "Â½ + Â½", "½ + ½", "half":
					ratio = "half"
				case "â…“ + â…”", "⅓ + ⅔", "thirdByTwo":
					ratio = "thirdByTwo"
				}
				arguments = append(arguments, fmt.Sprintf("\"%s\"", ratio))
			}

			return
		},
		emittedKeys: []string{"WFPrimaryAppIdentifier", "WFSecondaryAppIdentifier"},
	},
	"openShortcut": {
		doc: selfDoc{
			title:       "Open Shortcut",
			description: "Open a shortcut in the Shortcuts app.",
			category:    "shortcuts",
		},
		appIdentifier: "com.apple.shortcuts",
		identifier:    "OpenWorkflowAction",
		appIntent:     appleAppIntent("Shortcuts", "com.apple.shortcuts", "OpenWorkflowAction"),
		parameters: []parameterDefinition{
			{
				name:      "shortcutName",
				validType: String,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			return map[string]any{
				"target": map[string]any{
					"title": argumentValue(args, 0),
				},
			}
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			if action.WFWorkflowActionParameters["target"] != nil {
				if workflow, ok := action.WFWorkflowActionParameters["target"].(map[string]interface{}); ok {
					if titleMap, ok := workflow["title"].(map[string]interface{}); ok {
						arguments = append(arguments, decompValue(titleMap["key"]))
					} else if workflow["title"] != nil {
						arguments = append(arguments, decompValue(workflow["title"]))
					}
				}
			}
			return
		},
		emittedKeys: []string{"target"},
	},
	"runSelf": {
		doc: selfDoc{
			title:       "Run Self",
			description: "Run the current Shortcut with optional output.",
			category:    "shortcuts",
		},
		identifier: "runworkflow",
		parameters: []parameterDefinition{
			{
				name:      "output",
				key:       "WFInput",
				validType: Variable,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return map[string]any{
					"isSelf": true,
				}
			}

			return map[string]any{
				"WFWorkflow": map[string]any{
					"workflowIdentifier": nextGeneratedUUID("workflow-placeholder"),
					"isSelf":             true,
					"workflowName":       workflowName,
				},
			}
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			if action.WFWorkflowActionParameters["WFInput"] != nil {
				arguments = append(arguments, decompValue(action.WFWorkflowActionParameters["WFInput"]))
			}
			return
		},
		emittedKeys: []string{"isSelf", "WFWorkflow"},
	},
	"list": {
		doc: selfDoc{
			title:       "List",
			description: "Create an immutable array of text.",
			category:    "basic",
			subcategory: "Lists",
		},
		parameters: []parameterDefinition{
			{
				name:      "listItem",
				validType: String,
				infinite:  true,
			},
		},
		makeParams: func(args []actionArgument) map[string]any {
			var listItems []map[string]any
			for _, item := range args {
				listItems = append(listItems, map[string]any{
					"WFItemType": 0,
					"WFValue":    paramValue(item, String),
				})
			}

			return map[string]any{
				"WFItems": listItems,
			}
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			var listItems = action.WFWorkflowActionParameters["WFItems"].([]interface{})
			for _, item := range listItems {
				var itemValue = item
				if reflect.TypeOf(item).String() != "string" {
					itemValue = item.(map[string]interface{})["WFValue"]
				}
				arguments = append(arguments, decompValue(itemValue))
			}
			return
		},
		emittedKeys: []string{"WFItems"},
	},
	"openCustomXCallbackURL": {
		doc: selfDoc{
			title:    "Open Custom X-Callback URL",
			category: "web",
		},
		identifier: "openxcallbackurl",
		parameters: []parameterDefinition{
			{
				name:      "url",
				validType: String,
				key:       "WFXCallbackURL",
			},
			{
				name:      "successKey",
				validType: String,
				key:       "WFXCallbackCustomSuccessKey",
				optional:  true,
			},
			{
				name:      "cancelKey",
				validType: String,
				key:       "WFXCallbackCustomCancelKey",
				optional:  true,
			},
			{
				name:      "errorKey",
				validType: String,
				key:       "WFXCallbackCustomErrorKey",
				optional:  true,
			},
			{
				name:      "successURL",
				validType: String,
				key:       "WFXCallbackCustomSuccessURL",
				optional:  true,
			},
		},
		appendParamsFunc: func(args []actionArgument) (xCallbackParams map[string]any) {
			if len(args) == 0 {
				return
			}
			xCallbackParams = make(map[string]any)
			if len(args) >= 4 {
				if args[1].value.(string) != "" || args[2].value.(string) != "" || args[3].value.(string) != "" {
					xCallbackParams["WFXCallbackCustomCallbackEnabled"] = true
				}
			}
			if len(args) == 5 {
				if args[4].value.(string) != "" {
					xCallbackParams["WFXCallbackCustomSuccessURLEnabled"] = true
				}
			}

			return
		},
		emittedKeys: []string{"WFXCallbackCustomCallbackEnabled", "WFXCallbackCustomSuccessURLEnabled"},
	},
	"createShortcutLink": {
		doc: selfDoc{
			title:    "Create Shortcut Link",
			category: "shortcuts",
		},
		appIdentifier: "com.apple.shortcuts",
		identifier:    "CreateShortcutiCloudLinkAction",
		appIntent:     createShortcutiCloudLinkIntent,
		parameters: []parameterDefinition{
			{
				name:      "shortcut",
				key:       "shortcut",
				validType: Variable,
			},
		},
	},
	"findPlaces":         newFindPlacesAction(),
	"getOnScreenContext": newOnScreenContextAction(),
	"getWindows": {
		doc: selfDoc{
			title:       "Get Windows",
			category:    "mac",
			subcategory: "Windows",
		},
		identifier: "filter.windows",
		macOnly:    true,
		parameters: []parameterDefinition{
			{
				name:      "windows",
				validType: Variable,
				key:       "WFContentItemInputParameter",
				optional:  true,
			},
			{
				name:      "filter",
				validType: Variable,
				key:       "WFContentItemFilter",
				optional:  true,
			},
			{
				name:      "sortBy",
				validType: String,
				key:       "WFContentItemSortProperty",
				enum:      "windowSorting",
				optional:  true,
			},
			{
				name:      "orderBy",
				validType: String,
				key:       "WFContentItemSortOrder",
				enum:      "sortOrder",
				optional:  true,
			},
			{
				name:      "limit",
				validType: Integer,
				key:       "WFContentItemLimitNumber",
				optional:  true,
			},
		},
		appendParamsFunc: func(args []actionArgument) (params map[string]any) {
			params = make(map[string]any)
			if len(args) > 4 && args[4].value != nil && args[4].valueType != Nil {
				params["WFContentItemLimitEnabled"] = true
			}
			return params
		},
		emittedKeys: []string{"WFContentItemLimitEnabled", "WFCompoundType"},
		check: func(args []actionArgument, _ *actionDefinition) {
			if len(args) > 3 && args[2].value != nil && args[3].value != nil {
				var alphabetic = []string{"Title", "App Name", "Name", "Random"}
				var numeric = []string{"Width", "Height", "X Position", "Y Position", "Window Index"}
				var sortBy, _ = getArgValue(args[2]).(string)
				var orderBy, _ = getArgValue(args[3]).(string)
				if sortBy != "Random" {
					if slices.Contains(alphabetic, sortBy) {
						switch orderBy {
						case "asc":
							args[3].value = "A to Z"
						case "desc":
							args[3].value = "Z to A"
						}
					} else if slices.Contains(numeric, sortBy) {
						switch orderBy {
						case "asc":
							args[3].value = "Biggest First"
						case "desc":
							args[3].value = "Smallest First"
						}
					}
				}
			}
		},
	},
	"convertMeasurement": {
		doc: selfDoc{
			title:       "Convert Measurement",
			category:    "math",
			subcategory: "Measurement",
		},
		identifier: "measurement.convert",
		parameters: []parameterDefinition{
			{
				name:      "measurement",
				validType: Variable,
				key:       "WFInput",
			},
			{
				name:      "unitType",
				validType: String,
				key:       "WFMeasurementUnitType",
				enum:      "measurementUnitType",
			},
			{
				name:      "unit",
				validType: String,
			},
		},
		check: func(args []actionArgument, _ *actionDefinition) {
			var value = getArgValue(args[1])
			if reflect.TypeOf(value).Kind() != reflect.String {
				return
			}

			var unitType = value.(string)
			checkEnum(&parameterDefinition{
				name: "measurement unit",
				enum: unitType,
			}, &args[2])
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return map[string]any{
					"isSelf": false,
				}
			}

			return map[string]any{
				"WFMeasurementUnit": map[string]any{
					"WFNSUnitType":   argumentValue(args, 1),
					"WFNSUnitSymbol": argumentValue(args, 2),
				},
			}
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			arguments = append(arguments,
				decompValue(action.WFWorkflowActionParameters["WFInput"]),
				decompValue(action.WFWorkflowActionParameters["WFMeasurementUnitType"]),
			)

			if action.WFWorkflowActionParameters["WFMeasurementUnit"] != nil {
				var measurementUnit WFMeasurementUnit
				mapToStruct(action.WFWorkflowActionParameters["WFMeasurementUnit"].(map[string]interface{}), &measurementUnit)

				arguments = append(arguments, decompValue(measurementUnit.WFNSUnitSymbol))
			}

			return
		},
		emittedKeys: []string{"isSelf", "WFMeasurementUnit"},
	},
	"measurement": {
		doc: selfDoc{
			title:       "Create Measurement",
			category:    "math",
			subcategory: "Measurement",
		},
		identifier: "measurement.create",
		parameters: []parameterDefinition{
			{
				name:      "magnitude",
				validType: String,
			},
			{
				name:      "unitType",
				validType: String,
				key:       "WFMeasurementUnitType",
				enum:      "measurementUnitType",
			},
			{
				name:      "unit",
				validType: String,
			},
		},
		check: func(args []actionArgument, _ *actionDefinition) {
			var value = getArgValue(args[1])
			if reflect.TypeOf(value).String() != "string" {
				return
			}

			var unitType = value.(string)
			checkEnum(&parameterDefinition{
				name: fmt.Sprintf("%s unit", unitType),
				enum: unitType,
			}, &args[2])
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return map[string]any{}
			}

			return map[string]any{
				"WFMeasurementUnit": map[string]any{
					"Value": map[string]any{
						"Magnitude": argumentValue(args, 0),
						"Unit":      argumentValue(args, 2),
					},
					"WFSerializationType": "WFQuantityFieldValue",
				},
			}
		},
		emittedKeys: []string{"WFMeasurementUnit"},
		decomp: func(action *ShortcutAction) (arguments []string) {
			if action.WFWorkflowActionParameters["WFMeasurementUnit"] != nil {
				var measurementUnit WFMeasurementUnit
				mapToStruct(action.WFWorkflowActionParameters["WFMeasurementUnit"].(map[string]interface{}), &measurementUnit)

				arguments = append(arguments,
					decompValue(measurementUnit.Value.Magnitude),
					decompValue(action.WFWorkflowActionParameters["WFMeasurementUnitType"]),
					decompValue(measurementUnit.Value.Unit),
				)
			}

			return
		},
	},
	"makeVCard": {
		doc: selfDoc{
			title:    "Make VCard",
			category: "builtin",
		},
		identifier: "gettext",
		parameters: []parameterDefinition{
			{
				name:      "title",
				validType: String,
				literal:   true,
			},
			{
				name:      "subtitle",
				validType: String,
				literal:   true,
			},
			{
				name:      "base64Image",
				validType: String,
				optional:  true,
			},
		},
		makeParams: func(args []actionArgument) map[string]any {
			var title string
			var titleTok *WFTextTokenString
			if tok, ok := args[0].value.(WFTextTokenString); ok {
				title = tok.Value.String
				titleTok = &tok
			} else if s, ok := args[0].value.(string); ok {
				title = s
			} else {
				title = fmt.Sprint(args[0].value)
			}
			var subtitle string
			var subtitleTok *WFTextTokenString
			if tok, ok := args[1].value.(WFTextTokenString); ok {
				subtitle = tok.Value.String
				subtitleTok = &tok
			} else if s, ok := args[1].value.(string); ok {
				subtitle = s
			} else {
				subtitle = fmt.Sprint(args[1].value)
			}
			wrapVariableReference(&title)
			wrapVariableReference(&subtitle)

			prefix := "BEGIN:VCARD\nVERSION:3.0\nN;CHARSET=utf-8:"
			orgPrefix := "\nORG:"
			var vcard strings.Builder
			vcard.WriteString(prefix)
			vcard.WriteString(title)
			vcard.WriteString(orgPrefix)
			vcard.WriteString(subtitle)
			vcard.WriteString("\n")

			allAttachments := make(map[string]Value)

			// 1. Title attachments
			if titleTok != nil {
				prefixLen := len(utf16.Encode([]rune(prefix)))
				for k, v := range titleTok.Value.AttachmentsByRange {
					var off, length int
					if _, err := fmt.Sscanf(k, "{%d, %d}", &off, &length); err == nil {
						allAttachments[fmt.Sprintf("{%d, %d}", prefixLen+off, length)] = v
					}
				}
			}

			// 2. Subtitle attachments
			if subtitleTok != nil {
				subLen := len(utf16.Encode([]rune(prefix + title + orgPrefix)))
				for k, v := range subtitleTok.Value.AttachmentsByRange {
					var off, length int
					if _, err := fmt.Sscanf(k, "{%d, %d}", &off, &length); err == nil {
						allAttachments[fmt.Sprintf("{%d, %d}", subLen+off, length)] = v
					}
				}
			}

			if titleTok == nil && subtitleTok == nil {
				if len(args) > 2 {
					var photo string
					if args[2].valueType == Variable {
						photo = fmt.Sprintf("{%s}", makeVariableReferenceString(args[2].value.(varValue)))
					} else if s, ok := getArgValue(args[2]).(string); ok {
						photo = s
					} else if tok, ok := getArgValue(args[2]).(WFTextTokenString); ok {
						photo = tok.Value.String
					} else {
						photo = fmt.Sprint(getArgValue(args[2]))
					}

					if photo != "" {
						vcard.WriteString(fmt.Sprintf("PHOTO;ENCODING=b:%s\n", photo))
					}
				}
				vcard.WriteString("END:VCARD")
				args[0] = actionArgument{
					valueType: String,
					value:     vcard.String(),
				}
				return map[string]any{
					"WFTextActionText": argumentValue(args, 0),
				}
			}

			// V2 path: titleTok or subtitleTok provided
			if len(args) > 2 {
				photoPrefix := "PHOTO;ENCODING=b:"
				photoOffset := len(utf16.Encode([]rune(vcard.String() + photoPrefix)))
				var photoVal Value
				hasPhoto := false

				if args[2].valueType == Variable {
					if varRef, ok := args[2].value.(varValue); ok {
						hasPhoto = true
						varType := "Variable"
						if varRef.variableType != "" {
							varType = varRef.variableType
						}
						u := uuids[varRef.value.(string)]
						if u == "" {
							u = varRef.value.(string)
						}
						photoVal = Value{
							Type:       varType,
							OutputUUID: u,
							OutputName: varRef.value.(string),
						}
					}
				} else if s, ok := getArgValue(args[2]).(string); ok && s != "" {
					vcard.WriteString(fmt.Sprintf("%s%s\n", photoPrefix, s))
				}

				if hasPhoto {
					vcard.WriteString(fmt.Sprintf("%s\uFFFC\n", photoPrefix))
					allAttachments[fmt.Sprintf("{%d, 1}", photoOffset)] = photoVal
				}
			}

			vcard.WriteString("END:VCARD")

			if len(allAttachments) > 0 {
				return map[string]any{
					"WFTextActionText": WFTextTokenString{
						WFSerializationType: "WFTextTokenString",
						Value: WFTextTokenStringValue{
							String:             vcard.String(),
							AttachmentsByRange: allAttachments,
						},
					},
				}
			}
			return map[string]any{
				"WFTextActionText": vcard.String(),
			}
		},
		emittedKeys: []string{"WFTextActionText"},
	},
	"embedFile": {
		doc: selfDoc{
			title:       "Base 64 Embed File",
			description: "Embed file at path as base 64 text.",
			category:    "builtin",
		},
		identifier: "gettext",
		parameters: []parameterDefinition{
			{
				name:      "filePath",
				validType: String,
			},
		},
		check: func(args []actionArgument, _ *actionDefinition) {
			if currentAction.embeddedAsset != nil {
				return
			}
			var file = getArgValue(args[0])
			if args[0].valueType == Variable && reflect.TypeOf(file).Kind() != reflect.String {
				parserError("File path must be a string literal")
			}
			if nativeLegacyDocument != nil {
				if err := nativeLegacyPrepareEmbeddedAsset(file.(string)); err != nil {
					parserError(fmt.Sprintf("[E_WORKSPACE_ACCESS] embedded local asset: %v", err))
				}
				return
			}
			if _, err := os.Stat(file.(string)); os.IsNotExist(err) {
				parserError(fmt.Sprintf("File '%s' does not exist!", file))
			}
		},
		makeParams: func(args []actionArgument) map[string]any {
			if currentAction.embeddedAsset != nil {
				return map[string]any{"WFTextActionText": currentAction.embeddedAsset.Base64}
			}
			var file = getArgValue(args[0]).(string)
			var bytes, readErr = os.ReadFile(file)
			handle(readErr)
			var encodedFile = base64.StdEncoding.EncodeToString(bytes)

			return map[string]any{
				"WFTextActionText": encodedFile,
			}
		},
		emittedKeys: []string{"WFTextActionText"},
	},
	"updateContact": {
		doc: selfDoc{
			title:    "Update Contact",
			category: "contacts",
		},
		identifier:    "setters.contacts",
		defaultAction: true,
		parameters: []parameterDefinition{
			{
				name:      "contact",
				validType: Variable,
				key:       "WFInput",
			},
			{
				name:      "detail",
				validType: String,
				key:       "WFContentItemPropertyName",
				enum:      "contactDetail",
			},
			{
				name:      "value",
				validType: String,
			},
		},
		check: func(args []actionArgument, _ *actionDefinition) {
			var contactDetail = fmt.Sprint(getArgValue(args[1]))
			var contactDetailKey = strings.ReplaceAll(contactDetail, " ", "")
			currentAction.definition.parameters = slices.Clone(currentAction.definition.parameters)
			currentAction.definition.parameters[2].key = "WFContactContentItem" + contactDetailKey
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			params := map[string]any{
				"Mode": "Set",
			}
			if len(args) >= 3 {
				contactDetail := fmt.Sprint(getArgValue(args[1]))
				contactDetailKey := strings.ReplaceAll(contactDetail, " ", "")
				if contactDetailKey != "" {
					if args[2].valueType == Variable {
						if vv, ok := args[2].value.(varValue); ok {
							params["WFContactContentItem"+contactDetailKey] = variableValue(vv)
						} else {
							params["WFContactContentItem"+contactDetailKey] = argumentValue(args, 2)
						}
					} else {
						params["WFContactContentItem"+contactDetailKey] = argumentValue(args, 2)
					}
				}
			}
			return params
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			params := action.WFWorkflowActionParameters
			arguments = append(arguments, decompValue(params["WFInput"]))
			detail, _ := params["WFContentItemPropertyName"].(string)
			arguments = append(arguments, fmt.Sprintf("%q", detail))
			detailKey := "WFContactContentItem" + strings.ReplaceAll(detail, " ", "")
			if val, ok := params[detailKey]; ok && val != nil {
				arguments = append(arguments, decompValue(val))
			}
			return
		},
		appendParams: map[string]any{
			"Mode": "Set",
		},
	},
	"setWindowedMultitasking": {
		doc: selfDoc{
			title:       "Set Windowed Multitasking Mode",
			description: "Set the multitasking mode to windowed. Applies to iPadOS and macOS only.",
			category:    "settings",
			subcategory: "Multitasking",
		},
		appIdentifier: "com.apple.ShortcutsActions",
		identifier:    "SetMultitaskingModeAction",
		defaultAction: true,
		appIntent:     setMultitaskingModeIntent,
		parameters: []parameterDefinition{
			{
				name:      "automaticallyShowAndHideDock",
				validType: Bool,
				key:       "automaticallyShowAndHideDock",
				optional:  true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			return appendSetMultitaskingModeParam("Windowed Apps", "windowedApps", "macwindow.on.rectangle")
		},
		emittedKeys: []string{"mode"},
		minVersion:  26,
	},
	"setStageManagerMultitasking": {
		doc: selfDoc{
			title:       "Set Stage Manager Multitasking Mode",
			description: "Set the multitasking mode to Stage Manager. Applies to iPadOS and macOS only.",
			category:    "settings",
			subcategory: "Multitasking",
		},
		appIdentifier: "com.apple.ShortcutsActions",
		identifier:    "SetMultitaskingModeAction",
		parameters: []parameterDefinition{
			{
				name:      "automaticallyShowAndHideDock",
				validType: Bool,
				key:       "automaticallyShowAndHideDock",
				optional:  true,
			},
			{
				name:      "showRecentApps",
				validType: Bool,
				key:       "showRecentApps",
				optional:  true,
			},
		},
		appIntent: setMultitaskingModeIntent,
		appendParamsFunc: func(args []actionArgument) map[string]any {
			return appendSetMultitaskingModeParam("Stage Manager", "stageManager", "squares.leading.rectangle")
		},
		emittedKeys: []string{"mode"},
		minVersion:  26,
	},
	"setFocusMode": {
		doc: selfDoc{
			title:       "Set Focus Mode",
			description: "Turn a focus mode on. Optionally set until with optional arguments for time or event.",
			category:    "settings",
			subcategory: "Notifications",
		},
		identifier: "dnd.set",
		parameters: []parameterDefinition{
			{
				name:         "focusMode",
				validType:    String,
				defaultValue: "Do Not Disturb",
				enum:         "focusModes",
				optional:     true,
			},
			{
				name:         "until",
				validType:    String,
				key:          "AssertionType",
				defaultValue: "Turned Off",
				enum:         "focusUntil",
				optional:     true,
			},
			{
				name:      "time",
				validType: String,
				key:       "Time",
				optional:  true,
			},
			{
				name:      "event",
				validType: Variable,
				key:       "Event",
				optional:  true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			// Apple defaults Enabled to false, so omitting it turns the focus off.
			var params = appendFocusModeParam(args)
			params["Enabled"] = true

			return params
		},
		emittedKeys: []string{"Enabled", "FocusModes"},
	},
	"toggleFocusMode": {
		doc: selfDoc{
			title:       "Toggle Focus Mode",
			description: "Toggle a focus mode.",
			category:    "settings",
			subcategory: "Notifications",
		},
		identifier: "dnd.set",
		parameters: []parameterDefinition{
			{
				name:         "focusMode",
				validType:    String,
				defaultValue: "Do Not Disturb",
				enum:         "focusModes",
				optional:     true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			var params = appendFocusModeParam(args)
			params["Operation"] = "Toggle"

			return params
		},
		emittedKeys: []string{"Operation", "FocusModes"},
	},
	"turnFocusOff": {
		doc: selfDoc{
			title:       "Turn Focus Off",
			description: "Turn a focus mode off.",
			category:    "settings",
			subcategory: "Notifications",
		},
		identifier: "dnd.set",
		parameters: []parameterDefinition{
			{
				name:         "focusMode",
				validType:    String,
				defaultValue: "Do Not Disturb",
				enum:         "focusModes",
				optional:     true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			var params = appendFocusModeParam(args)
			params["Enabled"] = false

			return params
		},
		emittedKeys: []string{"Enabled", "FocusModes"},
	},
	"generateImage": {
		doc: selfDoc{
			title:       "Create Image using Image Playground",
			description: "Generate an Image with a prompt using the Image Playground app.",
			category:    "intelligence",
			subcategory: "Image Playground",
		},
		appIdentifier: "com.apple.GenerativePlaygroundApp",
		identifier:    "GenerateImageIntent",
		appIntent:     appleAppIntent("Image Playground", "com.apple.GenerativePlaygroundApp", "GenerateImageIntent"),
		parameters: []parameterDefinition{
			{
				name:      "prompt",
				validType: String,
				key:       "prompt",
			},
			{
				name:      "image",
				validType: Variable,
				key:       "image",
				optional:  true,
			},
			{
				name:         "style",
				validType:    String,
				defaultValue: "animation",
				optional:     true,
				enum:         "imagePlaygroundStyle",
			},
			{
				name:         "saveToPlayground",
				validType:    String,
				key:          "saveToLibrary",
				enum:         "saveToPlaygroundBehavior",
				defaultValue: "always",
				optional:     true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) < 3 {
				return map[string]any{}
			}

			var title string
			var subtitle string
			var style = argumentValue(args, 2)
			if args[2].valueType == String || args[2].valueType == RawString {
				style = getArgValue(args[2])
				switch style {
				case "chatgpt":
					style = "z_external_provider"
					title = "ChatGPT"
					subtitle = "ChatGPT"
				case "chatgpt_oil_painting":
					style = "z_external_provider_1"
					title = "Oil Painting (ChatGPT)"
					subtitle = "Oil Painting (ChatGPT)"
				case "chatgpt_watercolor":
					style = "z_external_provider_2"
					title = "Watercolor (ChatGPT)"
					subtitle = "Watercolor (ChatGPT)"
				case "chatgpt_vector":
					style = "z_external_provider_3"
					title = "Vector (ChatGPT)"
					subtitle = "Vector (ChatGPT)"
				case "chatgpt_anime":
					style = "z_external_provider_4"
					title = "Anime (ChatGPT)"
					subtitle = "Anime (ChatGPT)"
				case "chatgpt_print":
					style = "z_external_provider_5"
					title = "Print (ChatGPT)"
					subtitle = "Print (ChatGPT)"
				}
			}

			return map[string]any{
				"style": map[string]any{
					"identifier": style,
					"subtitle":   subtitle,
					"title":      title,
				},
			}
		},
		emittedKeys: []string{"style"},
	},
	"run": {
		doc: selfDoc{
			title:       "Run Shortcut",
			description: "Run a shortcut from this shortcut, with optional input.",
			category:    "shortcuts",
		},
		identifier: "runworkflow",
		parameters: []parameterDefinition{
			{
				name:      "shortcutName",
				validType: String,
				key:       "WFWorkflowName",
			},
			{
				name:      "input",
				key:       "WFInput",
				validType: Variable,
				optional:  true,
			},
		},
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return map[string]any{}
			}
			var name = argumentValue(args, 0)
			return map[string]any{
				// Mirrors runSelf's emission and real-world Shortcuts output, which
				// carries both the modern reference dict and the legacy name key.
				// workflowIdentifier is a generated placeholder; Shortcuts resolves
				// the target through workflowName when the identifier is unknown.
				"WFWorkflow": map[string]any{
					"workflowIdentifier": nextGeneratedUUID("workflow-placeholder"),
					"isSelf":             false,
					"workflowName":       name,
				},
			}
		},
		decomp: func(action *ShortcutAction) (arguments []string) {
			if action.WFWorkflowActionParameters["WFWorkflowName"] != nil {
				// Reference envelopes decompile to variable names; plain names
				// must be emitted as quoted string literals.
				arguments = append(arguments, decompValue(action.WFWorkflowActionParameters["WFWorkflowName"]))
			}
			if action.WFWorkflowActionParameters["WFInput"] != nil {
				arguments = append(arguments, decompValue(action.WFWorkflowActionParameters["WFInput"]))
			}
			return
		},
		emittedKeys: []string{"WFWorkflow"},
	},
}

type focusMode struct {
	DisplayString string
	Identifier    string
}

func appendFocusModeParam(args []actionArgument) map[string]any {
	var params = map[string]any{}
	if len(args) == 0 {
		return params
	}

	if mode, isText := getArgValue(args[0]).(string); isText {
		if fm, found := focusModes[mode]; found {
			params["FocusModes"] = fm
		}
	} else if args[0].valueType == Variable {
		params["FocusModes"] = paramValue(args[0], Variable)
	}

	return params
}

var focusModes = map[string]focusMode{
	"Do Not Disturb": {
		DisplayString: "Do Not Disturb",
		Identifier:    "com.apple.donotdisturb.mode.default",
	},
	"Personal": {
		DisplayString: "Personal",
		Identifier:    "com.apple.focus.personal-time",
	},
	"Work": {
		DisplayString: "Work",
		Identifier:    "com.apple.focus.work",
	},
	"Sleep": {
		DisplayString: "Sleep",
		Identifier:    "com.apple.focus.sleep-mode",
	},
	"Driving": {
		DisplayString: "Driving",
		Identifier:    "com.apple.donotdisturb.mode.driving",
	},
}

var actionIncludes = []string{
	"a11y",
	"calendar",
	"contacts",
	"crypto",
	"device",
	"documents",
	"dropbox",
	"images",
	"location",
	"intelligence",
	"mac",
	"math",
	"media",
	"music",
	"network",
	"pdf",
	"photos",
	"settings",
	"sharing",
	"shortcuts",
	"storage",
	"text",
	"translation",
	"web",
}

var includedStandardActions bool
var includedBasicStandardActions bool

func loadStandardActions() {
	includeStandardActions()
	includeBasicStandardActions()
	handleIncludes()
	handleActionDefinitions()
	resetParse()
	included = []string{}
	includes = []include{}
	lines = []string{}
	tokens = []token{}
}

func loadBasicStandardActions() {
	includeBasicStandardActions()
	handleIncludes()
	handleActionDefinitions()
}

func loadAllStandardActionsForDecompile() {
	savedIncluded := slices.Clone(included)
	for _, actionInclude := range actionIncludes {
		if slices.Contains(savedIncluded, fmt.Sprintf("actions/%s", actionInclude)) {
			continue
		}
		included = []string{}
		includes = []include{}
		lines = []string{fmt.Sprintf("#include 'actions/%s'\n", actionInclude)}
		tokens = []token{}
		resetParse()
		handleIncludes()
		currentCategory = actionInclude
		handleActionDefinitions()
		savedIncluded = append(savedIncluded, fmt.Sprintf("actions/%s", actionInclude))
	}
	included = savedIncluded
	includes = []include{}
	currentCategory = ""
	lines = []string{}
	tokens = []token{}
	resetParse()
}

func loadActionsByCategory() {
	for _, actionInclude := range actionCategories {
		lines = append(lines, fmt.Sprintf("#include 'actions/%s'\n", actionInclude))
		resetParse()
		handleIncludes()
		currentCategory = actionInclude
		handleActionDefinitions()

		included = []string{}
		includes = []include{}
		lines = []string{}
		tokens = []token{}

		resetParse()
	}
}

func includeBasicStandardActions() {
	if includedBasicStandardActions {
		return
	}
	nativeLegacyPrependLines([]string{"#include 'actions/basic'\n"}, nil)
	lines = append([]string{"#include 'actions/basic'\n"}, lines...)
	resetParse()
	includedBasicStandardActions = true
}

func includeStandardActions() {
	if includedStandardActions {
		return
	}
	var standardIncludes []string
	for _, actionInclude := range actionIncludes {
		standardIncludes = append(standardIncludes, fmt.Sprintf("#include 'actions/%s'\n", actionInclude))
	}
	nativeLegacyPrependLines(standardIncludes, nil)
	lines = append(standardIncludes, lines...)
	resetParse()
	includedStandardActions = true
}

func checkMissingStandardInclude(identifier *string, parsing bool) {
	if !parsing && !args.Using("no-toolkit") {
		connectToolkitDB()
		var identifiers = strings.Split(*identifier, ".")
		var baseIdentifier string
		if len(identifiers) > 4 {
			var baseParts = make([]string, 0, len(identifiers)-1)
			baseParts = append(baseParts, identifiers[:3]...)
			baseParts = append(baseParts, identifiers[4:]...)
			baseIdentifier = strings.Join(baseParts, ".")
		} else {
			baseIdentifier = *identifier
		}

		var containerId, containerErr = getContainerIdByIdentifier(&baseIdentifier)
		if containerErr == nil {
			var containerName, containerErr = getContainerName(&containerId)
			importActions(baseIdentifier)
			if containerErr == nil {
				popLine(fmt.Sprintf("#import '%s'", containerName))
			} else {
				popLine(fmt.Sprintf("#import '%s'", baseIdentifier))
			}

			return
		}
	}

	for _, actionInclude := range actionIncludes {
		if slices.Contains(included, fmt.Sprintf("actions/%s", actionInclude)) {
			continue
		}
		if parsing {
			// Compilation path: preserve the caller's source lines and probe
			// by prepending the candidate include.
			nativeLegacyPrependLines([]string{fmt.Sprintf("#include 'actions/%s'\n", actionInclude)}, nil)
			lines = append([]string{fmt.Sprintf("#include 'actions/%s'\n", actionInclude)}, lines...)
		} else {
			// Decompilation path: evaluate each candidate category in
			// isolation so every definition parsed here is tagged with its
			// OWN include category. Accumulating lines would re-parse
			// earlier categories under the current one and mis-tag them,
			// which would corrupt self-contained include reconstruction for
			// actions that are not the probe's direct match.
			lines = []string{fmt.Sprintf("#include 'actions/%s'\n", actionInclude)}
		}
		resetParse()
		handleIncludes()
		currentCategory = actionInclude
		handleActionDefinitions()

		if !parsing {
			mapSplitActions()
		}

		var name, nameErr = getActionNameByIdentifier(identifier)
		if nameErr != nil {
			continue
		}

		var includeStatement = fmt.Sprintf("#include 'actions/%s'", actionInclude)
		if parsing {
			exit(fmt.Sprintf("Action '%s()' requires include:\n\n%s", name, includeStatement))
		} else {
			if actionInclude != "basic" {
				popLine(includeStatement)
				markDecompiledInclude(actionInclude)
			}
			break
		}
	}
	currentCategory = ""
	return
}

// markDecompiledInclude records that a standard action include has been
// emitted into the decompiled source so later actions from the same category
// do not duplicate it.
func markDecompiledInclude(category string) {
	if category == "" || slices.Contains(decompiledIncludes, category) {
		return
	}
	decompiledIncludes = append(decompiledIncludes, category)
}

func getActionNameByIdentifier(identifier *string) (name string, err error) {
	if actions[*identifier] == nil {
		var actionName, found = findActionByIdentifier(identifier)
		if !found {
			return "", fmt.Errorf("action name for '%s' not found", *identifier)
		}
		name = actionName
	} else {
		name = *identifier
	}
	return name, nil
}

func findActionByIdentifier(identifier *string) (name string, found bool) {
	for actionName, action := range actions {
		currentAction.definition = *action
		var actionIdentifier = getFullActionIdentifier()
		if *identifier == actionIdentifier {
			return actionName, true
		}
	}
	return "", false
}

type contentKit string

var emailAddress contentKit = "emailaddress"
var phoneNumber contentKit = "phonenumber"

// These existing native constructors have two distinct encodings: a literal
// vector or one dynamic text field. Mixing them previously discarded items or
// serialized Go's private varValue as an empty dictionary.
func checkVariadicVariableMixture(args []actionArgument) {
	if len(args) < 2 {
		return
	}
	for _, arg := range args {
		if arg.valueType == Variable {
			parserError("This constructor supports literal items or one variable; a variable cannot be combined with other items")
		}
	}
}
func isVariadicTextReference(value any) bool {
	switch value.(type) {
	case WFTextTokenString, WFTextTokenAttachment:
		return true
	}
	return false
}
func makeVariadicContactValue(key string, kind contentKit, args []actionArgument) map[string]any {
	checkVariadicVariableMixture(args)
	for _, arg := range args {
		encoded := paramValue(arg, String)
		if isVariadicTextReference(encoded) {
			if len(args) != 1 {
				parserError("This constructor supports literal items or one variable/template; dynamic text cannot be combined with other items")
			}
			return map[string]any{key: encoded}
		}
	}
	return map[string]any{key: contactValue(kind, args)}
}

func contactValue(contentKit contentKit, args []actionArgument) map[string]any {
	var contactValues []map[string]any
	var entryType int
	switch contentKit {
	case emailAddress:
		entryType = 2
	case phoneNumber:
		entryType = 1
	}
	for _, item := range args {
		contactValues = append(contactValues, map[string]any{
			"EntryType": entryType,
			"SerializedEntry": map[string]any{
				"link.contentkit." + string(contentKit): item.value,
			},
		})
	}

	return map[string]any{
		"Value": map[string]any{
			"WFContactFieldValues": contactValues,
		},
		"WFSerializationType": "WFContactFieldValue",
	}
}

func decompContactValue(action *ShortcutAction, key string, contentKit contentKit) (arguments []string) {
	if action.WFWorkflowActionParameters[key] == nil {
		return
	}

	var wfValue WFValue
	mapToStruct(action.WFWorkflowActionParameters[key], &wfValue)

	if wfValue.WFSerializationType == "WFTextTokenString" {
		return []string{decompValue(action.WFWorkflowActionParameters[key])}
	}

	var value = wfValue.Value.(map[string]interface{})
	var contactFieldValues []WFContactFieldValue
	mapToStruct(value["WFContactFieldValues"].([]interface{}), &contactFieldValues)

	for _, contactFieldValue := range contactFieldValues {
		var serializedKey = fmt.Sprintf("link.contentkit.%s", contentKit)
		var email = contactFieldValue.SerializedEntry[serializedKey]
		arguments = append(arguments, fmt.Sprintf("\"%s\"", email.(string)))
	}

	return
}

func textParts(args []actionArgument) map[string]any {
	if len(args) == 0 {
		return map[string]any{}
	}

	var data = map[string]any{
		"Show-text": true,
	}

	var separator any = "\n"
	if len(args) >= 2 && args[1].value != nil && args[1].valueType != Nil {
		if args[1].valueType == Variable {
			separator = args[1]
		} else {
			separator = getArgValue(args[1])
		}
	}
	switch {
	case separator == " ":
		data["WFTextSeparator"] = "Spaces"
	case separator == "\n":
		data["WFTextSeparator"] = "New Lines"
	case separator == "" && (currentAction.identifier == "text.split" || currentAction.definition.identifier == "text.split"):
		data["WFTextSeparator"] = "Every Character"
	default:
		data["WFTextSeparator"] = "Custom"
		data["WFTextCustomSeparator"] = argumentValue(args, 1)
	}

	return data
}

func decompReferenceValue(paramValue any) string {
	if paramValue == nil {
		return ""
	}
	if isReferenceValue(paramValue) {
		return decompValue(paramValue)
	}
	switch v := paramValue.(type) {
	case string:
		return v
	case map[string]any:
		return decompValue(v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func decompTextParts(action *ShortcutAction) (arguments []string) {
	arguments = append(arguments, decompValue(action.WFWorkflowActionParameters["text"]))

	var glue string
	var hasCustomSeparator bool
	if action.WFWorkflowActionParameters["WFTextSeparator"] != nil {
		glue = decompReferenceValue(action.WFWorkflowActionParameters["WFTextSeparator"])
	}
	if action.WFWorkflowActionParameters["WFTextCustomSeparator"] != nil {
		glue = decompReferenceValue(action.WFWorkflowActionParameters["WFTextCustomSeparator"])
		hasCustomSeparator = true
	}

	if glue != "" || hasCustomSeparator {
		if strings.HasPrefix(glue, "\"") && strings.HasSuffix(glue, "\"") {
			arguments = append(arguments, glue)
		} else {
			arguments = append(arguments, fmt.Sprintf("\"%s\"", escapeString(glueToChar(glue))))
		}
	}

	return
}

var appIds map[string]string

func makeAppIds() {
	if len(appIds) != 0 {
		return
	}
	appIds = map[string]string{
		"appstore":  "com.apple.AppStore",
		"files":     "com.apple.DocumentsApp",
		"shortcuts": "is.workflow.my.app",
		"safari":    "com.apple.mobilesafari",
		"facetime":  "com.apple.facetime",
		"notes":     "com.apple.mobilenotes",
		"phone":     "com.apple.mobilephone",
		"reminders": "com.apple.reminders",
		"mail":      "com.apple.mobilemail",
		"music":     "com.apple.Music",
		"calendar":  "com.apple.mobilecal",
		"maps":      "com.apple.Maps",
		"contacts":  "com.apple.MobileAddressBook",
		"health":    "com.apple.Health",
		"photos":    "com.apple.mobileslideshow",
	}
}

func apps(args []actionArgument) (apps []map[string]any) {
	for _, arg := range args {
		if arg.valueType != Variable {
			apps = append(apps, map[string]any{
				"BundleIdentifier": arg.value,
				"TeamIdentifier":   "0000000000",
			})
		}
	}
	return
}

var appIdentifierRegex = regexp.MustCompile(`^(.*?)\.(.*?)\.(.*?)$`)

func replaceAppID(id string) string {
	makeAppIds()
	if appID, found := appIds[id]; found {
		return appID
	}

	var matches = appIdentifierRegex.FindAllString(id, -1)
	if len(matches) == 0 {
		parserError(fmt.Sprintf("Invalid app bundle identifier: %s", id))
	}
	return id
}

func replaceAppIDs(args []actionArgument, _ *actionDefinition) {
	if len(args) >= 1 {
		for a := range args {
			if args[a].valueType == Variable {
				continue
			}

			var id, isString = getArgValue(args[a]).(string)
			if !isString {
				continue
			}
			args[a].value = replaceAppID(id)
		}
	}
}

func makeAllAppsAction(args []actionArgument) (params map[string]any) {
	checkVariadicVariableMixture(args)
	if len(args) == 0 {
		return map[string]any{}
	}

	params = make(map[string]any)
	for _, arg := range args {
		encoded := paramValue(arg, String)
		if isVariadicTextReference(encoded) {
			if len(args) != 1 {
				parserError("This constructor supports literal items or one variable/template; dynamic text cannot be combined with other items")
			}
			params["WFAppsExcept"] = encoded
			return
		}
	}
	params["WFAppsExcept"] = apps(args)
	return
}

func appendSetMultitaskingModeParam(title, identifier, symbol string) map[string]any {
	return map[string]any{
		"mode": map[string]any{
			"identifier": identifier,
			"subtitle": map[string]any{
				"key": title,
			},
			"symbol": map[string]any{
				"systemName": symbol,
			},
			"title": map[string]any{
				"key": title,
			},
			"value": identifier,
		},
	}
}

func decompAppAction(key string, action *ShortcutAction) (arguments []string) {
	raw := action.WFWorkflowActionParameters[key]
	if raw == nil {
		raw = action.WFWorkflowActionParameters["WFSelectedApp"]
	}
	if raw != nil {
		switch reflect.TypeOf(raw).Kind() {
		case reflect.String:
			return append(arguments, decompValue(raw))
		case reflect.Map:
			m := raw.(map[string]interface{})
			if isReferenceValue(m) || m["WFSerializationType"] != nil {
				return append(arguments, decompValue(m))
			}
			for key, bundle := range m {
				if key == "BundleIdentifier" {
					arguments = append(arguments, fmt.Sprintf("\"%s\"", bundle))
				}
			}
		case reflect.Slice:
			for _, app := range raw.([]interface{}) {
				var bundleIdentifer = app.(map[string]interface{})["BundleIdentifier"]
				arguments = append(arguments, fmt.Sprintf("\"%s\"", bundleIdentifer))
			}
		default:
			decompError("Unknown app value type", action)
		}
	}

	return
}

func decompInfiniteURLAction(action *ShortcutAction) (arguments []string) {
	rawURL := action.WFWorkflowActionParameters["WFURLActionURL"]
	if rawURL == nil {
		rawURL = action.WFWorkflowActionParameters["WFURL"]
	}
	if rawURL == nil {
		return
	}
	var urlValueType = reflect.TypeOf(rawURL).Kind()
	if urlValueType == reflect.Map || urlValueType == reflect.String {
		return append(arguments, decompValue(rawURL))
	}

	if urls, ok := rawURL.([]interface{}); ok {
		for _, url := range urls {
			arguments = append(arguments, decompValue(url))
		}
	}

	return
}

// buildContentItemFilter constructs authentic Apple Shortcuts WFContentItemFilter and WFCompoundType
// structures from user-provided filter specifications (arrays, dictionaries, or compound objects).
func buildContentItemFilter(filterArg any) (map[string]any, string) {
	if filterArg == nil {
		return map[string]any{
			"Value": map[string]any{
				"WFActionParameterFilterPrefix":    1,
				"WFActionParameterFilterTemplates": []any{},
				"WFContentPredicateBoundedDate":    false,
			},
			"WFSerializationType": "WFContentPredicateTableTemplate",
		}, "0"
	}

	// If already in serialized table template format, validate structure and return
	if m, ok := filterArg.(map[string]any); ok {
		if valObj, hasVal := m["Value"]; hasVal {
			if ser, hasSer := m["WFSerializationType"]; hasSer && ser == "WFContentPredicateTableTemplate" {
				valMap, isMap := valObj.(map[string]any)
				if !isMap {
					panic(fmt.Sprintf("malformed WFContentPredicateTableTemplate: Value must be a map, got %T", valObj))
				}
				if _, hasTemplates := valMap["WFActionParameterFilterTemplates"]; !hasTemplates {
					panic("malformed WFContentPredicateTableTemplate: missing WFActionParameterFilterTemplates")
				}
				compound := "0"
				if c, hasComp := m["WFCompoundType"]; hasComp {
					compound = fmt.Sprint(c)
				}
				return m, compound
			}
		}
	}

	var compoundType = "0" // 0: All/AND, 1: Any/OR
	var rawTemplates []any

	switch v := filterArg.(type) {
	case []any:
		rawTemplates = v
	case []map[string]any:
		for _, m := range v {
			rawTemplates = append(rawTemplates, m)
		}
	case map[string]any:
		if comp, hasComp := v["compound"]; hasComp {
			s := strings.ToLower(fmt.Sprint(comp))
			if s == "any" || s == "or" || s == "1" {
				compoundType = "1"
			}
		}
		if preds, hasPreds := v["predicates"]; hasPreds {
			if pSlice, ok := preds.([]any); ok {
				rawTemplates = pSlice
			} else if pSliceMap, ok := preds.([]map[string]any); ok {
				for _, m := range pSliceMap {
					rawTemplates = append(rawTemplates, m)
				}
			} else {
				panic(fmt.Sprintf("invalid predicates specification: expected slice, got %T", preds))
			}
		} else {
			// Property -> Value shorthand with deterministic alphabetical key order
			var props []string
			for prop := range v {
				if prop != "compound" {
					props = append(props, prop)
				}
			}
			slices.Sort(props)
			for _, prop := range props {
				rawTemplates = append(rawTemplates, map[string]any{
					"property": prop,
					"operator": 4, // equals
					"value":    v[prop],
				})
			}
		}
	default:
		panic(fmt.Sprintf("invalid filter specification of type %T; expected array of predicates or map with compound/predicates", filterArg))
	}

	templates := make([]any, 0, len(rawTemplates))
	for _, rt := range rawTemplates {
		tmap, ok := rt.(map[string]any)
		if !ok {
			panic(fmt.Sprintf("invalid filter predicate item of type %T; expected map with property, operator, value", rt))
		}
		if _, hasNested := tmap["predicates"]; hasNested {
			panic("nested compound filters are not supported by Apple Shortcuts WFContentItemFilter; use flat predicates")
		}
		if _, hasCompound := tmap["compound"]; hasCompound {
			panic("nested compound filters are not supported by Apple Shortcuts WFContentItemFilter; use flat predicates")
		}
		prop := ""
		if p, found := tmap["property"]; found {
			prop = strings.TrimSpace(fmt.Sprint(p))
		} else if p, found := tmap["Property"]; found {
			prop = strings.TrimSpace(fmt.Sprint(p))
		}
		if prop == "" {
			panic("filter predicate missing required 'property'")
		}

		opCode := 4
		if op, found := tmap["operator"]; found {
			opCode = parseFilterOperator(op)
		} else if op, found := tmap["Operator"]; found {
			opCode = parseFilterOperator(op)
		}

		val := tmap["value"]
		if val == nil {
			val = tmap["Values"]
		}

		// Validation for 'between' operator (1003)
		if opCode == 1003 {
			switch bVal := val.(type) {
			case []any:
				if len(bVal) != 2 {
					panic(fmt.Sprintf("filter operator 'between' requires exactly two bounds (lower and upper), got %d elements", len(bVal)))
				}
			case map[string]any:
				if len(bVal) < 2 {
					panic(fmt.Sprintf("filter operator 'between' requires lower and upper bound keys, got %v", bVal))
				}
			default:
				if val == nil {
					panic("filter operator 'between' requires bound values, got nil")
				}
			}
		}

		isBounded := false
		if b, found := tmap["bounded"]; found {
			if bb, ok := b.(bool); ok {
				isBounded = bb
			}
		} else if b, found := tmap["Bounded"]; found {
			if bb, ok := b.(bool); ok {
				isBounded = bb
			}
		}

		removable := true
		if r, found := tmap["removable"]; found {
			if rb, ok := r.(bool); ok {
				removable = rb
			}
		} else if r, found := tmap["Removable"]; found {
			if rb, ok := r.(bool); ok {
				removable = rb
			}
		}

		valuesDict := formatFilterValues(val)

		templateEntry := map[string]any{
			"Property":  prop,
			"Operator":  opCode,
			"Values":    valuesDict,
			"Removable": removable,
		}
		if isBounded || opCode == 1000 || opCode == 1001 || opCode == 1003 {
			templateEntry["Bounded"] = true
		}
		templates = append(templates, templateEntry)
	}

	result := map[string]any{
		"Value": map[string]any{
			"WFActionParameterFilterPrefix":    1,
			"WFActionParameterFilterTemplates": templates,
			"WFContentPredicateBoundedDate":    false,
		},
		"WFSerializationType": "WFContentPredicateTableTemplate",
	}

	return result, compoundType
}

func parseFilterOperator(op any) int {
	switch v := op.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		switch s {
		case "is", "equals", "==", "=":
			return 4
		case "is not", "not equals", "!=":
			return 5
		case "contains":
			return 99
		case "does not contain", "!contains":
			return 999
		case "begins with", "startswith":
			return 8
		case "ends with", "endswith":
			return 9
		case "greater than", "greaterthan", ">":
			return 2
		case "greater than or equal to", ">=":
			return 3
		case "less than", "lessthan", "<":
			return 0
		case "less than or equal to", "<=":
			return 1
		case "in the last", "inthelast":
			return 1000
		case "in the next", "inthenext":
			return 1001
		case "is today", "today":
			return 1002
		case "between", "is between":
			return 1003
		default:
			panic(fmt.Sprintf("unrecognized filter operator %q; valid operators: is/equals/==, is not/!=, contains, does not contain, begins with, ends with, greater than/>, greater than or equal to/>=, less than/<, less than or equal to/<=, in the last, in the next, is today, between", v))
		}
	default:
		panic(fmt.Sprintf("invalid filter operator type %T (%v); expected string or operator code", op, op))
	}
}

func formatFilterValues(val any) map[string]any {
	if m, ok := val.(map[string]any); ok {
		return m
	}
	switch v := val.(type) {
	case string:
		return map[string]any{"String": v}
	case int, int64, int32:
		return map[string]any{"Number": fmt.Sprint(v)}
	case float64, float32:
		return map[string]any{"Number": fmt.Sprint(v)}
	case bool:
		return map[string]any{"Bool": v}
	case nil:
		return map[string]any{}
	default:
		return map[string]any{"String": fmt.Sprint(v)}
	}
}

func setterArgValue(arg actionArgument) any {
	if arg.valueType == Variable {
		if vv, ok := arg.value.(varValue); ok {
			return variableValue(vv)
		}
	}
	return getArgValue(arg)
}
