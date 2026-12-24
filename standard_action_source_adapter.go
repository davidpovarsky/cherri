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
	"actions/calendar.cherri": {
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
