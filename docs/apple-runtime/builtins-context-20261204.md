# Native builtin authoring: screen context, places, wallpaper and shared albums

This addition uses Cherri's existing canonical action definitions and original
parameter serializers. It introduces four named callables; it does not change
the generic parser, import engine, V2 result boundary or Pure.

| Callable | Native action identifier | Native contract |
| --- | --- | --- |
| `getOnScreenContext` | `is.workflow.actions.getonscreencontext` | Fifteen content types, two scopes, optional boolean limit switch, and integer limit |
| `findPlaces` | `is.workflow.actions.searchlocalbusinesses` | Query, optional location, length quantity radius, and relevance/distance ordering |
| `switchWallpaper` | `is.workflow.actions.posters.switch` | Native wallpaper input through `WFPoster` |
| `postToSharedAlbum` | `com.apple.mobileslideshow.StreamShareService` | Native photo input through `ImageInput` and the original share extension |

## Authoring

V2 examples:

```cherri
getOnScreenContext("URLs", scope: "Focused App Only", limitEnabled: true, limit: 10)
findPlaces("coffee", location: ShortcutInput, radius: qty(2, "km"), sortBy: "Distance")
findPlaces("coffee", radius: qty(ShortcutInput, "mi"), sortBy: "Distance")
switchWallpaper(ShortcutInput)
postToSharedAlbum(ShortcutInput)
```

Each example is independent: `ShortcutInput` must contain the content appropriate
to that example. Wallpaper and shared-album actions require supporting devices,
installed Apple capabilities and the native permissions or interaction they
normally require. Compilation does not establish that these prerequisites exist.

Legacy uses positional arguments and the existing includes for the two DSL
definitions:

```cherri
#include 'actions/settings'
#include 'actions/photos'

getOnScreenContext("URLs", "Focused App Only", true, 10)
findPlaces("coffee", ShortcutInput, qty(2, "km"), "Distance")
switchWallpaper(ShortcutInput)
postToSharedAlbum(ShortcutInput)
```

The two Go definitions are registered directly in the canonical `actions` map.
Their enumerations are registered before compiler baselines are captured.
The existing language-schema generator derives V2/editor data from that same
catalog. No parallel product catalog is introduced.

## Defaults and native constraints

`getOnScreenContext()` preserves Apple's defaults: Images, All Visible, disabled
limit, and a stored limit of five when a default is emitted. Scope is a macOS
parameter. Apple's metadata advertises no variable types for these four
parameters. The existing literal flags enforce ordinary authoring; a local check
also rejects the Legacy parser's generic `Ask` exception for this action.

The public limit is an integer from 1 through 100, matching the declared native
stepper bounds. The original Apple deserializer also accepts archived values zero
and 101; this observation is retained in the fixture. Authoring validation must
not be described as proof that Apple's runtime rejects those archives.

`findPlaces("coffee")` leaves the location and radius absent. Native location
defaults to the current location. The native radius is locale-dependent: the
observed Mac state uses a kilometre quantity with a comma decimal separator.
Hardcoding a US distance would change native behavior.

The radius uses the existing `WFQuantityFieldValue` codec. A dynamic magnitude
is a bare native variable dictionary inside `Value.Magnitude`, rather than a
text representation or an extra token-attachment wrapper. Its 22 accepted unit
identifiers come from the native radius parameter; they differ from Cherri's
generic Length enumeration. Radius is relevant to distance ordering.

The V2 all-default `getOnScreenContext()` shape has no parameter dictionary.
The original importer deliberately selects exact native fallback for this absent
shape. The test requires `EXACT_NATIVE_FALLBACK`, the exact native identifier and
absence before and after every strict round trip. Explicit calls and the other
supported input shapes retain the named import requirement; neither Nothing nor
the generic absence-preservation policy is changed.

Negative argument cases use the original unsigned `compileForMobileMode` entry
point so action-specific errors return diagnostics and no partial plist/signed
bytes through the production embedded boundary. The direct CLI-style error path
was observed to exit with status one and was not mislabeled as a complete test
suite.

## Original sources and evidence boundary

Definitions were collected from the original bundled Apple provider on
macOS 27.0, build 26A428, using the retained extractor at
`frontboat/shortcutkit@ee52c32937053268e4a035eba4b372fe77ec6411`.

| Retained original source | SHA-256 |
| --- | --- |
| Complete 432-definition native provider snapshot | `26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3` |
| Native parameter state/default/choice observations | `06b366298ff47ce08d60120cc09a888a6c34b80e69773bf8642a704e60aacaad` |
| Native submitted-state decode/serialize observations | `b2a27298848ee5ebe4fd4a52411e2c9d50d91d080db902309f17c3f33a29f511` |

`tests/apple-builtin-context-metadata-20261204.json` contains a bounded public
projection of these observations. The native provider created action and
parameter-state objects and serialized public synthetic values. It did not
execute these actions, query personal content, follow a podcast, change
wallpaper, post a photo or run a signed shortcut.

The private retained corpus independently contains a Find Places action whose
radius magnitude is a native variable dictionary. No private input, variable
name, UUID, search query or filename is included here.

## Verification

The final scoped verification composes **282 distinct named checks** across
retained runs: seven parent tests and 275 subcases. This is composed evidence,
not a claim that a single full-suite run passed. Every started named case has a
terminal result in the accepted continuation, and the latest relevant result for
each case passes.

| Check family | Distinct subcases |
| --- | ---: |
| Independent native catalog contracts | 7 |
| Legacy and V2 authored graph checks | 24 |
| XML/binary, hybrid/lossless, Legacy/V2 exact round trips | 192 |
| Original native quantity/attachment state comparisons | 8 |
| Invalid argument rejection | 44 |

The four new callables contribute four catalog contracts, 14 authored graphs,
112 strict round-trip cells, eight native-state comparisons and 32 negative
cases. The original three-action batch remains covered by its 108 named checks.
The final Find Places repair was verified separately by 65 named checks covering
the native unit domain, omitted and dynamic quantities, catalog identity and
48 affected round-trip cells. All 65 passed without skips.

The initial default-shape assertion and the interrupted direct-error negative
run are retained as unsuccessful attempts. The targeted default-shape correction
passed ten named checks. The subsequent rejection gate exposed that the generic
quantity codec did not enforce a parameter's unit enumeration; the action-local
guard now uses the same registered native unit enum without changing quantity or
Duration semantics elsewhere. Its two previously failing unit cases now pass in
both dialects through the production embedded API.

The component build exported 511 canonical catalog entries: 503 named callables
and eight compiler constructs. The original schema
generator produced a derived registry used through a Go overlay; shared tracked
outputs are generated once by the integration owner. The retained extraction
binary predates the final action-local unit guard and is not a release binary.
The focused Go package compiled and tested the repaired production source.


The focused checks cover canonical field/default/enum contracts, Legacy and V2
compilation, XML and binary plist import, hybrid and lossless modes, exact
whole-tree round trips including UUID and field presence, native quantity and
attachment state comparisons, and invalid argument cases. An absent empty V2
parameter dictionary is accepted only for an all-optional call; round-trip checks
continue to preserve whether the original dictionary was absent or present.

These are authoring and structural fidelity results. Signed Apple action
execution, a complete iOS 27 inventory, native product acceptance and final
consumer generation remain separately coordinated gates.
