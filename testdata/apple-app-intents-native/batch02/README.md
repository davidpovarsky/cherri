# Follow-up native Apple App Intent observations

This batch adds three canonical Cherri actions from independently observed Apple identifiers:

| Cherri call | Original action identifier | Parameters | Coverage boundary |
| --- | --- | --- | --- |
| `createJournalAudioEntry()` | `com.apple.journal.CreateEntryAudioIntent` | None | Declared iOS 18 / macOS 26 minimums |
| `generateShortcut(prompt, ?answer)` | `com.apple.shortcuts.GenerateShortcutAction` | Required text `prompt`, optional text `answer` | Both macOS and iOS 27 bundle metadata observed |
| `stopRunningShortcut(?context)` | `com.apple.shortcuts.StopWorkflowAction` | Optional text `runningContextIdentifier` | Conservatively Mac-only |

The callable definitions remain in the original `actions_std.go` map. These files are native observations for tests, not another product catalog. All existing 21-action native tests remain in place; the follow-up tests reuse their fixture reader, source construction and original compiler/strict-import helpers.

## Original evidence

The unchanged `tools/shortcut-runtime/probe_app_intent_metadata.py` obtained three original `INAppIntentDescriptor` dictionaries and three original string parameter states on macOS 27.0 (26A428), 2026-12-04. Each observation retains its installed app metadata and Info.plist SHA256. Every outer action identifier is independently present in the retained original `docs/apple-runtime/macos-27/toolkit-apple-actions.json` registry as a public runnable action. Descriptor lookup alone is not used as proof of registration.

| File | SHA256 |
| --- | --- |
| `journal-native.json` | `8d267ef233f387af9443754465e19464e7fa26b2da5fe6fc60307e8177a28e8d` |
| `shortcuts-native.json` | `13c97e91dd703d4f3000d1c3c3d3f5721d5946fc18dfbbbcf46bc0679039cb8b` |
| `ios-shortcuts-metadata-summary.json` | `a99256472b2f0ba82b966c39fe7bc6b6841b55eba70989005cb7c336c0ae5c41` |

`generateShortcut` uses the original `WFWorkflowReference` entity output through Cherri's existing Variable output contract. No optional argument default is invented. The original `stop()` call and its `is.workflow.actions.exit` identifier, Nothing behavior and output mode are unchanged.

## Platform boundary

The iOS evidence is a filesystem-only read of the mounted iOS 27.0 simulator runtime, build 24A434. It did not start a simulator. The summary preserves all 14 action mapping keys in the original Shortcuts 10.0 bundle, build 5037.109, with the original file hashes. `GenerateShortcutAction` is present. `StopWorkflowAction` is absent from this particular bundle while present in the observed macOS bundle, so its new authoring call stays Mac-only pending independent iOS registration/export evidence. This is a conservative coverage limit, not proof that every iOS version is unsupported.

Journal's minimum versions come from its original macOS metadata availability annotations; they do not establish an iOS execution result.

## Validation boundary

Native action execution: **NOT_RUN**. Full original workflow serialization: **NOT_OBSERVED**. Signing and physical-device acceptance remain separate gates. The tests compare native descriptor/parameter observations, compile both dialects, exercise parameter omission and rejection, validate platform boundaries and check strict XML/binary round trips through the original importer. Synthetic workflow compositions are labeled as such.

The broader metadata census and the failed Notes rich-text observation remain retained evidence outside this fixture directory. They do not grant new callable coverage, defaults, identifiers or rich-text support.
