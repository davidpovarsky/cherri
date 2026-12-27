---
name: one-shortcuts
description: Write, check, debug or convert an Apple Shortcut in Cherri One. Use for .cherri workflows, share-sheet actions, automations and unsigned imports when One is requested.
---

# Write a Shortcut in One

Start with the caller’s input, expected result and intended side effects.
Choose a concrete success case and a missing, blank or cancelled case.
Find the closest goal in [the recipe index](../../docs/language-one/recipes.md).
Copy the shape, including any imports. Replace example data with the caller’s inputs.

## Write, check, build, debug

1. Find a signature with `cherri docs --edition=one --search make text uppercase`
   or `cherri docs --edition=one --search תזכורת`. Then look up a single action
   with its identifier, as in `cherri docs matchText --edition=one`.
   Read the primary input, labels, optional brackets, enum members and result.
   Check any suggested repair against the request. For uppercase, use `uppercase(line)`.
   Related signatures and syntax examples can have different meanings. For dates verify
   the scale too. One hour uses `.hr` and one day uses `.days`.
   Compare Dates directly. Index Date lists directly or format each date with
   `formatDate` before storing the list inside an object or another list.
   Pass a JSON Boolean as `{"ok": flag}`. Quoted interpolation produces text.
   Compare `parts[1]` for the first split item. Check both branches of an imported
   If with a native warning. Editing the test lets One type the subject.
   A full Legacy catalog means the executable lacks this lookup. Use a One build.
2. Write a UTF-8 file. Select One explicitly on every command or set
   `{"*":"one"}` in the nearest `cherri.editions.json`. Flags must agree.
3. Run `cherri check Task.cherri --edition=one --json`. Fix the first diagnostic and repeat.
   Preview normalized names with `cherri format Task.cherri --edition=one`.
4. Build unsigned with `cherri build Task.cherri --edition=one --output=Task.shortcut`.
5. Run `cherri debug Task.cherri --edition=one --release --no-apple --scenarios=cases.json`.
   For the example below use `[{"answers":{"Receipt":"Paid A42"}},{"answers":{"Receipt":"none"}}]`.
   Inspect every step, finding, effect, output and type. Expect A42 and Missing.
   Also try `A-42`. It must give Missing. A near miss catches an over-broad pattern
   even when check, build and debug all succeed.
   Run again with `{"cancelAt":"Receipt"}` and check cancellation with no later output.

```one
const line = Ask("Receipt")
const codes = matchText(line, pattern: 'A\d+')
output(codes[1] ?? "Missing")
```

Pin `now` and `timeZone` for dates. Set `input`, `clipboard`, `answers` and `choices` as needed.
Use exact prompt strings as keys. Supply samples like
`{"samples":[{"action":"downloadurl","output":{"title":"Ready"}}]}`.
A sample stands in for an action’s result. A simulated send records intent.
Read `authored` for the source spelling and use the exact `sampleKey` in samples.
For instance, `getContentsOfURL` uses `downloadURL`. A prompted `saveFile` uses
`saveFilePrompt` and a named save uses `saveFile`. Inspect `effectVisits` for the first
64 effects in order and `effectVisitsNotShown` for overflow. The compact `effects`
list shows each action once. Check `steps[].note` for handled missing keys.
Verify permissions, recipients, device output and trigger installation separately.

## Ten rules

1. Put imports, optional shortcut header, setup, definitions and then statements in order.
   Open blocks on the header line. Start each statement on its own line.
2. Bind once with `const`. Use initialized `var` for updates. No `@`, `let` or implicit previous input.
3. Double quotes interpolate `"{name}"`. Single quotes preserve JSON and regex literally.
   Use `contains(line, text: "ok")` for a substring. Use numbers for arithmetic.
4. Put the subject first. Label the rest, as in `replaceText(line, find: "_", with: " ")`.
   Use `to:` for destinations. Omit unused options. Use dots for enum members.
5. Positions start at 1. Read `rows[1]["city"]`. In `for row, i in rows` the item comes first.
   Request multiple picks explicitly with `selectMultiple: true`.
6. Use `present` to guard an optional. Use `require` only if absence must fail.
   `??` replaces missing or empty values. Zero, false and spaces survive. Cancellation ends the run.
7. Use `getDictionary` for an object and bracket keys for fields. Handle a missing field separately
   from a service error. A network failure or invalid object can stop before either branch.
8. End each normal path of a value-producing loop, if or menu with `yield`.
   A value if needs an else. Put each `item "Label":` on its own line.
9. Type function parameters, pass dependencies explicitly and use `return` inside functions.
   Import with `import "lib/labels.cherri" as labels` and qualify exported names.
10. Use `output(value)` to return a workflow result. Use `show(value)` to display it.
    Use `stop()` for no result. A final ordinary action does not return a value.

```one
shortcut "Save excerpt" {
    from: ["sharesheet"]
    inputs: ["text"]
}
if present(ShortcutInput) {
    createNote(getText(ShortcutInput))
}
```

```one
setup project: Text {
    prompt: "Project"
    default: "Garden"
}
const name = text(project)
const entry = Ask("Entry")
addReminder("{name} / {entry}")
```

In the share-sheet header, keep the lowercase strings and the capitalized `ShortcutInput`.
Use braces for setup. An equals sign and a runtime Ask cannot declare an install question.
Use a Text setup question once, directly in an action slot. Reuse the result of that action.
Use `Ask` for each run. Test empty answers and cancellation separately.

## Import and convert

Keep the original and dependencies. For a local unsigned workflow try
`cherri import Old.shortcut --mode=v2 --fidelity=hybrid --output=Old.cherri`.
Keep exact regions intact. Use lossless import for archival fidelity.
For source, run `cherri convert Old.cherri --from=v2 --output=Review.cherri --json`.
Use `--from=legacy` or `--from=original-3` when appropriate. The latter needs the paired binary.
Use fresh output paths. Check the verdict even on success. Inspect changed graphs, V2 positions,
empty reads and implicit returns. Repeat the loop above and compare the same inputs and effects.
If conversion fails, retain the original and report the unsupported part.
See [conversion](../../docs/language-one/CONVERT.md) for archival mode and its private sidecar.
