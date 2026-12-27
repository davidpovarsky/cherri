package main

import (
	"fmt"
	"strings"
)

type standardActionSourcePatch struct {
	before string
	after  string
}

// These reviewed transformations belong to the embedded standard-action
// ingress. Upstream declaration files stay byte-exact; authored includes never
// pass through this adapter. Each operation has one exact source anchor.
// Unrelated declaration edits remain visible to the ordinary parser and facet
// validator, including the existing source-propagation negative controls.
var standardActionSourcePatches = map[string][]standardActionSourcePatch{
	"actions/a11y.cherri": {
		{before: `enum textSizes {`, after: `enum backgroundSoundInterval {
    'duration',
    'endInterval',
}

// [Doc]: Set Background Sounds Timer Interval
action 'com.apple.UniversalAccess.UASettingsShortcuts.UASetBackgroundSoundsTimerIntent' setBackgroundSoundsTimer(
    backgroundSoundInterval ?interval: 'interval' = "duration",
    variable ?duration: 'duration',
    variable ?endInterval: 'endInterval',
    bool ?always: 'always' = false,
    bool ?showWhenRun: 'ShowWhenRun' = true
)

enum textSizes {`},
	},
	"actions/text.cherri": {
		{before: `getTextFromImage(variable image: 'WFImage'): text`, after: `getTextFromImage(variable image: 'imageFile', imageTextContent ?contentType: 'contentType'): text`},
	},
	"actions/location.cherri": {
		{before: `enum locationDetail {
`, after: `enum locationDetail {
	'Country',
`},
		{before: `enum weatherDetail {`, after: `// [Doc]: Show Weather
action 'com.apple.weather.WeatherIntent' showWeather(variable location: 'location', bool ?showWhenRun: 'ShowWhenRun' = true): text

enum weatherDetail {`},
	},
	"actions/music.cherri": {
		{before: `enum musicDetail {
`, after: `enum musicDetail {
	'Album Track #',
	'Disc #',
`},
	},
	"actions/translation.cherri": {
		{before: `enum translationLanguage {
`, after: `enum translationLanguage {
	'hi_IN',
	'ja_JP',
	'uk_UA',
	'vi_VN',
`},
		{before: `// [Doc]: Translate:`, after: `enum translationSourceLanguage {
	'Detect Language',
	'ar_AE',
	'de_DE',
	'en_GB',
	'en_US',
	'es_ES',
	'fr_FR',
	'hi_IN',
	'id_ID',
	'it_IT',
	'ja_JP',
	'ko_KR',
	'nl_NL',
	'pl_PL',
	'pt_BR',
	'ru_RU',
	'th_TH',
	'tr_TR',
	'uk_UA',
	'vi_VN',
	'zh_CN',
	'zh_TW',
	'jp_JP',
	'vn_VN',
}

// [Doc]: Translate:`},
		{before: `translationLanguage ?from: 'WFSelectedFromLanguage' = "Detected language"`, after: `translationSourceLanguage ?from: 'WFSelectedFromLanguage' = "Detect Language"`},
	},
	"actions/sharing.cherri": {
		{before: `enum airdropReceivingStates {
`, after: `enum airdropReceivingStates {
	'Off',
`},
		{before: `bool ?prompt: 'ShowWhenRun' = true,`, after: `bool ?prompt: 'ShowWhenRun' = false,`},
		{before: `findMessage(text search: 'WFContentItemInputParameter')`, after: `findMessage(
    text search: 'WFContentItemInputParameter',
    variable ?filter: 'WFContentItemFilter',
    messageSortProperty ?sortBy: 'WFContentItemSortProperty',
    text ?sortOrder: 'WFContentItemSortOrder',
    number ?limit: 'WFContentItemLimitNumber'
): array`},
		{before: `findConversation(text search: 'WFContentItemInputParameter')`, after: `findConversation(
    text search: 'WFContentItemInputParameter',
    variable ?filter: 'WFContentItemFilter',
    conversationSortProperty ?sortBy: 'WFContentItemSortProperty',
    text ?sortOrder: 'WFContentItemSortOrder',
    number ?limit: 'WFContentItemLimitNumber'
): array`},
	},
	"actions/math.cherri": {
		{before: `enum calculationOperation {
`, after: `enum calculationOperation {
	'cos(x)',
	'ln(x)',
	'x^3',
	'x^y',
`},
		{before: `enum roundingPlace {
`, after: `enum roundingPlace {
	'10 ^',
	'Hundred Millionths',
	'Hundred Thousandths',
	'Hundreds Place',
	'Ones Place',
	'Ten Millionths',
	'Ten Thousandths',
	'Tens Place',
`},
		{before: `round(number number: 'WFInput', roundingPlace ?roundTo: 'WFRoundTo' = "Integer"`, after: `round(number number: 'WFInput', roundingPlace ?roundTo: 'WFRoundTo' = "Ones Place"`},
		{before: `ceil(number number: 'WFInput', roundingPlace ?roundTo: 'WFRoundTo' = "Integer"`, after: `ceil(number number: 'WFInput', roundingPlace ?roundTo: 'WFRoundTo' = "Ones Place"`},
		{before: `floor(number number: 'WFInput', roundingPlace ?roundTo: 'WFRoundTo' = "Integer"`, after: `floor(number number: 'WFInput', roundingPlace ?roundTo: 'WFRoundTo' = "Ones Place"`},
	},
	"actions/documents.cherri": {
		{before: `enum fileSizeFormat {
`, after: `enum fileSizeFormat {
	'Automatic',
	'EB',
	'GB',
	'KB',
	'MB',
	'PB',
	'TB',
	'YB or Higher',
	'ZB',
`},
		{before: `color(2.0,2.0,2.0,1.0)`, after: `color(1.0,1.0,1.0,1.0)`},
		{before: `enum fileSizeFormat {`, after: `// [Doc]: Show Notes Folder
action 'com.apple.Notes.ICNotesFolderIntent' showNotesFolder(variable folder: 'folder', bool ?showWhenRun: 'ShowWhenRun' = true): variable

enum fileSizeFormat {`},
	},
	"actions/network.cherri": {
		{before: `enum ethernetDetail {
`, after: `enum ethernetDetail {
	'Ethernet Standard',
	'Hardware MAC Address',
	'Interface Name',
	'Is Connected',
	'Link Speed',
	'Router IP',
`},
	},
	"actions/device.cherri": {
		{before: `enum deviceDetail {
`, after: `enum deviceDetail {
	'Device Is Locked',
	'System Build Number',
`},
		{before: `// [Doc]: Show Control Center:`, after: `enum controlCenterOperation {
	'hide',
	'show',
	'toggle',
}

// [Doc]: Show Control Center:`},
		{before: `showControlCenter()`, after: `showControlCenter(controlCenterOperation ?operation: 'operation')`},
		{before: `enum deviceDetail {`, after: `// [Doc]: End Workout
action 'workout.end' endWorkout() {
    "IntentAppDefinition": {"BundleIdentifier": "com.apple.SessionTrackerApp"}
}

enum deviceDetail {`},
	},
	"actions/basic.cherri": {
		{before: `output(text output: 'WFOutput')`, after: `output(text ?output: 'WFOutput')`},
		{before: `getListItem(variable list: 'WFInput', number index: 'WFItemIndex')`, after: `getListItem(variable list: 'WFInput', number ?index: 'WFItemIndex')`},
		{before: `enum language {
`, after: `enum language {
	'ar-SA',
	'ca-ES',
	'cs-CZ',
	'da-DK',
	'de-AT',
	'de-CH',
	'el-GR',
	'en-AE',
	'en-AU',
	'en-CA',
	'en-ID',
	'en-IE',
	'en-IN',
	'en-NZ',
	'en-PH',
	'en-SA',
	'en-SG',
	'en-ZA',
	'es-419',
	'es-CL',
	'es-CO',
	'es-MX',
	'es-US',
	'fi-FI',
	'fr-BE',
	'fr-CA',
	'fr-CH',
	'he-IL',
	'hi-IN',
	'hi-IN-translit',
	'hr-HR',
	'hu-HU',
	'it-CH',
	'ja-JP',
	'ms-MY',
	'nb-NO',
	'nl-BE',
	'pt-PT',
	'ro-RO',
	'sk-SK',
	'sv-SE',
	'uk-UA',
	'vi-VN',
	'wuu-CN',
	'yue-CN',
	'zh-HK',
`},
		{before: `'WFNumberFormatDecimalPlaces' = 2): number`, after: `'WFNumberFormatDecimalPlaces' = 2): text`},
		{before: `'GetWebPageTitle' = false)`, after: `'GetWebPageTitle' = true): text`},
		{before: `getNumbers(variable input: 'WFInput'): number`, after: `getNumbers(variable input: 'WFInput'): array`},
		{before: `enum timeDuration {`, after: `enum imageTextContent {
	'allText',
	'lists',
	'tables',
}

enum timeDuration {`},
	},
	"actions/calendar.cherri": {
		{before: `enum alertCondition {
`, after: `enum alertCondition {
	'When I Arrive',
	'When I Leave',
`},
		{before: `enum eventDetail {
`, after: `enum eventDetail {
	'Canceled',
`},
		{before: `enum reminderDetail {
`, after: `enum reminderDetail {
	'File Extension',
	'File Path',
	'File Size',
	'Has Subtasks',
	'Images',
	'Is Flagged',
	'Parent Reminder',
	'Reminder Location',
	'Subtasks',
	'Tags',
`},
		{before: `getUpcomingEvents(number ?count: 'WFGetUpcomingItemCount', text ?dateSpecifier: 'WFDateSpecifier', text ?specifiedDate: 'WFSpecifiedDate'): variable`, after: `getUpcomingEvents(number ?count: 'WFGetUpcomingItemCount' = 1, text ?dateSpecifier: 'WFDateSpecifier' = "Any Day", text ?specifiedDate: 'WFSpecifiedDate', variable ?calendar: 'WFGetUpcomingItemCalendar'): array`},
		{before: `getAlarms()`, after: `getAlarms(
    appleFinderLibrary ?input: 'WFContentItemInputParameter',
    variable ?filter: 'WFContentItemFilter',
    alarmSortProperty ?sortBy: 'WFContentItemSortProperty',
    text ?sortOrder: 'WFContentItemSortOrder',
    number ?limit: 'WFContentItemLimitNumber'
): array`},
		// reviewed native Reminders identifier correction.
		{
			before: `action 'showlist' openRemindersList(variable list: 'WFList')
`,
			after: `action 'reminders.showlist' openRemindersList(variable list: 'WFList')
`,
		},
		// reviewed Calendar optional native compose-sheet parameter; no compiler default.
		{
			before: `// [Doc]: [Calendars] Add Event: Add a new calendar event.
action 'addnewevent' addEvent(
    text title: 'WFCalendarItemTitle',
    variable ?startDate: 'WFCalendarItemStartDate',
    variable ?endDate: 'WFCalendarItemEndDate',
    bool ?allDay: 'WFCalendarItemAllDay',
    text ?location: 'WFCalendarItemLocation',
    variable ?calendar: 'WFCalendarDescriptor',
    text ?notes: 'WFCalendarItemNotes',
    text ?alertTime: 'WFAlertTime',
    variable ?alertCustomTime: 'WFAlertCustomTime'
)
`,
			after: `// [Doc]: [Calendars] Add Event: Add a new calendar event. Omit showWhenRun to use the native Show Compose Sheet default (true).
action 'addnewevent' addEvent(
    text title: 'WFCalendarItemTitle',
    variable ?startDate: 'WFCalendarItemStartDate',
    variable ?endDate: 'WFCalendarItemEndDate',
    bool ?allDay: 'WFCalendarItemAllDay',
    text ?location: 'WFCalendarItemLocation',
    variable ?calendar: 'WFCalendarDescriptor',
    text ?notes: 'WFCalendarItemNotes',
    text ?alertTime: 'WFAlertTime',
    variable ?alertCustomTime: 'WFAlertCustomTime',
    bool ?showWhenRun: 'ShowWhenRun'
)
`,
		},
	},
	"actions/contacts.cherri": {
		// The native input is a text field, which does not read an attachment.
		{
			before: `getPhoneNumbers(variable input: 'WFInput')`,
			after:  `getPhoneNumbers(text input: 'WFInput')`,
		},
	},
	"actions/images.cherri": {
		{before: `enum convertImageFormats {
`, after: `enum convertImageFormats {
	'JPEG',
	'Match Input',
`},
		{before: `'WFMakeGIFActionDelayTime' = "0.3"`, after: `'WFMakeGIFActionDelayTime' = "0.2"`},
		{before: `// [Doc]: [Image Editing] Overlay Text:`, after: `enum overlayTextPosition {
	'Bottom Center',
	'Bottom Left',
	'Bottom Right',
	'Center',
	'Custom Position',
	'Middle Left',
	'Middle Right',
	'Top Center',
	'Top Left',
	'Top Right',
	'Custom',
}

// [Doc]: [Image Editing] Overlay Text:`},
		{before: `customImageOverlayPosition ?position: 'WFTextPosition'`, after: `overlayTextPosition ?position: 'WFTextPosition'`},
		{before: `extractImageText(variable image: 'WFImage'): text`, after: `extractImageText(variable image: 'imageFile', imageTextContent ?contentType: 'contentType'): text`},
		{before: `removeBackground(variable image: 'WFInput', bool ?crop: 'WFCropToBounds' = false)`, after: `removeBackground(variable image: 'imageFiles', bool ?crop: 'crop' = false)`},
		// The native default is Horizontally with no spacing. An omitted mode was
		// documented as Vertically but always combined horizontally.
		{
			before: `enum imageCombineMode {
    'Vertically',
`,
			after: `enum imageCombineMode {
    'Horizontally',
    'Vertically',
`,
		},
		{
			before: `imageCombineMode ?mode: 'WFImageCombineMode' = "Vertically", number ?spacing: 'WFImageCombineSpacing' = 1)
`,
			after: `imageCombineMode ?mode: 'WFImageCombineMode' = "Horizontally", number ?spacing: 'WFImageCombineSpacing' = 0)
`,
		},
	},
	"actions/mac.cherri": {
		// reviewed Music import action, encoder enum, platform and defaults.
		{
			before: `
// [Doc]: [Device] Start Screensaver
`,
			after: `
enum musicImportEncoder {
    'Default',
    'AAC',
    'AIFF',
    'Lossless',
    'MP3',
    'WAV',
}

// [Doc]: [Music] Import Audio Files into Music: Imports audio files into Music. The encoder applies when re-encode is enabled.
action mac 'importaudiofiles' importAudioFiles(
    variable files: 'WFInput',
    bool ?reencode: 'WFImportAudioFilesReencode' = false,
    musicImportEncoder ?encoder: 'WFImportAudioFilesEncoder' = "Default"
): array

// [Doc]: [Device] Start Screensaver
`,
		},
	},
	"actions/media.cherri": {
		{before: `enum encodeVideoSizes {
`, after: `enum encodeVideoSizes {
	'1280x720',
	'1920x1080',
	'3840x2160',
	'640x480',
	'960x540',
	'HEVC 1920x1080',
	'Passthrough',
`},
		{before: `'WFCameraCaptureDevice' = "Front"`, after: `'WFCameraCaptureDevice' = "Back"`},
		{before: `takeScreenshot(bool ?mainMonitorOnly: 'WFTakeScreenshotMainMonitorOnly' = false)`, after: `takeScreenshot(bool ?mainMonitorOnly: 'WFTakeScreenshotMainMonitorOnly' = false, bool ?ignoreAssistanceLayers: 'WFTakeScreenshotIgnoreContextualAssistanceLayers' = false)`},
		{before: `enum encodeVideoSpeeds {
`, after: `enum encodeVideoSpeeds {
	'1.5X',
	'Custom',
`},
		{before: `encodeVideoSpeeds ?speed: 'WFMediaCustomSpeed'`, after: `encodeVideoSpeeds ?speed: 'WFMediaSpeed'`},
		{before: `text ?mediaSpeed: 'WFMediaSpeed'`, after: `variable ?mediaSpeed: 'WFMediaCustomSpeed'`},
		{before: `// [Doc]: Take Screenshot`, after: `// [Doc]: Recognize Music: Identify nearby music using Shazam.
action 'com.apple.musicrecognition.RecognizeMusicIntent' recognizeMusic(bool ?show: 'WFShazamMediaActionShowWhenRun' = true, bool ?showError: 'WFShazamMediaActionErrorIfNotRecognized' = true): variable

// [Doc]: Show Today Feed
action 'com.apple.news.TodayIntent' showNewsToday(bool ?showWhenRun: 'ShowWhenRun' = true)

// [Doc]: Show Topic
action 'com.apple.news.TagIntent' showNewsTopic(variable tag: 'tag', bool ?showWhenRun: 'ShowWhenRun' = true)

// [Doc]: Take Screenshot`},
		// reviewed iTunes native detail actions and enum domains.
		{
			before: `
enum audioQuality {
`,
			after: `
enum iTunesArtistDetail {
    'Genre',
    'Type',
    'Store ID',
    'Store URL',
    'Artwork',
    'Artwork URL',
    'Name',
}

// [Doc]: [iTunes] Get iTunes Artist Detail: Get a native detail of an iTunes artist.
action 'properties.itunesartist' getiTunesArtistDetail(variable artist: 'WFInput', iTunesArtistDetail detail: 'WFContentItemPropertyName'): variable

enum iTunesProductDetail {
    'Artist',
    'Price',
    'Currency Code',
    'Formatted Price',
    'Release Date',
    'Genre',
    'Duration',
    'Streamable',
    'Is Explicit',
    'Description',
    'Store ID',
    'Store URL',
    'Artwork',
    'Artwork URL',
    'Name',
}

// [Doc]: [iTunes] Get iTunes Product Detail: Get a native detail of an iTunes Store product.
action 'properties.itunesstore' getiTunesProductDetail(variable product: 'WFInput', iTunesProductDetail detail: 'WFContentItemPropertyName'): variable

enum audioQuality {
`,
		},
		// reviewed native podcast subscription action.
		{
			before: `
// [Doc]: [Podcasts] Play Podcast
`,
			after: `
// [Doc]: [Podcasts] Follow Podcast: Follows a podcast or podcast feed URL. Accepts literal URLs and dynamic podcast input.
action 'podcasts.subscribe' followPodcast(text podcast: 'WFInput'): variable

// [Doc]: [Podcasts] Play Podcast
`,
		},
		// retain the reviewed Go App Intent definition instead of shadowing it.
		{
			before: `
// [Doc]: [Voice Memos] Search Voice Memos
action 'com.apple.VoiceMemos.SearchRecordings' searchVoiceMemos(text search: 'searchPhrase'): array
`,
			after: ``,
		},
	},
	"actions/photos.cherri": {
		{before: `deletePhotos(variable photos)`, after: `deletePhotos(variable photos: 'entities')`},
		// reviewed native shared-album action.
		{
			before: `
// [Doc]: Create Album
`,
			after: `
// [Doc]: Post to Shared Album: Opens the native shared-album posting interface for the supplied photos. Requires Photos and user interaction.
action 'com.apple.mobileslideshow.StreamShareService' postToSharedAlbum(variable photos: 'ImageInput')

// [Doc]: Create Album
`,
		},
	},
	"actions/settings.cherri": {
		// reviewed Do Not Disturb end condition, as in the native Set Focus action.
		{
			before: `// [Doc]: [Notifications] Turn On Do Not Disturb
action 'dnd.set' DNDOn() {
`,
			after: `// [Doc]: [Notifications] Turn On Do Not Disturb: Optionally set until with optional arguments for time or event.
action 'dnd.set' DNDOn(FocusUntil ?until: 'AssertionType' = "Turned Off", text ?time: 'Time', variable ?event: 'Event') {
`,
		},
		// reviewed native wallpaper-switch action.
		{
			before: `
// [Doc]: [Wallpaper] Get Wallpapers: Get device wallpapers.
`,
			after: `
// [Doc]: [Wallpaper] Switch Between Wallpapers: Switches to a supplied Lock Screen wallpaper on devices that support wallpaper switching. A linked Focus is activated too.
action 'posters.switch' switchWallpaper(variable wallpaper: 'WFPoster')

// [Doc]: [Wallpaper] Get Wallpapers: Get device wallpapers.
`,
		},
		// reviewed native Always On toggle/set declarations.
		{
			before: `
// [Doc]: [Display] Night Shift
`,
			after: `
// [Doc]: [Display] Always On Display: Set or toggle Always On Display on a supported iPhone. Show When Run keeps the native default.
action toggleSet !mac 'display.always-on.set' AlwaysOnDisplay 'OnValue'(bool ?showWhenRun: 'ShowWhenRun' = true)

// [Doc]: [Display] Night Shift
`,
		},
	},
	"actions/shortcuts.cherri": {
		{before: `enum shortcutDetail {
`, after: `enum shortcutDetail {
	'Creation Date',
	'File Extension',
`},
		{before: `searchShortcuts(text query: 'searchPhrase')`, after: `searchShortcuts(text query: 'searchPhrase', variable ?folder: 'folder')`},
		// retain the reviewed Go App Intent definition instead of shadowing it.
		{
			before: `// [Doc]: Make Shortcut: Create a shortcut.
action v16.4 'com.apple.shortcuts.CreateWorkflowAction' makeShortcut(text name, bool ?open: 'OpenWhenRun' = true)

`,
			after: ``,
		},
	},
}

func readStandardActionSource(path string) ([]byte, error) {
	original, err := stdActions.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return adaptStandardActionSource(path, original)
}

func adaptStandardActionSource(path string, original []byte) ([]byte, error) {
	result := string(original)
	for index, patch := range standardActionSourcePatches[path] {
		if patch.before == "" {
			return nil, fmt.Errorf("standard action source %s patch %d has an empty anchor", path, index+1)
		}
		if count := strings.Count(result, patch.before); count != 1 {
			return nil, fmt.Errorf("standard action source %s patch %d requires one exact anchor, got %d", path, index+1, count)
		}
		result = strings.Replace(result, patch.before, patch.after, 1)
	}
	return []byte(result), nil
}
