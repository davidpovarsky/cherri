# Changes

## 2026-12-27 — Apple 27 review corrections

- Both parsers previously counted explicit `nil` as a required argument
  and then dropped the corresponding field. Reject that call, including
  required send and delete inputs. Keep optional positional gaps and
  explicit interactive inputs.
- The Messages and Clock finders used the opposite compound convention.
  Use ToolKit's Any = 0 and All = 1 for those providers, preserve stored
  predicates, check Library, sort and limit fields, and reject unsupported
  runtime filters before serialization.
- Preserve missing fields during import, including the confirmation before
  a contact photo or a message prefix. Reverse the two Apple reminder alert
  strings to booleans. A skipped list type or alert condition must stay absent.
  Ignore newly generated UUIDs when matching a shared action on import.
- Reject bare timer durations and dates before a scalar can be lifted to
  a reference. Retain the registered duration and date reference carriers.
- Keep the old fifth-slot video preset. Positive numeric speeds select
  Custom, including decimal speeds. Reject conflicting or incomplete modes.
  Derive GIF looping and automatic size independently. Normalize the old
  resistance family spelling before unit lookup and nested serialization.
- Require Books mode and a specific title together, or an explicit mostRecent.
  The historical target-only form supplies specific. Search Shortcuts needs
  the registered folder argument. Preserve Weather text, Notes folder and
  Reminders list results in the registry. Numeric consumers of formatNumber
  must convert the text, and scalar consumers of getNumbers or upcoming
  events must select an item.
- Withdraw the new Messages and Reminders intents without verified stored
  descriptors and Print Documents without an array transport witness. Keep
  them out of generated catalogs until their encodings are established.

## 2026-12-26 — Apple 27 actions and automations

- The shared catalog lacked registered actions for Messages, Reminders,
  Weather, News, Notes, music recognition, accessibility, workouts, Tips,
  Print Center and the App Store. Add their documented bindings. Preserve
  the original `searchAppStore` action alongside the distinct criteria-based
  `searchInAppStore` intent.
- Cherri 3.0 treated zero-argument Weather intents as incomplete because
  they used a fully qualified identifier. Recognize shared intents with a
  descriptor and an explicit identifier while keeping logic-only entries
  unavailable until their declaration is included.
- Correct mismatched image, media, Photos, reminder and contact fields.
  Keep video presets separate from numeric custom speed. Expose filter,
  sort and limit options for Messages and Clock, plus the observed options
  for Books, Shortcuts, Control Center, Calendar and screenshots.
- Align native choices and default values across the shared declarations
  and the originating Dropbox declarations. Preserve older literal aliases
  when their meaning is known. Report text for formatting and item names,
  and collections for detected numbers, upcoming events and searches.
- Expose the battery, screenshot and time-offset options in the trigger
  catalog from the same lists the validators use. Keep local resource
  authorization on the device.
- Regenerate the compiler bridge, registry and references together. Keep
  exact identifier, key, default and result-type tests alongside parity
  checks so identical mistakes in both compilers cannot hide regressions.
