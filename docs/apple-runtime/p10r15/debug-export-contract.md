# Local debug export: current source and native boundary

## Current source overview — 2 December 2026

The implementation at compiler source
`176f396f50b5bea97d4dd102d5a3cc35a28ed187` supports more source contracts than
the initial Text-only subset retained below. **Native File acceptance is still
open.** This overview describes the implemented expansion and its limits; it
does not turn a source/model result or an isolated native probe into complete
export acceptance. The task remains
[1220544665232213](https://app.asana.com/1/1219597879016953/project/1219603572114432/task/1220544665232213).

### Public options and defaults

Both frontends use the same six-option implementation in
[`debug_export.go`](../../../debug_export.go) and the
[language schema](../../../internal/language/schema/debug_export.go).

| Option | Default | Implemented meaning |
| --- | --- | --- |
| `format` | `"json"` | Literal `"json"` or `"text"`; the fixed output name is `cherri-debug.json` or `cherri-debug.txt`. |
| `includeDates` | `false` | Opt in to checked creation-date metadata for each native item. It does not substitute the export time for a missing item date. |
| `includeTypes` | `true` | Include native type diagnostics and, where a checked source event exists, its analyzed source type. |
| `redactSensitive` | `true` | Keep payloads redacted. Explicit `false` enables the bounded native payload branches described below. |
| `includeLabels` | `false` | Opt in to checked source-label metadata; labels remain redacted while `redactSensitive` is `true`. |
| `redactKeys` | empty | An explicit literal list opts into structural Dictionary field filtering. Empty keys do not expand default disclosure. |

Format and Boolean options must be compile-time literals. `redactKeys` accepts
at most 64 nonempty literal Text keys, each at most 128 Unicode characters and
without control characters. The current source therefore accepts date and label
options; the historical `DEBUG_EXPORT_DATES_UNSUPPORTED` statement later in this
file describes the initial implementation only.

### Native payloads and selective disclosure

[`debug_export_payload.go`](../../../debug_export_payload.go) distinguishes the
following native payload observations when disclosure is explicitly enabled:

| Observation | Representation or limit |
| --- | --- |
| Text | `TEXT_PAYLOAD_ENCODED`, containing Base64-encoded UTF-8. |
| Native Number | `NATIVE_NUMBER_TEXT_ENCODED`, explicitly labeled `native-number-text`; this is not a locale-independent JSON number or proof of source Bool. |
| Date | `DATE_ISO8601_ENCODED`, labeled `iso8601-native-format`. Date payload support is separate from the `includeDates` creation-metadata option. |
| Dictionary | `DICTIONARY_FIELD_DIAGNOSTICS`, with diagnostic fields and `lossless: false`; it is not a general Dictionary round-trip serializer. |
| Nested Dictionary, multiple native values, or unsupported native type | An explicit unsupported status rather than a successful typed payload. |
| No native value for a Dictionary field | `ABSENT_NULL_OR_EMPTY_COLLECTION`; absence does not establish source `null`. |

Nonempty `redactKeys` adds the requested exact field names to the source-owned
credential, header, cookie, URL and query key set. Matching is anchored,
case-insensitive and applied to Dictionary keys. It is not a general secret
classifier. With full redaction still enabled, this opt-in permits only bounded
Dictionary diagnostics: top-level Text and other non-Dictionary payloads remain
redacted, and Text field content is redacted. Keys containing a dot produce
`UNSUPPORTED_KEY_PATH`, avoiding an inferred nested-field interpretation.

Base64 is encoding, not encryption. Explicit unredacted payloads or labels can
contain sensitive content. Default redaction remains the privacy boundary.

### Date, label and typed source-event evidence

[`debug_export_metadata.go`](../../../debug_export_metadata.go) checks native
cardinality and type before using an item's creation date. Missing, ambiguous or
unsupported dates remain explicit statuses. Labels are joined through checked
source ranges, with absent and redacted labels represented explicitly.

The compiler also implements a separate `sourceEvents` section through
[`debug_source_events.go`](../../../debug_source_events.go),
[`debug_source_provenance.go`](../../../debug_source_provenance.go), and
[`debug_export_source_events.go`](../../../debug_export_source_events.go).
Authored syntax cannot request a forged source-event sidecar. Events refer to
already-produced native rows through checked, contiguous append ranges; the
exporter validates integer bounds, range length and total coverage before
reporting `SOURCE_EVENT_RANGE_VERIFIED` and
`SOURCE_EVENT_COVERAGE_VERIFIED`.

This source contract supports analyzed scalar Bool, Text, Number and Date, and
flat homogeneous lists of those types. An empty `List<Unknown>` is accepted only
as an empty event. It does not reconstruct Bool or list boundaries by guessing
from native Number items or a flattened native stream. Unsupported layouts,
including unproved Optional presence, JsonNull/JsonValue, nested or heterogeneous
lists, and Dictionary source-event layouts, retain explicit unsupported or
invalid statuses. Bounded native Dictionary diagnostics described above remain
a separate facility.

Legacy mutable variables require particular care: the final parser environment
does not prove the value of an earlier log event. Current provenance checks use
the actual immutable producer or specifically supported compiler-owned producer
contract; they do not grant general Legacy mutable-value, Optional, nested-value
or null preservation. These are source implementation boundaries, not claims of
complete native acceptance across those types.

### Native File requirement remains unmet

The current export expansion still materializes the completed UTF-8 envelope
with Base64 Encode/Decode and Set Name. It emits no implicit save, share, upload,
network, clipboard, Stored Content or Run Shortcut action. Release stripping and
the existing diagnostic-result-use checks remain in effect.

A separate nine-action native coercion probe on 2 December used the retained
K69af compiler source. Direct `Text.file` conversion produced one
`WFStringContentItem`; naming it as JSON produced one
`WFDictionaryContentItem`. The exact 83 bytes, cardinality and requested name were
preserved, and all nine actions completed without an action error. Neither
result was the required `WFGenericFileContentItem`. This probe therefore **failed
the native File contract** and did not justify a production change. It did not
exercise iOS, signed import, the complete export workflow, or a replacement of
the registered 105-action native case.

The retained safe native outcome has SHA-256
`d9afd063d672575f8d4ff72a2f0560028d9748ed75ff73c5bc4db5fc9cadd579`;
its closed original-custody receipt has SHA-256
`60f9564bbbb94d631254a70e75641f63580ec071bc466b8014e51373d40abd8d`.
The task's [recorded native finding](https://app.asana.com/1/1219597879016953/project/1219603572114432/task/1220544665232213)
retains the failed result. Earlier failures below remain historical evidence and
are not restamped as current successful validation.

## Retained initial contract and historical observations

The remainder of this document is the original initial contract and evidence,
preserved verbatim. Its Text-only payload list, date-option rejection, lack of
selective filtering, and old action/configuration counts describe that earlier
scope. Use the current source overview above for implemented behavior; use the
dated entries below to understand the observations actually made at the time.

---


# Local debug export: bounded source implementation

Status: **PARTIAL SOURCE IMPLEMENTATION; NATIVE ACCEPTANCE OPEN**. Asana
[1220544665232213](https://app.asana.com/1/1219597879016953/project/1219603572114432/task/1220544665232213)
remains open. This implements a small, explicit part of the export contract.
It does not replace the separate QA callback helper, debugExportTrace.

## Supported source contract

Both frontends expand the same implementation into existing native actions:

- The authored API targets one named File, cherri-debug.json. The emitted
  materialization chain still needs independent native File-type acceptance.
- format:"text" returns cherri-debug.txt containing a human-readable header and
  one JSON record per native log item.
- Payloads are completely redacted by default. No token, header, URL query,
  filename, document content, or original payload bytes are exported implicitly.
- Explicit redactSensitive:false exports only a native Text item, represented
  as {"encoding":"base64-utf8","value":"..."}.
- All non-Text payloads report UNSUPPORTED_PAYLOAD_TYPE with payload:null.
  Number, Bool, null, Dictionary, List, Date, File and Image are not guessed or
  coerced into Text. Native log flattening can already affect item boundaries;
  this export does not claim to reconstruct original source-level collections.
- includeTypes:true (default) includes the native type label with the same
  explicit base64-utf8 encoding. The label may be localized. A Text payload
  branch compares its type with a separately created native Text witness.
- includeTypes:false omits type metadata. With default redaction this removes
  both the type lookup and base64 operation from each exported row.
- All options are compile-time literals. includeDates:true is rejected with
  DEBUG_EXPORT_DATES_UNSUPPORTED; labels and dates are recorded as not-collected.
  No unverified timestamp or entry association is fabricated.
- Output encodes the completed UTF-8 Text envelope with Base64 Encode, decodes
  those bytes, and applies Set Name. The native class of that result is not yet
  proved to be File. No Save File, provider destination, network, Share, clipboard,
  Stored Content or Run Shortcut action is emitted.
- The raw __cherri_debug_log references remain untouched. A diagnostic export
  does not rename or convert original objects. Existing six display modes are
  unchanged.
- Release removes debugExport just like other diagnostic macros. A source
  consumer of the removed File result is rejected by the existing
  RELEASE_DIAGNOSTIC_VALUE contract.

Start a debug session with debugClearLogs before logging and exporting.
Native behavior of the cleared empty buffer is an explicit pending acceptance
case; source/model checks alone do not establish that native cardinality.

V2 example:

~~~cherri
debugClearLogs()
text("Synthetic diagnostic text")
debugLog()
let artifact = debugExport()
quicklook(artifact)
~~~

The quicklook above is an explicit caller action. The macro itself never previews,
saves, shares, or uploads. An explicit unredacted Text export is:

~~~cherri
let artifact = debugExport(format: "json", redactSensitive: false)
~~~

Legacy uses the same positional contract:
debugExport("json", false, true, false) means JSON, no dates, include types,
and explicitly opted-in Text payloads.

## JSON representation and privacy

The envelope declares schemaVersion cherri.debug-export/1, run-local-native-items
scope, payloadPolicy, dates/labels status, and entries. Each entry has a status
and payload; nativeType is optional. Payload statuses are REDACTED,
TEXT_PAYLOAD_ENCODED, or UNSUPPORTED_PAYLOAD_TYPE. An unsupported payload is
never presented as successful typed serialization.

Base64 is an encoding, not encryption or redaction. The explicit opt-in exports
the complete Text value, including any secrets it contains. Default full
redaction avoids pretending that a limited pattern filter can identify every
sensitive value. This first subset does not offer selective field redaction.

Only Base64 Encode output with line breaks disabled is inserted inside a quoted
JSON field. User quotes, backslashes, line breaks, control characters, Hebrew,
combining marks, emoji and U+FFFC therefore do not require a guessed native JSON
serializer or a chain of per-character escaping actions. An independent JSON
parser and strict base64 decoder verify model results. The native Base64/UTF-8
behavior still needs the signed fixture.

There is no caller-supplied path or filename. The only filenames are
cherri-debug.json and cherri-debug.txt. The returned artifact stays under the
caller’s control; no persistence is promised.

## Evidence and reproducibility

Run:

~~~text
go test -count=1 -timeout=5m -run '^(TestP15DebugExport|TestDebugStdlibSixDisplayModes|TestDebugStdlibMustNotRewriteExistingProducerUUID|TestDebugStdlibLoggingDoesNotBreakLaterConsumer|TestP15DebugMacroPreservesFrontendResultIdentity|TestP15SignedFixtureExactProducerReferences)' -v .
python3 tools/p10r15/verify_debug_export.py
~~~

Use py -3 -X utf8 on Windows. The producer builds the actual checkout, records
source and compiler hashes plus schema/macro fingerprints, and refuses source
drift during its run. The report is debug-export-validation.json.

The producer independently checks:

- 16 actual CLI configurations across both dialects, both formats, redaction
  on/off and native type metadata on/off.
- Exact import/recompile equality of every native action graph.
- 80 bounded graph-model cases covering 0, 1, 1,000 and empty Text entries,
  control characters/Unicode, and a nine-category type matrix.
- Actual CLI failure/no-artifact behavior for invalid formats, paths, unproved
  dates and dynamic format, in Debug and Release for both dialects.
- Causal corruptions of default redaction, type witness, base64 line breaks,
  file encoding, filename and output UUID, followed by restored controls.
- Standalone synthetic native probes, with exact source-byte checks for
  Hebrew/emoji and exact lossless graph roundtrips.
- Independent bundled Apple metadata for Get Type, Base64 Encode/Decode
  and Set Name. This is macOS metadata evidence, not iPad execution proof.

The Go suite also compiles 0/1/1,000 logged items in both frontends and checks
constant export graph size, immutable original UUID references, returned action-output
identity, literal option failures, Release behavior and the canonical macro
descriptor. Existing six-mode and signed-fixture graph tests remain controls.

The bounded evaluator is explicitly a model of emitted actions, not an Apple
runtime emulator or a device substitute. Its assumptions are named in the
report. No report or status converts model success into native acceptance.

## Native acceptance still required

The standalone probes live under
tools/shortcuts-simulator-qa/fixtures/p15-export-probes/manifest.json. They are not
registered as replacements for existing signed fixtures. Each has its own
expected verdict, before/after QA trace and explicit source identity. The
existing harness must select one deliberately and enforce its normal
signature, fresh nonce, callback, source and trace checks.

The pending cases are empty-after-clearing a prior record, Unicode Text, 1,000 distinct ordered entries (every position checked),
default secret redaction, unsupported in-memory File with unchanged bytes,
and exact text-file bytes, in both dialects. Their inputs are synthetic and
local. Signing alone does not establish any of these outcomes.

Native acceptance must establish empty-list behavior, Text/UTF-8 bytes and
empty strings, Repeat/If result collection, one newly produced File, its
extension/content, and actual latency/memory on the target platform. The source
action budget is 10 actions for default export, 8 with types omitted, 17 for
opted-in Text with types, and 16 with types omitted. These are compiled graph
counts, not runtime timing measurements.

This first subset leaves structured Dictionary/List/Number/Bool/null/Date
serialization, File/Image metadata or binary opt-in, per-entry dates/labels,
selective redaction and physical iPad acceptance open. No external API or
catchable HTTP error mechanism is required for this local subset.

## Retained failed observations

The first Go format attempt failed because the editing transport had expanded
newline escapes inside Go string literals; it was corrected before the compiler
build and actual CLI checks. A producer run initially rejected the Legacy native
probe because actions/text was not loaded. The producer now uses the existing
--load-all-actions option for standalone native probes. Neither failure was
reported as native success or as a compiler regression.


A causal privacy test caught an initial default-parser error: an explicit nil
redaction flag was treated like false by a shared helper intended for
false-default flags. The added test failed before the correction. Export now
requires actual Boolean literals for every present flag; nil, strings, numbers
and variable attachments are rejected. The same test and the complete focused
suite pass after the correction. The source-drift guard also rejected a producer
whose input glob accidentally included its generated unsigned files. Source
fingerprinting now covers only actual inputs; native probes compile isolated
copies under dist with signing skipped. Neither failed run was accepted.


## File materialization repair, 19 November 2026

The prior model assumed Get File of Type could convert any Text envelope to the required bytes. The direct signed native control failed, so that assumption is removed from the local model and production path. Final File materialization now uses Base64 Encode/Decode after the existing payload policy and JSON/Text envelope construction. Default payload redaction remains in the row construction; the final encoding of the already-redacted envelope is not a payload opt-in.

Signed [run 44429796917](https://github.com/davidpovarsky/cherri/actions/runs/44429796917) at 0c286b6 verified reconstructed Name plus File Extension, exact Base64 bytes, Get Text, and type preservation relative to the same decoded value before renaming. Its type comparison did **not** establish an independent generic File class. The earlier Get Name-only full-name expectation was false on this runtime; [run 44401954515](https://github.com/davidpovarsky/cherri/actions/runs/44401954515) remains a retained failure. Export probes keep the independent one-byte decoded witness and do not change their expected File parity to match the production output.

The later causal [run 44466065158](https://github.com/davidpovarsky/cherri/actions/runs/44466065158) returned ENTRIES=2 after clearing and logging one Text, with an empty first payload. It also returned TYPE_FILE=N and TYPE_DICT=Y; the separate .file coercion retained exact bytes/name but returned COERCED_FILE=N. Those are failed semantic observations, not successful File materialization. The original Get File of Type control [run 44334287258](https://github.com/davidpovarsky/cherri/actions/runs/44334287258) also failed; its sanitized callback contains no finer causal error message.

The integrated zero-item clear repair at [6d9ff8ac](https://github.com/davidpovarsky/cherri/commit/6d9ff8ac) replaces the synthetic empty Text seed with Nothing followed by Set Variable with no input. An intentionally logged empty Text remains a real entry. The local source/CLI model and causal graph controls pass with this change; they do not establish Apple cardinality or repair the independent File boundary. Candidate b2961bbd dispatched unchanged empty and Unicode export acceptance probes in [run 44608118732](https://github.com/davidpovarsky/cherri/actions/runs/44608118732) and [run 44608124572](https://github.com/davidpovarsky/cherri/actions/runs/44608124572). Their real completed observations, not their dispatch or setup status, determine native acceptance.

These control results do not execute debugExport. The revised production macro still requires exact-source signed native export validation before any runtime success claim. The native action graph regression fails on the original source and the bounded local model now rejects the old unproved conversion rather than fabricating a File value.
