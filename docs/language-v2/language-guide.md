# Cherri Language v2.0 — Language Guide

**Version:** 2.0  
**Status:** Canonical Active Language  

Cherri Language v2.0 is a modern, statically typed language that compiles directly to Apple Shortcuts plists (`.shortcut`). It eliminates legacy DSL ambiguities, replaces ad-hoc preprocessing with a true AST and semantic IR, and provides deterministic tooling for CLI, LSP, and iOS applications.

---

## 1. Quick Overview & What's New in v2.0

| Feature | Legacy Cherri | Cherri v2.0 |
|---------|---------------|-------------|
| **Variable Declaration** | `@var = value` or `const var = value` | `let var = value` (immutable), `var var = value` (mutable) |
| **String Interpolation** | `"Hello {var}"` (ad-hoc braces) | `f"Hello {var}"` (true parsed expressions inside `{}`) |
| **Raw Strings** | `'\d+\s+'` (single-quoted raw text) | `r"\d+\s+"` (no escape parsing) |
| **Multiline Strings** | Not supported | `"""line 1\nline 2"""` |
| **Function Declarations** | Header dispatch hack | `function name(params) -> ReturnType { ... }` (AST-first) |
| **Call Arguments** | Unlabeled positional only | Primary argument + named labels: `resizeImage(photo, width: 800)` |
| **List/Collection Indexing** | `getListItem(@list, 1)` uses a 1-based action index | **0-based indexing** (`list[0]`) |
| **Block Expressions** | Incomplete | `if`, `repeat`, `for`, `menu` yield values via `yield` |
| **Native Escapes** | Raw action syntax | `native.action`, `native.plist`, `native.ref`, `native.workflow` |
| **Tooling** | Compiler only | `cherri check --json`, `cherri format --write`, `cherri lsp`, `--capabilities-json` |

---

## 2. Variables and Bindings

### Immutable Bindings (`let`)
Variables defined with `let` are immutable. They cannot be reassigned.
```cherri
let name = "Alice"
let count = 42
```

A reassignment to a `let` binding is deliberately invalid. The documentation
test requires the exact `E_ASSIGN_IMMUTABLE` diagnostic and verifies that
no unsigned shortcut is produced:

<!-- cherri-test: diagnostic E_ASSIGN_IMMUTABLE -->
```cherri
let name = "Alice"
name = "Bob"
```

### Mutable Bindings (`var`)
Variables defined with `var` can be reassigned with `=` or compound assignment operators (`+=`, `-=`, `*=`, `/=`):
```cherri
var counter = 0
counter += 1
counter = 10
```

### Type Annotations
Types are inferred automatically, but optional explicit type annotations can be supplied:
```cherri
let message: Text = "Welcome"
var total: Number = 0
var photos: List<Image> = []
```

---

## 3. Strings & Text

### Plain Strings
Enclosed in double quotes. Braces `{}` in plain strings are literal and are NOT interpolated.
```cherri
let greeting = "Hello, world!"
let jsonTemplate = "{\"key\": \"value\"}" // braces are literal
```

### Interpolated Strings (`f"..."`)
Prefix with `f`. Expressions inside `{}` are parsed and evaluated. Literal braces are escaped as `{{` and `}}`:
```cherri
let name = "David"
let count = 5
let message = f"User {name} has {count} items. Literal brace: {{example}}"
```

### Raw Strings (`r"..."`)
Prefix with `r`. Backslashes are treated as literal characters:
```cherri
let regex = r"\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b"
```

### Multiline Strings (`"""..."""`)
Enclosed in triple quotes:
```cherri
let sql = """SELECT id, name, email
FROM users
WHERE active = true"""
```

---

## 4. Types and Collections

### Primitive Types
- `Text`
- `Number` (both integers and floating-point values)
- `Bool` (`true`, `false`)

### Content Types
Native Apple Shortcuts content items:
- `Image`
- `File`
- `URL`
- `Date`
- `Contact`
- `CalendarEvent`
- `AnyContent` (arbitrary native Shortcut content)

### Collection Types
- **List:** `List<T>`, literal `[item1, item2, item3]`. Indexed starting at **0** (`items[0]`).
- **Map:** `Map<Text, V>`, literal `{"key": value}`.
- **Record:** Anonymous structural records `{ name: Text, age: Number }`.
- **Optional:** `T?`, e.g., `Text?` or `Number?`. Represented by `none` when absent.
- **Union:** Small type unions `Text | Number`.

---

### Absence, null and present empty values

`Optional<T>` and `T?` express the same optional type. `none` means absence;
it is distinct from present `false`, zero, empty text, empty List/Map, and JSON
`null`. The compiler preserves those distinctions in supported typed local
containers, without inventing a native plist null:

```cherri
let values: List<List<Optional<Bool>>> = [[false, none], [], [true]]
let snapshot = values
return count(snapshot)
```

Use typed operations to access these values. Private container storage is not an
arbitrary native action input or a persistence format. A diagnostic at such a
boundary must be resolved without flattening the value or replacing absence
with a sentinel.

---

## 5. Functions & Actions

### Calling Actions
Actions in Cherri v2 accept an optional primary argument without label, followed by named arguments:
```cherri
// Primary argument + named arguments
let photo = selectPhotos()
resizeImage(photo, width: 800, height: 600)

// Named arguments only
alert(alert: "Operation completed!", title: "Success")

// Unlabeled primary argument
show("Hello from Cherri v2!")
```

### User-Defined Functions
```cherri
function calculateDiscount(price: Number, percentage: Number = 10) -> Number {
    let discount = price * (percentage / 100)
    return price - discount
}

let finalPrice = calculateDiscount(100, percentage: 15)
```

---

## 6. Control Flow

### Conditionals (`if` / `else`)
```cherri
let count = 5
if count > 10 {
    show("More than 10 items")
} else if count > 0 {
    show("Some items")
} else {
    show("No items")
}
```

### Value-Producing `if`
```cherri
let count = 5
let statusText = if count > 0 {
    yield f"{count} items remaining"
} else {
    yield "Out of stock"
}
```

### Short Forms (`? :` and `??`)
```cherri
let count = 12
let nickname = ""
let size = count > 10 ? "many" : "few"
let name = nickname ?? "Guest"
```
Each is short for a value-producing `if`. `a ?? b` is `b` when `a` is missing
or is an empty text, list or dictionary. `0` and `false` are values. `a` runs once.

### Counting Loops (`repeat`)
```cherri
repeat 3 as i {
    show(f"Iteration: {i}")
}
```

The modern `repeat 3 as i` form exposes `i` as `0, 1, 2`. Nested loops have distinct index and item bindings; an outer binding is restored after an inner same-name loop.

The existing Legacy compatibility spelling `repeat i for 3` retains its native one-based `1, 2, 3` index. Migration and formatting preserve that spelling and meaning. Explicit native globals `RepeatIndex`, `RepeatIndex2` and subsequent numbered globals also retain Apple's one-based values.

### Iteration Loops (`for ... in`)
```cherri
let names = ["Alice", "Bob", "Charlie"]

// Item only
for item in names {
    show(item)
}

// Index (0-based) and item
for (index, item) in names {
    show(f"#{index}: {item}")
}
```

### Local list-valued loop results

V2 preserves supported local nested List and Optional loop results through typed
storage and consumers such as `count`, checked indexing and `for`. Immutable
bindings retain their source-point snapshot:

```cherri
let first = repeat 2 { yield ["first", "second"] }
let replacement = repeat 1 { yield ["replacement"] }
var current: List<List<Text>> = first
let snapshot = current
current = replacement
return count(snapshot) * 10 + count(current)
```

Mutable declarations also support branch and loop writes, matching mutable
right-hand-side values, direct loop producers and `+=`. The compiler tracks the
actual lexical declaration, including zero-iteration paths and shadowing.
Inference uses agreeing concrete sources; it does not invent an element type for
an otherwise unknown empty result.

```cherri
var current = repeat 1 { yield ["initial"] }
let snapshot = current
if true {
    current = repeat 1 { yield ["replacement"] }
}
repeat 2 {
    current += snapshot
}
return count(snapshot) * 10 + count(current)
```

A later write changes `current`, while `snapshot` retains the earlier sequence.
No artificial consumer is needed merely to justify an overwritten mutable
version. Ordinary native values and private structured-value storage still need
a supported representation at every boundary.

The following source retains an unsupported mixed payload shape:

<!-- cherri-test: diagnostic E_TARGET_VALUE_SHAPE -->
```cherri
let values = for item in [1, 2] { yield [item, "tail"] }
```

Private container carriers are not a public Dictionary format. Passing them to
an arbitrary native action, through implicit Previous, or through an unsupported
function/import boundary must remain an error. Widening to `AnyContent` does
not prove preservation. Native Repeat Results can flatten nested Lists; these
source and native-graph checks remain separate from signed Apple execution.

### Menus (`menu`)
```cherri
menu("Select an action") {
    case "Option 1" {
        show("Selected 1")
    }
    case "Option 2" {
        show("Selected 2")
    }
}
```

---

## 7. Metadata and Shortcut Headers

Declare shortcut properties using the `shortcut` declaration:
```cherri
shortcut "Network Routine" {
    icon: { glyph: 59789, color: 4282601983 }
    trigger wifi(event: .joined)
}
```

### Native automation triggers

The [generated Trigger Reference](triggers-reference.md)
lists the same families and typed options exposed by the compiler's
`--capabilities-json` response. Both dialects use the shared trigger codecs.
Authoring support describes the generated workflow; Apple controls which events
are available, how automations are installed, and when they may run.

An app-close automation can call an installed shortcut by its name:

```cherri
shortcut "Notes closed" {
    trigger app(event: .closed, apps: ["com.apple.mobilenotes"])
}
run("Notebook Notes Sync")
```

Apps may be specified as bundle identifiers or typed records containing
`bundleIdentifier`, optional `name` and optional `teamIdentifier`. Use the
identifier of the installed app; a display name alone does not identify it.

A notification automation receives a native notification object. Its
**Associated Content** property carries the original request or entity:

```cherri
shortcut "Notebook notification continuation" {
    trigger notification(apps: ["com.davidpovarsky.NotebookHebrew"])
}
run("Notebook Notes Resume", input: NotificationInput["Associated Content"])
```

Do not substitute notification title/body text or `ShortcutInput` for that
native property. `NotificationInput` is supplied by a matching notification
automation, not by an ordinary manual run. Install the named receiving shortcut,
configure the personal automation in Apple Shortcuts and grant the requested
permissions before testing it on the target device. The Notebook dispatcher
owns the request/acknowledgment protocol; the automation forwards the original
value without converting it to text or JSON.

The equivalent Legacy source uses one JSON trigger directive per line and the
existing positional action arguments:

```cherri-legacy-run
#trigger notification {"apps":["com.davidpovarsky.NotebookHebrew"]}
run("Notebook Notes Resume", NotificationInput['Associated Content'])
```

Compile that example with `cherri compile example.cherri --mode=legacy`.
Executable Legacy fences in this guide are compiled through the Legacy
compiler; historical `cherri-legacy` fragments elsewhere remain reference-only.

#### Platform clocks and stable identities

The default `platform: "ios"` emits Apple's hour/minute component values.
Select `platform: "macos"` explicitly when authoring native macOS Date
parameters. The choice depends on the intended workflow, not the machine that
runs the compiler.

```cherri
shortcut "Morning automation" {
    trigger timeOfDay(time: "08:30")
}
text("Morning automation")
```

For macOS, `"08:30"` denotes the explicit 2001-01-01 08:30 UTC reference
instant. A full RFC3339 date preserves a native imported date, including
subsecond precision:

```cherri
shortcut "Imported Mac time" {
    trigger timeOfDay(
        platform: "macos",
        time: "2026-11-30T08:30:15.25Z",
        uuid: "12345678-1234-4234-8234-123456789abc"
    )
}
text("Imported Mac time")
```

Apple applies its own timezone and event rules. An absolute date is not a
promise of a recurring local wall-clock schedule. Use the recurrence options in
the generated reference for the selected family and verify the automation in
Apple Shortcuts. An optional `uuid` preserves an imported trigger identity;
each trigger in one workflow must have a distinct valid UUID.

File, folder and disk-mount selectors require `configureOnDevice: true`.
Choose the local resource and authorize access on that device. Portable source
does not grant filesystem permissions or supply a transferable security-scoped
bookmark.

#### Importing triggers as editable source

Use semantic import for natural typed declarations in either dialect:

```bash
cherri import automation.shortcut --fidelity=semantic --mode=v2 --output automation.cherri
cherri import automation.shortcut --fidelity=semantic --mode=legacy --output automation-legacy.cherri
```

A natural import retains the trigger UUIDs and accepts only parameters that the
shared codec can reproduce exactly. Unknown fields or unsupported native
variants cause semantic import to fail. Hybrid and lossless imports preserve
unsupported data in their separate compatibility representation; preserved
payloads are not evidence of natural trigger support. Compile and sign an
edited workflow with the existing Cherri signing service, then verify import
and event execution separately in Apple Shortcuts.

### Setup Questions
```cherri
setup apiKey: Text {
    prompt: "Enter your API Key"
    default: "synthetic-key"
}
text(apiKey)
```

---

Setup questions are bound to one direct action parameter, as in `text(apiKey)`.
Declare a separate question for another slot. A declaration that is never used
does not create a native import question. An authored `Ask` value is a runtime
prompt; it is separate from a setup question.

## 8. Native Escape Hatches

When exact plist keys or undocumented actions are required, use `native`:
```cherri
let result = native.action(
    identifier: "com.apple.custom.action",
    parameters: {
        "CustomKey": "CustomValue",
        "Threshold": 100
    }
)
```

`rawAction("identifier", {...})` stores a dictionary or list the way a Dictionary
or List action does. Two keys change that, and imported source uses them:

- `{"$native": {"isCurrentLocation": true}}` stores the value as it is.
- `{"$file": "${photo}"}` as a form value sends the variable as a file.

A variable in a dictionary keeps its type: `{"k": info}` stores the whole dictionary
or list, and `{"k": f"{info}"}` stores it as text. When the type is not known, as in
imported source, `{"$dictionary": info}` or `{"$list": info}` in place of the value
says which one it is. The Legacy syntax, whose dictionaries are JSON, always needs
the mark: `{"k": {"$dictionary": "{info}"}}`.

A variable that only a raw *Add to Variable* or *Set Variable* writes can be read
by its name.

---

## 9. CLI Tools

### Check Code
Analyzes syntax and types without compiling:
```bash
cherri check my_shortcut.cherri
cherri check my_shortcut.cherri --json
```

### Format Code
Formats code using canonical Cherri style:
```bash
cherri format my_shortcut.cherri
cherri format my_shortcut.cherri --write
```

### Compiler Capabilities & Schema Metadata
Inspect supported features and action catalog fingerprint:
```bash
cherri --capabilities-json
```

### Language Server (LSP)
Starts a standard JSON-RPC Language Server on stdin/stdout:
```bash
cherri lsp
```

---

## 10. Migration from Legacy Cherri

Use the official `cherri-migrate` tool to update legacy files:
```bash
cherri-migrate legacy.cherri --write
```

The migration tool:
1. Converts `@variable = ...` to `let` or `var` based on reassignment analysis
2. Removes built-in action includes and converts module includes such as `stdfunc` to V2 imports
3. Converts string interpolation `"Count {count}"` to `f"Count {count}"`
4. Formats code canonically.

---

## 11. Importing Shortcuts (`--fidelity=lossless|hybrid|semantic`)

Use `cherri import` (or `--import=...`) to import an unsigned `.shortcut`, `.plist`, or `.json` file (or iCloud link) into Cherri v2 (`--mode=v2`, default) or Legacy (`--mode=legacy`):

```bash
# Lossless import (default): full-workflow native escape preserving 100% of plist structure
cherri import MyShortcut.plist --fidelity=lossless --mode=v2

# Hybrid readable import: emits natural Cherri calls where 100% wire-equivalent and falls back per-action to native.action(...) / rawAction(...)
cherri import MyShortcut.plist --fidelity=hybrid --mode=v2
cherri import MyShortcut.plist --fidelity=hybrid --mode=legacy

# Semantic import: best-effort human-oriented decompilation + strict V2 AST migration
cherri import MyShortcut.plist --fidelity=semantic --mode=v2
```

| Fidelity Mode | Guarantee | Best Used For |
|---------------|-----------|---------------|
| `lossless` (default for `cherri import`) | Exact recursive typed plist tree equality (the file encoding may differ) (`native.workflow` / `#workflowheader`) | Exact archival, round-tripping complex/third-party Shortcuts without any structural drift |
| `hybrid` | Exact recursive typed plist tree equality (the file encoding may differ) (`NATURAL_VERIFIED` semantic calls, control-flow regions & `#workflowheader` provenance + fail-closed `EXACT_NATIVE` escape) | Reading and editing real-world Shortcuts in natural Cherri syntax (`Legacy` or `V2`) while preserving exact wire fidelity |
| `semantic` (default for `--import=...`) | Best-effort readable decompilation (`MigrateSemanticLegacySourceToV2Strict` in v2 mode; fails closed if invalid) | Inspecting or refactoring simple Shortcuts where strict wire-level UUID/header preservation is not required |


## 12. Scoped macros and build profiles

The generated Actions Reference gives the canonical signatures. The examples
below describe the supported source behavior; compilation does not execute a
network request, a cache operation or Apple's Shortcuts runtime.

### Boolean conditions and presence guards

With no `type` or `nonEmpty` guard, `require` expects an actual Bool,
evaluates it once, and emits Alert followed by Stop This Shortcut on false.
Success preserves the value. Release keeps this semantic check.

```cherri
let ready = true
let checked = require(ready, message: "The operation is not ready")
return checked
```

This condition form differs from a presence guard:
`require(false, nonEmpty: true)` preserves present false, while
`require(false)` takes the failure path. Number, Text, Optional and AnyContent
do not acquire Boolean truthiness.

### Measuring values and effects

`measure` runs its body once. Debug emits timing diagnostics; Release retains
the authored body and its effects. Value bodies preserve their actual result,
and Void bodies cannot be used as a value.

```cherri
measure("preparation") {
    wait(0)
}
let answer = measure("calculation") {
    6 * 7
}
return answer
```

A native stop or error may prevent timer completion. This construct does not
provide try/finally or cancellation cleanup.

### Typed cache values and TTL

The cache supports present Text, Number, Bool and Date in both dialects.
V2 also supports source-proven recursive Lists and Maps with Text keys,
`Optional<T>`, and JSON null. Supported recursive leaves are Text, Number,
Bool and JsonNull. The complete type and storage layout must be known;
an annotation does not grant an arbitrary native value a cache codec.

The literal TTL is a finite nonnegative number of seconds. A hit skips the
body; a miss runs it once. TTL zero bypasses storage and clocks. Existing
scalar/Date and structural archive versions keep their original identities.

```cherri
shortcut "Scalar cache" { version: "27" }
let cached = cache(key: "docs.scalar", ttl: 60) {
    yield "example"
}
return cached
```

Optional presence is independent of its payload: present false, zero, empty
Text, an empty List or Map, and JSON null are distinct from `none`. An
explicit Optional type gives an absent value its persistent type:

```cherri
shortcut "Optional cache" { version: "27" }
let cached = cache(key: "docs.optional", ttl: 60) {
    let value: Optional<Bool> = none
    yield value
}
var present = 0
if cached != none { present = 1 }
return present
```

Supported V2 recursive shapes include `List<Optional<Bool>>`,
`Map<Text, Optional<List<Number>>>`, and `List<List<Map<Text, Number>>>`.
Declared contracts and captured aliases retain their type and presence across
later writes. Use typed consumers; private storage cells are not a public
Dictionary format or permission to pass the result to an arbitrary native action.

Legacy uses positional cache arguments. It admits homogeneous literal
containers whose complete element types follow from their immutable source.
An empty child can inherit a concrete sibling's type:

```cherri-legacy-run
#define name Literal cache
#define version 27
const cached = cache("docs.literal", 60) {
    yield {"empty": [], "values": [0]}
}
```

Legacy also accepts source-owned `paginateSelect` results with their proven
recursive layout. Coarse `array` or `dictionary` types alone do not establish
that layout, and Legacy does not acquire V2 Optional annotations.

Positive TTL uses version-27 Stored Content actions. Missing-key,
persistence, clock and device behavior require native qualification. Date
archives retain their exact conversion guards. Structural archives validate
the complete recursive type, layout and reconstruction before reuse. Map keys
must be nonempty, path-free text; Unicode keys are supported. If a runtime key
or leaf cannot be represented, the body value is returned without persisting
an altered value.

File, Date collection or Optional leaves, untyped None, Record, untagged
unions, unknown native values and arbitrary JsonValue remain outside the
cache contract. Native parser/conversion/storage errors and atomic concurrent
updates are separate limitations. Sensitive values require explicit author
marking and opt-in; the compiler does not discover secrets automatically.

### Bounded pagination and a page callback

`paginate` supports URL, cursor, page and offset next markers, request headers,
page/item limits and origin/cycle checks. Its optional trailing body receives
one immutable validated page as `Map<Text, AnyContent>`. It executes once per
validated page, after item validation and before next-marker processing.
The page is also Previous on entry; an authored action inside the body can
supply a later Previous.

```cherri
var pageCount = 0
let rows = paginate(
    "https://example.invalid/items.json", "items", "next", 3, 20, {}, "cursor"
) { page in
    pageCount += 1
    getVariable(page)
    wait(0)
}
return count(rows)
```

Replace the illustrative endpoint and field names with the real API before
execution. The callback is Void; yielded, returned or implicit final values are
rejected instead of silently discarded. Its parameter is lexical, captured
writes retain zero-or-many behavior, and zero budgets execute no callback.

### Explicit types on inline block parameters

A page header may state its supplied type explicitly:
`{ page: Map<Text, AnyContent> in ... }`. A V2 type alias that resolves to that
same type is accepted as well:

```cherri
type Page = Map<Text, AnyContent>
var validatedPages = 0
paginate("https://example.invalid/items.json") { page: Page in
    validatedPages += 1
    getVariable(page)
    wait(0)
}
return validatedPages
```

The annotation checks the actual page input; it does not convert it. The
parameter is immutable and local to the body. An outer binding with the same
name remains a separate binding. Legacy spells the corresponding native type
`dictionary`: `{ page: dictionary in ... }`.

These inputs are always supplied when their body executes. An optional
parameter marker, a default value, an Optional page type, or an annotation such
as `Text`, `AnyContent` or `Map<Text, Number>` does not match the page contract.
The optional trailing body on `paginate` means the entire body may be omitted;
it does not make its page input optional.

| Construct | Inputs to its body | When its body runs | Normal completion |
|-----------|--------------------|--------------------|-------------------|
| `measure` | None | Once | The body value, or Void for effects only |
| `cache` | None | Once on a miss; skipped on a hit | One supported cache value |
| `paginate` | One immutable page | Once per validated page; possibly never | Void |
| `paginateSelect` | One immutable validated item | Once per admitted item; possibly never | One typed result per item |

A `measure` or `cache` header cannot invent an input parameter. These are
inline lexical bodies tied to their compiler construct. The parameter syntax
does not create a callable value, an escaping closure, or a guarantee of cleanup
after a native stop or error. Named-function defaults retain their separate
function-call contract.

### Selecting a typed field from each item

The optional literal `itemKey` selects a required Dictionary field from each
validated item. `itemType` accepts `"dictionary"` (the default), `"text"`,
`"number"` or `"bool"`. Selected values retain their original native references:

```cherri
let titles = paginate(
    "https://example.invalid/items.json",
    itemKey: "title",
    itemType: "text"
)
return count(titles)
```

This selection is separate from the page callback, which still receives the
whole page and returns Void. Empty or absent selected values and standalone
nested Lists are not declared lossless result shapes. Number and Boolean modes
stop before the first GET if the native runtime cannot distinguish the required
Boolean and Number witnesses.

### Selecting one typed result per item

Use `paginateSelect` when each validated item must produce one logical
result. It shares the bounded traversal and URL, cursor, page and offset modes
with `paginate`, but requires an item selector instead of the Void page
callback. The result is `List<T>`, where the authored selector determines
`T`.

```cherri
let rows = paginateSelect(
    "https://example.invalid/pages/one.json", maxPages: 3, maxItems: 20
) { item in
    yield [false]
}
return count(rows)
```

Each admitted item evaluates the selector once. A selected false, zero, empty
Text, None or nested empty List still occupies one logical result position.
This example selects one List per item, so `count(rows)` counts selected
items rather than flattened Boolean elements.

Legacy uses its positional arguments and `nil` spelling for absence.
Nested literal Lists retain their recursive shape:

```cherri-legacy-run
const rows = paginateSelect(
    "https://example.invalid/pages/one.json", "items", "next", 3, 20
) { item in
    yield [[], [0, 2], []]
}
const selectedCount = count(rows)
getVariable(selectedCount)
```

The item parameter is immutable and local. Every normal selector path must
yield a compatible result; an enclosing return, or break/continue that would
escape the selector, is rejected. Nested authored loops retain their own
control flow and effects. Zero budgets issue no request and execute no
selector. Source-owned layouts remain attached through supported List
consumers and cache operations; a type annotation cannot erase conflicting
layouts or authenticate an opaque native value.

The optional page callback remains available only on `paginate` and stays
Void. Link/response-status recovery, redirect policy, transport timeout and
generic cancellation remain separate work. General `retry` is not an
implemented exception handler for arbitrary native actions. Arbitrary native
or File conversion needs its own contract. These source examples and unsigned
output do not establish signed Apple runtime acceptance.
