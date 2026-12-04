# Shared shortcut presentation

- Manifest source: davidpovarsky/preview-shortcut@3c8e19cb2c331d0572394fcbd3a1b385dfaaf3a3, presentation/presentation.json.
- Manifest generation: run the upstream presentation export script; preserve the matching receipt.
- Icon artwork: framework7-icons@5.0.5, verified against the existing yarn.lock integrity. MIT license included.
- SVG assets are generated from the original font glyph outlines and ligature table, not drawn from a second action registry.
- Unresolved CSS-specific icon artwork uses SwiftShortcuts' SF Symbol fallback.
- The native renderer currently supports generic parameter cards and scalar source-edit transactions. Specialized controls, workflows metadata, safe structural editing and legacy Web UI test migration require acceptance before release.

Variable labels, content coercion labels and glyph names use the same pinned
preview-shortcut@3c8e19cb2c331d0572394fcbd3a1b385dfaaf3a3 source. The additive
ios/scripts/native_variable_presentation_inputs.json authenticates the exact
src/value.ts and src/render.ts bytes, exporter and variable-presentation.json.
The existing offline verifier generates this resource alongside the original
106 outputs and compares the exact 107-file union without rewriting source.
The original dependency lock and cache identity remain unchanged. The native
reference adapter is read-only; unknown wire wrappers keep the typed fallback.
These source changes do not assert a successful new generator or native run.
