# Original-Pure WordPress authoring

This opt-in module adds **two authoring profiles for one observed native WordPress action and its 18 fields**. It uses unchanged Original Cherri action declarations, named output references and the existing `#ref` / `&dictionary` extension point. It does not modify Pure, the Pack assembly, component locks, consumers or the compiler.

The native identifier is `is.workflow.actions.wordpress.post`, class `WFWordPressPostAction`, provider `WFBundledActionProvider`. The source contract is the byte-pinned [Cherri PR45](https://github.com/davidpovarsky/cherri/pull/45) at `3a09efb397e865cd72643db7c1762a9b61b35057`; [native-contract.json](native-contract.json) contains the observed metadata. No App Intent descriptor or provider account is fabricated.

## Authoring

Include [wordpress.cherri](wordpress.cherri) and compile with the original compiler:

```cherri
#include 'tools/pure-pack-wordpress/wordpress.cherri'

const content = "A draft written in Cherri"
const post = purePostToWordPress(content, "My draft")
const result = "Post {post}"
```

```sh
/path/to/qualified-original/cherri example.cherri --no-ansi --skip-sign
python3 tools/pure-pack-wordpress/verify_wordpress.py example_unsigned.shortcut
```

The verifier is required for this bounded profile: the original language accepts some global, mutable and encoded values beyond the qualified native shape. The verifier only reads the original artifact. It neither repairs a plist nor runs an action.

Both profiles have the same positional arguments, listed below. Only `content` is required. Omitting an optional argument or supplying `nil` leaves its native key absent. An empty string and `false` remain present. Controls do not silently remove the child fields when absent or false.

| Position | Argument | Exact native key | Qualified value |
|---|---|---|---|
| 1 | content | WFInput | Earlier uniquely identified named output |
| 2 | title | Title | Literal text or original token string |
| 3 | account | WFAccount | Opaque literal text |
| 4 | blog | Blog | Opaque literal text |
| 5 | postType | Type | Literal text in the first profile; output reference in the second |
| 6 | format | Format | Same profile rule |
| 7 | status | Status | Same profile rule |
| 8 | categories | Categories | Same profile rule |
| 9 | tags | Tags | Same profile rule |
| 10 | advanced | Advanced | Literal boolean |
| 11 | allowComments | AllowComments | Boolean or earlier named output attachment |
| 12 | slug | Slug | Literal text or original token string |
| 13 | excerpt | Excerpt | Literal text or original token string |
| 14 | date | Date | Original text/date carrier, including token strings |
| 15 | template | Template | Same profile rule as the other five picker fields |
| 16 | featuredImage | ThumbnailImage | Earlier uniquely identified named output |
| 17 | showCustomFields | ShowCustomFields | Literal boolean |
| 18 | customFields | CustomFields | Encoded flat literal text dictionary, including explicit empty |

`purePostToWordPress` uses text arguments for the six picker fields. `purePostToWordPressReferences` uses variable arguments for those six fields, producing `WFTextTokenAttachment` rather than an incompatible token string. A caller mixing a literal choice with dynamic choices in that second profile can first create an actual named text producer for the literal choice. No account-specific enumeration is guessed.

[The original reference fixture](fixtures/references.cherri) includes content, image, picker and boolean producers, six real picker references, and use of a preceding WordPress result by the next action. Image placeholders qualify the reference wiring; they do not prove an image's runtime subtype or a remote upload.

## CustomFields without changing Pure

Ordinary Pure dictionaries do not preserve this field's full native representation: text-item zero tags are omitted, empty literal strings can omit their `string` key, and the original empty argument becomes `{}`. Putting an explicit wrapper inside an action's extra-parameter block recursively serializes that wrapper as user dictionary entries. The retained failed prototypes demonstrate those differences.

The module instead permits an original encoded reference for its final parameter. It includes `pureWordPressEmptyCustomFields`, which holds the exact native empty items array. Pass that identifier as argument 18 when an explicitly empty dictionary is intended; use `nil` for an absent field. See [the compiled empty source](fixtures/explicit-empty.cherri).

For a nonempty dictionary, author a UTF-8 JSON object with literal text keys and values:

```json
{
  "שלום": "value 🧪",
  "empty": "",
  "{opaque}": "{notAVariable}"
}
```

```sh
python3 tools/pure-pack-wordpress/encode_wordpress_fields.py fields.json \
  --name articleFields > article-fields.cherri
```

Include the generated source and supply `articleFields` as the final argument. The encoder emits one standard `#ref` declaration; Original Cherri remains the only shortcut compiler. Braces stay literal, Unicode is preserved, duplicate JSON keys are rejected, and no output UUID or account value is generated. Input and encoded native payload are each bounded to 1 MiB, with at most 1,024 fields. Values must be text; nested objects, lists, numbers, booleans and null are rejected.

### Observed numeric normalization

The original `#ref` JSON decoder emits `WFItemType: 0` as **plist real 0**. A new data-only native observation read the actual Pure plist directly through Foundation and retained both submitted and returned plist bytes. Apple accepted the fields and serialized those text-item tags as **plist integer 0**. Exactly three tag paths changed in the nonempty boundary case; every key and string, including empty text, literal braces and Hebrew, stayed exact. The separate explicit-empty case stayed exact in all types, including both false controls.

The guard accepts only integer zero or positive real zero for this text-item tag and reports every real-zero path in `knownNativeNormalizations`. It does not normalize the artifact. Booleans, negative zero, strings, nonzero numbers, NaN and infinity are refused. Tests keep float and integer distinct and assert this precise native transition separately; there is no general numeric equality relaxation.

The observation covered **two new cases / seven native parameter states** on macOS 27.0 ARM64. It created action objects and serialized parameter states. No provider action, account operation, signing, GUI or simulator test was executed. It does not inherit the earlier PR45 native acceptance as a Pure execution result.

## Boundaries

The read-only guard checks exact action keys and carrier shapes, UTF-16 token ranges, literal dictionary cells, canonical output UUIDs, duplicate identities, and earlier named producer resolution. It refuses forward, unknown, ambiguous, global, mutable and transformed references. Parameters of non-WordPress actions are explicitly reported as unverified. Runtime content/image subtypes, account availability, provider choices, server effects and actual posting remain outside this qualification.

The guard accepts only the declared bounded fields. An encoded reference is not permission to insert arbitrary native structures. The original action parser may accept them; the guard rejects them.

## Qualification and retained failures

The unchanged producer is source `bcc0095754e2cc0baaeb4d93dae172b8153b4716` (112 tracked files), binary SHA-256 `cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046`. Every original compile batch checks source cleanliness, all 112 source hashes, the binary and its original build receipt before and after.

Evidence records these separate stages:

- Four actual missing-API failures before the extension. Two correspond to the delivered profiles; two belong to discarded empty-profile prototypes and are retained as historical failures.
- An initial 17-outcome candidate batch whose fixed fixture name overwrote artifact filenames. Its exits are retained, but it provides no distinct-artifact acceptance.
- A repaired 13-output capture. Mandatory per-case artifact capture now fails if exit zero does not produce its own file or if any output escapes the case filenames. This batch exposed real dictionary mismatches in the original prototypes.
- Five subsequent unchanged-Pure compiles for the corrected encoded-field sources: full, references, optional, explicit-empty and encoded-fields. Their original action graphs have 5, 8, 6, 4 and 2 actions.
- **28 distinct accepted test methods**, qualified incrementally: 27 passed in the retained 28-method run; one failed negative-oracle assertion was corrected after reading the actual original `CustomFields: {}` bytes and passed separately. Both intervening failed oracle attempts remain. This is not a single 28-method green run.
- Four actual CLI outcomes: verifier accept/reject and source encoder accept/reject, with exits 0/1/0/1.
- The new two-case native observation described above. All seven states were valid and nonmissing; the three real-to-integer tag normalizations remain explicit.

The source encoder and verifier are production code; [test_wordpress.py](test_wordpress.py) independently compares complete original workflow trees and the native typed evidence. [run_original_pure.py](run_original_pure.py) only captures the bounded original compile process. It neither builds a compiler nor signs or executes a shortcut.

See [provenance.json](provenance.json), the public [qualification manifest](evidence/qualification.json), the [original-file map](evidence/original-file-map.json) and [retained originals archive](evidence/originals.tar.gz). Extract the archive into a separate evidence directory, then run:

```sh
python3 tools/pure-pack-wordpress/test_wordpress.py --evidence /path/to/extracted-evidence
```

Tests read retained outputs; they do not replay the compiler or native observation. The original Pack assembly and its existing consumers are unchanged; adoption remains a separate owner-controlled integration step.
