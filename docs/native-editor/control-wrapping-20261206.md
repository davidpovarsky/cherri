# Native source-preserving If and Repeat wrapping

The native structural editor can now wrap an eligible mapped action or a complete closed control group in an authored If or Repeat. The implementation uses the original compiler for the wrapper template and the final document, and publishes one source edit only after the entire rebuilt native workflow matches the expected graph.

Product source: ced14fa9a4916ef99ade4bdd32c6034cd243a313.
Base: PR52, 5bb8f6a5ab1a18df6de47936154e618c61cc2433.
Asana: https://app.asana.com/0/0/1221197944165734/f

## Behavior and proof

NativeStructureWrapping accepts a literal true/false conditional or an integer Repeat count from 1 through 1,000,000. An original compiler-produced closed template supplies the native control markers and parameters. The planner inserts only the opening and closing source lines around the selected, authenticated source region. Original body bytes, comments, Unicode, escaped literals, indentation, CRLF and missing final newline remain intact.

The existing transfer proof checks the complete workflow and the selected region's actual input/output edges. External producers, implicit consumers, context-bound loop values, incomplete same-line groups, unsafe provider contracts and ambiguous generated Number owners refuse before publication. Original generated Number names may be rebased only through the existing proven ownership rules; ordinary authored names are never normalized.

After both asynchronous compiler operations, the transaction rechecks document currency and cancellation. An actual complete typed native graph comparison rejects unplanned actions, parameters, references and Boolean/number substitutions. One synchronous publication occurs only after the final source/request and graph have been verified.

The source-region scanner, original compiler, original tests, transaction implementation, document/history machinery and original UI-owned files are unchanged. The planner extension keeps existing call sites source-compatible.

## Actual Mac qualification

The original four source inputs were frozen before the build. Xcode 27.0 (27A266a) built the component once against the retained original Cherri C archive. The build succeeded with 188 pinned source inputs and 17 original product files.

On 6 December 2026, the first actual component-method cohort passed in an owned iPhone 18 Pro simulator running iOS 27.0 (24A434):

| Observation | Actual result |
| --- | --- |
| Authored distinct XCTest methods | 28 |
| Executed / passed | 28 / 28 |
| Failed / skipped / expected failures | 0 / 0 / 0 |
| Test process | Exit 0, 58.286 seconds including test-runner setup |
| Source / original C / product pins | Unchanged across execution |
| Owned simulator final state | Shutdown |
| Original earlier suite replay | None |
| Apple Shortcuts/provider execution | Not performed |

The original test stdout and XCResult method tree independently match all 28 authored names. Coverage includes root and nested wrapping, complete If/Menu/Repeat bodies, internal UUID edges, source-byte fidelity, generated-header ownership, strict value types, stale transactions and exactly one publication.

This is original Swift/C component acceptance. Visible app menu integration remains with the original UI owner; this PR does not claim app gesture acceptance, full 330-method native acceptance, full 56/179 gates, signing or TestFlight readiness.

## Retained evidence

| Evidence | SHA-256 |
| --- | --- |
| Original C archive | 12aeb6f6a7f9b56437c6f9ff94d44c37f335778e51dab706c074dd569ce772c6 |
| Original build receipt | f01a54ee31464ba9562795378de7bfe7d3bdbe082f11a6de37fc6f75b83474c3 |
| Original test source | e318ba4e220a815cad827c7f7436208316a8aab7dfc8fac64504e2419af95d2c |
| Actual test producer receipt | b11566afc39b8b98a2485fc56674a901575f26d768ebf3c4cfcba4fad7ab4612 |
| Original test stdout | 3ff8a7350025fd21162c3e6a8642871c2bed5def3420be8d0d3618ac88a2f6de |
| Original XCResult summary | 4556d96f31dee90227d9d4972c435cc096221ae598d582e6fb899ef69b9ad591 |
| Original XCResult method tree | 54745ebbd7de936f937f697dc45cfdd0068aa8f16d7d74a6d0263ab9826c5f54 |
| Root result qualification | c3b8a659454eb6ecd44461be001fc2caf2dc6d25362440ad586ef700b0f82f33 |
| Independent original source peer | 20f8cc201b05e3925b6995e5a9e3a5f26a92790b7f4da81876dff503df066237 |
| Independent actual output peer | b81818be17e4309d91ccdb158f69d46b90238482423b7da23eafd29850272080 |
| Private 128-file raw/XCResult archive | e5e6bf373eeff454564ab64e08d2d12c5bc639ae5187bb0c6fefe618c138875a |

The checked-in original qualification file preserves its earlier pending-peer statement as recorded. The separate source-output review index and this document bind the later accepted independent output review; no original receipt was rewritten.

Earlier zero-method operational failures remain in the handoff archive: aggregate simulator inventory timeouts, genuine memory/resource admission refusals, missing previously created device files, absent test-product directories, and an unregistered foreign compiler. Original built products were restored byte-for-byte from their sealed archive without recompilation. The final controller changed only owned output/device namespace and operational evidence capture; source, assertions and test timeouts were unchanged. No foreign process/device was stopped and no private evidence was made public.
