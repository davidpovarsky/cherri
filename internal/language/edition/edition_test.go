package edition

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	var root = t.TempDir()
	var file = filepath.Join(root, "sub", "a.cherri")
	if err := os.Mkdir(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("show(1)"), 0600); err != nil {
		t.Fatal(err)
	}
	var check = func(path string, want ID, flags ...ID) {
		t.Helper()
		got, err := Resolve(path, flags...)
		if got != want || err != nil {
			t.Fatalf("got %q %v want %q", got, err, want)
		}
	}
	check(file, "")
	for _, e := range []ID{One, Legacy, V2, Original} {
		check(file, e, e, e)
	}
	for _, tc := range []struct {
		manifest string
		id       ID
	}{
		{`{"*":"one"}`, One},
		{`{"sub/a.cherri":"v2","old.cherri":"original-3"}`, V2},
		{`{"unrelated.cherri":"legacy"}`, ""},
	} {
		if err := os.WriteFile(filepath.Join(root, Manifest), []byte(tc.manifest), 0600); err != nil {
			t.Fatal(err)
		}
		check(file, tc.id)
	}
	for _, s := range []string{`{"*":"one","a.cherri":"legacy"}`, `{"*":"one","*":"v2"}`, `{"*":"unknown"}`, `{"../a.cherri":"one"}`, `{"*":"one"}{}`, `[1]`, `{}`, `{"*":""}`, `{"*":`} {
		if _, err := read(strings.NewReader(s), "a.cherri", ""); err == nil && s != "{}" {
			t.Errorf("accepted %s", s)
		}
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(file), Manifest), []byte(`{"*":"one"}`), 0600); err != nil {
		t.Fatal(err)
	}
	check(file, One)
	if _, err := Resolve(file, Legacy); err == nil || !strings.Contains(err.Error(), "conflicting") {
		t.Fatal(err)
	}
}
func TestKey(t *testing.T) {
	var m = map[Key]bool{}
	for _, e := range []ID{One, Legacy, V2, Original} {
		var k = Key{Edition: e, URI: "a", Content: "show(1)", Platform: "ios", Target: "27", Catalog: "a", Version: 1}
		if m[k] {
			t.Fatal("cross-edition hit")
		}
		m[k] = true
	}
}
