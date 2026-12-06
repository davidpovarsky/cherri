# Source-bound enum member rename

The existing editor service now proposes an atomic rename of a member declared in the current source document. The implementation uses the original parser, analyzer, authorized module resolver and authenticated reference index. It adds `Service.RenameEnumMember`, the `renameEnumMember` operation of `CherriEditorRequest`, and the explicit `cherri/renameEnumMember` LSP extension.

## Native values and original source

An enum member's source name and native backing value are separate identities. An explicit declaration such as `Ready="wire-ready"` changes only its identifier. An implicit declaration `Ready` becomes `Available="Ready"` when renamed to Available. This preserves the original compiler value while authenticated uses change to the new spelling. The original lexer distinguishes an authored assignment; comments, spacing and existing literal spelling remain intact.

The operation reanalyzes the proposed source through the original resolver. It requires unchanged dependencies, the same source/reference coverage, the same declaration identity for every occurrence, unchanged member order and wire values in all authored enums, and unchanged original expression/type/binding meanings. Equal native strings in different enum domains do not establish symbol equivalence.

Only original identifier tokens already authenticated by the reference index are eligible. Imported declarations remain read-only from the importing document. The operation does not discover unrelated importers, rename native Apple enum definitions, mutate an open document, or grant filesystem access.

## Mobile contract

The existing JSON fields and C ABI stay unchanged. A `renameCapability` response for a current-document member reports `kind: "enumMember"` and `renameMethod: "renameEnumMember"`. The client sends the existing request shape with that explicit method:

```json
{
  "method": "renameEnumMember",
  "textDocument": {
    "uri": "file:///example.cherri",
    "version": 12,
    "sha256": "<exact original UTF-8 source digest>"
  },
  "position": {"line": 1, "character": 13},
  "newName": "Available"
}
```

The position is zero-based UTF-16. URI, version, source digest and exact character boundary must match the open document. The response contains the original authorized snapshots and one versioned document edit proposal with its full proposed source and digest. A member with an implicit wire value produces heterogeneous replacement strings: the declaration includes the preserved literal, while uses contain only the new name. The host applies the returned edits as one original-document transaction after checking the same identity.

The direct Go method retains the original service's one-based line/rune-column contract. The LSP extension uses the existing versioned `textDocument`, zero-based UTF-16 `position` and `newName` fields, and returns a versioned `TextDocumentEdit`. Standard value-symbol rename and the existing explicit type/module operations are unchanged.

## Acceptance and custody

The original capability RED authenticated a real enum member and then failed because its rename method was absent. It did not fail on a missing API, malformed source, compilation prerequisite or unrelated assertion.

Qualification records bind the subsequent source and exact retained events. They include full original NativeWorkflow equality, explicit/implicit wire values, Unicode and CRLF, shorthand and qualified uses, functions, type aliases, typed lists, unchanged other domains and value names, collisions, invalid source, exact source snapshots, imported read-only declarations, authorized import identities, and actual mobile JSON and LSP responses.

Two initial test examples were rejected by the original analyzer before the rename operation: alias-typed shorthand contexts and shorthand list items, with an additional Text(List) mismatch. Their original bytes and failure events remain in custody. Only those examples were corrected to accepted original-language forms; accepted cases were retained.

Native Swift/UI adoption and Apple acceptance are separate. This source qualification provides no device execution, signing, release, final 56-gate, 179-requirement or full-product completion claim.
