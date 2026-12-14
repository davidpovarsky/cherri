# Full-sync LSP batches

The LSP server advertises full document synchronization. A `textDocument/didChange` notification can contain several ordered whole-document replacements. The previous handler selected the first replacement while assigning the notification's final version. That left diagnostics, references and hover bound to an intermediate document.

The handler now selects the final replacement under the existing nonempty-batch guard and publishes diagnostics once. The service's version policy, full-sync capability and other document APIs are unchanged.

## Verification

Base: `ebf7c6911de492ce96bae272c33a1a6fd3f85c02`.

The tests use the existing `Server.Run` JSON-RPC producer, a one-byte input reader and the existing independent frame and UTF-16 decoders. They check:

- Two and three whole-document replacements, including an invalid intermediate document.
- Exact final source, version, SHA-256, declaration/use locations, Hebrew, emoji, combining characters and CRLF.
- A final empty document removes the previous hover symbol.
- A final invalid document publishes its actual diagnostic.
- Single replacement, empty batch and stale-version controls preserve existing behavior.

The corrected tests fail on the original handler: 3 named passes and 5 named failures (four failing scenarios plus their parent). They pass unchanged on the repair: 8 named passes, no failures or skips. The full affected LSP package passes 221 named tests/subtests with no failures or skips. Counts include parent methods and subtests; repeated focused results are not added to the full-package count.

The first candidate verification preserved one mistake in the new test: its expected immutable-assignment diagnostic covered only the identifier, while the existing analyzer reports the full assignment statement. The expectation was corrected from UTF-16 [0,5) to [0,7) after inspecting `analysis/analyzer.go`'s use of the assignment span. The original failed test and both earlier logs remain in the evidence archive. No existing test or production diagnostic contract was changed. A fresh RED run was then performed with the corrected test before GREEN.

Final test SHA-256: `5b9cffec4e69c183bef64569da9a4763e651db7227cd499e474781157502de85`.
Final server SHA-256: `0a5125d69bbf988ae1b0978eb520367bd32f3b25b3fc6ee3807cf40fa3bd5f50`.
Full-package original log SHA-256: `40e83bce53a3a9fa83cc047b9aa5cb65757b4c70b7ab43ff8fac266931f3df28`.

`qualification.json` records actual commands, times, source identities, test event inventories and the preserved failure. `originals.tar.gz` retains the original logs and available synthetic protocol frames; `originals-manifest.json` hashes each archived file. These are Linux protocol/component results, not Cocoa UI, Apple Core linking, full 56/179, signing or release acceptance.

## Protocol source

Microsoft's [didChange specification](https://github.com/microsoft/language-server-protocol/blob/gh-pages/_specifications/lsp/3.18/textDocument/didChange.md) was read on 2026-12-14 through the repository API (file blob `a042b86bc47d8ba48dbd522490fc95a1e66d8554`). Its contract makes the document version the state after all ordered content changes and treats a text-only change as a whole-document replacement.

Tracked under the existing E05/E06 service/protocol task 1220738758291836. The broader task remains open for its other required acceptance tiers.
