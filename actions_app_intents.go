package main

// standardActionAppIntents are the descriptors that Shortcuts stores with the
// App Intents of Apple that the action files declare by identifier only. The
// identifier does not always say which app or intent is stored.
var standardActionAppIntents = map[string]appIntent{
	"com.apple.Magnifier.DescribeThisIntent":                               appleAppIntent("Magnifier", "com.apple.Magnifier", "DescribeThisIntent"),
	"com.apple.Magnifier.PointAndSpeakIntent":                              appleAppIntent("Magnifier", "com.apple.Magnifier", "PointAndSpeakIntent"),
	"com.apple.Magnifier.ReaderModeIntent":                                 appleAppIntent("Magnifier", "com.apple.Magnifier", "ReaderModeIntent"),
	"com.apple.MobileSMS.ConversationEntity":                               appleAppIntent("Messages", "com.apple.MobileSMS", "ConversationEntity"),
	"com.apple.MobileSMS.MessageEntity":                                    appleAppIntent("Messages", "com.apple.MobileSMS", "MessageEntity"),
	"com.apple.ShortcutsActions.GetMultitaskingModeAction":                 appleAppIntent("ShortcutsActions", "com.apple.ShortcutsActions", "GetMultitaskingModeAction"),
	"com.apple.ShortcutsActions.GetOrientationAction":                      appleAppIntent("ShortcutsActions", "com.apple.ShortcutsActions", "GetOrientationAction"),
	"com.apple.ShortcutsActions.ShowControlCenterAction":                   appleAppIntent("ShortcutsActions", "com.apple.ShortcutsActions", "ShowControlCenterAction"),
	"com.apple.mobiletimer-framework.MobileTimerIntents.MTGetAlarmsIntent": appleAppIntent("Clock", "com.apple.clock", "AlarmEntity"),
	"com.apple.shortcuts.SearchShortcutsAction":                            appleAppIntent("Shortcuts", "com.apple.shortcuts", "SearchShortcutsAction"),
	"com.apple.weather.AddSavedLocationIntent":                             appleAppIntent("Weather", "com.apple.weather", "AddSavedLocationIntent"),
	"com.apple.weather.RemoveSavedLocationIntent":                          appleAppIntent("Weather", "com.apple.weather", "RemoveSavedLocationIntent"),
}
