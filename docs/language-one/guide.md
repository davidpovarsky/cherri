# Writing a Shortcut in Cherri One

Save this as `hello.cherri`. It asks once and uses a fallback for a blank answer.

```one
const שם = Ask("Name?") ?? "Guest"
show("Hello, {שם}!")
```

Split a line, read the first two fields and display a record.

```one
const parts = splitText("Ada,London", separator: ",")
const person = {"name": parts[1] ?? "Guest", "city": parts[2] ?? "Unknown"}
show("{person['name']} lives in {person['city']}.")
```

Build a list with a loop. Each iteration yields one result.

```one
const labels = for name, i in ["Ada", "Bo"] {
    yield "{i}. {name}"
}
show(labels[2] ?? "Missing")
```

## Run it

Select One explicitly. Unmarked files keep their existing edition.

```sh
cherri docs splitText --edition=one
cherri docs adjustDate --edition=one
cherri check hello.cherri --edition=one --json
cherri format hello.cherri --edition=one --write
cherri build hello.cherri --edition=one --output=hello.shortcut
cherri debug hello.cherri --edition=one
cherri lsp --edition=one
```

Use the last command only with a language client over standard input and output.
For a project, put `{"*":"one"}` in `cherri.editions.json` beside the sources.
A manifest and flags must agree. The nearest manifest wins. The file extension alone selects nothing.

1. Look up each action by exact name. The first bare type in a signature is the positional
   primary. Write every other label exactly. Square brackets in a signature mean you can
   omit that slot. Leave the brackets out of the call. The arrow gives the result type.
2. Check the file. Read the diagnostic code, original source span and message. Fix the
   first issue and repeat. Check includes lowering and graph validation.
3. Format without `--write` to preview. Use `--check` to require canonical formatting.
   Formatting alone validates syntax. Build emits an unsigned Shortcut.
4. Debug the source after building. Inspect every step, output and warning. A simulated
   value or device placeholder cannot prove permissions, delivery or automation firing.

## Values and action calls

```one
const instant = date("2026-12-27T12:00:00Z")
const later = adjustDate(instant, operation: .add, unit: qty(2, "hr"))
show(formatDate(later, dateFormat: .short))
```

- An action receives only what you pass. Capture an output with `const` before reusing it.
  Arguments evaluate once, left to right. Supply only needed options and omit defaults.
  A `Void` action stands alone. Use `output(value)` to finish with a result or `stop()` to finish early.
- Choose a listed enum member including its dot. Units are exact string literals.
  `qty` takes a number and unit. `color` takes red, green, blue and alpha from 0 to 1.
  Both constructors take positional arguments. Prefer UTC for a unique instant.
- Write one statement per line. Use commas between arguments, list items and map entries.
  Keep opening braces on the header line. Use `//` or `/* … */` for source comments.
- Double quotes interpolate expressions. Escape literal braces with backslashes.
  Single quotes keep backslashes and braces literal. Double an apostrophe inside them.
  Physical newlines work inside either form. Keep keys, import paths and metadata constant.
- Names are case-sensitive. Use Unicode letters, digits after the first letter, and underscores.
  Use a fresh name for each binding in scope. Use `var` only for a value that will change.

```one
var total: Number = 0
repeat i for 3 {
    total += i
}
if total == 6 {
    show("Total {total}")
} else {
    stop()
}
```

## Types and absence

```one
const values: Map<Text, Text> = {"nickname": "Ada"}
const nick = values["nickname"]
show(present(nick) ? nick : "Missing")
show(nick ?? "Guest")
```

- Types include `Text`, `Number`, `Bool`, `Date`, `List<Text>`, `Map<Text, Number>` and
  action content types. Annotate empty collections. Keep a space between `>` and `=`.
  Records infer their field types from quoted keys. Use brackets for all data reads.
- List positions and loop indices start at **1**. A known bad position is an error.
  A positive position beyond a dynamic list yields `none`. A lookup with uncertain
  presence has type `T?`. Guard with `present`, fall back with `??` or fail with `require`.
- `present` keeps a supplied blank. `empty` tests a present text, list or map.
  `??` evaluates the right side only for absence or empty text, list or object.
  Zero, false and a single space survive. Cancellation ends the workflow.
- Use `+`, `-`, `*`, `/` and `%` for numbers. Interpolate to join text.
  Use `==`, `!=`, `<`, `<=`, `>`, `>=`, `&&`, `||` and `!` in conditions.
  Use `getText` for display conversion. `number` currently needs a complete decimal literal.

## Functions, menus and files

```one
function greet(name: Text, prefix: Text = "Hello") -> Text {
    return "{prefix}, {name}!"
}
const who = menu "Choose" {
    item "Friend":
        yield "Ada"
    item "Visitor":
        yield "Guest"
}
show(greet(who))
show(greet(who, prefix: "Welcome"))
```

Declare functions at the top before statements. Give each parameter a type.
Only a default makes an argument omittable. Omit the result annotation for effects.
Pass inputs explicitly. Functions cannot capture workflow locals or call themselves.
Use `return` inside functions. Use `yield` on each normal path through a value-producing
menu, loop or if. A value-producing if needs an else.

Order a file as imports, optional shortcut header, setup questions, definitions,
then statements. Write `import`, a quoted workspace-relative `.cherri` path, `as` and an alias.
A library contains definitions and explicitly exports public ones with `export`.
Use `lib.name` to qualify calls. Keep executable statements in the root file.

```one
shortcut "Low battery" {
    trigger battery(level: 20, comparison: .falls_below)
}
showNotification("Time to charge")
```

Provide both the threshold and comparison. Check installation and firing separately
on a target device. Choose an action with the desired effect and review its permissions.

## Fifteen mistakes and repairs

| Mistake | Repair |
|---|---|
| 1. Using `let` | Declare a fixed value with `const`. |
| 2. Prefixing names with `@` | Declare with `var` for changes and read the bare name. |
| 3. Reassigning a constant | Change the declaration to `var` and keep the same type. |
| 4. Using an `f` prefix | Drop the prefix. Double quotes already interpolate. |
| 5. Writing JSON in interpolating quotes | Use single quotes around literal JSON. |
| 6. Writing a dollar before a hole | Write `{name}` alone or escape the dollar with `\$`. |
| 7. Labeling the primary argument | Pass the first bare type positionally. |
| 8. Passing a second positional action argument | Look up and add its exact label, such as `separator:`. |
| 9. Guessing an enum spelling | Copy a member from the action lookup, including the dot. |
| 10. Filling omitted options with `nil` | Leave the entire optional argument out. |
| 11. Reading position zero | Use position 1 for the first item. |
| 12. Reading a record with a dot | Use a quoted bracket key such as `person['city']`. |
| 13. Passing a possible absence directly | Refine with `present` or provide a compatible fallback. |
| 14. Reversing the loop names | Bind the item first and the optional one-based index second. |
| 15. Using a final expression as a block result | Write `yield` on each path or `return` in a function. |
