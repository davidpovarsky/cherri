package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/electrikmilk/cherri/internal/shortcutcompare"
)

func loadMergeInput(path, edition string, data []byte) (map[string]any, error) {
	if !strings.HasSuffix(path, ".cherri") {
		return decodeMergeInput(data)
	}
	// The merge CLI loads one source at a time. Keep parser warnings off
	// its report stream and let the CLI report a failed input before exiting.
	stdout, embedded := os.Stdout, embeddedCompilerMode
	os.Stdout, embeddedCompilerMode = os.Stderr, true
	defer func() { os.Stdout, embeddedCompilerMode = stdout, embedded }()

	var result map[string]any
	err := SafeExecute(func() error {
		var err error
		switch edition {
		case "v2":
			data, err = CompileSourceToPlistWithOptions(path, string(data), CompileOptions{BuildProfile: BuildProfileRelease})
		case "one":
			data, _, err = compileOneForDebug(path, BuildProfileRelease)
		case "legacy":
			result, err = compileLegacySourceToRawMapInMemoryWithProfile(string(data), BuildProfileRelease)
			return err
		default:
			return fmt.Errorf("unknown source edition")
		}
		if err != nil {
			return err
		}
		result, err = decodeMergeInput(data)
		return err
	})
	return result, err
}

func decodeMergeInput(data []byte) (map[string]any, error) {
	// The map decoder would silently keep only the last duplicate, even
	// if the discarded field contained the entire action array.
	var trimmed = bytes.TrimSpace(data)
	if bytes.HasPrefix(trimmed, []byte("{")) {
		if !utf8.Valid(data) || shortcutcompare.CheckUniqueJSONFields(data) != nil {
			return nil, fmt.Errorf("invalid or duplicate JSON fields")
		}
	} else if bytes.HasPrefix(trimmed, []byte("<")) {
		if err := checkMergeXMLKeys(trimmed); err != nil {
			return nil, err
		}
	} else if !bytes.HasPrefix(data, []byte("bplist00")) {
		return nil, fmt.Errorf("expected an unsigned shortcut")
	}
	var doc, err = DecodeNativeShortcutDocument(data)
	if err != nil {
		return nil, err
	}
	return doc.RawRoot, nil
}

func checkMergeXMLKeys(data []byte) error {
	var decoder = xml.NewDecoder(bytes.NewReader(data))
	var stack []map[string]bool
	for {
		var token, err = decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := token.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "dict":
				stack = append(stack, map[string]bool{})
			case "key":
				var key string
				if err := decoder.DecodeElement(&key, &t); err != nil || len(stack) == 0 || stack[len(stack)-1][key] {
					return fmt.Errorf("invalid or duplicate XML key")
				}
				stack[len(stack)-1][key] = true
			}
		case xml.EndElement:
			if t.Name.Local == "dict" {
				stack = stack[:len(stack)-1]
			}
		}
	}
}
