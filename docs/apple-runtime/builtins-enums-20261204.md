# Native scientific-operation and device-detail enums

This component corrects four scientific-operation choice strings in `calculate`
and adds two observed choices to `getDeviceDetail`. Both actions continue to use
their existing canonical DSL definitions and the original compiler encoders.

## Exact choice changes

| Action | Previous spelling | Observed Apple spelling |
| --- | --- | --- |
| `calculate` | `х^3` (Cyrillic U+0445) | `x^3` (Latin U+0078) |
| `calculate` | `x^у` (Cyrillic U+0443) | `x^y` (Latin U+0079) |
| `calculate` | `In(x)` (capital I) | `ln(x)` (lowercase L) |
| `calculate` | `cos(X)` | `cos(x)` |

The other eleven calculation choices, including the existing `Modulus`, retain
their spelling and order. The original `WFScientificMathOperand` handling and
`WFMathOperand` mirroring remain in place. The four previous spellings are
rejected as enum literals; the compiler does not silently translate them.

`getDeviceDetail` gains `System Build Number` and `Device Is Locked`. Its ten
previous choices keep their spelling and relative order. The action identifier,
parameter key, required argument and existing return contract remain unchanged.

## Source evidence

The fixture `tests/apple-builtin-enums-metadata-20261204.json` retains the complete
two selected original bundled-action definitions and the previous canonical
catalog records. The native inventory was observed on macOS 27.0 (26A428), contains
432 definitions and is 665,829 bytes, SHA-256
`26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3`.
Its `WFScientificMathOperation` parameter declares 15 choices; `WFDeviceDetail`
declares 12. The original compiler copies these choice strings to the respective
native keys.

The previous catalog is the retained 530-entry canonical export from qualified
source `ffa37ee1a03047ed5a904e563d04485cecc147f4`, SHA-256
`ae688ec325c5e61d24f6917d59d3cc6dd3c1d5d43c781ca1894084d77f2ce7f3`.
It provides the before-state for the parameter, default, output and availability
contract comparison. The fixture is test evidence; the DSL remains the sole
runtime action and enum authority.

This evidence establishes the observed macOS metadata domain. It does not
establish each option's iOS availability or introduction version. No numerical
minimum version or new platform restriction is inferred.

## Verification boundary

The focused component gate passed on 4 December 2026. The original build,
catalog export and schema generator succeeded, followed by 160 distinct passing
test names: four top-level methods and 156 subtests, with no failures, skips or
unterminated cases. This is one component run; repeated events are not added to
the count.

The six changed choices compiled in both Legacy and V2, with exact native string
values and types. The existing Modulus control preserved the original
two-operand encoding in both dialects. The original strict XML/binary hybrid and
lossless import paths passed 128 cells: 96 for supported choices and 32 for
deliberately unsupported original spellings. Eight authoring negatives used
paired positive controls to establish causal rejection. Unknown native spellings
were preserved exactly by native fallback.

The retained component receipt is SHA-256
`0683a87ad711735bcbe42a77de94686d7b5fa72b7db75ec24559833c7ff99619`;
its original Go JSON log is
`e10ee6dc362f7c96f599d56cd2cf94590175f0dba0ddf25399d9062fcf9a9871`.
The tested candidate compiler is
`0e7131f53a2d9108b6f81660d5a65feeae1fb61ca6491d0e6ac38b7ffe9cb936`.
The five frozen source files matched before and after the run. This report was
updated afterward to record the result; implementation, fixture and test bytes
were unchanged.

All authored workflow fixtures and negative mutations are synthetic. The original
Apple action serializer was not invoked for this component; no calculation or
device query was executed in Shortcuts. Signing, device acceptance and hardware
behavior remain unrun. Global generated catalog, schema, documentation and
consumer artifacts are produced by the integration owner from the canonical
definitions.

## Protected declaration adoption

The existing U01 boundary protects both declaration files changed by this
component. PRIMARY owns the embedded-source adaptation that preserves those
original files while applying verified catalog changes through the existing
parser. Integration must adopt the exact four operation corrections and two
device choices through that mechanism, preserving the original U01 baseline,
allowlist and negative controls.

The passing result above qualifies the native wire behavior of this component.
Protected-source acceptance, the final integrated source and its shared consumer
generation remain separate integration obligations. The exact source
intersection is retained in receipt
`1220ffd83566d68ee304059eef718bd3571b4c4136bd56f7a0c2f9f5681cd399`.
