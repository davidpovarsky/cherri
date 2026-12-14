# Repeat index declaration identity

For valid source such as `let count = 3; repeat count as count { show(count) }`, the count expression references the outer variable while the authored name after `as` declares a new loop index. The original shared scope collector searched from the beginning of the repeat statement and selected the earlier count reference as the index declaration.

The actual RED renamed the loop body and the count expression, producing `repeat loopIndex as count {show(loopIndex)}`. It also omitted the count expression from references and renames of the outer variable. This was a source-editing bug, not a test-only acceptance gap.

## Change

The existing collector starts its identifier search after the original Count AST span for modern repeat syntax. Legacy index-first syntax retains its original search start. Count expressions are still visited before registering the loop index. No parser, compiler emission, import authorization, rename authority or AST mutation is added.

One product file changes, with two new regression files. No original tests, deadlines or expected source were changed.

## Qualification

- Original service RED: four passing controls and six failing scenarios plus their parent. Raw SHA-256 `f6d2a2dd4020993fd161a00e5368e59906757476d2e0391da1bb1b90ebc690a4`.
- Actual framed LSP RED: one failing protocol test. Raw SHA-256 `232ac7ce0d41c87b8374750313eeb571fbc3096ebfab364db808d512ccaae720`.
- The same regression fixtures then passed twelve named checks.
- Final complete LSP package: **256 named PASS**, zero failures/skips.
- Final scoped-symbol/reference service cohort: **112 named PASS**, zero failures/skips.
- The two final commands have 368 distinct named identities, including parents and subtests. The focused twelve overlap them and are not added.
- Original source and HEAD stayed fixed throughout qualification. Lior inspected the exact product delta and cleared it.

Cases include inner versus outer ownership, compound count expressions, nested shadowing, Hebrew/emoji/CRLF, original Legacy index-first syntax, distinct names and repeats without an index. The real LSP request verifies document highlights and the returned UTF-16 rename edits, applies those edits independently and compares the exact authored result.

Final log hashes:
- LSP: `4e2d81193572a99387e952ea87660b4066a5c4c7b8f61e18bea53bf4ace74fe9`
- Service: `aec6b3f01045a80ca5f777efbf199aa3de6c1b6972d2c40120eafe13802dbaa2`

This does not claim a new Native, Core, physical-device, full179 or release run.

## Evidence

`original-evidence.tar.gz` retains 448 exact producer, fixture, raw protocol/log and receipt members. Every extracted member was rehashed against the manifest. Archive SHA-256: `6704c9a7c76fe9354391a3ed560feffdc4f9817257554ac2a4c3fe6ab0e2e50c`.
