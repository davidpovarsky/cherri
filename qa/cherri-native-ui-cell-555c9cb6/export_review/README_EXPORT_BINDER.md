# Read-only XCTest export binding companion

`bind_ui_exports.py` reads a caller-supplied set of original, SHA-256-pinned
xcresult exports. It joins exact testcase URLs and identifiers, exported
devices/configurations, and stage/index-specific AX and PNG attachments.
It does not launch a process, change a controller, create an environment
receipt, or grant acceptance. The caller remains responsible for the original
source/run custody and admission.

The supported schema was observed in original Cherri UI13 exports, not inferred
from hypothetical current output. On 2026-12-13 at 03:38:32 UTC the companion
read the existing original custody receipt
`8201c9dc3042f328a949525e162f39738e1dc782373530f0b3bdcc33ccfda44f`
and the original exported files. It mapped one passed historical testcase to
six distinct stage groups, each with its actual pinned PNG and AX text. All six
AX snapshots had the English `workspaceDisplayModeMenu` label. The original
source was `3a7f4747db06cd5e6f9ded271d881af6cdbc065d` and is not retagged as the
current `2eac59ff74d219ea8521c38f40ecbb01aa278bff` candidate.

Seven new focused test methods, including eight malformed binding cases,
passed once in 0.011 seconds. They reject cross-case bindings, duplicate case
URLs, foreign device/configuration bindings, ambiguous stage pairs, paths
outside the original root, altered bytes and conflicting workspace languages.
Their fixtures are explicitly synthetic and cannot supply visual evidence.
No existing qualification cohort was replayed.

## Scope and limitations

- Test results are copied as observations; native test execution count is zero.
- `sourceAcceptance`, `cellAcceptance`, `environmentReceipt` and
  `rootVisualReview` are always null.
- AX workspace labels describe the captured menu label. They do not prove
  screenshot language, appearance, startup environment delivery, or an entire
  cell's acceptance.
- A pair is grouped by exact testcase URL, stage/index, device and configuration.
  Time proximity and expected source content are not used to invent a pair.
- Unrecognized attachment titles remain ungrouped observations. Missing pairs
  are not silently manufactured. The original release contract must still
  enforce complete cell coverage and root visual review.
- The original PR87 helper, xctestrun, controllers, raw exports and release
  contract are unchanged. No production source or release state is changed.

Import `bind_exports` and provide the original export directory, relative
`tests`, `summary` and `manifest` paths, an exact `pins` map of byte lengths and
SHA-256 values, the source SHA, and the original custody receipt SHA-256.
The source/custody values are explicitly labelled caller bindings; the
companion does not independently establish a new acceptance chain.
