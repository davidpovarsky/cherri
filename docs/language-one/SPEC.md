# Cherri source specification · One

One is the working name of the authoring edition. Double quotes interpolate
`{name}`, positions start at one, ordinary arguments after the primary need
labels and `??` handles absence and empty values. The rules below describe
the full language. [Architecture](ARCHITECTURE.md) records implementation scope.

## Grammar

Each line defines one rule. Quoted terminals are exact, uppercase names are scanner tokens, juxtaposition sequences, | alternates, parentheses group, ? means zero or one and * means zero or more. The start rule consumes the entire stream. Static rules below narrow the grammar. There is no recovery in an accepted parse.

~~~ebnf
file = top ( NL top )*
top = importDecl | header | setup | "export"? definition | stmt
importDecl = "import" string "as" name
header = "shortcut" string "{" ( field ( NL field )* )? "}"
field = name ":" expr | "trigger" name args
setup = "setup" name ":" type "{" name ":" expr ( NL name ":" expr )* "}"
definition = "type" name "=" type | "enum" name "{" member ( "," member )* ","? "}" | fn | action
member = name "=" string
fn = "function" name params ( "->" type )? block
action = "action" name params ( "->" type )? map
params = "(" ( param ( "," param )* ","? )? ")"
param = name ":" type ( "=" expr )?
type = unit ( "|" unit )*
unit = ( path ( "<" type ( "," type )* ">" )? | "{" prop ( "," prop )* ","? "}" ) "?"?
prop = name "?"? ":" type
path = name ( "." word )*
name = ID | "item"
word = ID | "import" | "as" | "shortcut" | "trigger" | "setup" | "export" | "function" | "action" | "type" | "enum" | "const" | "var" | "if" | "else" | "repeat" | "for" | "in" | "menu" | "item" | "return" | "yield" | "true" | "false" | "none" | "null" | "do"
block = "{" seq? "}"
seq = stmt ( NL stmt )*
stmt = bind | assign | call | control | "return" expr? | "yield" expr
bind = ( "const" | "var" ) name ( ":" type )? "=" rhs
assign = name ( "=" | "+=" | "-=" | "*=" | "/=" | "%=" ) rhs
rhs = expr | control
control = branch | "repeat" name "for" expr block | "for" name ( "," name )? "in" expr block | menu
branch = "if" expr block ( "else" ( branch | block ) )?
menu = "menu" expr "{" arm ( ( NL | ";" ) arm )* "}"
arm = "item" string ":" seq
expr = fallback ( "?" expr ":" expr )?
fallback = disj ( "??" fallback )?
disj = conj ( "||" conj )*
conj = cmp ( "&&" cmp )*
cmp = sum ( ( "==" | "!=" | "<" | "<=" | ">" | ">=" ) sum )?
sum = product ( ( "+" | "-" ) product )*
product = unary ( ( "*" | "/" | "%" ) unary )*
unary = ( "!" | "-" ) unary | primary ( "[" expr "]" )*
primary = NUM | string | "true" | "false" | "none" | "null" | "." word | path | call | list | map | "(" expr ")"
call = path args ( "do" ( name ( "," name )* "in" )? block )?
args = "(" ( arg ( "," arg )* ","? )? ")"
arg = ( word ":" )? expr
list = "[" ( expr ( "," expr )* ","? )? "]"
map = "{" ( pair ( "," pair )* ","? )? "}"
pair = string ":" expr
string = RAW | OPEN ( CHUNK | HOLE expr END )* CLOSE
~~~
## Edition selection and ownership

Use the root syntax, analysis, IR, backend, services, importer and debugger. One pinned shared catalog supplies action and trigger identities, signatures, wire codecs, effects and availability. Extend it in place.

- Select `one`, `original-3`, `legacy` or `v2` outside the source. For a single file use `cherri check a.cherri --edition=one`, `cherri format a.cherri --edition=one` or `cherri compile a.cherri --edition=one`. File-first compilation and `build` also accept the flag. No pragma, suffix inference or syntax detection.
- The nearest `cherri.editions.json` beside the resolved source or in an ancestor directory is a JSON object. Use `{"*":"one"}` for the project or `{"main.cherri":"one","old/lib.cherri":"legacy"}` for file entries. Paths are exact, relative to the manifest, with forward slashes. Reject duplicate keys. The wildcard, matching entry, explicit flags and any existing mode or compiler selection must agree. Reject conflicts, never retry. Pin target platform, version, locale-sensitive capabilities and catalog digest separately. Unmarked commands retain existing dispatch. New projects record the working edition explicitly. Cache by edition as well as source, dependencies, target and catalog.
- One edition per file. Keep original 3 (vendored per compat/README.md), Legacy and V2 available and unchanged by selection. No automatic conversion.
- Conversion parses with the recorded dialect and dependencies, binds symbols, converts the resulting operations, then checks the new typed graph, control paths, effects, header and payload against the source. Preserve comments and a span correspondence. When structural conversion is unsafe, preserve verified exact regions or the whole unsigned workflow as an editable archival unit. Keep the original source and dependencies alongside the conversion record. Report unsupported, broken or ambiguous originals explicitly. Never make a known bad artifact the semantic oracle.
- Edition intrinsics outrank aliases. Reject unavailable codecs, targets and collisions with those names. A target profile must identify its tested version and native behavior. Unknown capabilities cannot justify a rewrite.

## Lexical contract

UTF-8 without BOM. Convert CRLF to LF before scanning and retain a byte-offset map. Reject stray CR, malformed scalars, C0 controls except tab and LF, and raw bidi controls U+061C, U+200E–F, U+202A–E, U+2066–9 anywhere. Hebrew letters and combining marks are ordinary data. Emit diagnostics in logical order. Source ranges are half-open original bytes, line/column views one-based scalars, LSP offsets zero-based UTF-16 units. Count attachment ranges in decoded UTF-16, including surrogate pairs before a hole.

ID starts with underscore or a Unicode letter, continues with those, marks or decimal digits (Unicode 15.0 categories L, M, Nd). Require NFC for identifiers, compare exactly, never normalize strings or keys. Reserve alphabetic terminals except item, which also matches name. In a menu, item followed by a string and colon starts an arm. The word rule permits them in selectors and labels. As a name, a single underscore is a discarded loop binder only. A discarded binder introduces no name. An underscore discard may repeat. No implicit name repair, case folding or prefix matching. Reserve the native namespace and ambient RepeatIndex/RepeatItem with optional decimal suffix. They are invalid as ordinary values or binders. Only the specified native calls may use that namespace.

Scan left to right, longest complete operator first, then entire words. NUM is ASCII (0|[1-9][0-9]*)([.][0-9]+)? with no following Unicode letter or number, underscore or dot. Minus is separate. No exponent or range token. A semicolon separates menu arms only. Separate a generic closing > from = with whitespace to avoid >=. Consecutive > tokens close nested types.

Space and horizontal tab separate tokens. // runs to LF or EOF. /* … */ cannot nest. Comments separate tokens and preserve any LF as a break. Ignore leading/trailing breaks and collapse runs of breaks. Drop a break after (, [ or {, comma, colon or HOLE, and before ), ] or }, else or END. Angle brackets are operators in the scanner. Emit NL for every other break outside text. Thus a block opens on its header line. A statement ends at NL, closing brace, a menu arm separator or EOF. No newline continuation after return, an operator or a callee. A comma separates elements even across lines. Final commas are permitted where shown. A source comment emits nothing. Use the catalog comment action for visible text.

- Double quotes emit OPEN and CLOSE. CHUNK is a maximal nonempty span of literal text and escapes. Only backslash, double quote, n, t, r, left/right brace and dollar may follow backslash, decoding to themselves except LF/tab/CR for n/t/r. A solitary closing brace, unknown escape, or unescaped dollar immediately before an opening brace is an error. Escape the dollar for currency followed by a hole.
- In double quotes, an unescaped opening brace emits HOLE and restarts ordinary tokenization. The matching closing brace at local brace depth zero emits END. Maps and blocks balance independently of braces in nested strings or comments. A hole contains one complete expression. A doubled opening brace starts a hole containing a map when valid. It never escapes a brace.
- Single quotes delimit RAW. Two adjacent apostrophes inside stand for one apostrophe, consumed greedily before testing for a closing apostrophe. Backslashes, braces, dollars and comment signs are data. Both forms preserve physical LF and indentation without trimming. No prefixes or triple quotes. An unclosed construct fails at its opener. Use double quotes for ordinary text and RAW for literal JSON and patterns.
- A hole evaluates once in order and always produces Text, even alone. Use the profile’s display text for present scalar or displayable action results. Infer display support from verified producer and slot facts. An attachment of unknown type, including optional Shortcut input or a dynamic dictionary value, uses the native display conversion in a text hole. This creates no conversion action. A known missing scalar still needs a fallback. Fold only with identical rendering. Require deliberate formatting for structured or locale-independent output. Never render unresolved names as blanks. Metadata strings, import paths, enum values and keys are constant RAW or double quotes without holes.

~~~one
const שם = "רות"
const packet = '{"from":"{literal}"}'
show("🧭 {שם} · {packet}")
~~~

## Bindings, scope and evaluation

Root files start with imports, followed by at most one header, setup declarations and definitions, then one or more executable statements (including bindings). An empty imported workflow is valid with its import header alone. Root files cannot export. Libraries contain imports then definitions with at least one export. Signatures are visible throughout the file. Values enter scope after initialization. Each function, callback, block, arm and loop body has lexical scope. No shadowing of living names or aliases. Siblings may reuse names. Functions cannot capture workflow locals. Separate call and value namespaces. Reject duplicate names in one namespace, replacement of built-ins, type/module collisions and ambiguous paths.

const captures once. var is a typed mutable slot. Initialization is required. Infer the initializer type unless annotated. Only var may be reassigned. Compound updates snapshot the old value before evaluating the RHS, then commit one numeric result on success. Collections are immutable snapshots. Entity references capture identity only.

Evaluate statements, operands, argument values in written order, components, base then index, and holes left to right, depth first, once per visit. Reorder only captured arguments. Preserve unused effects. Exceptions are selected branches, short circuit, fallback and registered callback schedules. Never infer previous input. Cancellation and failure propagate immediately. Neither evaluates a default.

## Types and conversions

Literal types are Text for either quote form, Number for NUM and Bool for true and false. Annotations, parameters, returns, yields and collection elements supply context. Resolve a bare enum member, none or empty container only with a unique expected type. A declared JSON context includes recursive JSON literals. Reject ambiguous inference. A function default may be none only with an optional parameter. A bare path denotes a bound value or a qualified enum member. A call path names an intrinsic, action or function.

- Built-ins are Text, Bool, Number, Date, Color, Quantity, `List<T>`, `Map<Text,V>`, JSON, AnyContent, Void and the catalog's nominal content, entity and enum types. Quantity may be refined as `Quantity<D>` for a catalog dimension D. Unit arguments must resolve even for unrefined Quantity. Void is only the omitted result of an effect or function, never a value. An explicit Void result annotation is rejected.
- Aliases expand acyclically. T? adds one absence alternative before union. Flatten unions, deduplicate members, exclude Void. Use an alias to apply ? to a union. No user generics. Records are closed maps. A property marked before the colon can be omitted. A present field containing none needs a distinct representation if that difference is observable.
- Allow identity, injection into an optional or declared union, and erasure to a slot explicitly accepting AnyContent. This means one opaque present item. Whole collections need their own slot capability. Check literals contextually, then keep containers invariant. Records require all required fields and no others beyond listed optional keys. Branches join by identical type with optional lifting or a common declared target. Unrefined unions require one operation valid on every member.
- number(text) accepts an optional ASCII minus and one complete NUM, including at end of input with no trailing newline. Fold literals. For dynamic data use a proven parser or full validation plus verified conversion, otherwise diagnose at build. Native number extraction or default zero cannot stand in. getText requests display conversion. getDictionary accepts a dictionary or the profile’s object decoder and returns Map<Text,AnyContent>. Fail before use on a non-object or unsupported member. It makes no raw JSON fidelity claim. Entities never travel by display name.
- JSON admits strings, finite numbers, Booleans, null, arrays and objects. A Bool reference in an object field uses the native Boolean field with a substitutable value, preserving true and false distinctly from 1, 0 and text. The body of jsonRequest remains a literal object. A Bool field in that object or a nested object may reference a runtime value. This exception does not extend to headers. null requires JSON context and is present. none and omitted arguments are distinct and neither serializes as null. Exact JSON decoding must check duplicate decoded keys and representability before a lossy parser. Reject unavailable exact decoding.

## Numbers, units and time

Unary minus and binary +, -, *, / and % take Number and return Number. Division is numeric division with target rounding. Preserve negative operands, normalize negative zero to zero at source and compare represented numeric values without a tolerance. Never compare a displayed decimal in place of a number.

Number is finite target arithmetic. Decimal literals must survive a decimal round trip in the target codec. Integers written in source and discrete operands must be exact and within ±9007199254740991 and target limits. Keep identifiers beyond that range as Text. Dynamic calculations use documented target precision and rounding, including underflow. No portable last digit or canonical display promise. Preserve grouping. Reject unsupported operations, division or remainder by zero and nonfinite results. Remainder truncates the quotient toward zero. No text or list arithmetic.

Check names and types even on dead paths. Diagnose constant value faults unless statically unreachable (including skipped default branches). Use range facts or native failure where sufficient, otherwise check before unsafe use or refuse emission. Never silently truncate discrete operands or fold with different target rounding.

qty(number, "unit") and color(r, g, b, a) are fixed positional value constructors, never ordinary actions. Units are exact catalog literals, validated against the destination dimension, allowed units and range. Color uses four finite normalized channels in [0,1]. Reject zero arguments. No guessing units from text. Keep relative calendar components distinct from elapsed duration.

date takes a valid Gregorian YYYY-MM-DD HH:mm on the device or YYYY-MM-DDTHH:mm:ssZ in UTC (years 0001–9999, hours 00–23, minutes and seconds 00–59). Reject impossible literals. Local gaps and folds follow the pinned system resolver. Use UTC for an unambiguous instant. currentDate() samples per call. Compare instants. adjustDate uses civil days and elapsed hr only on profiles verifying that distinction. formatDate follows the selected profile and zone. Preserve original locale and date behavior in conversion. Reject a List<Date> at a native array field boundary, including a dictionary field, nested list or boxed loop row. Index the list directly to retain Date, or use formatDate on each element before storing text.

## Collections and absence

List elements evaluate in order. Infer one element type. Empty and heterogeneous lists need context, with an accepting element type for each item. count on a list measures elements. Never flatten nested or singleton lists, or stringify computed values.

Map keys are compile-time strings without holes. Decode first and reject duplicate keys. Values evaluate in source order. An unconstrained nonempty map infers a closed shape with exact decoded keys and field types. An empty map needs context. An explicit `Map<Text,V>` accepts an arbitrary finite key set of V. Use brackets for all data lookups, including keys containing periods. Dot qualifies modules, enum members and reserved native calls only. Use catalog actions for content properties. No hidden key paths or magic dictionary keys.

- A constant key on a known shape yields the field type. Reject absent keys. Optional keys and open or dynamic reads yield optionals over possible member types. Convert opaque bases explicitly. An optional base needs refinement, require or fallback.
- Lists and loop positions start at one. getListItem(xs, index: i) is the same operation as xs[i]. Statically invalid positions (nonpositive, fractional, known past end) fail. A proven position has type T. Proofs include integral positions in literal lengths through immutable captures, fields and nested literals, a for index on its sampled list and a repeat index bounded by count of the same unchanged list. Reassignment or a possible callback write invalidates identity. Additional optimization cannot change typing.
- Other positions yield T?. Dynamic nonpositive, fractional or unrepresentable positions fail. Positive past-end produces none before any invalid read. Fuse the upper check with a consuming branch. Never clamp. Retain a discriminator only where observed, e.g. for present, require, or distinguishing a missing key from a stored empty value. Use count, key membership, a tagged value or a dominating branch as justified by the producer. Reject unrepresentable distinctions including nested absence states.
- present(x) accepts T or T? and tests presence and refines a stable optional on its true edge. Negation swaps edges, && uses the true edge and || the false one. At joins and loop heads keep only facts true on every reaching edge. Writes kill prior facts, including through callbacks. require(x) accepts T or T? and returns the present payload or fails with a mapped error. Proven absence is an error on a reachable path.
- empty(x) tests zero characters, elements or keys of present Text, list, map or record. Whitespace and [""] are nonempty. Use actual container cardinality, never display text.
- a ?? b accepts T or T? on the left and a present T on the right. Infer T from context or either concrete operand, including the right operand for none, an empty list or an empty object. A bare none needs context. Capture a once. Evaluate b once only if a is absent or its payload is empty Text, list or object, including JSON equivalents. Return the selected value unchanged, even when b itself is empty. Infer producer facts before adding any check. Use a proven producer predicate or typed emptiness test. An opaque value needs a verified classifier or prior conversion. Native presence alone is insufficient.

For an optional field of optional type, or an open read of an optional payload, a plain lookup would collapse two absence states. Reject that read unless a required key or an exact presence proof removes one state. JSON null needs no second absence tag. A union can use empty only if all members support it. On JSON, empty requires a known string, array or object. A computed key must be Text. A list position must be Number. A literal key means a decoded literal or a const bound directly to one.

| Input in an optional slot | present | empty after unwrapping | ?? uses right |
|---|---|---|---|
| none | false | invalid | yes |
| empty Text, [] or {} | true | true | yes |
| single space or [""] | true | false | no |
| 0, false or JSON null | true | invalid | no |

Replace an empty answer.

~~~one
const nickname = ""
show(nickname ?? "Guest")
~~~

Preserve a supplied blank.

~~~one
const fields = splitText("solo", separator: ",")
const second = fields[2]
show(present(second) ? second : "Missing")
~~~

## Expressions, control and exit

Follow EBNF precedence. Subscripts and arithmetic associate left, prefix, ?? and ?: right. At most one comparison per level. Conditions, !, && and || require Bool. Use the producer’s typed Bool, never native presence of a number. Skip the RHS of false && or true ||. ?: uses the same flow refinements as if and runs only the selected arm with a common result type.

For known operands, == and != compare matching Number, Text, Bool, Date or the same enum. Order only Number and Date. If an operand is opaque AnyContent or JSON, let Shortcuts perform the comparison with the other scalar, including a typed reference. Choose the native comparison slot from the known operand. Apply the required type on the subject attachment without adding a separate action. Comparing an entire Split result with text differs from comparing its first item. Collections and Void are not scalar operands. A flat chain of && or || over existing references and scalar literals can use one native predicate table. Never evaluate an effectful right operand eagerly. Text equality, contains(value, text: part), beginsWith(value, text: part) and endsWith(value, text: part) use one documented native text policy per target across all producers, including case, normalization and locale. Never fold using a different comparator. No identity or security guarantee. Keys, enum wire strings and identifiers retain exact comparisons. Refuse an unverified key lookup. between(value, low: a, high: b) is inclusive with ordered numeric or date bounds. isToday(date) uses the local day at evaluation. Preserve differing imported flags and boundaries exactly.

- if chooses the first true branch, else optional. Only a whole initializer or plain assignment RHS may take a control result. A value if requires else. Every normally completing path in a result ends in one lexical yield. Nested statement branches may forward that yield, statement loops cannot. No implicit final expressions, stray yields, compound control updates or statements after unconditional exits.
- repeat i for n samples a nonnegative integral target count once, binds 1 through n, and runs zero times at zero. for value, index in xs snapshots once and binds item then optional index in order. Binders are fresh and immutable. _ discards. No while, break or continue. Value loops collect one yield per completed iteration, preserving shape even at zero or one.
- menu evaluates a Text prompt once. Each nonempty arm begins with item, a unique nonempty static string and a colon. One selected arm runs in a fresh scope. No fallthrough. Cancel cancels the workflow including a result menu, never manufactures a value. A menu with no arms fails.
- output(x) and stop() are workflow-only terminal statements, respectively with a present value or without. Falling off returns nothing. Ignore ordinary call statement results. Never use Void in expressions. Suppress implicit output when needed and count barriers. A return in a function exits only that function, including from loops, or the target must reject the lowering.

~~~one
const labels = for name, i in ["Ada", "Bo"] {
    yield "{i}. {name}"
}
show(labels[2] ?? "Missing")
~~~

## Calls, functions and modules

The intrinsics present, empty, require, count on a list, number on text, getText and getDictionary each take one positional value. Use the catalog for native overloads that do not overlap these signatures. Reserved output and stop are statements only. A call never inherits the preceding action’s result. Match every argument to a slot before evaluating any. An optional primary means a slot with a declared omission policy or default, independent of its value type.

Put the thing acted on first. Label destinations with `to`, sources with `from` and other options by their role. For actions without an input, the primary is the main setting if there is one. See [examples](EXAMPLES.md).

A call has at most one primary slot, normally supplied first and positionally. A catalog action also accepts its primary label first. Omit only if optional. All other slots take unique labels in written evaluation order. No later positional arguments, alias duplicates, argument gaps or nil sentinels. Only qty and color have multiple positional slots. Pass variadics as one list. Catalog entries define dependencies, literal slots, exact defaults and omission. Resolve .member with a known enum type. Never silently pick one list element.

Write `saveFile(content, to: path)`, `matchText(text, pattern: pattern)`, `sendMessage(message, to: contact)`, `appendNote(text, to: note)` and `adjustDate(date, add: 1, unit: .days)`. Subtraction uses `subtract`. The quantity form `add: qty(1, "day")` supplies both magnitude and unit. Do not combine operations. Omitting the save destination selects the native prompt variant. `findNotes("Diary")` selects notes by exact name. `createNote(text)` defaults to plain text.

Action names are ordinary identifiers. Write the camelCase form of a familiar title, such as `getWhatsOnScreen()` or `getContentsOfURL(url)`. The One view resolves unambiguous compatibility names and registered synonyms without warnings. Formatting uses canonical names and labels, such as `quickLook` for `quicklook`, `copyToClipboard` for `setClipboard` and `selectFile(selectMultiple: true)` for `selectFiles(multiple: true)`. Structured control entries require blocks. Compare spellings exactly. Two spellings of a slot still count as duplicate arguments.

If the shared primary changed, an explicit new primary label can disambiguate an older positional call. Formatting `matchText(pattern, text: subject)` must keep the pattern expression first and label it. Explicitly labeled forms can preserve this order. The formatter normalizes resolved catalog spellings without moving argument expressions. Use `schema.NewOneCatalog(schema.DefaultRegistry()).Lookup(name)` to inspect canonical slots and synonyms. A call diagnostic suggests a complete canonical call when a target is known. Related names are suggestions only. Never substitute an unrelated action.

For `selectFile`, `selectFolder`, `selectPhotos` and `selectContact`, the item types are File, Folder, Image and Contact respectively. With a statically known `selectMultiple: true` the result is a List of that item type. False or omission selects one item. A dynamic switch provides no proof of multiplicity. Apple verification is pending for zero, one and several selections and cancellation.

Omitting the destination in `saveFile(content)` prompts at run time. Supply `to` for a named path. QR foreground and background take native Color values.

Require verified signatures for splitText → List<Text>, matchText → list of matches, getLastItem → element for proven nonempty lists and optional otherwise, and getDictionary as above. show accepts present displayable values directly. Reject bare print in favor of an explicit physical printing action. Respect privacy and effects. No implicit model routing.

Functions are top-level, monomorphic and statically resolved. First parameter primary. Types required for parameters, result omitted for Void. Defaults are side-effect-free constant literals, enum members, containers or constructors, checked at declaration. T? alone does not permit omission. An explicit none never takes a default. Parameters are immutable. Reject capture, recursion after linking, overloading and indirect invocation. Require compatible return on all normal paths for non-Void. Bare return and fallthrough only for Void. No top-level return.

do needs a registered operation with a block signature specifying binder types and count, schedule, cardinality, effects, exit and result. Bind in order before in or omit the binder clause for zero inputs. Evaluate arguments once. Require yield on every normal value path and forbid it on effect paths. No crossing exits. Keep verified cache, pagination and instrumentation contracts. Never emit diagnostic operations in release. No textual includes or macros in new source. Preserve old expansions hygienically at their execution point during conversion.

Import relative .cherri paths with explicit aliases. Resolve canonical paths once within the workspace or pinned dependency roots, including after symlinks. Reject cycles, duplicate aliases, missing files, undeclared dependencies and edition mismatches. No runtime initialization. Only exports cross modules. Qualify calls and types by alias. User enum members have distinct constant string wire values, never implicit string conversions. Resolve installed apps and toolkits from pinned metadata.

~~~one
function greet(name: Text? = none) -> Text {
    return "Hello, {name ?? "Guest"}"
}
show(greet())
~~~

## Headers, setup and activation

Omit the entire header for the default name. Header, setup and descriptor maps receive their field types from the schema, including empty bindings. Setup accepts only prompt and default, each at most once. Trigger occurrences are separate from ordinary fields. Quick actions are activated solely by quickActions. Reject a broad quickactions entry in from.

A header name must be a nonempty constant string. Without a header use the file stem. Fields are order-independent, unique and constant. Trigger entries repeat in source order. Unknown fields or unavailable choices fail. Use target defaults from the pinned profile for omitted metadata, with no implicitly enabled activation, questions or quick-action surfaces.

| Field | Contract |
|---|---|
| icon | A map with glyph and color, each an exact catalog name or valid unsigned native integer |
| inputs, outputs | Ordered lists of distinct catalog content class names, checked against uses and explicit workflow exits |
| from | List of distinct supported launch surfaces. Quick actions require quickActions instead of a broad surface |
| quickActions | Nonempty subset of ["finder", "services"], preserving exactly those surfaces |
| noInput | Exactly one of askFor(.text) with an allowed content class, stopWith("message"), or clipboard(). Header constructors only |
| nativeClientVersion | Exact validated client string for a compatible target, never a numeric platform version |

Encode complete noInput parameters. ShortcutInput is optional AnyContent unless the contract guarantees a narrower producer. Ask(prompt) samples one Text prompt per occurrence with result inferred from slot or annotation. Setup requires a constant Text prompt and optional compatible constant default. Bind exactly once directly to a compatible action slot in source and graph. No interpolation, reuse, indirect passing or inlining duplication. Verify key, type and action index after optimization. The current import codec supports Text only. For a clock trigger use `trigger timeOfDay(event: .time, time: "21:00")`. Battery triggers accept `event: .below` and `event: .above` for the corresponding threshold comparisons.

Triggers take named constants only. Check family, selectors, dependencies, ranges, authorization prerequisites and scope. Preserve supplied UUIDs, generate a stable unique ID per other occurrence in provenance. Reject duplicates. Named 20 encodes 20. Never reinterpret an old 19.99 without evidence. Test installation and firing separately.

~~~one
shortcut "Charging" {
    trigger charging(event: .connect)
}
showNotification("Charging")
~~~

## Action definitions and exact import

Each binding descriptor is a constant map with exactly two entries, key and codec, both strings resolved against the shared schema. Wire maps accept only exact plist constants, nested wire arrays or maps, native.plist and verified references. In native.action only, a typed argument may also fill a known expression-capable slot. Interpret a reference by binding identity, never by display name.

Action definitions extend the same compilation schema before use. Require a constant descriptor with identifier (full string) and bindings (one exact key and registered codec per parameter). Optional fields are primary (otherwise all labeled), fixed (wire constants), platforms, minimum and maximum inclusive version strings, and intent (pinned identity). Reject unknown fields, collisions, unsupported defaults and unconsumed values. Materialize defaults, except none omits an omittable wire slot. Explicit none is permitted only for a slot defined to encode absence by omission. Validate app identity, return, intent, effects and toggle behavior against shared metadata, never by assertion alone.

~~~one
action note() -> Text {
    "identifier": "is.workflow.actions.gettext",
    "bindings": {},
    "fixed": {"WFTextActionText": "ok"}
}
show(note())
~~~

Exact escapes keep opaque payloads and provenance separate from ordinary maps.

- native.action("full.id", parameters: wireMap) preserves one action. Validate keys, dependencies, codecs and typed slots. Omit unsupplied parameters. No none or null plist values. An opaque action result has type AnyContent. An unknown identifier yields a check warning and an unverified simulator step. Never infer safety for unknown effects or identities.
- native.plist("base64") decodes one typed binary plist with the existing exact codec. Preserve integer versus real, date, data, strings, arrays, maps and Booleans. Reject malformed, duplicate, truncated, trailing or unsupported data and references. native.ref(name) links a resolved dominating producer in a supported slot. Preserve transformations, kind, UUIDs and ranges or keep the region opaque.
- native.workflow("base64") alone in a file preserves a typed unsigned workflow. Check resource limits, structure and reference graph. Bind hybrid regions to a versioned sidecar with raw fields, UUIDs, header and source hashes. Reject stale or conflicting edits. Require recursive typed equality of the entire unchanged tree including order and identities. Verify readable region inputs, outputs and effects. Enlarge opaque regions until equality holds or fail.
- An unknown but structurally valid import can be archived and re-exported exactly. Simulated placeholders do not verify device behavior. Never use a native escape to suppress an authored error.
- `append(value, to: items)` adds to a mutable AnyContent binding. An imported `var items: AnyContent? = none` declares a native variable without producing an action. This lets a branch assign it or an earlier statement read its empty value. `const saved = items` captures the current value. `getVariable(value)` makes an explicit native read when a statement must pass a value to the next action.
- Imported code retains native attachment coercion, repeat count handling, item selection, presence tests and unreachable rows. A direct attachment in an imported action slot uses that slot’s native conversion. This does not remove bounds checks from ordinary One subscripts. In imported code `output()` preserves the native empty output row, including the preceding implicit result.
- In an imported workflow a magic output may be read after its branch. It retains its producer identity and may be empty when that branch did not execute. A value if without an else has the native empty path. Loop binders stay local. Ordinary files retain their lexical scope and exhaustive yield requirements.
- Imported menu titles may include native text attachments. In an imported file `Device["OS"]` reads the OS property of the native Device Details variable. Clipboard and CurrentDate also retain their native identities. Preserve both the display title and attributed token structure, including mixed literal and interpolated items. Imported dates can retain the original native date string. Preserve an unchanged absolute Date predicate even if it used duration codes 1000 or 1001. New and edited absolute tests use 0 for before and 2 for after with WFDate, 1003 with both date bounds for between, or 1002 without bounds for today. Warn on native comparisons with known engine stops, including an untyped key used as a Boolean. A false answer alone does not imply a stop. `calculateExpression(text)` retains a Shortcuts calculation whose input is a formula string.
- Generated self-call dispatchers may project to functions when the compiler can reconstruct their guards, arguments, outputs and invocation boundaries. Keep the dispatcher convention in the identity sidecar. Reject a changed or missing producer and verify the complete generated tree.
- Readable verification has a closed list of one permitted difference. In a workflow with no other root fields, a final pair of consecutive Nothing actions with no parameters, identities or extra fields may become a single Nothing. Neither can have a named reader or an indexed question. Both sequences produce no content, and neither has any effects. Never remove a lone barrier. `--exact` and `--fidelity=lossless` disable this rule. Report identical or enumerate the differences. Require strict typed tree and graph equality after this step.
- `import FILE --edition=one` projects the verified native plan through the conversion writer. Rebuild before writing and compare the complete typed tree and strict graph. A leading `// cherri-import-v1 DIGEST` comment binds the source to a sibling `cherri-import-DIGEST.plist` by SHA-256. Keep ordinary arguments and exact parameter values in source. The sidecar records the source hash, header, action identities, wire representation and unknown envelope fields. Reject missing sidecars, ambiguous insertions and conflicting metadata. The lossless option uses a standalone archive.

## Failure, size and proof obligations

Use a fixed position’s own row facts for a literal list. Across alternatives or a dynamic selection, retain only guarantees common to every possible producer, recursively through fields and rows. Preserve row boundaries at every depth. A known JSON text, list or object shape supports both empty and ?? without display conversion. An unused empty collection literal on the left of ?? needs no storage. Preserve effects and evaluate a fallback only when selected.

Current native boundaries require a diagnostic for JSON null, opaque emptiness without a proved shape, optional lists where presence cannot be distinguished from emptiness and nested list transport that would expose internal row wrappers. Project a typed row before passing it across such a boundary.

Scan, parse, resolve, type-check, check control flow and schema, lower, verify serialized graph, then publish atomically. Errors carry stable codes, smallest original spans, related producers and verified fixes when available. Recovery may collect diagnostics and partial trees. Any error bars formatting, analysis of recovered statements as valid code and emission. No panic, implicit retry, dropped operations, guessed defaults or partial artifact. Preserve source maps through imports, specialization, inlining and checks.

Check invalid literals on reachable paths. Use proof, verified native behavior or a targeted guard before unsafe use. Otherwise diagnose the missing capability. Separate runtime failure, cancellation, absence and unverified simulator results. Never infer intent from successful compilation.

Compare complete action arrays per equivalent workload, counting dispatch, barriers, guards and both arms. Match effects, typed output, questions, cancellation, branches and metadata first. Exclude defective baselines with a reason and replace them with verified equivalents. Keep the original per-case ceiling. An unavoidable excess blocks that release comparison. Never average or remove checks to pass.
