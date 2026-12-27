package edition

import (
	"errors"
	"io/fs"
	"path"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/workspace"
)

// CheckModule keeps project lookups for imported files within the same rooted
// workspace as the resolver, including for unsaved overlays.
func CheckModule(root *workspace.Root, file string, importer ID) error {
	if root == nil || !fs.ValidPath(file) {
		return nil
	}
	for dir := path.Dir(file); ; dir = path.Dir(dir) {
		resource, err := root.Open("entry.cherri", path.Join(dir, Manifest))
		if err == nil {
			defer resource.Close()
			_, err = read(resource.File, strings.TrimPrefix(file, dir+"/"), importer)
			return err
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if dir == "." {
			return nil
		}
	}
}
