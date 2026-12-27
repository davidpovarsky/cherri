# Decisions

Major choices and the alternatives that were ruled out. Append only.

## 2026-12-25: agents debug the whole Shortcut by default, and only the final build is clean

- `cherri debug` compiles, checks the finished plist, and simulates every step. It reads the plist and not the
  source, so one debugger serves V2, Legacy and the vendored upstream compilers.
- The Skill's `build.sh` and the Shortcuts server run it on every build. Signed builds use the release profile and
  are rejected when a debugging action remains.
- A value only a device can give becomes a marked placeholder. It never counts as a checked result.
- Ruled out: an opt-in debug flag for agents, because they forget it. Injecting `debugLog()` after every action, because
  the result can be read only on a device and it changes the Shortcut being tested.

## 2026-12-25: real runs use Apple's engine on a Mac, with nothing real happening there

- `cherri debug` can repeat a run in the Mac's own Shortcuts engine (`tools/shortcut-apple-run`) and compare every step.
  It is on wherever `CHERRI_APPLE_RUNNER` is set. The simulated run stays the immediate check and follows what Apple's
  engine did in these comparisons.
- Actions with effects, a screen or a device behind them are replaced before the request leaves, not blocked on the Mac.
- Ruled out: GitHub's Macs, because every run would first start a new machine. `shortcuts run`, because it needs a signed
  import, a logged-in screen, and shows no step values. A tool of our own, because ActionKit loads only into programs
  that ship with macOS.

## 2026-12-25: A server reaches Apple's engine through a socket and a locked Mac

The live service confines the compiler to one binary without network access. It therefore gets an open socket
(`--apple-fd`), and the service's own bridge talks to the Mac. The Mac does not trust the request: `engine.m` refuses
every action outside its list, and `engine.sb` runs the engine without network, home folder or other programs.
Rejected: letting the confined compiler start `ssh`, which would need its key and the network inside the sandbox;
and trusting the compiler's replacement of actions alone, because the source comes from any connected user.

## 2026-12-25: `??` checks for an empty text itself

Apple's "has any value" is also true for an empty text (macOS 27.3), so `"" ?? "Guest"` gave an empty text in every
compiler. The If now asks for a value and, read as text, for one other than an empty text. Types that cannot be an
empty text keep the single check.
Ruled out: comparing without reading as text, because Apple stops with "Please choose a value for each parameter" on
an empty list or dictionary; and counting characters, which adds an action and replaces a list of empty texts.
The same applies to `if name` and `!name`: they keep Apple's meaning, and the debugger warns when the value is an empty text.

## 2026-12-25: Numbers, whole dictionaries and omitted arguments follow Apple's engine

Measured on macOS 27.3, for this compiler and for both original versions.

**Numeric conditions.** Apple compares numbers only when it knows that the value is one. After Get Variable, a repeat
result or a text, `x != 4` was true for 4 and `x > 4` stopped the Shortcut. The V2 language asks for Apple's older
comparison, where only `!=` had the fault. `FindNumberTypes` follows the values, and
only an input without a known number type is converted. Ruled out: converting every input, which changes Shortcuts that
already work; and an extra Number action, which reads an empty value as 0.

**Whole fields.** A variable in a dictionary field needs the state `WFDictionarySubstitutableParameterState` or
`WFArraySubstitutableParameterState`. A bare reference there is dropped without an error. Ruled out: writing JSON text
and reading it back, which turns a list of one item into the item.
Function arguments use the same fields, so a list arrives as its items and not as one text. In JSON-like source, the
marks `$dictionary` and `$list` say it.

**Omitted arguments.** Get Item from List stops beyond the end of the list, so the Legacy function header counts the
arguments that were sent before it reads one that may be missing. Ruled out: filling the defaults in at the call,
because another Shortcut may call the function too.

`numbertypes.go` is copied into both original compilers, which are modules of their own. A test compares the copies.

## The opening: two cherries, once (2026-12-25)

- **What:** On the first full launch the stems grow, a leaf opens, and two cherries hang from them and swing for a
  moment. One second. Only once, because the app opens on a document browser that people return to often. A tap skips
  it. With Reduce Motion the finished picture only fades in.
- **Why:** Owner request: an opening that suits each app, as in Nook (2026-12-25).
- **Not played:** again after the first full launch, or when a link, a document, a notification or a shortcut opened the
  app (the next full launch still has it); when tests launch the app with arguments, unless `-AppOpening` is one of
  them. Whoever already has the app sees it once, after the update.
- **Why this way:** a window of its own leaves the app's screens untouched, and Core Animation keeps moving while the
  app's own preparation holds the main thread, where a SwiftUI animation would stand still. The movement starts at
  `willEnterForeground`, because some apps begin that work before `didActivate`.
- **If undone:** nothing else changes; the launch screen is as it was.
- **Where:** `ios/CherriApp/App/AppOpening.swift` (the same file in every iTorah app), `AppOpeningArt+Cherri.swift`, two
  lines in `CherriApp`.

## 2026-12-27 — Scope simulator predictions to measured Shortcuts operations

The macOS 27.3.1 runner observed different outcomes for explicit decoding
and implicit conversion, and for an absent item and one blank Text. Model
the producer, field encoding and stop location separately. Keep localization
and precision caveats visible. Preserve static diagnostics even when a
native action can continue with no items. See [engine facts](apple-runtime/engine-facts.md).

We rejected using terminal output as the sole oracle. In m1-025 the dictionary
already had valid JSON at Get Text, then a bare WFOutput returned a blank.
The paired m2-002 and compiled m2-003 delivered JSON with a single text token.
Use synthetic inputs and compare fresh simulator results with the engine
through `scripts/apple-check`. Do not store raw executions in the repository.
The comparison rules have a separate owner. Changes to authored One semantics
remain an OWNER DECISION.

## 2026-12-27 — If Result does not inherit the branch type

An iPad stopped on a Get Dictionary Value input with a numeric operand, even for equality.
The simulator used the runtime value and could continue. Apply the same conservative rule
to If Result, including the 1 and 0 produced by exact Text equality and inequality.
The shared finalizer uses the Number reference coercion documented on December 25.
A presence test would treat zero as present and lose the false branch. Changing the helper
to native text equality would lose case sensitivity. For untyped Date inputs require a
conversion in source because the Number evidence does not establish a Date wire format.
Keep native imports intact and warn about the affected If.

## 2026-12-27 — Comparison evidence and source compatibility

The iPad stopped on dictionary equality against 1 before it reached greater than.
Apple’s macOS 27.3.1 engine stopped on untyped dictionary and list reads with
Text and Number operands. Matching reference coercions worked there. Extend
them to other untyped producers while preserving raw imports. These extensions
and the iPad result with coercion are unverified. Supersede the Date requirement
above with a warning. The Mac date-after test stopped, but its operand format
and answer are unverified. Unary Boolean tests also stay advisory to preserve
programs accepted by the live compiler.

## 2026-12-27 — Correct comparison advice after the third engine run

The macOS 27.3.1 controls supersede the two comparison notes above for generated
conditions. Type an ambiguous input on its consuming reference. Use
`WFDateContentItem` for Date predicates and `WFBooleanContentItem` for unary
Boolean tests. Warning alone left key reads that stopped (M3-019, 036). Keep
warnings and original bytes for exact native imports. Presence is separate.
A Date operand is a reference to a Date value in `WFDate`. Absolute before and
after use 0 and 2. Between uses 1003 and adds `WFAnotherDate`. Today uses
1002 without a bound. Do not substitute 1001/1000 with absolute dates
(M3-020 returned no/no), or infer a date from a literal token (C2-18).

Text comparisons on If and Repeat results, Base64, Get Variable and a self-call
worked without extra typing. Keep the protection for numeric results. Text "4"
from a literal list iteration or a self-call was unequal to Number 4 and did
not stop. Shortcut Input, mixed assignments and keys can stop even with a Text
operand. Do not infer a cast from the right side or replace the comparison
with presence. Legacy numeric equality on a direct key is a narrow exception.
Whole Split Text output did not equal its first item. Does Not Contain was
false when only one of two items contained the needle. Reject an existential
test of the negative predicate on each item. These observations do not
establish the exact join separator, installed Shortcuts or iPad behavior.

## 2026-12-27 — One object fields and Date lists (owner decisions)

- Accept a dynamic Bool in a JSON object field. Use native field type 4 with a
  substitutable state. M1-026/030 distinguish false from zero and quoted zero.
  Rejecting references unnecessarily excluded valid programs. Numeric or text
  substitution changes the JSON type. This decision makes no HTTP transport claim.
- Refuse One code that would box a Date list in a native array field. M1-040
  and M2-022 show localization to text, losing the Date type. A warning would
  still allow silent changes to later comparisons. Keep direct indexing valid
  and recommend explicit formatDate for text. Do not introduce a refusal in
  Legacy, V2 or Cherri 3.0.
