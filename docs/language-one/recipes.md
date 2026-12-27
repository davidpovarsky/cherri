# One recipes by goal

Each linked file is a complete Shortcut. For the last two, keep [the shared library](recipes/lib/labels.cherri)
under `lib/` beside the entry file. Run commands from the repository root with a One-capable Cherri.

```sh
file=docs/language-one/recipes/roster.cherri
cherri check "$file" --edition=one
cherri build "$file" --edition=one --output=Roster.shortcut
cherri debug "$file" --edition=one --release --no-apple
```

Use [the agent skill](../../skills/one-shortcuts/SKILL.md) for fixed debug inputs.
[The Go test](../../one_recipes_test.go) supplies one or more scenarios per goal.
The examples use synthetic data. Change sample dates, names and paths before running on a device.
Use a JSON endpoint you control in place of example.org. The status example handles an
error field in a returned object. Transport errors and malformed JSON can still stop the workflow.

When adapting a recipe, compare a Date directly with another Date. Index a Date list
directly or call `formatDate` on each element before storing the list in an object.
Keep a JSON Boolean unquoted, as in `{"ready": flag}`. Select the first split item
explicitly with `parts[1]` when only that item should decide a comparison.

Check existing Notes destinations, choose recipients and review actions that write, share or send.
A simulated action can confirm the requested operation and its inputs. Check permissions,
device-specific conversions and trigger installation on the target. Health routines use workout
and sleep triggers, timers and personal notes. They do not read or write HealthKit records.

## Where the goals came from

The [MacStories Shortcuts Archive](https://www.macstories.net/Shortcuts/) informed the quick
reminder, clipboard backup and shared-text capture goals. Discussions about
[batch resizing](https://www.reddit.com/r/shortcuts/comments/18n28tr) and
[share-sheet input types](https://www.reddit.com/r/shortcuts/comments/1hk2vh9)
motivated explicit iteration over selected photos and separate entry points for files and text.
The One programs and scenarios here are original.

## Clean, extract and translate text

- [Copy the first invoice number or report its absence](recipes/invoice.cherri)
- [Turn a comma-separated line into a row of hashtags](recipes/tags.cherri)
- [Count seat codes in a booking message](recipes/ticket-count.cherri)
- [Make a lowercase file stem from a headline](recipes/clean-title.cherri)
- [Get a two-letter shelf code from a book title](recipes/initials.cherri)
- [Collapse runs of spaces in copied text](recipes/dedupe-spaces.cherri)
- [Suggest a category for a filename](recipes/extension.cherri)
- [Read a Hebrew greeting aloud with a guest fallback](recipes/hebrew-welcome.cherri)
- [Number a Hebrew shopping list from one](recipes/hebrew-list.cherri)
- [Look up a Hebrew day name by abbreviation](recipes/hebrew-lookup.cherri)

## Lists, rows and totals

- [Make a contact sheet from a list of dictionaries](recipes/roster.cherri)
- [Count units across stock records](recipes/stock.cherri)
- [Calculate the price of the second line in an order](recipes/order-line.cherri)
- [Turn a packing list into a checklist for Notes](recipes/packing.cherri)
- [Get the city from a name and city pair](recipes/csv-city.cherri)
- [Distinguish an omitted shift from a supplied blank](recipes/shift.cherri)
- [Read a dotted field name literally from a price record](recipes/dot-key.cherri)
- [Generate consecutive parcel labels](recipes/labels.cherri)
- [Calculate the average of a week of commute times](recipes/average.cherri)
- [Stop a shopping plan when the fixed basket exceeds its limit](recipes/budget.cherri)

## Menus, prompts and clipboard

- [Choose a brew and start the matching timer](recipes/coffee.cherri)
- [Choose a status and copy a reply](recipes/reply.cherri)
- [Choose between hearing a line and putting it on the clipboard](recipes/read-or-copy.cherri)
- [Choose a tip rate and calculate a total for a bill of 80](recipes/tip.cherri)
- [Choose a destination and return its floor number](recipes/office.cherri)
- [Wrap copied text in typographic quotes](recipes/quote.cherri)
- [Save nonempty clipboard text to a chosen file](recipes/clip-backup.cherri)
- [Extract the first HTTPS host from the clipboard](recipes/domain.cherri)
- [Sign clipboard text with an optional alias](recipes/signature.cherri)
- [Ask for a location only if the clipboard is empty](recipes/check-in.cherri)

## Web, JSON and links

- [Read a status object and report an API error instead of the title](recipes/service-status.cherri)
- [Extract a gate from a pasted JSON object](recipes/flight.cherri)
- [Read a literal template from JSON without interpolating braces](recipes/json-template.cherri)
- [Count fields in a downloaded settings object](recipes/web-count.cherri)
- [Make a search link from a phrase](recipes/search-link.cherri)
- [Decode a percent-encoded filename](recipes/decode.cherri)
- [Drop the query from a pasted link](recipes/base-url.cherri)
- [Preview an HTTPS address before opening it](recipes/scan-link.cherri)
- [Add a nonempty article address to the reading list](recipes/reading.cherri)
- [Preview a QR code for a guest network information page](recipes/wifi-card.cherri)

## Dates, time zones and Calendar

- [Put tomorrow’s date on the clipboard](recipes/tomorrow.cherri)
- [Calculate the last return date for a two-week loan](recipes/deadline.cherri)
- [Find the departure time one hour before an appointment](recipes/lead-time.cherri)
- [Calculate a session length across midnight in UTC](recipes/elapsed.cherri)
- [Route a date before or after a fixed UTC cutover](recipes/office-hours.cherri)
- [Convert a London wall time for a Tokyo colleague](recipes/time-zone.cherri)
- [Name a file with the local day in the device time zone](recipes/daily-file.cherri)
- [Ask for a title and add a one-hour meeting starting now](recipes/meeting.cherri)
- [Schedule a site visit with directions in the event notes](recipes/visit.cherri)
- [Preview the next three calendar entries](recipes/agenda.cherri)

## Reminders, Notes and messages

- [Add a reminder only when the errand has a name](recipes/errand.cherri)
- [Create one shopping reminder per comma-separated item](recipes/grocery.cherri)
- [Create a flagged reminder with a context note](recipes/flagged.cherri)
- [Count and preview upcoming reminders](recipes/reminder-preview.cherri)
- [Append a dated entry to an existing journal](recipes/journal.cherri)
- [Create a two-line meeting note from prompts](recipes/minutes.cherri)
- [Preview matching notes or report an empty search](recipes/find-note.cherri)
- [Send an arrival message to a chosen contact](recipes/arrival.cherri)
- [Choose a delay and send an ETA message](recipes/late.cherri)
- [Preview a message and send only after confirmation](recipes/draft.cherri)

## Files, folders and share sheet

- [Write a short report to a named file](recipes/save-report.cherri)
- [Preview each file in a multiple selection](recipes/inspect-files.cherri)
- [Show the selected file alongside its size](recipes/file-size.cherri)
- [Create a project folder inside a selected parent](recipes/folder.cherri)
- [Preview a selected folder’s contents](recipes/browse.cherri)
- [Share a ZIP of selected documents](recipes/archive.cherri)
- [Return shared text as a quotation](recipes/shared-text.cherri)
- [Save a share-sheet selection to a reading note](recipes/shared-note.cherri)
- [Preview and save a file passed by another app](recipes/shared-file.cherri)
- [Open a Finder quick action to copy selected text in uppercase](recipes/finder.cherri)

## Photos, audio and media

- [Resize several photos and send them together by AirDrop](recipes/resize-send.cherri)
- [Copy the text from a photographed sign](recipes/ocr.cherri)
- [Combine selected photos into a vertical strip](recipes/panels.cherri)
- [Crop a square avatar and preview it before sharing](recipes/profile.cherri)
- [Remove a photo background and save the cutout](recipes/cutout.cherri)
- [Convert a selected image to JPEG without retaining metadata](recipes/jpeg.cherri)
- [Send the latest two screenshots to a nearby device](recipes/screenshots.cherri)
- [Record and review a voice memo before saving](recipes/voice.cherri)
- [Extract the audio track of a chosen video](recipes/audio-only.cherri)
- [Choose songs and queue them before or after other tracks](recipes/queue.cherri)

## Health routines and automations

- [Prompt for a warm-up when a workout starts](recipes/workout-start.cherri)
- [Offer to record a short reflection after a workout](recipes/workout-log.cherri)
- [Pause playback and announce bedtime during wind-down](recipes/wind-down.cherri)
- [Record a chosen drink size in a daily water note](recipes/water.cherri)
- [Start a stretch break on a morning schedule](recipes/stretch.cherri)
- [Offer a timed walk or a shorter rest](recipes/walk.cherri)
- [Remind the user to pack a charger at low battery](recipes/battery.cherri)
- [Speak a confirmation when power connects](recipes/charging.cherri)
- [Remind the user to take the cable when unplugging](recipes/unplug.cherri)
- [Add an evening planning reminder at a set time](recipes/evening.cherri)

## Setup, functions and modules

- [Ask for a branch name at install and stamp reports with it](recipes/setup-branch.cherri)
- [Configure a reusable check-in recipient at install](recipes/setup-contact.cherri)
- [Let the installer customize a daily reflection prompt](recipes/setup-prompt.cherri)
- [Choose a welcome phrase at install and reuse it at runtime](recipes/setup-language.cherri)
- [Apply a default percentage discount to an order](recipes/discount.cherri)
- [Build two ticket identifiers with a reusable prefix function](recipes/prefix.cherri)
- [Convert kilometers to meters for a route summary](recipes/mileage.cherri)
- [Validate an address prefix inside a function](recipes/validate.cherri)
- [Build inventory labels with an imported function](recipes/shelf.cherri)
- [Use a module to label a delivery range](recipes/delivery.cherri)
