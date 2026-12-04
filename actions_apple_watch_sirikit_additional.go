package main

// Schooltime alone declares INIntentResponseOutput=state in the original
// NanoSettings intent definition. The independently registered ToolKit result
// is a string named "Is On"; its SiriKit enum's Integer declaration must not
// turn the authoring output into a number or Boolean. No response payload is
// fabricated, and the existing no-output settings factory remains unchanged.
func newAppleWatchSchooltimeAction() *actionDefinition {
	definition := newAppleWatchSiriKitAction(
		"NPRFSetSchoolTimeIntent", "Set Schooltime",
		"Sets or toggles Schooltime on the paired Apple Watch and returns its state as text. State applies to the set operation.", true)
	definition.outputType = String
	return definition
}
