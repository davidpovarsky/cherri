# Actions provider authoring

The Skill packages the same `tools/actions-app` implementation and reviewed
metadata used by the repository. It works from an unpacked source or runtime
package without a compiler checkout. Search and reference generation need
Python 3; compilation also uses the Skill's validated Cherri installation.

- [Search before selecting](#search-before-selecting)
- [Activate the intended target](#activate-the-intended-target)
- [Select a named call and compile](#select-a-named-call-and-compile)
- [Inspect and supply observed parameters](#inspect-and-supply-observed-parameters)
- [Hand off to the native iOS editor](#hand-off-to-the-native-ios-editor)

## Search before selecting

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" search --query 'Is Online'
sh "$SKILL_DIR/scripts/actions-app.sh" reference --query 'Location'
```

The first command returns JSON; the second renders a Markdown reference from
the same catalog. Both work without provider activation. Discovery includes
entries whose native descriptor or parameter encoding is unknown. Those rows
have `canInsert: false` and no insertion snippet; do not infer a call from a
Swift intent identifier. The catalog reports its source digests and counts.

The compiler's `catalog.sh` and action search remain the source of truth for
built-in actions. The separate Actions catalog does not change their inventory.

## Activate the intended target

Obtain a current inventory through the target device's authorized inventory
process. The shared producer supports Mac code-signature and Info.plist capture;
an iOS inventory must come from the actual iOS device. OpenMinis and the Skill
do not create or infer that inventory.

The current shared adapter requires explicit opt-in, Actions 4.0.1 with the
reviewed bundle/team identities, the intended platform and numeric OS version,
an observed Info.plist digest and an inventory no older than one hour. A Mac
record cannot activate iOS. Refresh expired evidence; do not edit its timestamp
to make it current. Keep the inventory outside the distributable Skill package.

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" search --eligible-only \
  --enable-actions-app --provider-state /private/path/actions-provider.json \
  --platform macos
```

This returns only currently eligible rows. Availability and authoring status
come from the shared producer, including platform exclusions and missing
parameter-wire evidence. A successful metadata search does not prove native
execution or a compatible installed provider beyond the supplied inventory.

## Select a named call and compile

Use an exact `cherriName` or Shortcut action identifier from the search result:

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" snippet appActionsIsOnline \
  --mode v2 --enable-actions-app \
  --provider-state /private/path/actions-provider.json --platform macos
```

The JSON result contains `insertionSnippet`, the corresponding declarations,
and `standaloneSource` for a complete one-call source. All three come from the
same reviewed authoring definition. Inserting the named call alone does not add
a built-in action to Cherri or the native editor.

For a larger source, write the returned call alongside normal Cherri code, then
use this wrapper to supply the provider declarations and validate the compiled
descriptors:

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" compile source.cherri \
  --output output.shortcut --mode v2 --enable-actions-app \
  --provider-state /private/path/actions-provider.json --platform macos
```

The wrapper resolves the same validated compiler as `build.sh` and calls the
existing Actions compile adapter. It prepends the shared declarations, compiles
unsigned, and checks each emitted Actions descriptor against its original.
Do not also paste generated declarations into a source compiled by this route.

Alternatively, save `standaloneSource` exactly and compile it with ordinary
`build.sh --unsigned`; that source already contains its declarations. Select
`--mode legacy` explicitly when Legacy is required. The Actions wrapper defaults
to V2, matching the Skill's normal authoring workflow.

Compilation does not sign, import or run the Shortcut. Preserve the normal
explicit signing and target-device validation steps before claiming runtime
success.

## Compile observed parameter profiles

Use `--enable-observed-parameters` explicitly when a requested call needs one
of the four observed parameter profiles. Keep `--enable-actions-app`, the real
current target inventory and the selected platform on the same command:

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" search --query 'Color' \
  --enable-actions-app --enable-observed-parameters \
  --provider-state /private/path/actions-provider.json --platform macos
```

Read `observedParameterProfile` and `unobservedParameters` in the result. With
valid activation, `canCompileWithParameters` identifies the supported profiles.
`canInsert` remains false for these calls: a blank snippet cannot supply the
required producer references.

| Call | Required values | Supported representation |
| --- | --- | --- |
| `appActionsColor` | `color` | Text containing one ActionOutput token |
| `appActionsCreateColorImage` | `color`, `width`, `height` | One ActionOutput text token and two positive decimal strings |
| `appActionsPickColor` | `initialColor` | Direct ActionOutput attachment |
| `appActionsSortList` | `list`, `sortType` | Direct ActionOutput attachment and an exact native metadata enum case; `natural` is the observed Shortcut value |

Supply every listed argument. Create the referenced values earlier in the
source and give their producers explicit names. For V2, use `f"{name}"` for an
interpolated text token and the named value itself for a direct attachment.
Use the documented Legacy interpolation when selecting `--mode legacy`.
Literal color encodings, inferred display labels, missing or future producer
identities, opacity options and other unobserved parameters are unsupported.
Keep dimensions as positive decimal strings; do not assume an unobserved
numeric encoding or default sort order.

Compile the authored source through the shared adapter:

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" compile source.cherri \
  --output output.shortcut --mode v2 --enable-actions-app \
  --enable-observed-parameters \
  --provider-state /private/path/actions-provider.json --platform macos
```

This route supplies the declarations and checks the emitted descriptor,
parameter keys, token ranges, references and value types before replacing the
unsigned destination. Do not paste a second copy of its declarations into the
input. A failed check preserves the previous output and authored source.
The extra option does not enable these calls in the native iOS palette or
change its existing descriptor-only declarations. Complete the ordinary
signing, import and target-device execution checks separately; observed wire
compatibility does not establish a provider runtime result.

## Inspect and supply observed parameters

Read complete original parameter metadata for an exact intent before authoring:

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" describe SortListIntent
```

Use `parameterDetails` to distinguish metadata optionality and defaults from
the narrower `observedWireProfile`. Preserve tagged metadata defaults; never
copy them into Shortcut values or invent enum cases. `enumMetadata` provides the
original container-bound enum definition and source hash. Use `acceptedEnumValues`
for supported authoring literals, preserving the exact case identifier rather
than a display title. `observedWireProfile.values` and `observedValues` still name
only values seen in an original Shortcut; additional `metadataEnum` cases are
metadata evidence and do not prove runtime execution. Discovery-only identifiers
remain unavailable for authoring.

Request a parameterized fragment with explicit activation and exact arguments:

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" snippet appActionsCreateColorImage \
  --arguments-json '{"color":{"reference":"seed"},"width":"32","height":"24"}' \
  --mode v2 --enable-actions-app --enable-observed-parameters \
  --provider-state /private/path/actions-provider.json --platform macos
```

Use only the supported `observedParameterProfile` returned by the shared catalog.
Reference objects name existing source bindings; do not generate UUIDs or raw
plist. Insert `sourceFragment` after its `requiredBindings` have been defined.
For a fragment with references, `standaloneSource` is null and
`sourceBindingsVerified` is false: the producer identities must still be verified
by compilation. A profile containing only scalar literals or supported system globals can return a complete
`standaloneSource`; that is still uncompiled. Keep every
observed argument explicit even when the metadata calls it optional.

Compile the combined source through `actions-app.sh compile` with
`--enable-observed-parameters` and the same provider, platform and mode flags.
Do not paste the returned declarations when using this route. The adapter
adds its original definitions and validates the actual compiler output,
including each producer reference. A successful snippet is not compilation
or native execution. These profiles do not enable blank native palette insertion.

### Public native examples

The shared catalog also exposes `appActionsRandomEmoji()` and the bounded
`appActionsUseSystemFontInRichText(rich)` profile. Their exact action
identifiers and descriptors come from the author's original public iCloud
examples, joined to the same 4.0.1 metadata. Use `describe RandomEmojiIntent`
or `describe UseSystemFontInRichTextIntent` to inspect their source provenance.

For rich text, define a real earlier producer such as
`let rich = getRichTextFromMarkdown("**Example**")` and request the fragment
with `--arguments-json '{"richText":{"reference":"rich"}}'` plus
`--enable-observed-parameters`. The existing attachment profile verifies
the compiled producer reference. The snippet API requires a named reference
object rather than a JSON text literal. It does not insert a font default or
make this parameterized call eligible for blank palette insertion. Provider activation and version checks still apply.
The historical public workflows do not establish the Actions version at creation;
compilation and lossless import are separate from native execution.

### Public issue image and notification parameters

Three additional profiles reuse the same original provider source and guard:
`appActionsGetImageLocation(image)`,
`appActionsGetDominantColorsOfImage(image, count)` and
`appActionsShowNotification(title, subtitle, body, isTimeSensitive)`.

Request image arguments as existing source references:
`{"image":{"reference":"image"},"count":"3"}`.
The color count is a decimal string, not a JSON number. Do not add white/black
exclusion defaults. Notification arguments are three literal strings and one
actual JSON Boolean, for example
`{"title":"Title","subtitle":"Subtitle","body":"Body","isTimeSensitive":false}`.
All four are required; timing, Duration, attachment and other unobserved fields
remain unsupported. Request these through the same `snippet` command with
both opt-in flags and a valid inventory.

Preserve text exactly. V2 is required for a literal combining braces with CR or
a terminal backslash, which Legacy cannot represent through the existing
literal syntax; the consumer refuses that combination. Strings with invalid
Plist characters or isolated UTF-16 surrogates are also refused.

The public originals come from provider issue reports 304, 214 and 330. They
prove observed shapes, not the provider's version at creation or native
execution. Their optional installation flag is absent, while the original99
authoring descriptors retain their existing flag. Keep both sources unchanged;
lossless import and newly authored output have their respective original
descriptor authorities. Compiling the notification profile does not send it.


### Public date system references

The same producer exposes `appActionsApplyCaptureDate` and
`appActionsSetImageCaptureDate` through the explicit parameter flag. The supported
arguments are respectively
`{"images":{"system":"ShortcutInput"},"setModificationDate":1}` and
`{"captureDate":{"system":"CurrentDate"},"images":{"system":"ShortcutInput"}}`.

Pass the exact system objects to `snippet` with `--enable-observed-parameters`,
the provider activation flags and the intended mode. These use the original
compiler's ShortcutInput and CurrentDate globals, so they require no named
source producer and can return `standaloneSource`. Supply the intended Shortcut
input when running it; snippet generation does not supply images or evaluate
the current date.

The modification flag is observed as integer `1`; JSON Boolean, real, string,
`0` and other values are rejected. Keep its separate Boolean metadata and
tagged zero default unchanged. Only bare CurrentDate is supported: formatted
date tokens, alternate references and implicit defaults remain unavailable.
These two shapes come from the original Apple export linked in provider issue
316. The provider version at creation and native execution remain unverified.
The original99 SetImageCaptureDate descriptor retains its installation flag;
the source-native descriptor is preserved separately without that flag.

### Explicit Color Image variant

The shared action retains its original three-argument profile by default. For the
separately observed repeat-item/attachment/opacity shape, pass
`--parameter-variant com.sindresorhus.Actions.CreateColorImageIntent=repeat-item-dimensions`
to `search`, `describe`, `snippet` or `compile`, together with
the existing parameter opt-in. The same selector must accompany compilation;
it selects one profile for that native identity throughout the compilation.

Use arguments
`{"color":{"system":"RepeatItem3"},"width":{"reference":"dimension"},"height":{"reference":"dimension"},"opacity":1.0}`.
The real `1.0` is required. Integer, Boolean, string, other opacity values
and implicit metadata defaults are refused. Define the named dimension producer
earlier in the source and place the call inside the exact nested count/count/each
loop context reported by `requiredRepeatContext`. The fragment is not
standalone and cannot verify those bindings until the original compiler and
provider guard inspect the result. No loop scaffolding or native UUIDs are invented.

The existing source observation comes from issue214's original Apple export,
action20; the version of Actions at creation is unknown. The prior sixteen
observations and all original metadata are unchanged. Provider activation,
original descriptor authority and unavailable native runtime acceptance remain
separate. Blank native palette insertion is not enabled by this variant.

## Hand off to the native iOS editor

The native palette consumes a resource generated from this same shared producer.
Select **Options → Language → V2** or **Legacy** to match the source being handed
off. V2 is the editor default. Changing the selection does not translate source;
Automatic compilation mode cannot activate Actions.

In the action palette, choose **Import iOS Inventory**, then **Enable Actions for
This Document** and confirm **Enable and Add Declarations**. Supply a real,
current inventory for the target iOS device; importing the file does not probe
installation. The existing document must compile successfully in the selected
mode before activation can add declarations. That unsigned compilation uses the
document's project context and returns source-bound callable names for collision
checking. Missing or mismatched metadata, source errors and stale requests leave
the document unchanged.

Activation adds a visible leading declaration block. Keep it intact and put the
caret after it when inserting an eligible call. Discovery-only, unsupported
parameterized and platform-ineligible rows remain unavailable for insertion.
Do not pass a document that already contains these declarations to the Actions
compile wrapper, which adds declarations itself. Use ordinary
`build.sh --unsigned` with the matching mode for a complete source that already
contains its declarations.

The native **Format Source** command supports explicit V2. It preserves the
exact managed block and formats only the authored body. Legacy and Automatic
formatting requests are refused without changing the text; this is not a
Legacy-to-V2 migration command. Disabling Actions, changing mode or allowing the
inventory to expire preserves visible source, but a document containing a
managed block cannot use it again until activation and the block are valid.
The existing contextual language-service APIs remain V2-oriented; Legacy
compilation and provider activation do not imply complete Legacy editor-service
support. Source integration and metadata validation do not establish a new
native run, installed provider or released app version.

### Apply Capture Date with a named image output

When `describe` exposes the observed `image-output` variant for the existing
ApplyCaptureDate intent, choose its exact native ID with `--parameter-variant`
and keep observed-parameter opt-in and the normal provider activation gates.
Supply the image as `{"reference":"renamedImage"}` and the observed JSON integer
`1`; use the returned declarations and fragment through the original compiler.
The document must define the earlier named output, and the compiler-output
guard verifies its actual identity and order. A snippet alone does not verify
that binding. Leaving the selector unset preserves the prior ShortcutInput
profile. Do not coerce Boolean/default metadata into a wire value or select the
unverified formatted CurrentDate shape. This is a source-bound provider shape,
not native execution or installation evidence.

### Select a profile for one emitted occurrence

The authoritative adapter `actions_app.py compile` supports
`--parameter-variant-at NATIVE_ID@N=VARIANT`. It counts the canonical positive
ordinal only among that exact native action ID in the emitted workflow, not
among all actions or runtime loop iterations. For Apply Capture Date, choosing
`com.sindresorhus.Actions.ApplyCaptureDateIntent@2=image-output` keeps the first
call's ShortcutInput profile and validates an earlier named image output on its
second call. Both calls still require the observed integer `1`.

Use only an observed variant whose complete original declarations are identical
to the default in both dialects. The adapter checks this before invoking the
compiler. The Color Image variant has a different signature and cannot be used
as an occurrence override. Duplicate slots, global/occurrence conflicts for the
same ID and slots absent from the emitted workflow are refused without replacing
an existing output. After editing source, recheck the explicit ordinal.

The shared consumer's `compile` command and `scripts/actions-app.sh compile`
forward the same option to that adapter. Supply the ordinary provider activation
flags and current inventory; the shell validates its actual compiler against
the original compatibility manifest before compilation. Global selection,
source profiles, catalog and snippets retain their existing authority. Native device execution and provider installation
must be verified separately; this component does not establish either.


### Formatted CurrentDate with an earlier image output

The existing Set Image Capture Date action has an explicit
**formatted-current-date-image-output** variant. Select it by the exact native ID
with --parameter-variant, or with --parameter-variant-at NATIVE_ID@N=VARIANT
for one compile-time occurrence. Both require the existing Actions activation,
a current target inventory and --enable-observed-parameters.

Supply snippet arguments as:

    {"captureDate":{"reference":"formattedDate"},"images":{"reference":"renamedImage"}}

The caller must define both names. The generated fragment uses
f"{formattedDate}" in V2 or "{formattedDate}" in Legacy and retains
requiredBindings, sourceBindingsVerified false, and standaloneSource null.

For V2, the original source primitives can provide the observed references:

    let renamedImage = setName(ShortcutInput, "Coverage image")
    let formattedDate = native.ref("CurrentDate", aggrandizements: [{"WFDateFormatStyle":"RFC 2822","WFISO8601IncludeTime":false,"Type":"WFDateFormatVariableAggrandizement"}])
    appActionsSetImageCaptureDate(f"{formattedDate}", renamedImage)

The adapter accepts only the observed single RFC 2822 transformation with a
Boolean false flag and an earlier explicitly named image output. It leaves the
default bare CurrentDate/ShortcutInput profile unchanged and does not accept
arbitrary formats or date values. The shared source reference in
tools/actions-app/README.md contains the Legacy form and provenance boundaries.

This source addition still requires component qualification and the subsequent
matching consumer package. No native execution, provider installation, signing,
or release acceptance is implied by the snippet.
