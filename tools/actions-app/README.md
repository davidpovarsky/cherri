# Actions App adapter

This opt-in adapter reads the recovered, exact Actions **4.0.1** extraction and
uses Cherri's existing external action-definition DSL and compiler. It contains
no Shortcut plist builder, alternate compiler, or new native parameter codec.
Pure Original and Cherri's default action registry are unchanged.

## Current boundary

The shared `catalog` command exposes **227 observed intents and 570 parameter
records** from Actions 4.0.1: **99/301** in the main app and **128/269** in its
embedded App Intents extension. These sets have no overlapping identifiers in
the captured version. Discovery enumerates every embedded extension rather than
assuming all metadata lives in the main app. Parameter metadata remains metadata:
its numeric type identifiers are not an Apple wire-encoding contract. The same
source retains **65 native enum definitions and 484 cases**, scoped to their
original metadata containers.

The original main-app extraction contains **13 actions with no parameters**. The adapter can
declare these as named external Cherri calls using their exact observed
`AppIntentDescriptor`, with the existing compiler supplying action identity and
serialization. Target-platform exclusions are retained. The other **86 actions**
remain `NEEDS_PARAMETER_WIRE_EVIDENCE`; the adapter does not invent defaults,
enum values, parameter keys, or entity encodings for them.

Original binary-plist Shortcuts independently establish descriptors for **six
extension intents**. Four have no parameters in the current metadata:
`GetDeviceDetailsExtended`, `IsLowPowerModeIntent`, `IsOnlineIntent` and
`IsConnectedToVPNIntent`. The adapter declares these through the same existing
compiler path, preserving the original descriptor exactly, including the absence
of `ActionRequiresAppInstallation`. The first three are eligible on macOS;
the VPN intent is excluded on macOS and remains gated by a real iOS provider
inventory for iOS authoring.

Two original examples linked from the Actions author's public site establish
`RandomEmojiIntent` (no parameters) and `UseSystemFontInRichTextIntent` (one
required `richText` output reference). Their observed outer identifiers and full
descriptors are retained exactly; both omit `ActionRequiresAppInstallation`.
The examples establish native authoring shapes, not a new installed-provider or
runtime qualification. Their provider version at creation remains unknown.

The **90 parameterized intents** retain `NEEDS_PARAMETER_WIRE_EVIDENCE` for
general insertion. Ten additionally expose a bounded, explicit parameter
profile: `ColorIntent`, `CreateColorImageIntent`, `PickColorIntent`,
`SortListIntent`, `UseSystemFontInRichTextIntent`, `GetImageLocation`,
`GetDominantColorsOfImage`, `ShowNotificationIntent`, `ApplyCaptureDateIntent`
and `SetImageCaptureDate`. These profiles support only shapes observed in the original
Shortcuts, as described below. The existing SortList string wire shape also
accepts its exact native metadata enum cases. These profiles do not enable blank palette snippets or
unobserved parameters. The remaining **119 extension
records**, including **24 parameterless intents**, stay
`NEEDS_NATIVE_DESCRIPTOR_EVIDENCE`, with no generated call name, descriptor or
insertion snippet. Their Swift identifiers and container bundle identity alone
do not establish native descriptors or parameter encoding. A valid inventory
does not enable these unsupported entries.

The historical native samples do not record the provider's version when they
were created. Their observed descriptors are joined to the independently captured
4.0.1 metadata, while signed runtime verification of the installed version remains
open. Native descriptor observation, current metadata and actual runtime are
reported separately.

The original historical `actions_app_bridge.py` / ShortcutKit build kit has not
been recovered. This adapter uses Cherri's existing extension mechanism and does
not claim compatibility with that missing program's interface.

## Provider activation

Authoring is disabled by default. Each compilation requires explicit activation
and a target-device provider inventory identifying the exact bundle, version,
team, platform, OS version, original Info.plist digest and observation time.
Inventories older than one hour are rejected. A Mac inventory is not accepted as
proof of an iOS installation.

On the authorized Mac, capture the existing installation without launching it:

```sh
python3 tools/actions-app/actions_app.py capture-provider \
  --app /Applications/Actions.app --output /private/path/actions-provider.json
```

This command reads `Info.plist`, verifies the installed code signature, reads its
TeamIdentifier and records the OS version. It does not install or update the
provider. An inventory for a different Actions version cannot activate the 4.0.1
definitions. Physical iOS inventory must come from that device's authorized
inventory process; this tool does not provide an iOS capture mechanism.

The JSON inventory is an input to the adapter, not a cryptographic attestation
format. Preserve its original device provenance when transferring it. Native
execution remains a separate acceptance gate even when the inventory is valid.

## Shared metadata for consumers

Discovery works without activation:

```sh
python3 tools/actions-app/actions_app.py catalog
```

All insertion snippets are disabled in this mode. With a valid provider,
consumers can obtain eligible snippets and observed availability:

```sh
python3 tools/actions-app/actions_app.py catalog --enable-actions-app \
  --provider-state /private/path/actions-provider.json --platform macos
```

The catalog uses `cherri.actions-app-catalog/v2`. Its first 99 records preserve
the reviewed original records and authoring behavior; nine observed native
extension descriptors follow. The remaining 119 extension records have null
`cherriName`, `shortcutActionIdentifier` and `appIntentDescriptor`; clients must
not construct these values from a Swift type or container bundle identifier.
`descriptorSourceCount` (108), `discoveryOnlyCount` (119), `metadataContainers`,
`discoverySha256` and `nativeDescriptorsSha256` identify the evidence sets.

The original descriptor source plus the observed native descriptors produce the
temporary external definitions. Eighteen records have no parameters; platform
availability leaves 17 eligible on macOS. Discovery-only and parameterized
records do not enter the default external library. Explicit
`--enable-observed-parameters` adds only the ten bounded profiles.
Consumers should use `canInsert`, `insertionSnippet`, `authoringStatus` and
`nativeRuntimeStatus`, and should not treat discovery as execution evidence.
This adapter's catalog is separate from the compiler's canonical built-in count.
The shared producer also supplies the repository and packaged Skill/OpenMinis
commands, plus the native iOS editor's generated provider resource. The native
palette displays discovery records and enables only eligible calls after an
explicit inventory import and activation. Its visible declaration block uses
the selected V2 or Legacy dialect; the compiler checks the current document's
callable names before the block is added. See the
[mobile language and provider guide](../../ios/README.md#language-and-provider-actions)
for activation, formatting and stale-result behavior. A Mac inventory does not
activate iOS, and this source integration does not establish native execution.

## Compilation

A minimal source containing a named external call is:

```cherri
appActionsIsLocationServicesEnabled()
```

Use the existing compiler with explicit activation:

```sh
python3 tools/actions-app/actions_app.py compile example.cherri \
  --compiler /absolute/path/cherri --mode legacy --output example.shortcut \
  --enable-actions-app --provider-state /private/path/actions-provider.json \
  --platform macos
```

The adapter adds external definitions in a temporary source beside the original
file, preserving its directory for relative includes. It invokes `cherri compile`
and stages the output before replacing the requested destination. Compiler
failure preserves an existing output and removes temporary source files. The
original source is not edited.

Both `--mode legacy` and `--mode v2` use the existing compiler's declaration
syntax. Legacy uses a compact static dictionary; V2 uses its supported dictionary
default binding. The V2 declaration's internal `__actionsAppDescriptor` parameter
is generated metadata, not an authoring option. Before accepting a compiled
product, the adapter independently checks each Actions descriptor against the
exact original record, including Boolean types and target availability. An
overridden or unsupported descriptor fails without replacing previous output.

The result is **unsigned**. Its receipt distinguishes compilation from signing,
import, execution and native verification. The native owner must sign, import
and execute applicable fixtures separately. The adapter does not promote raw
or lossless decompilation fallback to natural import support.

## Observed parameter profiles

The shared adapter and Skill consumer accept `--enable-observed-parameters` on
`compile`. This requires the existing provider activation and current inventory
as well. The ordinary library and native palette remain unchanged until this
additional option is selected by an authoring caller.

| Call | Required arguments | Verified wire boundary |
| --- | --- | --- |
| `appActionsColor` | `color` | Text containing exactly one ActionOutput token |
| `appActionsCreateColorImage` | `color`, `width`, `height` | One ActionOutput text token and two positive decimal strings |
| `appActionsPickColor` | `initialColor` | Direct ActionOutput attachment |
| `appActionsSortList` | `list`, `sortType` | Direct ActionOutput attachment and a string enum; observed `natural`, with four cases verified in native metadata |
| `appActionsUseSystemFontInRichText` | `richText` | Direct ActionOutput attachment |
| `appActionsGetImageLocation` | `image` | Direct ActionOutput attachment |
| `appActionsGetDominantColorsOfImage` | `image`, `count` | Direct ActionOutput attachment and a positive decimal string |
| `appActionsShowNotification` | `title`, `subtitle`, `body`, `isTimeSensitive` | Three literal strings and an actual Plist Boolean |
| `appActionsApplyCaptureDate` | `images`, `setModificationDate` | Exact ShortcutInput attachment and observed integer `1` |
| `appActionsSetImageCaptureDate` | `captureDate`, `images` | Bare CurrentDate text token and exact ShortcutInput attachment |

Every argument in the table is required. `sortType` accepts the original
`SortTypeAppEnum` case identifiers: `natural`, `localized`,
`localizedCaseInsensitive` and `number`. Only `natural` was observed in a native
Shortcut; the other cases are verified metadata values using that same string
wire shape. No default is inserted. `ascending`,
`shouldSetOpacity`, `opacity`, literal color encodings, token coercions and other
unobserved forms remain unsupported. The positive dimension strings preserve the
native representation without guessing a numeric wire type or size limit.

A complete V2 example uses actual producer references:

```cherri
let seed = text("FF0000")
let items = list("item10", "item2")
let shade = appActionsColor(f"{seed}")
let image = appActionsCreateColorImage(f"{seed}", "32", "24")
let picked = appActionsPickColor(shade)
let sorted = appActionsSortList(items, "natural")
show(sorted)
```

For Legacy, use `const` bindings and `"{seed}"` interpolation. Compile either
dialect through the same producer:

```sh
python3 tools/actions-app/consumer.py compile example.cherri \
  --compiler /absolute/path/cherri --mode v2 --output example.shortcut \
  --enable-actions-app --enable-observed-parameters \
  --provider-state /private/path/actions-provider.json --platform macos
```

The compiler still owns every emitted action and parameter. Before publishing
the unsigned file, the adapter checks the native descriptor, exact observed
parameter keys, envelopes, token ranges, enum values and scalar types. Each
ActionOutput reference must identify one earlier producer with the matching explicit
`CustomOutputName`; inferred display labels alone are not accepted.
This explicit-name rule is a conservative adapter authoring restriction for
compiler-generated named producers. The native originals reference ordinary
output labels without `CustomOutputName`; the rule is not an Apple requirement
or a claim that this field was observed in those originals.
Missing, future or duplicated producer identities fail. Failed validation
preserves the previous destination and the author's source. `Nothing` actions
and all other compiler output remain untouched.

`catalog` and consumer `search` expose `observedParameterProfile`, including
source hash/index and `unobservedParameters`. With the extra flag and a valid
inventory, `canCompileWithParameters` reports ten eligible profiles on macOS;
`parameterizedCallableCount` reports those separately from the 17
parameterless insertion calls. `canInsert` remains false for parameterized
calls because a consumer must supply real arguments. The iOS resource producer
continues generating only the existing descriptor-only declarations.

Original inputs with hashes `ac5d000b82011e18e2e996c9012785aca1b6d4f935949a0b7c0737935e84fd81`
and `4b7e8b9f467a2ddd992e95d5ec4030132058121448845cf9584792146eb5b5bf`
were rechecked in place. Only public shape metadata, source positions, the
independently published `natural` enum value and hashes were retained. Private
literal values, output names, UUIDs and full Shortcut bodies are absent.
Provider version at original creation remains unknown; these profiles establish
compiler wire compatibility, not installed Actions runtime acceptance.

## Public issue parameter qualification

Three original Apple iCloud exports linked from the provider's public issue
tracker establish the additional image and notification wire shapes:

| Public source | Observed action index | Original SHA-256 |
| --- | ---: | --- |
| [Issue 304](https://github.com/sindresorhus/Actions/issues/304) | 1 | `6439fd7e0d2c405e3b0c0949d135c7462294ea7056a2e8e2b5e55c49444076a6` |
| [Issue 214](https://github.com/sindresorhus/Actions/issues/214) | 16 | `dea0989ac03859654a7f50319ebbb28dc611b1981d8ba47fa67fcf5f3d591783` |
| [Issue 330](https://github.com/sindresorhus/Actions/issues/330) | 2 | `7f1c386ef62c32ad8976e203c93e78b5882cca46336d67374289555a944668f9` |

These are issue-reporter reproduction workflows, not new runtime tests or proof
of the installed provider version. Their workflow client versions differ, and
the provider version at creation is unknown. The original record hashes, public
share URLs and source positions are retained in the existing observation source;
expiring asset URLs and workflow bodies are not distributed.

`image` reuses the existing direct ActionOutput attachment contract.
`count` remains a positive decimal **string**, even though discovery metadata
describes a numeric parameter. No `excludeWhite` or `excludeBlack` default
is inferred. Notification authoring requires all four observed arguments.
`isTimeSensitive` accepts only JSON/Plist Boolean values; integers, real
numbers and strings are refused. The other fourteen notification parameters,
including timing, Duration and attachments, remain outside this profile.

The three original main-app authoring descriptors contain
`ActionRequiresAppInstallation: true`; the newly inspected native exports
omit that optional field. Both evidence sources remain exact. Authored output
is compared with the original 99-entry registry, while lossless import preserves
the original native descriptor and UUIDs. Those are separate equality claims.

Literal text uses the original dialect syntax. V2 ordinary strings preserve
braces, apostrophes, quotes, Unicode, line endings and backslashes without
interpolation. Legacy uses escaped ordinary strings when there are no braces,
and raw single quotes for braces. A Legacy value combining braces with CR or a
terminal backslash is refused explicitly; use V2 for that value. Invalid Plist
characters and isolated UTF-16 surrogates are refused rather than rewritten.

Focused qualification retained 49 static contract passes across the initial
48-pass/one-stale-identity-expectation batch and its single corrected case.
Both authored dialect products preserve exact typed values and reject 28
causal product mutations. Four actual compiler refusals preserve prior output.
The three original public workflows round-trip in both dialects with complete
type-sensitive Plist equality, including descriptors, UUIDs and list order.
Binary object-table byte identity is not claimed.

The first compiler batch correctly exposed Legacy raw-CR normalization.
Selecting its existing escaped-string path fixed this adapter issue without
compiler changes. The failed receipt `b51c10c1` and all original/output
bytes remain retained. Only the affected Legacy product and two literal
controls were rerun; their receipt is
`da5f6513df3ab41db5a425107d5d68fb4c386a2d8ab40396a2c8f993ba5156cc`.
There were 19 actual CLI calls including the failed batch, and no Go build,
signing, import into Shortcuts, notification delivery or native execution.


## Public date system references

[Issue 316](https://github.com/sindresorhus/Actions/issues/316) links one original
Apple iCloud export, SHA-256
`612818d590ff0043a283293521b7ed4d8e76953ea866e1da014b15faaaef8753`.
Action 0 proves `ApplyCaptureDateIntent` with an `ExtensionInput` attachment
and **integer `1`**. Action 1 proves `SetImageCaptureDate` with the same input
attachment and exactly one bare `CurrentDate` text token. The two retained
observations join their exact outer identifiers and complete native descriptors
to the existing 4.0.1 metadata; the provider version at creation remains unknown.

Request the supported system globals explicitly:

```sh
python3 tools/actions-app/consumer.py snippet appActionsApplyCaptureDate \
  --arguments-json '{"images":{"system":"ShortcutInput"},"setModificationDate":1}' \
  --mode v2 --enable-actions-app --enable-observed-parameters \
  --provider-state /private/path/actions-provider.json --platform macos

python3 tools/actions-app/consumer.py snippet appActionsSetImageCaptureDate \
  --arguments-json '{"captureDate":{"system":"CurrentDate"},"images":{"system":"ShortcutInput"}}' \
  --mode v2 --enable-actions-app --enable-observed-parameters \
  --provider-state /private/path/actions-provider.json --platform macos
```

These expressions use Cherri's existing globals and serializer. They have no
caller-defined `requiredBindings`; their `standaloneSource` is still unsigned
and uncompiled. The author must supply the intended Shortcut input at runtime.
System references do not create an ActionOutput producer or UUID. The guard
requires the exact observed token envelope and keys, with no conversions,
formatting, extra attachments or inferred date values.

The modification argument accepts only integer `1`. Boolean values, real
numbers, strings, `0` and other integers are refused. Its metadata still records
a Boolean type and tagged integer-zero default; neither becomes a wire value or
an omitted argument. The other original workflow variants, including formatted
CurrentDate and ActionOutput image references, remain evidence only.

The new extension descriptor stays exactly as observed. SetImageCaptureDate
retains its original 99-entry authoring descriptor, including its installation
flag; the original native export omits that field. Lossless import preserves
the native descriptor, while new provider authoring preserves the original99
authority. All prior fourteen observations and original discovery records remain
unchanged. Native provider execution, signing and device acceptance remain
unverified.

Focused checks use retained originals and an already qualified compiler:

```sh
PYTHONPATH=tools/actions-app/tests \
CHERRI_ACTIONS_PUBLIC_ISSUES=/absolute/path/to/intake01 \
CHERRI_BIN=/absolute/path/cherri \
  python3 -B -m unittest test_public_date_profiles -v
```

On 2026-12-04, the focused date qualification passed 53 static contract methods
and four compiler methods with no skips or failed batches. The two authored
Legacy/V2 products preserve the exact system envelopes and integer value; twenty
causal mutations per product are rejected. Four actual compilations of an
unobserved zero or literal date reach the adapter's wire refusal and preserve
the previous output. The original five-action workflow was imported and
recompiled in each dialect with complete type-sensitive Plist equality,
including descriptors, UUIDs, date-format fields and action order. Unsupported
authoring variants remain preserved by ordinary lossless import.

All ten original CLI invocations and their input/output bytes were retained,
including the four products refused by the adapter. The compiler was qualified
source `ffa37ee1a03047ed5a904e563d04485cecc147f4`, binary SHA-256
`af4957363f22a8633106522fafb53073ed497c1c12dbedff1b05b552b6a991b0`.
No Go rebuild or provider execution was performed. Provider inventories were
explicitly synthetic. Full typed-value equality does not imply identical binary
Plist object tables. Independent source review corrected one negative fixture
before the first test run so it did not assume an output UUID on an unbound call;
production source did not change during qualification.

## Explicit Color Image parameter variant

CreateColorImage has one action identity and two independently observed parameter
shapes. The original three-argument profile remains the default: a named color
output token, decimal-string width and height, and no emitted opacity. Selecting
the alternative does not add another action row or change its callable name.

The original Apple export linked from provider issue 214, SHA-256
`dea0989ac03859654a7f50319ebbb28dc611b1981d8ba47fa67fcf5f3d591783`,
contains another shape at action 20. Its color is the native Variable token
`Repeat Item 3` inside nested count/count/each loops. Both dimensions
are ActionOutput attachments to the earlier math action 12, and opacity is a
Plist Real `1.0`. The same observation file retains this as a
`parameterVariants` entry for the existing ID. Removing only that
new top-level field restores the complete prior sixteen-observation object,
SHA-256 `ed62e119b92b2d01bd38346a352e9ace79f433f070a0d7344000e2f744d81ad0`.
The original99 extraction and all discovery records remain unchanged.

The original export's open loop context at action 20 is count/count/each.
Its group identifiers close in the original nested order, but the count loop
beginning at action 14 ends at action 30 with a repeat.each identifier. That
source end-kind difference is retained exactly. It is separate from the
canonical, kind-matched loop closures required for newly authored output and
produced by both existing-compiler representation probes. Lossless import
preserves the original export; the provider guard does not normalize it.

Select the variant by its exact native ID in the shared consumer or adapter:

```sh
python3 tools/actions-app/consumer.py snippet appActionsCreateColorImage \
  --mode v2 --enable-actions-app --provider-state /private/path/provider.json \
  --enable-observed-parameters \
  --parameter-variant com.sindresorhus.Actions.CreateColorImageIntent=repeat-item-dimensions \
  --arguments-json '{"color":{"system":"RepeatItem3"},"width":{"reference":"dimension"},"height":{"reference":"dimension"},"opacity":1.0}'
```

Use the same selector with `compile`. A selection applies to that
action throughout one compilation. Unknown, duplicate or non-native selector
keys are refused. Provider activation, target availability and the existing
observed-parameter flag are still required.

The fragment requires a real earlier named `dimension` producer and
the exact enclosing loop context. It returns `requiredBindings`,
`requiredRepeatContext` and no `standaloneSource`. For example,
the authored V2 body can use the original compiler syntax:

```cherri
let dimension = calculate("abs(x)", 32)
let colors = list("FF0000")
repeat 1 {
    repeat 1 {
        for color in colors {
            appActionsCreateColorImage(f"{RepeatItem3}", dimension, dimension, 1.0)
        }
    }
}
```

The declaration uses the original text, variable and float parameter bindings.
The compiler remains the only encoder. The existing provider output validator
checks exact token keys, strict Real `1.0`, unique earlier named output
references, and balanced native loop groups with active count/count/each scope.
The integer `1`, Boolean, string, another real value, another repeat
item, missing opacity, dimension strings and incorrect loop context are
refused. Metadata bounds and the tagged double default remain metadata; no
default value is inserted. The original99 installation flag remains in newly
authored descriptors while the native source's omission is retained separately.

This is a bounded observed alternative, not an exhaustive Color Image contract.
The provider version at creation is unknown and native execution is unverified.
The already qualified original issue214 lossless roundtrips were retained without
replay; this component does not claim a new native import or byte-identical workflow.

On 2026-12-04, 68 static, source and consumer controls passed without skips. The
four pre-change declaration outputs (Legacy/V2, with and without parameters)
remained byte-identical, and the complete previous sixteen-observation object
and all original metadata stayed exact.

Two authored dialect products preserved the variant's typed parameters against
the original source with explicitly recorded earlier-producer reference mapping
and the existing original99 descriptor authority. Fifty-eight causal mutations
were rejected. Four actual unsupported source cases compiled successfully and
then reached `E_PARAMETER_WIRE` for the wrong real value or missing active loop
context; each preserved the previous output.

The first six-call batch remains retained as failed because the Legacy test
fixture used double-quoted include paths. Its positive and two attempted
negative cases stopped at the same include parser error, so the old Legacy
refusals received no parameter/context acceptance. Only the fixture quotes and
the refusal test structure/assertions changed. The three affected Legacy calls
then passed; all V2 and static results were retained without replay. Qualification
therefore used nine candidate CLI calls plus the two earlier, separately labeled
representability calls. Production adapter, consumer and native metadata stayed
unchanged through those gates.

The qualified existing compiler source was
`10b79140dbd3293faa67461b8178b26bf9e00765`, binary SHA-256
`8be7f80d6bc9a4f2e7f9977b3f40143968b743d8c5a3954e4f621c55fe040529`.
Static receipt `9f076977`, affected Legacy receipt `1ae909f3` and
consolidated qualification `fe9e65e6` retain the exact inputs, returned
streams, products, exclusions and comparisons. Provider inventories and authored
values were explicit test fixtures. No Go build, signing, Apple execution or
device acceptance was performed.

Run the focused component with retained source evidence and an existing compiler:

```sh
PYTHONPATH=tools/actions-app/tests \
CHERRI_ACTIONS_PUBLIC_ISSUES=/absolute/path/to/retained-public-issues \
CHERRI_BIN=/absolute/path/cherri \
  python3 -B -m unittest test_color_parameter_variant -v
```

## Generate a call with observed arguments

Use consumer `describe` to inspect an exact intent, Cherri name or observed
Shortcut action identifier. It works without activation and reads the same
hash-checked discovery data:

```sh
python3 tools/actions-app/consumer.py describe SortListIntent
```

The result includes complete original `parameterMetadata` for the selected
action and `parameterDetails` that distinguish absent defaults from explicitly
present defaults. Tagged native metadata values remain tagged; for example an
integer wrapper is not converted into a Boolean. Enum type references are
resolved through `enumMetadata` to their original definitions, case identifiers
and display metadata. `metadataContainerBundleIdentifier` and
`metadataSourceSha256` bind each definition to its own container; equal type
names in different containers do not collapse. `acceptedEnumValues` is present
only for a supported wire profile; activation is still required to compile. The profile retains `values` and
`observedValues` as the original observed literals; `metadataEnum` identifies
the additional native enum contract. `metadataOptional` describes discovery,
while `requiredForObservedProfile` describes the narrower, observed wire
profile. Metadata defaults are not wire defaults and are never inserted
automatically. Discovery-only actions remain unavailable for authoring.

For any supported profile above, provide the exact observed argument names:

```sh
python3 tools/actions-app/consumer.py snippet appActionsCreateColorImage \
  --arguments-json '{"color":{"reference":"seed"},"width":"32","height":"24"}' \
  --mode v2 --enable-actions-app --enable-observed-parameters \
  --provider-state /private/path/actions-provider.json --platform macos
```

The `insertionSnippet` is `appActionsCreateColorImage(f"{seed}", "32", "24")`.
Select `--mode legacy` for Legacy interpolation. Reference arguments use
`{"reference":"name"}` and must name existing Cherri producer bindings in the
author's source. They are not UUIDs or raw plist values. Strings retain their
exact accepted text; the observed dimensions require positive decimal strings,
and `sortType` accepts the exact cases returned by `acceptedEnumValues`. Case
identifiers, not localized display titles, are the source values. Missing or extra
arguments, duplicate JSON keys, unsupported types, and source injection are
rejected before generation.

Parameterized results use `cherri.actions-app-consumer-snippet/v2` and return
`sourceFragment`, `requiredBindings`, the shared declarations, and
`sourceBindingsVerified: false`. Because they depend on the caller's document,
`standaloneSource` is null; the consumer never fabricates producer actions or
identities. Insert the fragment after the named producers and compile through
the adapter with `--enable-observed-parameters`. Its original compiler-output
verification then checks the actual producer identities and wire values.
If compiling through this adapter, do not also paste the returned declarations:
the adapter supplies those declarations itself.

The original no-argument snippet result retains its v1 schema and standalone
source. Parameterized snippets require the additional opt-in even with a current
provider inventory. The native palette's `canInsert` and ordinary default
declarations remain unchanged. The packaged Skill uses this same implementation
through `scripts/actions-app.sh describe` and `snippet`; no parallel parameter
catalog is maintained.

## Original public examples

The [Actions author](https://sindresorhus.com/actions) links these original Apple
iCloud Shortcuts. The retained Apple records and their binary-plist assets were
read directly; no action identifier, descriptor or TeamIdentifier was derived
from a Swift type. The source observations retain the public share URL, original
record and asset SHA-256, action index, record retrieval time and the workflow's
reported client version, `3514.0.4.200`. That client version does not establish the
Actions provider version or an operating-system version.

| Observed intent | Original public Shortcut | Action index | Binary-plist SHA-256 |
| --- | --- | --- | --- |
| `RandomEmojiIntent` | [Refresh example](https://www.icloud.com/shortcuts/e3b39e37d8d6439db9119ebbff626958) | 0 | `0282743867de08deb393a91066976fde9beb5161ed3fca6c7eb92dc367635566` |
| `UseSystemFontInRichTextIntent` | [System font example](https://www.icloud.com/shortcuts/03aecdb46eca496aaf996ebc625a0c54) | 2 | `7f6b71ddbd2e99e5327d984ae4500c1d7b1d9dca06ef37f3cb0e22d72967f380` |

The full public workflows and temporary asset download URLs are retained only
with the evidence. The distributable observation file contains descriptor
shapes and provenance, with no original UUIDs, text values or variable names.
Its original first-nine projection retains SHA-256
`96b6cda935025ee357ea06c2e448007f0135304e30960aa54a99c42e7de8a9dd`.

The no-argument call is `appActionsRandomEmoji()`. The original rich-text
example references an earlier `is.workflow.actions.getrichtextfrommarkdown`
producer through `WFTextTokenAttachment`; the shared adapter already supports
that wire shape. A complete authored V2 source is:

```cherri
let rich = getRichTextFromMarkdown("**Actions provider fixture**")
let formatted = appActionsUseSystemFontInRichText(rich)
let emoji = appActionsRandomEmoji()
show(formatted)
show(emoji)
```

For Legacy, prepend `#include 'actions/text'` and use `const` bindings.
Compile with `--enable-observed-parameters` and a real current provider
inventory. For a consumer fragment, supply
`--arguments-json '{"richText":{"reference":"rich"}}'`.
The consumer's JSON argument must name a source reference. The original Legacy
compiler may also lower a literal source argument into an earlier named producer;
the adapter validates that resulting attachment without changing compiler rules.
The existing compiler creates producer identities; the adapter verifies them.
The 4.0.1 metadata remains the version boundary even if the public website
offers a newer release. No 4.2.1 metadata or native runtime coverage is inferred.

## Source and focused verification

`source/4.0.1/actions-app-intents.json` remains the byte-exact public metadata recovered
from the previously retained extraction, not a new extraction or hand-authored
catalog. SHA-256:

```text
d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062
```

Original extraction run:
<https://github.com/davidpovarsky/cherri/actions/runs/39821499226>.
Workflow source: `1120c1eb5db1806f44ade9da57e05efa2e525add`;
ShortcutKit: `ee52c32937053268e4a035eba4b372fe77ec6411`.
The matching source digest is also recorded in the existing
`docs/apple-runtime/p10r15/actions-app-4.0.1-nine-intent-registry.json`.

`source/4.0.1/actions-app-discovery.json` is a deterministic extraction from the
original installed 4.0.1 build 125 metadata read on 2026-12-02. Its container
records retain the relative original paths, Info.plist hashes, bundle identities,
platforms, counts and complete source-metadata hashes. Both containers came from
the Mac installation; platform annotations do not establish an iOS installation.
The source metadata hashes are:

| Container | Intents / parameters | SHA-256 of original extract.actionsdata |
| --- | --- | --- |
| Main app | 99 / 301 | `e5f1290d1bf43c86728d396bab16e76667aabefd788ef936718a9c2dadbd540d` |
| Intents Extension | 128 / 269 | `9b8ed9df8263aa549e7e649aefb28a363cca9f037176abdaea57123aedc705f3` |

The normalized discovery SHA-256 is
`b7ae529497094cf7f7636802918a090118da7348a7a7c14c16358bf2e2d62c04`.
The loader verifies this separately from the historical descriptor source and
compares all 99 main-app metadata records with their original authoring facts.
Full parameter metadata is retained without inventing native parameter encodings.

`source/4.0.1/actions-app-native-descriptors.json` records sixteen descriptor
shapes and one explicit parameter variant observed in retained original
binary-plist Shortcuts. Seven descriptors match existing main-app records; nine
establish additional extension descriptors. The complete prior sixteen-observation
object remains byte-exact when only `parameterVariants` is removed, as described
above. The source contains no original Shortcut bodies, user values, private
filenames or output UUIDs. The newly retained repeat-item name is an exact
compiler system constant. Original input hashes and action positions preserve
the evidence join. Its current digest is
`fd11ade245635df58640da202e7edc76540d81244c75cf33e1d612a979fed7bb`.
Ten default `parameterWireProfile` records and one explicitly selected variant
describe bounded observations used by the same external declaration producer.
The adapter checks that native descriptor identity agrees with the current
metadata before adding authoring rows. New rows preserve optional descriptor
fields exactly. Existing main-app authoring rows remain identical to the original
99-entry extraction; their installation flag is not copied into native evidence
that omits it, nor removed from the original authoring descriptor.

To reproduce discovery from an authorized existing installation, write a new file:

```sh
python3 tools/actions-app/extract_discovery.py \
  --app /Users/m1/Applications/Actions.app \
  --output /private/path/actions-discovery-new.json
```

The extractor reads the app and all `.appex` containers in `Extensions` and
`PlugIns`, including native Mac and iOS bundle layouts. It validates identity and
version, rejects duplicate JSON keys, bounds file sizes, and preserves intent
identity per container. It retains complete enum records and rejects ambiguous
cases or parameter enum references missing from their own container. It does
not launch the app, probe native actions, verify
the code signature or replace a previous output. Its result is discovery
evidence, not a provider activation record.

Run focused guard and compiler checks:

```sh
CHERRI_BIN=/absolute/path/cherri \
  python3 -m unittest discover -s tools/actions-app/tests -v
```

The compiler test uses synthetic provider inventory only for testing activation,
then compiles each supported parameterless call and independently checks the
emitted native descriptor and Boolean type in both modes. Separate real-compiler
checks verify consumption of a named result and rejection of changed metadata
while preserving prior output. These checks do not invoke the provider or
prove installation. Without `CHERRI_BIN`, the compiler test is explicitly skipped.

The focused parameter qualification can reuse the existing descriptor-only
evidence without rerunning that suite:

```sh
PYTHONPATH=tools/actions-app/tests CHERRI_BIN=/absolute/path/cherri \
  python3 -m unittest test_observed_parameters \
  test_actions_app.ProviderContract test_actions_app.MetadataExtraction \
  test_actions_consumers -v
```

On 2026-12-04, these 49 tests passed with no skips using a local Go 1.24.13 build
of compiler source `06bc39dd245e7fafb4f641d6eb8035bec01b23cb`. They include
both-dialect output comparisons for the four profiles, an actual shared-consumer
compile, disabled-profile and invalid-wire refusals, 18 initial corruption controls,
and existing provider/consumer/package controls. The retained unsigned fixtures
use explicitly synthetic provider inventories. No signing, import, provider
execution, physical-device acceptance or new default action coverage is claimed.
Independent review then tightened the UUID/name checks: case variants of the same
UUID count as duplicate identities, and a label without an explicitly named
producer is rejected. All five parameter contract tests passed with 20 total
corruption controls. The final guard also accepted all three retained real
compiler products without rerunning compilation.

To qualify generated argument-aware snippets and their shared consumer without
rerunning all parameterless compiler fixtures:

```sh
PYTHONPATH=tools/actions-app/tests CHERRI_BIN=/absolute/path/cherri \
  python3 -m unittest test_parameterized_snippets test_actions_consumers -v
```

On 2026-12-04, these 35 tests passed with no skips against compiler source
`0ad88122d5ad35cd939f5e1a47fcedaae460a819`, binary SHA-256
`23c72e97ff7b5e2ab96964a9a2ebc9f10f9469112a997af8784c1699a91537f8`.
The generated fragments compiled in both dialects with exact descriptor and
parameter comparisons. Undefined producer references failed without replacing
previous output. The checks also covered all 570 original parameter records,
argument refusals, the Skill wrapper and exact source-package contents.
Provider inventories and authored values were synthetic test inputs; the
retained outputs are unsigned, with native execution unverified.

The six identifiers absent from the original main-app extraction are present in
the newly captured extension metadata and retained original native descriptors:
`ColorIntent`, `IsConnectedToVPNIntent`, `GetDeviceDetailsExtended`,
`IsLowPowerModeIntent`, `IsOnlineIntent` and `SortListIntent`.
Their discovery and descriptor gaps are resolved. The shared CLI/Skill and
native palette consumers preserve the same default eligibility limits. General
parameter coverage beyond the ten observed profiles and signed runtime
qualification remain separate work; importing provider metadata does not perform a new
installation or execution check.

## Native enum qualification

The recovered original bundle metadata contains 36 main-app enum definitions
(304 cases) and 29 extension definitions (180 cases). The extractor retains the
complete records in each existing metadata container. All 227 action records and
570 parameter records remain unchanged. The original SortList string parameter
accepts four native case identifiers; all other parameter shapes, provider gates
and default insertion behavior retain their existing boundary.

Use the retained original bundle path only when it is available, and an existing
verified compiler for the bounded tests:

```sh
PYTHONPATH=tools/actions-app/tests \
CHERRI_ACTIONS_ORIGINAL_BUNDLE=/absolute/path/to/originals/Actions.app \
CHERRI_BIN=/absolute/path/cherri \
  python3 -B -m unittest test_native_enums -v
```

On 2026-12-04, 31 static and consumer regression methods passed, including exact
original enum reproduction and all 65 parameter-to-enum joins. A separate actual
compiler batch passed two methods: two unsigned workflows contain all four
SortList modes in Legacy and V2, with exact descriptors, string values and earlier
producer references. Invalid values preserved previous output in both dialects;
Legacy rejected them in the compiler, while V2 reached the adapter's wire guard.
The original compiler remained source `0ad88122d5ad35cd939f5e1a47fcedaae460a819`,
SHA-256 `23c72e97ff7b5e2ab96964a9a2ebc9f10f9469112a997af8784c1699a91537f8`.
No compiler rebuild or provider execution was performed.

The first compiler batch is retained as failed: its synthetic numeric list used
Number arguments where the existing `list` action requires Text, and its V2
negative expected the wrong rejection layer. Only those test expectations and
fixtures were corrected; production source and the passed static controls stayed
unchanged. Native runtime, signing, import and physical-device acceptance remain
unverified for the additional enum values.

## Public example qualification

Run the bounded new cases with retained original assets and a verified compiler:

```sh
PYTHONPATH=tools/actions-app/tests \
CHERRI_ACTIONS_PUBLIC_EXAMPLES=/absolute/path/to/native-assets \
CHERRI_BIN=/absolute/path/cherri \
  python3 -B -m unittest test_public_native_examples -v
```

On 2026-12-04, 54 static regression methods passed with no skips. Two further
comparison controls verified that Boolean, integer, real, signed-zero bits,
Date, Data and UID types remain distinct, and that descriptor, UUID and action
order changes are detected. Legacy and V2 authored workflows each compiled two
calls to each new action, with exact descriptors, distinct compiler-created
UUIDs and earlier producer references. Twelve mutations of each compiled
workflow were rejected by the existing wire/descriptor guards.

Both original public workflows were imported losslessly and recompiled in each
dialect through Cherri's original CLI. All four comparisons preserved every
typed Plist value, action order, descriptor, UUID, reference and workflow field.
This is value fidelity, not identical binary object-table bytes. Four actual
refusal cases preserved prior output: missing arguments in both modes, a Legacy
extra argument, and a V2 override of its internal descriptor binding. The
last case is rejected by the descriptor guard; the other three are compiler
rejections.

The exact compiler source was `ffa37ee1a03047ed5a904e563d04485cecc147f4`,
binary SHA-256
`af4957363f22a8633106522fafb53073ed497c1c12dbedff1b05b552b6a991b0`.
Provider inventories and newly authored values were synthetic test inputs.
The two original-public lossless inputs retain their independently recorded
hashes. No Go build, signing, native import, provider execution or device
acceptance was performed.

Two initial failed test batches remain retained. The first fixture omitted
Legacy's required text include, incorrectly treated valid Legacy literal
lowering as invalid, and compared binary object-table sharing instead of typed
Plist values. One representative diagnostic established zero typed-value
mismatches before correcting the comparison. The second batch expected the
wrong rejection layer for V2's descriptor override. Only that remaining case
was rerun after its expectation was corrected; passed round trips and products
were retained. Production compiler, adapter guards and encoders were unchanged.
The qualification used 31 CLI invocations in total, including both failed
batches, the two-invocation diagnostic and the final single-case check.

## Observed Apply Capture Date image-output variant

The existing `com.sindresorhus.Actions.ApplyCaptureDateIntent` row also exposes
the explicit selection
`--parameter-variant com.sindresorhus.Actions.ApplyCaptureDateIntent=image-output`.
Keep the normal provider activation and `--include-observed-parameters` gates.
The default profile still accepts `ShortcutInput`; selecting this alternative
requires a named earlier action output for `images` and the observed integer
`1` for `setModificationDate`.

Pass `{"images":{"reference":"renamedImage"},"setModificationDate":1}` to the
existing consumer. Its fragment is `appActionsApplyCaptureDate(renamedImage, 1)`;
the caller must supply the earlier `renamedImage` binding. The consumer marks
that binding unverified and does not present the fragment as standalone.
For example, use the original `setName` action as the producer:

```cherri
let renamedImage = setName(ShortcutInput, "Coverage image")
appActionsApplyCaptureDate(renamedImage, 1)
```

Legacy loads its basic actions automatically and uses `const` syntax:

```cherri
const renamedImage = setName(ShortcutInput, "Coverage image")
appActionsApplyCaptureDate(renamedImage, 1)
```

The selector applies to every occurrence of this native identity in the same
compilation. It does not automatically choose a profile from an argument.
The existing Color Image selector can be selected independently in the same
catalog. The default declarations and both Color Image variant declaration
outputs remain unchanged; the original compiler remains the only encoder.

This additional shape comes from the retained issue316 Apple export, action4,
whose image attachment refers to the earlier native `setitemname` action2.
The compiler-output comparison maps only that attachment's `OutputUUID` and
`OutputName` to the actual named producer. The native descriptor is preserved
exactly, including omission of `ActionRequiresAppInstallation`: this particular
intent is absent from the original99, so its existing authoring descriptor
comes from the verified native observation. The metadata Boolean and zero
default do not replace the observed Plist Integer1.

The guard rejects system-input/literal images under this selected profile,
missing, duplicate, unnamed or later producers, unexpected reference keys and
unobserved integer/Boolean/real values. The existing default profile remains
available by leaving the selector unset. The formatted CurrentDate shape at
source3 is still evidence-only; this extension does not promote date formatting,
new defaults, provider-version equivalence or native runtime support.

Focused component qualification accepted 18 static methods and four compiler
methods against source `10b79140dbd3293faa67461b8178b26bf9e00765`
(binary SHA256 `8be7f80d6bc9a4f2e7f9977b3f40143968b743d8c5a3954e4f621c55fe040529`).
Both dialect products preserve the observed typed parameter payload, with only
the documented producer-reference mapping. Forty-six causal output mutations
are rejected. Four compiled unsupported sources reach `E_PARAMETER_WIRE` and
preserve the previous output.

The original six-call batch remains failed: all three Legacy calls stopped
at a redundant `actions/basic` include, so those attempted refusals are
excluded from acceptance. The original compiler already includes its basic
actions. A test/example-only repair removed the duplicate include; only the
two affected Legacy methods and their three CLI calls were repeated and passed.
Passed static and V2 results were retained. The nine actual candidate CLI calls,
including the three excluded initial calls, are preserved in the receipts.

The source and fixture repair received independent reviews, followed by a
read-only review of the retained evidence. Consolidated qualification:
`ad610ef72b9ce5bd8e0789eb100ae70cb19b7376e6be03581f84d63c3e998c94`.
The already accepted original issue316 whole-workflow import/round-trip evidence
is reused with its original scope; it was not replayed here. No Go rebuild,
signing, native import, provider execution or new runtime support is claimed.

## Explicit parameter variants for individual action occurrences

The adapter's compile command accepts repeatable
`--parameter-variant-at NATIVE_ID@N=VARIANT` selections. `N` is a canonical,
positive, one-based ordinal among actions with that exact native identifier in
the emitted workflow action list. Unrelated actions do not affect the ordinal;
loop iterations do not create additional emitted occurrences. This option
does not select a profile by inspecting argument values.

For the existing Apply Capture Date profiles, this V2 source can retain the
ShortcutInput default on its first occurrence and select the observed named
image-output shape only on its second occurrence:

```cherri
let renamedImage = setName(ShortcutInput, "Coverage image")
appActionsApplyCaptureDate(ShortcutInput, 1)
appActionsApplyCaptureDate(renamedImage, 1)
```

```sh
python3 tools/actions-app/actions_app.py compile mixed.cherri \
  --compiler /path/to/cherri --output mixed.shortcut --mode=v2 \
  --enable-actions-app --provider-state /private/path/actions-provider.json \
  --platform macos --enable-observed-parameters \
  --parameter-variant-at 'com.sindresorhus.Actions.ApplyCaptureDateIntent@2=image-output'
```

Legacy uses the same option and `const` for the binding. Basic actions are
already included by the original compiler. Provider activation, observed
parameter opt-in and the original native descriptor authority still apply.

An occurrence override must produce byte-identical declarations to the
compilation's normal selection through the original `library()` renderer in
both Legacy and V2. The existing image-output variant satisfies this condition;
the Color Image repeat-item/dimensions variant changes its declaration and is
therefore refused as an occurrence override. That Color variant remains
available through the existing compilation-wide selector. A global variant for
a different native ID can coexist with an occurrence override.

Duplicate slots, a global and occurrence selection for the same native ID,
unknown variants and noncanonical ordinals are rejected. Unspecified slots keep
the existing default. Every configured slot must be present in the emitted
workflow before the atomic output replacement can occur. Moving, adding or
removing an occurrence can require updating the explicit selector; unmatched
slots do not silently disappear. The original exact parameter and producer
guards remain in effect.

A successful receipt adds `selectedParameterVariantOccurrences` only when an
override is supplied. Calls without this option retain their original receipt
keys. The catalog, snippets and native insertion contract are unchanged. The authoritative
adapter, shared consumer's `compile` command and original Skill shell wrapper
all accept this compile-only option. The consumer adds only argument parsing
and forwarding into the same adapter; the shell and compatibility checks are
unchanged.

The original fe192 adapter reproduced its mixed-profile refusal in two retained
Legacy/V2 baseline calls using the qualified S2 compiler. Each compiler emitted
the exact typed native profiles from the retained issue 316 actions 0/4, then the
default guard rejected the combined source without replacing previous output.
Baseline receipt: `c5656ba796ffb2d12e1ef5589d6d9347d9a1ebe93ab5c92ca2018cff7cd93bab`.

Candidate qualification passed 27 static methods, eight core compiler methods
and two real Skill shell methods. Four authored products match the two native
action shapes in both dialects after mapping only the output reference to the
actual earlier producer. The guard rejected 22 causal product mutations and six
actual wrong-slot, unused-slot or missing-override cases; every refusal preserved
the previous output.

The first candidate run was interrupted by an outer 20-second transport limit
after all 27 static methods and three core methods had completed. Its missing
owner completion receipt remains missing. A source-identical continuation ran
only the five remaining core methods and the two unstarted shell methods, with
the unchanged 300-second owned budget inside a 360-second transport limit. It
completed with the parent reaped and no live group members; passed cases were
not replayed.

The command ledger contains eight directly captured compiler processes and two
real shell parents. The original unchanged shell/common path binds one
capabilities command and one compile command to each parent, for ten compile
and two capabilities commands in total. Nested temporary arguments and
standalone capabilities streams were not separately intercepted. The two
pre-change baseline compiles remain outside those candidate counts.
Qualification receipt:
`d140908df4d462ced9a6fd29e6e78f10ca2042e7c0365c130057d809d9374884`.
No native execution, signing, new provider version or date-format support is
established by this extension.


## Observed formatted CurrentDate variant (source candidate)

The existing appActionsSetImageCaptureDate action has an explicit alternative,
**formatted-current-date-image-output**. It comes from action 3 of the retained
public issue 316 shortcut, SHA256
612818d590ff0043a283293521b7ed4d8e76953ea866e1da014b15faaaef8753.
Its captureDate is a single CurrentDate text token with exactly one
WFDateFormatVariableAggrandizement, WFDateFormatStyle "RFC 2822" and
Boolean WFISO8601IncludeTime false. Its images is an attachment to an earlier
action output. Other formats, additional transformations, date literals, and
substitutions for the Boolean flag are outside this profile.

The default remains bare CurrentDate plus ShortcutInput. Select the alternative
by its existing native identifier:

    --parameter-variant com.sindresorhus.Actions.SetImageCaptureDate=formatted-current-date-image-output

For a workflow containing both forms, use the existing compile-only selector:

    --parameter-variant-at com.sindresorhus.Actions.SetImageCaptureDate@2=formatted-current-date-image-output

The ordinal counts this exact native identifier in emitted workflow order.
Both forms have the same original declaration bytes in Legacy and V2; the
existing occurrence preflight still requires that equality. Unspecified
occurrences keep their defaults.

The consumer accepts caller-supplied names:

    {"captureDate":{"reference":"formattedDate"},"images":{"reference":"renamedImage"}}

For example, request a V2 snippet using a current authorized target inventory:

    python3 tools/actions-app/consumer.py snippet appActionsSetImageCaptureDate \
      --mode v2 --enable-actions-app --provider-state actions-provider.json \
      --platform macos --enable-observed-parameters \
      --parameter-variant com.sindresorhus.Actions.SetImageCaptureDate=formatted-current-date-image-output \
      --arguments-json '{"captureDate":{"reference":"formattedDate"},"images":{"reference":"renamedImage"}}'

The snippet reports requiredBindings ["formattedDate", "renamedImage"],
sourceBindingsVerified false and standaloneSource null. Supply those
bindings in the caller's document with the original compiler primitives:

    let renamedImage = setName(ShortcutInput, "Coverage image")
    let formattedDate = native.ref("CurrentDate", aggrandizements: [{"WFDateFormatStyle":"RFC 2822","WFISO8601IncludeTime":false,"Type":"WFDateFormatVariableAggrandizement"}])
    appActionsSetImageCaptureDate(f"{formattedDate}", renamedImage)

The corresponding Legacy source uses the existing raw reference primitive:

    const renamedImage = setName(ShortcutInput, "Coverage image")
    const formattedDate = rawRef(CurrentDate, rawPlist("{\"Type\":\"CurrentDate\",\"Aggrandizements\":[{\"WFDateFormatStyle\":\"RFC 2822\",\"WFISO8601IncludeTime\":false,\"Type\":\"WFDateFormatVariableAggrandizement\"}]}"))
    appActionsSetImageCaptureDate("{formattedDate}", renamedImage)

Compile either source through the original Actions adapter or tracked Skill
entrypoint with explicit provider/observed-parameter activation and the chosen
variant. The original compiler creates all references and plist values. The
adapter checks the resulting token and the actual earlier, uniquely identified,
explicitly named image producer before publishing the output.

This is one additional variant in the existing authority file, with all sixteen
observations, two preceding variants, original 99 records and discovery metadata
preserved. The original99 authoring descriptor includes
ActionRequiresAppInstallation true; the native example omits that flag. The
native action's UUID also differs from an unbound newly authored call. Parameter
comparisons disclose the image producer mapping and those descriptor/UUID
boundaries; no whole-original action or binary-container equality is claimed.

Two representation probes already passed with the unchanged qualified S2
compiler. They are retained separately from this component. Candidate static,
compiler and tracked-Skill qualification is **NOT_RUN** pending the frozen
source/runner peer and resource admission. The current provider package and C3
remain unchanged. Original workflow creation used client 4404; its Actions app
version is unknown. Installed 4.0.1 metadata and source-native wire observations
remain distinct, and native execution, signing and device acceptance remain
unperformed.
