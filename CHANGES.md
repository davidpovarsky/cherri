# Changes

## 2026-12-27 — One syntax and explicit edition selection

- Identical Cherri text can have different meanings across editions. Resolve
  file and project entries and --edition before dispatch. Preserve unmarked
  commands, reject conflicts and include the edition in module analysis keys.
- Add the One specification, scanner, recovering syntax tree and formatter.
  Preserve original spans, comments, decoded strings and argument order.
  Keep syntax-only checks distinct from semantic validation. Compiling or
  debugging One must fail before writing a Shortcut until lowering is ready.
- Exercise the grammar, hostile cases and workflows with independent syntax
  expectations. Keep the shared catalog and compatibility parsers intact.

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
