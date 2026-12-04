package main

import (
	"bytes"
	"crypto/sha1" // Git object identity, not an authentication or signature primitive.
	"encoding/hex"
	"fmt"
	"path"
	"reflect"
	"sort"
	"strings"
	"unicode/utf8"
)

const githubCreateOnlyFormat = "github-authenticated-create-only/1"
const githubCreateOnlySelectionSchema = "cherri-github-create-only-selection/1"

// All originals are selected and hash-pinned by the independent operator
// context. This adapter validates their relationships; it does not authenticate
// files merely because their contents contain a provider URL or a passing label.
var githubCreateOnlyOriginals = []string{
	"intent", "publication", "mutations", "tree_args",
	"refs_before", "refs_after", "peer_refs_before", "peer_refs_after",
	"commit", "parent_commit", "tree", "parent_tree",
}

type githubCreateOnlySelection struct {
	Schema     string `json:"schema"`
	Repository string `json:"repository"`
	Source     string `json:"source"`
	Tree       string `json:"tree"`
	Parent     string `json:"parent"`
	Ref        string `json:"ref"`
	StartedAt  string `json:"startedAt"`
	FinishedAt string `json:"finishedAt"`
}
type githubTreeRow struct {
	Path string
	Mode string
	Type string
	SHA  string
	Size int64
}
type githubTreeArgument struct {
	Path    string  `json:"path"`
	Mode    string  `json:"mode"`
	Type    string  `json:"type"`
	Content *string `json:"content"`
}
type githubTreeArguments struct {
	Repository string               `json:"repository_full_name"`
	BaseTree   string               `json:"base_tree_sha"`
	Elements   []githubTreeArgument `json:"tree_elements"`
}

func githubOwnedRef(ref string) bool {
	if !strings.HasPrefix(ref, "refs/heads/agent/") && !strings.HasPrefix(ref, "refs/heads/repair/") {
		return false
	}
	return githubValidHeadRef(ref)
}

func githubValidHeadRef(ref string) bool {
	if !strings.HasPrefix(ref, "refs/heads/") || !utf8.ValidString(ref) ||
		strings.ContainsAny(ref, " ~^:?*[\\") || strings.Contains(ref, "..") ||
		strings.Contains(ref, "@{") || strings.Contains(ref, "//") {
		return false
	}
	for _, r := range ref {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	for _, component := range strings.Split(ref, "/") {
		if component == "" || strings.HasPrefix(component, ".") ||
			strings.HasSuffix(component, ".") || strings.HasSuffix(component, ".lock") {
			return false
		}
	}
	return true
}

func githubPublicationInventory(p finalProvenancePublication, files map[string]finalProvenanceFile, exclusive bool) bool {
	if p.Format != githubCreateOnlyFormat || p.Result == "" || len(p.Receipts) != len(githubCreateOnlyOriginals) ||
		len(p.Streams) != 0 || p.Push != "" || p.Ref != "" || p.Commit != "" ||
		p.PushStreams != nil || p.Reconciliation != nil {
		return false
	}
	seen := map[string]bool{p.Result: true}
	if _, ok := files[p.Result]; !ok {
		return false
	}
	for _, name := range githubCreateOnlyOriginals {
		id := p.Receipts[name]
		if id == "" || seen[id] {
			return false
		}
		if _, ok := files[id]; !ok {
			return false
		}
		seen[id] = true
	}
	return !exclusive || len(files) == len(seen)
}

// The existing Oracle context remains exactly its original 64-file protocol.
// The GitHub route has a different, explicit 13-file inventory. Neither may
// borrow the other's labels or pass on a summary without its raw originals.
func ownedBaselinePublicationContext(expected baselineExpected) bool {
	s, p := expected.Source, expected.Publication
	if !strings.HasPrefix(s.LocalRef, "refs/heads/agent/") || !githubValidHeadRef(s.LocalRef) ||
		p.PublisherRef != s.LocalRef {
		return false
	}
	switch p.Format {
	case "oracle-atomic-create-only/1":
		return strings.HasPrefix(s.PublishedRef, "refs/heads/agent/") && len(expected.Files) == 64
	case githubCreateOnlyFormat:
		return githubOwnedRef(s.PublishedRef) && githubPublicationInventory(p, expected.Files, true)
	case githubBlobCreateOnlyFormat:
		return githubOwnedRef(s.PublishedRef) && githubBlobPublicationInventory(p, expected.Files, true)
	default:
		return false
	}
}

func githubOriginalArray(data []byte) ([]map[string]any, error) {
	wrapped := append([]byte("{\"items\":"), data...)
	wrapped = append(wrapped, '}')
	object, err := decodeNativeEncodingObject(wrapped)
	if err != nil {
		return nil, err
	}
	raw, ok := object["items"].([]any)
	if !ok {
		return nil, fmt.Errorf("GITHUB_PUBLICATION_ORIGINAL_ARRAY")
	}
	rows := make([]map[string]any, 0, len(raw))
	for _, value := range raw {
		row, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("GITHUB_PUBLICATION_ORIGINAL_ARRAY_ROW")
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func githubOriginalRefs(data []byte, repository string) (map[string]string, error) {
	rows, err := githubOriginalArray(data)
	if err != nil || len(rows) == 0 || len(rows) > 10000 {
		return nil, fmt.Errorf("GITHUB_PUBLICATION_REF_INVENTORY")
	}
	out := map[string]string{}
	api := "https://api.github.com/repos/" + repository + "/git/"
	for _, row := range rows {
		ref := finalProvenanceString(row, "ref")
		object := finalProvenanceObject(row, "object")
		sha := finalProvenanceString(object, "sha")
		if !githubValidHeadRef(ref) || out[ref] != "" || !finalProvenanceHex(sha, 40) ||
			finalProvenanceString(row, "url") != api+"refs/"+strings.TrimPrefix(ref, "refs/") ||
			finalProvenanceString(object, "type") != "commit" ||
			finalProvenanceString(object, "url") != api+"commits/"+sha {
			return nil, fmt.Errorf("GITHUB_PUBLICATION_REF_IDENTITY")
		}
		out[ref] = sha
	}
	if out["refs/heads/main"] == "" {
		return nil, fmt.Errorf("GITHUB_PUBLICATION_MAIN_MISSING")
	}
	return out, nil
}

func githubObjectSHA(kind string, data []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "%s %d%c", kind, len(data), byte(0))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

func githubTreePath(name string) bool {
	return name != "" && utf8.ValidString(name) && !strings.ContainsRune(name, 0) &&
		!strings.Contains(name, "\\") && !strings.HasPrefix(name, "/") &&
		path.Clean(name) == name && name != ".." && !strings.HasPrefix(name, "../") &&
		!strings.Contains("/"+name+"/", "/.git/")
}

// Rebuild every directory object from the complete recursive provider body.
// Merely checking its top-level sha would not detect an omitted or replaced row.
func githubOriginalTree(data []byte, repository, expected string) (map[string]githubTreeRow, error) {
	object, err := decodeNativeEncodingObject(data)
	if err != nil || finalProvenanceString(object, "sha") != expected ||
		!finalProvenanceBool(object, "truncated", false) ||
		finalProvenanceString(object, "url") != "https://api.github.com/repos/"+repository+"/git/trees/"+expected {
		return nil, fmt.Errorf("GITHUB_PUBLICATION_TREE_HEADER")
	}
	raw := finalProvenanceArray(object, "tree")
	if len(raw) == 0 || len(raw) > 20000 {
		return nil, fmt.Errorf("GITHUB_PUBLICATION_TREE_INVENTORY")
	}
	rows := map[string]githubTreeRow{"": {Path: "", Mode: "040000", Type: "tree", SHA: expected}}
	for _, value := range raw {
		entry, ok := value.(map[string]any)
		name := finalProvenanceString(entry, "path")
		row := githubTreeRow{Path: name, Mode: finalProvenanceString(entry, "mode"), Type: finalProvenanceString(entry, "type"), SHA: finalProvenanceString(entry, "sha")}
		_, duplicate := rows[name]
		if !ok || !githubTreePath(name) || duplicate || !finalProvenanceHex(row.SHA, 40) {
			return nil, fmt.Errorf("GITHUB_PUBLICATION_TREE_PATH")
		}
		kind := ""
		if row.Type == "tree" && row.Mode == "040000" {
			kind = "trees"
			if _, present := entry["size"]; present {
				return nil, fmt.Errorf("GITHUB_PUBLICATION_DIRECTORY_SIZE")
			}
		} else if row.Type == "blob" && (row.Mode == "100644" || row.Mode == "100755" || row.Mode == "120000") {
			kind = "blobs"
			var valid bool
			row.Size, valid = finalProvenanceNumber(entry, "size")
			if !valid || row.Size < 0 {
				return nil, fmt.Errorf("GITHUB_PUBLICATION_BLOB_SIZE")
			}
		} else {
			return nil, fmt.Errorf("GITHUB_PUBLICATION_TREE_KIND")
		}
		if finalProvenanceString(entry, "url") != "https://api.github.com/repos/"+repository+"/git/"+kind+"/"+row.SHA {
			return nil, fmt.Errorf("GITHUB_PUBLICATION_TREE_OBJECT_URL")
		}
		rows[name] = row
	}
	children := map[string][]githubTreeRow{}
	blobs := map[string]githubTreeRow{}
	for name, row := range rows {
		if name == "" {
			continue
		}
		parent := path.Dir(name)
		if parent == "." {
			parent = ""
		}
		if rows[parent].Type != "tree" {
			return nil, fmt.Errorf("GITHUB_PUBLICATION_TREE_PARENT")
		}
		children[parent] = append(children[parent], row)
		if row.Type == "blob" {
			blobs[name] = row
		}
	}
	for name, row := range rows {
		if row.Type != "tree" {
			continue
		}
		entries := children[name]
		key := func(entry githubTreeRow) string {
			s := path.Base(entry.Path)
			if entry.Type == "tree" {
				s += "/"
			}
			return s
		}
		sort.Slice(entries, func(i, j int) bool { return key(entries[i]) < key(entries[j]) })
		var content bytes.Buffer
		for _, entry := range entries {
			mode := entry.Mode
			if mode == "040000" {
				mode = "40000"
			}
			fmt.Fprintf(&content, "%s %s%c", mode, path.Base(entry.Path), byte(0))
			id, _ := hex.DecodeString(entry.SHA)
			content.Write(id)
		}
		if githubObjectSHA("tree", content.Bytes()) != row.SHA {
			return nil, fmt.Errorf("GITHUB_PUBLICATION_TREE_MERKLE")
		}
	}
	return blobs, nil
}

func githubPublicationTreeDelta(in *finalProvenanceInputs, p finalProvenancePublication, s finalProvenanceSource, parentTree string) error {
	var args githubTreeArguments
	if err := decodeEditorJSON(in.Bytes[p.Receipts["tree_args"]], &args); err != nil ||
		args.Repository != s.Repository || args.BaseTree != parentTree || len(args.Elements) == 0 || len(args.Elements) > 512 {
		return fmt.Errorf("GITHUB_PUBLICATION_TREE_ARGUMENTS")
	}
	before, err := githubOriginalTree(in.Bytes[p.Receipts["parent_tree"]], s.Repository, parentTree)
	if err != nil {
		return err
	}
	after, err := githubOriginalTree(in.Bytes[p.Receipts["tree"]], s.Repository, s.Tree)
	if err != nil {
		return err
	}
	changes := map[string]githubTreeRow{}
	for _, element := range args.Elements {
		if !githubTreePath(element.Path) || element.Content == nil || !utf8.ValidString(*element.Content) ||
			element.Type != "blob" || (element.Mode != "100644" && element.Mode != "100755" && element.Mode != "120000") {
			return fmt.Errorf("GITHUB_PUBLICATION_UNREVIEWED_TREE_OPERATION")
		}
		if _, exists := changes[element.Path]; exists {
			return fmt.Errorf("GITHUB_PUBLICATION_DUPLICATE_TREE_OPERATION")
		}
		data := []byte(*element.Content)
		want := githubTreeRow{Path: element.Path, Mode: element.Mode, Type: "blob", SHA: githubObjectSHA("blob", data), Size: int64(len(data))}
		if after[element.Path] != want || before[element.Path] == want {
			return fmt.Errorf("GITHUB_PUBLICATION_CHANGED_BLOB_IDENTITY")
		}
		changes[element.Path] = want
	}
	for name, prior := range before {
		if _, changed := changes[name]; !changed && after[name] != prior {
			return fmt.Errorf("GITHUB_PUBLICATION_UNDECLARED_PARENT_CHANGE")
		}
	}
	for name, current := range after {
		if _, changed := changes[name]; !changed && before[name] != current {
			return fmt.Errorf("GITHUB_PUBLICATION_UNDECLARED_NEW_BLOB")
		}
	}
	return nil
}

func githubMutationResult(row map[string]any, tool, key, expected string) bool {
	result := finalProvenanceObject(row, "result")
	actual := finalProvenanceObject(result, "structuredContent")
	return finalProvenanceString(row, "tool") == tool && finalProvenanceBool(result, "isError", false) &&
		len(actual) == 1 && finalProvenanceString(actual, key) == expected
}

func finalProvenanceGitHubPublication(in *finalProvenanceInputs, p finalProvenancePublication, s finalProvenanceSource, _ map[string]any) error {
	if !githubPublicationInventory(p, in.Expected.Files, false) ||
		!githubOwnedRef(s.PublishedRef) || !githubOwnedRef(s.LocalRef) || p.PublisherRef != s.LocalRef ||
		(s.Repository != "davidpovarsky/cherri" && s.Repository != "davidpovarsky/cherrilang.org") {
		return fmt.Errorf("GITHUB_PUBLICATION_INDEPENDENT_INVENTORY")
	}
	// Rehash every selected original here as well: callers cannot install a
	// changed object in the shared decoded-object cache and bypass the pins.
	for _, id := range append([]string{p.Result}, githubReceiptIDs(p)...) {
		b, present := in.Bytes[id]
		pin := in.Expected.Files[id]
		if !present || int64(len(b)) != pin.Bytes || finalProvenanceDigest(b) != pin.SHA256 {
			return fmt.Errorf("GITHUB_PUBLICATION_ORIGINAL_PIN")
		}
	}
	var selection githubCreateOnlySelection
	if err := decodeEditorJSON(in.Bytes[p.Result], &selection); err != nil ||
		selection.Schema != githubCreateOnlySelectionSchema || selection.Repository != s.Repository ||
		selection.Source != s.SHA || selection.Tree != s.Tree || selection.Ref != s.PublishedRef ||
		!finalProvenanceHex(selection.Parent, 40) || selection.Parent == s.SHA {
		return fmt.Errorf("GITHUB_PUBLICATION_SELECTION")
	}
	objects := map[string]map[string]any{}
	for _, name := range []string{"intent", "publication", "commit", "parent_commit"} {
		object, err := decodeNativeEncodingObject(in.Bytes[p.Receipts[name]])
		if err != nil {
			return err
		}
		objects[name] = object
	}
	intent, publication := objects["intent"], objects["publication"]
	commit, parent := objects["commit"], objects["parent_commit"]
	branch := strings.TrimPrefix(s.PublishedRef, "refs/heads/")
	if finalProvenanceString(intent, "branch") != branch || finalProvenanceString(intent, "parent") != selection.Parent ||
		finalProvenanceString(intent, "expectedTree") != s.Tree || !finalProvenanceBool(intent, "mainMutation", false) ||
		finalProvenanceString(intent, "at") != selection.StartedAt ||
		finalProvenanceString(publication, "source") != s.SHA || finalProvenanceString(publication, "tree") != s.Tree ||
		finalProvenanceString(publication, "parent") != selection.Parent || finalProvenanceString(publication, "branch") != branch ||
		finalProvenanceString(publication, "recordedUTC") != selection.FinishedAt ||
		finalProvenanceString(publication, "status") != "PASS_PUBLICATION_SOURCE_ONLY" ||
		!finalProvenanceBool(publication, "mainsUnchanged", true) || !finalProvenanceBool(publication, "allPriorHeadsPreserved", true) {
		return fmt.Errorf("GITHUB_PUBLICATION_ORIGINAL_BINDING")
	}
	api := "https://api.github.com/repos/" + s.Repository + "/git/"
	parentTree := finalProvenanceString(finalProvenanceObject(parent, "tree"), "sha")
	parents := finalProvenanceArray(commit, "parents")
	if finalProvenanceString(commit, "sha") != s.SHA || finalProvenanceString(commit, "url") != api+"commits/"+s.SHA ||
		finalProvenanceString(finalProvenanceObject(commit, "tree"), "sha") != s.Tree ||
		finalProvenanceString(finalProvenanceObject(commit, "tree"), "url") != api+"trees/"+s.Tree ||
		len(parents) != 1 || finalProvenanceString(parent, "sha") != selection.Parent ||
		finalProvenanceString(parent, "url") != api+"commits/"+selection.Parent || !finalProvenanceHex(parentTree, 40) ||
		finalProvenanceString(finalProvenanceObject(parent, "tree"), "url") != api+"trees/"+parentTree {
		return fmt.Errorf("GITHUB_PUBLICATION_COMMIT_TREE_PARENT")
	}
	parentRow, ok := parents[0].(map[string]any)
	if !ok || finalProvenanceString(parentRow, "sha") != selection.Parent ||
		finalProvenanceString(parentRow, "url") != api+"commits/"+selection.Parent {
		return fmt.Errorf("GITHUB_PUBLICATION_SOLE_PARENT")
	}
	start, e1 := finalProvenanceTime(selection.StartedAt)
	finish, e2 := finalProvenanceTime(selection.FinishedAt)
	created, e3 := finalProvenanceTime(finalProvenanceString(finalProvenanceObject(commit, "committer"), "date"))
	prior, e4 := finalProvenanceTime(finalProvenanceString(finalProvenanceObject(parent, "committer"), "date"))
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || finish.Before(start) ||
		created.Unix() < start.Unix() || created.After(finish) || prior.After(start) {
		return fmt.Errorf("GITHUB_PUBLICATION_CHRONOLOGY")
	}
	peer := "davidpovarsky/cherrilang.org"
	ownCount, peerCount := "compilerHeads", "docsHeads"
	if s.Repository == peer {
		peer = "davidpovarsky/cherri"
		ownCount, peerCount = peerCount, ownCount
	}
	sets := map[string]map[string]string{}
	for _, item := range []struct{ name, repo string }{
		{"refs_before", s.Repository}, {"refs_after", s.Repository},
		{"peer_refs_before", peer}, {"peer_refs_after", peer},
	} {
		refs, err := githubOriginalRefs(in.Bytes[p.Receipts[item.name]], item.repo)
		if err != nil {
			return err
		}
		sets[item.name] = refs
	}
	before, after := sets["refs_before"], sets["refs_after"]
	if before[s.PublishedRef] != "" || after[s.PublishedRef] != s.SHA || len(after) != len(before)+1 ||
		!reflect.DeepEqual(sets["peer_refs_before"], sets["peer_refs_after"]) {
		return fmt.Errorf("GITHUB_PUBLICATION_CREATE_ONLY_REF_DELTA")
	}
	for ref, sha := range before {
		if after[ref] != sha {
			return fmt.Errorf("GITHUB_PUBLICATION_UNRELATED_REF_CHANGED")
		}
	}
	for field, count := range map[string]int{
		ownCount + "Before": len(before), ownCount + "After": len(after),
		peerCount + "Before": len(sets["peer_refs_before"]), peerCount + "After": len(sets["peer_refs_after"]),
	} {
		n, ok := finalProvenanceNumber(publication, field)
		if !ok || n != int64(count) {
			return fmt.Errorf("GITHUB_PUBLICATION_REF_COUNT")
		}
	}
	mutations, mutationErr := githubOriginalArray(in.Bytes[p.Receipts["mutations"]])
	if mutationErr != nil || len(mutations) != 3 {
		return fmt.Errorf("GITHUB_PUBLICATION_MUTATION_INVENTORY")
	}
	if !githubMutationResult(mutations[0], "github_create_tree", "sha", s.Tree) ||
		!githubMutationResult(mutations[1], "github_create_commit", "sha", s.SHA) ||
		!githubMutationResult(mutations[2], "github_create_branch", "branch", branch) {
		return fmt.Errorf("GITHUB_PUBLICATION_MUTATION_RESULT")
	}
	argPin := finalProvenanceObject(mutations[0], "argumentsOriginal")
	argBytes, valid := finalProvenanceNumber(argPin, "bytes")
	pin := in.Expected.Files[p.Receipts["tree_args"]]
	if !valid || argBytes != pin.Bytes || finalProvenanceString(argPin, "sha256") != pin.SHA256 {
		return fmt.Errorf("GITHUB_PUBLICATION_TREE_ARGUMENT_PIN")
	}
	commitArgs := finalProvenanceObject(mutations[1], "args")
	message := finalProvenanceString(commit, "message")
	if len(commitArgs) != 4 || message == "" || finalProvenanceString(intent, "message") != message ||
		finalProvenanceString(commitArgs, "repository_full_name") != s.Repository ||
		finalProvenanceString(commitArgs, "parent_sha") != selection.Parent ||
		finalProvenanceString(commitArgs, "tree_sha") != s.Tree || finalProvenanceString(commitArgs, "message") != message {
		return fmt.Errorf("GITHUB_PUBLICATION_COMMIT_ARGUMENTS")
	}
	branchArgs := finalProvenanceObject(mutations[2], "args")
	if len(branchArgs) != 3 || finalProvenanceString(branchArgs, "repository_full_name") != s.Repository ||
		finalProvenanceString(branchArgs, "branch_name") != branch || finalProvenanceString(branchArgs, "sha") != s.SHA {
		return fmt.Errorf("GITHUB_PUBLICATION_BRANCH_ARGUMENTS")
	}
	return githubPublicationTreeDelta(in, p, s, parentTree)
}

func githubReceiptIDs(p finalProvenancePublication) []string {
	ids := make([]string, 0, len(githubCreateOnlyOriginals))
	for _, name := range githubCreateOnlyOriginals {
		ids = append(ids, p.Receipts[name])
	}
	return ids
}
