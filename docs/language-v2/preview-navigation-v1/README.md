# Preview navigation sidecar v1

The native preview currently begins at compiler-generated function dispatch actions. A separate, explicitly requested navigation sidecar identifies one proven boundary between that generated prefix and the first directly authored function-body action. This lets a consumer choose an initial scroll position while keeping every action visible.

The sidecar never grants parameter or structural editing. The existing preview source-map v1/v2/v3 formats, their integrity calculation, and the edit APIs are unchanged. A call such as `getClipboard()` can have a navigation anchor without acquiring an editable source-map entry.

## Request and response

Use the existing document compile JSON API with all three explicit capabilities:

```json
{
  "source": "function helper() -> Void { getClipboard()\nwait(17) }\nhelper()\n",
  "name": "Navigation Contract",
  "mode": "v2",
  "buildProfile": "debug",
  "signed": false,
  "previewSourceMapVersion": 3,
  "previewNavigationMapVersion": 1,
  "document": {
    "uri": "",
    "documentId": "11111111-2222-4333-8444-555555555555",
    "revision": 7,
    "assetRevision": 2
  }
}
```

Omitting `previewNavigationMapVersion`, or supplying zero, retains the original response. Navigation version 1 requires explicit V2 mode and source-map version 3. Unsupported nonzero versions or modes fail with `PREVIEW_NAVIGATION_MAP_VERSION_INVALID`. Older compiler binaries do not accept the new request field; a consumer must enable it only with a compiler that supports this capability. No C ABI entry point changes.

Successful opted-in responses add `previewNavigationMap`:

| Field | Meaning |
| --- | --- |
| `version` | Integer 1 |
| `name`, `mode`, `buildProfile` | Current compile identity |
| `sourceSHA256`, `plistSHA256` | SHA-256 of the exact source UTF-8 bytes and output plist bytes |
| `actionCount` | Number of actual emitted workflow actions |
| `document` | Optional existing document context, including both revisions |
| `initialAction` | Optional proven first authored function-body action |
| `integritySHA256` | Lowercase SHA-256 of the canonical fields described below |

An opted-in successful compilation can have an envelope with no `initialAction`. This means there is no navigation anchor; consumers must not search later editable entries or infer a generated prefix. Failed compilations never publish the sidecar.

`initialAction` contains `reason: "function-dispatch"`, `actionIndex`, `actionIdentifier`, `callStart`, `callEnd`, `generatedPrefixEnd`, and `function: {name, declarationStart, declarationEnd}`.

Indices address the final plist's zero-based action array. `generatedPrefixEnd` is exclusive and must equal `actionIndex`: actions `[0, generatedPrefixEnd)` form the explicitly observed generated prefix. Source/declaration offsets are UTF-8 byte offsets with exclusive ends, matching the canonical source-map convention. They are not Swift Character or UTF-16 positions. A consumer that receives an otherwise valid boundary zero stays at the top. This producer emits an anchor only for a nonempty proven prefix.

## Proof and conservative exclusions

Before analysis, the lowerer captures the actual program, first local function, first statement, call identities and spans, using the existing V3 function membership capture. After analysis it revalidates ownership, unchanged boundary identities and spans, current source, and unique call membership.

The supported boundary is deliberately narrow: the first statement in the first local function must be a direct ordinary call with no argument or literal arguments. Any import declaration, authored parameter default, complex first statement, binding, argument expression, expanded macro, raw workflow, or ambiguous/copy/repeated call prevents the anchor. It does not fall back to another function or later call.

The lowerer explicitly starts the generated prefix before function dispatch emission and brackets the selected body statement. The canonical backend accepts only the first ordinary append at that boundary. It retains parameter-map identities, identifiers, order and encoded contents for every preceding action. Finalization checks those prefix identities and contents against the final workflow, along with unique target identity, target identifier and exact source spans. Earlier materialized arguments or additional appends invalidate the attempt. The prefix is not inferred from missing editable origins.

The mobile adapter supplies the final display name and document context before calculating the final integrity value. The sidecar remains request-owned and outside the plist.

## Consumer contract

A consumer should use the sidecar only after matching the pending and current document identities and revisions, exact source/plist hashes, mode, profile, name and action count. It must validate version/reason, integrity, integer bounds, UTF-8 source and declaration ranges, containment, exclusive prefix end, and the actual target action identifier. Missing, malformed, stale or unsupported sidecars mean no initial reveal.

This information is an initial navigation hint. It must not enter scalar/structural edit authorization, remove generated actions, change selection, or cause a second jump on document reopen. Native acceptance and once-per-document behavior belong to the consumer and are not claimed by the Go qualification here.

Integrity detects mutation and binds fields together. It does **not authenticate a C caller** and is not a secret, signature or permission grant.

## Cross-language integrity codec

Avoid JSON encoder escaping or key-order differences. Begin with exact UTF-8 bytes `CherriPreviewNavigation/v1\n`. Every following field is encoded as:

```text
decimal-UTF8-byte-length:raw-UTF8-value
```

There are no extra delimiters. Numeric field values use ordinary base-10 ASCII without leading zeroes. Presence markers are framed values `0` or `1`, not single unframed bytes.

Field order:

1. version, name, mode, buildProfile, sourceSHA256, plistSHA256, actionCount.
2. Document presence. If present: uri, documentId, revision, assetRevision.
3. Initial-action presence. If present: reason, actionIndex, actionIdentifier, callStart, callEnd, generatedPrefixEnd, function.name, function.declarationStart, function.declarationEnd.

Hash the complete sequence with SHA-256 and encode lowercase hexadecimal. `integritySHA256` itself is excluded. Strings are not normalized; Hebrew, combining characters, emoji and CRLF retain their original bytes.

`integrity-vectors.json` contains three independently encoded codec vectors, including Base64 of the exact canonical byte sequence. They cover Unicode/CRLF, optional document with revisions, an anchor, document without anchor, and neither optional. These are codec fixtures, not claims that their synthetic spans describe a compiled workflow.

`compiler-vectors.json` contains selected fields from three actual public-API responses plus their exact synthetic source: no-argument function first action, Unicode/CRLF function first action, and top-level no-anchor. Full raw responses are retained in the qualification archive. The no-argument examples have action index 21 out of 32 actions; the ordinary top-level case has no anchor.

## Qualification on 2026-12-14

Base: `e2b68120db7b71107535c3c892b327f0ba3d7134`, Go 1.27.5 linux/amd64, offline module cache, GOMAXPROCS=2, GOMEMLIMIT=2GiB.

The new public-API test first ran against the base before production edits. Ten valid cases failed because the JSON decoder rejected the new request capability. One additional newly written macro fixture used an invalid Text argument where Bool was required; that failure is retained separately and is not counted as a feature RED. Only that new fixture was corrected to `debugClearLogs()`.

After implementation, job `job_272eb25218b9` ran:

```sh
go test -p=2 -count=1 -json -run '^(TestPreviewNavigation|TestNextFunctionPreview|TestNextNestedPreview)' .
go test -p=2 -count=1 -json -run '^(TestPreviewNavigation|TestNextFunctionPreview)' ./internal/language/lower
```

The first command passed 107 named test identities (15 parent methods); the second passed 37 (3 parent methods). These counts include parent and subtest events, not independent assertions. Across both commands, 37 named identities are new and 107 are existing function/nested-origin tests. There were zero failures/skips, and no existing test source was changed.

Controls cover changed prefix contents/order/identity, inserted actions, repeated prefix/target identities, moved/renamed targets, raw workflow, unfinished observations, foreign documents, offsets inside a Unicode sequence, changed/copy/repeated AST boundaries, imports, defaults, unsupported first statements and failed compilation. Public API checks compare the complete opted-in response minus the sidecar to the corresponding original response, and reject scalar edits for the no-argument navigation-only target.

Ten full no-opt-in response files captured on the pre-change base are byte-identical to the corresponding candidate responses. The invalid macro baseline was excluded. Existing old-version compatibility tests also passed. Source hashes were unchanged during both green commands; observed peak RSS was 1,975,496 KiB.

`qualification.json` records exact source hashes, result counts, logs, baseline comparisons and the archive digest. `originals.tar.gz` contains all retained RED/GREEN logs, receipts and full response files; `originals-manifest.json` identifies every member.

This is scoped compiler qualification. It does not claim native UI acceptance, signing, TestFlight, full 56/179 gates, or that unsupported navigation forms have become supported. PR113 remains frozen at the original base while this feature is delivered on a successor branch.
