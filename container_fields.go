package main

// containerReference is a variable whose whole dictionary or list becomes the
// value of a dictionary key. The Legacy syntax has no way to write one, so only
// the calls of its functions use it.
type containerReference struct {
	reference varValue
	itemType  dictDataType
}

const (
	dictionaryFieldState = "WFDictionarySubstitutableParameterState"
	arrayFieldState      = "WFArraySubstitutableParameterState"
)

// containerField writes the variable in the state that Apple gives a dictionary
// or list field. In a text field the value turns into text, and a plain
// attachment arrives empty. Measured in Apple's engine on macOS 27.3.
func containerField(itemType dictDataType, attachment any) WFDictionaryFieldValue {
	var state = dictionaryFieldState
	if itemType == itemTypeArray {
		state = arrayFieldState
	}
	return WFDictionaryFieldValue{WFSerializationType: state, Value: attachment}
}

// containerArgument keeps only text in headers and forms, because they have no
// dictionary and list fields. A JSON body has them.
func containerArgument(key string, arg actionArgument) actionArgument {
	if items, encoded := arg.value.([]WFDictionaryFieldValueItem); encoded && (key == "WFHTTPHeaders" || key == "WFFormValues") {
		arg.value = textContainerFields(items)
	}
	return arg
}

func textContainerFields(items []WFDictionaryFieldValueItem) []WFDictionaryFieldValueItem {
	var text = append([]WFDictionaryFieldValueItem(nil), items...)
	for index, item := range text {
		if field, isField := item.WFValue.(WFDictionaryFieldValue); isField && field.WFSerializationType != "WFDictionaryFieldValue" {
			text[index].WFItemType, text[index].WFValue = int(itemTypeText), field.Value
		}
	}
	return text
}

// Dictionary literals of the Legacy syntax are plain JSON, where a reference is
// always text. These marks keep the whole value: {"k": {"$dictionary": "{x}"}}.
// Imports write them for a dictionary that Shortcuts itself built this way.
var containerMarks = map[string]dictDataType{"$dictionary": itemTypeDict, "$list": itemTypeArray}

func containerMark(itemType dictDataType) string {
	for mark, marked := range containerMarks {
		if marked == itemType {
			return mark
		}
	}
	return ""
}

func markedContainer(value map[string]any) (field WFDictionaryFieldValue, marked bool) {
	if len(value) != 1 {
		return field, false
	}
	for mark, itemType := range containerMarks {
		var reference = value[mark]
		if text, isText := reference.(string); isText {
			reference = attachmentValues(text)
		}
		if text, isText := reference.(WFTextTokenString); isText && len(text.Value.AttachmentsByRange) == 1 && text.Value.String == ObjectReplaceCharStr {
			for _, attachment := range text.Value.AttachmentsByRange {
				reference = WFTextTokenAttachment{Value: attachment, WFSerializationType: "WFTextTokenAttachment"}
			}
		}
		switch typed := reference.(type) {
		case WFTextTokenAttachment:
			return containerField(itemType, typed), true
		case map[string]any:
			if typed["WFSerializationType"] == "WFTextTokenAttachment" {
				return containerField(itemType, typed), true
			}
		}
	}
	return field, false
}
