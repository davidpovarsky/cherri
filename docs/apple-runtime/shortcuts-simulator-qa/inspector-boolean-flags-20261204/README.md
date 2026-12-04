# Inspector: require real Boolean evidence flags

## Corrected behavior

The Inspector previously treated any truthy value as sufficient for three Boolean observations. A synthetic input with a card's `visible` field set to the string `"false"` or the number `1` could therefore produce an action and parameter match. Strings in `coverage.editorOpened` or `coverage.editorIdentityVerified` could likewise let overall verification pass.

The implementation now requires the literal Boolean `true` for card visibility and both editor-verification flags. It changes only the two existing Python conditions in `editor_inspector.py`. Existing false, absent, null and other falsey values remain unverified. The original actual Swift collector declares these fields as `Bool`; no collector, native UI, signing, OCR, compiler or capture format was changed.

When card visibility is malformed, that card cannot provide positive action or parameter evidence. When an editor coverage flag is malformed, the overall result becomes `NEEDS_REVIEW`. Existing per-card observations can still report a match in that second situation, as they already did for a real `false` coverage flag. The change does not discard those observations or manufacture a stronger evidence-to-parameter mapping.

## Exact source

- Parent: `cc08ff6d44aadb561490396ec5f0365397d6f599`.
- Implementation: `5155f98486be3b71a6bf8437ba69d39e3499c335`.
- Implementation tree: `e798e4e8907b4638ae2b05ec24599f4c73f4f371`.
- Changed implementation: `tools/shortcuts-simulator-qa/editor_inspector.py`.
- Added tests: `tools/shortcuts-simulator-qa/test_editor_boolean_flags.py`.

The owner read back the complete 8,841-leaf tree, the two exact tested file bodies, the sole parent and the branch reference. The original 11 test files and their 157 method bodies remain byte-identical to the parent. Removing only the two Boolean-condition changes reconstructs the original implementation exactly.

## Actual focused qualification

Both lanes used the same ten new synthetic tests and real Inspector implementation. The candidate also ran the existing 157 methods once because these conditions govern central extraction and overall verification.

| Execution | Unique methods | Passed | Failed methods | Error methods | Skipped | Process exit |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Original implementation with the ten new tests | 10 | 5 | 5 | 0 | 0 | 1 |
| Candidate, existing 157 plus new 10 | 167 | 167 | 0 | 0 | 0 | 0 |

The original implementation produced 21 failed subcases across the five causal methods. Its failing child exit remains recorded as `1`. The five positive controls passed on both implementations. The baseline recipe's expected-negative check passed; that does not turn its actual failing tests into successes.

The baseline executed on 4 December 2026 at 15:39:06.712–15:39:06.880 UTC. The candidate executed at 15:39:09.039–15:39:25.640 UTC. Each lane bound 400 source inputs before and after execution, with identical membership and hashes. All four original output streams, complete test identities and raw result receipts were retained. There was no test rerun.

The new methods cover non-Boolean strings, numbers and containers; both editor flags; existing false/missing behavior; real Boolean values and exact parameter evidence; the original unversioned compatibility path; and two genuinely repeated adjacent actions with distinct observations. Source input remains unchanged by inspection.

Independent source review checked the exact conditions, collector Boolean declarations, full input maps and the original 157 bodies. Independent execution review read the original streams, rederived all unique test identities and results, and checked both complete 400-input maps. Neither review imported the candidate or reran tests. A separate owner readback initially compared alphabetically sorted passing identifiers with the receipt's execution-order list; that readback assertion failure is retained. Correct comparison of execution order and set membership succeeded without changing any source, original receipt or test result.

## Evidence and limits

This is qualification of the standalone Python Inspector against authored synthetic inputs and the existing test corpus. It is not a new Apple Shortcuts capture, native app or device acceptance, screenshot/OCR qualification, an end-to-end collector run, a claim about zero-action workflows, or proof of new group/UUID mappings. The original actual collector was read only to establish its field types.

The original execution packet, source and execution peer artifacts, both read-only peer helpers, intake evidence, source publication readback and the owner-readback failure were preserved privately. The owner verified all 36 original members plus the inventory in a 37-member archive and confirmed durable storage. Public source remains in the canonical commits; a repository backup was not added to that packet. The companion JSON contains aggregate results and hashes only. No raw AX data, operational logs, host paths, screenshots, archive bytes or provider identifiers are included in this public addition.
