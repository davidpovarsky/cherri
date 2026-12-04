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
The returned `standaloneSource` is null and `sourceBindingsVerified` is false:
the producer identities must still be verified by compilation. Keep every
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
