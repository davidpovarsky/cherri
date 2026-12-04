package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type githubBlobPublicationFixture struct {
	*githubPublicationFixture
	binarySHA string
	emptySHA  string
}

// Actual isolated Git objects carry both non-UTF8 and empty blobs. Provider
// responses and mutations remain explicitly synthetic control data; these
// tests never contact GitHub or create publication/acceptance evidence.
func githubBlobPublicationFixtureNew(t *testing.T, repository string) *githubBlobPublicationFixture {
	t.Helper()
	f := githubPublicationFixtureNew(t, repository)
	binary := []byte{'P', 'K', 0, 3, 255, 128, 0, '\n'}
	for name, body := range map[string][]byte{
		"binary.bin": binary, "nested/reused.bin": binary, "empty.bin": {},
	} {
		if err := os.WriteFile(filepath.Join(f.root, filepath.FromSlash(name)), body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	finalProvenanceTestGit(t, f.root, "add", ".")
	tree := finalProvenanceTestGit(t, f.root, "write-tree")
	message := "Synthetic existing-blob provider publication"
	// A fresh commit-tree object preserves the original single parent without
	// rewriting an existing fixture commit or any non-fixture reference.
	commit := finalProvenanceTestGit(t, f.root, "commit-tree", tree, "-p", f.base, "-m", message)
	finalProvenanceTestGit(t, f.root, "reset", "--hard", commit)
	f.source.SHA, f.source.Tree = commit, tree
	f.pub.Format = githubBlobCreateOnlyFormat
	api := "https://api.github.com/repos/" + repository + "/git/"
	f.edit(t, "selection", func(o map[string]any) {
		o["schema"], o["source"], o["tree"] = githubBlobCreateOnlySelectionSchema, commit, tree
	})
	f.edit(t, "intent", func(o map[string]any) { o["expectedTree"], o["message"] = tree, message })
	f.edit(t, "publication", func(o map[string]any) { o["source"], o["tree"] = commit, tree })
	f.edit(t, "commit", func(o map[string]any) {
		o["sha"], o["url"], o["message"] = commit, api+"commits/"+commit, message
		o["tree"] = map[string]any{"sha": tree, "url": api + "trees/" + tree}
	})
	f.editArray(t, "refs_after", func(a []map[string]any) []map[string]any {
		for _, row := range a {
			if finalProvenanceString(row, "ref") == f.source.PublishedRef {
				row["object"] = map[string]any{"type": "commit", "sha": commit, "url": api + "commits/" + commit}
			}
		}
		return a
	})
	rows := []any{}
	raw := finalProvenanceTestGit(t, f.root, "ls-tree", "-rz", "-t", "--long", commit)
	for _, item := range strings.Split(raw, "\x00") {
		if item == "" {
			continue
		}
		parts := strings.SplitN(item, "\t", 2)
		if len(parts) != 2 {
			t.Fatal("invalid real Git tree row")
		}
		head := strings.Fields(parts[0])
		if len(head) != 4 {
			t.Fatal("invalid real Git tree header")
		}
		kind := "blobs"
		if head[1] == "tree" {
			kind = "trees"
		}
		row := map[string]any{"path": parts[1], "mode": head[0], "type": head[1], "sha": head[2], "url": api + kind + "/" + head[2]}
		if head[1] == "blob" {
			size, err := strconv.ParseInt(head[3], 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			row["size"] = size
		}
		rows = append(rows, row)
	}
	f.put(t, "tree", map[string]any{"sha": tree, "url": api + "trees/" + tree, "truncated": false, "tree": rows})
	out := &githubBlobPublicationFixture{githubPublicationFixture: f, binarySHA: githubObjectSHA("blob", binary), emptySHA: githubObjectSHA("blob", nil)}
	for _, item := range []struct {
		sha  string
		body []byte
	}{{out.binarySHA, binary}, {out.emptySHA, nil}} {
		name := githubBlobReceiptPrefix + item.sha
		f.pub.Receipts[name] = "gh-blob-" + item.sha
		f.put(t, name, githubBlobOriginal{SHA: item.sha, NodeID: "Synthetic-control-node", Size: int64(len(item.body)), URL: api + "blobs/" + item.sha, Content: base64.StdEncoding.EncodeToString(item.body), Encoding: "base64"})
	}
	f.edit(t, "tree_args", func(o map[string]any) {
		elements := finalProvenanceArray(o, "tree_elements")
		for _, item := range []struct{ path, sha string }{{"binary.bin", out.binarySHA}, {"nested/reused.bin", out.binarySHA}, {"empty.bin", out.emptySHA}} {
			elements = append(elements, map[string]any{"path": item.path, "mode": "100644", "type": "blob", "sha": item.sha})
		}
		o["tree_elements"] = elements
	})
	f.editArray(t, "mutations", func(a []map[string]any) []map[string]any {
		finalProvenanceObject(finalProvenanceObject(a[0], "result"), "structuredContent")["sha"] = tree
		finalProvenanceObject(finalProvenanceObject(a[1], "result"), "structuredContent")["sha"] = commit
		args := finalProvenanceObject(a[1], "args")
		args["tree_sha"], args["message"] = tree, message
		finalProvenanceObject(a[2], "args")["sha"] = commit
		return a
	})
	f.repinTreeArguments(t)
	return out
}

func (f *githubBlobPublicationFixture) editElement(t *testing.T, path string, change func(map[string]any)) {
	t.Helper()
	f.edit(t, "tree_args", func(o map[string]any) {
		found := false
		for _, value := range finalProvenanceArray(o, "tree_elements") {
			entry := value.(map[string]any)
			if finalProvenanceString(entry, "path") == path {
				change(entry)
				found = true
			}
		}
		if !found {
			t.Fatalf("missing fixture tree element %s", path)
		}
	})
	f.repinTreeArguments(t)
}

func (f *githubBlobPublicationFixture) editBlob(t *testing.T, change func(map[string]any)) {
	t.Helper()
	f.edit(t, githubBlobReceiptPrefix+f.binarySHA, change)
}

func TestGitHubBlobCreateOnlyPublicationControls(t *testing.T) {
	controls := []struct {
		name string
		code string
		edit func(*testing.T, *githubBlobPublicationFixture)
	}{
		{"mixed-binary-UTF8-empty-and-reused-blob", "", func(t *testing.T, f *githubBlobPublicationFixture) {
			if len(f.pub.Receipts) != len(githubCreateOnlyOriginals)+2 {
				t.Fatal("reused binary blob must have exactly one independent original")
			}
		}},
		{"GitHub-wrapped-base64", "", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) {
				b := finalProvenanceString(o, "content")
				o["content"] = b[:4] + "\r\n" + b[4:] + "\n"
			})
		}},
		{"missing-blob-receipt", "UNPINNED_BLOB_ORIGINAL", func(t *testing.T, f *githubBlobPublicationFixture) {
			delete(f.pub.Receipts, githubBlobReceiptPrefix+f.binarySHA)
		}},
		{"missing-independent-blob-pin", "INDEPENDENT_INVENTORY", func(t *testing.T, f *githubBlobPublicationFixture) {
			delete(f.in.Expected.Files, f.pub.Receipts[githubBlobReceiptPrefix+f.binarySHA])
		}},
		{"missing-blob-bytes", "ORIGINAL_PIN", func(t *testing.T, f *githubBlobPublicationFixture) {
			delete(f.in.Bytes, f.pub.Receipts[githubBlobReceiptPrefix+f.binarySHA])
		}},
		{"tampered-blob-even-with-cached-object", "ORIGINAL_PIN", func(t *testing.T, f *githubBlobPublicationFixture) {
			name := githubBlobReceiptPrefix + f.binarySHA
			id := f.pub.Receipts[name]
			f.in.JSON[id] = f.object(t, name)
			f.in.Bytes[id] = append(f.in.Bytes[id], ' ')
		}},
		{"aliased-two-blob-originals", "INDEPENDENT_INVENTORY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.pub.Receipts[githubBlobReceiptPrefix+f.emptySHA] = f.pub.Receipts[githubBlobReceiptPrefix+f.binarySHA]
		}},
		{"aliased-blob-and-core-original", "INDEPENDENT_INVENTORY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.pub.Receipts[githubBlobReceiptPrefix+f.binarySHA] = f.pub.Receipts["tree"]
		}},
		{"extra-unrecognized-receipt", "INDEPENDENT_INVENTORY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.pub.Receipts["extra"] = f.pub.Result
		}},
		{"malformed-blob-receipt-key", "INDEPENDENT_INVENTORY", func(t *testing.T, f *githubBlobPublicationFixture) {
			key := githubBlobReceiptPrefix + f.binarySHA
			f.pub.Receipts[githubBlobReceiptPrefix+strings.ToUpper(f.binarySHA)] = f.pub.Receipts[key]
			delete(f.pub.Receipts, key)
		}},
		{"unused-independently-pinned-blob", "UNUSED_BLOB_ORIGINAL", func(t *testing.T, f *githubBlobPublicationFixture) {
			b := []byte("independent but unused")
			sha := githubObjectSHA("blob", b)
			key := githubBlobReceiptPrefix + sha
			f.pub.Receipts[key] = "gh-blob-" + sha
			f.put(t, key, githubBlobOriginal{SHA: sha, NodeID: "Synthetic-unused", Size: int64(len(b)), URL: "https://api.github.com/repos/" + f.source.Repository + "/git/blobs/" + sha, Content: base64.StdEncoding.EncodeToString(b), Encoding: "base64"})
		}},
		{"unknown-tree-argument-field", "TREE_ARGUMENTS", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.edit(t, "tree_args", func(o map[string]any) { o["unreviewed"] = true })
			f.repinTreeArguments(t)
		}},
		{"unknown-tree-element-field", "UNREVIEWED_TREE_OPERATION", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editElement(t, "binary.bin", func(o map[string]any) { o["encoding"] = "base64" })
		}},
		{"duplicate-tree-operation", "DUPLICATE_TREE_OPERATION", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.edit(t, "tree_args", func(o map[string]any) {
				elements := finalProvenanceArray(o, "tree_elements")
				o["tree_elements"] = append(elements, elements[len(elements)-1])
			})
			f.repinTreeArguments(t)
		}},
		{"undeclared-binary-addition", "UNDECLARED_NEW_BLOB", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.edit(t, "tree_args", func(o map[string]any) {
				kept := []any{}
				for _, entry := range finalProvenanceArray(o, "tree_elements") {
					if finalProvenanceString(entry.(map[string]any), "path") != "nested/reused.bin" {
						kept = append(kept, entry)
					}
				}
				o["tree_elements"] = kept
			})
			f.repinTreeArguments(t)
		}},
		{"both-content-and-SHA", "UNREVIEWED_TREE_OPERATION", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editElement(t, "binary.bin", func(o map[string]any) { o["content"] = "" })
		}},
		{"neither-content-nor-SHA", "UNREVIEWED_TREE_OPERATION", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editElement(t, "binary.bin", func(o map[string]any) { delete(o, "sha") })
		}},
		{"null-content-with-SHA", "UNREVIEWED_TREE_OPERATION", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editElement(t, "binary.bin", func(o map[string]any) { o["content"] = nil })
		}},
		{"null-SHA", "UNREVIEWED_TREE_OPERATION", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editElement(t, "binary.bin", func(o map[string]any) { o["sha"] = nil })
		}},
		{"malformed-SHA", "UNREVIEWED_TREE_OPERATION", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editElement(t, "binary.bin", func(o map[string]any) { o["sha"] = "not-an-object-id" })
		}},
		{"wrong-declared-blob", "CHANGED_BLOB_IDENTITY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editElement(t, "binary.bin", func(o map[string]any) { o["sha"] = f.emptySHA })
		}},
		{"wrong-mode", "CHANGED_BLOB_IDENTITY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editElement(t, "binary.bin", func(o map[string]any) { o["mode"] = "100755" })
		}},
		{"unknown-blob-original-field", "BLOB_ORIGINAL_SCHEMA", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["unknown"] = "field" })
		}},
		{"case-folded-blob-key-is-not-REST-original", "BLOB_ORIGINAL_SCHEMA", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["SHA"] = o["sha"]; delete(o, "sha") })
		}},
		{"null-blob-content", "BLOB_ORIGINAL_SCHEMA", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.edit(t, githubBlobReceiptPrefix+f.emptySHA, func(o map[string]any) { o["content"] = nil })
		}},
		{"null-blob-size", "BLOB_ORIGINAL_SCHEMA", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.edit(t, githubBlobReceiptPrefix+f.emptySHA, func(o map[string]any) { o["size"] = nil })
		}},
		{"string-blob-size", "BLOB_ORIGINAL_SCHEMA", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["size"] = "8" })
		}},
		{"wrong-repository-URL", "BLOB_ORIGINAL_IDENTITY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["url"] = "https://api.github.com/repos/unrelated/repo/git/blobs/" + f.binarySHA })
		}},
		{"URL-query-is-not-original-blob-endpoint", "BLOB_ORIGINAL_IDENTITY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["url"] = finalProvenanceString(o, "url") + "?download=1" })
		}},
		{"wrong-original-SHA", "BLOB_ORIGINAL_IDENTITY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["sha"] = f.emptySHA })
		}},
		{"wrong-encoding", "BLOB_ORIGINAL_IDENTITY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["encoding"] = "utf-8" })
		}},
		{"negative-size", "BLOB_ORIGINAL_IDENTITY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["size"] = -1 })
		}},
		{"bad-base64-alphabet", "BLOB_BASE64", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["content"] = "!!!=" })
		}},
		{"base64-spaces-are-not-line-framing", "BLOB_BASE64", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["content"] = " " + finalProvenanceString(o, "content") })
		}},
		{"noncanonical-base64-pad-bits", "BLOB_BASE64", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["content"] = "AB==" })
		}},
		{"wrong-decoded-size", "BLOB_BYTES_IDENTITY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["size"] = 9 })
		}},
		{"different-bytes-same-size", "BLOB_BYTES_IDENTITY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editBlob(t, func(o map[string]any) { o["content"] = base64.StdEncoding.EncodeToString([]byte{0, 1, 2, 3, 4, 5, 6, 7}) })
		}},
		{"version1-selection-rejected-by-version2", "SELECTION", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.edit(t, "selection", func(o map[string]any) { o["schema"] = githubCreateOnlySelectionSchema })
		}},
		{"extra-mutation-still-rejected", "MUTATION_INVENTORY", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editArray(t, "mutations", func(a []map[string]any) []map[string]any { return append(a, a[2]) })
		}},
		{"update-ref-still-rejected", "MUTATION_RESULT", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.editArray(t, "mutations", func(a []map[string]any) []map[string]any { a[2]["tool"] = "github_update_ref"; return a })
		}},
		{"truncated-tree-still-rejected", "TREE_HEADER", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.edit(t, "tree", func(o map[string]any) { o["truncated"] = true })
		}},
		{"changed-pinned-core-original-still-rejected", "ORIGINAL_PIN", func(t *testing.T, f *githubBlobPublicationFixture) {
			f.in.Bytes[f.pub.Receipts["parent_tree"]] = append(f.in.Bytes[f.pub.Receipts["parent_tree"]], ' ')
		}},
	}
	for _, c := range controls {
		t.Run(c.name, func(t *testing.T) {
			f := githubBlobPublicationFixtureNew(t, "davidpovarsky/cherri")
			if c.edit != nil {
				c.edit(t, f)
			}
			err := f.validate()
			if c.code == "" {
				if err != nil {
					t.Fatalf("positive existing-blob control: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), c.code) {
				t.Fatalf("want causal rejection %s, got %v", c.code, err)
			}
		})
	}
	t.Run("documentation-repository-positive", func(t *testing.T) {
		if err := githubBlobPublicationFixtureNew(t, "davidpovarsky/cherrilang.org").validate(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestGitHubPublicationVersionsRemainSeparate(t *testing.T) {
	t.Run("version1-rejects-SHA-only-entry", func(t *testing.T) {
		f := githubPublicationFixtureNew(t, "davidpovarsky/cherri")
		f.edit(t, "tree_args", func(o map[string]any) {
			e := finalProvenanceArray(o, "tree_elements")[0].(map[string]any)
			e["sha"] = githubObjectSHA("blob", []byte(finalProvenanceString(e, "content")))
			delete(e, "content")
		})
		f.repinTreeArguments(t)
		if err := f.validate(); err == nil || !strings.Contains(err.Error(), "TREE_ARGUMENTS") {
			t.Fatalf("content-only version1 changed: %v", err)
		}
	})
	t.Run("version2-requires-blob-original-inventory", func(t *testing.T) {
		f := githubPublicationFixtureNew(t, "davidpovarsky/cherri")
		f.pub.Format = githubBlobCreateOnlyFormat
		f.edit(t, "selection", func(o map[string]any) { o["schema"] = githubBlobCreateOnlySelectionSchema })
		if err := f.validate(); err == nil || !strings.Contains(err.Error(), "INDEPENDENT_INVENTORY") {
			t.Fatalf("version2 accepted an incomplete blob inventory: %v", err)
		}
	})
	t.Run("duplicate-blob-JSON-field-rejected", func(t *testing.T) {
		f := githubBlobPublicationFixtureNew(t, "davidpovarsky/cherri")
		id := f.pub.Receipts[githubBlobReceiptPrefix+f.binarySHA]
		b := f.in.Bytes[id]
		b = append([]byte("{\"sha\":"+strconv.Quote(f.binarySHA)+","), b[1:]...)
		f.in.Bytes[id] = b
		f.in.Expected.Files[id] = finalProvenanceFile{SHA256: finalProvenanceDigest(b), Bytes: int64(len(b))}
		if err := f.validate(); err == nil || !strings.Contains(err.Error(), "BLOB_ORIGINAL_SCHEMA") {
			t.Fatalf("duplicate raw original key accepted: %v", err)
		}
	})
}

func TestOwnedBaselineGitHubBlobPublication(t *testing.T) {
	for _, name := range []string{"positive", "extra-original", "hidden-index", "wrong-named-branch", "missing-original"} {
		t.Run(name, func(t *testing.T) {
			f := githubBlobPublicationFixtureNew(t, "davidpovarsky/cherri")
			originals := t.TempDir()
			manifest := baselineManifest{Schema: "cherri-baseline-locators/1", SourceDirectory: f.root, Files: map[string]string{}}
			for id, b := range f.in.Bytes {
				p := filepath.Join(originals, id+".json")
				if err := os.WriteFile(p, b, 0600); err != nil {
					t.Fatal(err)
				}
				manifest.Files[id] = p
			}
			fixture := &ownedBaselineFixture{root: f.root, expected: baselineExpected{Schema: "cherri-baseline-expected/1", BaseSHA: f.base, Source: f.source, Publication: f.pub, Files: f.in.Expected.Files}, manifest: manifest, config: finalProvenanceConfig{ExpectedPath: filepath.Join(t.TempDir(), "expected.json"), ManifestPath: filepath.Join(t.TempDir(), "manifest.json")}}
			switch name {
			case "extra-original":
				fixture.expected.Files["extra"] = f.in.Expected.Files[f.pub.Result]
				fixture.manifest.Files["extra"] = manifest.Files[f.pub.Result]
			case "hidden-index":
				finalProvenanceTestGit(t, f.root, "update-index", "--assume-unchanged", "source.txt")
			case "wrong-named-branch":
				finalProvenanceTestGit(t, f.root, "checkout", "-b", "agent/different")
			case "missing-original":
				if err := os.Remove(manifest.Files[f.pub.Receipts[githubBlobReceiptPrefix+f.binarySHA]]); err != nil {
					t.Fatal(err)
				}
			}
			fixture.pin(t)
			observed, err := executeOwnedBaseline(fixture.config, f.source.SHA, t.TempDir())
			if name == "positive" {
				if err != nil || observed.Status != "PASSED" || observed.ClosureComplete || observed.Scope != baselineScope {
					t.Fatalf("current owned binary baseline: %+v, %v", observed, err)
				}
			} else if err == nil || observed.Status == "PASSED" || observed.ClosureComplete {
				t.Fatalf("invalid binary baseline admitted: %+v, %v", observed, err)
			}
		})
	}
}

// The structural JSON type remains independently pinned and strict, including
// malformed raw bytes that encoding/json would otherwise replace silently.
func TestGitHubBlobOriginalStrictBytes(t *testing.T) {
	data := []byte{255, 0, 128}
	sha := githubObjectSHA("blob", data)
	value := githubBlobOriginal{SHA: sha, NodeID: "Synthetic-node", Size: int64(len(data)), URL: "https://api.github.com/repos/davidpovarsky/cherri/git/blobs/" + sha, Content: base64.StdEncoding.EncodeToString(data), Encoding: "base64"}
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	b = bytes.Replace(b, []byte(strconv.Quote(value.NodeID)), []byte{'"', 255, '"'}, 1)
	if _, err := githubPublicationBlobBytes(b, "davidpovarsky/cherri", sha); err == nil || !strings.Contains(err.Error(), "BLOB_ORIGINAL_SCHEMA") {
		t.Fatalf("invalid UTF8 raw original was accepted or rejected for an unrelated reason: %v", err)
	}
}
