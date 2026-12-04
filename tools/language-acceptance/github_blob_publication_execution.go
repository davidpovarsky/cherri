package main

import (
	"encoding/base64"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"unicode/utf8"
)

const githubBlobCreateOnlyFormat = "github-authenticated-create-only/2"
const githubBlobCreateOnlySelectionSchema = "cherri-github-create-only-selection/2"
const githubBlobReceiptPrefix = "blob_"

// Version 1 remains content-only. Version 2 adds independently selected raw
// GitHub Git-blob GET responses for existing object IDs. A URL or an object ID
// alone is not an original; every response must have its own independent pin.
// Repeated uses of the same Git blob deliberately share one receipt by SHA.
func githubBlobPublicationInventory(p finalProvenancePublication, files map[string]finalProvenanceFile, exclusive bool) bool {
	if p.Format != githubBlobCreateOnlyFormat || p.Result == "" ||
		len(p.Receipts) <= len(githubCreateOnlyOriginals) || len(p.Receipts) > 512 ||
		len(p.Streams) != 0 || p.Push != "" || p.Ref != "" || p.Commit != "" ||
		p.PushStreams != nil || p.Reconciliation != nil {
		return false
	}
	if _, ok := files[p.Result]; !ok {
		return false
	}
	core := map[string]bool{}
	for _, name := range githubCreateOnlyOriginals {
		core[name] = true
		if p.Receipts[name] == "" {
			return false
		}
	}
	seen := map[string]bool{p.Result: true}
	for name, id := range p.Receipts {
		if !core[name] && (!strings.HasPrefix(name, githubBlobReceiptPrefix) ||
			!finalProvenanceHex(strings.TrimPrefix(name, githubBlobReceiptPrefix), 40)) {
			return false
		}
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

func githubBlobReceiptIDs(p finalProvenancePublication) []string {
	names := make([]string, 0, len(p.Receipts))
	for name := range p.Receipts {
		names = append(names, name)
	}
	sort.Strings(names)
	ids := make([]string, 0, len(names))
	for _, name := range names {
		ids = append(ids, p.Receipts[name])
	}
	return ids
}

type githubBlobOriginal struct {
	SHA      string `json:"sha"`
	NodeID   string `json:"node_id"`
	Size     int64  `json:"size"`
	URL      string `json:"url"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
}

func githubPublicationBlobBytes(data []byte, repository, expectedSHA string) ([]byte, error) {
	object, err := decodeNativeEncodingObject(data)
	var original githubBlobOriginal
	for _, key := range []string{"sha", "node_id", "size", "url", "content", "encoding"} {
		if _, present := object[key]; !present {
			return nil, fmt.Errorf("GITHUB_PUBLICATION_BLOB_ORIGINAL_SCHEMA")
		}
	}
	_, contentOK := object["content"].(string)
	size, sizeOK := finalProvenanceNumber(object, "size")
	if err != nil || !utf8.Valid(data) || len(object) != 6 ||
		!contentOK || !sizeOK || decodeEditorJSON(data, &original) != nil || size != original.Size {
		return nil, fmt.Errorf("GITHUB_PUBLICATION_BLOB_ORIGINAL_SCHEMA")
	}
	if !finalProvenanceHex(expectedSHA, 40) || original.SHA != expectedSHA ||
		original.URL != "https://api.github.com/repos/"+repository+"/git/blobs/"+expectedSHA ||
		original.NodeID == "" || original.Size < 0 || original.Encoding != "base64" {
		return nil, fmt.Errorf("GITHUB_PUBLICATION_BLOB_ORIGINAL_IDENTITY")
	}
	// GitHub wraps its base64 content in line breaks. Only that documented
	// framing is removed; spaces, non-alphabet bytes, noncanonical pad bits,
	// missing padding and trailing data remain invalid.
	compact := strings.ReplaceAll(strings.ReplaceAll(original.Content, "\r", ""), "\n", "")
	decoded, err := base64.StdEncoding.Strict().DecodeString(compact)
	if err != nil || base64.StdEncoding.EncodeToString(decoded) != compact {
		return nil, fmt.Errorf("GITHUB_PUBLICATION_BLOB_BASE64")
	}
	if int64(len(decoded)) != original.Size || githubObjectSHA("blob", decoded) != expectedSHA {
		return nil, fmt.Errorf("GITHUB_PUBLICATION_BLOB_BYTES_IDENTITY")
	}
	return decoded, nil
}

func githubBlobPublicationTreeDelta(in *finalProvenanceInputs, p finalProvenancePublication, s finalProvenanceSource, parentTree string) error {
	data := in.Bytes[p.Receipts["tree_args"]]
	args, err := decodeNativeEncodingObject(data)
	elements := finalProvenanceArray(args, "tree_elements")
	if err != nil || !utf8.Valid(data) || len(args) != 3 ||
		finalProvenanceString(args, "repository_full_name") != s.Repository ||
		finalProvenanceString(args, "base_tree_sha") != parentTree ||
		len(elements) == 0 || len(elements) > 512 {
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
	blobs := map[string][]byte{}
	for name, id := range p.Receipts {
		if strings.HasPrefix(name, githubBlobReceiptPrefix) {
			sha := strings.TrimPrefix(name, githubBlobReceiptPrefix)
			body, err := githubPublicationBlobBytes(in.Bytes[id], s.Repository, sha)
			if err != nil {
				return err
			}
			blobs[sha] = body
		}
	}
	used := map[string]bool{}
	changes := map[string]githubTreeRow{}
	for _, raw := range elements {
		element, ok := raw.(map[string]any)
		name, mode, kind := finalProvenanceString(element, "path"), finalProvenanceString(element, "mode"), finalProvenanceString(element, "type")
		content, hasContent := element["content"]
		objectID, hasSHA := element["sha"]
		if !ok || len(element) != 4 || hasContent == hasSHA || !githubTreePath(name) ||
			kind != "blob" || (mode != "100644" && mode != "100755" && mode != "120000") {
			return fmt.Errorf("GITHUB_PUBLICATION_UNREVIEWED_TREE_OPERATION")
		}
		if _, duplicate := changes[name]; duplicate {
			return fmt.Errorf("GITHUB_PUBLICATION_DUPLICATE_TREE_OPERATION")
		}
		var body []byte
		if hasContent {
			text, ok := content.(string)
			if !ok || !utf8.ValidString(text) {
				return fmt.Errorf("GITHUB_PUBLICATION_UNREVIEWED_TREE_OPERATION")
			}
			body = []byte(text)
		} else {
			sha, ok := objectID.(string)
			if !ok || !finalProvenanceHex(sha, 40) {
				return fmt.Errorf("GITHUB_PUBLICATION_UNREVIEWED_TREE_OPERATION")
			}
			var present bool
			body, present = blobs[sha]
			if !present {
				return fmt.Errorf("GITHUB_PUBLICATION_UNPINNED_BLOB_ORIGINAL")
			}
			used[sha] = true
		}
		want := githubTreeRow{Path: name, Mode: mode, Type: "blob", SHA: githubObjectSHA("blob", body), Size: int64(len(body))}
		if after[name] != want || before[name] == want {
			return fmt.Errorf("GITHUB_PUBLICATION_CHANGED_BLOB_IDENTITY")
		}
		changes[name] = want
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
	if len(used) != len(blobs) {
		return fmt.Errorf("GITHUB_PUBLICATION_UNUSED_BLOB_ORIGINAL")
	}
	return nil
}

func finalProvenanceGitHubBlobPublication(in *finalProvenanceInputs, p finalProvenancePublication, s finalProvenanceSource, _ map[string]any) error {
	if !githubBlobPublicationInventory(p, in.Expected.Files, false) ||
		!githubOwnedRef(s.PublishedRef) || !githubOwnedRef(s.LocalRef) || p.PublisherRef != s.LocalRef ||
		(s.Repository != "davidpovarsky/cherri" && s.Repository != "davidpovarsky/cherrilang.org") {
		return fmt.Errorf("GITHUB_PUBLICATION_INDEPENDENT_INVENTORY")
	}
	// Rehash every selected original here as well: callers cannot install a
	// changed object in the shared decoded-object cache and bypass the pins.
	for _, id := range append([]string{p.Result}, githubBlobReceiptIDs(p)...) {
		b, present := in.Bytes[id]
		pin := in.Expected.Files[id]
		if !present || int64(len(b)) != pin.Bytes || finalProvenanceDigest(b) != pin.SHA256 {
			return fmt.Errorf("GITHUB_PUBLICATION_ORIGINAL_PIN")
		}
	}
	var selection githubCreateOnlySelection
	if err := decodeEditorJSON(in.Bytes[p.Result], &selection); err != nil ||
		selection.Schema != githubBlobCreateOnlySelectionSchema || selection.Repository != s.Repository ||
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
	return githubBlobPublicationTreeDelta(in, p, s, parentTree)
}

