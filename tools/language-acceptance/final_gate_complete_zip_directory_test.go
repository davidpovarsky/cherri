package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"testing"
)

type completeNativeDirectoryReader struct {
	*bytes.Reader
	reads    int
	cancelAt int64
	cancel   context.CancelFunc
}

func (reader *completeNativeDirectoryReader) ReadAt(body []byte, offset int64) (int, error) {
	reader.reads++
	n, err := reader.Reader.ReadAt(body, offset)
	if reader.cancel != nil && offset == reader.cancelAt && len(body) == 46 {
		reader.cancel()
	}
	return n, err
}

func completeNativeTestZIP64(raw []byte) []byte {
	end := len(raw) - 22
	eocd := append([]byte(nil), raw[end:]...)
	count := uint64(binary.LittleEndian.Uint16(eocd[10:]))
	size := uint64(binary.LittleEndian.Uint32(eocd[12:]))
	offset := uint64(binary.LittleEndian.Uint32(eocd[16:]))
	header := make([]byte, 56)
	binary.LittleEndian.PutUint32(header, 0x06064b50)
	binary.LittleEndian.PutUint64(header[4:], 44)
	binary.LittleEndian.PutUint16(header[12:], 45)
	binary.LittleEndian.PutUint16(header[14:], 45)
	binary.LittleEndian.PutUint64(header[24:], count)
	binary.LittleEndian.PutUint64(header[32:], count)
	binary.LittleEndian.PutUint64(header[40:], size)
	binary.LittleEndian.PutUint64(header[48:], offset)
	locator := make([]byte, 20)
	binary.LittleEndian.PutUint32(locator, 0x07064b50)
	binary.LittleEndian.PutUint64(locator[8:], uint64(end))
	binary.LittleEndian.PutUint32(locator[16:], 1)
	binary.LittleEndian.PutUint16(eocd[8:], 0xffff)
	binary.LittleEndian.PutUint16(eocd[10:], 0xffff)
	binary.LittleEndian.PutUint32(eocd[12:], 0xffffffff)
	binary.LittleEndian.PutUint32(eocd[16:], 0xffffffff)
	result := append([]byte(nil), raw[:end]...)
	result = append(result, header...)
	result = append(result, locator...)
	return append(result, eocd...)
}

// The wrapped-count control uses a real central directory with 65,539 headers
// but an advertised low16 count of 3. Its preflight must stop after the three
// selected headers, before archive/zip can allocate all the unexpected Files.
func TestCompleteNativeDirectoryPreallocation(t *testing.T) {
	for _, fault := range []string{
		"positive", "positive_comment", "positive_zip64", "end_signature", "split_disk",
		"embedded_short_comment_end", "embedded_overlong_comment_end",
		"wrong_selected_count", "central_signature", "central_variable_length",
		"central_extent_gap", "wrapped_advisory_count", "zip64_missing_locator",
		"zip64_split_disk", "zip64_offset_overflow", "zip64_record_length",
		"zip64_contradictory_count", "cancelled_at_last_header",
	} {
		t.Run(fault, func(t *testing.T) {
			name, _, members := completeNativeTestArchive(t, completeNativeTestMembers())
			raw, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			end := len(raw) - 22
			central := int(binary.LittleEndian.Uint32(raw[end+16:]))
			centralSize := int(binary.LittleEndian.Uint32(raw[end+12:]))
			firstLength := 46 + int(binary.LittleEndian.Uint16(raw[central+28:])) +
				int(binary.LittleEndian.Uint16(raw[central+30:])) + int(binary.LittleEndian.Uint16(raw[central+32:]))
			last := central
			for i := 1; i < len(members); i++ {
				last += 46 + int(binary.LittleEndian.Uint16(raw[last+28:])) +
					int(binary.LittleEndian.Uint16(raw[last+30:])) + int(binary.LittleEndian.Uint16(raw[last+32:]))
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			reader := &completeNativeDirectoryReader{cancelAt: -1}
			switch fault {
			case "positive_comment":
				comment := []byte("original archive comment ending PK\x05\x06 marker")
				binary.LittleEndian.PutUint16(raw[end+20:], uint16(len(comment)))
				raw = append(raw, comment...)
			case "embedded_short_comment_end", "embedded_overlong_comment_end":
				// An otherwise complete real ZIP has an EOCD-shaped record inside
				// its real comment. Its shorter comment would select a different
				// directory in archive/zip; a truncated declared comment is also
				// rejected instead of silently searching past the ambiguity.
				fake := make([]byte, 22)
				binary.LittleEndian.PutUint32(fake, 0x06054b50)
				if fault == "embedded_overlong_comment_end" {
					binary.LittleEndian.PutUint16(fake[20:], 65535)
				}
				comment := append(append([]byte("original comment "), fake...), []byte(" tail")...)
				binary.LittleEndian.PutUint16(raw[end+20:], uint16(len(comment)))
				raw = append(raw, comment...)
			case "positive_zip64", "zip64_missing_locator", "zip64_split_disk",
				"zip64_offset_overflow", "zip64_record_length", "zip64_contradictory_count":
				raw = completeNativeTestZIP64(raw)
				locator := len(raw) - 42
				switch fault {
				case "zip64_missing_locator":
					raw[locator] ^= 1
				case "zip64_split_disk":
					binary.LittleEndian.PutUint32(raw[locator+16:], 2)
				case "zip64_offset_overflow":
					binary.LittleEndian.PutUint64(raw[locator+8:], ^uint64(0))
				case "zip64_record_length":
					binary.LittleEndian.PutUint64(raw[end+4:], ^uint64(0))
				case "zip64_contradictory_count":
					binary.LittleEndian.PutUint64(raw[end+32:], 4)
				}
			case "end_signature":
				raw[end] ^= 1
			case "split_disk":
				binary.LittleEndian.PutUint16(raw[end+4:], 1)
			case "wrong_selected_count":
				binary.LittleEndian.PutUint16(raw[end+8:], 2)
				binary.LittleEndian.PutUint16(raw[end+10:], 2)
			case "central_signature":
				raw[central] ^= 1
			case "central_variable_length":
				binary.LittleEndian.PutUint16(raw[central+28:], 65535)
			case "central_extent_gap":
				binary.LittleEndian.PutUint32(raw[end+12:], uint32(centralSize-1))
			case "wrapped_advisory_count":
				extra := bytes.Repeat(raw[central:central+firstLength], 65536)
				eocd := append([]byte(nil), raw[end:]...)
				binary.LittleEndian.PutUint32(eocd[12:], uint32(centralSize+len(extra)))
				raw = append(append(append([]byte(nil), raw[:end]...), extra...), eocd...)
			case "cancelled_at_last_header":
				reader.cancelAt, reader.cancel = int64(last), cancel
			}
			reader.Reader = bytes.NewReader(raw)
			err = completeNativeDirectoryBound(ctx, reader, int64(len(raw)), len(members))
			positive := fault == "positive" || fault == "positive_comment" || fault == "positive_zip64"
			if !positive {
				if err == nil {
					t.Fatal("invalid or unbounded directory accepted", fault)
				}
				if (fault == "embedded_short_comment_end" || fault == "embedded_overlong_comment_end") &&
					err.Error() != "COMPLETE_NATIVE_DIRECTORY_AMBIGUOUS_END" {
					t.Fatal("embedded EOCD did not fail at the parser-selection guard", err)
				}
				if fault == "wrapped_advisory_count" && reader.reads > 2+len(members) {
					t.Fatal("unselected central records were scanned", reader.reads)
				}
				return
			}
			if err != nil {
				t.Fatal("valid bounded original directory", fault, err)
			}
			if err = os.WriteFile(name, raw, 0o600); err != nil {
				t.Fatal(err)
			}
			pin := finalProvenanceFile{finalProvenanceDigest(raw), int64(len(raw))}
			if _, err = completeNativeReadArchive(ctx, name, pin, members); err != nil {
				t.Fatal("bounded valid directory failed full original CRC/content intake", fault, err)
			}
		})
	}
}
