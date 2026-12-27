# Write a Shortcut in One

Run `cherri import Morning.shortcut --edition=one` to write `Morning.cherri`. V2 is still the default.
Keep the sibling `cherri-import-*.plist` with the source so identities and metadata survive.
Use `cherri check Morning.cherri --edition=one` after edits. Rename bindings and their `native.ref` uses together.
Unknown actions return `AnyContent`. Check warns and the simulator marks these steps unverified.
Add `--exact` for an identical typed tree. For a single-file archive, add `--fidelity=lossless` to the import command.

Compare unknown input directly, as in `if ShortcutInput > 3 { show("Got {ShortcutInput}") }`.
One uses the other operand to type an ambiguous comparison in the native If.
Use `present(ShortcutInput)` to test for input. Compare `parts[1]` to test the first split item.
An imported If keeps its original encoding until you edit that test. A native warning
identifies an If that can stop in Shortcuts. Check both answers after editing.
In imported files, declare `var names: AnyContent? = none` before a branch and use `append("Ada", to: names)` inside it.
Read the variable by name. Keep `getVariable(names)` when the next action reads the preceding result.
An imported menu can use `item "Version {Device["OS"]}":` to show the device’s system version.
A recovered function may take a map or list. Keep its argument keys and order when editing the values.

Ask once, give a blank answer a default and show the result.

```one
const name = Ask("Name?") ?? "Guest"
show("Hello, {name}!")
```

Extract a tracking number. Positions start at **1**.

```one
const report = "Shipped T-123"
const matches = matchText(report, pattern: 'T-\d+')
show(matches[1] ?? "No tracking number")
```

Put the thing you act on first. Label destinations with `to` and other arguments by role.
Omit unused options. Arguments run once in written order.

```one
const summary = Ask("What happened?")
saveFile(summary, to: "today.txt")
appendNote(summary, to: "Diary")
copyToClipboard(summary)
```

```one
const message = Ask("Message")
sendMessage(message, to: Ask("Contact"))
```

## Find a name or label

Action names are identifiers. Turn a familiar title into camelCase, such as
`getWhatsOnScreen` or `getContentsOfURL`. Use the spelling in the action lookup.
The formatter normalizes synonyms such as `quicklook` and `selectFiles`.
A bare type in a signature marks the primary input. Brackets mark optional slots.

```sh
cherri docs --edition=one --search remind me
cherri docs --edition=one --search סוללה
cherri docs matchText --edition=one
cherri docs saveFile --edition=one
cherri check hello.cherri --edition=one --json
cherri format hello.cherri --edition=one --write
cherri build hello.cherri --edition=one --output=hello.shortcut
cherri debug hello.cherri --edition=one
```

Search by title, task, name or label. An unknown call shows three nearby signatures.
Choose the one that fits the request. A syntax example can supply illustrative values.
For instance, one hour is `.hr` and uppercase text uses `uppercase(line)`.

Use `{"*":"one"}` in a nearby `cherri.editions.json` for project defaults.
Flags must agree with the manifest. Omit `--write` for a formatting preview.
Builds are unsigned. Check the simulator's steps and warnings. Verify device actions,
permissions and trigger installation on the target. Editors can use `cherri lsp --edition=one`.

Debug steps identify the source call in `authored` and its scenario name in `sampleKey`.
For example, `saveFile` without a destination uses `saveFilePrompt`. Inspect `effectVisits`
for repeated inputs in order, up to 64 per run. The summary `effects` groups them by action.

## Text, files and dates

Use `saveFile(summary)` to choose the destination at run time. Set
`selectMultiple: true` to loop over files, folders, photos or contacts.

```one
for file in selectFile(selectMultiple: true) {
    quickLook(file)
}
```

```one
const file = selectFile()
show(getFileDetail(file, detail: .fileSize))
```

```one
const start = date("2026-12-27T12:00:00Z")
const later = adjustDate(start, add: 1, unit: .days)
show(formatDate(later, dateFormat: .short))
```

Compare Dates with `<`, `>`, `between(day, low: start, high: end)` or `isToday(day)`.
Index a Date list directly. Before storing it in a dictionary or nested list, format each
date with `formatDate` because an array field would turn it into localized text.
For a JSON Boolean use `{"ok": flag}`. This also works inside the literal body of
`jsonRequest`. Quoting `"{flag}"` asks for text.

Double quotes interpolate expressions. Single quotes keep braces and backslashes literal.
Use `const` for fixed values, `var` for changes, and numbers for arithmetic.
Use the dot in enum members. A quantity takes a number and a unit, as in the following timer.

```one
startTimer(qty(5, "min"))
```

## Collections and absence

```one
const person = {"name": "Ada", "city": "London"}
const labels = for field, i in [person["name"], person["city"]] {
    yield "{i}. {field}"
}
show(combineText(labels, separator: ", "))
```

```one
const values: Map<Text, Text> = {"nickname": "Ada"}
const nick = values["nickname"]
show(present(nick) ? nick : "Missing")
show(nick ?? "Guest")
```

Annotate empty collections. A lookup that can miss has type `T?`. Guard with
`present`, choose a fallback with `??` or stop on absence with `require`.
A supplied empty list is present. `??` also replaces empty text, lists and objects.
Zero, false and a single space survive. Cancelling a prompt ends the workflow.

## Branches and functions

```one
function greet(name: Text, prefix: Text = "Hello") -> Text {
    return "{prefix}, {name}!"
}
const who = menu "Choose" {
    item "Friend": yield "Ada"
    item "Visitor": yield "Guest"
}
show(greet(who, prefix: "Welcome"))
```

Start each statement on its own line. Separate menu items with a newline or `;`. End every normal path through
a value-producing menu, loop or if with `yield`. A value-producing if needs an else.
Use `return` inside a function. Give parameters types and pass inputs explicitly.

```one
var total = 0
repeat i for 3 {
    total += i
}
if total == 6 {
    output("Total {total}")
} else {
    stop()
}
```

Use `output(value)` to return a workflow result and `stop()` for a result-free exit.
One handles fallthrough. No final Nothing action is needed in source.

## Files and triggers

```one
shortcut "Low battery" {
    trigger battery(level: 20, comparison: .falls_below)
}
showNotification("Time to charge")
```

```one
shortcut "Evening" {
    trigger timeOfDay(event: .time, time: "21:00")
}
showNotification("Plan tomorrow")
```

Put imports first, then the optional shortcut header, Text setup questions,
definitions and statements. Import a workspace-relative file using
`import "lib.cherri" as lib`. Qualify exported functions with `lib.`.

When converting an older Shortcut, check the caller’s result. A final display
can leave One without a return value. Write `output(value)` if the caller needs it.

## Common repairs

| If you wrote | Try this |
|---|---|
| 1. A title with spaces | Use its camelCase spelling. |
| 2. A pattern before the text | Pass the text first and label the pattern. |
| 3. A destination before the content | Write the content first and use `to` for the destination. |
| 4. Two bare action arguments | Look up the second label with `cherri docs`. |
| 5. An option set to `nil` | Omit that argument. |
| 6. A bare enum name | Start the member with a dot. |
| 7. A name starting with `@` | Read the bare name. |
| 8. A value declared with `let` | Use `const` or `var`. |
| 9. A string with an `f` prefix | Remove the prefix. |
| 10. JSON inside double quotes | Use single quotes for literal text. |
| 11. A field after a dot | Use brackets and a quoted key. |
| 12. A read at position zero | The first position is 1. |
| 13. An optional value in a required slot | Check presence or supply a fallback. |
| 14. Two menu items on one line | Separate them with `;`. |
| 15. An empty output call | Use `stop()` to end without a result. |
