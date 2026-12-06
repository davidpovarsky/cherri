# Apple Preview document and page workflows

## Scope and source

This component extends the original shared Cherri action registry with 17
Preview.app App Intents and their 30 original parameter positions. It uses the
existing Legacy and V2 canonical emitter, generated schema/catalog, strict
whole-workflow importer and decompiler. It does not create a second compiler,
action catalog or native document engine.

The original installed source is Apple Preview 11.0 (1147), bundle
com.apple.Preview, with a declared minimum system version of 27.0.
The original extract.actionsdata has SHA-256
7fd574921e8051deb2c0683c7c472e66e15492ceb61973f5c053f1fbb32c1e20.
The original Info.plist SHA-256 is
1f19e9d750cd78d36e3176c47cfe59ec6523b992b686c5d4646ab07ece851c7e.
Every selected source declaration is discoverable and has no required capability
or explicit macOS obsoletion in this snapshot. These facts do not establish
availability on another Apple platform.

One bounded local native observation produced all 17 actual
INAppIntentDescriptor records and all 30 native parameter helpers. Descriptor
fields, including Apple's placeholder team identifier, come from those original
records. No identifier or native entity value is inferred from another app.

## Authoring contract

Document/page entities and file values require supplied native references.
Their arrays also allow an explicit empty array. The exact 19 such positions
reject ordinary scalar/dictionary/nonempty content-array promotion before both
compiler frontends can turn them into unrelated output actions. Runtime
compatibility of a supplied value is a separate requirement.

The two original enums are retained case-for-case: export DocumentType has
jpeg, png, tiff, heic, pdf; PageSelector has current, previous, next, first, last,
all, specific. Unknown options are not converted into a supported natural call.

The optional page-number argument is an array of literal text or a native
reference. Apple's multiple-value helper serializes an empty array as [],
two strings as an array, and one string as a scalar string, including the empty
string. The canonical emitter and narrowly scoped reverse adapter preserve
these actual shapes. This rule applies only to
com.apple.Preview.GetPagesIntent.pages.

The original dimension fields use native Double helpers. Numeric literals and
qualified references are supported; Boolean, text, entity and file inputs are
not treated as dimensions. The native JSON receipts preserve numeric values
but do not retain NSNumber's internal storage encoding. Strict compiler
round trips retain each emitted Plist integer/real distinction.

All four optional fields retain absence on omission or explicit nil. Native
declared defaults are recorded in the original metadata and are not injected
into authored calls. Required Boolean and selector fields remain required even
when the original metadata names an initial UI choice.

Thirteen declarations have an original result type. Close, delete-page,
insert-page and search operations declare no result. Search opens native
document search; it does not return a search-result collection.

## Original native observations and limits

The first native producer constructed 149 finite synthetic states exactly
once: 137 were valid and 12 enum literals were refused. Among the valid states,
129 serialized exactly as supplied; two singleton page lists and six numeric
text-token references normalized to their original native representation.
The accepted references cover ActionOutput, ExtensionInput and Variable.
Synthetic identifiers label parameter-state inputs only and are never
presented as user documents or successful provider execution.

The retained raw native observation is
testdata/apple-preview-workflows-native/native01.json, SHA-256
90d8dbd0475fe08658eef6de4e6df0ab69b0b984e8c5a4e85260567782573bff.
Its 12 refused states remain refused. They are not dropped from the denominator.

Read-only native inspection found that the detached enum helper has nil
enum metadata and an empty possible-state collection. The original helper
overload receiving an actual fully qualified action identifier retained the
same missing context. An original indexed metadata request then terminated
with SIGSEGV before returning a definition or constructing any states.
These failures remain in the private evidence and are not a reason to invent
an allowed-value definition or to bypass native validation.

**The 12 enum-literal native-validation gates remain open.** The original source
case lists and their observed literal serialization can be checked independently,
but compilation/import success is not completion of these native gates.
Native document/provider execution, user-interface acceptance, target-device
availability, signing and full-product acceptance remain separate.

## Compiler and import validation

The actual isolated Linux CLI built successfully from the e7b8956e integrated
634-action base with the 17 additions. Its catalog contains 651 actions.
Every one of the 634 prior full catalog objects and generated schema blocks
was compared and preserved exactly.

The retained build controller's first registry pattern counted zero blocks;
that value is not preservation proof. A separate parser for the actual
generator layout required exactly 634 old and 651 new blocks and compared
every complete old block. Both original receipts are preserved.

The new focused tests use the original Apple source and original native
observations as their oracle. They exercise Legacy/V2 authoring, actual earlier
producer UUIDs, native reference carriers, optional omission, rejected source
values, and XML/binary × Legacy/V2 × hybrid/lossless whole-tree comparisons.
The original strict comparator is unchanged. The source-bound final test
binary passed 1,397 distinct named tests across ten parents, including 1,032
whole typed-tree import cells and sixteen classic semantic-decompiler cases.
The earlier 1,372 passes are superseded rather than added again after the
scoped integral-real correction.

The additional classic-decompiler check found that an integral real dimension
such as 480.0 was printed as 480 and recompiled as a Plist integer. The correction
preserves explicit real spelling only for Preview ResizeIntent width/height.
It leaves all other action families, integer values, native references and the
original comparators unchanged. The original failure and test-only Unicode
fixture failure remain retained. No previous 634-action suite or accepted
native parameter states were replayed.

The complete source examples are
tests/apple-preview-workflows-20261206/workflow-legacy.cherri and
workflow-v2.cherri. They contain every original operation, thirteen explicit
result bindings and genuine earlier producer edges. Their document operations
have not been run against user data.

## Delivery boundary

This work belongs to Asana task 1221201900020635, branch
final/apple-preview-workflows-af233cf2, as a distinct source cohort after the
integrated 634-action product. It is unrelated to the preview-shortcut renderer
or the native Cherri visual-editor preview. Generated consumer data must come
from this same canonical registry after qualification; no consumer maintains
another hand-written action table.
