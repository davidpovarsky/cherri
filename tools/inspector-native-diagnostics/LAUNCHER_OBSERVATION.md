# Observe the owned Inspector launcher

The preserved phase03 diagnostic spent an 8.652856-second interval between two client CoreSimulatorService events before SimLaunchHost appeared. The first SimLaunchHost event was 11.644727 seconds after dispatch, within the original 12-second invocation but too late for the existing witness-only sampler. This interval locates the lost budget before the model diagnostic; it does not identify the stalled function or prove a code-signing failure.

`sample_owned_launcher.py` is a small adapter around the frozen original `sample_owned_witness.py` identity, retention, bounded-process and file-pin helpers. The original helper, native witness, semantic comparison, AX verifier and all old tests remain unchanged.

## Exact diagnostic boundary

The adapter uses the already-built diagnostic witness (SHA-256 `46fbf5bc3cc5166221704a720b2fa236b204af4f1ca998930d122e6f14f9da6c`) and its original source (`be1f7fe7631ad0ab981bedddd2c460e33f3f6e33d2435ae85c1926187b1fb013`) at their retained paths, with the four original input hashes. It preserves `/usr/bin/xcrun simctl spawn`, the original device and fixture name, 12-second native cap, 16-second whole envelope and five-second sampling/cleanup reserve.

At most one one-second stack sample, bounded to three seconds, may occur after three seconds of the original invocation. The target must be the exact PID returned by the adapter's new session launch, with the current UID, direct parent PID, its own process group, kernel creation time after dispatch and the exact observed CoreSimulator executable/hash. An intermediate xcrun/bash route is observed without sampling. Another executable, changed kernel identity, hash mismatch or unreadable identity refuses sampling.

The original witness is inventoried before dispatch and twice around sample authorization. An existing witness refuses before invocation. A witness that appears prevents launcher sampling. This observer never changes the sample target to a witness or another PID. Unknown/unreadable inventory entries remain explicit in original observations. Every attempted sample and failure is retained, and a diagnostic refusal does not shorten or hide the original child result.

The Xcode shim, CoreSimulator executable and version plist are pinned to the actual read-only observation of 2026-12-07. Current expected and installed CoreSimulator versions are both 1171.7. The adapter neither changes nor bypasses the shim and does not run first-launch setup, compile, boot, import, execute a workflow or invoke the acceptance verifier.

## Execution remains separately gated

Only `python3 -B sample_owned_launcher.py --admission ACTUAL_JSON --out NEW_DIRECTORY` is supported. There are no CLI overrides for executable, source, route, inputs, fixture, device, delay or timeouts.

Admission uses the existing `cherri-inspector-stack-diagnostic-admission/1` format with scope `one-original-witness-with-one-launcher-stack-sample`. It must be a fresh actual root-coordinated observation, at most 90 seconds old, for the exact host/device/source paths/output, with owned device lease and accepted capacity. The existing device lock and already-booted state are required. The adapter creates no admission, lease or boot evidence. Independent source review and root resource allocation remain mandatory before any Apple invocation.

A completed diagnostic records process facts only. Original model equality, import, Apple AX, Inspector and full-product acceptance remain false.

## Portable source qualification

The new 15-method cohort passed once in 2.630 seconds on Linux. It uses actual isolated Python children with explicitly synthetic identity/inventory/pin/sample callbacks. The controls exercise original nonzero-output retention, one exact-child sample, intermediate route waiting, foreign/reused/mismatched identity refusal, source hash drift, witness arrival races, unreadable identity, sample failure, real timeout/reaping, the sampling reserve and rejection of an increased cap.

These are process-lifetime controls, not Apple observations. Earlier accepted tests were not rerun. Native execution is NOT_RUN at this source freeze.

## Subsequent single native observation — 2026-12-07

Root and independent source reviews accepted b7d98af0. The one allocated original-device invocation timed out at12.086s; its one optional sample also timed out and produced no stack file. Both failures, exact route/source/input pins, successful owned shutdown and original73-event selected log are retained in [the failed diagnostic proof](evidence/launcher-20261207/README.md). The kernel explicitly allowed the exact witness via the developer-tool environment after the CMS/CT messages; no signing rejection is inferred. No model, import or AX acceptance was granted, and no immediate native retry is allocated.
