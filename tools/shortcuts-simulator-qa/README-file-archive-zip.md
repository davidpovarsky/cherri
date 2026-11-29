# Ordinary Shortcuts archive carrier diagnostic

This separately named diagnostic routes the retained archive experiment through the existing signed Shortcuts simulator workflow. Its selector is `qa-file-archive-zip-diagnostic` and its instrumented fixture is `qa-file-archive-zip-diagnostic-v2`. The historical `qa-file-archive-zip-v2` source and unsigned plist remain archived and unchanged.

## Scope and identities

The 743-byte original source body is embedded byte-for-byte between explicit markers. Its ten producer/consumer actions remain contiguous in the instrumented plist. The verifier compares their full action dictionaries with the independently archived original, allowing only producer UUID renaming. The original terminal Nothing is replaced by this new program's bounded observations, trace and Output. The 105-action instrumented program is a different artifact and must be hashed separately before and after signing.

The original four inputs remain under `docs/language-v2/evidence/p15-debug-export-native-file-20261127/evidence/native-file-archive-zip/originals/`:

| Input | SHA256 |
|---|---|
| Original source | 73fb0b7b090d7a404e4c58124997d6fbd26699cca99aa03c281cb7aaf80ff6d0 |
| Original unsigned plist | 5b6b8f92736dc77ef865a26322592cfa436a224572cff2d962d2cacb24481168 |
| Independent original 83 UTF-8 bytes | 539a079afd9ef25a7e6c893494300f86f9f8db22c9dc4b58bbb433d4e492c365 |
| Independent expectations | 7637b8889c0440ce93e53c76824da5c5b22ba47bf09a0afcf756d7048b509bb5 |

The new source has SHA256 `b43f42f85b8dda06ccffecabe28849bc5899992a01ed13d3d834a9fce51aa5c0`. The registered verifier pins all original bytes as well as this instrumented source.

## Required ordinary-route observations

The fifteen output fields carry actual values from the emitted graph. The fixed expected callback independently requires extracted and named collection counts of one, Type text File, exact Base64 for all 83 original bytes, and filename `cherri-debug.json`. Set Name and all subsequent original consumers use the entire extracted/named collection; no First Item, indexing or implicit surrogate is introduced.

The same new program includes separately identified Binary/File, Text and Dictionary controls, each with actual Type, Count and byte/value observations. Every encoded observation is capped at 512 characters; overflow produces the explicit OVERSIZE value and fails the exact expected callback. The output includes correlated before/after NDJSON trace events through the existing trace collector. Missing trace, stale run identity, runtime error or a changed independent field fails the existing callback verifier.

Public Type and Count do **not** expose the internal `WFGenericFileContentItem` class or its full native object collection. Those classes remain **NOT_OBSERVED**, even if every callback field matches. A successful execution supports only this instrumented program's ordinary-context observations. It cannot close native File acceptance, production debugExport, FN04/RP39, physical iPad acceptance or the formal 179 checks.

The original guarded candidate and every previous headless failure remain unchanged. No permission, entitlement or security policy change is inferred from the previous Access was denied response.

## Existing execution route

After source and workflow registration are published and reviewed, the existing Apple owner may select this fixture through `.github/workflows/cherri-ios27-shortcuts-simulator-qa.yml` with:

- sample_id: qa-file-archive-zip-diagnostic
- probe_level: runtime, or full when editor evidence is also required
- device_profile: ipad-default
- require_runtime: true
- capture_full_editor and max_editor_pages under the established owner policy

Use the route's existing fresh ownership/capacity admission, signing identity, installed artifact correlation, original evidence retention and cleanup. No dispatch, signing, import or Apple execution is implied by source registration. The archived original selector remains unsupported; it must never be substituted under another accepted selector.

The shell manifest records the exact source pin, original-to-instrumented action/UUID mapping, native class observability limit and local causal mutations. Preserve the actual compiler, unsigned and signed payloads and every runtime error or contradictory observation. Existing artifact privacy and quarantine gates remain in force.

## Local verification

The focused contract tests exercise the production selector and real callback verifier with all fifteen field mutations, stale identity, explicit runtime error and missing trace. The graph verifier rejects 25 mutations covering consumer substitution, whole-collection loss, byte spelling, name/type/count changes, forged output, missing trace, oversized observations and external actions.

These are source, graph and callback contract checks. They do not establish Apple runtime results.
