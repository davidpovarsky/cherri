# Type-alias editor services

This component makes existing local and imported Cherri type aliases available to completion, resolved-type hover, and URI-aware declaration navigation. It uses the original compiler's type annotations and module graph; it does not introduce another type-alias implementation.

Base: `00cb1394ebb9d8a6b1118dc3c88458a479e29bfc` (exported module enums, PR43).
Branch: `next/compiler-type-alias-services-4343abda`.
Asana: `1221197087416214`.
Conversation: `conv-4343abda95674a4aa2f067e7634dc8af`.
Author: `agent-6844e00fc75b47da96c72b778bd890cb`.

## Behavior

For an imported file containing `type Label=Text`, an authored use such as:

```cherri
import "./types café.cherri" as kit
let value:kit.Label="x"
```

now offers the actual imported aliases in the type position, displays `type kit.Label = Text` on hover, and returns the declaration's real source URI and span through `DefinitionLocation`. Local aliases, forward aliases, and optional, list, map, record and union types use the same resolved original annotations. Hebrew identifiers and emoji before a declaration retain byte, rune and UTF-16 position identity.

Completion replaces the entire original identifier token and retains existing enum candidates. It only offers aliases at type positions established by the original AST. A missing annotation at end of file must be the exact original annotation node owned by a type slot. Named arguments, dictionary keys, strings, comments, ordinary expressions and incomplete value expressions do not acquire type-alias suggestions.

The additive service completion kind is `6`; the existing kinds `0..5` retain their values. The LSP adapter maps the new kind to `Class (7)` and leaves the six original mappings and fallback unchanged.

## Source and ownership boundary

Four production files and three new test files are listed in `source-manifest.json`. The new helper reads a copied type-annotation map, exact declaration nodes and the existing authorized module analysis. It does not change the parser, compiler alias rules, lowerer, registry, codec, source loader, module cache or Rename behavior.

Imported definitions are exposed only through the URI-aware API. The existing span-only definition API does not return foreign coordinates as though they belonged to the current document. Ambiguous, unresolved, cyclic, migrated, inaccessible or otherwise unqualified declarations remain outside the accepted result.

Open overlays, edits, stale versions, close/reopen, changed disk content with unchanged size/mtime, and denied paths are exercised through the original resolver and cache. Current caller identity, version, original source/AST bytes and cached analyzer identity are checked without replacing the existing analysis contract.

## Actual qualification

The accepted result is **112 distinct named test events**, reconciled incrementally: **77 new feature events and 35 existing compatibility events**. It is not a claim of one green 112-event run. No unresolved latest identity remains in the retained cohort union.

| Original cohort | Actual outcome | Meaning |
| --- | --- | --- |
| `baseline01` | 47 RUN, 17 PASS, 30 FAIL; exit 1 | Original production with new tests exposes missing alias services. |
| `candidate01` | 61 RUN, 60 PASS, 1 FAIL; exit 1 | Positive service/LSP behavior passes; a new evidence snapshot dereferences the original root module's nil File. |
| `candidate02-snapshot` | 2 RUN, 2 PASS; exit 0 | Only the still-unaccepted overlay/read-only and denied-path methods run after the test snapshot repair. |
| `edges03-before` | 10 RUN, 7 PASS, 3 FAIL; exit 1 | Local missing-type EOF positions fail; distinct module identities and qualified EOF cases remain accepted. |
| `edges04-after` | 29 RUN, 29 PASS; exit 0 | Exact AST-owned EOF membership repairs the defect; incomplete-value EOF and prior non-type controls pass. |
| `compatibility05` | 35 RUN, 35 PASS; exit 0 | Six original enum, function, non-symbol and incomplete-module methods preserve their assertions. |

Each original producer records its command, toolchain, source before/after hashes, process result, raw stdout/stderr and synthetic fixture responses. The source inputs remained unchanged during each producer. Tests used the owned Go 1.24.13 Linux toolchain with `-mod=readonly -p=1 -count=1 -json -timeout=90s` and bounded, explicit selectors.

Two corrections are retained separately. The test-only snapshot correction records `HasFile` when the original root/entry Module.File is nil; it neither omits that module nor weakens the source/overlay mutation assertions. The production EOF correction is confined to the new helper and requires pointer identity with an authored type-annotation slot. The failed source revisions, logs and unchanged assertions remain available.

The existing compatibility cohort is:

- `TestNEXTModuleEnumEditorNamespaceAndType`
- `TestNEXTModuleEnumEditorHoverDefinition`
- `TestP15ModuleServicesAuthoredHover`
- `TestP15ModuleServicesAuthoredCompletion`
- `TestP15E03NonSymbolPositions`
- `TestP15E01IncompleteModuleRecoveryRemainsBounded`

## Evidence and review

- `qualification.original.json` preserves the original producer's complete qualification and its then-pending peer status.
- `accepted-identities.original.json` contains the distinct accepted identity inventory.
- `source-manifest.json` pins all seven final production/test inputs.
- `independent-peer-review.original.json` records the independent source and original-evidence review without test replay.
- `acceptance.json` joins that later review to the immutable qualification.
- `originals.tar.gz` and `originals-manifest.json` retain every original evidence file, including failures, per-cohort sources, drivers and synthetic responses.
- `archive-readback.json` records a complete byte-for-byte restoration of every archived file.

The original qualification remains unchanged after peer acceptance; the later acceptance record supplies that separate observation.

## Acceptance limits

This is a compiler editor-service/LSP component. It does not claim Apple/native execution, UI integration, signing, provider execution, TestFlight, release, a full Go/CI suite, or completion of the original 56 gates or 179 requirements.

The pre-existing native completion consumer's numeric kind filtering is a separate ownership issue. This component does not change the mobile wire decoder or native parameter browser; it constrains the new kind to proven type positions and tests negative value positions.

No workflow was edited, skipped or manually dispatched. The ordinary branch/Draft publication was checked against the original workflow filters; any resulting provider run is recorded separately from this focused qualification.
