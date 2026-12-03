# Shared shortcut presentation

- Manifest source: davidpovarsky/preview-shortcut@3c8e19cb2c331d0572394fcbd3a1b385dfaaf3a3, presentation/presentation.json.
- Manifest generation: run the upstream presentation export script; preserve the matching receipt.
- Icon artwork: framework7-icons@5.0.5, verified against the existing yarn.lock integrity. MIT license included.
- SVG assets are generated from the original font glyph outlines and ligature table, not drawn from a second action registry.
- Unresolved CSS-specific icon artwork uses SwiftShortcuts' SF Symbol fallback.
- The native renderer currently supports generic parameter cards and scalar source-edit transactions. Specialized controls, workflows metadata, safe structural editing and legacy Web UI test migration require acceptance before release.
