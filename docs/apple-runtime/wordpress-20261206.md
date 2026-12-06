# WordPress native action authoring

This component adds `postToWordPress` for Apple's bundled
`is.workflow.actions.wordpress.post` action. The API exposes all 18 parameter
states observed on macOS 27.0 (26A428), preserves native output references, and
supports verified natural import where the authored representation can reproduce
the complete original workflow. WordPress is a bundled third-party service action,
not a new App Intent binding.

The isolated source base is PR39 commit
`b635979e050bd58f23d14e4c928fe2eed276452e`. Its live catalog has 588 entries after
this addition; the previous 587 records are unchanged. The corrected Books
lineage and original compiler, serializers, import provenance, strict equality,
and Pure engine remain intact.

## Parameter contract

The content argument is required. All other arguments are optional and have no
source defaults. Native picker text is opaque, author-supplied data: no account
records, blog records, provider choices or enum identifiers are fabricated.

| Argument | Native key | Authored type | Native state |
| --- | --- | --- | --- |
| `content` | `WFInput` | variable (required) | `WFVariableParameterState` |
| `title` | `Title` | text | `WFVariableStringParameterState` |
| `account` | `WFAccount` | text literal | `WFStringSubstitutableState` |
| `blog` | `Blog` | text literal | `WFStringSubstitutableState` |
| `postType` | `Type` | text | `WFStringSubstitutableState` |
| `format` | `Format` | text | `WFStringSubstitutableState` |
| `status` | `Status` | text | `WFStringSubstitutableState` |
| `categories` | `Categories` | text | `WFStringSubstitutableState` |
| `tags` | `Tags` | text | `WFStringSubstitutableState` |
| `advanced` | `Advanced` | bool literal | `WFNumberParameterState` |
| `allowComments` | `AllowComments` | bool | `WFBooleanSubstitutableState` |
| `slug` | `Slug` | text | `WFVariableStringParameterState` |
| `excerpt` | `Excerpt` | text | `WFVariableStringParameterState` |
| `date` | `Date` | text | `WFDateFieldParameterState` |
| `template` | `Template` | text | `WFStringSubstitutableState` |
| `featuredImage` | `ThumbnailImage` | variable | `WFVariableParameterState` |
| `showCustomFields` | `ShowCustomFields` | bool literal | `WFNumberParameterState` |
| `customFields` | `CustomFields` | dictionary literal | `WFDictionaryParameterState` |

The action returns a native URL reference. The generic reference output type is
retained rather than coercing that URL into an authored string.

`postType`, `format`, `status`, `categories`, `tags`, and `template` use
the observed `WFStringSubstitutableState` attachment carrier for references.
Ordinary title, slug, excerpt and date text keep the original text/token codec.
Their dynamic values are not assigned invented enum values.

Account and blog authoring is literal text, matching the native pickers' empty
variable-choice lists. Advanced/showCustomFields are literal Boolean controls.
Content and featuredImage accept native references; plain literals and Ask are
rejected before V2's general content-to-producer promotion. Literal dictionary
values are flat text only. Numeric, Boolean, nested or runtime dictionary values
remain available through exact native import when present in a saved shortcut.

## Examples

V2:

```cherri
let body = text("Synthetic example")
let post = postToWordPress(body,
    title: "Synthetic title",
    advanced: true,
    allowComments: false,
    showCustomFields: true,
    customFields: {"source": "Cherri", "empty": ""})
getVariable(post)
```

Legacy:

```cherri
const body = text("Synthetic example")
const post = postToWordPress(body, "Synthetic title")
getVariable(post)
```

These examples describe authored workflow data. The qualification did not execute
a WordPress action or create, update or delete an account, blog or post.

## Presence and native empty dictionaries

Omitted arguments and optional nil stay absent. Empty strings, false, inactive
advanced fields and explicit empty dictionaries retain their own meaning.
Providing fields does not implicitly enable an expansion control.

Actual Apple state inspection exposed a material empty-dictionary distinction.
The original automatic Dict parameter codec writes `Value: {}` for an empty
dictionary. WordPress's native dictionary state accepted that input according to
its validity flag but serialized it to null. An explicit empty
`WFDictionaryFieldValueItems` array was preserved.

The repair is limited to this exact native action identifier, the `CustomFields`
key and an empty authored dictionary. It reuses the project's existing
`WFExplicitDictionaryFieldValueWrapper`. Nonempty dictionaries and all other
parameters use the original automatic codec. The repaired boundary workflow was
compared as a complete typed tree: only that one empty field changed, while
headers, other actions, false controls and empty text remained identical.

The original missing-items form remains lossless through exact fallback.
It is not normalized during import. Both original producer examples are retained:
the standalone Dictionary's explicit empty array and the automatic HTTP header
parameter's missing-items form. The intermediate compiler-only oracle correction,
the actual native failure, and the final product repair are all preserved.

## Import and reference boundaries

The importer retains its original strict whole-workflow proof for both
frontends. The only dynamic-string planner change delegates the exact WordPress
identifier and six observed keys to the existing attachment renderer. The V2
analyzer has matching narrow carrier admission and a WordPress-only content
reference guard.

Qualified fields use the named callable only after proof. Historical token-string
picker carriers, saved account objects, account/blog references, integer or
dynamic expansion controls, numeric dictionaries, whole-dictionary references,
literal content/image values, unknown fields, and absent/empty complete parameter
dictionaries stay exact when they cannot be represented by the authored API.
The Trello-only omitted-parameter witness was not broadened.

The original V2 adapter supplies RawString for ordinary text and typed dictionary
cells for literal dictionaries. The new validator explicitly accepts those
original representations. Text keys and values must have no reference
attachments; the validator does not build or replace the dictionary serializer.
Legacy's interpolation-bearing map strings are rejected in this literal slot.

## Qualification

The final accepted Go result is an **incremental union of 512 distinct named
identities across nine top-level methods**, including **376 strict full-tree
cells** spanning XML/binary input, hybrid/lossless fidelity, and Legacy/V2 output.
It is not a single 512-test green execution. Named counts include parent tests.

| Retained run | Actual result | Meaning |
| --- | --- | --- |
| Absent-feature baseline | 3 named failures | The callable was missing in both frontends; existing reference controls succeeded |
| Initial carrier/reference cohort | 117 runs, 102 passes, 15 failures | Exposed missing natural import and V2 literal promotion |
| First expanded cohort | 157 started, 154 passed, process exit 1 | Three identities did not complete after the new validator rejected the original V2 representation |
| Expanded candidate after representation repair | 487 runs, 484 passes, 3 failures | Remaining failures were the two empty-dictionary expectations and their parent |
| Original-parameter oracle delta | 19 passes | Matched the original automatic parameter codec; native acceptance was still pending |
| Actual native empty-field repair delta | 29 passes | Verifies the explicit empty wrapper and strict raw fallback for the older missing-items form |

The final native evidence is also incremental: five previously accepted cases
covering 43 parameter states are retained from producer
`9801ca7763c09529fa46ac90932f13772b099710015ea05d0d9f030078dc6c24`;
the repaired case contributes six states from final producer
`cc9a33405773d363f73582bb293d6758821f3791a2c620415c9898c9b9681d3a`.
Together these are six accepted cases and 49 preserved typed states. The earlier
49-state run with one lost value remains intact. All six repaired-case validity
flags are true and the serialized values are exact.

The real compiled workflow includes nine verified producer-reference edges,
including the native post result used by a later action. Full 18-field Legacy
and V2 projections were identical before native state inspection. Final CLI
build, unchanged 588-entry catalog, original schema verification, the affected
fixture compile and native state probe all exited zero.

A Python source-encoding admission failure occurred before any command. An
ASCII transport wrapper then wrote the identical UTF-8 program. A later
controller expected output at the requested path, while the actual unsigned
files were found beside the input source. Those receipts remain; successful
builds, catalog extraction and the first full-field compile were reused without
replay. Neither failure is represented as a product-test pass.

## Evidence and review scope

The machine-readable contract is
[`apple-builtin-wordpress-native-contract-20261206.json`](../../tests/apple-builtin-wordpress-native-contract-20261206.json).

The [qualification record](evidence/wordpress-20261206/qualification.json),
[manifest](evidence/wordpress-20261206/manifest.json), and
[original-file transfer map](evidence/wordpress-20261206/original-file-map.json)
bind the source, original metadata, probes, fixtures, complete logs, failed
attempts, corrections and final results. Compressed originals retain their
decoded byte counts and SHA-256 values; the map identifies every source file.
Go source snapshots under evidence are compressed so they do not create
additional Go packages.

This is a scoped source component for integration. Provider/account execution,
the WordPress service's current availability, device UI observation, full project
CI, 56/179 acceptance integration, signing and release are outside these receipts.
The primary integration owner retains those gates.
