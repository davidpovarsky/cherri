# Compile-time metadata arguments

The canonical action catalog marks filterNotesNative.filter with
compileTimeMetadata: true. The typed language schema exposes its accepted form
as "metadata". This describes the outer predicate container consumed by Cherri's
existing Notes builder. It does not declare a generic runtime attachment or a
pure-literal requirement.

The original frontend boundaries remain:

| Input | Legacy | V2 |
| --- | --- | --- |
| Inline dictionary or predicate list | Accepted by the existing Notes builder | Accepted by the existing Notes builder |
| Direct immutable dictionary binding | A direct const dictionary is accepted | let remains a runtime value and is rejected |
| Immutable list binding | The Legacy parser rejects array constants | A runtime binding is rejected |
| Mutable binding, alias, Ask, action result or transformed reference | Rejected | Rejected |
| Native serialized literal table containing explicitly authored token leaves | Original encoding rules apply | Existing token leaves and producer relationships are preserved |

The metadata form keeps the original token codec. The action builder remains
responsible for predicate shape, operator validation and the one direct Legacy
binding boundary. A consumer must not turn this capability into a variable picker
or recursively resolve aliases. Other Notes fields keep their own contracts:
sortOrder, for example, still accepts and preserves a real dynamic value.

The catalog parameter acceptance gate now records successful literal controls and
actual runtime rejections for every declared metadata parameter, in addition to
the six original dimensions. It selects a declared runtime-capable parameter for
the dynamic reference dimension. A failed, untested, blocked or inapplicable
metadata control cannot satisfy the gate.

The correction follows the retained original 717-entry migration failure. All
1,434 original native captures and 717 structural roundtrips passed in that
diagnostic; the only failed dimension had selected the compile-time filter slot
as a runtime variable. The original failure and complete report remain retained.
This change does not establish Apple action execution or device acceptance.
