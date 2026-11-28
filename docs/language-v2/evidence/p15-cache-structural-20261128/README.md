# Recursive cache source adoption — 28 November 2026

The previously accepted recursive cache implementation is now joined with the
retained archive proof and its generated reference. This is a source adoption
milestone for original Asana task
[1220544665232085](https://app.asana.com/0/0/1220544665232085).
That task remains open for its remaining source matrix and native acceptance.

## Exact source and lineage

| Item | Immutable identity |
| --- | --- |
| First recursive implementation | `83f1e9ac97901a2739bb3663273c7df1fa9c020a` |
| Accepted source with native parameter carrier repairs | `458d9cc20766deafdf30e2c7aa1e32955d80d829` |
| Existing archive evidence parent | `fc65d13fd3b2d3d0fdc9bbae28f8c9e5e4c0a40a` |
| Exact source/proof join | `9862ef35bac77f6986212f646593db0524d6e324` |
| Separate provenance and generated reference | `528c778161ecf9a6c6b87f047ee9caa02a6e27ac` |
| Publication branch | `proof/cherri-p10r15-cache-adoption-20261128` |

The join reconstructed all 8,146 tracked paths from the common
`831541058d1a215ecb8cf8fe7315a29e62fb91b9` parent. The 43 archive-proof changes and
20 cache-source changes were disjoint. Every accepted source pin matched its
frozen handoff. No compiler or test implementation was edited in this adoption.
The metadata commit adds one non-circular infrastructure provenance record,
anchored to the first implementation and citing the carrier repair, plus the
single generated cache-description line.

The primary integrated source `8f8083bb13b6682245b1fdf5987dea7be05e117c` is a
separate integration branch. Its complete final acceptance and source join are
not established by this supplemental branch.

## Reused evidence and new execution

| Evidence | Scope and result |
| --- | --- |
| Original final carrier Go cohort | 133 named PASS, 0 FAIL, bound to the original source pins; not replayed here |
| Original declared-action model | 62 actual graphs, 186 mode runs, 4,185 scenarios |
| Original causal controls | 20 graph mutations rejected |
| Original independent source/carrier reviews | Both ACCEPTED on exact `458d9cc2`, as retained in the final review closure |
| New generated reference | Actual `go run ./tools/language-docs` and `--check` both exit 0 |
| New provenance registry gate | Actual `TestForkActionProvenanceRegistry` PASS, using the real non-shallow Git history |
| New root adoption skim | Accepted exact lineage and the two-file metadata/projection delta; reused existing source/union evidence |

New execution used Go 1.27.4 on Oracle Linux ARM64. The three new command owners
were reaped and all process groups were absent, with no signals or timeouts.
All 20 frozen cache source hashes were unchanged before and after.
The original 399 overlapping earlier test identities remain historical evidence;
they are not added to the final carrier cohort or represented as one new suite.
The earlier native-envelope weakness and failed original runs remain visible.

An initial adoption attempt selected the new branch, then stopped before merge
content because Git had no committer identity in that command. The retained
failure is included. The subsequent attempt reused the established commit
identity per command without changing Git configuration.

## Accepted implementation boundary

The existing single Stored Content backend now has a separately versioned
recursive archive for present V2 homogeneous `Map<Text,T>` and `List<T>` whose
recursive leaves are Text, Number or Bool, plus definite JsonNull.
Direct nested lists are rejected because their source layout uses private cells.
Map keys must be nonempty and contain no dot; accepted Unicode keys are preserved.
Existing scalar/Date paths, TTL, lazy miss, Previous, scope and sensitive-value
opt-in remain in place.

Optional/None, mixed or unknown layouts, nested private cells, Record, Legacy
containers and File remain unsupported. Native parser/conversion abort recovery,
the existing v1 Bool/Number alias limitation, missing-key semantics, native
Stored Content cross-run/restart behavior, expiry/clock/scope/concurrency and
physical iPad gates remain open. No new Apple runtime, full Go/CI, formal 179,
consumer release or product-completion result is claimed.

## Original evidence package

[manifest.json](manifest.json) binds the
[original carrier and adoption archive](original-carrier-and-adoption-evidence.tar.gz).
The archive preserves 145 original files, including all 129 files from the final
carrier manifest, both frozen handoffs, final independent-review closure, and
this adoption's original command logs and receipts. The uncompressed payload is
45,101,344 bytes; the archive is 2,543,145 bytes with SHA256:

`7d7841c116c8f84e0c751efa69075feeda07d1eab452a73bee8e779c393f8322`

Every archive member was read back and compared byte-for-byte with its original.
Source snapshots ending in Go are inside the archive and cannot become recursive
Go packages. Original paths in the handoffs describe the acquisition location;
the publication manifest maps the archive members without editing those originals.
The limited key/token pattern scan had zero matches; it is not a universal
privacy guarantee.

The separate [root adoption review](root-adoption-review.original.json) records
the current root agent's precise independent review scope. Original source and
model implementation reviews remain separate from this integration review.
