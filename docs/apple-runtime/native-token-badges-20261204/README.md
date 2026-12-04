# Native token badge validation — source checkpoint

**Status: implementation and independent source review are complete. Foundation,
iOS SDK and native UI qualification have not run. This is a source checkpoint,
not an accepted app or release.**

The retained native dictionary view calls `NativePreviewToken.name` to decide
whether a wire dictionary also gets a variable badge. The previous helper
selected `Value.Type` and a name without first validating the containing
serialization envelope. Source inspection therefore identified objects with
unknown serialization, unsupported fields or invalid output UUIDs that could
receive a variable-like label even though the existing rich-reference decoder
rejects them. No rendered UI reproduction is claimed for this checkpoint.

The change adds a five-line guard using the original `NativeRichValue.decode`.
A badge requires exactly one validated reference segment. The guard uses an
empty producer context: it validates the recognized wire shape and UUID
syntax, not whether an actual producing action exists or is safe to navigate
to. The original name-selection loop remains byte-for-byte unchanged, including
its priority, authored Unicode and raw type fallback. Unknown values continue
through the existing typed dictionary view; the helper does not rewrite data
or reconstruct a script.

## Exact source

- Parent: `31b244bda6be2f2e0806d1643ec6585f84a4a2bc`.
- Implementation checkpoint: `423e604e2ab262c9330a0609ac7716332ee81472`.
- Tree: `c61cadf680f319496c1682bb8d26094d3b1bc7ef`.
- Product: `ios/CherriApp/Preview/NativePreviewValue.swift`.
- New tests: `ios/CherriTests/NativePreviewTokenTests.swift`.

Reversing just the guard reconstructs the full original helper. Scalar decoding,
number parsing, Boolean localization, colors and badge labels are unchanged.
The independent source/driver review found no blocker; the owner read back both
published bodies, the parent/ref and all 8,777 Git leaves. Those source checks
are distinct from compilation or test execution.

## Tests prepared, not executed

Eight XCTest methods have been written. Five exercise opaque/unrecognized
inputs: unwrapped dictionaries, contradictory serialization, invalid output
UUIDs, unsupported fields/modifiers and malformed conditional envelopes. Three
controls preserve recognized named attachments, conditional/type fallback,
and the original no-badge result for ordinary dictionaries and token strings.

The fixtures include Hebrew, emoji, decomposed Unicode, prompts and modifiers.
They compare complete JSON before and after inspection and require the real
bundled variable metadata. The expected comparison is five failed methods plus
three passing controls on the original helper, and eight passing methods on
the candidate. These are planned expectations, not results. No skipped test,
synthetic substitute result or previous Boolean/Names suite supplies credit.

The prepared Foundation recipe binds nine inputs, removes only the app test
import, and uses actual XCTest and the original public source dependencies.
Its component overlay explicitly combines the helper with the public rich
reference decoder from `e94e95b052225a1929aea299cfd93311dff91b15` and the public
action model from `5175d7fb890b93b56af49b4cc0dffa833812f582`. This is not a build
of the entire parent application. The planned SDK check targets iOS 17 using
the actual installed SDK reported during execution; no SDK result or simulator
execution is asserted now.

## Blocker and continuation

The separate test host could not spawn the read-only capacity check and
returned `Errno 35: Resource temporarily unavailable`. No source was staged,
no compiler or XCTest process was dispatched, and no execution receipt was
invented. The original provider response remains retained. Existing primary
native work and its ownership were left intact.

Continue only after fresh host admission: stage the separately classified
public canonical source and these authored synthetic tests/recipes, run the
same eight methods against both helpers once, and retain all original results
and input hashes. A failing baseline, failed command or capacity refusal must
remain visible. This checkpoint adds no condition to the primary integration
or release gate, and requires no competing native run or upload.

The private checkpoint contains 25 originals plus its inventory, including the
source review, exact recipes, public dependency responses, source readback and
actual pre-spawn error. The owner verified every archive member and received
a successful durable-save response. Raw operational evidence and full peer
reports are not published with these two authored summaries. Archive custody
is not native acceptance.
