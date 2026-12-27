package main

import "testing"

func TestMergeRejectsLossyInput(t *testing.T) {
	for _, data := range []string{
		`{"WFWorkflowActions":[{"WFWorkflowActionIdentifier":"app.Intent"}],"WFWorkflowActions":[]}`,
		`{"WFWorkflowActions":[],"private":{"one":true,"one":false}}`,
		`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>WFWorkflowActions</key><array/><key>WFWorkflowActions</key><array/></dict></plist>`,
		"{\"WFWorkflowActions\":[],\"note\":\"\xff\"}",
		"bplist00",
		"not a plist",
	} {
		if _, err := loadMergeInput("input.shortcut", "v2", []byte(data)); err == nil {
			t.Errorf("accepted malformed %q", data)
		}
	}
}
