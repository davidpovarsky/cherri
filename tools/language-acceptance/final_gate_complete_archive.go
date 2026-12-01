package main

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

const completeNativeArchiveLimit int64 = 512 * 1024 * 1024
const completeNativeMemberLimit int64 = 64 * 1024 * 1024
const completeNativeMemberCount = 20000

// These pins must come from the independently authenticated acquisition
// selection. An archive manifest cannot supply its own expected inventory.
// This layer establishes byte integrity only; the caller must separately
// authenticate the actual owner, process, source, products and device.
type completeNativeArchive struct {
	Path    string
	Pin     finalProvenanceFile
	Members map[string]finalProvenanceFile
	Bytes   map[string][]byte
}

type completeNativeOriginal struct {
	Path   string `json:"path"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

func completeNativePath(name string) bool {
	if name == "" || len(name) > 2048 || !utf8.ValidString(name) ||
		strings.ContainsAny(name, "\\:\x00") || strings.HasPrefix(name, "/") ||
		strings.HasSuffix(name, "/") || path.Clean(name) != name {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func completeNativeInventory(members map[string]finalProvenanceFile) error {
	if len(members) == 0 || len(members) > completeNativeMemberCount {
		return fmt.Errorf("COMPLETE_NATIVE_MEMBER_COUNT")
	}
	var total int64
	for name, pin := range members {
		if !completeNativePath(name) || pin.Bytes < 0 || pin.Bytes > completeNativeMemberLimit ||
			!finalProvenanceHex(pin.SHA256, 64) {
			return fmt.Errorf("COMPLETE_NATIVE_MEMBER_PIN")
		}
		if pin.Bytes > completeNativeArchiveLimit-total {
			return fmt.Errorf("COMPLETE_NATIVE_EXPANDED_LIMIT")
		}
		total += pin.Bytes
		// A file and an ancestor file cannot both be materialized. Check the
		// complete inventory, so ZIP entry ordering cannot hide the collision.
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			if _, collision := members[parent]; collision {
				return fmt.Errorf("COMPLETE_NATIVE_FILE_DIRECTORY_COLLISION")
			}
		}
	}
	return nil
}

func completeNativeReadArchive(ctx context.Context, filename string, pin finalProvenanceFile, members map[string]finalProvenanceFile) (*completeNativeArchive, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if pin.Bytes <= 0 || pin.Bytes > completeNativeArchiveLimit {
		return nil, fmt.Errorf("COMPLETE_NATIVE_ARCHIVE_BOUND")
	}
	if err := completeNativeInventory(members); err != nil {
		return nil, err
	}
	// The common reader checks an absolute regular non-symlink file, complete
	// SHA256, exact size, same open inode and stable original modification time.
	before, err := os.Lstat(filename)
	if err != nil {
		return nil, err
	}
	if _, err = finalProvenanceRead(filename, pin, false); err != nil {
		return nil, err
	}
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(before, opened) || !before.ModTime().Equal(opened.ModTime()) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_ARCHIVE_REPLACED")
	}
	if err := completeNativeDirectoryBound(ctx, file, pin.Bytes, len(members)); err != nil {
		return nil, err
	}
	reader, err := zip.NewReader(file, pin.Bytes)
	if err != nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_ZIP: %w", err)
	}
	if len(reader.File) != len(members) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_ZIP_INVENTORY")
	}
	out := &completeNativeArchive{
		Path: filename, Pin: pin, Members: make(map[string]finalProvenanceFile, len(members)),
		Bytes: make(map[string][]byte, len(members)),
	}
	for _, member := range reader.File {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		expected, present := members[member.Name]
		if !present || !completeNativePath(member.Name) || member.Flags&1 != 0 ||
			!member.Mode().IsRegular() || member.Mode()&os.ModeSymlink != 0 ||
			member.UncompressedSize64 != uint64(expected.Bytes) ||
			member.CompressedSize64 > uint64(pin.Bytes) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_ZIP_MEMBER")
		}
		if _, duplicate := out.Bytes[member.Name]; duplicate {
			return nil, fmt.Errorf("COMPLETE_NATIVE_DUPLICATE_MEMBER")
		}
		stream, openErr := member.Open()
		if openErr != nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_MEMBER_OPEN: %w", openErr)
		}
		// Reading through EOF also invokes archive/zip's CRC verification.
		body, readErr := io.ReadAll(io.LimitReader(stream, expected.Bytes+1))
		closeErr := stream.Close()
		if readErr != nil || closeErr != nil || int64(len(body)) != expected.Bytes ||
			finalProvenanceDigest(body) != expected.SHA256 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_MEMBER_BYTES_OR_CRC")
		}
		out.Members[member.Name], out.Bytes[member.Name] = expected, body
	}
	after, err := os.Lstat(filename)
	if err != nil || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_ARCHIVE_CHANGED")
	}
	if _, err = finalProvenanceRead(filename, pin, false); err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return out, nil
}

// Every semantic read is rechecked against the independently selected complete
// inventory, including when a caller has previously decoded the same object.
func (archive *completeNativeArchive) original(pin completeNativeOriginal) ([]byte, error) {
	if archive == nil || !completeNativePath(pin.Path) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_ORIGINAL_PATH")
	}
	expected, present := archive.Members[pin.Path]
	body, available := archive.Bytes[pin.Path]
	if !present || !available || pin.Bytes != expected.Bytes || pin.SHA256 != expected.SHA256 ||
		int64(len(body)) != expected.Bytes || finalProvenanceDigest(body) != expected.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_ORIGINAL_REBOUND")
	}
	return body, nil
}

func (archive *completeNativeArchive) object(pin completeNativeOriginal) (map[string]any, error) {
	body, err := archive.original(pin)
	if err != nil {
		return nil, err
	}
	return decodeNativeEncodingObject(body)
}

func (archive *completeNativeArchive) recheck(ctx context.Context) error {
	if archive == nil || len(archive.Bytes) != len(archive.Members) {
		return fmt.Errorf("COMPLETE_NATIVE_ORIGINAL_INVENTORY_CHANGED")
	}
	if err := completeNativeInventory(archive.Members); err != nil {
		return err
	}
	for name, pin := range archive.Members {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if _, err := archive.original(completeNativeOriginal{name, pin.Bytes, pin.SHA256}); err != nil {
			return err
		}
	}
	if _, err := finalProvenanceRead(archive.Path, archive.Pin, false); err != nil {
		return err
	}
	return ctx.Err()
}
