# D03 current Preview route contract — source proposal

This change is a source-only proposal. No installed-consumer collection, public
HTTP qualification, Apple application test, new website build or deployment was
executed for it. The existing TestFlight release remains separately identified.

## Why the original producer cannot accept the current site

The published documentation source `63abc433566763eef932fb941b223de3c0656a1e`
contains `fork-language/preview.md`. The original D03 collector and intake still
require exactly the six earlier documentation routes. The collector also accepts
only the original nine site controls, although the current site producer emits
nineteen and the Go intake already recognizes the ten action identity additions.
Accepting a different count alone would neither bind Preview to source nor prove
its real navigation, search and interactive entry points.

The first beta's Docs pin is `c1d8824dfb7cdb4f131124e38866f3052e7844f1`.
Its five native documentation inputs equal the corresponding published 63abc
files, but D03 still requires the actual published **commit** to equal the
manifest's Docs pin. File equivalence does not waive that identity gate.

## Additive source selection and evidence

The collector and Go intake inspect the exact pinned Docs Git tree for
`fork-language/preview.md`. A successful lookup with no entry retains the
historical contract. Git errors, symlinks, non-blob entries and malformed Preview
frontmatter fail. Current Preview source cannot suppress the additional evidence
by omitting fields from a receipt.

| Contract | Historical source without Preview | Pinned source with Preview |
| --- | --- | --- |
| Shared native documentation files | Original five | Original five, unchanged |
| Consumer source metadata | `sourceFiles` | Same five plus separate `previewSourceFile` |
| Existing public observations | All original eight | Same eight in the same order, plus Preview |
| Consumer artifacts | Original 39 | Same 39 plus `docs-preview.md` and `published-current-preview.html` |
| Current documentation routes | Original six | Same six plus `/cherrilang.org/fork-language/preview` |
| Site controls | Historical nine, or all nineteen with action identity metadata | All nineteen plus six Preview controls |

The five new site-build fields are `sourcePreviewPageSha256`,
`renderedPreviewPage`, `renderedPreviewPageSha256`, `previewSearchEntries` and
`previewEntryPointBindingsVerified`. They must be complete, typed and bound to
the pinned source and the actual live HTML. Null, partial, stale, unverified or
unrelated values fail. Preview requires the existing action identity contract;
it cannot downgrade to the old nine-control receipt.

The original Jekyll artifact verifier binds the exact frontmatter title and
permalink to the rendered page, a single current search overview, the original
interactive iframe target and accessible title, the standalone entry link, and
the current site's navigation. It uses the existing parser and built artifact
lookup. No renderer or compiler engine is replaced.

## Preserved and additional rejection controls

All nineteen original built-site controls retain their names, bodies, order,
diagnostics and byte restoration checks. Six additional mutations operate on
the actual built artifacts and restore their exact original bytes:

1. Remove the Preview search route.
2. Duplicate its search overview while preserving all text.
3. Change its search title while preserving the route and content.
4. Break the iframe target while retaining the page text.
5. Remove the standalone entry link while retaining its visible text.
6. Remove Preview from the home page's current navigation.

The consumer's original shell query/error/restore matrix, public route order,
HTTP status/type/exact-URL checks, source custody, deployment job requirements,
and shared app/consumer documentation comparison remain in force. Synthetic
test additions are explicitly receipt rejection models and confer no production
or Apple acceptance credit. All original test methods and fixtures remain
unchanged. The new docs-only synthetic fixture does not relabel the old app or
CI receipts onto its different source tuple.

## Required qualification after source review

Use the original producers after selecting a coherent final tuple. The focused
Python collector controls and the original/added Go intake controls must validate
the changed producer before any formal D03 record is accepted. The required Docs
workflow must run the original built-site verifier and all twenty-five current
artifact corruption controls on the actual new build. A passing source parse or
format check is not a behavioral test.

For the planned Books 722 wave, select the unified compiler source first. Generate
the reference and real Preview catalog from that compiler, keep both Docs
compiler constants aligned, and generate the compatibility manifest and native
index using their original producers. Publish that exact Docs source through the
existing CI/Pages route. Then collect the actual installed Skill and public
website evidence, and join the separately required app producer at the same
accepted tuple. The earlier 719 catalog byte-equivalence proof cannot establish
722 catalog equivalence.

This proposal does not close D03, RP46, BRG29, CI03, all 56/179 requirements, an
installed SDK/OpenMinis package gate, or any Apple runtime requirement. There is
no intermediate tuple generation, website publication or first-beta repin in
this source change.
