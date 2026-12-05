# Evernote bundled actions — bounded native qualification

This component adds five named Evernote workflow actions and ten observed parameters to Cherri's original Legacy and V2 frontends. The catalog grows from 556 to 561 entries on this isolated lineage. These are Apple's bundled third-party service actions; they are not new Apple App Intent descriptors.

Base: `c5f5432d8cd11cfedc4a2ba500b1345e50eee73d` (PR35), which retains the original corrected Books lineage `ea1242e099cdc0b52bca5d131579806436a27fc7`, the Sharing component and the Trello component. No existing provider owner or final integration gate is superseded.

## Authored contract

| API | Native identifier suffix | Authored parameters | Native output |
| --- | --- | --- | --- |
| `createEvernoteNote(content, title?)` | `evernote.new` | `WFInput`, `WFEvernoteNoteTitle` | Native note |
| `appendToEvernote(content, title?, mode?)` | `evernote.append` | `WFInput`, `WFEvernoteNotesTitleSearch`, `WFEvernoteWriteMode` | Native note |
| `getEvernoteNotes(title?, count?)` | `evernote.get` | `WFEvernoteNotesTitleSearch`, `WFEvernoteNotesCount` | Native notes |
| `getEvernoteNoteLink(notes, inAppLink?)` | `evernote.getlink` | `WFInput`, `WFEvernoteShareInAppLink` | URLs |
| `deleteEvernoteNotes(notes)` | `evernote.delete` | `WFInput` | No output |

All identifiers use the unchanged prefix `is.workflow.actions.`. The source defaults remain absent. The observed Apple defaults are Append, count 1 and in-app link false; explicit default values, empty titles, false values and omitted fields retain their distinct wire representations.

Mode accepts exactly the observed strings `Append` and `Prepend`. Its dynamic values use `WFTextTokenAttachment` through the original reference serializer. Text titles use the original token-string serializer. Count and the in-app link switch retain the original numeric/boolean serialization and the native supported reference-kind boundary. Apple accepted the compiled count states 0 and 2.5 unchanged; the component adds no arbitrary clamping or integer normalization.

Create and append consume general content, so ordinary literals continue through the original content producer. Link and delete consume native note references and reject literal note names, lists and dictionaries before either frontend can turn those literals into synthetic content producers. This is a reference-shape boundary; the original language does not statically prove that an arbitrary runtime variable contains an Evernote note.

## Example

V2 source:

```cherri
let note = createEvernoteNote(ShortcutInput, title: "Project note")
let updated = appendToEvernote(ShortcutInput, title: "Project note", mode: "Prepend")
let notes = getEvernoteNotes("Project", count: 3)
let link = getEvernoteNoteLink(note, inAppLink: true)
getEvernoteNoteLink(updated)
getVariable(link)
```

The Legacy equivalent uses `const` and positional optional arguments. The deletion API is also available for authored workflows; it deletes supplied notes when the shortcut runs. Qualification compiles synthetic workflows and inspects parameter states without running service actions.

## Fields deliberately retained through exact import

The native static definitions contain five additional field occurrences that do not instantiate as parameters on the qualified macOS host:

| Action | Field | Static parameter class |
| --- | --- | --- |
| Create | `WFEvernoteNotebook` | `WFEvernoteNotebookPickerParameter` |
| Create | `WFEvernoteTags` | `WFEvernoteTagsTagFieldParameter` |
| Append | `WFEvernoteNotesNotebookName` | `WFEvernoteNotebookPickerParameter` |
| Get | `WFEvernoteNotesTags` | `WFEvernoteTagsTagFieldParameter` |
| Get | `WFEvernoteNotesNotebookName` | `WFEvernoteNotebookPickerParameter` |

These fields are unsupported in the named authoring API. Native payloads containing them remain exact through XML/binary import, including nested dictionaries, arrays, empty values and scalar types. Future enum values, unknown fields, saved note objects and historical enum text envelopes likewise use exact fallback. No notebook identifiers, tag encoding or provider records are fabricated.

A wholly absent parameters dictionary for `evernote.get` stays exact fallback. Explicit `{}` remains distinct from absence. The source-bound omission witness introduced for Trello remains restricted to Trello; this change does not broaden provenance or equality.

## Implementation scope

New Evernote action definitions and reference guards use the original serializers and the original catalog/schema generator. Existing files receive only registration and exact identifier/key gates. The compiler owner applied the single enum import condition by a frozen handoff; its inverse patch verified all other planner bytes, including Books and Trello presence handling, remained unchanged. No general importer, provenance, codec, source-map or equality rewrite is included.

## Qualification and retained failures

- The initial unmodified-base test failed all ten named API/dialect cases, plus the parent event.
- After implementation, those ten cases passed. The dynamic enum test retained an actual failure in both dialects while all sixteen complete-tree import cells passed through exact fallback. The compiler owner's exact native enum renderer hook repairs named readability without relaxing equality.
- The first CLI fixture used Legacy `const` syntax with the CLI's default V2 mode. It exited 1 with `E_LEGACY_SYNTAX` before any native probe. Its source, command and streams remain retained. Corrected V2 fixture inputs then compiled successfully.
- Native qualification used the pinned CLI binary `5302b4171c6c15fa913952eb39501ec4a7f1c58ec9d58ea0f25e2bf1bbb4c349` on macOS 27.0 build 26A428. Three compilation commands and one native parameter-state process exited 0. Thirteen cases cover twenty observed parameter states; all five action classes were nonmissing and every submitted field was valid and serialized unchanged.
- The native binary predates the import-only planner handoff. Its exact source pins and build receipt are retained; these observations do not assert execution of a later binary.
- The final focused producer ran 613 unique named test events across ten top-level methods: 613 PASS, zero FAIL, zero SKIP. The original strict import helper executed 472 passing cells across XML/binary, hybrid/lossless and Legacy/V2. These event/cell counts are not acceptance-requirement counts. A derived counter initially searched for the wrong test-name format; a separate hash-bound recount of the immutable raw log records the correct 472 without replaying tests. All 556 prior catalog entries compare unchanged, and protected source pins remained intact.

Evidence resides under `docs/apple-runtime/evidence/builtins-evernote-20261205/`. The manifest binds the native probes, fixtures, raw streams, source hashes, failing baselines, final producer receipt and independent reviews.

## Acceptance limits

This is a bounded catalog/authoring/import component. Evernote account access, service availability, provider operations, installed-app behavior, device UI, full CI, signing, TestFlight and final product integration were not exercised by this qualification. The five uninstantiated notebook/tag fields remain open capability gaps. The Asana parent catalog acceptance and original integration owner's gates remain open.

## Independent intake

ROOT accepted the bounded family after reviewing production source, all focused tests, the exact shared patch, all fifteen current source pins, the raw 613-event / 472-cell result, final CLI/schema streams and original native artifacts. The compiler owner independently accepted the single planner/carrier seam and recounted the raw test log. Both reviews ran zero tests or native probes. Their original receipts are retained under `reviews/`; the producer qualification receipt predates review attachment and remains unchanged.

The packaging gate also verified every manifest artifact from Git. The repository ignores `.cherri` and `.shortcut` globally, so ten owned synthetic native fixture files were explicitly included without changing ignore rules. The original failed closure check and corrected Git readback are retained. Production/test source and native fixture bytes did not change.
