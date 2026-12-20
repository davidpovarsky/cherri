# iTorah Shortcut templates

See [app and Kit coverage](../internal/shortcuttemplates/COVERAGE.md) for host availability and evidence.

Use Cherri v2 to generate an editable Shortcut. The compiler embeds the action definitions. Generating source and compiling an unsigned file work offline.

```sh
cherri --shortcut-template=list > actions.json
cherri --shortcut-template=testdata/shortcut-templates/server.json > "Lorvex Server.cherri"
cherri "Lorvex Server.cherri" --skip-sign --output="Lorvex Server.shortcut"
```

Keep the installed Shortcut name ending in ` Server` so AGY can discover it.

Pass `--shortcut-template=-` to read a plan on stdin. The list command prints a JSON array. Select by exact `id`, check the host and inspect ordered `params`, `output` and `source`. Use the Cherri function `name` for ordinary source calls. The same actions appear under the `itorah` category of `--actions-json`.

## Plan

Every example below is a JSON plan in [testdata/shortcut-templates](../testdata/shortcut-templates). Set `title` and choose a `kind`.

* [native-menu](../testdata/shortcut-templates/menu.json) uses Shortcuts menus. Each option has a label and either a sequence of actions or nested options.
* [mixed-menu](../testdata/shortcut-templates/mixed.json) sends rich or vCard rows to the selected Kit picker. Set `picker` to its exact catalog ID. The sample picker is bound to the ActionsLab QA host. Entries marked `labOnly` require that exact host.
* [smcp-server](../testdata/shortcut-templates/server.json) appends ` Server` to the title if needed. Each option supplies one tool name, description and sequence. An empty Shortcut Input returns JSON tool definitions. Pass the functionCall object itself, with `name` and `args`, to run a selected tool. The final action supplies the result, or the server returns `OK` for a void action.

Each step selects an `id`. Its `args` array follows the parameter order. Use a scalar literal, `null` to skip an optional parameter, or `{"previous":true}` for the preceding action’s result. In an SMCP tool, `{"argument":"query"}` also declares a required tool argument with the selected parameter’s type. Only expose actions you intend the caller to run.

For the sample server, pass `{"name":"find_tasks","args":{"query":"Today"}}`. Unknown tool names and missing values produce text responses. They do not change the success flag on the separate bridge.

The generated source uses installed app intents. An unsigned compile checks the workflow structure. Runtime behavior depends on app versions, installation, permissions and the device.

## Native values

For a parameter marked `variable`, check `swiftType`. In a menu use `{"shortcutInput":true}` to pass the original, already typed Shortcut Input. A GSD task, for example, must be a GSD task entity. JSON strings, dates, IDs and dictionaries are never converted automatically into native entities. The caller is responsible for providing the promised type.

For a tool, use a producer and a consumer in the same sequence. This example **creates and starts a task** when called. It exposes only the title to the caller.

```json
[
  {"id":"lorvex.CaptureLorvexTaskIntent","args":[{"argument":"title"}]},
  {"id":"lorvex.StartLorvexTaskIntent","args":[{"previous":true}]}
]
```

The first action returns a `LorvexTaskEntity`. The second accepts the same type. A list of tasks cannot substitute for one task. The SMCP input is reserved for the function call, so `shortcutInput` is unavailable there. Parameters without a compatible producer remain available to native menu callers.
