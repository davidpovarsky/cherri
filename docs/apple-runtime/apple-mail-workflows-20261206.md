# Apple Mail workflows — native metadata profile

This component adds twelve named Mail actions to the original compiler. It uses the installed Mail App Intents metadata, original WFLinkActionProvider descriptors, original parameter-state serializers and the existing Legacy/V2 compiler and strict import verifier. Its accepted authoring surface contains **47 fields**. The original discovery snapshot also contains four ToolKit ShowWhenRun fields; these remain unsupported named arguments.

The source lineage is the accepted content-delivery catalog at `420208e32272028d94b07d41dde49301710f20e5`, plus the isolated compiler reference-boundary child `f2873a6ff31f3b0c287b2dc97489e1c2ee3b5438`. The exact three-line singleton-date importer handoff is `2450c8ec605525077f18fc05a09d895b065716e0`. Existing `sendEmail`, `undoSendMail`, Mail Focus, date/formatDate actions and prior catalog entries retain their implementations.

## API and native keys

Names, order, optionality and keys below are derived from the frozen independent native contract. A field with an original declared default can be omitted without writing that default. Optional omission, `nil`, an explicit empty array and `false` remain distinct.

| API | Original intent | Authored arguments and exact native keys |
|---|---|---|
| `archiveMailMessages` | `ArchiveMessageIntent` | `messages` → `entities` (array) |
| `composeMailDraft` | `ComposeMessageIntent` | `to?` → `to` (recipients); `cc?` → `cc` (recipients); `bcc?` → `bcc` (recipients); `subject?` → `subject` (text); `body?` → `body` (text); `account?` → `account` (entity); `attachments?` → `attachments` (array) |
| `deleteMailDrafts` | `DeleteDraftIntent` | `drafts` → `entities` (array) |
| `deleteMailMessages` | `DeleteMessageIntent` | `messages` → `entities` (array) |
| `forwardMailMessage` | `ForwardMessageIntent` | `message` → `target` (entity); `to?` → `to` (recipients); `cc?` → `cc` (recipients); `bcc?` → `bcc` (recipients); `subject?` → `subject` (text); `body?` → `body` (text); `account?` → `account` (entity); `attachments?` → `attachments` (array) |
| `replyToMailMessage` | `ReplyMessageIntent` | `message` → `target` (entity); `to?` → `to` (recipients); `cc?` → `cc` (recipients); `bcc?` → `bcc` (recipients); `subject?` → `subject` (text); `body?` → `body` (text); `account?` → `account` (entity); `attachments?` → `attachments` (array); `replyAll?` → `isReplyAll` (bool) |
| `saveMailDraft` | `SaveDraftIntent` | `draft` → `target` (entity) |
| `sendMailDraft` | `SendDraftIntent` | `draft` → `target` (entity); `scheduledAt?` → `sendLaterDate` (date) |
| `sendMailMessage` | `SendMail` | `to` → `to` (array); `cc` → `cc` (array); `bcc` → `bcc` (array); `attachments` → `attachments` (array); `subject?` → `subject` (text); `body?` → `body` (text); `account?` → `account` (entity); `inReplyTo?` → `inReplyTo` (entity) |
| `setMailMessageRead` | `SetMailMessageIsRead` | `message` → `message` (entity); `read` → `read` (bool) |
| `unsubscribeMailMessages` | `UnsubscribeMessageIntent` | `messages` → `messages` (array) |
| `updateMailMessages` | `UpdateMessageIntent` | `messages` → `target` (array); `read?` → `isRead` (bool); `flagged?` → `isFlagged` (bool); `junk?` → `isJunk` (bool); `flagColor?` → `flagColor` (flag); `mailbox?` → `mailbox` (entity) |

## Reference and text rules

The qualified reference kinds are ActionOutput, ExtensionInput and Variable. Entity, account, mailbox, draft and message values are native references; this component does not synthesize or look up entity identifiers. Twelve ordinary array fields additionally accept an explicit empty array. Nine composer recipient fields are reference-only: use the existing `emailAddress` action to create a recipient value, then pass its result. An inline dictionary or a raw empty array does not stand in for a native recipient field.

Subject and body accept plain text and the original text-token interpolation carrier. Legacy interpolation and V2 explicit interpolation both inspect the original reference kinds. Literal braces retain their original language meaning: a Legacy raw string and a normal V2 literal can contain `{Ask}` as ordinary text. FlagColor stays a separate exact enum/attachment profile; it cannot borrow the text interpolation permission.

The observed FlagColor members are `red`, `orange`, `yellow`, `green`, `blue`, `purple`, `gray` and `defaultColor`. The three qualified dynamic reference kinds use the original WFTextTokenAttachment envelope. Unknown enum members and wrong carriers remain available through exact native import.

`sendMailDraft.scheduledAt` consumes a native date reference through the original WFTextTokenString serializer. Its schema advertises tokenString only. Date literals, arbitrary formatted text and direct attachment envelopes are not admitted as date authoring shortcuts. An actual `date(...)` producer can supply the reference. The CurrentDate global was not qualified for this Mail field and remains unsupported.

## Preservation and unsupported fields

The original import pipeline preserves the complete typed Plist graph in XML and binary inputs across Legacy/V2 and hybrid/lossless modes. A qualified natural call is accepted only after the original proof succeeds. Unknown fields, unsupported carrier shapes, malformed references, non-singleton date tokens and opaque entity selections retain exact fallback.

ShowWhenRun requires a separate distinction. Named authoring rejects that argument for archiveMailMessages, saveMailDraft, sendMailDraft and unsubscribeMailMessages. Original imported ShowWhenRun values are already included in the compiler's verified metadata allowlist; the existing source-bound provenance mechanism can preserve them beside a natural call. Such preservation is not native state-constructor or named-argument qualification. The original strict equality and provenance implementation is unchanged.

The complete metadata contract in `testdata/apple-mail-workflows-native/contract.json` retains all 51 discovered fields and the original phase01 qualification/refusal labels. Later retained native results qualify the 47 raw-intent fields; the discovery snapshot is not rewritten to erase its earlier refusals.

## Native observations and limits

The installed sources were Mail 16.0 on macOS 27.0, with actual `com.apple.mail` outer identifiers and original descriptor TeamIdentifier `0000000000`. The same metadata visibility, assistant-only and capability guards used by the original reader were retained. No identifier, account, mailbox or entity value was fabricated.

| Phase | Actual operation | Retained outcome |
|---|---|---|
| Metadata01 | Twelve descriptors, 47 helper classes, four subject and eight FlagColor literal states | Twelve literal states preserved exactly; four ToolKit Show fields retained separately |
| Carriers02 | 183 parameter-state constructions using original helpers | 145 typed-exact accepted; 38 original route-specific refusals retained |
| Carriers03 | Eight whole-body literal constructions | Eight exact states; no action execution |
| Original recipient | One original compiler invocation of emailAddress with two synthetic example.invalid addresses | Original WFContactFieldValue retained; not an account/entity lookup |
| Carriers04 | 45 recipient whole-field constructions | 27 references and nine original recipient wrappers exact; nine raw empty arrays refused |
| Carriers04 continuation | Four local metadata-provider requests | Void return was read as a collection; exit1, zero Show/date states |
| Types05 | Objective-C method metadata only | Void factory/object getter signatures observed; zero provider invocation |
| Carriers06 | Four local metadata-provider requests | First request result nil; exit1, zero states |
| Carriers07 | First direct local metadata constructor | String argument lacked actionIdentifier; exit1, zero states; remaining three not run |
| Class08 | Read-only native class/selector metadata | Actual LNFullyQualifiedActionIdentifier initializer and identity getters observed; zero object/provider construction |
| Carriers09 | First native qualified-identifier construction and direct local metadata request | Native class and all three identity getters matched; constructor returned nil; exit1, zero states; remaining three not run |

These state and metadata observations are not provider execution or runtime semantic/type acceptance. There was no Mail launch, mailbox query, account selection, entity search, permission request, message send/delete/archive/unsubscribe, or action run. The finite failures remain in the delivery with their original streams and input hashes. No general retry, alternative provider route or Plist rewrite was used to make a result pass.

## Qualification and delivery

Actual retained qualification contains **2,060 accepted named Go identities across 22 methods**, including **1,352 distinct strict import cells**. Parent events are included in the named count. The first missing-feature baseline failed 27 identities; later failed cases and fixture corrections remain preserved. The final result is an incremental union with no unresolved latest identity, not one final complete-suite run.

The final original CLI binary (`5dd2067596048becf58d4278c573bf02508852f3755bc0c050446052a4ac40b7`) built successfully and compiled all four source fixtures. Their actual action graphs contain 12/13/5/6 actions; V2 retains the original trailing Nothing action. The two full-field workflows preserve all 47 native fields, and the two composition chains contain eight actual earlier-producer UUID edges in total. Every command exited zero, source inputs remained unchanged, and the live catalog has 607 records. All previous 595 catalog records and complete generated-schema action blocks are unchanged. The original schema is recovered by removing only the twelve new action blocks and the observed Mail FlagColor enum entry.

The final hash-bound qualification and original transcripts are in the component's `tests/apple-mail-workflows-20261206/evidence/` delivery. Counts distinguish original failures, corrections and the accepted identity union; a collection of focused green results is not described as one clean full-suite execution. The original complete-tree import helper and native producer inputs are retained.

The included source fixtures author synthetic workflows. Compiling them does not execute Mail operations. Device execution, account/provider behavior, the four pending ShowWhenRun fields, CurrentDate acceptance, the original 56/179 whole-product gates and final primary integration are outside this component's acceptance.
