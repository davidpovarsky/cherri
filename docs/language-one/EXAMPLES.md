# One examples

Each block is a separate workflow. Use `cherri check FILE --edition=one` to verify it without running actions. Use `cherri format FILE --edition=one` to see canonical names and labels. See [Calls](SPEC.md#calls-functions-and-modules).

## Read a tracking number

~~~one
const report = Ask("Paste the confirmation")
const codes = matchText(report, pattern: 'T-\d+')
show(codes[1] ?? "No tracking number")
~~~

## Save the text and copy it

~~~one
const summary = Ask("Summary")
saveFile(summary, to: "summary.txt")
copyToClipboard(summary)
~~~

## Send a message

~~~one
const message = Ask("Message")
const recipient = Ask("Recipient")
sendMessage(message, to: recipient)
~~~

## Look up notes by name

~~~one
const notes = findNotes("Diary")
show(count(notes))
~~~

## Add a day

~~~one
const tomorrow = adjustDate(currentDate(), add: 1, unit: .days)
show(tomorrow)
~~~

## Preview selected files

~~~one
quickLook(selectFile(selectMultiple: true))
~~~

## Speak the first nonempty answer

~~~one
const answer = Ask("Name")
speakText(answer ?? "Guest")
~~~

## Keep a supplied empty list distinct from a missing list

~~~one
const names: List<Text>? = []
if present(names) {
    show(count(require(names)))
}
~~~
