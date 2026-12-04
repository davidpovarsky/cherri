# Native editor accessibility labels — source-only delivery

Four existing image-only editor controls now have explicit action accessibility labels. The bound source previously supplied the SF Symbol image and a stable automation identifier for each control, without an explicit action label. No synthesized or spoken label was measured in this task.

The implementation adds four SwiftUI modifiers and two dedicated localization files. It preserves the complete original editor source after those four lines are removed.

## Label mapping

| Existing identifier | English action label | Hebrew action label | Localization table |
|---|---|---|---|
| `hoverButton` | Show Symbol Information | הצגת מידע על המזהה | `EditorAccessibility` |
| `signatureButton` | Show Call Signature | הצגת חתימת הקריאה | `EditorAccessibility` |
| `renameButton` | Rename Symbol | שינוי שם המזהה | Existing `Localizable` key |
| `clearEditorButton` | Clear Source | ניקוי המקור | `EditorAccessibility` |

The dedicated English and Hebrew tables each contain the three new keys. The two existing default tables retain all 28 entries byte for byte. Rename reuses its inherited key, so no active default localization file is changed.

Clear Source describes the existing icon button. Its Clear Document confirmation title, buttons, message and behavior remain unchanged. All button handlers, caret/position capture, request guards, images, identifiers, layout and editor transactions remain unchanged. All 16 existing UI test files and the project declaration are byte-exact to the isolated parent.

## Source and integration boundary

- Implementation: `08f3b2c328ed9f9f1188025c0c7dcf45a0e8e214`.
- Tree: `178a5693815f50e428e7ce07bdc817ccff1ff897`.
- Parent: `5fe96e4007d7895a150f614cec5aeccda75bbf86`.
- Branch: `supplementary/native-editor-accessibility-labels-67096aab`.

The original EditorView body was bound directly to current public commit `c7c4ede48a6b3e9d784d7a5d3c9c28ba8e741576`. The selected source comparison covers 47 app Swift bodies, 16 UI Swift bodies and the project file. The isolated parent retains an older Session body; this component does not replace the current primary Session correction or represent the assembled app.

The inspected active Apple workspace-localization component had the earlier 23 default keys. The Rename Symbol key used here comes from the later completed Rename resource successor already inherited by this isolated parent. Adoption must preserve that dependency; these source facts do not claim that the later default-table additions are already in the running app.

The original project declaration includes the CherriApp source/resource paths and retains the existing CodeEditorView and SwiftShortcuts pins. This is declaration-level evidence only. No generated project or built bundle was inspected. The three new keys use an explicit table, and the reused Rename key uses the default table, through the documented [SwiftUI Text lookup](https://developer.apple.com/documentation/swiftui/text/init(_:tablename:bundle:comment:)) and [Text accessibility-label modifier](https://developer.apple.com/documentation/swiftui/modifiedcontent/accessibilitylabel(_:)-2gu84).

## Verification performed

The owner checked the exact four-line inverse, the three source hashes, the new English/Hebrew values, stable identifiers, preserved default tables and unchanged selected source/test bodies. The successful staging continuation has 164 static checks and 74 read files; it revalidates all 73 input files from the earlier inspection, whose 172 checks completed before the sparse staging refusal.

An independent source/Hebrew peer completed 84 checks and 37 reads. It verified the current public editor body, the four-line inverse, dedicated resources, existing default keys, package pins and identifier-based UI selectors. This was a source review with zero SDK, import, test or native actions.

Owner canonical readback compared all 9,330 path/mode/Git identities, all three changed full bodies, the parent and the branch ref. The 9,328 inherited paths remain present; one existing editor leaf changes and two resource leaves are added. This is full-tree identity comparison, not a read of every inherited blob body. The canonical commit was imported locally only after its raw Git hash matched exactly.

## Retained preparation history

The first owner static reader expected a Boolean where the accepted scope actually stored the two protected resource paths. The second inspection completed its source checks, then plain `git add` refused the two new resource paths outside the sparse definition after staging EditorView. A separate continuation retained both failures, revalidated the exact inputs and staged only the three authorized files with `--sparse`. Product bytes were unchanged.

A fresh context-provider error remains a failed read, not proof of inactivity. An oversized argument used to save already fetched original records was rejected before child creation; bounded writes subsequently preserved those records without refetching them. These are preparation and transport records, not failed product or native tests.

## Execution and custody

Status is **SOURCE_ONLY**. There are zero new or executed test methods, Swift compilations, SDK typechecks, Foundation bundle lookups, native app runs, simulator/device runs, visual/RTL/VoiceOver checks or CI dispatches. Actual screen-reader naming and built-resource resolution remain with the existing native integration owner. This delivery adds no new release waiting condition.

The owner sealed and verified every member of the private original-evidence archive, then received a successful durable-save acknowledgement. The earlier pending-save record remains unchanged. Archive-byte verification and canonical publication are owner-attributed records, distinct from the independent source review. Only the three classified source files and these two authored summaries are public; raw provider records, ownership data, review helpers and archives are excluded.
