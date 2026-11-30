# Cache presence and recursive shapes

Status: implementation draft, not executed or accepted. The starting source is
`0cb0522870afac40b22daf00ad618a8e7dd66638`. No Go, native, signing, import,
persistence, or final acceptance pass is claimed by this document.

## Value and presence

The cache lifecycle keeps the original lazy body callback, native input capture,
local/global namespace, privacy opt-in, TTL-zero bypass, and post-body expiration.
The v1 scalar/Date envelope and v2 structural envelope retain their versions and
seven fields. Existing admitted source types retain their prior namespace and
recursive identity.

An Optional result enters the shared structural codec as the existing
source-owned value cell. Its `has_value` Text flag is independent of the payload.
The archive represents absence as `p:0` and presence as `p:1:` followed by one
canonical Base64 child node. The recursive type remains part of the namespace
and node identity, even for absent values. A present false, zero, empty Text,
empty List, empty Map, or JsonNull never becomes an absent value through Count,
truthiness, Text conversion, or a failed dictionary lookup.

Reading validates the complete cell header/key set, marker, semantic kind,
presence flag and payload layout before publishing a cache hit. A None cell has
three fields and no payload. A present null cell also has three fields, with
`kind:null` and `has_value:1`; other present cells have the explicit fourth
`value` field. Malformed cells skip persistence or cause a cache miss. Native
conversion/storage errors retain their original native failure behavior.

V2 consumes the hit through the existing value-cell decoder and records the
returned presence producer for language Optional consumers. A later None
predicate must reference that producer rather than a payload or native Count.
The body consumes this presence even if the cache result is unused. Demand is
bound to the original call's resolved module scope: an imported function named
`cache` does not shadow an unrelated built-in call, and a root declaration does
not shadow a built-in used inside another module.

## Recursive layouts and frontend boundaries

V2 adds typed `Optional<T>` and recursive combinations of List, Map with Text
keys, and Text/Number/Bool/JsonNull leaves. List-in-List native edges use existing
private cells; Dictionary inline arrays retain their inline layout. The layout
is source authority, not inferred from marker-looking user keys. Recursive
reconstruction is re-encoded and checked before a hit for the new cell/inline
layouts. Unsupported runtime keys or leaf values preserve the body result and
skip the persistent write.

Examples include typed None, `List<Optional<Bool>>`,
`Map<Text,Optional<List<Number>>>`, `List<List<JsonNull>>`,
`List<List<Map<Text,Number>>>`, and `Map<Text,List<List<Number>>>`.
Empty and singleton List cell payloads retain explicit array storage through
the shared typed-cell constructor. Dynamic scalar/Map cell fields retain their
native field kind rather than being serialized as Text references.

Legacy uses the same cache backend for newly admitted homogeneous literal
containers whose leaves can be proved from original immutable parsed values.
Empty literal children may inherit a consistent sibling's type. Mutable or
native array/dictionary producers, an entirely unknown empty container, and
native List-in-List cell layouts do not acquire authority from coarse Legacy
token types. Legacy has no recursive Optional annotation; this change does not
invent one, reinterpret nil as present null, or reparse its source through V2.

File and opaque native provenance, Date collection/Optional leaves, arbitrary
JsonValue, Record and untagged unions remain unsupported. An untyped None has no
recursive payload type; use an explicit Optional annotation for persistent
absence. Native signed Apple/iPad round-trip evidence remains a separate gate.

## Controls and unchanged obligations

All existing cache test parents and cases remain. Cases that formerly documented
an unsupported shape now retain their source and identity with positive graph
and native-wire checks for that implemented shape. Invalid field/layout/cycle,
unsupported native/unknown leaf, and unproved Legacy source cases remain or are
added explicitly. New tests cover independent Optional result-presence edges,
payload-as-presence corruption, captured mutable input snapshots, empty values,
recursive cells, zero TTL, scope/namespace separation and marker-looking Maps.

The new graph model reuses the existing bounded native-action interpreter
unchanged. It consumes the actual retained compiler graphs, checks independently
authored archives and typed values, and forces stored presence to disagree with
the body's source value on a hit. It also requires rejection of causal changes
to body presence, required cell fields and lazy-hit polarity. The modeled
singleton/empty collapse, Boolean category aliases and number formatting modes
remain explicit. Passing this model still does not establish Apple behavior.
Both captured-snapshot graphs participate in that same model, including the
zero-TTL graph. They must preserve a false/present snapshot across an in-body
None write and a later true write, and produce the authored final observation.
Causal faults redirect only snapshot consumers to a late read while retaining
valid native carriers and the actual source writes; the semantic result must
reject those faults. Module-name regressions compile through the actual
workspace resolver in both build profiles.

The existing complete cache families and shared Optional/tagged transport tests
must execute against the actual committed candidate before component acceptance.
The original macro, signed persistence, native provenance and 179 requirements
remain unchanged; compiler graph controls cannot substitute for runtime proof.
