# Inspector structural and output evidence

Implementation: `d6ea35fb40d6f207736bec62b329db20a733191c`.
Base: `7d492b054e43c35fbb350ed3a1d6792fc2fc18eb`.
Implementation tree: `0843ade6e6815885dbcf5c24ea2fc6f891014f5f`.

## Corrected behavior

The existing Inspector skipped all six `STRUCTURAL_KEYS` during parameter
comparison. An observed action UUID establishes a card's instance identity; it
does not establish its group membership, branch mode, output reference or output
name. Five mutations of native expected data, with AX observations unchanged,
therefore still produced `PASS` and `MATCH`. The original reproduction is retained
in `initial-reproduction.stdout.original.json`.

`UUID` keeps its existing independently checked identity path. The other five
existing keys—`GroupingIdentifier`, `WFControlFlowMode`, `OutputUUID`,
`CustomOutputName` and `OutputName`—now receive `AX_UNEXPOSED` entries in the
existing `hiddenOrUnobserved` collection. Empty, Boolean and null values are also
explicitly unverified. A card with these unobserved fields remains
`NEEDS_REVIEW`, even if its title, text value or UUID is present.

This change does not invent a native-key binding from matching text, infer a
group relationship from the expected plist, or add unsupported AX fields. It
preserves the native inputs, observed AX hierarchy, all action rows, schema1.6,
previous value-control evidence, collector and OCR behavior. It changes eight
lines of the existing Inspector; the new test file supplies causal controls.

## Actual qualification

| Execution | Methods | Result |
|---|---:|---|
| Unmodified canonical base, same new test file | 8 | 6 failed methods, 22 assertion failures including subtests; 2 positive controls passed |
| Candidate plus all preceding component regressions | 99 | 99 passed, 0 failed, 0 skipped |

The candidate finished at `2026-12-04T09:58:41.541113+00:00`. The 99 unique
methods comprise eight new methods and the preceding 91 unchanged methods.
There was one baseline invocation and one candidate invocation. The baseline's
nonzero exit, complete streams and exact three inputs are retained. All 208
candidate input hashes match before, after and during independent readback.

The new controls cover each unobserved field, empty and typed values, an
If/Otherwise/End If sequence across two captures, a parameterless Nothing action,
and repeated identical Hebrew/emoji text actions across three captures. The last
two cases preserve the existing positive behavior; Nothing stays visible and
counted. These are synthetic component inputs, not new Apple UI captures.

| Evidence | SHA256 |
|---|---|
| Production Inspector | `bc1989d8bfa6f77031be7b534d3805b309ead4e6f8b8115b74330351815c0650` |
| New tests | `53b4d4a6814a72edd122c3737eebc86c9b6ac12747d3c86ef441426cf5eeaca9` |
| Original baseline receipt | `d855c0279c4e5ecd2aac7541c18d0608639ef3ed437f6c6b867fa651d2e629d0` |
| Original candidate receipt | `c77b0fbfc5560581d9dcd41542d882ac216be45cb3d6e5d5bb44b83e233f3568` |
| Independent source review | `ddfe614d7738224da2139d61a6307e4d255058c01762ada8ae21da38c25ff4ae` |
| Independent execution review | `0ab87d8e4936214f24a7f91955d408885e961f4840ef5c450079d93c86981d67` |

`qualification-runner.py` records the real commands, timestamps, input hashes,
streams and exit codes. The baseline source and unchanged test helper come from
canonical7d492; the new test file is byte-identical between both invocations.
Independent review checked the original logs and all previous 91 method IDs;
the reviewer did not rerun tests. `qualification.json` records the bounded result.

## Remaining boundary

Independent observations that bind native group, branch and output fields to
their actual controls are still required to verify those fields. This patch
reports that missing evidence honestly; it does not complete the whole Inspector
task or claim Apple Shortcuts, simulator, physical-device, CI or release
acceptance. No compiler, source edit, signing, output-mode or Nothing semantics
changed. The earlier Inspector PR9 and the primary UI integration remain
independent; this successor adds no new prerequisite for that integration.

Only existing publication helper text/privacy checks are used for this bounded
archive. They are not a new full collector/stage acceptance. Original failed
baseline evidence is preserved without changing assertions or restamping it as
successful.
