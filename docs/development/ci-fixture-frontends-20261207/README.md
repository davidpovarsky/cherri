# Compile original fixtures through their declared frontend

Integrated run 47833733854 passed all four acceptance shards and their mandatory
exact-coverage aggregate. Its existing compiler-fixture step then exposed a
different failure: TestCherriNoSign sent a V2 named argument (count:) to the
retained legacy reference parser, which exited with Undefined reference 'count'.

The flat tests/fixtures-manifest.json is the canonical legacy differential
inventory. Seven V2-only Reading/Publishing and WordPress fixtures had been put
in that flat directory, then enrolled in the legacy manifest along with two new
legacy fixtures. Changing a runtime timeout could not correct that routing.

## Change

The seven V2 inputs move byte-for-byte to tests/apple-builtin-v2-20261206/.
Their explicit frontend=v2 manifest pins each original input's byte count and
SHA-256. It is a required seven-fixture inventory, not a filename heuristic.
TestCherri now invokes the existing canonical CompileFileV2 entry point for
every declared V2 fixture, respecting its original skip-sign policy. Unsigned
outputs must parse as native plists with actions. Outputs use test-owned
temporary paths; source fixtures remain unchanged.

The flat manifest keeps every one of its 57 preexisting entries and their
relative order, plus the two new legacy fixtures. Its 59 entries include the
existing decompiler expected-source file; the unchanged legacy runner compiles
58 inputs and the V2 runner compiles seven, preserving all 65 compile fixtures.
The original legacy adapter, parser, compiler, signing route and production
sources are unchanged. Historical evidence manifests keep their original
source paths; relocation.json records the new paths and identical bytes.

## Actual verification

The original TestCherriNoSign and TestDecomp passed, together with the new
mandatory-frontend controls and the original TestGate_RepositoryFixtureInventory.
Five parent methods and 14 inventory-rejection children yielded 21 package/test
PASS events, zero failure/skip. The emitted fixture sequence is exactly the
58 legacy inputs followed by all seven declared V2 inputs. All 72 qualified
input files stayed unchanged across execution. A deliberately invalid V2
named argument is rejected and leaves no shortcut output.

The 14 inventory controls reject absent manifests, empty/missing entries,
legacy/unknown frontend substitution, duplicate identities, missing or changed
source, changed digest/size, extra unregistered fixtures, traversal, unknown
fields and trailing JSON. No successful test or expected output was changed.

Original fixture/decompiler JSON SHA-256:
439ccd96b82ade638d890d97fb94ad92a7a29ed94e2ab1c277730fa978eed7ca.
Original legacy inventory JSON SHA-256:
6b1ae7cfed62205187686c2586dd8416477b1a0e3e6e871213d2bf107173c799.
Original failing CI job log SHA-256:
565e3f283169e5f1e5dcaad215a2064adce01b66f254c5c60393d238b54ab895.

This is compiler fixture routing and source-preservation acceptance. It does
not establish signing, Apple runtime, native editor UI, all 56 release gates,
all 179 requirements or a release. Integrated hosted CI remains separate.
