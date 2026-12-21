package main

import (
	"fmt"
	"strings"
)

const nestedPreviewSourceMapVersion = 2

func normalizePreviewSourceMapVersion(version int) (int, error) {
	switch version {
	case 0, 1:
		return 1, nil
	case nestedPreviewSourceMapVersion:
		return nestedPreviewSourceMapVersion, nil
	default:
		return 0, fmt.Errorf("PREVIEW_SOURCE_MAP_VERSION_INVALID: expected 1 or 2")
	}
}

func validatePreviewSourceMapMode(version int, mode string) error {
	if version == nestedPreviewSourceMapVersion && strings.ToLower(strings.TrimSpace(mode)) != "v2" {
		return fmt.Errorf("PREVIEW_SOURCE_MAP_VERSION_INVALID: version 2 requires explicit v2 mode")
	}
	return nil
}
