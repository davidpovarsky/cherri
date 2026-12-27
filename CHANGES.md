# Changes

## 2026-12-27 — Join engine controls, import diagnostics and One lowering

- Import used the compiler's conservative conversion policy to warn about
  saved Ifs. Use the simulator's measured subject and loop rules instead.
  Preserve native rows and warn at engine stops, including aliases, mixed
  assignments, appended keys, dictionary subjects and untyped Boolean keys.
  Keep valid result comparisons quiet and protective casts on new code.
- Preserve both Legacy validation fixes. Reads after #declare may be empty
  and must remain warnings. Keep the index diagnostics and raw read checks.
- One used duration codes for absolute dates. Emit 0 and 2 with WFDate.
  Preserve saved 1001 and 1000 predicates individually through unrelated
  edits, including predicate tables. Retype a changed comparison only.
- A dynamic Bool in a JSON field now uses the native Boolean substitution.
  Allow that field in a literal jsonRequest body too. Keep headers literal
  and preserve false separately from numeric zero and quoted zero. One rejects
  a Date list where an array field would lose its type. Keep direct indexing
  and the older languages working. The guide, recipes, spec and skill explain
  the boundary and the explicit formatting alternative.
- Keep Match Text and item selection for A10, E10 and W05. Omit the count
  guard only for the proven first match of [0-9]+ in a literal with an ASCII
  digit. A dynamic subject, another pattern or later index still needs it.

## 2026-12-27 — Join readable imports with typed If comparisons

- The repair checker and import binder had competing program state. Keep
  checked repairs, recursive dispatch and native warnings together.
- Typing every If during lowering changed saved comparisons. Skipping
  every imported If also skipped edited operands. Compare each One clause
  after restoring its producer identities and scalar encodings. Keep the
  original form on a match and type edited tests through the shared pass.
  Preserve untouched siblings, raw fields and presence checks.
- Shortcut Input stopped on an untyped Text comparison on macOS 27.3.1.
  Type its consuming edge in new code. Warn on untyped imports, including
  unary Boolean tests, without claiming the measured Text result controls
  also stopped. Report preserved If warnings once on import, outside V2
  candidate retries. Keep conservative compiler casts separate from simulation.
- Upstream hook in `shortcutgen.go` must call the shared finalizer after
  debug events, the point where Legacy has the complete action stream.
  After a sync verify native imports with macro-shaped names, integer
  carriers, generated pagination guards and both backend error paths.

## 2026-12-27 — Readable One workflows and review integration

- Merge the parameter-aware debugger selection with deterministic variant
  order. Keep editor validation, imported diagnostics and exact-row warnings
  active together.
- Unknown content was rejected in comparisons and text. Use native comparison
  and interpolation, preserving checks for incompatible known operands. Lower
  safe flat predicates and branch values directly. Keep effectful tests lazy.
- Imported actions previously exposed compiler names, control markers and
  variable plumbing. Recover control expressions, native variable lifetimes,
  and compiler-generated self calls in the conversion writer. Preserve
  implicit input, loop binders, argument roles, typed slot encodings and UUIDs.
  A recovered function must recompile to the same dispatcher and call payloads.
  Keep trailing barriers outside dispatch guards and terminal outputs inside
  their original arms. A predicate failure must stay local to its own block.
- Date tokens, mixed attributed menu titles and property-specific calendar
  and reminder slots could force an entire block into exact rows. Retain the
  wire form in the sidecar and let the ordinary setter verify the field.
  Compare the full typed workflow again before accepting any such projection.
- Keep imported Device properties and historical menu title styles editable.
  A calendar duration consumed as a setter value needs the complete encoded
  quantity. Ordinary quantity parameters still receive the argument pair.
  Preserve singleton predicate tables, typed self-call argument containers,
  caller input and the original dispatch key order without storing their data.
  Use the envelope producer to distinguish parameters from user fields named
  arg_0. Retain mixed literal arrays, legacy inline Ask arguments and list
  wrappers at self-call boundaries. Preserve flat presence tables in else-if.
- Upstream connection in `import.go` only. The shared import request and
  result must carry the strict flag and verified differences to and from
  the One adapter. After an upstream merge check both One verification
  summaries, the V2 default and untouched Legacy and lossless routing.
- Accept an empty imported workflow. Report the verification level and keep
  --exact strict. Only an anonymous duplicate terminal Nothing in a bare
  actions array may be elided. Keep all metadata, import questions and any
  observable terminal output. Legacy, V2 and lossless stay unchanged.

## 2026-12-27 — Direct One import

- The import CLI could only target the compatibility editions. Route explicit
  `--edition=one` through the conversion writer with typed rows and verified
  variant hints. Keep the V2 default, canonical argument roles, safe adjacent
  inlining and original control boundaries.
- Opaque actions could not participate in ordinary One code. Check nested wire
  values and producer links, preserve typed plist values and warn for unknown
  actions. Their results are AnyContent and the simulator labels device
  placeholders unverified. Keep known-slot checks for handwritten code.
- Imported identifiers, absent parameter maps, variable names, unknown fields
  and headers need a stable owner. Bind a versioned sibling plist by digest.
  Restore identities, per-link label presence and real-valued number slots
  after lowering. Reject conflicting edits and require
  both typed equality and the strict graph check before publishing source.
  Keep action operands editable and never copy the input file into provenance.
- Imported constants, branches and the end of a workflow must retain their
  native steps. Scope preservation to imported programs and guard exact rows
  against numeric comparison rewrites. Keep standalone One optimizations.

## 2026-12-27 — Import fidelity and declared reads

- Lossless source duplicated the original encoding. Keep one typed tree
  across XML, binary and JSON, without retaining layout or object order.
- Legacy declared reads can produce an empty value. Warn even at top level
  and retain the existing V2 rules for uninitialized typed bindings.
- Verify opaque V2 fallback spelling, payload and full typed tree in A17.

## 2026-12-27 — Readable import

- Identical files could produce different simulated device result types.
  Choose the first typed variant in the same deterministic order as the
  debugger name. Keep sampled values and the action registry unchanged.
- Semantic V2 wrote intermediate Legacy output before checking it. Keep
  that pass in memory and publish only verified source. Detect directives,
  constants and single quotes as tokens, leaving literal text untouched.
  Preserve input constraints on text previews and Unicode, duplicate
  and reserved output names.
- Treat a bare Set destination as a write when choosing a V2 declaration.
  Preserve native clears that seed later reads or appends. An uninitialized
  declaration cannot replace their runtime value.
  Keep transforms with unknown fields on their exact native reference to
  prevent an edit from rebinding an opaque payload to a different producer.
- Keep discarded calculations and single-token numeric comparisons
  editable. Restore numeric wrappers only when the full predicate matches.
  Keep absent parameters explicit next to an identical empty call so
  removing its neighbor cannot silently create a parameter dictionary.
  Preserve the distinction between an explicit self descriptor, a bare
  self call and an unrelated target with the same name.
- An imported header could receive an edit meant for the first action.
  Exclude it from action indices and allow bounded replacement of an
  existing unambiguous catalog text field in a native literal map.
  Keep unsupported fields, opaque rows and unrelated source unchanged.

## 2026-12-26 · Readable Shortcut import

V2 imports could compile after turning references into text or dropping
control flow. Check migrated source against the original workflow and use
verified V2 expressions where the two dialects serialize differently.
Preserve native one-based loop references, output bindings, typed container
references, variable wrappers and the distinction between absent and empty
parameters on Nothing and Stop. Keep sparse text previews editable without
wrapping them in a native header. Preserve opaque actions and unmatched fields.

Recompiling a saved native comparison could add a numeric coercion when
the variable name looked macro-generated. Respect exact imported rows in
both backends while retaining conversion for newly generated comparisons.
Restore the integer representation of a V2 comparison only when the
complete predicate matches the imported hash, including range bounds.
If a lookup comparison gains a coercion, retry the operand as a native
reference and verify the entire branch before falling back to raw actions.
Keep the dual-dialect verifier and lossless round trips intact.

An unavailable action could terminate the importing process during V2
verification. Treat backend diagnostics as candidate failures so the
original action survives and surrounding source remains editable.
## 2026-12-27 — One recipe diagnostics, discovery and debug traces

- The checker guessed missing values or dropped arguments, and the editor
  parsed those examples as edits. Pass a checked source range and spelling
  separately. Preserve nested calls, argument order, requested transformations
  and scale. List alternatives on ambiguity. Keep examples out of edits.
- Explain setup blocks, share inputs, unknown fallback shapes and clock fields
  at their source. Preserve the original runtime and absence rules.
- Search the One view by title, alias, label, description or everyday words
  with `docs --edition=one --search`. Use its ranked signatures in unknown-call
  messages. Keep exact docs lookups independent of the search index.
- Debug steps and effects retain source spellings and sample keys, including
  both save variants. Show the first 64 visits in order alongside the compact
  summary. Record a directly tested missing key in its step. Keep warnings for
  unhandled reads. Never serialize source names into the Shortcut.

## 2026-12-27 — Measured Shortcuts simulation and replay

- Simulator predictions disagreed with macOS 27.3.1 on missing and invalid
  inputs, dictionary decoding, array transport, numbers, dates, match types
  and bare Output attachments. Follow the measured producer and parameter
  forms. Keep typed single-token output, cardinality, static checks, precision
  warnings and localized behavior visible. Preserve direct key access errors
  separately from zero-item explicit decodes.
- A blank final Output hid successful JSON reports. Compare the Get Text
  steps, explicit output and stop positions with scripts/apple-check and
  synthetic inputs. Keep inputs independent of recorded replies, preserve
  the runner sandbox and avoid imports or calls to saved workflows.
## 2026-12-27 — Check the typed dispatcher and keep source anchors

- Function navigation lost its anchor when the finalizer typed dispatcher
  inputs. Predict those bytes with the same conversion when capturing the
  prefix. Keep map identity, order, source range and full byte checks.
- Require Text on the standard library's function-name lookup, including a
  negative control deleting the conversion. Keep singleton fallback Lists
  typed as Lists in the V2 defect test.

## 2026-12-27 — Keep empty display values and nested self calls

- A declared display value can be blank. Warn on the native Show Result
  Text field. Preserve the link without a synthetic write, all other raw
  reads, explicit workflow output checks and send or delete protections.
  Upstream parser.go has to defer raw dictionary checks until the identifier
  is resolved. Recheck these paths after any argument collector update.
- The upstream decompile.go import hook also distinguishes nested self calls
  with omitted WFInput from flat self flags. Recheck the official shortcuts
  fixture after upstream updates. Keep runSelf(nil) distinct from runSelf().
- Record the self and Books import rules in docs/fork-action-provenance.json.

## 2026-12-27 — Bind QA to the joined declarations and graph checks

- Six effective declaration hashes described the pre-review adapter. Pin
  the optional output and index, finder enums, media speed, Notes and
  Weather results. Preserve all original source hashes and mutation tests.
- The native fixtures still pinned pre-comparison graph oracles. Update the
  typed-default oracle digest and add a distinct supplement profile for
  typed dispatcher comparisons and installed-name reporting. Keep previous
  profiles, full source cases, strict receipts and rejection of relabeling.

## 2026-12-27 — Preserve literal output and historical Books imports

- The comparison fixture's literal FAIL token became an identifier. Pass
  attachment-free text arguments through ordinary string quoting. Keep
  attached tokens intact. Include the new iPad fixture's safeguard and
  reject future omissions in the kit test.
- Older native Books targets without mode fell back to rawAction. Match
  the historical single argument on a local definition. Check the original
  document losslessly and require exactly the documented specific mode
  addition on semantic recompile. Keep authored mode checks unchanged.
- Upstream decompile.go owns the two unavoidable hooks before required
  parameter checks and argument rendering. After upstream updates recheck
  typed Books imports, token quoting and the entire iPad fixture round trip.

## 2026-12-27 — Distinguish V2 optional payloads from loop lists

- Debug interpreted the internal array wrapping one Number, Bool or Date
  as an authored list. Retain the source shape in marked V2 carriers. Keep
  the native field intact, preserve real singleton lists and assert the
  exact list and element type for single-iteration Repeat Results.

## 2026-12-27 — Check numeric conversions in the lazy Boolean fixture

- The S01/F01 graph oracle rejected typed If Result comparisons. Require
  exactly one Number conversion for results and their variable aliases,
  leave Number seeds uncast and reject a mutation removing the conversion.

## 2026-12-27 — Preserve merge reports across compiler diagnostics

- The merge command mixed source warnings into JSON and could exit on a
  missing delete target before identifying the failed input. Route source
  diagnostics to stderr during CLI loading and recover compiler errors at
  the loader boundary. Keep the deletion refusal, the warning on explicit
  nil and one complete report on stdout. Check both Legacy and V2 in child
  processes, including their status codes.

## 2026-12-27 — Exercise pagination through the shared If finalizer

- The frozen pagination expectations predated typed text comparisons.
  Derive the thirteen nextURL text conversions from the dictionary lookup
  and the guards in paginate_macro.go. Preserve every earlier digest and
  require byte equality for both new graphs without rewriting actual output.
- The exact-native pagination test called the removed numeric-only pass,
  blocking root vet and test builds after the comparison merge. Invoke the
  production finalizer and require success. Keep the single Number conversion
  on macro guards, untouched authored inputs and both pinned graphs.

## 2026-12-27 — Keep accepted inputs and check typed native fields

- Required-input checks had turned older explicit nils into errors. Warn
  and leave those fields unset, including the original Books target and
  3.0 repeat count. Preserve missing-argument errors, send and delete
  safeguards and the original fields of conflicting text video presets.
  Diagnose unusable compile-time inputs and empty 3.0 contact calls before
  an unchecked string conversion or slice access can panic. Keep parser-only
  loop tracking out of the historical 3.0 contact detail representation.
- Exercise valid Books modes, Library filters, dynamic alarm limits and
  Custom speeds in catalog checks. Keep invalid combinations covered.
  Compile optional migration evidence through embedded error recovery.
- Check separate Number outputs for zero and false in lists, numeric
  dictionary references, whole containers and the native Ones Place alias.
  Keep historical fixture authorities, source programs and event inventories.
- Remove unreachable comparator code. Build the experimental plist bridge
  on js/wasm with the supported byte-copy API, preserving native Date handling.

## 2026-12-27 — Join the repaired base with One

- Overlapping repairs applied two Skill fixture pins and confused historical
  inputs with live files. Use the checked component manifest once, require
  live provenance paths and keep the Git-backed evidence checks. Preserve
  the 722 recorded identities, the 966 reviewed catalog entries, both
  pagination graph digests and the parser coverage boundaries. Bind new
  native exports to the shared analyzer and warning sources without
  relabelling earlier profiles or relaxing their graph checks.
## 2026-12-27 — Tested One recipes and authoring skill

- The guide left common goals, share-sheet inputs and setup wiring to inference.
  Add a goal index, 100 complete workflows, a shared library and an agent skill.
  Track only their source directories under the existing Cherri ignore rule.
- Keep the recipe and skill checks on the release compiler and plist simulator.
  Preserve real import paths, expected results, effect inputs, cancellation,
  trigger identifiers and setup slots. Mocks cannot establish device behavior.

## 2026-12-27 — One collection proofs, source slots and simulation

- Nested joins kept the first row’s length and keys. Intersect facts through
  elements and fields, forget mutable proofs and project a fixed position’s
  own row. Preserve each list boundary when boxing rows. Guard unknown reads
  and diagnose known invalid positions even in a fallback. A pure, single-use
  empty literal needs no storage before ??, but keep effects and final Nothing.
- Classic conversion confused positional slots and setter modes. Bind the
  loaded 3.0 order before projecting the One primary. Preserve travel start,
  avoidance flags and three-argument removal. Keep explicit Set distinct.
  Keep Dropbox’s direct-path picker flag when projecting a fixed parameter
  into an optional slot. Refuse options with no corresponding target parameter.
- Preserve linked dictionary field codecs and V2 Boolean literal text. Keep
  numeric Bool transport unchanged. Classic fallthrough now warns about a
  possible change to the caller’s result without adding an implicit return.
  Preserve blank missing reads in converted code without inserting exits or
  relaxing optional checks for authored One.
- Debug used cardinality for output shape and guessed variants by name.
  Carry list provenance through forwarding, including zero and one item.
  Match fixed parameters in stable order for both action names and types.
  Preserve legacy camelCase mock targets for native short identifiers and
  the empty implicit Split Text result. Allow cancellation scenarios on
  native file, folder, photo and contact pickers.
- Refine those picker results for constant multi-select in the One view
  only. Share proved JSON shapes between empty and ??. Pass native QR
  color dictionaries through their declared slots. Keep unknown shapes
  unproven and require constant color channels in range.
- Document the save prompt without losing named-path validation. Check call
  repairs in context, suppress failing advice and give a valid clock trigger.
  Keep editor and CLI diagnostics aligned. Update the spec and tested guide.
## 2026-12-27 — Give If a typed comparison input

- **Observed on one iPad.** Action 25 compared the untyped Get Dictionary Value output `ok` with 1 (`WFCondition` 4, `WFNumberValue` 1). The editor showed an empty comparison value and the run stopped asking for a value for each parameter. It never reached action 27 (`toolCount > 0`).
- **Observed in Apple’s macOS 27.3.1 engine.** Untyped dictionary reads and list items stopped on the tested comparisons (is, is not, contains, begins with, greater than, between and date after). Both presence tests worked. `WFStringContentItem` and `WFNumberContentItem` fixed the tested Text and Number comparisons. Get Text compared with a number silently returned No for `"1" == 1`. Warn about this mismatch.
- **Inferred coverage.** Apply the matching Text or Number coercion to the consuming reference, including Choose from List, Repeat Item, Run Shortcut, aliases and the exact Text helper’s If Result. Extend Text handling to does not contain and ends with. These extensions and the iPad fixes still need verification. Keep case sensitivity, evaluation order, presence tests and typed inputs intact.
- Warn and preserve untyped Date comparisons and unary Boolean tests. The Mac Date test stopped, but the operand format and result remain unverified. Unary Boolean failures are unproven. Preserve native imports and conversions byte-for-byte at the comparison and warn about risks. The simulator stops at unsafe untyped Text and Number comparisons, missing bounds and missing required text operands.
- Legacy wraps Text function returns in Get Text. V2 converts Run Shortcut on the If reference. When normalizing a function call, keep the Get Text conversion on that edge so a missing V2 coercion remains detectable. Preserve the strict comparator and the function-body mutation checks.
- Pass simulator warnings as data to the diagnostic formatter so vet accepts the package and percent signs remain literal.

## 2026-12-27 — Say when the file name differs from the shortcut name

- Shortcuts names an imported shortcut after its file, because the workflow format has no name field. A build could silently write a file under another name than the source declares, and calls by the declared name then failed on the device. Print a note on stderr with both names and the right file name after compiling in every edition, and after `sign` with `--source-file`. Keep output paths, exit codes and stdout unchanged. Never drop the note for the default path, which follows the source file.

## 2026-12-27 — Review shortcut merging and shared input

- A forged self-call could skip the menu or insertion guard even for a child with no arguments. Require exact per-module approval for self-call dispatch, warn on approval and stop unapproved menu entries on shared input. Preserve ordinary runs without input and the main shortcut’s input contract.
- Warn by input and action number for untyped Text comparisons as well as numeric and Boolean operands. Apple’s macOS engine stopped on untyped text comparisons. Preserve the original If, leave presence tests and typed Text comparisons silent, and keep generated guards limited to presence and text.
- Refuse duplicate JSON and XML fields before decoding can lose actions, invalid text tokens, null app metadata and broken menu or Else branches. Bound CLI input size and preserve opaque app fields, local identities, setup questions and results.

## 2026-12-27 — Insert and compare shortcuts

- Direct insertion can lose setup defaults, capture caller state and replace the main result. Add ordered start, end and exact Comment placement with an optional input guard. Preserve both question sets, Stop scope and the original result.
- Missing source entries could go unnoticed. Reconcile every action, question, trigger and header against the decoded merge, and refuse incomplete output. Compare aligned actions through the shared strict comparator so ID renames stay harmless while rewired references, moves and duplicates remain visible.

## 2026-12-27 — Join unsigned shortcuts

- Combining workflows by concatenation captured variables, broke references and let a child stop its caller. Add `cherri merge menu|embed` and an in-memory linker with check-only and privacy reports. Preserve native fields, app descriptors, setup defaults and result types. Keep unsafe calls fail-closed and covered by simulator comparisons.

## 2026-12-27 — Join One authoring, editor and conversion

- Spaced display titles competed with identifiers and operators. Remove title
  syntax. Recover a camelCase spelling in diagnostics and fixes for invalid
  source. Preserve registered identifier aliases and apostrophe-free titles.
  Report missing output values. Accept a semicolon between menu items only
  and explain both separators if one is missing.
- Docs, completion, hover and conversion still exposed old catalog slots.
  Use the One projection for display and emission. Keep source spans, shared
  wire slots and evaluation order, including when the primary changes.
  Project literal date operations with quantities onto One operation labels.
  Match catalog macros by stable ID because enumeration returns copies.
  Preserve cache callbacks and release debug directives in conversion.
  Preserve checked entry points for formatting and editor diagnostics.
  Reuse the immutable default One view across binds, including editor changes.
  Keep NewOneCatalog available for an independent projection.
- Conversion kept redundant trailing Nothing and required guarded reads.
  Use the One fallthrough barrier, exact keys of constant JSON dictionaries
  and locally proved immutable positions. Keep checks for unknown inputs.
- Earlier comparison could erase actual actions yet reject a client change.
  Compare the One graph after client and empty header normalization only.
  Keep graph differences visible even if paired simulation matches.
  Compare repeated effects before deduplication and report incomplete paths
  conservatively. Make placeholder type selection reproducible. Keep exact
  archives strict and ordinary debug execution independent of comparison.

## 2026-12-27 — One editor services and authoring guide

- The editor always parsed V2. Select One explicitly or by manifest, share
  check diagnostics with the CLI-hosted LSP and use the One tree and binding
  facts for typed suggestions, navigation, symbol edits, fixes and formatting.
  Preserve original UTF-16 ranges and scope across edits. Completion must
  never invoke the backend or run actions. Keep unmarked clients on V2.
- One lacked a concise authoring guide and action lookup. Compile and simulate
  the guide examples and share catalog signatures with docs, hover and help.
  Keep positional arguments, omission, enum spelling and result types aligned.
## 2026-12-27 — Verified conversion to One

- Classic and V2 authors lacked a checked path to readable One. Add
  `cherri convert FILE`, a classic migration adapter and one syntax writer
  using shared signatures. Keep modern zero-based counters distinct from
  native positions, preserve lazy fallback and keep file properties separate
  from dictionary reads.
- Build both sides unsigned and report graph differences, including producer,
  metadata and setup changes. Preserve strict native scalar types and explicit
  trigger identities. Keep archival export opt-in with typed round-trip and
  a private source bundle that survives re-export. Scope inferred file and
  position facts to their own branches. Never overwrite an existing path or publish a
  partial candidate on failure.
## 2026-12-27 — One call spelling, flow and native results

- Shared parameter order put patterns and destinations before the content.
  Derive a One view of the registry with primary slots, labels, aliases and
  canonical formatting. Preserve source evaluation order, native parameter
  identity, registry fingerprints and the other editions’ output. Give call
  fixes using the resolved signature. Accept battery threshold event labels.
- Folded else-if results could vanish and constant ternaries emitted both
  paths. Forward selected values once and retain the fallthrough barrier.
  Keep numeric condition parameter maps stable for debugger origins.
- Joining branches restored stale presence. Intersect reaching proofs, track
  callback writes and distinguish a supplied empty list from absence with a
  proof or a mutable presence bit. Infer fallback context from either side
  and retain known payload shapes.
- Nested projections leaked row carriers and computed positions bypassed the
  exact integer bound. Decode rows and guard folded and dynamic positions.
  Refuse lossy transport, opaque emptiness and JSON null explicitly. Preserve
  the existing numeric Bool transport pending Apple verification.

## 2026-12-27 — V2 loop context and Legacy migration

- Making Output optional caused V2 to reject list-valued loops alongside
  explicit output calls. Match the updated catalog descriptor while still
  requiring a bound argument in this context. Keep omitted calls and direct
  access to private loop storage outside the plan.
- Migration could concatenate two text references where Legacy performed
  arithmetic, including recursive Fibonacci results. Preserve the native
  Math action and both inputs for these additions. Keep authored V2 text
  concatenation and Legacy compound assignments unchanged.

## 2026-12-27 — Second review of the original Cherri 3.0 compiler

- Adding an index could turn later arithmetic into concatenation. Capture
  the numeric loop binding at each use before names are restored. Preserve
  numeric addition across nested loops and text after reassignment.
- Import could turn literal braces into Clipboard access or unquoted code.
  Quote text even without attachments and escape literal spans separately.
  Keep real references at their UTF-16 offsets. Append the target as an
  attachment so a decoded suffix keeps all its backslashes.
- Compound guards hid invalid reads. Evaluate known comparisons with the
  actual All or Any operator. Reject a proven bad read on a known path
  while preserving cancellation branches and uncertain predicates.
- Typed functions could reject an unconditional exit in a nonempty list.
  Capture literal cardinality before lowering the loop. Empty and dynamic
  lists still need a fallback. Test the invoked branch and its return links.
- Both compilers rejected original calls after the Apple 27 corrections.
  Keep the upstream sharing and shortcuts fixtures unchanged. Translate a
  single Messages query to Library plus a displayName or body predicate
  through the shared filter builder. Preserve explicit Library and sort
  options. Keep Search Shortcuts folders and Calendar dates omittable.
- Preserve a missing Run Self input, default list index and intentional
  empty output in the catalog. A typed function still needs a value.
  Keep zero indices, nil repeat counts and missing send, payment or delete
  inputs invalid. Tests cover the original and explicit parameter shapes.
## 2026-12-27 — One compilation and simulation

- One previously stopped after parsing. Link local exports, resolve the shared
  registry and check types, presence, positions and exits before lowering into
  the canonical backend. Preserve the original tree, evaluation order, mutable
  snapshots, one-based list bounds and empty or singleton results.
- Reuse the shared measurement, cache and page traversal contracts. Preserve
  scalar cache hit and bypass behavior, bounded requests, callback effects
  and entry call-site locations for imported functions.
- Route One check, unsigned build and debug through the same graph validation.
  Keep setup slots, launch surfaces, UUIDs and debugger lines tied to the
  emitted actions. Reject unsupported forms without falling back to another
  edition. Leave existing language defaults and plist serialization intact.
- Make Ask and Menu cancellation reproducible through the simulator's optional
  cancelAt scenario field. Cancellation must stop later effects and fallback.
  Preserve explicit output and suppress implicit results on One fallthrough.

## 2026-12-27 — Review of the original Cherri 3.0 fixes

- A first assignment could make a later text sum use Math. Track numeric
  assignments and list elements across branches, appends and loop iterations.
  Keep text concatenation for mixed paths and respect explicit conversions.
- A generated empty return broke function dispatch after required argument
  validation changed. Check reachable native exits in parsed bodies, including
  aliases and repeats, and keep one empty dispatch fallback. Ignore calls and
  braces in comments and quoted text. Preserve required inputs elsewhere.
- An expired iterator could hide a loop result or a new declaration. Restore
  outer bindings, then bind the end action and retain its UUID through reads.
- A numeric dictionary attachment became quoted text on import. Recover a
  lone numeric reference and its coercion. Keep quoted fields as text.
- The PDF round trip lost its stored text mode and panicked on a missing
  optional Boolean before a page setting. Read both stored modes, apply
  plain text to an omitted mode, and preserve the following page setting.
- Validate grouped divisors and one-based list positions before expression
  lowering. Check native single and range reads, including aliases. Preserve
  guarded sentinel reads and dynamic lengths after mutation.
- Quoted appends could become references and escaped braces could disappear.
  Use the same interpolation spans in validation and output, and preserve
  literal braces and UTF-16 attachment offsets.
- Keep target precision in version checks, map function bodies back to their
  original lines, point to operands and distinguish integer overflow.
- Restore the upstream nil fixture byte for byte as an expected rejection.
  Test the required path, nil count and zero-trip control separately. Keep
  regression assertions on field types, keys, values, UUIDs and positions.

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
## 2026-12-27 — Reproducible Linux Go tests

- The plist decoder test returned at the first excluded format, dropping
  supported formats according to map order. Continue to the next format
  so every eligible document and cross-format comparison runs.
- The suite shared package files, contacted GitHub and lost SIGINT through
  the test event collector. Run isolated batches with `scripts/test-all`,
  private homes and local Git package fixtures. Preserve the real clone,
  trust, removal, signal, rollback, race and tagged compiler checks.
- Read offloaded inputs from the exact historical Git trees. Keep byte,
  graph and tamper checks, including pagination’s five numeric comparisons.
  Recognize the Go 1.27 parser entry counter by its exact source position.
- Bind catalog, action, source adapter, Swift routing, workflow and export
  checks to their reviewed changes. Keep historical profiles intact. Test
  source installs against the matching schema in disposable fixtures only.
  Keep release pins and signed-build gates independent.
- Use Python 3 when available and report missing Swift or Apple tools
  explicitly. Keep unsigned, portable and strict CI paths active. Use
  a single calendar event for title access and explicit yields for
  branch values so the original parity and ordering checks still run.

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

## 2026-12-27 — V2 review corrections

- Required functions could be rejected even when every reachable path
  returned. Use known conditions, nonempty loop inputs and resolved Output
  actions for that check. Keep unknown and empty paths conservative.
- Analysis shadowed ordinary names with native repeat globals and counted
  only one of the selector's two loops. Share native loop frames and name
  resolution with lowering. Keep lexical declarations first, generated
  pagination frames private and native indices one-based.
- Coalescing could rebuild a container inside an optional result, infer
  Unknown from an impossible arm, or drop and reread a global without a
  producer ID. Capture the read once, carry the selected typed value through
  the join and keep the fallback lazy. Preserve singleton lists of empty
  text, numeric zero and false, and test dictionaries by their keys.
- Folded branch expressions could return a previous action. Materialize the
  final computed value and diagnose missing results. Keep native last-action
  branches, explicit yields and effect-only scoped blocks working.
- Text addition read a variable after the right operand changed it. Capture
  the earlier read before a conflicting write, including interpolation and
  compound updates. Preserve pure joins, list append and numeric addition.
- Fixed text fields trusted arbitrary sibling declarations and non-text
  codecs. Validate field contracts against the base registry, point errors at
  the field and preserve optional parameters on format. Keep explicit native
  payloads available. Reject non-text noInput literals and retain native names.
- Native list positions missed constant arithmetic and negated aliases.
  Resolve immutable facts in their original scope. Keep dynamic reads and
  zero-based subscripts independent of the one-based action check.
- The debugger could round a numeric field or arithmetic result silently.
  Apply the safe-integer warning there too. Do not rewrite stored digits or
  treat simulated precision as evidence of Apple's runtime behavior.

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
## 2026-12-27 — V2 review of the merged fixes

- Required functions treated any Output as a successful return and ignored
  Stop. Check the resolved WFOutput against the declared result on reachable
  paths, including branches and loops that might run. Preserve valid aliases,
  ordinary returns and the fallthrough error for unknown guards.
- Implicit value arms rejected dead paths and final producers. Share immutable
  Boolean and numeric comparison proofs with function completion. Keep final
  assignments and bindings, compare the actual emitted output UUID to avoid
  rereading a direct producer, materialize an aliased result when needed and
  preserve explicit yield contracts. Never take a stale action as a result.
- Value loops missed folded tails, including loops inside branches. Follow
  the same result boundaries through repeat and for, emit the selected value
  and diagnose missing or Void producers. Keep explicit yield and statement
  loops independent.
- Optional joins and function envelopes could stringify an already captured
  number, Boolean or date. Preserve the original native item through a list
  field with independent presence. Keep zero, false, Boolean defaults and
  absent values distinct. Check the exact payload and each predicate's
  producer UUID independently.
- Deferred mutable reads observed later writes in interpolation, arithmetic,
  comparisons and compound updates. Capture conflicting operands in source
  order and leave ordinary list append and pure expressions unchanged.
- Fixed numeric strings were rejected wholesale. Validate finite decimal
  values against the numeric field contract, preserve the wire spelling and
  keep unrelated token fields and invalid numbers closed.
## 2026-12-27 — Legacy references, controls and literal validation

- Legacy could print a Unicode reference as braces or swap a coercion and
  a key lookup. Share the identifier grammar and retain the written order.
  Preserve UTF-16 attachment offsets, unbound Unicode text and raw strings.
- Prevent producerless constants even before trailing comments. Reject
  digit-leading bindings and require writes on paths reaching authored
  reads of declared variables. Preserve mutable nil resets, native writes
  and imported variable links.
- Boolean helpers on number-backed Boolean literals lacked their comparison
  operand. Match explicit comparisons to true and keep native Boolean
  predicates intact. Check parsed function branches for a promised output
  so an implicit empty result cannot satisfy a typed call.
- Treat omitted and nil raw parameters alike. Diagnose unsupported dynamic
  maps, literal zero divisors, provably invalid one-based list positions and
  duplicate decoded keys before emission. Preserve exact raw envelopes,
  numeric kinds, guarded division and list mutations.

## 2026-12-27 — Third review of Legacy, V2 and Cherri 3.0

- Flow checks could reject programs that return a valid value. Keep the
  diagnostic and location as a warning when an exit, branch result,
  declaration read, position or divisor depends on control flow or an
  alias. Preserve direct top-level faults, structural errors and One's
  independent rules. Keep included-file locations on 3.0 warnings.
- Legacy now preserves Unicode braces before a name is bound, checks
  declaration reads in decoded collections, follows immutable Boolean
  aliases and recognizes grouped zero divisors. Preserve quoted literals,
  native predicates and nonzero expressions. Resolve exits by native ID.
- Raw parameters could replay an obsolete map. Use the current literal,
  clone it before normalization and project known keys from runtime
  replacements with a warning. Preserve exact native envelopes.
- V2 now materializes projected implicit results and captures prior reads
  across raw variable writes. Check statically named native exits and
  decisive Boolean operands. Keep Math for products that can format as
  negative zero. Preserve direct producers and evaluation order.
- Cherri 3.0 no longer assumes a mutable list retains its initial length.
  Preserve native writes and loop arithmetic. Keep Messages predicates
  through import, including explicit filters. All three compilers bind
  query questions to a Text action linked to the predicate so the Library
  selector remains intact.

## 2026-12-27 — Preserve explicit finder predicates

- The 3.0 compiler deleted WFCompoundType from serialized filters to undo
  a field injected during import. Pass raw tables through unchanged and
  express a separate finder mode with the existing compound and predicates
  arguments. Preserve both placements for explicit Message and Conversation
  filters and keep generated tables free of an extra nested field.
- Check both modes through compilation, import and recompilation in Legacy,
  V2 and 3.0. Keep the original query shorthand and operator round trips.

## 2026-12-27

- R23 still pinned the editor before the D03 migration path moved. Record the independent technical review at 5ea3303a, with exactly three selector substitutions. Keep the original baseline, both path snapshots, all method identities and the separate native execution requirement.
- The iOS workflow installed Go 1.24 and the external simulator launcher forced it, blocking the Go 1.27.0 guest. Use Go 1.27.0 in both workflow jobs and verify the launcher's selected toolchain before bootstrap. Check each setup step against the guest module.
- The presentation control expected a main-only trigger after eea0dc21 added the native integration branch. Assert both exact branches in order and retain the dispatch, permissions and evidence checks.
- Documentation generation rejected the compiler's SSH URL and trailing slash. Accept the exact HTTPS, scp-style and SSH origins with optional .git and one optional trailing slash. Preserve rejection of unrelated hosts, repositories and malformed suffixes.
- Simulator retries collided with previous native dependencies and result directories. The external driver now prepares a fresh detached worktree and a new output directory per run. Require a clean checkout at the requested revision and leave prior results and unrelated files intact.
- The iOS build stopped when the Skill's website pin described an older compiler. Bundle the three local V2 pages and generate actions and triggers from the app commit. Keep source links and receipts bound to that commit, reject dirty inputs and stale output, and replay the compiler generation at formal intake. Preserve explicit migration search and the separate Skill and publication checks.
- The scoped CurrentDate comparison accepted blank control-flow groups and malformed producer UUIDs, because the shared comparator treats any consistent identity as a rename. Require well-formed nonzero identities on both sides before comparing. Keep producer uniqueness and allow the actions of one group to share its ID.
- The joined editor and preview evidence inventories omitted six files from three existing icon sets. Bind their Contents.json and icon.svg paths in both Go and Python so all 108 icon files are checked. Preserve exact reader agreement and resource coverage.
- Shared Products cleanup could delete another build's files through name collisions or linked directories. Have Xcode build and test one new private .xctestproducts bundle per run. Install its app, preserve relative links, and recheck the index, runfile and parent identities through result collection. Never clean shared Products.
- The platform parser control could miss an inspector returning its own architecture. Cross-build a foreign Linux compiler and inspect it with the native migrator. Require the target architecture, OS, role, module, clean source and exact digest without executing the foreign file. Keep the parser order control independent.
- Refreshing live P10 evidence broke the frozen P15 macro comparison. Read the original execution record from Git at ed59e7d5 so later refreshes preserve the historical digest, all 722 identities and the current schema checks.
- General folding erased timer order, coercion and binding errors. Check the exact start and stop tokens and compare the ordered typed graph before folding. Accept only the reviewed private names, UUID labels, flag encoding and Date forwarding differences.
- E05 lacked the draft, identity and Undo members now used by the extracted workspace build. Mirror their Swift types and exercise controlled rejection and adoption. Keep the extracted methods intact, verify the expanded source inventory and require all 52 existing publication controls.
- The wrong-platform control edited a signed executable and macOS stopped it. Inject the architecture mismatch only into the inspected compiler JSON and trace the real parser field order. Preserve tool bytes, receipt checks, role and source validation, and refresh P10 digests and gate results for the changed root test.
- Legacy parity misread private debug variables and one forwarded CurrentDate snapshot as different results. The first comparison paired generated names and checked the Date forwarder, but general folding could hide an invalid timer. Keep the exact source and export role checks.
- The P10 execution report covered 722 entries and the parameter report covered 505. Both missed embedded declarations. Resolve their exact JSON lines, fingerprint both sources and regenerate the execution, parameter, ledger, mutation and gate summaries. Keep historical counts distinct and never infer Apple execution from compiler coverage.
- The Skill still required the older schema and rejected both compiler pairs. Bind the manifest to a clean Linux amd64 build (now 517e575b) and compare all six shipped capabilities with the current CLI. Preserve the separate pinned-compiler check, protocol default and historical docs pin.
- The synthetic propagation test could leave an extra callable in the canonical snapshot. Run its scenarios in a child process and check propagation followed by core parity in that order. Keep the exact ID comparison on all surfaces.
- SEM23 lost its Legacy actions when the reverse registry initialized on first use. Initialize the registry before loading the test catalog and verify SEM23 in a fresh process so the test stays independent of SEM22.
- A touched old runfile could pass and older SDK outputs could mask a fresh build. The original cleanup selected a shared scheme prefix, which could include another scheme's files. Keep exact selectors, language defaults, override checks and appearance restoration.
- Rechecking the runfile path, SHA-256, device, inode and ctime can detect replacements and restored writes. A leaf check alone missed parent directory substitutions. Snapshots cannot prove which bytes Xcode read if a swap leaves no observable change.
- The workspace test alias omitted the Swift file defining CherriNativeUICell. Include it in the alias and check the members used by the workspace tests so a renamed language or appearance helper fails the source check.
- Bridge tests left group duplication and nested parameter editing untested in the app. Add English duplication and Hebrew reopen and edit scenarios to CherriUITests. Create a fresh document, preserve exact source through Undo and Redo, and rebuild the native preview.
- The native runner left the simulator appearance changed and lacked exact control over runner overrides. Validate the booted device, language, selectors and build runfile, including the exact parameter reentry method. Restore and verify the previous appearance even after setup or test failure.
- XCTest summaries did not associate exports with individual cases. Index pinned screenshots and accessibility dumps by test, stage, device and configuration. Reject ambiguous or changed inputs and grant no visual or runtime acceptance.
- Lumen lacked an offline check for exact import and response choice. Require a synthetic Add Shortcut tap in Shortcuts and sheet dismissal. Simulate the unsigned upstream fixture so tool calls win, main text survives, and only nonempty fallback parts are joined.
- The URL setter README still called the follow-up pending. Link the public two-producer qualification and record its outcomes. Preserve the failed ARM64 batch, the historical checkpoint and outstanding device checks.
- F01 stored shorthand tiers and three local producers lacked original-result checks. Use canonical F01 levels, retain F01 and BRG25/27 reports with native tiers pending, and offer a seven-case dispatch that checks four parents, six children and eight records. Use setup-go v6 because v3 fails actionlint. Keep all 179 as the default and preserve failure logging.
- Thirteen Go commands embedded isolated build paths. Use -trimpath for schema extraction, propagation and drift checks so copies share cache entries while changed sources still regenerate the registry.
- Evernote and Trello tests could pass with damaged checkout files. Compare live receipts byte for byte with their archived originals, verify each member's size and SHA-256, and inspect the verified live output. Only the removed stdout and stderr streams may come from history.
- A compiler could set its own expected capabilities. Check all six CLI values against the current language, catalog, protocol, registry and codec contracts before preparing a component manifest. Update only its schema fingerprint and preserve the published release pin and protocol default.
- A28 accepted a stale fingerprint when a comment repeated the expected one. Require one canonical header at the start of the generated reference and retain the separate pinned compiler check.
- A broad timeout exception could pass the BRG33 budget test. Require three minutes for a prefix, reordered list, extra name and unrelated pair as well as a single test. Keep eight minutes for the full ordered selection and preserve other family budgets.
- Correct the pagination attribution below. The default graph exercises the original numeric conversion. Test the exact-native exception from 252d8d95 separately so compiler-owned guards keep their conversion and authored inputs stay intact.
- Build & Test missed pull requests and pushes outside main and agent branches. Cover pull requests and all branch pushes with read-only contents permission. Use setup-go v6 and full checkouts for the suite, including Nix and Official Compilers. Keep the original archived inputs reachable, the guard independent, and CI04 pinned to the reviewed workflow with both Inspector helpers and unchanged runner and verifier checks.

## 2026-12-26

- Initialize built-in flags before loading the canonical action catalog. A cold platform check must agree with the schema even when no Legacy parse has run.
- Read removed native samples, snapshots, provenance documents and acceptance receipts from the pre-offload Git tree. Keep original identities, digest checks and corruption tests without restoring evidence files.
- Apply the five Get Variable guard conversions from f612af7b to the pinned pagination expectation after checking its loop corrections. Both dialects must retain the exact graph and numeric comparison inputs.
- Resolve Python through the existing interpreter lookup. A Python 3 installation must work without a `python` alias.
- Separate temporary Skill component capabilities from the published compiler tuple. Verify release fingerprints against the pinned compiler and current docs against the current registry. Keep install, rollback, edit and offline rejection checks intact.
- Check the historical 722-action record and the full current catalog independently. Preserve macro isolation and every recorded identity as the catalog grows.
- Locate the Legacy parser coverage block by its AST coordinates across Go versions. Continue rejecting missing or ambiguous entry counts.
- Track the opt-in navigation and debugging sources under a new native supplement profile. Keep older profiles distinct and require all four new Swift bridge mode, access and navigation controls in the RP52 event inventory.
- When optional Swift is unavailable, assert that the editor validator fails exactly the two unsatisfied local tiers. Required Swift runs still need all five local records and cannot grant UI acceptance.
- Bind CI04 to the workflow that fingerprints both Inspector helpers. Reject the predecessor while keeping the same exact Go runner, verifier, job and report checks.
- Build CI identity fixtures with the installed Go toolchain so inherited toolchain selection cannot trigger a module lookup. Keep network access disabled and check real compiler and migrator identities.
- Give the combined BRG33 producer the existing eight-minute schema budget. The complete catalog plus 22 other checks exhausted three minutes even in isolation. Preserve every scenario and the shorter budget for individual checks.

## 2026-12-27 — Replay native If comparisons and report the actual stop

- The debugger treated case differences as unknown and negated a whole list.
  Compare NFC text case-sensitively per item, including negative predicates.
  Keep accents, Hebrew points and dotted I distinct on the measured en_US Mac.
- An invalid If disappeared from the trace. Record its position without a
  Boolean or a branch. A redundant number field does not rescue untyped Text.
  Document the producer controls in docs/apple-runtime/engine-facts.md.
  Keep legacy numeric equality on a decoded JSON key separate from modern
  comparisons. A legacy Text mismatch warns and continues. Untyped date operands can stop even when a Date cast runs.
- Track the active loop when comparing Repeat Item. A text List and a self
  call returning text worked without a cast, unlike a dictionary-derived
  item. Preserve the compilers' protective conversions and exact imports.
  The shared analysis in internal/shortcutdebug/numbertypes.go and its
  fork-owned copies in compat/cherri-2.4 and compat/cherri-3.0 must stay in
  sync. No original upstream source was changed.
- Integration removed the conversion entry point still exercised by the
  pagination guard test. Share the same pass with finalizeComparisons in
  numeric_conditions.go. Keep compiler-generated guards eligible for casts
  while preserving authored native conditions and matching import hashes.

## 2026-12-27 — Correct the comparison advice against Pack 3

- The earlier per-item negation predicted Yes for ["ab","cd"] lacking "a".
  Compare the collection as text, preserving NFC, case and marks. Distinguish
  a direct key with legacy numeric equality from modern If. A literal text
  loop item and a self-call returning "4" compared to Number 4 give No.
- In internal/shortcutdebug/numbertypes.go and the two fork-owned compat
  copies, classify Shortcut Input as ambiguous and allow measured Text
  comparisons on If and Repeat results, Base64, Get Variable and self-calls.
  Keep the numeric safeguards. The three numeric_conditions.go adapters
  type ambiguous generated Date and unary Boolean predicates instead of
  only warning. Preserve existing casts, presence, durations, native imports
  and the two-bound form. Keep the copies in sync after an upstream update.
- Absolute Date bounds use 0/2 and 1003, today uses 1002. The simulator
  warns on absolute dates with 1001/1000 and models the date-only token
  limitation separately. One lowering changes remain separate proposals.
- W30 returned zero items for an empty literal Output token. Preserve the
  distinct bare attachment and wrapped reference behavior. scripts/apple-check
  uses the numeric output type alongside the preview, checks child results,
  and replays the new synthetic fixtures under tools/shortcut-apple-run/probes.
  No original upstream files, action catalog or One lowering files changed.
