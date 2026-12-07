# Original Notes workflow fixtures

These fixtures bind the 37 Notes intent extensions to original installed Apple metadata, ToolKit registrations, descriptors and bounded parameter-state observations. See [Notes workflows and filter compatibility](../../docs/apple-runtime/notes-workflows-20261207.md) for the exact contracts, qualification scopes and unresolved native enum-context states.

- `extract.actionsdata.json`: original installed Notes 4.13 metadata, SHA-256 `cc3a2b31da7ef9b878479865d93f475798ea9e1c5c14b9cf37f74b506a21fbfc`.
- `registrations.json`: original ToolKit registrations, including seven distinct OpenWhenRun fields, SHA-256 `370d4da316cad0987a1c708a31288abf95a10b7a8e5831086f6f32f82e926e67`.
- `native01.json`: unchanged original descriptor/helper output, SHA-256 `71c48dba0e334b23453c16f7007cf39815a10eec3353e5f1e71e93fffcb9ec56`.
- `qualification.json`: receipt digests and scoped compiler/CLI results; original failed receipts remain archived separately.

The observations used synthetic references and public system metadata. They performed no action/provider execution and did not query user Notes. Native-valid means an original parameter-state validator accepted that state; it does not mean a workflow ran successfully. Sixteen enum-context refusals remain open, and two literal mention states remain unsupported.
