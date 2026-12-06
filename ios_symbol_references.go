//go:build ios && cgo

package main

/*
#include <stdlib.h>
*/
import "C"

import "encoding/json"

// CherriFindReferences returns versioned original-source reference locations.
// The request uses LSP's zero-based UTF-16 positions. CherriAnalyzeVersioned
// establishes current documents first. Release the response with CherriFree.
//
//export CherriFindReferences
func CherriFindReferences(requestJSON *C.char) *C.char {
	var response = findReferencesForMobile(C.GoString(requestJSON))
	var encoded, err = json.Marshal(response)
	if err != nil {
		return C.CString("{\"ok\":false,\"error\":\"reference response encoding failed\"}")
	}
	return C.CString(string(encoded))
}

// CherriCloseEditorDocument releases one exact URI from the shared editor
// service, including its overlay. Other documents remain open.
//
//export CherriCloseEditorDocument
func CherriCloseEditorDocument(uri *C.char) {
	closeEditorDocumentForMobile(C.GoString(uri))
}
