# Apple native built-ins: display and iTunes detail coverage

## Scope and source

This batch adds four named callables for three native Apple action identifiers through the existing standard action definitions:

| Callable | Original native identifier | Public contract |
| --- | --- | --- |
| `setAlwaysOnDisplay` | `is.workflow.actions.display.always-on.set` | Required Boolean status; optional `showWhenRun`, native default `true`. |
| `toggleAlwaysOnDisplay` | `is.workflow.actions.display.always-on.set` | Native `operation: toggle`; optional `showWhenRun`, native default `true`. |
| `getiTunesArtistDetail` | `is.workflow.actions.properties.itunesartist` | Dynamic artist input plus one of the seven native property identifiers. |
| `getiTunesProductDetail` | `is.workflow.actions.properties.itunesstore` | Dynamic product input plus one of the fifteen native property identifiers. |

The original `toggleSet` macro emits both display callables. Its existing set variant omits the operation key, which the original Apple state serializer accepts as the native default `set`. Its toggle variant emits `operation: toggle` and does not add an `OnValue` field. The macro's required status argument and output behavior are unchanged.

The iTunes getters expose the actual native property enumeration, including differences between artist and product properties. The selected property may produce different content types, so their result remains a dynamic value that can be assigned and used by subsequent actions.

Source evidence was read on macOS 27.0, build 26A428, on 2026-12-04. The sanitized fixture is `tests/apple-builtin-media-settings-metadata-20261204.json`:

- Full original WFBundledActionProvider/legacy intent inventory SHA256: `26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3`.
- Original generated parameter definitions and states, `next-candidates.json`, SHA256: `ad1b586c89c0dd1471933eb19e2501cd9004d7910529b64cdf894da48cf8c1eb`.
- Original native action construction and serialization, `next-wire.json`, SHA256: `6a3843722529f491e221bd11f73f7aed6e7a35755596e7e7aae7a6b040099041`.

The latter two sources are retained under `/Users/m1/builds/cherri-action-coverage-ca9ecd5f/builtin-native-probes` on the authorized Mac host. The full inventory is retained on the development server under `evidence/builtins/native-macos27/builtin-actions.json`. The projected fixture is a test oracle, not a second product catalog.

## Platform and execution boundaries

Apple marks Always On Display disabled on Desktop and Watch, describes the setting as belonging to iPhone, and declares device capability/idiom resources. The existing `!mac` standard-definition modifier carries the supported compiler exclusion. No minimum OS version, device list, AppIntentDescriptor, Team ID, or fixed UUID was inferred. Apple applies the remaining hardware capability checks at runtime.

The observed iTunes definitions expose public properties through WFContentItemPropertiesAction. These observations prove their native identifiers, parameter metadata, and serialized action shapes. They do not prove that every selected property has a value for every store item, or that an Apple Store service is available in every region.

Native evidence was obtained by constructing and serializing original Apple action and parameter objects. The actions were not executed, no device settings were changed, and no signed device run is claimed.

## Acceptance

The original compiler build, live catalog export, original schema generator and focused Go tests all passed on 2026-12-04. The isolated component catalog contains 515 entries: 507 named callables and eight compiler constructs. Shared integration has additional independently owned App Intents and is counted separately.

The gate reported **152 distinct named PASS events**, with no failed, skipped or unterminated tests: six parent tests and 146 subcases.

| Checked contract | Subcases |
| --- | ---: |
| Canonical identity, native enum/default and capability metadata | 4 |
| Authored Legacy/V2 action graphs | 12 |
| Strict XML/binary × Legacy/V2 × hybrid/lossless round-trip cells | 96 |
| Exact original Apple parameter-state comparisons | 8 |
| Invalid argument rejection through the embedded compiler | 14 |
| Supported iOS and rejected macOS authoring targets | 8 |
| Getter output UUID connected to its actual consumer | 4 |

The strict import checks compare the complete original decoded workflow tree and require the supported named callable in hybrid source. Native wire checks compare actual public parameter dictionaries with Apple serialization; UUIDs come from the original compiler and are preserved by the full workflow checks. Invalid argument checks require errors without a partial Plist or a signed result.

The gate used `go test -mod=readonly -p 2 -count=1 -json -overlay=<derived-overlay.json> -run '^TestAppleBuiltinMediaSettings' .`. The overlay was derived from the exact live candidate catalog by the existing `tools/language-schema` generator. It did not edit a tracked generated registry.

Retained GCP evidence is under `evidence/builtins-next/component01`. The receipt SHA256 is `2f8da92734259f2abbcf0001297a6a49d2ef9de0d3f4a20614712781ef2a9ef6`; all frozen production/test fixture hashes were unchanged at gate completion, and all owned process groups were absent on readback. The test step completed at 16:14:12 UTC.

The catalog-extraction binary SHA256 is `04360715961c60220bcabef36c26d2b07a3791d471a9439aaccbab5a39385bf6`; catalog SHA256 is `8e4707a3a96c8bba4d0a567e3deb9f0ea937b1f1a93646c1422c4fac3f639953`. This binary is an extraction artifact from the isolated linked worktree, not a signed or qualified release artifact. The focused test package compiled the new generated registry through the overlay.

These results establish authoring, metadata and structural fidelity for the tested variants. Apple action execution, hardware acceptance and signed device runs remain unperformed.

Shared generated catalog, documentation, editor, Skill, and Preview consumers are regenerated by the integration owner from the canonical definitions. No generated product artifact is maintained independently in this branch.
