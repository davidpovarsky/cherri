# Native content delivery: sharing, Lightroom, GoodReader and Finder conversion

This component adds four named APIs using four identifiers and eleven parameter
occurrences observed in Apple's bundled action provider on macOS 27. It extends
the original Legacy and V2 compiler definitions above PR48
`a466b1cdfce679a9e87d050623ea0a05dd0b293f`.

The current generated catalog contains 595 entries. The previous 591 entries
are unchanged as parsed catalog objects; all prior generated-registry bytes
are preserved. The four additions comprise two
system action variants and two bundled third-party actions; this total is not
an Apple-only completion count.

## APIs

| API | Native identifier | Parameters in source order |
| --- | --- | --- |
| `shareWithApps` | `is.workflow.actions.runextension` | required content reference; optional literal appID |
| `importToLightroom` | `is.workflow.actions.lightroom.import` | required photos reference; optional applyPreset, presetGroup, preset reference |
| `openInGoodReader` | `is.workflow.actions.goodreader.open` | required file reference |
| `convertImageInFinder` | `is.workflow.actions.image.convert.finder` | required image reference; optional format, size, preserveMetadata |

Share, Lightroom and GoodReader expose their native input passthrough. Finder
conversion returns the native converted-image output. Reference syntax preserves
the original compiler's producer identity; it does not establish a runtime
image/file/preset subtype.

### Exact native fields

| Source field | Native field | Qualified authoring form |
| --- | --- | --- |
| Share content | `WFInput` | Native content reference |
| Share appID | `WFApp` | Literal text wrapped as `{BundleIdentifier: suppliedValue}` |
| Lightroom photos | `WFInput` | Native photo reference |
| Lightroom applyPreset | `applyPreset` | Boolean or observed native reference |
| Lightroom presetGroup | `presetGroup` | Exact native enum literal or Ask |
| Lightroom preset | `preset` | Native reference to the opaque preset value |
| GoodReader file | `WFInput` | Native file reference |
| Finder image | `WFImage` | Native image reference |
| Finder format | `WFFileFormat` | Exact native enum literal or observed native reference |
| Finder size | `WFSize` | Exact native enum literal or observed native reference |
| Finder preserveMetadata | `WFPreserveMetadata` | Boolean or observed native reference |

Lightroom group values are `B&W`, `Color`, `Creative`, `Curve`, `Grain`,
`Sharpening` and `Vignetting`. Finder format values are `JPEG`, `PNG` and
`HEIF`; size values are `Small`, `Medium`, `Large` and `Original`.

Optional omission and `nil` leave a field absent. Explicit `false` remains
present. Inactive Lightroom fields are preserved. The compiler does not insert
Apple's default values, resolve an account, replace a bundle identifier or
manufacture preset objects.

## Authoring a content workflow

V2:

```cherri
let image = getVariable(ShortcutInput)
let converted = convertImageInFinder(
    image, format: "PNG", size: "Original", preserveMetadata: false
)
let imported = importToLightroom(converted, applyPreset: false)
let opened = openInGoodReader(imported)
shareWithApps(opened)
```

Legacy:

```cherri
const image = getVariable(ShortcutInput)
const converted = convertImageInFinder(image, "PNG", "Original", false)
const imported = importToLightroom(converted, false)
const opened = openInGoodReader(imported)
shareWithApps(opened)
```

These examples author actions. The retained qualification compiles synthetic
sources and inspects native parameter states; it does not execute the actions.
Lightroom and GoodReader require their actual providers and a suitable host.
Sharing requires a compatible sharing extension and user interaction.

## Native boundaries

**Finder discovery.** The original Finder action definition has
`Discoverable:false`. The explicit API exposes that existing identifier without
asserting that Apple lists it in action discovery. Its own fields differ from
the original `convertImage` API. The complete original `actions/images.cherri`
source remains at SHA256
`74ff5f2fedb7c66d291070b3f29ec4e2c10498c494dd82915582317ea62518ec`.

**App descriptors.** The installed TextEdit bundle was read from its original
system Info.plist. Apple's constructor enriches a one-key BundleIdentifier
descriptor, or the equivalent bare bundle string, with Name and TeamIdentifier.
The compiler emits the supplied BundleIdentifier only. That is an authored
descriptor shape; it is not a claim of byte identity after native enrichment,
nor proof that TextEdit supplies a suitable sharing extension.

Native metadata advertises no variable choices for this app picker, although a
recorded constructor preserves a reference-valued app descriptor. The new named
API deliberately uses a literal appID profile. Its generated authoring schema
retains `Literal:true` and reports only `AcceptedForms:[literal]`; the native
wire probe vocabulary does not widen the new named API. Rich, reference-valued,
historical and malformed descriptor forms retain exact native import. No name,
team identifier or provider selection is invented.

**Lightroom group.** A native ExtensionInput reference supplied as presetGroup
was normalized to `Color`. An Ask attachment was preserved. Named authoring
therefore accepts literal choices or Ask. The original schema generator's coarse
attachment vocabulary needs an explicit facet for this one field because its
native variable list contains only Ask. The action guard still rejects every
other native reference kind. Other stored shapes keep their
original wire through exact native import.

**Lightroom preset.** The native picker uses
`WFINObjectSubstitutableState`. Observed references and Ask are supported.
Static opaque INObject selections are left to the exact native path; no object
identifier is guessed. The retained empty-string probe became null and was
invalid, and this failure remains part of the original evidence.

**Reference kinds.** Content/image/file inputs use the observed picker kinds,
including ActionOutput, Variable, ExtensionInput, Clipboard and CurrentDate;
Ask is excluded for these input pickers. Preset and Boolean/string-state
references use the corresponding observed native kind allowlists. Literal
content is rejected before generic compiler promotion can create a producer.

## Import and serialization

The component uses the original parameter/reference encoders and the original
strict full-workflow verifier. Only the exact three string-state picker pairs
receive native attachment handling. The Share appID renderer recognizes the
one-key BundleIdentifier string shape; extra fields are preserved by the exact
native fallback. Literal braces use Legacy RawString or ordinary V2 text and
remain literal. A narrowly scoped raw-string admission preserves the original
literal-only appID contract; interpolation and dynamic app descriptors remain
rejected by named authoring.

Both XML and binary inputs, Legacy and V2 source, and hybrid/lossless import
paths are covered by the focused suite. Required-input absence stays distinct
from an explicit empty parameter dictionary. Existing provenance, UUIDs,
unknown values, ordered workflow actions and original raw import remain part
of the strict comparison.

## Original native evidence

The metadata reader instantiated all four actual action classes and eleven
fields. A separate finite constructor/serialize-only probe recorded 17 cases
and 47 parameter states. Of those states, 46 were valid and 43 preserved the
submitted typed JSON representation. The four differences are the two app
descriptor enrichments, Lightroom group normalization and the invalid empty
preset. These are recorded boundaries, not an all-green native cohort.

The exact original sources and observations are in the
`apple-builtin-content-delivery-*-20261206.json` test fixtures. The original
probe was reused byte-for-byte. No provider/account operation, app launch,
Shortcut execution, UI test, signing or distribution occurred in these probes.

## Actual qualification

The final result is **915 distinct accepted named Go identities across thirteen
test methods**, including **720 strict whole-workflow cells**. Counts include
named parents and are reconciled from the original raw streams. This is an
incremental qualification, not one clean full-suite run.

| Retained cohort | Actual result | Meaning |
| --- | --- | --- |
| Absent-feature baseline | 9 named failures | Four APIs × Legacy/V2, plus parent |
| Shared-seam baseline | 113 runs: 95 PASS, 18 FAIL | Exposed exact native picker/app import gates and V2 input promotion |
| First full candidate | 530 runs: 522 PASS, 6 FAIL, 2 unterminated | Ask schema failure; negative harness reached original process exit |
| Ask-only repair | 38 PASS | One-field generator facet, unchanged Ask-only guard |
| Previously uncompleted cases | 363 runs: 358 PASS, 5 FAIL | Exposed raw literal import and a wrongly encoded V2 interpolation fixture |
| Final literal delta | 22 PASS | Exact Share RawString admission and corrected V2 f-string negative |
| Independent-peer schema baseline | 1 FAIL | New assertion exposed an overly broad appID AcceptedForms field |
| Share schema correction | 23 PASS | One new schema identity and 22 affected Share controls; earlier identities are counted once |

The negative tests use the existing mobile compilation error boundary and check
the returned error, requested mode and absence of output. All 21 invalid input
cases remain. The corrected V2 negative uses actual `f"…"` interpolation;
ordinary V2 quoted braces remain positive literal coverage. Original failed
fixtures, logs, exact patches and command receipts are retained.

The pre-peer CLI build, 595-entry catalog and generated-schema verification passed
with all source inputs unchanged. Four new source fixtures produced original
workflows with **4, 4, 7 and 9 actions**, including **12 real prior-producer UUID
edges**. Their original producer binary is SHA256
`11181f5a4023e8648e86f06d7c700078ff2c87ed243c05b004e582b8353ad9fa`.
The original Legacy and V2 serializers produced these files directly.

The independent review then narrowed only the new Share appID schema facet.
The original generator changed exactly that one AcceptedForms field; all prior
591 registry bytes and all 595 catalog objects were preserved. Its new assertion
first failed against the retained pre-correction schema, then passed with the
22 affected Share literal/interpolation controls. Original regeneration, build,
catalog and generated-schema verification all passed on the frozen correction.
The final source binary is SHA256
`ea92898b8df0a6bc014530e3db6388da8ea1f3d2105003d109e3709127a36241`.
The four workflow fixtures and native observations above were not replayed; they
remain bound to their original producer and exact unchanged action serializers.

A separate finite native call used exactly the four content records in the
compiled dynamic V2 workflow. All **10 parameter states** were valid, nonmissing
and typed-JSON exact. Its six native content/picker reference edges point to
actual preceding producers in the untouched complete workflow. Common action
UUID/name metadata is retained in the original workflow and projection
manifest; this parameter-state probe does not claim a native whole-workflow
execution. The original 17-case boundary probe was not replayed.

The complete evidence packet retains the original source/input hashes,
producer commands, streams, failed cohorts, corrected fixtures, original
native observations and independent peer receipt. Qualification and source
manifest files are under
`docs/apple-runtime/evidence/content-delivery-20261206/`.

## Integration and limits

This component is an isolated child of PR48. Final integration remains with
the existing integration owner. The original `convertImage`, Books correction,
Trello/Instapaper presence guards, unknown-wire fallback and general strict
equality remain unchanged. No old owner lease is released.

These results cover authoring, strict import and data-only native construction
on the recorded Mac host. They do not establish current installed provider
availability, account access, runtime delivery, native UI/AX behavior, iOS/Watch
support, signing, TestFlight distribution, the full original CI/56/179 gates or
overall product acceptance. The static Lightroom INObject profile and richer
Share app descriptors remain exact-native import paths.
