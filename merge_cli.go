package main

import (
	"fmt"
	"strings"
)

func loadMergeInput(path, edition string, data []byte) (map[string]any, error) {
	if strings.HasSuffix(path, ".cherri") {
		var err error
		switch edition {
		case "v2":
			data, err = CompileSourceToPlistWithOptions(path, string(data), CompileOptions{BuildProfile: BuildProfileRelease})
		case "one":
			data, _, err = compileOneForDebug(path, BuildProfileRelease)
		case "legacy":
			return compileLegacySourceToRawMapInMemoryWithProfile(string(data), BuildProfileRelease)
		default:
			return nil, fmt.Errorf("unknown source edition")
		}
		if err != nil {
			return nil, err
		}
	}
	var doc, err = DecodeNativeShortcutDocument(data)
	if err != nil {
		return nil, err
	}
	return doc.RawRoot, nil
}
