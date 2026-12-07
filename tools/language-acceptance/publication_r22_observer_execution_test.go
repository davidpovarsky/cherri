package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublicationSecurityR22CurrentIntegratedObserver(t *testing.T) {
	const helper = "tools/p10r3/observe_r22_native_gate.py"
	const currentSHA = "968163cdcc13adf12d3e9cb2fbb235be569842355cdc6debe54049a40586256e"
	const historicalSHA = "cdc34c4024993ecdc4d69230a841782653c615c29aca5562019a712b6efc1776"
	for _, historical := range []bool{false, true} {
		name := "actual-reviewed-capacity-observer"
		if historical {
			name = "historical-observer-rejected-after-complete-source-rebind"
		}
		t.Run(name, func(t *testing.T) {
			f := publicationR22TestFixtureNew(t)
			path := filepath.Join(f.sourceRoot, filepath.FromSlash(helper))
			body, err := os.ReadFile(path)
			pin := publicationR22ProducerSources[helper]
			if err != nil || len(body) != 22983 || ciIdentityDigest(body) != currentSHA ||
				pin.Bytes != 22983 || pin.SHA256 != currentSHA {
				t.Fatalf("reviewed complete-inventory observer unavailable: %v", err)
			}
			if !historical {
				if err := f.check(); err != nil {
					t.Fatal(err)
				}
				return
			}
			// Reverse only the independently reviewed 5c74919 capacity delta.
			// Reject the genuine historical bytes even after all Git/provider
			// and inventory identities have been rebound to that source.
			original := string(body)
			for _, change := range [][2]string{
				{"# Complete current trees exceed 10,000 members; retain a finite inventory\n# bound while every tracked physical byte and all capture budgets stay checked.\nMAX_FILES = 16384", "MAX_FILES = 10000"},
				{"        require(len(rows) < MAX_FILES, \"SOURCE_FILE_COUNT_EXCEEDED\")\n", ""},
				{"        require(identity.hexdigest() == blob, \"SOURCE_PHYSICAL_BLOB_CHANGED\")", "        require(identity.hexdigest() == blob and len(rows) < MAX_FILES,\n                \"SOURCE_PHYSICAL_BLOB_CHANGED\")"},
			} {
				if strings.Count(original, change[0]) != 1 {
					t.Fatal("reviewed observer delta is not unique")
				}
				original = strings.Replace(original, change[0], change[1], 1)
			}
			if len(original) != 22802 || ciIdentityDigest([]byte(original)) != historicalSHA {
				t.Fatal("inverse is not the exact historical observer")
			}
			if err := os.WriteFile(path, []byte(original), 0644); err != nil {
				t.Fatal(err)
			}
			finalProvenanceTestGit(t, f.sourceRoot, "add", ".")
			finalProvenanceTestGit(t, f.sourceRoot, "commit", "-m", "Synthetic exact historical observer rebind")
			source := f.in.Expected.Sources["implementation"]
			source.SHA = finalProvenanceTestGit(t, f.sourceRoot, "rev-parse", "HEAD")
			source.Tree = finalProvenanceTestGit(t, f.sourceRoot, "rev-parse", "HEAD^{tree}")
			f.in.Expected.Sources["implementation"] = source
			run := f.in.Expected.Runs["r22-run"]
			run.SourceSHA = source.SHA
			f.in.Expected.Runs["r22-run"] = run
			artifact := f.in.Expected.Artifacts["r22"]
			artifact.SourceSHA = source.SHA
			f.in.Expected.Artifacts["r22"] = artifact
			f.summary["sourceCommitSha"] = source.SHA
			f.expected.SourceInventories["implementation"] = publicationTestInventory(t, f.in, f.originals, "implementation")
			f.publish(t)
			publicationR22TestReject(t, f, "CI04_R22_PRODUCER_SOURCE")
		})
	}
}
