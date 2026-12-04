# Native catalog platform version metadata

## Delivery status

The two-file implementation is published at [`24047ed75ff22c765b73bebbbab408acf7685f31`](https://github.com/davidpovarsky/cherri/commit/24047ed75ff22c765b73bebbbab408acf7685f31). An independent source review closed with no findings. **Swift compilation, SDK typechecking, the eight new XCTest methods, and native app acceptance have not run for this change.** This is a source-only handoff to the current native integration owner, with no new workflow or release gate.

The source parent is the exact public commit `726df1e9388a02693e4225af04b449bbfd2b6ee5`. The owner read back the published commit, parent, branch, all 9,180 tree leaves and both changed file bodies. The candidate tree is `d6384d387b1cf8afcab7b6965fff4de39c21bb15`; 9,178 existing leaf identities remain unchanged.

## Problem and implementation

The original `CherriActionInfo` omitted `platformVersions`, although the shared catalog JSON includes that optional object. The native bridge decodes the catalog directly into this model, so the declared model could not retain those facts.

The change adds `CherriActionPlatformVersionBounds`, containing optional `String` values for `minVersion` and `maxVersion`, and an optional platform map with its `CodingKey`. Its default preserves existing calls to the synthesized memberwise initializer. The original global `Double` bounds, identifiers, parameters, insertion snippets, computed properties and bridge functions are unchanged. The three additions can be reversed to recover the complete original compiler file byte for byte.

This is a metadata transport change. It does not introduce platform filtering, version comparisons, fallback from one platform to another, or an availability decision. It does not change the shared catalog, compiler output, source editing or native controls.

The authoritative Go contract is preserved at [`ffa37ee1a03047ed5a904e563d04485cecc147f4`](https://github.com/davidpovarsky/cherri/commit/ffa37ee1a03047ed5a904e563d04485cecc147f4): catalog entries use a map of per-platform string bounds, and the mobile consumer copies that same map. No Go code was changed or executed for this delivery.

## Existing catalog evidence

Three complete action-object byte slices were reused from an existing `--actions-json` output produced at source `59f630b8af3aa8974ef821b3237773171f1c165a`. Its SHA-256 is `ae688ec325c5e61d24f6917d59d3cc6dd3c1d5d43c781ca1894084d77f2ce7f3` and its size is 254,921 bytes. The original output contains 530 rows: 522 named rows and eight compiler constructs. This is not a claim of 530 callable actions.

| Original row | Facts used by the decoding test |
| --- | --- |
| `changeNotesFolderView` | Separate `ios`, `macos` and `visionos` minimum strings; existing parameters and global numeric minimum |
| `emphasizeNotesSelection` | A different set of original per-platform minimum strings; existing action and parameter metadata |
| `changeNotesSetting` | Original absence of both the platform map and global version bounds |

The test literals preserve each selected object exactly, including its original JSON escaping. There is no reconstructed catalog and no Journal fixture or Journal coverage claim.

The original catalog command exited successfully at 2026-12-04 15:45:34 UTC. Its encompassing attempt later remained **INCOMPLETE** because `consumer-provenance-tests` exited with status 1. That original status and failure remain intact. Reusing the existing command output does not claim that the whole attempt passed, that the mobile bridge was newly executed, or that Apple runtime availability was verified.

## Prepared tests

`CherriActionPlatformVersionTests` adds eight methods, all currently **NOT_RUN**:

1. `testOriginalCatalogNotesRowsPreservePlatformFactsAndExistingMetadata`
2. `testOriginalCatalogRowWithoutFacetsDoesNotAcquirePlatformBounds`
3. `testMissingNullAndEmptyPlatformMapsRemainDistinct`
4. `testPerPlatformBoundsPreserveExactStringsAndLegacyNumericBounds`
5. `testMissingFacetAndBoundsDoNotInheritOtherVersionFields`
6. `testNonStringPlatformBoundsAreRejectedWithoutNumericCoercion`
7. `testOriginalMemberwiseInitializerDoesNotRequirePlatformVersions`
8. `testPlatformBoundsParticipateInValueEqualityAndRemainIndependent`

Two methods use the three original catalog objects. Six methods use explicitly authored decoding and compatibility controls. These cover missing and null data, empty maps, separate optional minimum and maximum fields, exact multi-component strings, rejection of non-string bounds, old initializer calls, and value equality/copy behavior. The existing test target includes the new file by its original directory source rule; no project, scheme or collector inventory was edited.

## Verification and remaining work

The independent review checked 82 source and binding conditions, including the full before/after tree identities, the exact production inverse, all eight method identities, the original catalog slices, the Go/mobile field contract and the existing test-target inclusion. This review is not a Swift runtime test. The review artifact SHA-256 is `8c782a65ad6d749bc176000564805ce9c6f62fc92d1991c8f6ce88d141a1fe79`.

The current native integration owner must adopt the narrow change and perform actual Swift/SDK and XCTest qualification through the existing integration route. No Mac, simulator, CI or TestFlight job was started by this component delivery. No native result is inferred from earlier unrelated component results.

The owner verified a private 49-member preparation archive, SHA-256 `b2c990e6e1d4c14668d70849e8ab49c150b7b9c2f31cf043b21927a4d9359142`, and confirmed its durable save. It contains the original preparation and catalog evidence; the later independent review and publication records are preserved separately. The archive's original pre-upload `PENDING` record was not rewritten; the successful save has its own later receipt. Full catalog output, raw receipts, ownership manifests and provider records remain excluded from the public branch. Only the two source/test files and these authored delivery summaries are added publicly.
