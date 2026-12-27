package main

// containerReference is a variable whose whole dictionary or list becomes the
// value of a dictionary key.
type containerReference struct {
	reference varValue
	itemType  dictDataType
}

// containerField writes the variable in the state that Apple gives a dictionary
// or list field. In a text field the value turns into text, and a plain
// attachment arrives empty. Measured in Apple's engine on macOS 27.3.
func containerField(itemType dictDataType, attachment any) WFDictionaryFieldValue {
	var state = "WFDictionarySubstitutableParameterState"
	if itemType == itemTypeArray {
		state = "WFArraySubstitutableParameterState"
	}
	return WFDictionaryFieldValue{WFSerializationType: state, Value: attachment}
}

func containerItemType(reference varValue) dictDataType {
	switch referenceType(reference) {
	case Integer, Float:
		// A mutable binding can have changed type since its first assignment.
		if reference.constant && reference.getAs == "" || reference.coerce == "number" {
			return itemTypeNumber
		}
	case Dict:
		return itemTypeDict
	case Arr:
		return itemTypeArray
	}
	return itemTypeText
}

// containerFields marks the variables in a dictionary that hold a dictionary or
// a list. A variable inside quotes stays text, as its author wrote it.
func containerFields(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		var marked = make(map[string]any, len(typed))
		for key, item := range typed {
			marked[key] = containerFields(item)
		}
		return marked
	case []any:
		var marked = make([]any, len(typed))
		for index, item := range typed {
			marked[index] = containerFields(item)
		}
		return marked
	case varValue:
		if itemType := containerItemType(typed); itemType != itemTypeText {
			return containerReference{typed, itemType}
		}
	}
	return value
}

// containerArgument prepares a dictionary that is written inside an action. Only
// a JSON body has dictionary and list fields; headers and forms hold text.
func containerArgument(key string, arg actionArgument) actionArgument {
	if key == "WFJSONValues" && arg.valueType == Dict {
		arg.value = containerFields(arg.value)
	}
	return arg
}
