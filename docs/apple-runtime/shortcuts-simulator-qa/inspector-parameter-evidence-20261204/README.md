# Inspector parameter value evidence

The Inspector previously accepted a native string parameter whenever its text
appeared anywhere in the corresponding action card. A matching card title or
control label could therefore hide an incorrect TextView value. One observed
value could also verify two different native parameter keys.

Implementation: `ced07373fd9b7c1966cf5a33b9982ccf6d44b251`, complete tree
`4f5483c26d41bc60a486e001bc456852aef1e7ee`, based on the previously published
Inspector `f2dd9ffea255c57a0ca8cfb55edac0edd1296157`.

## Behavior

Positive parameter credit requires an identified action, a complete capture,
one nonstructural native parameter, no hidden parameters, and exactly one
observed TextView or TextField value control. Its actual readable `value` must
match exactly, and its valid frame must fit both the card and the canvas.

All visible descendant text controls count toward ambiguity before geometry or
readability filtering. An empty, redacted, invalid, off-card or masked second
control cannot disappear and make the remaining control appear unique.
SecureTextField controls count toward ambiguity but never provide positive text
value credit. Multiple parameters or controls remain unverified because the AX
capture does not prove a field-to-native-key mapping. The matcher does not
construct that mapping from the expected plist.

The original card text observations and AX hierarchy remain available. Schema
`1.6` and capture-level `evidence` retain their existing shape. The additive
`valueEvidence` records the precise observed control node, role and `value`
field. `observedTextPresent` reports text presence, while
`observedValuePresent` and `binding` explain why that observation can or cannot
receive parameter credit. A partial earlier capture cannot supply a missing
value in a later complete capture.

## Actual verification

The final command ran once on the final production and test hashes:

```sh
cd tools/shortcuts-simulator-qa
python3 -m unittest -v test_editor_parameter_evidence \
  test_editor_capture_consistency test_editor_inspector \
  test_editor_ax_groups test_editor_ocr test_public_artifacts
```

`candidate-green02` passed **91 distinct methods, zero failures and zero skips**
at `2026-12-04T09:27:41.860246+00:00`. These comprise 16 new methods, all 58
unchanged Inspector/capture/group/OCR methods, and 17 unchanged publication and
privacy methods. The 207 recorded input hashes are identical before and after
the run. The complete method identities and source binding are in
`qualification.json`.

The same final 16 new methods were also executed against the original Inspector
in `baseline-red03`. Thirteen methods failed assertions (29 failures including
subtests), two errored because the old implementation lacks the new metadata,
and the parameterless-action compatibility method passed. These counts are not
16 failing methods or 29 distinct product defects.

Independent source and original-evidence review is retained verbatim in
`independent-peer-review.json`. It verified the final source hashes, all 91
method identities, the 207 input readbacks and the unchanged old test files.
The reviewer did not rerun the suite.

## Retained failures and source history

- `initial-reproduction.stdout.original.json` is the original output of the
  first three synthetic false-PASS probes, before any production change.
- `baseline-red` records the original 14-method reproduction.
- `baseline-red02` records the intermediate 16-method reproduction.
- `baseline-red03` uses the final 16-method source against the original
  Inspector. No original result was changed after execution.
- `candidate-green01` remains failed: two existing compatibility assertions
  rejected a schema bump and a changed capture-evidence node. Production was
  corrected to preserve both contracts while adding separate value evidence;
  the existing test assertions were not modified.
- `historical-inputs` preserves the earlier test and candidate bytes. Its
  `source-recovery.json` explicitly describes exact inverse-edit recovery and
  comparison to the hashes recorded by the original failed runs. This is source
  recovery, not a rerun or reconstructed test result.

The original baseline implementation and original test helper are recoverable
from `f2dd9ffea255c57a0ca8cfb55edac0edd1296157`. Each execution receipt records its
actual source paths, full command, return code and original stream hashes.
Temporary baseline staging paths are execution locations, not additional
production implementations.

## Scope

This is a synthetic source and CLI verification milestone. It grants no new
Apple runtime, screenshot, signing, physical-device, full integration or release
acceptance. The compiler, source mapping, AX collector, OCR engine and existing
Apple test controller are unchanged. The prior Inspector PR9 remains frozen;
this successor is separate from the primary four-domain UI handoff and is not
a prerequisite for its S publication.
