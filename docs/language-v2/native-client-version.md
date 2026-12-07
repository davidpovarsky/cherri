# Preserving a native client build version

Semantic import preserves a nondefault WFWorkflowClientVersion as explicit string metadata. The original value remains editable alongside the natural action calls and workflow metadata.

Legacy example:

~~~cherri
#define nativeClientVersion "18.0"
#define from watch, search
nothing()
~~~

V2 example:

~~~cherri
shortcut "Native version" {
    nativeClientVersion: "18.0"
    from: [watch, search]
}
nothing()
~~~

nativeClientVersion writes only the native client-version header. It does not select an iOS version, relax action availability, replace the complete workflow header, or restore original values over later natural edits. A value such as "18" remains that exact string; it is not looked up as an OS label. Empty strings and escaped string content remain string metadata.

The existing Legacy version directive and V2 version, minVersion, iosVersion and clientVersion aliases retain their original OS-target behavior. Set those fields when choosing availability bounds. When both ordinary version metadata and nativeClientVersion are authored, their native client-header value follows source order: the last write wins. The target availability still comes from the ordinary version metadata. Migration preserves that ordering.

Legacy requires one double-quoted JSON string literal. V2 requires a string literal. Numbers, booleans, null/none, references, expressions and extra tokens are rejected before native output. Semantic import emits this metadata only when the original native string differs from the current compiler default. Hybrid and lossless header transport remain unchanged.

The focused regression controls use the original full-workflow semantic comparator, including client version, all other semantic headers, and the action graph. They cover cross-mode import, literal quoting, metadata order, natural surface editing, invalid forms and OS-target separation. Source preparation alone is not runtime acceptance.
