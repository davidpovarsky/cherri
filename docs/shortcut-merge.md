# Joining Shortcuts

Run `cherri merge --help`. Put flags before the files. Start with a check.

```sh
cherri merge menu --name Tools --check --json "Take notes=notes.cherri" "Read aloud=read.plist"
cherri merge menu --name Tools --output Tools.shortcut "Take notes=notes.cherri" "Read aloud=read.plist"

cherri merge embed --name Library --check --json Main=main.cherri Child=child.json
cherri merge embed --name Library --output Library.shortcut Main=main.cherri Child=child.json
cherri debug Library.shortcut --no-apple
```

A check runs the same linker and measures the serialized result in memory. A build creates a new unsigned binary plist and adjacent `.txt` and `.json` reports. Existing files cause a refusal. The default path is `NAME.shortcut` and the default name is `Merged`. The report goes to stdout as text or, with `--json`, JSON. Exit status 1 means failure. Look for `error` before consuming a report. Rebuilding creates new dispatch markers and generated IDs.

The reader accepts unsigned binary and XML plists, native JSON workflow objects and local `.cherri` sources. Source builds use the release profile. Choose `--edition v2` (default), `--edition one` or `--edition legacy` for the whole batch. Use already compiled unsigned files for mixed editions or Legacy projects with relative includes. Only compile trusted sources. The importer cannot decode signed AEA1 files. The command never signs, installs or runs a Shortcut.

## Choosing a mode

- **Menu** uses the specified order and labels. Labels default to file stems. Each body is spliced into its own mutually exclusive branch. There is no caller state to capture. A Stop ends the selected run. The menu returns the selected body's last result. Matching input types, no-input behavior and output settings are required. Embed dependencies first if entries call one another.
- **Embed** takes the main file first. Supply each transitive dependency once, in any order. `Child=file` declares the exact installed name used by Run Shortcut. Without a label the linker uses WFWorkflowName or the file stem. It resolves both the modern workflow name and the legacy name. Identifiers alone are insufficient. Remaining static calls are retained and listed in `external`. Check this list for missing modules. A run-time name, recursive call (including existing Run Self dispatchers), ambiguous name, cycle or unreachable dependency is refused.

The report lists the strategy and reason per input.

| Strategy | When | Observable behavior |
| --- | --- | --- |
| SPLICE in embed | Single literal Text action with no setup, variable reads or extra options, called with absent or literal input | The replacement keeps the caller's output UUID. No extra invocation. |
| SELF-CALL | Stateful or multi-action child, or a supported computed argument | A single guarded body runs with fresh named variables, repeat depth and Stop scope. Multiple calls share one set of setup questions. |

Self-calls use the compiler's native Run Self form and a private text prefix per child. The next character distinguishes absent input from empty text. An anchored Replace Text removes just that prefix and presence flag. Child Shortcut Input attachments read the extracted value. The main body continues to see the actual entry input. The dispatcher captures fallthrough through an If result and explicitly returns it. A Nothing action isolates implicit previous results. The extra tests and invocation increase latency and depth. Keep the installed name identical to `--name` and recheck after renaming.

Only absent input, literal text and a proven prior Text action with a direct output attachment are supported across a call. Text producers after control markers are conservatively refused. Pass-through Shortcut Input, arbitrary variables, files, images, dictionaries and lists cannot safely cross this envelope. The main must admit text for dispatch. A child's non-Continue no-input policy or incompatible output settings causes refusal.

**Shared input can invoke a child directly.** Anyone who reads a shared Shortcut can forge its marker. Do permission and consent checks inside sensitive children. Never use the menu, main logic or marker as an authorization check. Review literal hosts, app identifiers and sensitive actions per input. Possible keys are flagged without echoing their values. Static analysis can miss computed URLs and opaque app behavior. The unsigned file still contains the original data.

## What survives

The first document owns the icon, launch surfaces and entry settings. Main triggers remain in embed. Branch triggers are refused. Numeric client versions use the highest requirement. Unique opaque header fields are retained and conflicting ones refused. Action dictionaries and app descriptors are carried as native values. Binary data and string contents survive exactly. Container bytes, field order and XML formatting can change.

Identities are scoped to their source document. Ambiguous local producers, broken groups, dangling outputs, malformed attachment ranges and references to nonexistent loop levels are refused. Cross-document collisions are remapped through nested OutputUUID and GroupingIdentifier fields, including text attachments and aggrandizements. Literal strings are left alone. Setup defaults keep their types and new zero-based action indices. Questions that could retarget a linked call are refused.

For an in-tree consumer, pass raw documents from `DecodeNativeShortcutDocument(...).RawRoot` to `shortcutmerge.Merge(Request{Mode, Name, Inputs})`. It returns unsigned bytes, a report and an error. On error discard the candidate. Outside the Go module use the CLI JSON contract. Run `go test -count=1 ./internal/shortcutmerge` for generated simulator comparisons, negative mutations, native preservation and skill checks.
