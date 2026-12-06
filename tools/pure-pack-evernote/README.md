# Original Pure Evernote workflows

This standalone opt-in component declares five Evernote actions for the unchanged original Pure compiler. It uses ten parameters instantiated in the original native contract retained by Cherri PR37. Original Pure owns parsing, scalar values, text tokens, references, UUIDs and plist output.

Bounded qualification: the unchanged original compiler executed five missing-API baseline cases and eleven candidate cases. Seventeen focused wire-verification methods passed, followed by two actual CLI acceptance/rejection controls. Independent review and assembly adoption are recorded separately.

## Authored APIs

| Callable | Arguments in original Pure order | Native identifier |
| --- | --- | --- |
| pureCreateEvernoteNote | content, title? | is.workflow.actions.evernote.new |
| pureAppendToEvernote | content, title?, mode? | is.workflow.actions.evernote.append |
| pureGetEvernoteNotes | title?, count? | is.workflow.actions.evernote.get |
| pureGetEvernoteNoteLink | notes, inAppLink? | is.workflow.actions.evernote.getlink |
| pureDeleteEvernoteNotes | notes | is.workflow.actions.evernote.delete |

The declarations contain no source defaults. Optional omission and nil preserve absence; explicit empty text, zero, false and explicit native defaults keep their own values and presence. Write mode accepts the original static choices Append and Prepend. The delete declaration has no return value and authors a deletion action; qualification never runs it.

Use earlier named const producers for content and note references:

```cherri
#include 'tools/pure-pack-evernote/evernote.cherri'

const content = "Release checklist"
const note = pureCreateEvernoteNote(content, "Project")
const updated = pureAppendToEvernote(content, "Project", "Prepend")
const notes = pureGetEvernoteNotes("Project", 3)
const link = pureGetEvernoteNoteLink(note, false)
```

A content literal must first become a named original producer, as shown. This bounded Pure module requires variable arguments for content and note fields; it does not add P10's broader literal-to-content authoring behavior.

## Mandatory read-only wire gate

Compile with the qualified original Pure binary and --skip-sign, then verify the original unsigned artifact before signing, publication or execution:

```sh
python3 tools/pure-pack-evernote/verify_evernote.py example_unsigned.shortcut
```

The gate neither rewrites the file nor contacts Evernote. It accepts the bounded native parameter shapes and validates references to earlier unique named ActionOutput producers. It does not prove runtime content subtypes, validate unrelated action parameters or authenticate a provider.

Text fields use the original WFTextTokenString and exact UTF-16 ranges. Content and note inputs use WFTextTokenAttachment. Count and in-app link accept their original number/boolean literals or named output attachments. Count values are preserved without clamping or rounding; the numeric guard admits signed 64-bit integer literals and finite doubles, and excludes booleans. Boolean literal fields require actual booleans, preserving false distinctly from zero and absence. The original Pure Boolean constant producer remains untouched; the gate does not normalize it into a different producer.

Dynamic write mode is deliberately unsupported: the original enum serializer emits a text-token carrier where the native picker uses a string-substitutable state. The mandatory verifier rejects that carrier. Global/ShortcutInput/mutable/anonymous references are outside this bounded profile. Unknown fields, provider records, nil required fields, forward/self/dangling references, UUID collisions, name mismatches and malformed text ranges fail closed.

The native definitions mention notebook/tag fields that did not instantiate on the qualified host. WFEvernoteNotebook, WFEvernoteTags, WFEvernoteNotesNotebookName and WFEvernoteNotesTags are not exposed or guessed. The verifier rejects them in this standalone authoring profile. The existing P10 importer remains responsible for preserving arbitrary saved native payloads; this extension does not replace that importer.

## Source and evidence

Base: 42c97d66aabed22294c633c4cc1cc5586c157e7d. Exact scope: new tools/pure-pack-evernote/** only. Original Pure source bcc0095754e2cc0baaeb4d93dae172b8153b4716, its 112 tracked files, the Apple Pack assembly, consumer locks and reserved owner paths remain untouched.

native-contract.json is byte-identical to tests/apple-builtin-evernote-metadata-20261205.json at PR37 delivery 4c9d82dae7ba0586df7efd7ebdecfada1877edfb, SHA-256 ee13e51318204d9180c32b754c23b2e4d95ced0821b361a5e302043c9feda16a. That contract establishes five native action identifiers and ten instantiated parameters. Historical P10 native and import results are provenance, not new Pure execution credit.

The reference/text primitives remain pure-pack-setters/verify_title_setters.py at SHA-256 a3a4625cabd9411dbbd30b553ac3ff5a843ffcce2c5aaefeac618e3f07c65c2e. The bounded runner reuses pure-pack-notes/run_original_pure.py at SHA-256 80f0a1b8d00a0ee677c93b57c19b6fc30ad7b607f260cd72ecb9377dbd943920. Changed dependencies fail closed.

The original macOS arm64 producer is pinned to binary cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046 and original build receipt 8169416a9e42fc0c6c46c37eacbf8d92db7f4d38f103f75f0c66a357b6307bc0. The runner verifies source/binary identity before and after the new synthetic compile batch, refuses existing output directories and checks for a competing invocation. It never rebuilds, signs or executes shortcuts.

Actual qualification completed once on 6 December 2026 UTC. All five baseline calls failed as undefined APIs before the module was included. The eleven candidate cases produced the expected exits: full, optional, original-header and four diagnostic artifacts compiled; invalid mode, literal note, Boolean count and integer link-switch inputs were rejected by the original compiler. Those original rejection streams remain retained.

The full and optional accepted workflows each contain twelve actions. Strict comparisons preserve the complete decoded tree and scalar types; only each actual unique producer UUID is bound to its expected source name. Coverage includes all ten observed fields, connected note output graphs, repeated Hebrew/astral text, original headers, Append/Prepend, numeric 2.5/0/1, true/false, dynamic number/Boolean attachments, nil/empty/default absence, deletion's absent output identity and unbound lookup's absent parameter container.

All seventeen focused verification methods passed with zero failures, errors or skips. Twenty-eight retained input/output files were checked unchanged. The guard rejected actual emitted unsupported dynamic-mode, missing-required, ShortcutInput and mutable-reference artifacts. Mutation controls checked native field bounds, notebook/tag refusal, scalar types, nonfinite and out-of-range numbers, malformed carriers, exact UTF-16 ranges, reference ordering and duplicate identities. No failed test was removed or assertion relaxed.

An actual read-only CLI invocation accepted the complete workflow with exit 0 and rejected the dynamic-mode artifact with exit 1. Wire receipt: acf58949cf218f4ae5615bb1f7828a1c8f18591251db6739aa829e9ad103bc78. CLI receipt: c70db86141d9a4b69f9911f9969d0bf20839d34c48c2360d00201f6463f96faf. All 112 original Pure source files and the qualified binary matched their before/after pins. No compiler rebuild, provider action, live deletion, native action execution or signing call occurred.

Assembly adoption, authenticated Evernote operations, live deletion, signing, device behavior and overall product acceptance remain separate owner gates.

## Bounded reproduction

Use the same separately qualified original producer and fresh owned outputs. The tests only read original artifacts; they do not compile or run service actions.

```sh
python3 tools/pure-pack-evernote/run_original_pure.py \
  --producer /authorized/original-pure-installation \
  --output /owned/evidence/baseline-01 --phase baseline
python3 tools/pure-pack-evernote/run_original_pure.py \
  --producer /authorized/original-pure-installation \
  --output /owned/evidence/candidate-01 --phase candidate
python3 tools/pure-pack-evernote/test_evernote.py \
  --evidence /owned/evidence --result /owned/evidence/new-wire-receipt.json
```
