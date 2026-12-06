# Original-Pure Apple Mail authoring profile

This standalone extension adds the 12 Mail operations and 47 parameter fields observed in the retained PR53 contract to the unchanged original Pure compiler. It provides 13 source declarations: Update Mail Messages has separate literal and dynamic-reference profiles for its flag color, both using the same Apple action identifier.

The component authors and checks workflow bytes. It does not access an account, discover a mailbox, run Mail, send or delete a message, sign or import a Shortcut, or establish runtime success. The original Pack assembly, installed consumer, dependency locks and the Pure compiler remain unchanged.

## Original sources and evidence

The compiler source is `bcc0095754e2cc0baaeb4d93dae172b8153b4716` (112 tracked files); the qualified original macOS arm64 binary is `cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046`. The extension branches from original Pack commit `42c97d66aabed22294c633c4cc1cc5586c157e7d`.

The original Pack reference validator and compiler-capture primitives are imported by exact hash from `pure-pack-setters/verify_title_setters.py` and `pure-pack-notes/run_original_pure.py`. They are unchanged. There is no replacement compiler or serializer and no post-compilation rewriting.

Mail identities, descriptors, parameter keys, optionality and enum strings come from PR53, source `029a93c0ce1c3518e295963008b426323a9eaca9`, delivery `174bddee87313445c3ce16e2e27af696bbe118f5`. The byte-exact `native-contract.json` is the original metadata snapshot. Its historical per-field qualification notes are not overwritten. The later native qualification and provenance projections determine the accepted 47-field scope; all four ShowWhenRun fields and CurrentDate remain excluded.

## Include, compile and check

The original Pure compiler cannot place the descriptor dictionary directly into a custom action body without converting it into a dictionary-field wrapper. This extension uses the original `#ref` argument path, which preserves the four observed native strings exactly.

Every declaration therefore takes its matching descriptor constant first. This argument is explicit because the original compiler's default-value type rules do not provide an equivalent hidden descriptor parameter.

```cherri
#include 'tools/pure-pack-apple-mail/Mail.cherri'

const draft = pureComposeMailDraft(
    pureMailDescriptorComposeMessageIntent,
    nil, nil, nil,
    "Subject",
    "Body"
)
```

Compile through the original executable and check the original unsigned artifact:

```sh
/path/to/original/cherri example.cherri --no-ansi --skip-sign
python3 tools/pure-pack-apple-mail/verify_mail.py example_unsigned.shortcut
```

The compiler alone cannot enforce every observed descriptor and carrier constraint. The verifier is the required authoring gate. A successful compile whose original bytes fail this gate is rejected; the checker never repairs or reserializes those bytes.

`encode_mail_descriptors.py` deterministically emits the twelve descriptor declarations from the pinned original contract. It does not query Apple services or accept arbitrary replacement identifiers.

## Identity and native-void operations

Every Mail call must use an original `const` binding. Pure then generates a UUID for that particular occurrence and supplies its identity name. The verifier requires a valid, unique UUID and a nonempty identity name.

Seven operations retain their original `: variable` output declaration. These are Archive Messages, Compose Draft, Delete Messages, Forward Message, Reply Message, Save Draft and Update Messages.

The other five retain an empty native output declaration: Delete Drafts, Send Draft, Send Mail, Set Message Read and Unsubscribe Messages. Their constant names are **unused identity anchors**, not usable results. Within an existing workflow where `message` is an appropriate earlier native Mail reference:

```cherri
const markReadIdentity = pureSetMailMessageRead(
    pureMailDescriptorSetMailMessageIsRead,
    message,
    false
)
```

Do not use `markReadIdentity` afterward. The verifier examines all action parameters in the workflow, including unrelated actions and nested envelopes, and rejects any UUID or variable/output-name reference to a native-void anchor. A bare call without a constant also fails because the original Pure compiler does not generate its required per-occurrence UUID.

No output type is invented to obtain the UUID. The initial actual two-case qualification retains the original declaration, generated UUIDs and complete typed workflow outputs.

## Operations and parameter keys

All names below are source APIs. The native action identifier is `com.apple.mail.` followed by the observed intent in the second column. Descriptor constants are `pureMailDescriptor` followed by that same intent.

| Source declaration | Observed intent | Native parameter keys |
| --- | --- | --- |
| pureArchiveMailMessages | ArchiveMessageIntent | entities |
| pureComposeMailDraft | ComposeMessageIntent | to, cc, bcc, subject, body, account, attachments |
| pureDeleteMailDrafts | DeleteDraftIntent | entities |
| pureDeleteMailMessages | DeleteMessageIntent | entities |
| pureForwardMailMessage | ForwardMessageIntent | target, to, cc, bcc, subject, body, account, attachments |
| pureReplyToMailMessage | ReplyMessageIntent | target, to, cc, bcc, subject, body, account, attachments, isReplyAll |
| pureSaveMailDraft | SaveDraftIntent | target |
| pureSendMailDraft | SendDraftIntent | target, sendLaterDate |
| pureSendMailMessage | SendMail | to, cc, bcc, attachments, subject, body, account, inReplyTo |
| pureSetMailMessageRead | SetMailMessageIsRead | message, read |
| pureUnsubscribeMailMessages | UnsubscribeMessageIntent | messages |
| pureUpdateMailMessages / pureUpdateMailMessagesReferences | UpdateMessageIntent | target, isRead, isFlagged, isJunk, flagColor, mailbox |

The declarations preserve the original parameter order and required/optional boundaries. Omitted or `nil` optional arguments remain absent. A required argument must be present in the emitted workflow, even where the original Pure parser accepts an explicit `nil`. Explicit `false` and empty subject/body strings remain present values.

The SendMail action requires all four recipient/attachment fields. This bounded Pure profile requires prior native output references for those fields, including when their runtime collections should be empty. It does not synthesize an empty Mail entity collection.

## Accepted carriers and explicit limits

| Parameter family | This extension accepts | Bounds |
| --- | --- | --- |
| Entity, recipient and array fields | Original named prior-producer ActionOutput attachments | The producer UUID must exist earlier and its identity name must match. Entity/account/recipient semantics are not inferred from a UUID. |
| Subject and body | Original literal strings or original WFTextTokenString values | Every placeholder must have an exact UTF-16 range and valid prior ActionOutput reference. Hebrew and supplementary Unicode characters are retained. |
| Boolean fields | Actual Boolean values or original ActionOutput attachments | Integer 0/1, text and null are not silently treated as Booleans. |
| sendLaterDate | Exactly one original date-reference text token | Its string must be the single replacement character and its only range must be `{0, 1}`. Literal date strings, CurrentDate and decorated references are excluded. |
| Literal flagColor | red, orange, yellow, green, blue, purple, gray, defaultColor | No additional spelling or enum value is inferred. |
| Dynamic flagColor | Original ActionOutput attachment through pureUpdateMailMessagesReferences | The ordinary text declaration creates a different token carrier for a variable and is intentionally rejected in that case. |

Native PR53 qualifies more carrier forms than this immutable Pure profile can faithfully emit. This component does not claim those additional forms. Literal arrays, mutable-variable references, ShortcutInput, CurrentDate and aggrandizements remain outside the bounded profile. No WFDictionaryFieldValue or guessed array wrapper is substituted for native collection bytes.

A reference can have correct wire provenance while its runtime value has the wrong Mail entity type. The synthetic compiler fixtures deliberately use harmless local producers for most opaque entity inputs. They prove identity/serialization behavior, not the existence or validity of a Mail account, message, mailbox or recipient. The date-reference fixture uses the original Date action, without running it.

## Verifier behavior

The verifier reads the input once, limits it to 16 MiB, parses the original plist, and leaves both the parsed tree and source bytes unchanged. It checks:

- The twelve observed Mail action identifiers and exact four-string descriptor.
- Per-occurrence UUID validity and uniqueness, including conflicts with other actions.
- Required fields, optional omission, identity metadata and the complete allowed-key set.
- Exact value/carrier shape, enum strings and UTF-16 token positions.
- Actual earlier producers and matching output names.
- Every reference to native-void identity anchors, including nested values in non-Mail actions.
- Explicit bounds for action count, nested collections and in-memory cycles.

Unknown Mail operations and the four unqualified ShowWhenRun fields fail closed. Parameters of unrelated actions are not generally validated; they are inspected only where necessary to reject consumption of a Mail void anchor and establish workflow-wide identities.

The JSON result reports the original input hash, checked indices/fields and actual reference edges. `nativeRuntimeCredit`, `entityTypeValidityVerified` and `assemblyAdoption` remain false.

## Qualification and retained failures

The initial original-Pure phase compiled exactly two new sources. It produced a one-action Compose workflow and a two-action synthetic-input/SetRead workflow. The complete descriptor, optional omission, empty text, Boolean false, three unique UUIDs and one actual prior-producer edge were independently compared. The native-void declaration remained empty. All 112 original Pure files and the binary were identical before and after.

A separate candidate phase qualified eighteen new source identities incrementally: sixteen original unsigned outputs and two expected original-compiler refusals. The initial two sources were not replayed. Four positive workflows exercise all fields, omission, dynamic carriers and repeated occurrences. Twelve compile-success controls fail the strict wire gate as required. The two malformed calls retain their actual original diagnostics and no artifact.

The final Linux run executed **35 distinct Python methods, all passing**, against those exact retained bytes. Both the thirty frozen source inputs and all seventy-seven selected-original members were identical before and after. That phase made no compiler, native or provider call. Its two CLI success/refusal assertions are included in the thirty-five methods, not counted as additional tests.

| Positive original workflow | Total actions | Mail occurrences | Prior-producer reference edges |
| --- | ---: | ---: | ---: |
| All fields | 19 | 12 | 33 |
| Optional omission | 19 | 12 | 14 |
| Dynamic references | 21 | 12 | 47 |
| Repeated occurrences | 11 | 10 | 8 |
| Four-workflow scope | 70 | 46 | 102 |

The checks compare the exact declared keys, typed values, descriptor strings, identity metadata, optional absence and reference relationships. They do not claim an additional generic whole-workflow equality test. The original complete workflows and first-phase typed trees are retained for independent inspection.

Three unexpected compiler failures remain in the candidate history. The first fixture omitted the original `actions/calendar` include. After correcting only the three affected fixture headers, two different fixtures encountered the reserved original `color` constructor token. Each was renamed to `flagChoice` only when its actual failure was observed. Successful compiler cases were retained and never replayed. There were twenty-one actual compiler calls in the eighteen-identity candidate phase: the eighteen accepted outcomes plus those three retained failures. The earlier two expressibility calls are a separate scope.

The fixture-name correction changed one expected output-name assertion, preserving the original binding rule; an inverse proof reproduces the earlier method body. The other thirty-four method bodies stayed byte-identical. The test setup now follows the explicit selected-originals index and verifies the original cohort receipt for every chosen outcome; it does not fabricate a combined successful run. A local variable shadow in the prepared Linux controller was corrected before its first execution and is retained separately.

The original admission stop is retained. It executed zero compiler calls and came from a lifecycle-classifier error in the operational controller: descriptive status text was mistaken for an active lifecycle despite a terminal state. The corrected controller retained all unknown/active owners and unchanged resource reservations. This operational correction is separate from product source and compiler behavior.

## Retained evidence

`evidence/qualification.json` records the bounded final result and original receipt hashes. `evidence/source-manifest.json` lists this extension's source files. `evidence/originals.tar.gz` and `evidence/original-file-map.json` preserve the selected original outputs, raw compiler and Python streams, failed cohorts, source snapshots, correction records and original producer scripts. The archive is byte-compared with its retained originals.

The selected-original index is an evidence assembly, not a new compiler run. Its historical status predates the Python qualification and remains unchanged. The separate final qualification records the later thirty-five-method result. Private operational receipts that contain other projects' lease/process information remain in their original custody; the public evidence contains explicit projections, original hashes and a classification map. No private owner inventory is published.

The original native contract and later PR53 qualification are preserved separately under `evidence/native-provenance/`; old snapshot notes are not rewritten. The final independent peer receipt is attached as an additional evidence file. Earlier limited source/producer review stays unchanged with its original narrower scope.

This component remains separate from original App Intents runtime, Pack assembly, installed consumer and product-release acceptance. None of those gates is closed by these authoring and wire checks.
