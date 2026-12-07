//go:build ios && cgo

package main

/*
#include <stdlib.h>
*/
import "C"

import "encoding/json"

// CherriEditorRequest queries one exact original document snapshot in the shared
// language service. Positions are zero-based UTF-16. The existing versioned
// analyze/close lifecycle owns source authorization. Release with CherriFree.
//
//export CherriEditorRequest
func CherriEditorRequest(requestJSON *C.char) *C.char {
	response := editorRequestForMobile(C.GoString(requestJSON))
	encoded, err := json.Marshal(response)
	if err != nil {
		return C.CString("{\"ok\":false,\"errorCode\":\"EDITOR_RESPONSE_ENCODING_FAILED\",\"error\":\"editor response encoding failed\",\"documents\":[]}")
	}
	return C.CString(string(encoded))
}
