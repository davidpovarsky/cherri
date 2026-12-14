# Combined language and preview navigation qualification

The development successor now contains the accepted FullSync correction (PR121), Roni's native navigation consumer (PR122), and standard document highlights with CRLF position clamping (PR123), through normal history-preserving merges.

## Source identity

Tested combined head: `19d44e29a397940a4f3380b81bda7b608b474ce1`; tree `22159f40a0d8676d666f446e7ebb2575de7afabd`.

All Go sources and module files are byte-identical to accepted component `7eeb260c2a3659ec33b04056ea2f0c5828fe3d23`. All 12 Roni component files are byte-identical to `459890ae5f6d03cd27b30d148fe5f817a9ccbc4e`, including the ten source/test/vector overlay hashes used by the native acceptance. No conflict resolution changed product code.

## New combined execution

The original navigation tests and the selected original source-map boundary controls ran on the combined source at 2026-12-14T20:13:17.849255+00:00–2026-12-14T20:14:23.351636+00:00. The original test methods and assertions were not edited.

- **100 named PASS**, zero failures or skips. This includes parent tests and named subtests.
- All **23 complete navigation responses are byte-identical** to qualified PR118 responses, including no-opt-in output, Hebrew/emoji/CRLF, no-argument navigation without edit authority, rejected ambiguous/generated prefixes and failed compilation.
- Original stale/corrupt witnesses, function owner/version/document binding and Legacy UTF-8 controls passed.
- Raw test stream SHA-256: `6a3caab3a3bb8ead7f6c3affdc77d99ed2fee8cc6b0e17847871bb60793867b2`.
- Git HEAD and source status were unchanged across execution.

The retained producer contains the exact selector and environment. It ran one Go test command; its count is not added to older overlapping component counts.

## Evidence reused within its scope

The identical Go component already passed 263 LSP/source named checks, 40 original UTF-16/reference service checks, and the real CLI framed protocol exercise with 12 response frames. See [component qualification](../../language-v2/lsp-document-highlights-20261214/README.md).

Roni's identical consumer source passed 12 native unit methods and the original Function UI test on the ebf7 source plus consumer overlay and its matched Core build. See [native source qualification](../../language-v2/preview-navigation-v1/native-consumer.md). Native execution was not repeated or relabeled as execution on this combined commit.

## Remaining acceptance boundaries

Live Preview ON controls, the full cold-guest race timeout, CurrentDate PARITY_DIFFERENCE, original56/RP43/179, physical-device and release gates retain their actual open/failed/bounded states. This merge does not claim their completion. PR113 remains at e2b; signing and TestFlight stay with the release owner.

## Custody

`original-evidence.tar.gz` contains 32 original producer, result, response, identity and merge-receipt members; every member was independently extracted and rehashed after packaging. Archive SHA-256: `3778ed9c1ec328b0f4350357d9895a5716a46544f966f483a9569c1a0a446c2a`. The manifest records each exact byte count and hash.
