package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type githubPublicationFixture struct {
	root   string
	base   string
	source finalProvenanceSource
	pub    finalProvenancePublication
	in     *finalProvenanceInputs
}

func (f *githubPublicationFixture) put(t *testing.T, name string, value any) {
	t.Helper()
	id := f.pub.Receipts[name]
	if name == "selection" {
		id = f.pub.Result
	}
	if id == "" {
		t.Fatalf("unknown fixture original %q", name)
	}
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, '\n')
	f.in.Bytes[id] = b
	f.in.Expected.Files[id] = finalProvenanceFile{SHA256: finalProvenanceDigest(b), Bytes: int64(len(b))}
	delete(f.in.JSON, id)
}

func (f *githubPublicationFixture) object(t *testing.T, name string) map[string]any {
	t.Helper()
	id := f.pub.Receipts[name]
	if name == "selection" {
		id = f.pub.Result
	}
	value, err := decodeNativeEncodingObject(f.in.Bytes[id])
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func (f *githubPublicationFixture) array(t *testing.T, name string) []map[string]any {
	t.Helper()
	value, err := githubOriginalArray(f.in.Bytes[f.pub.Receipts[name]])
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func (f *githubPublicationFixture) edit(t *testing.T, name string, change func(map[string]any)) {
	t.Helper()
	o := f.object(t, name)
	change(o)
	f.put(t, name, o)
}

func (f *githubPublicationFixture) editArray(t *testing.T, name string, change func([]map[string]any) []map[string]any) {
	t.Helper()
	f.put(t, name, change(f.array(t, name)))
}

func (f *githubPublicationFixture) repinTreeArguments(t *testing.T) {
	t.Helper()
	rows := f.array(t, "mutations")
	pin := f.in.Expected.Files[f.pub.Receipts["tree_args"]]
	rows[0]["argumentsOriginal"] = map[string]any{"bytes": pin.Bytes, "sha256": pin.SHA256}
	f.put(t, "mutations", rows)
}

func (f *githubPublicationFixture) validate() error {
	f.in.Expected.Sources["implementation"] = f.source
	f.in.Expected.Publications["implementation"] = f.pub
	return finalProvenanceValidatePublication(f.in, "implementation")
}

// Real isolated Git objects supply all fixture trees and blob identities.
// Provider originals and publication operations below are explicitly synthetic:
// these controls never contact GitHub, publish a branch, or grant B01 evidence.
func githubPublicationFixtureNew(t *testing.T, repository string) *githubPublicationFixture {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	finalProvenanceTestGit(t, root, "init", "-b", "agent/synthetic-source")
	finalProvenanceTestGit(t, root, "remote", "add", "origin", "https://github.com/"+repository+".git")
	write := func(name, content string, mode os.FileMode) {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	write("source.txt", "base\n", 0600)
	write("nested.txt", "Git orders this before nested/\n", 0600)
	write("nested/deep/stable.txt", "preserved\n", 0600)
	write("run.sh", "#!/bin/sh\nexit 0\n", 0700)
	finalProvenanceTestGit(t, root, "add", ".")
	finalProvenanceTestGit(t, root, "commit", "-m", "Synthetic parent")
	base := finalProvenanceTestGit(t, root, "rev-parse", "HEAD")
	baseTree := finalProvenanceTestGit(t, root, "rev-parse", "HEAD^{tree}")
	finalProvenanceTestGit(t, root, "branch", "agent/unrelated", base)
	write("source.txt", "current-שלום\n", 0600)
	write("nested/new.txt", "added\n", 0600)
	write("nested/עברית.txt", "ערך\n", 0600)
	finalProvenanceTestGit(t, root, "add", ".")
	finalProvenanceTestGit(t, root, "commit", "-m", "Synthetic provider publication")
	sha := finalProvenanceTestGit(t, root, "rev-parse", "HEAD")
	tree := finalProvenanceTestGit(t, root, "rev-parse", "HEAD^{tree}")
	f := &githubPublicationFixture{
		root: root, base: base,
		source: finalProvenanceSource{Repository: repository, SHA: sha, Tree: tree, LocalRef: "refs/heads/agent/synthetic-source", PublishedRef: "refs/heads/repair/synthetic-provider"},
		pub:    finalProvenancePublication{Format: githubCreateOnlyFormat, Result: "gh-selection", PublisherRef: "refs/heads/agent/synthetic-source", Receipts: map[string]string{}},
		in: &finalProvenanceInputs{
			Expected: finalProvenanceExpected{Sources: map[string]finalProvenanceSource{}, Publications: map[string]finalProvenancePublication{}, Files: map[string]finalProvenanceFile{}},
			JSON:     map[string]map[string]any{}, Bytes: map[string][]byte{},
		},
	}
	for _, name := range githubCreateOnlyOriginals {
		f.pub.Receipts[name] = "gh-" + name
	}
	api := "https://api.github.com/repos/" + repository + "/git/"
	gitTree := func(commit, tree string) map[string]any {
		// --long provides exact blob byte counts; -t retains every directory.
		raw := finalProvenanceTestGit(t, root, "ls-tree", "-rz", "-t", "--long", commit)
		rows := []any{}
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
		return map[string]any{"sha": tree, "url": api + "trees/" + tree, "truncated": false, "tree": rows}
	}
	f.put(t, "parent_tree", gitTree(base, baseTree))
	f.put(t, "tree", gitTree(sha, tree))
	treeObject := func(id string) map[string]any { return map[string]any{"sha": id, "url": api + "trees/" + id} }
	f.put(t, "parent_commit", map[string]any{"sha": base, "url": api + "commits/" + base, "tree": treeObject(baseTree), "committer": map[string]any{"date": "2026-01-01T00:00:00Z"}})
	message := "Synthetic provider publication"
	f.put(t, "commit", map[string]any{
		"sha": sha, "url": api + "commits/" + sha, "tree": treeObject(tree), "message": message,
		"committer": map[string]any{"date": "2026-01-01T00:00:01Z"},
		"parents":   []any{map[string]any{"sha": base, "url": api + "commits/" + base}},
	})
	branch := strings.TrimPrefix(f.source.PublishedRef, "refs/heads/")
	f.put(t, "selection", githubCreateOnlySelection{Schema: githubCreateOnlySelectionSchema, Repository: repository, Source: sha, Tree: tree, Parent: base, Ref: f.source.PublishedRef, StartedAt: "2026-01-01T00:00:00.900Z", FinishedAt: "2026-01-01T00:00:03Z"})
	f.put(t, "intent", map[string]any{"schema": "synthetic-fixture-intent/1", "branch": branch, "parent": base, "expectedTree": tree, "at": "2026-01-01T00:00:00.900Z", "message": message, "mainMutation": false})
	own, peerCount := "compilerHeads", "docsHeads"
	peer := "davidpovarsky/cherrilang.org"
	if repository == peer {
		peer, own, peerCount = "davidpovarsky/cherri", peerCount, own
	}
	f.put(t, "publication", map[string]any{
		"schema": "synthetic-fixture-publication/1", "source": sha, "tree": tree, "parent": base, "branch": branch,
		"recordedUTC": "2026-01-01T00:00:03Z", "status": "PASS_PUBLICATION_SOURCE_ONLY",
		"mainsUnchanged": true, "allPriorHeadsPreserved": true,
		own + "Before": 2, own + "After": 3, peerCount + "Before": 1, peerCount + "After": 1,
	})
	ref := func(repo, name, id string) map[string]any {
		prefix := "https://api.github.com/repos/" + repo + "/git/"
		return map[string]any{"ref": name, "url": prefix + "refs/" + strings.TrimPrefix(name, "refs/"), "object": map[string]any{"type": "commit", "sha": id, "url": prefix + "commits/" + id}}
	}
	before := []map[string]any{ref(repository, "refs/heads/main", base), ref(repository, "refs/heads/agent/unrelated", base)}
	f.put(t, "refs_before", before)
	f.put(t, "refs_after", append(append([]map[string]any{}, before...), ref(repository, f.source.PublishedRef, sha)))
	peerRefs := []map[string]any{ref(peer, "refs/heads/main", strings.Repeat("c", 40))}
	f.put(t, "peer_refs_before", peerRefs)
	f.put(t, "peer_refs_after", peerRefs)
	elements := []any{}
	for _, change := range []struct{ name, text string }{{"source.txt", "current-שלום\n"}, {"nested/new.txt", "added\n"}, {"nested/עברית.txt", "ערך\n"}} {
		elements = append(elements, map[string]any{"path": change.name, "mode": "100644", "type": "blob", "content": change.text})
	}
	f.put(t, "tree_args", map[string]any{"repository_full_name": repository, "base_tree_sha": baseTree, "tree_elements": elements})
	success := func(key, value string) map[string]any {
		return map[string]any{"isError": false, "content": []any{map[string]any{"type": "text", "text": "Synthetic control only"}}, "structuredContent": map[string]any{key: value}}
	}
	argPin := f.in.Expected.Files[f.pub.Receipts["tree_args"]]
	f.put(t, "mutations", []any{
		map[string]any{"tool": "github_create_tree", "argumentsOriginal": map[string]any{"bytes": argPin.Bytes, "sha256": argPin.SHA256}, "result": success("sha", tree)},
		map[string]any{"tool": "github_create_commit", "args": map[string]any{"repository_full_name": repository, "parent_sha": base, "tree_sha": tree, "message": message}, "result": success("sha", sha)},
		map[string]any{"tool": "github_create_branch", "args": map[string]any{"repository_full_name": repository, "branch_name": branch, "sha": sha}, "result": success("branch", branch)},
	})
	return f
}

func TestGitHubCreateOnlyPublicationControls(t *testing.T) {
	type control struct {
		name string
		code string
		edit func(*testing.T, *githubPublicationFixture)
	}
	controls := []control{
		{"valid-real-Git-tree-synthetic-publication", "", nil},
		{"second-precision-provider-time", "", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "commit", func(o map[string]any) { finalProvenanceObject(o, "committer")["date"] = "2026-01-01T00:00:00Z" })
		}},
		{"missing-original", "ORIGINAL_PIN", func(t *testing.T, f *githubPublicationFixture) { delete(f.in.Bytes, f.pub.Receipts["tree"]) }},
		{"extra-receipt", "INDEPENDENT_INVENTORY", func(t *testing.T, f *githubPublicationFixture) { f.pub.Receipts["unreviewed"] = f.pub.Result }},
		{"aliased-original", "INDEPENDENT_INVENTORY", func(t *testing.T, f *githubPublicationFixture) {
			f.pub.Receipts["refs_after"] = f.pub.Receipts["refs_before"]
		}},
		{"primary-ref", "INDEPENDENT_INVENTORY", func(t *testing.T, f *githubPublicationFixture) { f.source.PublishedRef = "refs/heads/main" }},
		{"foreign-local-ref", "INDEPENDENT_INVENTORY", func(t *testing.T, f *githubPublicationFixture) { f.source.LocalRef = "refs/heads/main" }},
		{"different-selection-source", "SELECTION", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "selection", func(o map[string]any) { o["source"] = f.base })
		}},
		{"wrong-selection-repository", "SELECTION", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "selection", func(o map[string]any) { o["repository"] = "unrelated/repo" })
		}},
		{"intent-authorizes-main", "ORIGINAL_BINDING", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "intent", func(o map[string]any) { o["mainMutation"] = true })
		}},
		{"summary-disagrees-with-originals", "ORIGINAL_BINDING", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "publication", func(o map[string]any) { o["source"] = f.base })
		}},
		{"different-commit-tree", "COMMIT_TREE_PARENT", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "commit", func(o map[string]any) { finalProvenanceObject(o, "tree")["sha"] = strings.Repeat("e", 40) })
		}},
		{"foreign-commit-url", "COMMIT_TREE_PARENT", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "commit", func(o map[string]any) { o["url"] = "https://example.invalid/commit/" + f.source.SHA })
		}},
		{"extra-parent", "COMMIT_TREE_PARENT", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "commit", func(o map[string]any) {
				o["parents"] = append(finalProvenanceArray(o, "parents"), finalProvenanceArray(o, "parents")[0])
			})
		}},
		{"wrong-sole-parent", "SOLE_PARENT", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "commit", func(o map[string]any) {
				finalProvenanceArray(o, "parents")[0].(map[string]any)["sha"] = strings.Repeat("e", 40)
			})
		}},
		{"commit-predates-intent", "CHRONOLOGY", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "commit", func(o map[string]any) { finalProvenanceObject(o, "committer")["date"] = "2025-12-31T23:59:59Z" })
		}},
		{"commit-after-closure", "CHRONOLOGY", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "commit", func(o map[string]any) { finalProvenanceObject(o, "committer")["date"] = "2026-01-01T00:00:04Z" })
		}},
		{"destination-already-existed", "CREATE_ONLY_REF_DELTA", func(t *testing.T, f *githubPublicationFixture) { f.put(t, "refs_before", f.array(t, "refs_after")) }},
		{"main-omitted", "MAIN_MISSING", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "refs_before", func(a []map[string]any) []map[string]any { return a[1:] })
		}},
		{"duplicate-ref", "REF_IDENTITY", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "refs_after", func(a []map[string]any) []map[string]any { return append(a, a[0]) })
		}},
		{"foreign-ref-url", "REF_IDENTITY", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "refs_after", func(a []map[string]any) []map[string]any { a[0]["url"] = "https://example.invalid"; return a })
		}},
		{"non-commit-ref", "REF_IDENTITY", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "refs_after", func(a []map[string]any) []map[string]any {
				finalProvenanceObject(a[0], "object")["type"] = "tag"
				return a
			})
		}},
		{"unrelated-ref-changed", "UNRELATED_REF_CHANGED", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "refs_after", func(a []map[string]any) []map[string]any {
				o := finalProvenanceObject(a[1], "object")
				o["sha"] = f.source.SHA
				o["url"] = "https://api.github.com/repos/" + f.source.Repository + "/git/commits/" + f.source.SHA
				return a
			})
		}},
		{"peer-ref-changed", "CREATE_ONLY_REF_DELTA", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "peer_refs_after", func(a []map[string]any) []map[string]any {
				o := finalProvenanceObject(a[0], "object")
				old := finalProvenanceString(o, "sha")
				o["sha"] = strings.Repeat("e", 40)
				o["url"] = strings.Replace(finalProvenanceString(o, "url"), old, strings.Repeat("e", 40), 1)
				return a
			})
		}},
		{"incorrect-ref-count", "REF_COUNT", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "publication", func(o map[string]any) { o["compilerHeadsAfter"] = 4 })
		}},
		{"extra-mutation", "MUTATION_INVENTORY", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "mutations", func(a []map[string]any) []map[string]any { return append(a, a[2]) })
		}},
		{"update-instead-of-create", "MUTATION_RESULT", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "mutations", func(a []map[string]any) []map[string]any { a[2]["tool"] = "github_update_ref"; return a })
		}},
		{"failed-tool-result", "MUTATION_RESULT", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "mutations", func(a []map[string]any) []map[string]any {
				finalProvenanceObject(a[0], "result")["isError"] = true
				return a
			})
		}},
		{"unbound-tree-arguments", "TREE_ARGUMENT_PIN", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "mutations", func(a []map[string]any) []map[string]any {
				finalProvenanceObject(a[0], "argumentsOriginal")["bytes"] = "123"
				return a
			})
		}},
		{"commit-arguments-message", "COMMIT_ARGUMENTS", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "mutations", func(a []map[string]any) []map[string]any {
				finalProvenanceObject(a[1], "args")["message"] = "different"
				return a
			})
		}},
		{"branch-arguments-source", "BRANCH_ARGUMENTS", func(t *testing.T, f *githubPublicationFixture) {
			f.editArray(t, "mutations", func(a []map[string]any) []map[string]any {
				finalProvenanceObject(a[2], "args")["sha"] = f.base
				return a
			})
		}},
		{"truncated-current-tree", "TREE_HEADER", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree", func(o map[string]any) { o["truncated"] = true })
		}},
		{"truncated-parent-tree", "TREE_HEADER", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "parent_tree", func(o map[string]any) { o["truncated"] = true })
		}},
		{"duplicate-tree-path", "TREE_PATH", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree", func(o map[string]any) { a := finalProvenanceArray(o, "tree"); o["tree"] = append(a, a[0]) })
		}},
		{"tree-path-traversal", "TREE_PATH", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree", func(o map[string]any) { finalProvenanceArray(o, "tree")[0].(map[string]any)["path"] = "../escape" })
		}},
		{"missing-tree-row", "TREE_MERKLE", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree", func(o map[string]any) {
				a := finalProvenanceArray(o, "tree")
				kept := []any{}
				for _, v := range a {
					if finalProvenanceString(v.(map[string]any), "path") != "nested/new.txt" {
						kept = append(kept, v)
					}
				}
				o["tree"] = kept
			})
		}},
		{"changed-provider-blob-id", "TREE_MERKLE", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree", func(o map[string]any) {
				for _, v := range finalProvenanceArray(o, "tree") {
					row := v.(map[string]any)
					if finalProvenanceString(row, "path") == "source.txt" {
						row["sha"] = strings.Repeat("e", 40)
						row["url"] = "https://api.github.com/repos/" + f.source.Repository + "/git/blobs/" + strings.Repeat("e", 40)
					}
				}
			})
		}},
		{"wrong-base-tree", "TREE_ARGUMENTS", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree_args", func(o map[string]any) { o["base_tree_sha"] = f.source.Tree })
			f.repinTreeArguments(t)
		}},
		{"hidden-tree-operation-field", "TREE_ARGUMENTS", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree_args", func(o map[string]any) { finalProvenanceArray(o, "tree_elements")[0].(map[string]any)["sha"] = f.base })
			f.repinTreeArguments(t)
		}},
		{"different-authored-content", "CHANGED_BLOB_IDENTITY", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree_args", func(o map[string]any) {
				finalProvenanceArray(o, "tree_elements")[0].(map[string]any)["content"] = "different"
			})
			f.repinTreeArguments(t)
		}},
		{"duplicate-tree-operation", "DUPLICATE_TREE_OPERATION", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree_args", func(o map[string]any) {
				a := finalProvenanceArray(o, "tree_elements")
				o["tree_elements"] = append(a, a[0])
			})
			f.repinTreeArguments(t)
		}},
		{"undeclared-parent-change", "UNDECLARED_PARENT_CHANGE", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree_args", func(o map[string]any) { o["tree_elements"] = finalProvenanceArray(o, "tree_elements")[1:] })
			f.repinTreeArguments(t)
		}},
		{"undeclared-addition", "UNDECLARED_NEW_BLOB", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree_args", func(o map[string]any) {
				a := finalProvenanceArray(o, "tree_elements")
				o["tree_elements"] = []any{a[0], a[2]}
			})
			f.repinTreeArguments(t)
		}},
		{"nonblob-operation", "UNREVIEWED_TREE_OPERATION", func(t *testing.T, f *githubPublicationFixture) {
			f.edit(t, "tree_args", func(o map[string]any) {
				finalProvenanceArray(o, "tree_elements")[0].(map[string]any)["type"] = "commit"
			})
			f.repinTreeArguments(t)
		}},
		{"changed-pinned-byte-with-cached-object", "ORIGINAL_PIN", func(t *testing.T, f *githubPublicationFixture) {
			f.in.JSON[f.pub.Result] = f.object(t, "selection")
			f.in.Bytes[f.pub.Result] = append(f.in.Bytes[f.pub.Result], ' ')
		}},
	}
	for _, c := range controls {
		t.Run(c.name, func(t *testing.T) {
			f := githubPublicationFixtureNew(t, "davidpovarsky/cherri")
			if c.edit != nil {
				c.edit(t, f)
			}
			err := f.validate()
			if c.code == "" {
				if err != nil {
					t.Fatalf("positive control: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), c.code) {
				t.Fatalf("want causal rejection %s, got %v", c.code, err)
			}
		})
	}
	t.Run("documentation-repository-positive", func(t *testing.T) {
		if err := githubPublicationFixtureNew(t, "davidpovarsky/cherrilang.org").validate(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestOwnedBaselineGitHubPublication(t *testing.T) {
	for _, name := range []string{"positive", "extra-original", "hidden-index", "wrong-named-branch", "missing-original"} {
		t.Run(name, func(t *testing.T) {
			f := githubPublicationFixtureNew(t, "davidpovarsky/cherri")
			originals := t.TempDir()
			manifest := baselineManifest{Schema: "cherri-baseline-locators/1", SourceDirectory: f.root, Files: map[string]string{}}
			for id, b := range f.in.Bytes {
				p := filepath.Join(originals, id+".json")
				if err := os.WriteFile(p, b, 0600); err != nil {
					t.Fatal(err)
				}
				manifest.Files[id] = p
			}
			fixture := &ownedBaselineFixture{
				root:     f.root,
				expected: baselineExpected{Schema: "cherri-baseline-expected/1", BaseSHA: f.base, Source: f.source, Publication: f.pub, Files: f.in.Expected.Files},
				manifest: manifest,
				config:   finalProvenanceConfig{ExpectedPath: filepath.Join(t.TempDir(), "expected.json"), ManifestPath: filepath.Join(t.TempDir(), "manifest.json")},
			}
			switch name {
			case "extra-original":
				fixture.expected.Files["extra"] = f.in.Expected.Files[f.pub.Result]
				fixture.manifest.Files["extra"] = manifest.Files[f.pub.Result]
			case "hidden-index":
				finalProvenanceTestGit(t, f.root, "update-index", "--assume-unchanged", "source.txt")
			case "wrong-named-branch":
				finalProvenanceTestGit(t, f.root, "checkout", "-b", "agent/different")
			case "missing-original":
				if err := os.Remove(manifest.Files[f.pub.Receipts["tree"]]); err != nil {
					t.Fatal(err)
				}
			}
			fixture.pin(t)
			observed, err := executeOwnedBaseline(fixture.config, f.source.SHA, t.TempDir())
			if name == "positive" {
				if err != nil || observed.Status != "PASSED" || observed.ClosureComplete || observed.Scope != baselineScope {
					t.Fatalf("current owned baseline: %+v, %v", observed, err)
				}
			} else if err == nil || observed.Status == "PASSED" || observed.ClosureComplete {
				t.Fatalf("invalid baseline admitted: %+v, %v", observed, err)
			}
		})
	}
}
