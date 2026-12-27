# Changes

## 2026-12-27 — Original Cherri 3.0 compiler

- Action declarations could erase the next line. Stop at the declaration
  boundary and keep adjacent calls, parameter bodies and intent metadata.
- Scope loop names during parsing and generation so nested loops restore
  outer bindings and a function parameter can share an item's name. Reject
  unavailable repeat globals. Use arithmetic for numeric accumulators over
  known numeric lists, preserving text concatenation and explicit coercions.
- Store computed numeric dictionary fields as numbers. Preserve quoted
  interpolation as text and the existing whole-list and dictionary carriers.
- Recognize color and quantity constructors only at calls. Apply declared
  color defaults and validate components before indexing. Preserve ordinary
  identifiers such as `colors` and complete literal constructors.
- Report malformed numbers, unclosed strings and interpolations, duplicate
  keys, missing typed outputs, literal zero divisors, nil repeat counts and
  provably invalid one-based reads at source locations. Keep include paths
  consistent across platforms, guarded division and reads after appends.
  The original nil-count fixture now has a rejection test. Its positive
  counterpart uses zero and still exercises the other nil forms.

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
