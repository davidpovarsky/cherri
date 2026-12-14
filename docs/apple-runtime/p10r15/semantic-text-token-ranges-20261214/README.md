# Preserve unsupported text-token ranges during semantic import

Semantic import could silently relocate a WFTextTokenString attachment when its range split a UTF-16 surrogate pair, or drop it when its range fell outside the text. A native carrier that the readable DSL cannot reproduce now uses the existing raw-action preservation path.

## Contract

The local decompiler guard accepts an attachment range only when the exact key is the canonical `{offset, 1}` emitted by the text codec and the offset points to U+FFFC at an exact UTF-16 boundary. It scans the original text and counts matching keys; it does not parse incoming integers, clamp offsets, round surrogate positions, repair text, or normalize range spelling.

If any attachment range cannot be represented, the entire carrier follows the existing `rawAction` / `native.action` path, including all its other attachments. Canonical Hebrew, emoji, ZWJ, CRLF and multiple-attachment examples remain readable natural Text actions. The existing orphan and unsupported-reference checks remain in place. The global UTF-16 converter, hybrid planner, codecs, comparators and original tests are unchanged.

This is a narrow range-representability fix. It does not prove that every possible native carrier shape is representable, that every semantic conversion is lossless, or that malformed carriers execute on Apple devices.

## Actual RED and qualification

All new inputs are synthetic. The original public CLI on base `d2295647581a8b8b5eb730c7664e145998b77bfe` demonstrated the defect with `🍒` followed by U+FFFC and Hebrew: `{1, 1}` moved to `{2, 1}`, while `{99, 1}` lost its token wrapper. Both semantic dialects exhibited the defect. The valid `{2, 1}` and all lossless controls preserved the typed carrier.

The final public-API fixture SHA-256 is `0d3f97bf9a98e12c6e51ba75a9804e1836e8961bcace03a90a5d19b4e7df24c9`. It calls `ExecuteImportPipeline`, verifies the written source, compiles through the public mobile compiler in the selected dialect, and compares the complete typed text carrier without normalization. It also checks action count/identity and natural versus raw fallback.

- Original final RED: 60 named PASS, 53 FAIL, zero skips; raw `1240ecee8185b869830856bcff75ff4f7f0243dd41dd3585a9fac2f9a3ad32ac`. The failures are exactly 26 leaf routes: thirteen unsupported range cases in both semantic dialects. All 32 lossless routes and six valid natural routes already passed.
- Same frozen fixture after the source change: 113 named PASS, zero failures/skips.
- Existing affected Unicode, hybrid import, raw fallback, trigger input, complex parameter and import-state controls: 80 named PASS, zero failures/skips.

The last two groups are disjoint in one original Go test stream, SHA-256 `6b2e41ed5ceebb30a41dd1259e48f8da54a9b3ff2d5b35e2c22f66445c03e887`, recorded 2026-12-14 21:26:15–21:27:39 UTC. Counts include parent tests and subtests. The new fixture contains sixteen carrier cases and sixty-four mode/fidelity leaf routes; it is not 113 independent inputs. Source hashes remained fixed.

Cases include valid Hebrew/emoji, ZWJ/CRLF, multiple attachments, split surrogates, beyond/exact end, negative start/length, zero/long length, noncanonical/duplicate keys, overflow, malformed delimiters and mixed valid/invalid attachments. An earlier twelve-case RED is retained separately; its assertions were not rewritten to pass.

## CLI acceptance

One fresh executable was built from the qualified source with the original Go toolchain. The same three baseline input files were copied byte-exact and passed through actual `import` and `compile --skip-sign` commands in Legacy and V2, for semantic and lossless fidelity: twelve routes, twenty-four successful subprocesses, one original Text action and exact typed carrier preservation in each. Invalid semantic ranges use raw fallback; the valid semantic case remains natural.

CLI binary SHA-256: `a77f5917ad8435dd7f3a1bec2410f6dc9061fa41fc30591fa5ffeb85a7913b14`.
CLI receipt SHA-256: `30b5dea5073d43e529b4baeb369ece3e1ed012c35b15c29c7df399a0ae1bf017`.
CLI run: 2026-12-14T21:27:56.396388+00:00 to 2026-12-14T21:28:23.062056+00:00.

Lior read and cleared the exact `decompile.go` delta. All original tests remained unchanged. This is source/serialization acceptance on Linux; no Core, Native UI, private corpus, Apple execution, full179 or release acceptance is claimed.

## Evidence and delivery

`original-evidence.tar.gz` retains 175 exact files: original synthetic inputs/outputs, both RED runs, the qualified raw stream, CLI commands and output, producer scripts, source delta and receipts. Every archive member was read back and hashed against `manifest.json`. Archive SHA-256: `35096e151f8fe29258be6f1322fbb3bde3a1a1437dabb42714f89c3c6b02830e`.

The executable is retained at the bounded GCP evidence path and pinned by its digest rather than duplicated in this source archive. The source component targets the existing development successor PR120; the broader decompile task 1220373052713862 remains open.
