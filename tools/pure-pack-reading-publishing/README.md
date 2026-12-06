# Original-Pure Instapaper and Tumblr workflows

This opt-in component supplies three native actions through the unchanged Original
Cherri action-declaration language. It covers the fourteen parameter occurrences
in the retained Apple contract from [Cherri PR48](https://github.com/davidpovarsky/cherri/pull/48),
source `a466b1cdfce679a9e87d050623ea0a05dd0b293f`. The standalone wire guard is
required before a compiled artifact is published or used.

The original Pure source `bcc0095754e2cc0baaeb4d93dae172b8153b4716` and its
112 tracked files are unchanged. Qualification uses the already qualified
macOS arm64 binary with SHA256
`cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046`.
The shared source, installed services, assembled Pack, consumer and component
locks are unchanged. Integration into those products remains a separate task.

## APIs and native fields

| Original Pure profile | Picker arguments |
| --- | --- |
| `pureGetInstapaperBookmarks` | optional text folder, optional number count |
| `pureGetInstapaperBookmarksReference` | optional folder attachment, optional number count |
| `pureAddToInstapaper` | required URL text/token string, optional text folder |
| `pureAddToInstapaperReference` | required URL text/token string, optional folder attachment |
| `purePostToTumblr` | literal blog, literal type, literal state |
| `purePostToTumblrBlogReference` | blog attachment, literal type, literal state |
| `purePostToTumblrTypeReference` | literal blog, type attachment, literal state |
| `purePostToTumblrBlogTypeReference` | blog attachment, type attachment, literal state |
| `purePostToTumblrStateReference` | literal blog, literal type, state attachment |
| `purePostToTumblrBlogStateReference` | blog attachment, literal type, state attachment |
| `purePostToTumblrTypeStateReference` | literal blog, type attachment, state attachment |
| `purePostToTumblrReferences` | blog attachment, type attachment, state attachment |

These twelve authoring profiles emit exactly **three native action identifiers**.
They are necessary because the original `text` argument serializer emits a token
string for a variable, while native selector parameters require a direct
`WFTextTokenAttachment`. The Reference profiles use the original `variable`
serializer for that position. Choose a profile for each supplied picker; omitted
arguments can remain `nil` in either profile.

| Native identifier | Native fields |
| --- | --- |
| `is.workflow.actions.instapaper.get` | `WFInstapaperFolder`, `WFBookmarkCount` |
| `is.workflow.actions.instapaper.add` | `WFInputURL`, `WFInstapaperFolder` |
| `is.workflow.actions.tumblr.post` | `WFInput`, `WFComposeInApp`, `WFBlogName`, `WFPostType`, `WFPostState`, `WFPostTitle`, `WFPostSource`, `WFPostCaption`, `WFPostTags`, `WFPostDescription` |

All Tumblr profiles keep the same argument order:
`content, composeInApp?, blog?, postType?, state?, title?, source?, caption?, tags?, description?`.
Content requires a named output reference. The other textual fields accept
literal text or the original token-string encoding. Folder, blog and post type
are opaque supplied selections; this component does not discover an account,
folder ID, blog ID or a new set of provider choices.

Literal state accepts the four observed values: `Post Now`, `Add to Queue`,
`Save as Draft`, and `Post Privately`. A state-reference profile preserves the
reference without pretending to prove its runtime value.

## Authoring and verification

```cherri
#include 'path/to/tools/pure-pack-reading-publishing/reading_publishing.cherri'

const folder = "a supplied synthetic folder"
const content = "תוכן לדוגמה"
const blog = "a supplied synthetic blog"
const state = "Save as Draft"
const bookmarks = pureGetInstapaperBookmarksReference(folder, 1.5)
const saved = pureAddToInstapaperReference("https://example.invalid/story", folder)
const post = purePostToTumblrBlogStateReference(
    content, false, blog, "Text", state,
    "כותרת", nil, nil, "example", nil
)
```

The example authors provider actions; qualification only compiles synthetic
sources. Running such a workflow would be a separate provider operation.

```bash
/path/to/qualified/original/cherri example.cherri --no-ansi --skip-sign
python3 tools/pure-pack-reading-publishing/verify_reading_publishing.py example_unsigned.shortcut
```

The guard reads the input once, bounds it to 16 MiB, checks every action/parameter
container and every declared UUID, and validates this component's complete
parameter maps. It does not serialize, normalize or rewrite the artifact.
Other actions are reported by their original indices as unverified.

Every supported reference must be an earlier, uniquely identified, named
`ActionOutput`; its output name must agree with the actual producer. Globals,
mutable-variable references, aggrandizements, forward references, malformed
attachments and unrecognized carrier envelopes fail closed. Ordinary token
strings retain exact UTF-16 placeholder ranges, including Hebrew, emoji and
repeated references. Runtime content subtypes are not proven.

`nil` omits a field. Empty text, `false`, integer zero, negative counts and
finite fractional counts retain their own types and values. No count default
of 5, post-type default of Text, or state default of Post Now is injected.
The guard accepts only original signed-64-bit integer and finite-double count
values, excluding Boolean-as-number coercion. It preserves inactive text fields.

### Observed compose-in-app boundary

The retained macOS constructor evidence normalized literal
`WFComposeInApp=true` to false. This standalone lossless profile therefore
rejects that literal. Omission, literal false and a well-formed named reference
are supported as wire shapes. A dynamic reference does not establish a runtime
Boolean result or iOS behavior. This is a qualified macOS boundary, not a claim
that iOS can never support compose-in-app.

## Actual qualification

The first real original-Pure baseline produced three missing-action errors.
The candidate batch then executed seventeen selected compiler cases with every
expected exit, yielding four supported full workflows and eight retained
unsupported-output fixtures; five further candidate cases were compiler
refusals. All twenty original compiler invocations used the same unchanged
binary. There were no builds, signatures, native constructors, UI launches,
account operations or provider executions in this component qualification.

The supported original graphs contain 7, 19, 12 and 3 actions, respectively,
including 29 component actions and 97 actual links to earlier named producers.
Tests compare the entire graphs, exact scalar types, optional parameter absence,
unrelated producer actions, headers and native carrier shapes.

The artifact cohort originally ran 25 methods: 24 passed and one failed because
the test expected the substring `not defined`, while the original diagnostic
says `Error: Undefined action '<exact API>()' (1:1)`. The corrected test requires
that exact API-specific diagnostic. Only that method ran again and passed;
the earlier failure and both source versions remain retained. The accepted
union is **25 distinct methods (24 + 1)**, not a new all-green 25-method run.
Four separate CLI cases returned 0, 0, 1, 1 without changing their inputs.

Run the bounded producer and artifact checks using fresh owned output paths:

```bash
python3 tools/pure-pack-reading-publishing/run_original_pure.py \
  --producer /path/to/qualified/original-producer --output /owned/new-baseline --phase baseline
python3 tools/pure-pack-reading-publishing/run_original_pure.py \
  --producer /path/to/qualified/original-producer --output /owned/new-candidate --phase candidate
python3 tools/pure-pack-reading-publishing/test_reading_publishing.py \
  --baseline /owned/new-baseline --artifacts /owned/new-candidate --report /owned/new-tests.json
```

The producer requires the original build receipt, source hash map and binary
hash. It retains every original stream and artifact, confirms sources before
and after, uses a bounded read-only live-process census and refuses a known
competing producer. Unreadable PID paths are reported as unknown; the census
does not replace the project ownership lease.

The native parameter contract and the existing PR48 constructor observations
are reused source evidence. They are not new native observations of these
Pure outputs. No signing, runtime, physical-device, assembly or overall product
acceptance is claimed. See `provenance.json`, `qualification.json` and the
retained original evidence for exact pins and limits.
