# Native24 UI cell preparation — Efrat / Tamar

**Status: source preparation only; Native acceptance NOT_RUN.**

This is an evidence branch for review of one bounded UI shard at a time. It is not an application source candidate, a test result, an admission, or a release gate. The application source remains [2eac59ff74d219ea8521c38f40ecbb01aa278bff](https://github.com/davidpovarsky/cherri/commit/2eac59ff74d219ea8521c38f40ecbb01aa278bff), the QA helper change in [draft PR86](https://github.com/davidpovarsky/cherri/pull/86), above product source 77390b7. Do not advance the application checkout to this evidence branch's head.

Efrat owns these QA preparation files. Tamar owns integration, independent visual review and release. Hadas owns all future device, BFT and Native execution. No build, Native test, simulator launch, GUI input, device creation, signing, upload, or Mac cleanup was performed for this delivery.

## What is preserved

The controller is a narrow derivative of the recovered Native24 controller, not a new runner framework. `original/` contains the byte-exact Native24 source and qualified process helper for review. `candidate/native24-cell-hooks.patch` is the complete controller difference. `prepare_candidate.py` reproduces the candidate and verifies which original functions remain identical.

| Original | SHA-256 |
|---|---|
| Native24 controller, 57,789 bytes | `135ec4444f1e5f7c1c3376a2b0b037e4f6c8af083d86f1ee7551d6982d58aab6` |
| Qualified owned-process helper, 15,769 bytes | `05a0a24dc6c22c5df4a18183d8573a7eb4b6c2301255126c1f20356c3dbba1f9` |
| Original Native24 configuration, reference only | `718a06db249805fe15bae5e307adb9f16caabb12fc813bf3636e6ac92b12eb23` |
| Unchanged release contract, reference only | `59ffafa126b4af99de46753ad29f044296c0dce5d0624ba263702dcf6cecd53d` |

Original Mac2 controller and helper location: `/Users/m1/builds/cherri-native-recovery-latest-mac2-870a6508/controls/`. The contract is in the adjacent `release-controls/release_contract.py`. The old configuration is retained remotely and is not supplied as a runnable configuration in this delivery. Its BFT products and original destination are not assumed to exist.

The source/Core/docs/607-input bindings, product manifests, original BFT receipt, raw runfile pin, custody, owner/readiness/warm-app receipts, paired-host resource review, process leases, physical/RSS sampling, timeouts, input-drift checks, exact testcase cardinality and device/process closure remain in the original controller. No XCTest method, assertion, fixture, Undo/source comparison or product file is changed here. The 355-test inventory and 23 global required selectors are unchanged.

## Small controller extension

Only three original functions change: `run`, `verified_original_runfile`, and `native`. All other original function bodies are byte-identical. Top-level changes select a new private configuration and peer filename, pin the small helper, and replace the old fixed 24-case/89E destination clause with an exact reviewed single-cell clause. The old clause was specific to the recovered unit shard; it is not an admission for UI work.

The derivative requires an exact frozen application source, exact selected testcase list, exact device UUID and type, one shard ID, and the original resource and time bounds. It requires the peer to bind the same cell, final BFT receipt and raw runfile hash, plus a current UI/device coordination reference. It does not generate a peer admission. `sys.dont_write_bytecode` prevents import caches from adding untracked files to the owned control namespace.

The configuration hash is deliberately `REVIEW_REQUIRED_CELL_CONFIGURATION_SHA256`. There is no executable configuration in this delivery. Replacing that marker requires a concrete final-source configuration and Tamar's review; a placeholder is never an acceptance receipt.

### Raw xctestrun and test-runner environment

The chosen route keeps the BFT `.xctestrun` file at its original path and hash. It does not produce a derived plist or a diagnostic copy. The original `xctestrunOriginalSHA256`, `xctestrunUnchanged`, `xctestrunModified=false`, and raw-file identity checks remain unchanged.

Apple's installed `xcodebuild(1)` documents that environment names beginning with `TEST_RUNNER_` are passed to test runners after removing that prefix. `PRIMARY_EVIDENCE.json` records the exact installed manual path, read metadata, byte count and hash, plus official Apple documentation URLs. No actual test-runner environment delivery has been observed in this task.

Only the actual owned `xcodebuild test-without-building` process receives these two additions:

- `TEST_RUNNER_CHERRI_UI_LANGUAGE`: `he` or `en`.
- `TEST_RUNNER_CHERRI_UI_APPEARANCE`: `light` or `dark`.

The original environment is copied without changing existing values. Ambient `TEST_RUNNER_*`, cell overrides and the old diagnostic flag are rejected. Conflicting keys anywhere in the raw plist are rejected without modifying it. Other observer and resource subprocesses retain their original environment.

Eleven existing general helpers in PR86 honor these two stripped values. The three fixed Hebrew cases are excluded from the configurable whitelist, including for English cells. The seven CrossScope recovery families already choose app language through their existing English/Hebrew suffix. Their language selection and assertions are unchanged. Their appearance is set and observed at the owned simulator level so the seven families do not require a Swift source change.

### Owned appearance and finite bounds

The helper uses the original `run()` and qualified05a0 process ownership for `xcrun simctl ui <exact-owned-UDID> appearance`. It reads the current appearance, sets the requested appearance, reads it back before tests, reads it again after tests, then restores the actually observed prior appearance and verifies restoration. The six calls each have a five-second bound and consume the original whole budget. No global GUI input or other destination is addressed.

| Bound | Preserved value |
|---|---:|
| Individual testcase | 180 seconds |
| xcodebuild aggregate | 600 seconds |
| Whole Native phase | 1,200 seconds |
| Whole-budget final reserve | 110 seconds |
| Cleanup reserve | 8 seconds |
| Owned physical-memory ceiling | 4 GiB |
| Client RSS backstop | 2 GiB |
| Incremental disk ceiling | 2 GiB |

The original shutdown attempt remains in `finally`, even when appearance restoration raises. Restoration failure prevents a successful controller result. No timeout is widened to accommodate the added observations; insufficient remaining time is a failed shard, with original closure still required. No automatic eight-cell loop or automatic retry is provided. Resource and GUI coordination with other live projects remains required before each shard.

## Evidence is derived from observations

Requested cell values are stored separately from observed data. The helper reads actual `device.plist` bytes, saves the original snapshot, and requires observed ID/type to match the admitted tuple. **The real `UDID` and `deviceType` plist fields have not yet been qualified against a live owned device snapshot.** The original creator was reviewed and only checked name/state/runtime. Missing or different fields fail closed. The synthetic controls establish code behavior only and do not establish the real plist schema.

Appearance observations retain original stdout hashes and original process timestamps. They are system-setting observations, not proof that editor pixels or every testcase used that appearance. The original XCTest property getter in the configurable helpers provides another observation when those tests run; root must still inspect the actual editor.

Original CrossScope `recoveryObserve` already attaches exact source JSON, app accessibility text and an app screenshot. Original source/UTF-16 assertions, native gestures, Undo/Redo and save/reopen behavior remain the test oracle. The helper's language variable or an English/Hebrew method name alone is not an observed language receipt. In particular, `recoveryHistory` does not itself assert a localized history label.

The export index hashes only original exported summary/tests files and an attachment manifest if one actually exists. No UI attachment manifest schema was available for inspection; no case-binding fields are guessed. `caseBinding`, actual language, environment receipt, editor screenshots, root review and cell acceptance remain null. The controller's final simulator screenshot can show SpringBoard after teardown and cannot automatically satisfy editor screenshot requirements.

For real acceptance, bind the original xcresult case ID and attachments to the observed localized workspace/menu AX label, actual editor PNG, source/gesture assertions and environment observations. Tamar must open the editor images and review the seven visual checks. The 59ff contract still requires all seven suffix-specific families in each of eight device/language/appearance cells, 16 scenario references, unique cross-cell run/screenshot references and the independent 23-selector global gate. A successful process receipt alone is not matrix or release acceptance.

`CELL_PLAN.json` lists those original selectors and the planning matrix. It contains no admitted device ID, environment receipt, runtime result or accepted screenshot. Supplemental helper candidates are not automatically scheduled in all eight cells. A bounded subset must be selected for each independently admitted shard; several shards may be needed to satisfy one cell without widening 600/1200.

## Verification performed

- Python AST parsing of the candidate and helper.
- Exact original SHA checks and byte comparison of unchanged original functions.
- Exact preservation of the raw-runfile and whole-budget/reserve statements.
- Every allowlisted method exists in the frozen Swift source: 11 configurable methods plus 14 suffix methods; seven family names match 59ff exactly.
- Thirty-two synthetic local code controls: valid scope, immutable two-key environment, rejection of invalid scope/selector/limits/environment conflicts, raw-plist read-only validation, supplied-byte device observation, missing-schema rejection, scoped finite appearance calls, restoration from observed prior state, and null acceptance fields.

The synthetic callbacks record argv and return synthetic values. They launch zero external processes and never import or execute the Native controller. The sample device values are explicitly synthetic. `CONTROL_RESULTS.json` and `STATIC_REVIEW.json` label their scope. No Swift compilation, XCTest run, runtime manifest qualification or actual device-schema qualification is claimed.

## Required next steps for Hadas and Tamar

1. Finish the independently coordinated final-source BFT and original owned-device readiness/warm-app path. The original 89E device was reported missing; no device is created by this delivery. iPhone device type/runtime remain unknown and held.
2. Read the first actual owned `device.plist` snapshot and validate the observed field names/type against this candidate. If they differ, hold the shard and review a narrow observation change; do not substitute requested values.
3. Bind a new private configuration to final source2eac, fresh BFT/product/runfile receipts, exact device/name/type/runtime and all original receipt/closure/source guards. Use the original `pending24Selectors` configuration field to carry the exact selected list, equal to `uiCell.selectedTests`; its historical field name does not impose 24 cases. Use a unique shard evidence directory and peer file.
4. Obtain fresh paired-host capacity and producer growth/GUI ownership coordination under the original gates. Tamar reviews the exact configuration hash and peer; Hadas alone receives execution admission for one shard. No eight-cell blanket admission exists.
5. Only then stage the reviewed derivative, helper, qualified05a0 and configuration under the owned base's `controls/`. The original invocation shape is `/usr/bin/python3 -B <owned-base>/controls/native24_ui_cell_555c9cb6.py test`. This document is not permission to invoke it.
6. After that actual shard, preserve raw xcresult, process/closure records and original exports. Review the observed UI export schema once, bind cases/AX/PNG, and retain all missing or failed observations honestly. Tamar completes root visual review and applies unchanged59ff when all gates are met.

No product/contract modification, simulator creation, archive retry, lease mutation, or quota/safety reduction is part of these next steps.
