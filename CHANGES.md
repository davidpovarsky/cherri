# Changes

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

## 2026-12-27 — V2 values, declarations and simulated runs

- Quoted fixed action fields disappeared during parsing. Carry checked text
  keys through formatting, registration and emission. Reject unknown or
  conflicting keys and keep native parameter escapes available.
- Preserve the selected Quick Action surfaces even when `from` comes last.
  Decode `askfor` and `stopwith` into typed no-input parameters. Keep the
  default surfaces, clipboard and opaque native behavior names.
- Scope native repeat globals by depth and loop kind. Reject missing required
  function returns, bare value arms that emit no result, and provably bad
  native list positions. Keep one-based native positions, zero-based optional
  subscripts, explicit yield and implicit native action results distinct.
- Preserve nested interpolation segments, concatenate Text for both addition
  forms and retain numeric references in dictionary fields and Boolean list
  rows. Keep list append, numeric addition, explicit text conversion and
  native Boolean dictionary literals intact.
- Give missing coalescing operands a Nothing producer and test dictionary
  keys for emptiness. Reuse the evaluated left operand, including literal
  dictionaries. Keep the fallback lazy and preserve zero and false.
- Give fresh debug consumers an empty input only when the workflow never
  writes the buffer. Never clear shared logs on export or change later loop
  reads. Warn when simulated number conversion uses a substring or exceeds
  safe integer precision, and avoid rounding integer display to 15 digits.

## 2026-12-27 — Compiler startup, V2 analysis and shorter workflows

- Startup grew temporary binding and parameter slices while registering
  templates. Allocate each at its known size. Keep binding order, nil empty
  signatures, independent consumer copies and complete builtin snapshots.
- V2 cloned and hashed a full base catalog again for single-file compilation
  and for each module. Keep one working copy per analysis, share the private
  base across module analyzers and quote printable ASCII directly. Preserve
  constructor isolation, full fingerprint bytes and custom-action scope.
- Optional presence analysis walked every join separately and boxed unrelated
  syntax records. Gather joins with function names and avoid boxing non-parts.
  Keep inactive interpolation parts out and retain all real presence consumers.
- Long interpolations rescanned entire line and template prefixes. Index long
  lines at rune boundaries and count only newly appended UTF-16 units when
  placing attachments. Preserve diagnostic spans, partial offsets, raw action
  references and non-BMP text.
- Integer chains emitted intermediate Math actions even for known operands.
  Emit one Number for checked, exact integer chains. Leave dynamic inputs,
  effects, division, overflow and text conversion on their existing paths.
- Migrated nonempty text returns added a Text producer before Output. Use the
  native text slot in legacy output mode. Keep explicit main and function
  return graphs, empty values, solitary references, lists, source origins
  and the deterministic identities of surviving producers intact.
