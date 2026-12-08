package main

import "fmt"

// argumentUsesAttachmentCarrier keeps reference contents separate from the
// parameter envelope. Apple VariableString state uses token strings. The
// existing numeric image exceptions use NumberString state instead. Imported
// attachment-valued text fields are represented by explicit rawRef/native.ref
// source; plain references in the same imported workflow still use text state.
func argumentUsesAttachmentCarrier(arg actionArgument, parameter parameterDefinition, index int) bool {
	if isTrelloEnumParameter(getFullActionIdentifier(), parameter.key) || isEvernoteEnumParameter(getFullActionIdentifier(), parameter.key) || isWordPressStringStateParameter(getFullActionIdentifier(), parameter.key) || isReadingPublishingStringStateParameter(getFullActionIdentifier(), parameter.key) || isContentDeliveryStringStateParameter(getFullActionIdentifier(), parameter.key) || isAppleMailWorkflowEnumParameter(getFullActionIdentifier(), parameter.key) || isAppleMapsTransportationParameter(getFullActionIdentifier(), parameter.key) || isAppleSafariViewParameter(getFullActionIdentifier(), parameter.key) || isApplePreviewEnumParameter(getFullActionIdentifier(), parameter.key) || isAppleFreeformEnumParameter(getFullActionIdentifier(), parameter.key) || isAppleShortcutsEnumParameter(getFullActionIdentifier(), parameter.key) || isAppleNotesEnumParameter(getFullActionIdentifier(), parameter.key) || isAppleBooksWorkflowEnumParameter(getFullActionIdentifier(), parameter.key) {
		return true
	}
	if isNumericOrTextImageParamKey(parameter.key) {
		return true
	}
	// The native Open App window selector stores dynamic values as an
	// attachment, as observed in the original exported windowing action.
	// This enum field is not an authored text interpolation envelope.
	if getFullActionIdentifier() == "is.workflow.actions.openapp" && parameter.key == "WFWindowingFormat" {
		return true
	}
	// Imgur uses WFStringSubstitutableState for its two enum pickers. Native
	// state serialization confirms these carry an attachment, not text tokens.
	if isImgurEnumParameter(getFullActionIdentifier(), parameter.key) {
		return true
	}
	value, ok := arg.value.(varValue)
	if !ok {
		return false
	}
	if value.descriptor == nil && value.getAs == "" && value.coerce == "" {
		if resolved, found := getVariableValue(fmt.Sprint(value.value)); found && resolved != nil {
			value = *resolved
		}
	}
	if value.descriptor == nil || !value.descriptor.ExplicitNative {
		return false
	}
	identifier := getFullActionIdentifier()
	return isAttachmentCapableTextParam(identifier, parameter.key) ||
		((identifier == "is.workflow.actions.text.split" || identifier == "is.workflow.actions.text.combine") && index == 1)
}
