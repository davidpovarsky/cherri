# Joining Shortcuts

Run `cherri merge --help`. Put flags before the files. Start with a check.

```sh
cherri merge menu --name Tools --check --json "Take notes=notes.cherri" "Read aloud=read.plist"
cherri merge menu --name Tools --output Tools.shortcut "Take notes=notes.cherri" "Read aloud=read.plist"

cherri merge embed --allow-shared-input Child --name Library --check --json Main=main.cherri Child=child.json
cherri merge embed --allow-shared-input Child --name Library --output Library.shortcut Main=main.cherri Child=child.json
cherri debug Library.shortcut --no-apple

cherri merge insert --allow-shared-input Task --at start --check Main=main.cherri Task=task.plist
cherri merge insert --allow-shared-input A --allow-shared-input B --at after "Daily" --if has-input --name Routine Main=main.cherri A=a.json B=b.plist
cherri merge insert --allow-shared-input Extra --at end --name Combined Main=main.cherri Extra=module.shortcut
cherri merge compare --json before.plist after.shortcut
```

A check runs the same linker and measures the serialized result in memory. A build creates a new unsigned binary plist and adjacent `.txt` and `.json` reports. Existing files cause a refusal. The default path is `NAME.shortcut` and the default name is `Merged`. The report goes to stdout as text or, with `--json`, JSON. Exit status 1 means failure. Look for `error` before consuming a report. Rebuilding creates new dispatch markers and generated IDs.

The CLI accepts regular files totaling up to 64 MiB per invocation. The reader accepts unsigned binary and XML plists, native JSON workflow objects and local `.cherri` sources. Source builds use the release profile. Choose `--edition v2` (default), `--edition one` or `--edition legacy` for the whole batch. Use already compiled unsigned files for mixed editions or Legacy projects with relative includes. Only compile trusted sources. The importer cannot decode signed AEA1 files. The command never signs, installs or runs a Shortcut.

## Shared input

Modules refuse shared input by default. Use `--allow-shared-input NAME` only after reviewing that exact module. Repeat the flag for each approval. Use the input label, including case and Unicode spelling. No wildcard or pattern matching applies. An unknown, repeated or main-only name fails the check. The main in embed and insert keeps its own input policy.

- In menu mode a selected, unapproved entry stops before its body if Shortcut Input is present, including empty text. With no input, all entries can run.
- In embed and insert, **every SELF-CALL requires explicit approval**. Anyone who knows the marker can forge even a no-argument call and skip the main, menu or insertion guard. Shortcuts supplies the same input channel for external and internal calls. The linker therefore refuses to build that dispatcher without approval. A spliced literal has no dispatcher and cannot read input.
- Reports warn about approvals. Put consent and permission checks inside each sensitive module. Keep the approval list independent of the module files. The examples assume the named approvals have been reviewed.

## Choosing a mode

- **Menu** uses the specified order and labels. Labels default to file stems. Each body is spliced into its own mutually exclusive branch. There is no caller state to capture. A Stop ends the selected run. The menu returns the selected body's last result. Matching input types, no-input behavior and output settings are required. Embed dependencies first if entries call one another.
- **Embed** takes the main file first. Supply each transitive dependency once, in any order. `Child=file` declares the exact installed name used by Run Shortcut. Without a label the linker uses WFWorkflowName or the file stem. It resolves both the modern workflow name and the legacy name. Identifiers alone are insufficient. Remaining static calls are retained and listed in `external`. Check this list for missing modules. A run-time name, recursive call (including existing Run Self dispatchers), ambiguous name, cycle or unreachable dependency is refused.
- **Insert** takes a main followed by one or more modules. Use `--at start`, `--at end` or `--at after "comment text"`. The marker must be one literal Comment in the original main with exactly that text, including case and whitespace. It stays in the workflow. A setup-editable marker is refused. A marker inside a loop or branch runs the insertion each time execution reaches it.

### Insertion behavior

Each module runs once per visit in command-line order with **no Shortcut Input**. The main retains its own input and result. The inserted modules' results are discarded. A module can return early or stop its own frame. Main execution then resumes. A previous result is restored by reference, including when a trailing Comment passes it through. An unknown producer without a usable output identity, an unconditional Stop or Output before the location, duplicate names, calls between supplied entries, incompatible input or output settings and added triggers cause a refusal. An earlier conditional exit can skip the insertion. Always review external dependencies. Use EMBED for a supplied call graph.

Use `--if has-input`, `--if no-input` or `--if input-is=TEXT` for one If around the complete group. This tests the main Shortcut Input. An empty text counts as present. Equality uses the native text condition. Shell-quote the entire operand when it contains spaces. No arbitrary expression is evaluated. The condition does not forward input or authorize a child.

The report lists the strategy and reason per input.

| Strategy | When | Observable behavior |
| --- | --- | --- |
| SPLICE in embed or insert | Single literal Text action with no setup, variable reads or extra options, called with absent or literal input | Embed keeps the caller’s output UUID. Insert discards the result. Neither needs another invocation. |
| SELF-CALL | Stateful or multi-action child, or a supported computed argument | A single guarded body runs with fresh named variables, repeat depth and Stop scope. Multiple calls share one set of setup questions. |

Self-calls use the compiler's native Run Self form and a private text prefix per child. The next character distinguishes absent input from empty text. An anchored Replace Text removes just that prefix and presence flag. Child Shortcut Input attachments read the extracted value. The main body continues to see the actual entry input. The dispatcher captures fallthrough through an If result and explicitly returns it. A Nothing action isolates implicit previous results. The extra tests and invocation increase latency and depth. Keep the installed name identical to `--name` and recheck after renaming.

Only absent input, literal text and a proven prior Text action with a direct output attachment are supported across a call. Text producers after control markers are conservatively refused. Pass-through Shortcut Input, arbitrary variables, files, images, dictionaries and lists cannot safely cross this envelope. The main must admit text for dispatch. A child's non-Continue no-input policy or incompatible output settings causes refusal.

Review literal hosts, app identifiers and sensitive actions per input. Possible keys are flagged without echoing their values. Static analysis can miss computed URLs and opaque app behavior. The unsigned file still contains the original data.

The linker warns by input and action number when an untyped source such as Get Dictionary Value is compared with text, a number or a Boolean. Apple’s macOS engine stopped on untyped Text and Number comparisons. Convert the value to Text or Number in the source to match the operand. Presence tests need no conversion. The merger keeps source conditions intact. Its own guards use presence tests or text operands.

## Checking completeness

A successful check or build prints one completeness line with counts of source actions, import questions, triggers and top-level keys. The JSON `completeness` field carries the same line. Each `inputs[].origins[]` item identifies its source kind and one-based index or key, disposition (`kept`, `rewritten`, `replaced`), output positions and any rewrite or replacement reason. Target positions refer to the corresponding output array. A header key also has a one-based index in sorted source key order, so redacted names remain distinguishable. A relocated question may be unchanged if its target still has the same index. A literal child can have several destinations. A self-call replacement spans the envelope and Run Shortcut actions.

The linker verifies decoded output values and destinations against the source inventory. It accounts separately for generated actions. A missing entry, unexpected value, duplicate destination or lost setup target fails the merge. These checks establish structural accounting. They cannot establish that a device grants permissions or reaches every branch.

## Comparing actions

`cherri merge compare A B` reads two inputs in any supported format. It prints only action identifiers and one-based positions. With `--json`, the arrays are `onlyA`, `onlyB`, `changed` and `moved`. It writes no files. A successful comparison exits zero even when differences exist. This is an action comparison, so header, setup and trigger changes require separate review.

Identical shapes are paired first in occurrence order, then remaining instances of the same action and control mode. The shared strict graph comparator checks typed parameters and producer references after alignment. Consistent UUID and group renaming is ignored. A reference redirected to another producer counts as a change. A longest ordered subsequence avoids reporting every later action as moved after an insertion. One item can be both changed and moved. Repeated indistinguishable actions and equally good reorderings have no unique historical match. The output is one deterministic alignment.

## What survives

The first document owns the icon, launch surfaces and entry settings. Main triggers remain in embed and insert. Branch triggers are refused. Numeric client versions use the highest requirement. Unique opaque header fields are retained and conflicting ones refused. Action dictionaries and app descriptors are carried as native values. Binary data and string contents survive exactly. Container bytes, field order and XML formatting can change.

Identities are scoped to their source document. Ambiguous local producers, broken groups, dangling outputs, malformed attachment ranges and references to nonexistent loop levels are refused. Cross-document collisions are remapped through nested OutputUUID and GroupingIdentifier fields, including text attachments and aggrandizements. Literal strings are left alone. Setup defaults keep their types and new zero-based action indices. Questions that could retarget a linked call are refused.

For an in-tree consumer, pass raw documents from `DecodeNativeShortcutDocument(...).RawRoot` to `shortcutmerge.Merge` using a keyed `Request` with `Mode`, `Name`, `Inputs`, an explicit `AllowSharedInput []string` list and, for insert, `Insert: shortcutmerge.Insertion{At: "after", Marker: "Daily", If: "has-input"}`. It returns unsigned bytes, a report and an error. On error discard the candidate. Outside the Go module use the CLI JSON contract. Run `go test -count=1 ./internal/shortcutmerge` for generated simulator comparisons, negative mutations, native preservation and skill checks.
