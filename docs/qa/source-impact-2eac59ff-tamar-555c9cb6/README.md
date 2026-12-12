# Source impact for candidate 2eac59ff

**Status: source review only. Current BFT is null and reuse approval is false.**

This isolated packet records the source relationship between candidate
`2eac59ff74d219ea8521c38f40ecbb01aa278bff` (PR86), historical Core7 source
`4a60d29e9590f925059b464f9a2a8d30a919bb41`, and retained6 source
`9b2806036ed27af8f9833973cb26e4d72fe75f16`. It contains no app edit, build
controller, release-contract change, Native run or acceptance grant.

Tamar owns integration, QA acceptance and release. Shani prepared this evidence
packet as a real child agent in conversation
`conv-555c9cb643b049e29e1371e2864e5569`, agent
`agent-dd1400b97daa48168412cb0fe22d1cba`, run
`chat-66e7b96574154d90b462b540314859b6`.
The [task acknowledgement](https://app.asana.com/0/0/1221440361495728/f)
is comment `1221440886222693`.

## What was established

The complete GitHub comparisons from both historical sources identify exactly
six modified files. All393 tracked iOS blobs from each historical source were
read and hashed. The one map entry outside iOS, the compatibility manifest, was
read separately. Compared with the original 394-entry candidate map, each
historical source has388 equal entries and the same six changed entries.
The six candidate file bodies were independently read from the exact GitHub
commit and match the new map.

The source-tree hash is the SHA256 of the complete `git ls-tree -r` byte stream,
not a hash of JSON. Applying the six exact GitHub blob IDs to either historical
tree independently reproduces the root-provided candidate tree hash:

`ebe56cd327b2ea6f54f726f0e39b7608cd0312bc32834604c531d1489b858fa3`

The original [394-entry map](ios-tracked-file-sha256-2eac59ff.json) is preserved
byte-for-byte with SHA256
`cee7c0fdf77b18a3b39a0190575c35d42bdb7269cae106f7025634f22989f4be`.
The full comparisons, paths and hashes are in
[SOURCE_IMPACT_ONLY.json](SOURCE_IMPACT_ONLY.json).

| Changed path | 9b280 SHA256 prefix | 4a60 SHA256 prefix | 2eac SHA256 prefix |
| --- | --- | --- | --- |
| `App/Editor/CherriSourceEditorSession.swift` | `cb09243eabdd` | `b56b2119450f` | `05b069644752` |
| `UITests/NativeSelectionCatalogUITests.swift` | `1de379092662` | `1de379092662` | `a760549885fa` |
| `UITests/NativeSourceParameterUITests.swift` | `206579a890cb` | `206579a890cb` | `8ca4035c6f07` |
| `UITests/NativeWorkspaceLayoutUITests.swift` | `40860b73d9d5` | `40860b73d9d5` | `32af21f0471f` |
| `DependencyPatches/CodeEditorView/README.md` | `8c9e3e999a7f` | `8c9e3e999a7f` | `a1cd9155abea` |
| `DependencyPatches/CodeEditorView/generated-closers.json` | `2835d16bc6fa` | `2835d16bc6fa` | `40a2ea241aaa` |

The four selected test/bridge files remain byte-identical across all three
sources: `CherriReleaseCoreIntegrationTests.swift`,
`CherriCoreIntegrationTests.swift`, `CherriActionMetadataTests.swift`, and
`CherriCompiler.swift`. The complete production tree still selects the same 607
Core inputs with manifest hash
`8a7a11daa6d4c1ea62f70ed4908812e1d5ba19628053ae9bc15d2f1e8f12c06b`.
The original 607-file manifest and Core08 receipt were read and hash-verified;
no Core binary was rebuilt or rehashed in this task.

## Case-specific source scope

Tamar directly read all 13 selected methods, their helpers and the compiler
bridge/response-decoding implementations. The JSON report records her
case-specific conclusions and Shani's independent pin/event checks.
Each row below remains a **source-only candidate** for a later owner decision.

| Exact class/method | Historical group | Direct behavior/dependencies |
| --- | --- | --- |
| `CherriActionMetadataTests/testCanonicalMetadataBooleansAndOmittedFlagDecodeStrictly` | historical retained6 | fixed dictionaries; strictBoolean/omitted decoder; CherriActionParameter initializer |
| `CherriActionMetadataTests/testPresentMetadataFlagRejectsNullAndNonBooleanValues` | historical retained6 | malformed dictionaries; parameter decoder; expected coding path |
| `CherriCoreIntegrationTests/testBuildProfilesPreserveSourceThroughCABI` | historical retained6 | build profiles; CherriCompiler.compile; real C ABI/Core607; plist dictionary helper |
| `CherriCoreIntegrationTests/testPaletteSnippetSuppliesRequiredArguments` | historical retained6 | catalog/snippet model; compile/rejection helpers; real C ABI/Core607 |
| `CherriCoreIntegrationTests/testRP52DefaultRejectsLegacyAndKeepsExplicitReference` | historical retained6 | CherriCompiler.compile; real C ABI/Core607; plist dictionary helper; recovery path |
| `CherriCoreIntegrationTests/testRepeatedCompileResetsIncludedActions` | historical retained6 | legacy include inputs; real C ABI/Core607 state reset; plist action counts |
| `CherriReleaseCoreIntegrationTests/testLinkedCoreMatchesCanonicalReleaseCatalog` | historical Core7 candidates | canonical catalog bytes; Notes descriptor; callActionCatalogBridge; decodeBridgeResponse |
| `CherriReleaseCoreIntegrationTests/testLegacyAndV2CompileEditExportAndLosslessImportUseLiveBridge` | historical Core7 candidates | callCompileBridge/callDocumentCompileBridge; compiledShortcut; callDecompileBridge; full plist dictionaries |
| `CherriReleaseCoreIntegrationTests/testRejectedCompileDoesNotPoisonTheNextRealCompile` | historical Core7 candidates | real C compile state; rejection/response decoding; next compile recovery |
| `CherriReleaseCoreIntegrationTests/testNewJournalActionsCompileAndRoundTripThroughLinkedCore` | historical Core7 candidates | Journal factory literals/descriptors; real compile/decompile bridge; dictionary helper |
| `CherriReleaseCoreIntegrationTests/testBooksNativeCarriersAndLosslessWorkflowUseLiveBridge` | historical Core7 candidates | Books carrier token/UUID edges; full workflow dictionary; compile/decompile bridge |
| `CherriReleaseCoreIntegrationTests/testBooksInvalidDurationAndRequiredReferencesAreRejectedByLiveBridge` | historical Core7 candidates | Books invalid input fixtures; real compile refusal; next compile recovery |
| `CherriReleaseCoreIntegrationTests/testCompileTimeMetadataSurvivesLiveCatalogBridge` | historical Core7 candidates | C catalog export; callActionCatalogBridge; compileTimeMetadata; decodeBridgeResponse |

The seven Core methods do not construct a native Session or CodeView in their
reviewed bodies. The six retained methods also remain outside the native
editing changes. This is a statement about the reviewed methods and direct
dependencies. It does not establish hosted-app startup behavior, generated
build inputs, binary linking or runtime equivalence for the new candidate.

## The dependency change still matters

The generated-closers manifest changes the patched
`Sources/CodeEditorView/CodeView.swift` hash from
`7145f8da4611fdc97720a73497a05a4c8dbcfdcc4e2ace7d640363d9d2835d3c` to
`4a879873d882919f66f2c578a654940e136b62c104725754b6508ff5a3d3140e`.

It sets the shared minimap's native text traits before attaching the layout
manager: capitalization, correction, spelling and smart quote/dash/insert-delete
processing are disabled. This is material to Native input acceptance.
The three UITest source changes also require a fresh test-bundle build.
Old dependency-check receipts cannot establish equality for those changed
effective inputs.

Historical BFT10 and BFT13 evidence records equal explicit build arguments apart
from documented workspace/cache paths, and matching old project/package/Core
pins. Those comparisons remain historical. Their SDK/compiler paths were
recorded, but compiler and SDK binary identities were not independently hashed.
Current generated project, package lock, effective patched dependencies, build
flags and BFT evidence remain null in this packet.

## The bounded original-evidence reader

[audit_original_core7.py](audit_original_core7.py) is a small read-only audit.
It has six fixed original file names, byte lengths and SHA256 pins, and seven
fixed Core selectors. It requires exactly one genuine start and a later PASS
for each selector and checks the exact original event lines. It emits JSON and
does not modify source, originals, leases, production configuration or a release
contract.

One actual invocation read the existing Native24 originals on Mac2.
[ORIGINAL_CORE7_AUDIT.json](ORIGINAL_CORE7_AUDIT.json) records all six exact
hash matches and all seven event pairs. The historical whole run remains
**FAIL / exit-15  / 8 PASS, 2 FAIL, 1 INTERRUPTED, 13 NOT_RUN**.
The per-case PASS observations do not turn the whole run into a PASS and do
not grant current-source reuse.

[SYNTHETIC_CONTROLS.json](SYNTHETIC_CONTROLS.json) records 13 passing local
controls. They reject a missing start, reversed or duplicated events, failed or
skipped terminals, a quoted fake event, a UI-selector substitution, malformed
events, changed bytes and truncation. Two positive controls cover complete
synthetic event pairs and matching synthetic bytes. These are metadata-reader
controls, with zero Native acceptance credit.

To read the already-existing originals with this audit:

```sh
python3 audit_original_core7.py --originals-dir /Users/m1/builds/cherri-native-release-a6320985/qa/native/native24-mac2-affected13
```

The original paths and custody hashes remain in the JSON packet. Raw logs,
crash reports, binary products, environment files and credentials are not added
to this Git branch.

## Required next decisions

1. Obtain the admitted, closed BFT for the exact current candidate and bind its
   source, map, original Core outputs, test bundles and actual build settings.
2. Review actual generated-project, lockfile and dependency evidence, including
   the new CodeView patch. The shared minimap change remains a Native gate.
3. Have Tamar decide case-specific reuse for all 13 cases. The previous retained6
   approval applied only to source 4a/BFT13. Core7 were historical candidates,
   without a production reuse approval.
4. Resolve production acceptance support separately. The original Core7
   candidate `7634072efb124caef964f2965b1090d8ec778b7f481625811f057712781dc267`
   was not recovered or reconstructed here. This reader does not install that
   candidate or extend original release contract
   `59ffafa126b4af99de46753ad29f044296c0dce5d0624ba263702dcf6cecd53d`.
5. Complete the existing Native/Undo, real UI matrix and root beta/release gates
   under their designated owners.

The packet intentionally has `finalBFT=null`, `reuseApproved=false`,
`sealed=false` and all acceptance/release authorities false.
[MANIFEST.json](MANIFEST.json) binds every delivered file.
