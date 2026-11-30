---
title: Language Guide
parent: Language v2.0
layout: default
nav_order: 1
permalink: /fork-language/guide
---

# Cherri Language v2.0 — Language Guide
{: .no_toc }

**Version:** 2.0  
**Status:** Canonical Active Language  

Cherri Language v2.0 is a modern, statically typed language that compiles directly to Apple Shortcuts plists (`.shortcut`). It eliminates legacy DSL ambiguities, replaces ad-hoc preprocessing with a true AST and semantic IR, and provides deterministic tooling for CLI, LSP, and iOS applications.

## Table of contents
{: .no_toc .text-delta }

1. TOC
{:toc}

---

## 1. Quick Overview & What's New in v2.0

| Feature | Legacy Cherri | Cherri v2.0 |
|---------|---------------|-------------|
| **Variable Declaration** | `@var = value` or `const var = value` | `let var = value` (immutable), `var var = value` (mutable) |
| **String Interpolation** | `"Hello {var}"` (ad-hoc braces) | `f"Hello {var}"` (true parsed expressions inside `{}`) |
| **Raw Strings** | Not supported | `r"\d+\s+"` (no escape parsing) |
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

### Counting Loops (`repeat`)
```cherri
repeat 3 as i {
    show(f"Iteration: {i}")
}
```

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
2. Strips legacy `#include` statements
3. Converts string interpolation `"Count {count}"` to `f"Count {count}"`
4. Formats code canonically.

---

## 11. Scoped macros and build profiles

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

The cache archive supports present Text, Number, Bool and Date in both
dialects. V2 also supports source-proven Map and List shapes with recursive
Text, Number and Bool leaves, subject to the restrictions below, and definite
JSON null. V2 additionally accepts present homogeneous values whose type is
a pure chain of Lists ending in Text, Number or Bool, such as
`List<List<Number>>`. The complete element type must be known.

The literal TTL is a finite nonnegative number of seconds. A hit skips the
body; a miss runs it once. TTL zero bypasses storage and clocks.

```cherri
shortcut "Scalar cache" { version: "27" }
let cached = cache(key: "docs.scalar", ttl: 60) {
    yield "example"
}
return cached
```

Positive TTL uses version-27 Stored Content actions. Their missing-key,
persistence, clock and device behavior require native qualification. Date
archives retain the existing exact conversion guards. V2 structural archives
validate the complete recursive type, element counts and canonical text before
reuse. Map keys must be nonempty, path-free text; Unicode keys are supported.
If a runtime key or leaf is not representable, the body value is returned
without persisting an altered value.

Optional values and `none`, mixed or unknown shapes, Record, Legacy
containers and File remain outside the cache contract. Collection leaves
cannot be JSON null, Date or File. A cached type that contains a Map cannot
also contain a List directly inside another List; the new nested-list scope
is limited to pure List chains. These restrictions do not restrict the
separate local List/Optional storage described above.
Atomic concurrent updates and catchable native parser or storage errors are
also outside this contract. Sensitive values require explicit author marking
and opt-in; the compiler does not discover secrets automatically.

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

Returned callback items, Link/response-status recovery, redirect policy and
generic cancellation remain separate work. General `retry` is not an
implemented exception handler for arbitrary native actions. Neither these
source examples nor unsigned output establish complete pagination or signed
Apple runtime acceptance.
