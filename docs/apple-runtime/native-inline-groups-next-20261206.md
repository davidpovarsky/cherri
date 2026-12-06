# Native editing for compact control groups

Source implementation: `94497dda0da778dc3c0e702ac7242cbc5147db03`, on the original PR34 consumer `2599ccbab568658c967d34046efefab5a1228b71`.

## User-visible behavior

A complete control statement written on one line can now use the native structural editor. For example, the source-authored group `if true { wait(11) }` exposes the same duplicate, move and remove operations as a multiline group. Compact and mixed-layout If, else-if/else chains, Repeat, For and Menu preserve their authored text, comments, UTF-8 bytes, CRLF line endings and final-newline policy.

The change uses the original source and the original compiler's source-map version 2. The editor constructs a source edit, recompiles it through the original bridge and compares the complete typed native graph. It does not reconstruct a new script from a plist.

Groups which share one source line with independent statements remain read-only. A nested group on the same line is moved with its proven enclosing region; it does not gain a separate guessed source range. Bound expressions, copy/paste expansions, ambiguous regions and trailing independent statements retain their existing restrictions.

## Implementation and graph proof

`NativeStructureSourceRegion` adds compact and mixed-layout recognition to the original lexical brace scanner. The first real opening on a line identifies a candidate control statement. Else-if/else chains may retain intervening comments, while the terminal-line rule and original source-map join still determine whether the region is usable.

The initial implementation exposed a second real defect when duplicating an else-if chain or a Repeat containing an inline If. The original compiler generated new Number output names, but the structural plan only proved headers that had separately editable lines. The resulting full graph comparison correctly rejected the edit.

`NativeShortcutStructureEditor` now includes a nested header's generated prelude only inside an already proven authored group envelope. The prelude must remain unmapped, ordinary, in the same scope and exclusively referenced within its own complete native group. The original complete global ordinal proof, typed-reference update and final canonical graph comparison remain mandatory. An unproven header elsewhere cannot authorize guessed global rebasing. Ordinary text such as `Number` or `Number1` remains ordinary text.

The two production files are the entire product change. The original compiler, C archive, source-expression index, native collection editor, shared UI suites and release configuration are unchanged.

## Actual qualification

| Layer | Original result retained | Accepted result |
| --- | --- | --- |
| Darwin lexical scanner | 8 passed and 11 failed methods, with 22 assertions failing | The same 19 methods passed; zero failures or skips |
| Original Swift/C bridge | Candidate01: 10 passed and 2 failed; diagnostic02 repeated only those two failures and retained original/expected/rebuilt plists | Candidate03: 15 methods passed; zero failures or skips |
| Actual full native app | Earlier failures and original attachments are retained separately | English full method passed in UI11; Hebrew method remains a separate open integration gate |

The 15 bridge methods use the real original Go C archive, the real Swift bridge, original source maps and complete typed graph verification. They cover the actual UI inline fixture, If/Else, else-if chains, Repeat with nested If, For, Menu, mixed layouts, Unicode and CRLF, duplicate/move/remove, same-line independent-group refusal, ordinary Number text, strict refusal of incomplete global ownership and missing-final-newline preservation.

Final bridge run: 6 December 2026, 00:07:50–00:08:09 UTC. Original stdout SHA-256: `2b558d3817c887178003a26c982244be9a9c96482b5949f1273d2464ace71c57`. The final test source and both production inputs remained unchanged during execution.

Original simulator C archive SHA-256: `12aeb6f6a7f9b56437c6f9ff94d44c37f335778e51dab706c074dd569ce772c6`. This is the previously built original compiler artifact, copied byte-for-byte from the owned full-app framework when the old producer leaf was absent. No replacement compiler or mock bridge was introduced.

The earlier diagnostic run finished its two failed methods before an optional Xcode sysdiagnose child stalled. The owned diagnostic child was stopped with its identity and original evidence retained. Later runs use Xcode's documented `-collect-test-diagnostics never` option; XCTest logs, screenshots, accessibility trees, attachments and xcresult bundles remain retained. Test assertions and deadlines were not relaxed.

The full-app English method passed in 81.636 seconds on the same two production hashes. It typed the source through the real editor, duplicated the native compact group, checked exact UTF-16 source, performed Undo and Redo, rebuilt and checked the absence of a WebView. Its passing result is separate from the component tests. Hebrew document reopening and the remaining full product gates are not claimed here.

## Evidence and independent review

Public synthetic original streams, diagnostic plists, receipts and source snapshots are under `evidence/native-inline-groups-next-20261206/`. The manifest hashes original bytes without normalizing failed output or whitespace.

Independent source and retained-evidence reviews:

- Scanner: `ac9d640541562edbf7da9a1ec46b665b7450613725a0a78e8f834560a5398083`.
- Nested header proof: `76af339d838e209c0a9e1c2aa679f8cf04508bb49cde43e26f754170e90c8842`.
- Final 15-method qualification: `50ee91ee427657de7f773d20b20e2b4feba0eeb720f61cc9c159459c7f6fe87f`.

The complete original C artifact and full bridge evidence were archived as 1,979 members, 99,081,437 compressed bytes, SHA-256 `193efea3c11b85d17ae66aa5bfcbf1a48f326641ded468a8ab6623b87cef7767`. Encrypted upload and a complete restored-archive member verification both succeeded at 00:39:51 UTC. All originals remain present. Full-app UI custody is tracked separately.

## Reproduction boundary

`ios/project-compact-structure-acceptance.yml` is an opt-in simulator target. It includes the original production Swift files and original C bridge. Use the existing managed Mac build profile, exact original compiler framework and an exclusively owned simulator. The scanner tests run through the original SwiftPM harness with Foundation and XCTest.

This delivery does not rerun or close the reserved 56 gates, 179 original requirements, 330 native checks, hosted CI failures, Apple device runtime, signing, TestFlight build 3 or overall product acceptance. Those require their original owners and complete acceptance evidence.
