# Verification of the already-performed Inspector import

This is an explicit verification-only extension for one observed engineering fixture.
It does not replay the import or turn the original failed phase into a pass.

## Fixed evidence

The source is `qa-scroll-editor-next-4343abda-v2.cherri` (SHA256
`062e68132fe49fb844d1df1c6f88e3241e01ea33be76eecf0b6bc6af261d4321`).
The original compiler produced44 actions in unsigned bytes
`54462ecc8aa363f44cceab9b9b551c0f0746e5c98d9763c07eecd3bc74ad46d6`.
The original signed bytes remain `255a3d81912b522f02a8f19ecb96e7e57f3c335eec420cfd6d5ebfc0d73dd6b8`.

The second real import used the original60-second dispatcher, uniquely matched
the requested import sheet, and tapped Add. The unchanged observer then returned
`AMBIGUOUS_NAMED_LIBRARY_CELLS`: two accessibility representations under two
root windows, one hittable and one not. That phase remains FAILED.

A query-only diagnostic subsequently observed exactly one active SQLite record,
row1/action-row1, UUID`80DA67BE-35C1-4D9A-82F6-464483576039`. The native cached
action count was0; the copied native action blob decoded to44 actions and its
complete typed tree equalled the unsigned original. The raw native blob is
`9ceba1b41d6995fe1534a8a57f55b3c922d925dc286657c9f632b44b81c64456`;
the complete original diagnostic is
`de483d7f5b775ec2bdabf2417436bd9c203c96f5900ba9d99be61008c9a00405`.
The unchanged library observer's separate `LIBRARY_STORED_ACTIONS` failure is
also retained. A constructor witness must not erase this discrepancy.

## New witness boundary

The unmodified original probe from6506154 is retained byte-for-byte under
`provenance/original_workflow_action_model_probe.m`, SHA256
`fff603301fd59b176d6143741e1f74b64222379ac892e095bada75a0a19ef292`.
Its original `cherri-...` name guard does not admit this allocated`qa-...`
fixture. No alias is supplied and the original file is not changed.

`owned_stored_graph_witness.m` is a separately identified, narrower witness.
It accepts only the exact real fixture name, exact source/unsigned/native-blob/
record-proof bytes listed above, the observed one-record identity, and exactly44
actions. It preserves the original checked Objective-C selectors, nonmissing
native class checks, per-action native serialization checks, native workflow-file
and in-memory record constructors, and the one existing explicit Nothing empty
parameter representation rule. It neither opens a database nor imports,
exports, persists, performs a workflow, queries a provider, or changes permissions.

The new outer output schema is`cherri-owned-stored-graph-witness/1`.
The unchanged native-model payload remains nested under`nativeModel`.
It explicitly reports copied-graph constructor evidence; `observedAppleAX`,
`originalImportAccepted`, `workflowExecuted` and `databaseOpened` are false.
It cannot claim that any of the44 cards was observed in the Apple editor.

## Proposed verification-only phase contract

1. Revalidate original071 preparation, child239 failed import, exact60 dispatch,
   original sheet/Add evidence, before-library absence, original context,
   retained native record proof, and all unchanged409 QA sources/products.
2. Retain and independently validate the bounded new witness's actual source,
   build, executable, invocation, output, and all input hashes. Reject any
   unexpected native class, typed graph difference, count, identity, stale source
   or changed record. The native phase is NOT_RUN until coordinator admission.
3. A fresh query-only read must still find the same single active record and the
   exact original typed44-action graph. Cached metadata disagreement remains an
   explicit field; it is not replaced by a fabricated count.
4. Record a distinct verification-only result that links the old failures in
   place. It grants no original import PASS and no unique-current-AX selection
   claim. No Add, openurl, replacement, signing, compilation or QA rebuild is
   allowed in this phase.
5. Any later diagnostic invocation of the unchanged original test02 collector
   is separately admitted, nonce-bound and runtime-disabled. It must use exact
   existing harness071 products and the actual library identity. Save real
   screenshots, AX, parameters and scroll evidence; retain missing/ambiguous/
   mismatched observations and the collector's actual exit.
6. Run the unchanged Inspector only on those actual captured artifacts.
   The computed expected tree always remains COMPILED_PLIST_NOT_OBSERVED.
   Constructor acceptance alone never permits a full Inspector/product claim.

Status: source-only proposal; new witness build/native execution and diagnostic
capture are NOT_RUN. Existing parent/child failures and device ownership remain
unchanged. Only the exclusively owned0310 device may be used after fresh capacity
and lease admission.

## Focused verifier qualification

The original 44-action diagnostic is an input to 20 distinct Python tests, not
new Apple execution. The first cohort ran all 20 methods: 18 passed and two
methods failed because macOS temporary paths traversed /var, which the
unchanged no-symlink guard rejects. One failed method contained nine byte-pin
subcases. Only three test-fixture paths were resolved to their actual temporary
directory; no production code or assertion changed. A separate three-method
delta passed the two affected methods and the symlink test, whose original
ancestor-path rejection had not reached the intended leaf symlink. The accepted
union is 17 retained original methods plus these three methods, not a combined
20-method rerun. Both original logs, the three-line correction and all execution
sources are retained. All 422 source members and nine inputs were unchanged
during each cohort; all 409 original QA source files equal the original base.

The native witness remains NOT_BUILT / NOT_RUN at this source freeze. Its actual
process must use the exact device UUID, committed source, iOS 27 simulator SDK,
dedicated executable path and declared argument vector. An in-memory model
result cannot satisfy original import or Apple accessibility acceptance.

## Proposed build and observation phases

The proposed build is a single compile-only invocation on Mac2:

    /usr/bin/xcrun --sdk iphonesimulator clang
      -target arm64-apple-ios27.0-simulator
      -isysroot <actual iPhoneSimulator27.0.sdk> -fno-objc-arc -fblocks
      -fmodules-cache-path=<own evidence/native-witness-build01/ModuleCache.noindex>
      -framework Foundation <owned_stored_graph_witness.m>
      -o <own evidence/native-witness-build01/owned-stored-graph-witness>

It has a 60-second compiler cap, its own module cache, a 512 MiB disk allowance
and a 768 MiB working-memory allowance. Actual capacity and current owners must
be checked before admission. Build output is not native execution evidence.

A separately admitted invocation on Mac1 may use only the owned 03100A57 device:

    /usr/bin/xcrun simctl spawn 03100A57-3D45-4E53-BE26-2C66BD48E694
      <exact executable> <stored.plist> <unsigned.shortcut>
      qa-scroll-editor-next-4343abda-v2 <source.cherri> <diagnostic.json>

The original native budget is 12 seconds, within a 16-second process envelope.
A fresh query-only physical-record observation must then verify the same exact
row, UUID and typed graph; no Add, import URL, record write or workflow execution
is part of this proposed phase. Source review and a renewed device/resource
lease remain required before dispatch.

The original test02 has no unique-hittable alias selector. Its strict hosted
path requires exactly one matching accessibility cell, while the generic path
chooses the first match and may create a new shortcut when absent. A separate
owned capture entry point is therefore only a proposal at this freeze. It must
bind the verified physical record, require exactly one current hittable
exact-name cell, retain every alias and use Edit/More or context-menu Edit only.
The original 409 QA sources, hosted whitelist and both failed import results
remain unchanged. Reusing original private collector helpers would require an
explicitly new generated compilation unit consisting of original source bytes
followed by the owned extension, with its own build identity; it must never be
reported as the unchanged 071 harness.
