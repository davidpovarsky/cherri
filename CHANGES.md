# Changes

## 2026-12-26 · Readable Shortcut import

V2 imports could compile after turning references into text or dropping
control flow. Check migrated source against the original workflow and use
verified V2 expressions where the two dialects serialize differently.
Preserve native one-based loop references, output bindings, typed container
references, variable wrappers and the distinction between absent and empty
parameters on Nothing and Stop. Keep sparse text previews editable without
wrapping them in a native header. Preserve opaque actions and unmatched fields.

Recompiling a saved native comparison could add a numeric coercion when
the variable name looked macro-generated. Respect exact imported rows in
both backends while retaining conversion for newly generated comparisons.
Restore the integer representation of a V2 comparison only when the
complete predicate matches the imported hash, including range bounds.
If a lookup comparison gains a coercion, retry the operand as a native
reference and verify the entire branch before falling back to raw actions.
Keep the dual-dialect verifier and lossless round trips intact.

An unavailable action could terminate the importing process during V2
verification. Treat backend diagnostics as candidate failures so the
original action survives and surrounding source remains editable.
