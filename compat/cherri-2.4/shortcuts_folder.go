package main

// WFWorkflowFolderPickerParameter accepts a named object state. A historical
// scalar or an object with additional fields must stay on the raw import path.
func shortcutsFolderFields(raw any) (map[string]any, bool) {
	folder, ok := raw.(map[string]any)
	if !ok {
		return nil, false
	}
	if _, ok := folder["DisplayString"].(string); !ok {
		return nil, false
	}
	if id, exists := folder["Identifier"]; exists {
		if _, ok := id.(string); !ok || id == "" || len(folder) != 2 {
			return nil, false
		}
	} else if len(folder) != 1 {
		return nil, false
	}
	return folder, true
}

func encodeShortcutsFolder(params map[string]any) {
	name, hasName := params["Folder"]
	id, hasID := params["Folder.Identifier"]
	if !hasName && !hasID {
		return
	}
	if _, ok := name.(string); !ok {
		parserError("getShortcuts requires a literal folder name when filtering.")
	}
	folder := map[string]any{"DisplayString": name}
	if hasID {
		if _, ok := id.(string); !ok {
			parserError("getShortcuts requires a literal folder identifier.")
		}
		if id != "" {
			folder["Identifier"] = id
		}
		delete(params, "Folder.Identifier")
	}
	params["Folder"] = folder
}
