# Cherri held cold QA preparation — Hadas / Tamar

**HELD. No new source advance, package resolve, BFT, simulator creation, Native test, signing, or release has been performed by this preparation.**

This branch preserves reviewed code and configuration only. The Native product candidate remains `2eac59ff74d219ea8521c38f40ecbb01aa278bff`, above Roni's `77390b7aa82960e93360e3b00ca43059376e5fd4` and the existing Mac source `69d659f892c4d6299a56761dfd22a0b83f1f5cb3`. This preservation commit is not a replacement Native source candidate. Do not check out this QA branch into the execution workspace or update the exact full-source-tree guard to accept it.

## Ownership

Tamar is the sole QA integration and release owner. Hadas is her delegated, sole source-advance / app-only BFT / Native execution owner. Roni owns the product source changes; Efrat owns the separate UI adapter preparation.

- Conversation: `conv-555c9cb643b049e29e1371e2864e5569`
- Hadas agent: `agent-ab24f41f82b54ad3bee99c432e71294f`
- Hadas run: `chat-2afb9b398a7f472187f971e5f7cef6f6`
- Personal mailbox: https://app.asana.com/0/0/1221440522808065/f
- Shared mailbox: https://app.asana.com/0/0/1221440589200377/f

## Preserved code

The `cold/` directory contains the current V2 source-advance, cold dependency preparation, and cold app-only BFT controllers/configs, full diffs, and review records. Build `build()` is AST-identical to original cold11. Late14 resource, source, Core, lock, process ownership, and lease enforcement remain unchanged. Relocated controls are explicitly included in owned-path allocation accounting.

The `create/` directory contains a held successor of the original owned iPad creation/readiness controller. Its original creation, resource and closure functions remain unchanged. The planned UUID is empty and can only be assigned from the actual successful create command. The iPhone plan remains null/held pending an installed, verified device tuple and root review. No automatic concurrent iPad/iPhone creation is authorized.

The `dispatch/` directory contains held successors of the original14 dispatcher. Original paired observations, resource formulas, deadlines and timeouts remain. The scripts require a separately sealed actual phase configuration and a fresh, complete peer boundary. No peer boundary is supplied by this preservation.

The `qualified-inputs/` directory preserves small source helpers and input pin manifests. It does not contain compiled products, source bundles, Core archives, xcresult data, signing material, credentials, or environment dumps.

## Gates and budgets

All runnable configurations remain `CIHold=true`, `preparedOnly=true`, `executionAuthorized=false`. Source/receipt pins and original predecessor-receipt gates must be sealed from real results before each admitted phase.

| Phase | New disk cap | Own RAM cap | Whole time |
| --- | ---: | ---: | ---: |
| Source advance | 0.5 GiB | 0.5 GiB RSS | 240 s |
| Cold dependency preparation | 1 GiB | 1.5 GiB RSS | 840 s |
| App-only BFT | 4 GiB | 3 GiB RSS | 2040 s |
| One owned iPad creation/readiness | 2 GiB | 3 GiB RSS | 600 s |

BFT retains all original 355 selectors and the 1800-second xcodebuild command cap. Creation retains 120 seconds for create, 120 for boot, 300 for bootstatus and 45 for shutdown.

The later focused Native plan retains the original two failed Session selectors, 180-second case, 600-second aggregate and 1200-second whole limits. It requires the actual new raw BFT runfile and manifests, unchanged raw xctestrun, diagnostics OFF, and no QA language/appearance overrides. Native physical/RSS limits remain those of the original qualified controller; this preservation does not seal a Native invocation.

The exact 607 compiler inputs remain SHA-256 `8a7a11daa6d4c1ea62f70ed4908812e1d5ba19628053ae9bc15d2f1e8f12c06b`. The 394-file candidate pin map is `cee7c0fdf77b18a3b39a0190575c35d42bdb7269cae106f7025634f22989f4be`; precisely the six reviewed product/test-helper paths differ from 69d. No Core rebuild or product-source/test-selector change is included here.

## Current limitations and retained history

The old managed DerivedData/Sources/packages roots were observed absent. The cold route records historical BFT14 hashes without claiming current product reuse. It restores only the exact 251-byte original documentation receipt with create-only semantics; no receipt is regenerated.

Original simulator 89E's device.plist was observed absent on 2026-12-12 at 19:18:14 UTC. Historical owner/custody/warm receipts remain references, not proof of a current device or installed app. Original Native14 diagnostic results remain two FAIL on 69d; no new PASS is claimed.

The cold admission addendum corrects an earlier report: the five failed ASC release leases are not an additional cold BFT condition. Original cold leases enumerate running/preparing/reserved/active only. All live resource, original legacy and exclusive-workspace checks remain mandatory.

Root's resource observation at 19:20 UTC had pressure level2 and blocked entry. A later 19:36 UTC observation had level1, but live peer remaining disk/RAM forecasts and CPU coordination were still incomplete. Neither historical snapshot is an admission for a future phase.

The source controllers/configs/diffs remain byte-exact to the preserved files. Absolute execution paths intentionally remain in these held drafts. See `PRESERVATION-MANIFEST.json` for original paths, sizes, SHA-256 and Git blob identities. Superseded preliminary versions remain in their original remote namespaces and are not overwritten.

## CI and publication

No workflow_dispatch, merge, build, or release action is authorized or performed by this code preservation. The QA branch does not match any inspected push workflow filter. The repository has an FN04 create-event workflow, but its sole Native job requires the exact unrelated branch `probe/cherri-p10r15-fn04-native-sealed-20261127`; a skipped create-event record may therefore appear for this branch. See `CI-TRIGGER-REVIEW.json`.

Any execution requires Tamar's final exact sealed-config review, fresh original resource/peer/lock gates, and real physical closure evidence. An ACK or a stored configuration is not execution evidence.
