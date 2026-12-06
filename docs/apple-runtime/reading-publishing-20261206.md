# Instapaper and Tumblr: native reading and publishing actions

This component extends the qualified WordPress lineage (base `3a09efb397e865cd72643db7c1762a9b61b35057`) with three named APIs and fourteen observed native parameter occurrences. It uses the existing compiler, action definitions, text and attachment serializers, schema generator, strict importer, and raw native fallback. It does not introduce a provider client or another runtime.

The observed source is the macOS 27.0 (26A428) bundled action provider. Data-only native construction records the parameter classes, state classes, variable kinds, default metadata, and exact serialized states. These observations do not establish account access, network availability, successful service execution, or support on another Apple platform.

## Named actions

| Cherri API | Native identifier | Parameters in positional order | Native result |
| --- | --- | --- | --- |
| `getInstapaperBookmarks` | `is.workflow.actions.instapaper.get` | `folder?: String`, `count?: Float` | URL collection |
| `addToInstapaper` | `is.workflow.actions.instapaper.add` | `url: String`, `folder?: String` | Input passthrough |
| `postToTumblr` | `is.workflow.actions.tumblr.post` | `content: Variable`, `composeInApp?: Bool`, `blog?: String`, `postType?: String`, `state?: String`, `title?: String`, `source?: String`, `caption?: String`, `tags?: String`, `description?: String` | URL |

Every optional argument has no Cherri default. Omission and explicit `nil` omit its native key; empty text and `false` remain explicit values. Apple's displayed defaults, including bookmark count 5, post type Text, state Post Now, and compose flag false, are metadata and are not silently emitted by Cherri.

Folder, blog, and post type are opaque supplied text or native references. No account, folder, blog, or post type identifiers are fabricated or discovered by the compiler. The only static enumeration introduced is the observed Tumblr state: `Post Now`, `Add to Queue`, `Save as Draft`, and `Post Privately`.

The existing numeric encoder is used for bookmark count. Actual native construction preserved zero, a negative value, and a fractional value; no undocumented minimum, maximum, or integer restriction is added.

## Reference encoding and complete workflows

The two Instapaper folder fields and the three Tumblr fields Blog, PostType, and PostState use the observed `WFTextTokenAttachment` envelope for native references. Ordinary URL and post text continue through the original `WFTextTokenString` serializer. This distinction is limited to five exact action/key pairs.

Tumblr content requires an existing native content reference, and the analyzer checks this before V2 can promote a literal into a new Text action. Its admitted variable kinds come from the actual native variable picker. Ask is not admitted for content. Number, Boolean, and dynamic selector fields retain the narrower kinds from their substitutable native states. No setting or service action is executed during qualification.

A V2 workflow can consume real output references:

```cherri
let folder = text("supplied-folder")
let bookmarks = getInstapaperBookmarks(folder, count: 2)
let saved = addToInstapaper(bookmarks, folder: folder)
let post = postToTumblr(saved, blog: folder, postType: "Link", state: "Save as Draft", title: bookmarks)
getVariable(post)
```

The corresponding Legacy form uses positional arguments and an explicit `nil` for the omitted compose flag:

```cherri
const folder = text("supplied-folder")
const bookmarks = getInstapaperBookmarks(folder, 2)
const saved = addToInstapaper(bookmarks, folder)
const post = postToTumblr(saved, nil, folder, "Link", "Save as Draft", bookmarks)
getVariable(post)
```

The bounded workflow checks bind each attachment to the actual generated producer UUID. They also check the original text attachment ranges, ordinary output names, omission of the compose flag, and whole workflow parity across both dialects and XML/binary imports.

## Platform and exact import boundaries

On the observed Mac, Apple's Tumblr compose parameter changes literal `true` to `false`. The new named API therefore rejects literal `composeInApp: true` under this qualified contract. This is a limitation of the observed Mac authoring path, not a claim that the value is invalid on iOS or every Apple platform. The existing exact native importer preserves historical or platform-specific `true` unchanged. Omitted, false, and observed native Boolean references remain distinct.

The native action metadata contains visibility relationships between post type, compose mode, and title/source/caption/description controls. The compiler retains supplied inactive fields; it does not activate controls or change post type to make a field visible.

Unknown fields, opaque saved picker objects, unsupported carriers, invalid enumeration strings, literal content, and platform-specific compose values retain the existing exact native fallback. The whole parameter dictionary's absence stays different from an explicitly empty dictionary. A new, separately bounded provenance witness allows only \`is.workflow.actions.instapaper.get\` with genuinely absent empty parameters to retain readable \`getInstapaperBookmarks()\` authoring. It requires the exact identifier, a mandatory semantic hash, an explicit true \`InstapaperAbsentParameters\` marker and \`AbsentUUID\`, unique original and compiled empty identities, and an unchanged empty current parameter set. An index alone cannot restore absence. Explicitly empty original dictionaries stay explicit.

Malformed, false, duplicate, mixed, or foreign-identifier witnesses are rejected before generic metadata restoration. Newly authored UUIDs, output names, group metadata, visibility values, and parameters are preserved. The original Trello helper and tests remain byte-identical. The exact importer, raw action handling, general equality rules, and serializers are unchanged.

## Evidence and acceptance scope

The [qualification record](evidence/reading-publishing-20261206/qualification.json), [source manifest](evidence/reading-publishing-20261206/source-manifest.json), and [original archive map](evidence/reading-publishing-20261206/original-file-map.json) bind the exact source, original logs, command receipts, native inputs, and outputs. The archive retains the original bytes, including failures and their causal inputs.

The final accepted family set contains **895 distinct named Go test identities across 17 methods**, including **672 strict whole-workflow cells** covering XML/binary, Legacy/V2, and hybrid/lossless import. This is an incremental accepted set from three recorded cohorts, not a single all-green full run:

| Cohort | Actual outcome | Meaning |
| --- | --- | --- |
| \`candidate-full-02\` | 785 PASS, 3 FAIL | Two V2 no-argument readability leaves and their parent failed; all 632 strict cells passed. |
| \`presence-safety-05\` | 265 PASS | 162 family identities and 103 unchanged Trello regression identities. |
| \`absence-readability-06\` | 19 PASS | Only the original two failing V2 leaves, their 16 strict cells, and their parent were rerun. |

Deduplication uses the complete recorded test identity and latest relevant outcome. There are no unresolved family failures. The **103 Trello regression identities across 6 methods and 40 strict cells** are reported separately and are not added to the family count. The earlier seven missing-API failures and the 101-event seam cohort (88 PASS, 13 FAIL) remain preserved.

The final CLI build, catalog extraction, and generated-schema verification all passed after the import-only provenance extension. The catalog has **591 entries**, with all **588 prior entries unchanged**. The final CLI SHA-256 is \`f004beb7d4ce47a361928e60c17d5f1fc0d9a0c6f936e442139c32749a8ef157\`.

Four forward fixture outputs contain 3, 4, 4, and 6 actions. A data-only Apple constructor/serialize probe accepted **9 actual compiled cases and 37 parameter states**, with all states valid, nonmissing, and equal in the retained typed JSON representation. The complete producer graph contains **7 verified actual UUID edges**. These observations came from forward producer \`76bd42377f62e11fb485155cece7a9376755bdcfae89e27d5cd255153e4abc5d\`, before the subsequent import-only absence witness. The original producer pin in the qualification record is authoritative; no native action was replayed after that import-only change. JSON state comparison does not establish every Foundation numeric subtype.

The first forward controller incorrectly expected one V2 output filename; the original compiler produced two byte-identical aliases. Its failure and both output files remain retained. The continuation reused those successful outputs and compiled only the remaining dynamic/reference fixtures before the one new native probe. No accepted fixture was recompiled to hide that controller failure.

Two initial handwritten discovery token strings had malformed attachment ranges and lost their attachments in native construction. Those inputs and outputs are retained as discovery failures. A separate correction reused the complete, unchanged token field from the previously qualified WordPress compiler output; both corrected native states preserved it. This was an input-shape correction, without a serializer change or an invented successful original result.

The component does not claim provider/account execution, UI acceptance, iOS or Watch qualification, signing, the full CI suite, the original 56 gates or 179 requirements, a shipped Actions Pack integration, or overall product completion. Pinboard and Todoist carried `Discontinued: true` in the inspected metadata and are outside this active-family implementation.
