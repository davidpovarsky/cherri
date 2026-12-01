# Natural quantity import audit — 2026-12-01

## Scope and source

This change closes one reproduced reverse-rendering gap in Verified Natural Import.
The implementation modifies only `semantic_import_planner.go`; the new acceptance
tests are in `natural_quantity_import_test.go`. It reuses the existing `qty`
constructor, canonical quantity serialization, attachment renderer and exact
hybrid verification pipeline. No parser, lowerer, action definition, native
catalogue or Pure Original source changes are included.

Baseline: `4f1d28e7d62593d23bbd203809368e3986597f86` (PRO-03 frozen G).

The baseline CLI, independently built by PRO-01 and bound to its clean source
receipt, has SHA-256
`f6882d9a28e781ba60afc222151a1b41b0b1cabae49ad9cce17950a0efacaac0`.
The static fixture `startTimer(qty(2.25, "sec"))` and an arithmetic producer
consumed by `startTimer(qty(seconds, "sec"))` both compile successfully at G.
Hybrid import succeeds in both Legacy and V2, but all four imported sources
retain the timer as an exact fallback and contain no natural `qty(...)` call.
The original CLI commands, sources, unsigned plists and imported sources are
retained in `evidence/decompiler/baseline-cli-02/` under the PRO-02 workspace.
The earlier `baseline-cli/` attempt is separately retained: it failed because
the test harness used a double-quoted Legacy include, before exercising the
product gap.

## Cause and implementation

The prior `renderQuantityPair` validated part of the quantity wrapper, attempted
to render its magnitude and then unconditionally returned failure. It also
delegated static magnitudes to a number renderer even though the existing
canonical `makeQuantityFieldValue` writes static magnitudes as strings.

Natural import now emits `qty(magnitude, "unit")` in both dialects for values
that the canonical builder can reproduce exactly:

- Canonically spelled integer and finite floating point strings use the existing
  numeric literal renderer.
- Bare native references use the existing attachment renderer, including the
  supported producer, mutable variable, shortcut input, clipboard, device
  property and dictionary key cases.
- The unit uses the existing string renderer.

Only the exact two-field quantity wrapper and two-field inner value are accepted.
A plist integer or real magnitude remains a fallback because `qty` emits a
string for a static magnitude. Noncanonical strings such as `"02"`, `"2.0"`,
`"+2"` and `" 2"`, nonfinite values, missing or invalid units, wrapped
references and additional wrapper/value fields also remain exact fallbacks.
This avoids changing unknown or distinct native representations merely to obtain
natural syntax.

The first focused execution exposed a second reverse-only blocker for
`seek.timeInterval`: `seek.behavior` has a declared default, but its native
`WFSeekBehavior` field is absent when the forward compiler uses that default.
The reverse argument synthesizer rejected the omission because it consulted only
the explicit optional marker. It now uses the existing catalogue criterion
`optional || defaultValue != nil` for a missing wire parameter. Truly required
parameters without defaults still fail closed. No default field is inserted.

A rendered candidate must still pass the existing dual-dialect semantic
verification before it becomes `NATURAL_VERIFIED`. The implementation does not
change that gate or permit provenance metadata to supply missing semantics.

## Verification

The final focused run passed **34 top-level tests, 98 pass events including
subtests, 0 failures and 0 skips** in 9.71 seconds. Test-binary preparation
completed separately in 56.46 seconds using Go 1.24.13 and a private copy of a
compatible, quiescent cache. Source and test hashes were identical before and
after preparation and execution.

| Coverage | Result |
| --- | --- |
| Six static quantity magnitudes | Natural in Legacy and V2; complete strict wire parity |
| Seven reference forms | Natural in Legacy and V2; pre-overlay reference semantics preserved |
| `adjustDate.unit` | Natural, both dialects |
| `makeSizedDiskImage.diskSize` | Natural, both dialects |
| `seek.timeInterval` | Natural with omitted declared behavior default, both dialects |
| `startTimer.duration` | Natural, both dialects |
| Fifteen nonrepresentable quantity wire shapes | Exact fallback and full wire preservation |
| Two missing required fields without defaults | Exact fallback and full wire preservation |
| Seek route reference rejected by the current V2 contract | Exact fallback and full wire preservation |
| Magnitude/unit edit in each dialect | Only the two intended wire fields change |
| Existing Quantity and synthetic P12 complex/default, RTL, control and edit tests | Passed |

The exact selection was:

```text
^(TestNaturalQuantity|TestQuantity|TestP12_CF_01_BalancedSimpleIf$|TestP12_PAR_(0[1-9]|10|11|13)_|TestP12_EDIT_)
```

Receipts are retained beneath
`/mnt/development/projects/agent-workspaces/cherri-pro02-20261201/evidence/decompiler/`:

- `baseline-cli-02/result.json`: original successful compile / fallback import baseline.
- `focused-01.result.json` and `focused-01.jsonl`: original seek-default failure before the scoped omission fix.
- `seek-default-baseline/result.json`: original G CLI omission and route-contract evidence.
- `prepare-tests-02.result.json`: test-binary preparation, command, toolchain environment and source hashes.
- `focused-02.result.json` and `focused-02.jsonl`: final original execution receipt and test events.

Final test JSONL SHA-256:
`059ff714d999224ba8d18369d06b81ae4a4473f1aabc4ef4a5251264fdc3b472`.

Tested `semantic_import_planner.go` SHA-256:
`4889142061252846ff1e009840629ea84380de583d0c991ac05513c62b6bbf74`.

Tested `natural_quantity_import_test.go` SHA-256:
`88a29c93a65c5da6dc92204aec9c707139628e2004ad8cc61180ee07ed06fa43`.

The focused tests validate full strict plist roundtrips in both dialects and the
quantity action's semantic fields captured before import metadata is overlaid.
The edit-isolation case changes magnitude and unit in the imported source and
requires the complete resulting plist to equal the original with exactly those
two fields changed. Unrepresentable cases must retain `EXACT_NATIVE_FALLBACK`
and reproduce their original wire values exactly.

The test binary preparation is recorded separately from test execution. Original
test bodies and their budgets were not enlarged. The accepted raw505, C0/C1/C2,
private38 S4 and full-project acceptance receipts are reused; they were not
rerun or recounted by this change.

## Acceptance boundary

These results establish source-level natural import and compiler roundtrip
behavior on Linux. They do not establish signing, import into Apple Shortcuts,
execution, native runtime behavior or physical-device coverage. In particular,
all four catalogue quantity parameters being compiler-verified does not mean
that all four actions ran on Apple hardware.

One independent limitation remains: at G, Legacy
`seek(qty(2, "sec"), nil, ShortcutInput)` emits the route reference, while V2
`seek(qty(2, "sec"), route: ShortcutInput)` rejects it with
`E_LITERAL_REQUIRED`. The exact baseline CLI output is retained in
`evidence/decompiler/seek-default-baseline/`. The added reverse-import control
requires that complete route-bearing action to retain exact fallback. This
change does not alter the V2 parameter contract or claim natural support for it.

The existing [dynamic quantity reference audit](dynamic-quantity-reference-audit-20261125.md)
remains the evidence for the original canonical quantity representation and
forward-compiler compatibility. The original `qty` writer and action contracts
are unchanged.

PRO-02 hands the implementation commit and immutable receipts to PRO-03. The
provenance registry is updated separately by the root coordinator after the
implementation SHA exists.
