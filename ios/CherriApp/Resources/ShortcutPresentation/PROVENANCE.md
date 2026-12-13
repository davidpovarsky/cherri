# Shared shortcut presentation

- Manifest source: davidpovarsky/preview-shortcut@692c5938261b72a18617f02165b6d878407a8cba, presentation/presentation.json.
- Manifest generation: run the upstream presentation export script; preserve the matching receipt.
- Icon artwork: framework7-icons@5.0.5, verified against the existing yarn.lock integrity. MIT license included.
- SVG assets are generated from the original font glyph outlines and ligature table, not drawn from a second action registry.
- Unresolved CSS-specific icon artwork uses SwiftShortcuts' SF Symbol fallback.
- The native renderer currently supports generic parameter cards and scalar source-edit transactions. Specialized controls, workflows metadata, safe structural editing and legacy Web UI test migration require acceptance before release.

Variable labels, content coercion labels and glyph names come from the same
Preview commit. The native presentation input lock records the complete Git
tree and 112 generated files. The companion variable lock pins src/value.ts,
src/render.ts, their exporter and variable-presentation.json. The offline
verification step compares all 113 outputs against their recorded digests.
The 1.4.0 manifest contains 86 action descriptors and four group templates.
The three additional glyphs are doc_on_clipboard, floppy_disk and location_fill.
