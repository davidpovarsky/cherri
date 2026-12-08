# Books timer, text size and table of contents

## Source and native observation

Three original, discoverable Books App Intents are added through Cherri's existing compiler, action factory, native descriptors and parameter serializers:

| Cherri callable | Original App Intent | Required inputs |
| --- | --- | --- |
| setAudiobookSleepTimer | com.apple.iBooksX.AudiobookSleepTimerIntent | option |
| changeBookTextSize | com.apple.iBooksX.ChangeFontSizeIntent | changeOperation, target |
| openBookTableOfContents | com.apple.iBooksX.OpenTableOfContentsIntent | book (wire key target) |

The original source has wildcard API availability. No numeric availability floor, output, automatic BookSettingsEntity, default book or installation flag is inferred. The installed Books app's macOS minimum is a package fact, distinct from API availability.

The immutable input identities are the installed extract.actionsdata e1ddff9c5f5f277621781e28f802e4062ac5a86d70fc1707fe4f5bbf06e7e74e and Info.plist 0f53811f67106aad372ffb5329eea953b2c6783fa20e6ddfb33d37b3696d47ba. Exact original declaration, enum and entity objects are retained in installed-metadata.original.json; the independent ToolKit registrations are retained separately. The observation's actual descriptors use TeamIdentifier 0000000000 and contain no ActionRequiresAppInstallation key.

One original Mac1 observation, job_4dd049dd75e4 at 2026-12-07 19:56 UTC, requested three descriptors and six helpers. The native child ran 0.884 seconds. Its complete unmodified output is testdata/apple-books-workflows-native/native01.original.json (SHA256 40de9cab719bc7ecdc3455ff12981665656dd699c09f0a08561279c9f0405985). No action, Books user data, entity/options query or simulator was executed.

| Original state class | Attempted | Native valid | Native refused |
| --- | ---: | ---: | ---: |
| Enum/entity reference attachments | 15 | 15 | 0 |
| Foundation measurements in minutes: 0, 15, -1 | 3 | 3 | 0 |
| Five original enum literals | 5 | 0 | 5 |
| Whole duration reference attachments | 3 | 0 | 3 |
| Total | 26 | 18 | 8 |

The enum literals serialize exactly to their original identifiers, but their five native validation failures remain open. Their source/serialization tests do not convert that observation into native runtime acceptance. These five states are separate from the earlier 63 Preview, Freeform, Shortcuts and Notes enum gates.

## Authoring boundary

The timer's original option IDs are timerOff, timerWhenCurrentChapterEnds and timerCustom. The text-size IDs are increase and decrease. The original enum and entity helpers also retain ActionOutput, ExtensionInput and Variable attachment carriers exactly. Book and settings literals are not synthesized.

Duration uses the original qty(value, unit) constructor. The qualified authoring scope is a finite, nonnegative literal numeric magnitude and the observed literal unit "min". Whole runtime quantities, dynamic magnitude/unit components, Ask, aliases, unobserved units and fabricated raw dictionaries are rejected. Omitting the optional duration leaves it unset. The separate ToolKit ShowWhenRun Boolean is exposed as show; it was not counted as one of the six native helper observations.

The original source explicitly sets LNValueTypeMetadataKeyMeasurementSupportsNegativeNumbers to false. Apple's public IntentParameter duration initializer describes supportsNegativeNumbers as whether the parameter supports negative inputs:
https://developer.apple.com/documentation/appintents/intentparameter/init(description:defaultvalue:defaultunit:defaultunitadjustforlocale:supportsnegativenumbers:requestvaluedialog:inputconnectionbehavior:)-3dz8a

The original helper nevertheless accepted and serialized -1 minutes. Both facts are retained. The compiler's nonnegative authoring check follows the declaration's policy; it does not claim the helper rejected -1. A strict native import preserves an unsupported negative quantity through the existing exact fallback.

The minute-only scope reflects the current native observation. Apple's original default unit is not a statement that other duration units do not exist.

The V2 literal-constructor allowance is confined to a parameter with RawType "qty" and Literal true. It requires a direct unshadowed intrinsic qty call, no lexical block, valid original argument binding, finite numeric literal components and a direct text/raw-text unit. Ordinary quantity parameters retain their existing dynamic behavior.

## Evidence and acceptance

Original source declaration and native observations are separate from compiler, schema, component, structural import, semantic whole-workflow, device and release gates. The production packet is initially source-only; actual results must be recorded by the original generators and scoped qualification producer. No accepted 717 tuple, original 719 catalog object or protected Pure source is replaced.

The original Mac2 admission failed before any native invocation because a foreign archive process owned that resource window. Its 0 invocations and 26 NOT_RUN states are retained in the evidence archive. The separately pinned and independently reviewed Mac1 route produced the observation above, with original resource/time bounds and no permission or credential change.

The eight main acceptance parents cover original evidence, catalog metadata, native values and graph edges, defaults/named arguments, rejected inputs, literal quantity constraints, exact fallback for unknown metadata, and the unchanged original C0 executor on only these three additions. A separate analysis test exercises intrinsic shadowing, blocks, bindings, missing/duplicate arguments and the exact literal-quantity declaration boundary. The complete previous catalog must remain byte-identical, then the original schema and canonical language reference generators must run before source freeze.

Task: https://app.asana.com/1/1219597879016953/project/1219603572114432/task/1221254813120695
