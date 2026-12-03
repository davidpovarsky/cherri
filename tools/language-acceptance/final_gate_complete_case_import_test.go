package main

import (
	"path"
	"strings"
	"testing"
	"time"
)

// These in-memory originals are parser controls, never signed or native
// evidence. No process, owner, simulator, signer, provider, or replay is run.
type completeNativeNamedCopyTestFixture struct {
	Archive  *completeNativeArchive
	Observed *completeNativeCaseObservation
	Signed   *completeNativeSignedWorkflow
	Folder   string
	Receipt  map[string]any
	Raw      []byte
}

func (f *completeNativeNamedCopyTestFixture) put(name string, body []byte) completeNativeOriginal {
	out := "shared/" + finalProvenanceDigest(body) + "/" + path.Base(name)
	pin := completeNativeOriginal{"test-originals/" + out, int64(len(body)), finalProvenanceDigest(body)}
	f.Archive.Members[pin.Path] = finalProvenanceFile{Bytes: pin.Bytes, SHA256: pin.SHA256}
	f.Archive.Bytes[pin.Path] = append([]byte(nil), body...)
	f.Observed.Retained.ByInput[name] = out
	f.Observed.Retained.ByOutput[out] = pin
	return pin
}

func (f *completeNativeNamedCopyTestFixture) seal(t *testing.T) {
	t.Helper()
	f.put("runtime/"+f.Folder+"/named-import-copy.original.json", completeNativeTestJSON(t, f.Receipt))
}

func completeNativeNamedCopyFixture(t *testing.T, name, role string) *completeNativeNamedCopyTestFixture {
	t.Helper()
	archive := &completeNativeArchive{Members: map[string]finalProvenanceFile{}, Bytes: map[string][]byte{}}
	nonce := strings.Repeat("1", 32)
	retained := &completeNativeCaseRetained{Archive: archive, ByOutput: map[string]completeNativeOriginal{},
		ByInput: map[string]string{}, RunNonce: nonce}
	observed := &completeNativeCaseObservation{Retained: retained, Runtime: "/Users/m1/parser-control/runtime",
		Device: "12345678-1234-4321-ABCD-123456789ABC", Plan: map[string]any{"runNonce": nonce}}
	folder := "case-" + nonce + "-inputs"
	if role != "" {
		folder = path.Join(folder, role)
	}
	f := &completeNativeNamedCopyTestFixture{Archive: archive, Observed: observed, Folder: folder,
		Raw: []byte("AEA1 SYNTHETIC EXACT SIGNED BYTES WITHOUT A WORKFLOW NAME")}
	original := f.put("runtime/"+folder+"/signed.original.shortcut", f.Raw)
	f.put("runtime/"+folder+"/named-import/"+name+".shortcut", f.Raw)
	f.Signed = &completeNativeSignedWorkflow{Role: role, Name: name, Signed: original}
	row := func(filename string, inode int64) map[string]any {
		return map[string]any{"path": path.Join(observed.Runtime, folder, filename), "bytes": len(f.Raw),
			"sha256": finalProvenanceDigest(f.Raw), "identity": map[string]any{
				"st_dev": 1, "st_ino": inode, "st_mode": 0100600, "st_uid": 501, "st_gid": 20,
				"st_size": len(f.Raw), "st_mtime_ns": int64(1700000000000000000),
				"st_ctime_ns": int64(1700000000000000000), "st_nlink": 1}}
	}
	f.Receipt = map[string]any{"schema": "cherri-named-signed-import-copy/1", "expectedName": name,
		"original": row("signed.original.shortcut", 11), "copy": row("named-import/"+name+".shortcut", 12),
		"signingRepeated": false, "nativeAcceptanceGranted": false}
	f.seal(t)
	return f
}

func TestCompleteNativeNamedImportFilenamePolicy(t *testing.T) {
	valid := []string{"qa-exact-name", "בדיקת קיצור", "日本語 🐈", "Cafe\u0301", "50% #1 (copy).shortcut", strings.Repeat("א", 123)}
	for _, name := range valid {
		t.Run("valid/"+name, func(t *testing.T) {
			got, err := completeNativeNamedImportFilename(name)
			if err != nil || got != name+".shortcut" {
				t.Fatalf("verbatim valid name: %q %v", got, err)
			}
		})
	}
	invalid := []string{"", ".", "..", "../escape", "a/b", "a\\b", "a:b", " name", "name ", "name.",
		"a\x00b", "a\nb", "a\rb", "a\tb", "a\u202eb", "a\u200fb", "a\u200db", "a\u2028b", "a\u2029b",
		string([]byte{0xff}), strings.Repeat("א", 124), strings.Repeat("x", 247)}
	for i, name := range invalid {
		if got, err := completeNativeNamedImportFilename(name); err == nil || got != "" {
			t.Fatalf("unsafe name %d was accepted: %q %q %v", i, name, got, err)
		}
	}
}

func TestCompleteNativeNamedImportOriginalAndCopy(t *testing.T) {
	for _, role := range []string{"", "target", "caller"} {
		for _, name := range []string{"qa-no-root-name", "בדיקת קיצור – 日本語", "Cafe\u0301", "50% #1", "signed.original"} {
			t.Run(role+"/"+name, func(t *testing.T) {
				f := completeNativeNamedCopyFixture(t, name, role)
				got, err := completeNativeNamedImportCopy(f.Archive, f.Observed, f.Signed, f.Folder)
				want := path.Join(f.Observed.Runtime, f.Folder, "named-import", name+".shortcut")
				if err != nil || got != want {
					t.Fatalf("exact original and distinct named copy: %q %v", got, err)
				}
				body, err := f.Archive.original(f.Signed.Signed)
				if err != nil || string(body) != string(f.Raw) || f.Receipt["nativeAcceptanceGranted"] != false || f.Receipt["signingRepeated"] != false {
					t.Fatal("signing custody or parser-only scope changed", err)
				}
			})
		}
	}
}

func TestCompleteNativeNamedImportReceiptGuards(t *testing.T) {
	controls := []struct{ name, code string }{
		{"schema", "NAMED_IMPORT_RECEIPT"}, {"extra", "NAMED_IMPORT_RECEIPT"},
		{"name", "NAMED_IMPORT_RECEIPT"}, {"name_normalized", "NAMED_IMPORT_RECEIPT"},
		{"signing", "NAMED_IMPORT_RECEIPT"}, {"acceptance", "NAMED_IMPORT_RECEIPT"},
		{"original_path", "NAMED_IMPORT_FILE_BINDING"}, {"copy_path", "NAMED_IMPORT_FILE_BINDING"},
		{"copy_traversal", "NAMED_IMPORT_FILE_BINDING"}, {"copy_basename", "NAMED_IMPORT_FILE_BINDING"},
		{"copy_sha", "NAMED_IMPORT_FILE_BINDING"}, {"copy_bytes", "NAMED_IMPORT_FILE_BINDING"},
		{"row_extra", "NAMED_IMPORT_FILE_BINDING"}, {"identity_missing", "NAMED_IMPORT_FILE_IDENTITY"},
		{"identity_extra", "NAMED_IMPORT_FILE_IDENTITY"}, {"identity_bool", "NAMED_IMPORT_STAT"},
		{"identity_negative", "NAMED_IMPORT_STAT"}, {"symlink", "NAMED_IMPORT_REGULAR_SINGLE_LINK"},
		{"hardlink", "NAMED_IMPORT_REGULAR_SINGLE_LINK"}, {"stat_size", "NAMED_IMPORT_REGULAR_SINGLE_LINK"},
		{"same_inode", "NAMED_IMPORT_DISTINCT_COPY"}, {"missing_copy", "CASE_PHYSICAL_MISSING"},
		{"changed_copy", "CASE_PHYSICAL_DIGEST"}, {"changed_original", "CASE_PHYSICAL_DIGEST"},
		{"unretained_receipt", "CASE_PHYSICAL_MISSING"}, {"invalid_selected_name", "NAMED_IMPORT_NAME"},
	}
	for _, control := range controls {
		t.Run(control.name, func(t *testing.T) {
			f := completeNativeNamedCopyFixture(t, "Cafe\u0301", "target")
			original := f.Receipt["original"].(map[string]any)
			copyRow := f.Receipt["copy"].(map[string]any)
			identity := copyRow["identity"].(map[string]any)
			switch control.name {
			case "schema":
				f.Receipt["schema"] = "foreign/1"
			case "extra":
				f.Receipt["unselected"] = true
			case "name":
				f.Receipt["expectedName"] = "foreign"
			case "name_normalized":
				f.Receipt["expectedName"] = "Café"
			case "signing":
				f.Receipt["signingRepeated"] = true
			case "acceptance":
				f.Receipt["nativeAcceptanceGranted"] = true
			case "original_path":
				original["path"] = "/Users/m1/foreign/signed.original.shortcut"
			case "copy_path":
				copyRow["path"] = original["path"]
			case "copy_traversal":
				copyRow["path"] = strings.Replace(copyRow["path"].(string), "/named-import/", "/named-import/../", 1)
			case "copy_basename":
				copyRow["path"] = path.Join(f.Observed.Runtime, f.Folder, "named-import", "signed.original.shortcut")
			case "copy_sha":
				copyRow["sha256"] = strings.Repeat("d", 64)
			case "copy_bytes":
				copyRow["bytes"] = len(f.Raw) + 1
			case "row_extra":
				copyRow["substitute"] = true
			case "identity_missing":
				delete(identity, "st_ctime_ns")
			case "identity_extra":
				identity["st_atime_ns"] = 1
			case "identity_bool":
				identity["st_uid"] = true
			case "identity_negative":
				identity["st_gid"] = -1
			case "symlink":
				identity["st_mode"] = 0120600
			case "hardlink":
				identity["st_nlink"] = 2
			case "stat_size":
				identity["st_size"] = len(f.Raw) + 1
			case "same_inode":
				identity["st_dev"] = original["identity"].(map[string]any)["st_dev"]
				identity["st_ino"] = original["identity"].(map[string]any)["st_ino"]
			case "missing_copy":
				name := "runtime/" + f.Folder + "/named-import/" + f.Signed.Name + ".shortcut"
				out := f.Observed.Retained.ByInput[name]
				delete(f.Observed.Retained.ByInput, name)
				delete(f.Observed.Retained.ByOutput, out)
			case "changed_copy":
				f.put("runtime/"+f.Folder+"/named-import/"+f.Signed.Name+".shortcut", append(f.Raw, 'x'))
			case "changed_original":
				f.put("runtime/"+f.Folder+"/signed.original.shortcut", append(f.Raw, 'x'))
			case "invalid_selected_name":
				f.Signed.Name = "../escape"
			}
			f.seal(t)
			if control.name == "unretained_receipt" {
				delete(f.Observed.Retained.ByInput, "runtime/"+f.Folder+"/named-import-copy.original.json")
			}
			if got, err := completeNativeNamedImportCopy(f.Archive, f.Observed, f.Signed, f.Folder); err == nil ||
				got != "" || !strings.Contains(err.Error(), control.code) {
				t.Fatalf("fault %s: wanted %s, got %q %v", control.name, control.code, got, err)
			}
		})
	}
}

// Stop before executable/process admission. A coherent named URI reaches the
// independently retained executable check; the generic original URI cannot.
// Neither outcome is a native PASS or a successful import observation.
func TestCompleteNativeImportDispatchRequiresNamedCopyURI(t *testing.T) {
	for _, named := range []bool{false, true} {
		f := completeNativeNamedCopyFixture(t, "בדיקה 50% #1", "")
		phase := "original"
		folder := "dispatch-" + phase
		file := path.Join(f.Observed.Runtime, f.Folder, "signed.original.shortcut")
		if named {
			file = path.Join(f.Observed.Runtime, f.Folder, "named-import", f.Signed.Name+".shortcut")
		}
		result := map[string]any{"argv": []string{"xcrun", "simctl", "openurl", f.Observed.Device, completeNativeFileURI(file)},
			"observation": map[string]any{}, "details": map[string]any{}, "interruptionType": nil}
		originals := map[string]any{}
		for _, name := range []string{"started.original.json", "finished.original.json", "result.original.json", "stdout.original", "stderr.original"} {
			body := []byte{}
			row := map[string]any{}
			if strings.HasSuffix(name, ".json") {
				value := map[string]any{}
				if name == "result.original.json" {
					value = result
				}
				body = completeNativeTestJSON(t, value)
				decoded, err := decodeNativeEncodingObject(body)
				if err != nil {
					t.Fatal(err)
				}
				row["value"] = decoded
			}
			pin := f.put("runtime/"+folder+"/"+name, body)
			row["pin"] = map[string]any{"path": folder + "/" + name, "bytes": pin.Bytes, "sha256": pin.SHA256}
			originals[name] = row
		}
		selection, err := decodeNativeEncodingObject(completeNativeTestJSON(t, map[string]any{"originals": originals, "receipt": map[string]any{}}))
		if err != nil {
			t.Fatal(err)
		}
		_, err = completeNativeImportDispatch(f.Archive, f.Observed, phase, f.Signed, selection, time.Time{}, time.Time{}, completeNativeOriginal{})
		code := "COMPLETE_NATIVE_IMPORT_ACTUAL_ARGV"
		if named {
			code = "COMPLETE_NATIVE_CASE_PHYSICAL_MISSING: runtime/dispatch-original-executable.original.json"
		}
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Fatalf("named=%t must stop at %s, got %v", named, code, err)
		}
	}
}
