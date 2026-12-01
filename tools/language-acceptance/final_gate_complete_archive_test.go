package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type completeNativeTestMember struct {
	name string
	body []byte
	mode os.FileMode
}

func completeNativeTestArchive(t *testing.T, entries []completeNativeTestMember) (string, finalProvenanceFile, map[string]finalProvenanceFile) {
	t.Helper()
	var raw bytes.Buffer
	writer := zip.NewWriter(&raw)
	members := map[string]finalProvenanceFile{}
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Store}
		mode := entry.mode
		if mode == 0 {
			mode = 0o600
		}
		header.SetMode(mode)
		stream, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = stream.Write(entry.body); err != nil {
			t.Fatal(err)
		}
		members[entry.name] = finalProvenanceFile{finalProvenanceDigest(entry.body), int64(len(entry.body))}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "native.original.zip")
	if err := os.WriteFile(name, raw.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return name, finalProvenanceFile{finalProvenanceDigest(raw.Bytes()), int64(raw.Len())}, members
}

func completeNativeTestMembers() []completeNativeTestMember {
	return []completeNativeTestMember{
		{"bundle/manifest.original.json", []byte("{\"schema\":\"synthetic-parser-control\"}\n"), 0},
		{"shared/original-empty.stderr", nil, 0},
		{"native-engine-test/typed.original.jsonl", []byte("{\"kind\":\"not-a-native-execution\"}\n"), 0},
	}
}

// These are ZIP and integrity parser controls, never native observations or
// authenticated acquisition evidence. A successful parser grants no tier.
func TestCompleteNativeArchiveIntegrity(t *testing.T) {
	for _, fault := range []string{
		"positive", "wrong_archive_digest", "wrong_archive_size", "unselected_member",
		"missing_member", "changed_member_digest", "changed_member_size",
		"duplicate_member", "bad_crc_with_selected_archive_digest", "encrypted_member",
		"symlink_member", "pipe_member", "source_file_symlink", "cancelled",
	} {
		t.Run(fault, func(t *testing.T) {
			name, pin, members := completeNativeTestArchive(t, completeNativeTestMembers())
			ctx := context.Background()
			switch fault {
			case "wrong_archive_digest":
				pin.SHA256 = strings.Repeat("0", 64)
			case "wrong_archive_size":
				pin.Bytes++
			case "unselected_member":
				delete(members, "shared/original-empty.stderr")
			case "missing_member":
				members["selected-but-absent"] = finalProvenanceFile{finalProvenanceDigest(nil), 0}
			case "changed_member_digest":
				x := members["bundle/manifest.original.json"]
				x.SHA256 = strings.Repeat("0", 64)
				members["bundle/manifest.original.json"] = x
			case "changed_member_size":
				x := members["bundle/manifest.original.json"]
				x.Bytes++
				members["bundle/manifest.original.json"] = x
			case "duplicate_member":
				rows := completeNativeTestMembers()
				rows[2] = rows[0]
				name, pin, _ = completeNativeTestArchive(t, rows)
			case "bad_crc_with_selected_archive_digest":
				raw, err := os.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				reader, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
				if err != nil {
					t.Fatal(err)
				}
				offset, err := reader.File[0].DataOffset()
				if err != nil {
					t.Fatal(err)
				}
				raw[offset] ^= 1
				if err = os.WriteFile(name, raw, 0o600); err != nil {
					t.Fatal(err)
				}
				// Select the actual corrupted archive and payload hashes, so the
				// CRC check itself must still reject the malformed original.
				pin.SHA256 = finalProvenanceDigest(raw)
				old := members[reader.File[0].Name]
				old.SHA256 = finalProvenanceDigest(raw[offset : offset+old.Bytes])
				members[reader.File[0].Name] = old
			case "encrypted_member":
				raw, err := os.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				local := bytes.Index(raw, []byte("PK\x03\x04"))
				central := bytes.Index(raw, []byte("PK\x01\x02"))
				if local < 0 || central < 0 {
					t.Fatal("fixture has no ZIP headers")
				}
				binary.LittleEndian.PutUint16(raw[local+6:], binary.LittleEndian.Uint16(raw[local+6:])|1)
				binary.LittleEndian.PutUint16(raw[central+8:], binary.LittleEndian.Uint16(raw[central+8:])|1)
				if err = os.WriteFile(name, raw, 0o600); err != nil {
					t.Fatal(err)
				}
				pin.SHA256 = finalProvenanceDigest(raw)
			case "symlink_member", "pipe_member":
				rows := completeNativeTestMembers()
				rows[0].mode = os.ModeSymlink | 0o777
				if fault == "pipe_member" {
					rows[0].mode = os.ModeNamedPipe | 0o600
				}
				name, pin, members = completeNativeTestArchive(t, rows)
			case "source_file_symlink":
				link := filepath.Join(t.TempDir(), "alias.zip")
				if err := os.Symlink(name, link); err != nil {
					t.Fatal(err)
				}
				name = link
			case "cancelled":
				cancelled, cancel := context.WithCancel(context.Background())
				cancel()
				ctx = cancelled
			}
			observed, err := completeNativeReadArchive(ctx, name, pin, members)
			if fault != "positive" {
				if err == nil {
					t.Fatal("corrupt archive was accepted", fault)
				}
				return
			}
			if err != nil || observed == nil {
				t.Fatal("valid synthetic original", err)
			}
			if err := observed.recheck(ctx); err != nil {
				t.Fatal("unchanged archive recheck", err)
			}
			if len(observed.Bytes) != 3 || len(observed.Bytes["shared/original-empty.stderr"]) != 0 {
				t.Fatal("complete inventory or empty original lost")
			}
			selected := members["bundle/manifest.original.json"]
			object, err := observed.object(completeNativeOriginal{"bundle/manifest.original.json", selected.Bytes, selected.SHA256})
			if err != nil || object["schema"] != "synthetic-parser-control" {
				t.Fatal("original object", object, err)
			}
		})
	}
}

func TestCompleteNativeArchiveScopeAndBounds(t *testing.T) {
	good := finalProvenanceFile{finalProvenanceDigest(nil), 0}
	for _, name := range []string{"", "../outside", "a/../b", "/absolute", "a//b", "./b", "a\\b", "a:b", "a/\x00b", "a/\nb", "a/\xffb", "directory/", strings.Repeat("a", 2049)} {
		if completeNativeInventory(map[string]finalProvenanceFile{name: good}) == nil {
			t.Fatalf("unsafe member path accepted: %q", name)
		}
	}
	for _, name := range []string{"a", ".github/source.json", "shared/hash/source.original.json", "מקור/קובץ.json"} {
		if err := completeNativeInventory(map[string]finalProvenanceFile{name: good}); err != nil {
			t.Fatal("safe original path", name, err)
		}
	}
	for _, fault := range []string{"empty", "negative_bytes", "member_limit", "expanded_limit", "member_count", "parent_file", "bad_digest"} {
		t.Run(fault, func(t *testing.T) {
			members := map[string]finalProvenanceFile{"original": good}
			switch fault {
			case "empty":
				members = nil
			case "negative_bytes":
				members["original"] = finalProvenanceFile{good.SHA256, -1}
			case "member_limit":
				members["original"] = finalProvenanceFile{good.SHA256, completeNativeMemberLimit + 1}
			case "expanded_limit":
				members = map[string]finalProvenanceFile{}
				for i := 0; i < 9; i++ {
					members[strings.Repeat("x", i+1)] = finalProvenanceFile{good.SHA256, completeNativeMemberLimit}
				}
			case "member_count":
				members = map[string]finalProvenanceFile{}
				for i := 0; i <= completeNativeMemberCount; i++ {
					members[string(rune(0x1000+i))] = good
				}
			case "parent_file":
				members["original/child"] = good
			case "bad_digest":
				members["original"] = finalProvenanceFile{"no", 0}
			}
			if completeNativeInventory(members) == nil {
				t.Fatal("invalid inventory accepted", fault)
			}
		})
	}
}

func TestCompleteNativeArchiveOriginalRechecks(t *testing.T) {
	for _, fault := range []string{"mutated_decoded_bytes", "rebound_member_pin", "extra_member", "missing_member", "changed_archive_after_read", "ambiguous_json"} {
		t.Run(fault, func(t *testing.T) {
			rows := completeNativeTestMembers()
			if fault == "ambiguous_json" {
				rows[0].body = []byte("{\"schema\":\"first\",\"schema\":\"last\"}")
			}
			name, pin, members := completeNativeTestArchive(t, rows)
			observed, err := completeNativeReadArchive(context.Background(), name, pin, members)
			if err != nil {
				t.Fatal("fixture acquisition", err)
			}
			selected := members["bundle/manifest.original.json"]
			original := completeNativeOriginal{"bundle/manifest.original.json", selected.Bytes, selected.SHA256}
			switch fault {
			case "mutated_decoded_bytes":
				observed.Bytes[original.Path][0] ^= 1
			case "rebound_member_pin":
				original.SHA256 = strings.Repeat("0", 64)
			case "extra_member":
				observed.Bytes["unselected"] = nil
			case "missing_member":
				delete(observed.Bytes, original.Path)
			case "changed_archive_after_read":
				if err := os.WriteFile(name, []byte("changed actual ZIP"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			switch fault {
			case "ambiguous_json":
				_, err = observed.object(original)
			case "rebound_member_pin":
				_, err = observed.original(original)
			default:
				err = observed.recheck(context.Background())
			}
			if err == nil {
				t.Fatal("changed or ambiguous original accepted", fault)
			}
		})
	}
}
