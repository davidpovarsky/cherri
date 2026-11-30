package main

import (
	"database/sql"
	"testing"
)

// Regression for upstream v2.4.0 / 87c9811c: macOS 27 inserted fields
// between existing ToolKit columns. Exercise the actual production scanner.
func TestToolkitToolsColumnsCompatibility(t *testing.T) {
	original := toolkit
	defer func() { toolkit = original }()
	for _, tc := range []struct{ name, extra1, extra2 string }{
		{"legacy", "", ""},
		{"macOS27", "resourceURL TEXT,", "pythonName TEXT,"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := sql.Open("sqlite", ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			toolkit = db
			_, err = db.Exec(`CREATE TABLE Tools (rowId TEXT, id TEXT, toolType TEXT, ` + tc.extra1 + ` flags INTEGER, visibilityFlags INTEGER, requirements TEXT, authenticationPolicy TEXT, customIcon TEXT, ` + tc.extra2 + ` deprecationReplacementId TEXT, sourceActionProvider TEXT, outputTypeInstance TEXT, sourceContainerId INTEGER, attributionContainerId INTEGER)`)
			if err != nil {
				t.Fatal(err)
			}
			_, err = db.Exec(`INSERT INTO Tools (rowId,id,toolType,flags,visibilityFlags,requirements,authenticationPolicy,customIcon,deprecationReplacementId,sourceActionProvider,outputTypeInstance,sourceContainerId,attributionContainerId) VALUES ('r1','com.example.action','action',11,22,'requirements','auth','icon','replacement','provider','output',33,44), ('r2','com.other.action','action',1,2,NULL,NULL,NULL,NULL,NULL,NULL,3,4)`)
			if err != nil {
				t.Fatal(err)
			}
			got, err := getActions("com.example")
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 {
				t.Fatalf("rows = %d, want 1", len(got))
			}
			v := got[0]
			if v.rowId != (sql.NullString{String: "r1", Valid: true}) || v.id.String != "com.example.action" || v.toolType.String != "action" || v.flags.Int64 != 11 || v.visibilityFlags.Int64 != 22 || v.requirements.String != "requirements" || v.authenticationPolicy.String != "auth" || v.customIcon.String != "icon" || v.deprecationReplacementId.String != "replacement" || v.sourceActionProvider.String != "provider" || v.outputTypeInstance.String != "output" || v.sourceContainerId.Int64 != 33 || v.attributionContainerId.Int64 != 44 {
				t.Fatalf("incorrectly mapped ToolKit row: %+v", v)
			}
		})
	}
}
