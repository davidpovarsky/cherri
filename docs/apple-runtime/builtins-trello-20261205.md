# Native Trello workflow actions

This component adds five callable actions to the original Cherri catalog. The implementation uses Apple's bundled Trello actions and the existing Cherri reference and text serializers.

| Callable | Parameters in Legacy order | Native action |
| --- | --- | --- |
| createTrelloBoard | name, description? | is.workflow.actions.trello.add.board |
| createTrelloList | name, board, position? | is.workflow.actions.trello.add.list |
| addTrelloCard | name, board, list, dueDate?, position?, attachments?, description? | is.workflow.actions.trello.add.card |
| getTrelloItems | itemType?, board?, list? | is.workflow.actions.trello.get |
| getDetailsOfTrelloItem | item, property | is.workflow.actions.properties.trello |

V2 also accepts named arguments. Optional values are omitted from the native parameter dictionary. Supplying nil to an optional argument preserves that omission; an explicit empty description stays an empty string. Cherri does not inject Apple's Top position or Boards lookup default.

## A complete workflow

```cherri
let board = createTrelloBoard("Project", description: "Release checklist")
let list = createTrelloList("In progress", board: board, position: "Bottom")
let card = addTrelloCard(
    "Prepare release",
    board: board,
    list: list,
    dueDate: CurrentDate,
    position: "Bottom",
    attachments: ShortcutInput,
    description: "Review the prepared artifacts"
)
let cards = getTrelloItems("Cards", board: board, list: list)
let name = getDetailsOfTrelloItem(card, property: "Name")
getVariable(name)
```

Compiling this source creates a shortcut. Executing the shortcut would require Trello access and would create a board, list and card. Product qualification for this component does not execute it or contact Trello.

## Parameters and references

Board and List parameters require native content references: a result from an earlier action, a variable, an applicable shortcut or trigger input, or Apple's supported Ask state. A literal board name, list name, or hand-built record is rejected by the callable contract. Existing saved picker records remain opaque during import and are preserved through exact native fallback.

The language retains its existing generic content-reference type. The native Board/List classes and producer UUID relationships are preserved; the compiler does not claim to prove the runtime Trello subtype of arbitrary incoming content. Output content for the property action depends on the selected property.

Both frontends validate reference arguments before their normal literal-to-content materialization. Unsupported literal Board/List, attachment and item values therefore fail at the callable boundary without being converted to synthetic text producers.

Text fields use WFTextTokenString for dynamic values. dueDate uses the same original text serializer that Apple's WFDateFieldParameterState accepts. Board/List/content fields and dynamic enum choices use WFTextTokenAttachment. No alternative serializer, provider client or App Intent identifier is introduced.

| Choice | Exact native values |
| --- | --- |
| List and card position | Top, Bottom |
| Lookup itemType | Boards, Lists, Cards |
| Item property | Description, URL, Card Due Date, Card Attachments, Name |

For lookup, board applies to Lists and Cards; list applies to Cards. Explicit inactive parameters remain unchanged. The compiler does not normalize or delete them. Dynamic values defer the choice to the original native action. The attachment and item-input pickers exclude Ask, matching their observed native supported variable types.

## Omitted lookup parameters during import

A native getTrelloItems action can omit the parameter dictionary entirely. Its named source form has no arguments. The importer retains this distinction through a Trello-only source witness: exact identifier, a mandatory semantic hash of the original empty parameters, and a unique matching action. An originally explicit empty dictionary stays explicit.

Restoration occurs only while the current parameter dictionary is still empty. New semantic inputs, metadata or UUIDs remain intact, and duplicate identities, missing or stale hashes, altered action counts and malformed witnesses fail closed. The witness is consumed before native output and never becomes an Apple parameter. Other actions retain their established provenance behavior.

## Native evidence

Current macOS definitions were read on 5 December 2026 at 22:06–22:07 UTC. All five action classes were present and nonmissing with 17 parameters. The static enum choices, native keys, classes, supported reference kinds and defaults were read directly from WorkflowKit. The original command, exit code, script, stdout/stderr and raw JSON are retained in evidence/builtins-trello-20261205.

A separately retained V2 fixture was compiled by the actual Cherri binary and its emitted parameter values were passed to native parameter-state objects. All 17 fields across the five actions were valid and serialized exactly as submitted. Two additional symbolic Variable controls covered the Board and List state classes. Their three parameter checks also passed unchanged. This is native parameter-state validation, not action execution, authenticated Trello service validation or device observation.

Native validation source and binary provenance remain in native-state-01/receipt.json. Full workflow bytes, source, state inputs and outputs are retained without modification. No account values were enumerated. The synthetic UUID references came from the actual compiled fixture.

## Qualification and integration

The isolated base is c1b2789f2085dc6391bdebdc310499d6f831793b: accepted sharing catalog source 701673ab775ca789a82c832fa6a4edf081bc1b42 plus the exact original Books correction ea1242e099cdc0b52bca5d131579806436a27fc7, cherry-picked with its original provenance. Both original cache-invalidation anchors remain unchanged.

The canonical catalog now contains 556 entries on this composed branch. The generated V2 registry is produced from the live original catalog. The dueDate schema facet describes only this new action's observed literal/token-string carrier.

The focused tests cover both authoring frontends, a connected board/list/card workflow, all five property names, exact optional-field presence, dynamic enums and dates, invalid literal/reference forms, and unknown native shapes. Import verification uses the existing filesystem pipeline, both XML and binary plist formats, both dialects, both hybrid and lossless fidelity, and strict equality of the entire decoded tree.

An actual initial dynamic-position test retained 16 successful full-tree round trips but failed its two named-import assertions. Its unmodified log and receipt are retained. Any repair and final results are recorded separately in the qualification receipt; that failure is not relabeled.

The first complete Trello cohort recorded 607 named events, 598 PASS and 9 FAIL. Six leaf failures involved early literal-reference validation, and one involved the absent-container named import. The original source and logs are retained. After the reference-boundary repair, the affected rejection and connected-workflow cohort passed all 60 named events. The absence repair and its separate final qualification are recorded independently; these earlier failures remain visible.

Independent review identified a false-marker recovery case, and the author added a mixed duplicate-provenance case. Both new UUID-preservation controls failed on the frozen original helper before repair (two failing leaves and their parent). Their exact log and source snapshot remain under presence-peer-red-04 and presence-peer-red-source.zip. Present false or malformed witnesses now skip the entire entry, and an unmarked duplicate cannot revive the old UUID-restoration path.

## Final bounded acceptance

The final actual Trello-only run on 5 December 2026 returned **710 distinct named test events, 710 PASS, zero FAIL and zero SKIP** across twelve test methods. It includes **528 strict complete-tree import cells**, covering XML/binary input, hybrid/lossless preservation and both Legacy/V2 outputs. Parent and leaf events are reported transparently; earlier runs are not added to this count.

The original no-argument named-import gate is unchanged and passes. The separate affected follow-up recorded 103/103 presence-safety events and 19/19 original no-argument events before the complete final cohort. The connected authoring fixtures assert actual Board/List/Card producer UUID relationships; negative inputs retain positive controls. Unknown native data still uses exact fallback.

The final CLI build passed with Go 1.26.5 on darwin/arm64. Binary SHA-256: 0cbf8798f32d80b9bea9c11fa9c81915970d0d03fcc96e211cb8d93cd76e6c7d. Its 556-entry live catalog is byte-identical to the input that generated the checked-in registry (SHA-256 3201f64da1abf4652e91f0ed0621de77716c5bd5ac36e0699523f68cd5edce02). The final receipt binds all fourteen changed source/test/metadata files; all remained unchanged through the run. The binary was built from that recorded dirty source tree over c1b2789 before publication.

The 20 native parameter-state checks were originally executed on the earlier candidate recorded in native-state-01, before the early argument guards and importer-only presence repair. The action definitions and original serializers used by those observations remain unchanged. These retained observations are not described as new native execution of the final binary.

An unrelated environment incident removed seven tracked paths, including derived_uuid_test.go, between two runs. Both subsequent setup attempts failed with zero test events. Exact files were restored from c1b2789 with before/after hashes; no reset or cleanup was used. The failed setup receipts and restoration proof remain separate from the passing affected and final runs.

The compiler peer independently reviewed the enum and presence boundaries and exclusively applied the two narrowly delegated planner hooks. No general equality, parameter normalization, import_fidelity.go or original Books correction was changed. No Trello provider action, account operation, device run, full project CI or release was executed by this component.

Final integration remains with the original catalog owner. This component does not close the overall action coverage, 179 acceptance requirements, 56 gates, provider execution or product release tasks.
