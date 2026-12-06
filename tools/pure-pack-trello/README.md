# Original Pure Trello workflows

This opt-in component adds five external action declarations to the unchanged original Pure compiler. It covers the seventeen parameter keys of Apple's bundled Trello actions. The original compiler owns parsing, output UUIDs, text interpolation, attachment references and plist output. The mandatory read-only verifier admits the bounded wire shapes qualified here.

This is a standalone extension. It is not yet adopted by the original Apple Actions Pack assembly or its consumer locks.

## APIs and native fields

| Callable | Arguments in original Pure order | Exact native action |
| --- | --- | --- |
| pureCreateTrelloBoard | name, description? | is.workflow.actions.trello.add.board |
| pureCreateTrelloList | name, board, position? | is.workflow.actions.trello.add.list |
| pureAddTrelloCard | name, board, list, dueDate?, position?, attachments?, description? | is.workflow.actions.trello.add.card |
| pureGetTrelloItems | itemType?, board?, list? | is.workflow.actions.trello.get |
| pureGetDetailsOfTrelloItem | item, property | is.workflow.actions.properties.trello |

The module contains no defaults. An omitted optional argument or explicit nil stays absent. An explicit empty text stays empty. Apple's Top and Boards defaults remain Apple's responsibility. Explicit inactive Board/List lookup fields stay present.

Static position values are Top and Bottom; item types are Boards, Lists and Cards; item properties are Description, URL, Card Due Date, Card Attachments and Name. These spellings and all keys come from the original retained native definitions, not inferred identifiers.

## Connected source example

```cherri
#include 'tools/pure-pack-trello/trello.cherri'

const board = pureCreateTrelloBoard("Project", "Release checklist")
const list = pureCreateTrelloList("In progress", board, "Bottom")
const card = pureAddTrelloCard(
    "Prepare release",
    board,
    list,
    "2026-12-06 10:30",
    "Top",
    nil,
    "Review the prepared artifacts"
)
const cards = pureGetTrelloItems("Cards", board, list)
const name = pureGetDetailsOfTrelloItem(card, "Name")
```

The Board and List inputs refer to actual earlier producers. The compiler does not create provider records or resolve names to Trello account objects. Running this example in Shortcuts would create objects in a Trello account; the component qualification only compiles it.

After compiling with the original Pure binary and --skip-sign, verify the unsigned artifact before any signing, publication or execution:

```sh
python3 tools/pure-pack-trello/verify_trello.py example_unsigned.shortcut
```

A zero exit means the Trello parameters fit this component's bounded wire profile. It does not validate other action parameters, prove runtime content subtypes, authenticate Trello, or authorize execution. The verifier reads the original bytes and reports their SHA-256; it never rewrites the workflow.

## Dynamic values and explicit limits

Names, descriptions and due-date text support the original WFTextTokenString carrier with exact UTF-16 ranges. Board, List, attachment and item fields support the original WFTextTokenAttachment carrier. This qualification requires references to earlier unique named ActionOutput producers. Named const results such as board, list and card in the example satisfy that rule.

The original Pure compiler already rejects literal Board arguments. Its variable type does not prove the runtime subtype of arbitrary incoming content. The verifier therefore reports runtimeContentSubtypeProven false. Anonymous producers, mutable/global references, ShortcutInput, Ask, unsupported envelopes, dangling/forward/self references, duplicate UUIDs and output-name mismatches are outside this bounded profile and fail closed. Other native reference kinds can exist in Shortcuts; they are not claimed as supported by this component.

Dynamic enum values are unsupported here. The original compiler emits a WFTextTokenString for them, while the native pickers use WFStringSubstitutableState. All four affected fields are rejected by the mandatory verifier when dynamic. Static choices retain the original compiler's enum checking. The original enum parser cannot combine its enum name with the literal ! modifier; the failed initial attempt is preserved in qualification evidence. No parser or serializer was changed to work around that restriction.

Required nil arguments can pass original Pure parsing and omit the corresponding field; the verifier rejects those missing required fields. Malformed text-token ranges, unexpected native fields and wrong scalar/carrier types also fail closed. A no-argument unbound pureGetTrelloItems() legitimately emits no parameter dictionary; the verifier preserves and reports that absence, distinct from an explicit empty dictionary.

## Provenance and qualification

The component is based on Cherri 42c97d66aabed22294c633c4cc1cc5586c157e7d. Only tools/pure-pack-trello changes. Original Pure source bcc0095754e2cc0baaeb4d93dae172b8153b4716 and all 112 tracked source files remain unchanged.

The separately qualified macOS arm64 original compiler has SHA-256 cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046. Its build receipt is 8169416a9e42fc0c6c46c37eacbf8d92db7f4d38f103f75f0c66a357b6307bc0. This component does not rebuild that compiler or inherit a historical compiler's execution credit.

native-contract.json is byte-identical to tests/apple-builtin-trello-metadata-20261205.json at the original Trello delivery c5f5432d8cd11cfedc4a2ba500b1345e50eee73d (Cherri PR35). Its SHA-256 is d77537cad4009715f1bb624316d85f50f8a7c6f9400f8a14ff722884318c8ace. The retained Apple observations establish identifiers, native keys, state classes and static choices. PR35's P10 authoring, import and native-state tests are not counted as Pure tests.

verify_trello.py reuses the unchanged title/reference primitives from pure-pack-setters/verify_title_setters.py, SHA-256 a3a4625cabd9411dbbd30b553ac3ff5a843ffcce2c5aaefeac618e3f07c65c2e. run_original_pure.py reuses the unchanged process/source primitives from pure-pack-notes/run_original_pure.py, SHA-256 80f0a1b8d00a0ee677c93b57c19b6fc30ad7b607f260cd72ecb9377dbd943920. Missing or changed dependencies fail closed.

Five original-compiler baseline calls failed because the APIs did not exist before this module. The final module produced three accepted complete workflow fixtures containing 12, 8 and 7 actions, plus an independent original header control. The fixtures cover every native field, a real Board/List/Card producer graph, all static choices, Hebrew and astral Unicode, repeated references, optional absence, nil, explicit empty text and preserved inactive fields.

Eighteen focused verification methods passed, with zero failures, errors or skips. They compare complete decoded trees with scalar types preserved; only the actual unique generated output UUIDs are bound by their expected producer names. Fields, indices, containers, values and references are not normalized away. The verifier also passed two actual CLI controls: one accepted workflow and one rejected dynamic enum artifact.

The original failure and expectation correction remain visible:

- candidate-01 failed on the original enum-plus-literal syntax restriction, before producing an artifact.
- boundaries-01 correctly compiled the required-nil diagnostic case, then stopped because its harness expected a literal Board to compile. Original Pure actually rejected that literal with exit 1 and no artifact. The expected exit was corrected; that case was not rerun or relabeled.
- The remaining boundary cases ran separately in boundaries-02. Qualification reads and checks both original receipts.

The three producer batches are reported separately; there was no repeated full project suite. The 18-method verifier read 41 retained input/output files unchanged. No Trello provider/account operations, signing calls, native executions, device observations or original primary acceptance gates were run. Assembly adoption, broader reference kinds, native execution and overall product acceptance remain separate owner gates.

## Reproducing the bounded qualification

Use a separately qualified matching original compiler installation and an owned fresh output directory. The producer refuses changed source/binary/build receipts, existing outputs and an already running matching compiler.

```sh
python3 tools/pure-pack-trello/run_original_pure.py \
  --producer /authorized/original-pure-installation \
  --output /owned/evidence/candidate \
  --phase candidate
```

The tests consume the retained original batch layout specified in qualification.json. They do not invoke the compiler or Apple frameworks:

```sh
python3 tools/pure-pack-trello/test_trello.py \
  --evidence /owned/retained-evidence \
  --result /owned/retained-evidence/new-wire-receipt.json
```

The producer output and native contracts are synthetic development evidence. Preserve the original failed receipts and actual compiler outputs with the qualified delivery; do not reconstruct them from the test oracle.
