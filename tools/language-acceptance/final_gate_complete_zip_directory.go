package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
)

// archive/zip parses all central records before callers can inspect File. Bound
// the actual central-header walk first, with constant scratch storage. A forged
// low16-bit EOCD record count cannot turn the 20k acceptance limit into a late
// allocation check. Standard and ZIP64 single-disk directory records are joined.
func completeNativeDirectoryBound(ctx context.Context, reader io.ReaderAt, size int64, expectedCount int) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if size < 22 || size > completeNativeArchiveLimit || expectedCount <= 0 || expectedCount > completeNativeMemberCount {
		return fmt.Errorf("COMPLETE_NATIVE_DIRECTORY_BOUNDS")
	}
	readAt := func(offset int64, body []byte) error {
		if offset < 0 || offset > size-int64(len(body)) {
			return fmt.Errorf("COMPLETE_NATIVE_DIRECTORY_OFFSET")
		}
		n, err := reader.ReadAt(body, offset)
		if err != nil || n != len(body) {
			return fmt.Errorf("COMPLETE_NATIVE_DIRECTORY_READ")
		}
		return nil
	}
	length := size
	if length > 22+65535 {
		length = 22 + 65535
	}
	tail := make([]byte, int(length))
	if err := readAt(size-length, tail); err != nil {
		return err
	}
	end := -1
	for at := len(tail) - 22; at >= 0; at-- {
		if binary.LittleEndian.Uint32(tail[at:]) == 0x06054b50 {
			// archive/zip chooses the last complete EOCD-shaped record even
			// when its declared comment stops before EOF. Reject that ambiguity
			// rather than checking an earlier directory than NewReader will use.
			if at+22+int(binary.LittleEndian.Uint16(tail[at+20:])) != len(tail) {
				return fmt.Errorf("COMPLETE_NATIVE_DIRECTORY_AMBIGUOUS_END")
			}
			end = at
			break
		}
	}
	if end < 0 {
		return fmt.Errorf("COMPLETE_NATIVE_DIRECTORY_END")
	}
	eocd := tail[end:]
	endOffset := size - length + int64(end)
	if binary.LittleEndian.Uint16(eocd[4:]) != 0 || binary.LittleEndian.Uint16(eocd[6:]) != 0 {
		return fmt.Errorf("COMPLETE_NATIVE_SPLIT_ARCHIVE")
	}
	diskRecords := uint64(binary.LittleEndian.Uint16(eocd[8:]))
	records := uint64(binary.LittleEndian.Uint16(eocd[10:]))
	directorySize := uint64(binary.LittleEndian.Uint32(eocd[12:]))
	directoryOffset := uint64(binary.LittleEndian.Uint32(eocd[16:]))
	directoryEnd := uint64(endOffset)
	zip64 := records == 0xffff || diskRecords == 0xffff || directorySize == 0xffffffff || directoryOffset == 0xffffffff
	var locator [20]byte
	hasLocator := endOffset >= 20 && readAt(endOffset-20, locator[:]) == nil &&
		binary.LittleEndian.Uint32(locator[:]) == 0x07064b50
	if zip64 && !hasLocator {
		return fmt.Errorf("COMPLETE_NATIVE_ZIP64_LOCATOR")
	}
	if hasLocator {
		if binary.LittleEndian.Uint32(locator[4:]) != 0 || binary.LittleEndian.Uint32(locator[16:]) != 1 {
			return fmt.Errorf("COMPLETE_NATIVE_ZIP64_SPLIT_ARCHIVE")
		}
		offset := binary.LittleEndian.Uint64(locator[8:])
		if size < 56 || offset > uint64(size)-56 {
			return fmt.Errorf("COMPLETE_NATIVE_ZIP64_OFFSET")
		}
		var header [56]byte
		if err := readAt(int64(offset), header[:]); err != nil {
			return err
		}
		recordSize := binary.LittleEndian.Uint64(header[4:])
		if binary.LittleEndian.Uint32(header[:]) != 0x06064b50 || recordSize < 44 ||
			recordSize > uint64(size)-offset-12 || offset+12+recordSize != uint64(endOffset-20) ||
			binary.LittleEndian.Uint32(header[16:]) != 0 || binary.LittleEndian.Uint32(header[20:]) != 0 {
			return fmt.Errorf("COMPLETE_NATIVE_ZIP64_END")
		}
		disk64, records64 := binary.LittleEndian.Uint64(header[24:]), binary.LittleEndian.Uint64(header[32:])
		size64, offset64 := binary.LittleEndian.Uint64(header[40:]), binary.LittleEndian.Uint64(header[48:])
		if (diskRecords != 0xffff && diskRecords != disk64) || (records != 0xffff && records != records64) ||
			(directorySize != 0xffffffff && directorySize != size64) ||
			(directoryOffset != 0xffffffff && directoryOffset != offset64) {
			return fmt.Errorf("COMPLETE_NATIVE_ZIP64_CONTRADICTORY_END")
		}
		diskRecords, records, directorySize, directoryOffset, directoryEnd = disk64, records64, size64, offset64, offset
	}
	if records != uint64(expectedCount) || diskRecords != records || records > completeNativeMemberCount ||
		directoryOffset > directoryEnd || directorySize != directoryEnd-directoryOffset {
		return fmt.Errorf("COMPLETE_NATIVE_DIRECTORY_EXTENT_OR_COUNT")
	}
	at, count := directoryOffset, 0
	for at < directoryEnd {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if count >= expectedCount || directoryEnd-at < 46 {
			return fmt.Errorf("COMPLETE_NATIVE_ACTUAL_CENTRAL_COUNT")
		}
		var header [46]byte
		if err := readAt(int64(at), header[:]); err != nil {
			return err
		}
		if binary.LittleEndian.Uint32(header[:]) != 0x02014b50 {
			return fmt.Errorf("COMPLETE_NATIVE_CENTRAL_SIGNATURE")
		}
		nameBytes := uint64(binary.LittleEndian.Uint16(header[28:]))
		entryBytes := uint64(46) + nameBytes + uint64(binary.LittleEndian.Uint16(header[30:])) +
			uint64(binary.LittleEndian.Uint16(header[32:]))
		if nameBytes == 0 || entryBytes > directoryEnd-at {
			return fmt.Errorf("COMPLETE_NATIVE_CENTRAL_ENTRY_BOUND")
		}
		at += entryBytes
		count++
	}
	if at != directoryEnd || count != expectedCount {
		return fmt.Errorf("COMPLETE_NATIVE_ACTUAL_CENTRAL_COUNT")
	}
	return ctx.Err()
}
