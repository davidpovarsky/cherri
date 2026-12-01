# Language and macro boundaries

Use the compiler and documentation commits in `compatibility-manifest.json`.
Run `doctor.sh` before using a cached toolchain. A development source change
needs a fresh coherent compiler/docs/Skill tuple before installation; matching
capabilities alone do not authenticate that tuple.

## Typed values

V2 local nested Lists, Maps, Optional values and JSON null retain their declared
shape through supported source-owned storage and consumers. Mutable loop
sequences support branches, repeated and zero-iteration paths, immutable
snapshots, exact-type assignments and append. An explicit annotation or an
agreeing concrete source can provide an empty List's element type. Conflicting
types, unrelated unknown values and unsupported representation boundaries must
still be diagnosed.

`none` is absence. `false`, zero, empty text, empty List/Map and JSON
`null` are distinct values. A private carrier used to preserve those distinctions
is not a general native object, a raw plist null or a serializable public API.
Use compiler-approved accessors; never manually construct or decode its private
marker fields. Preserve native import/export structures instead of substituting
these carriers for arbitrary user Dictionaries.

## Scoped macros

| Macro | Implemented authoring contract | Boundary to retain |
| --- | --- | --- |
| `require` | Without a `type` or `nonEmpty` guard, an actual Bool is tested once; false alerts and stops, and success forwards the same value. Typed presence guards remain separate. Both profiles keep the semantic guard. | Do not infer truthiness from Number, Text, Optional or AnyContent. `require(false)` is a false condition; `require(false, nonEmpty: true)` checks presence. Native failure/dialog/cancel behavior needs actual runtime evidence. |
| `measure` | Shared Legacy/V2 value-or-Void body executes once in source order. Debug adds timers; Release preserves body effects. A Void body has no fabricated result and cannot be consumed as a value. | A native stop can prevent timer completion. This is not try/finally or a cancellation handler. |
| `cache` | A literal key and finite nonnegative TTL retain the existing scalar/Date and structural archives. A hit skips the body; a miss runs it once. V2 supports source-proven recursive List/Map/Optional and JsonNull shapes with Text/Number/Bool/JsonNull leaves. Presence is independent of false, zero and empty values; declared contracts and captured aliases retain their identity. Legacy supports homogeneous immutable literal containers and authenticated `paginateSelect` results. TTL zero bypasses storage and clocks. | Requires version-27 Stored Content actions. File, Date collection/Optional leaves, untyped None, Record, untagged unions and unknown native values remain unsupported. Coarse Legacy container types and marker-looking Maps do not grant a private codec. Missing-key, persistence, expiry, native parser/storage errors and atomic concurrency require their separate contracts and Apple evidence. Sensitive values need explicit author marking and opt-in. |
| `paginate` | Bounded GET supports URL/cursor/page/offset markers, request headers, item/page caps, origin/cycle guards and an immutable page/Void callback. Literal `itemKey` selects a required Dictionary field; `itemType` selects dictionary/text/number/bool items with a corresponding typed List. Native references remain after singleton/category guards. The callback runs after item validation and before next-marker processing. Zero budgets execute no request or callback. | This page callback remains Void. Number/Bool modes stop before GET when native witnesses are indistinguishable. Its native field-selection route does not promise absent/empty or standalone nested-List preservation. Link/response status/headers, redirect/recovery policy, transport timeout and native acceptance remain separate. |
| `paginateSelect` | A required Legacy/V2 item selector produces one typed logical result per admitted item, including None, false, zero, empty Text and supported nested Lists. It shares the original traversal limits and four modes. Source-owned cells retain presence and recursive layout through supported List consumers and cache boundaries. Zero budgets execute no request or selector. | Every normal path must yield a compatible value. Enclosing return and break/continue that escape the selector are rejected; authored nested loops retain their own control flow. The item parameter cannot escape or mutate. An annotation cannot resolve ambiguous native/cell layouts. Arbitrary native/File conversion, generic error recovery and signed Apple execution need separate proof. |
| `retry` | The planned general retry contract remains unqualified. | Do not advertise generic error catching or status/cancel recovery by wrapping an arbitrary native action. Use an explicitly supported, tested workflow for the actual operation. |

`debugLog`/`debugLabel` preview modes retain their dedicated native evidence
and object-preservation rules in [debug logging](debug-logging.md).

### Local debug export

`debugExport` preserves the original native log. With `redactSensitive:true`
and `redactKeys` omitted or empty, all payloads remain redacted. A nonempty
literal `redactKeys` explicitly enables selective Dictionary diagnostics:
protected fields are checked before their values are read, other Text field
values remain redacted, and non-Dictionary top-level payloads remain redacted.
With `redactSensitive:false`, Text, native Number display text, ISO 8601 Date
presentations and bounded Dictionary field diagnostics are enabled; nonempty
`redactKeys` still filters protected fields.

Dictionary output is explicitly nonlossless diagnostic data. Unsupported native
or nested values, multiple-item fields and absence/null/empty ambiguity have
explicit statuses. Source Bool, List and null distinctions are not reconstructed.
Field names and unprotected values in explicit unredacted mode may contain
sensitive content; selective filtering does not detect every secret.

Labels and item Creation Date metadata remain separately opt-in. Labels stay
redacted with `redactSensitive:true`. Creation Date is item metadata, not the log
execution timestamp; absent, ambiguous and unsupported metadata remain observable.
No upload, share, save-to-provider or sync action is implicit. Generated JSON,
a filename or a declared File return type does not prove a returned native File,
exact File bytes or successful native date extraction.

## Verification and delivery

1. Use `check --json`, compile unsigned, and inspect the relevant native action
   structure when exact value/identity preservation matters.
2. For an imported edit, retain the original plist and apply the exact allowed
   delta policy through the signing wrapper. Keep all unknown native fields.
3. Record actual signing, import and execution separately. An `AEA1` prefix or a
   valid plist does not prove the final workflow ran successfully.
4. Keep Pure Original on its pinned upstream engine. Pack actions are an
   explicit opt-in route; do not silently enable Pack for a Pure request.
