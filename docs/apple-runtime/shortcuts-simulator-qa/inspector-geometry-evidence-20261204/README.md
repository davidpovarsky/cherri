# Inspector geometry evidence — 2026-12-04

The Inspector now refuses to use incomplete, Boolean, nonnumeric or overflowing frames as geometric evidence. The change is confined to `frame()` in the original Python Inspector. It preserves valid integer and fractional frames and the existing unversioned input contract.

Implementation: `110707769d8f1b65db8392479f24a0c6162dae00`, based on `01640c4a7afdf660ceb541a16c2e449cb54d9e33`. The implementation tree is `b95ee281a0166122c9a57208270f03fe96136b74`.

## Defect and correction

The original decoder supplied zero for absent coordinates and accepted Python Boolean values as numbers. A valid control plus nine negative input variations produced eight false PASS results and one missing-coordinate exception. These were local Inspector inputs, not new Apple captures. The source investigation used the existing Swift `SanitizedFrame` and collector contracts; neither producer was changed.

A usable frame must now contain all four actual numeric components, each finite, with finite `x + width` and `y + height` extents. Existing downstream positive-size checks remain in place. Invalid frames retain the original observation projection (`frame: null`, `geometryValid: false`); readable authored values and original input objects remain preserved.

## Actual qualification and retained failures

The final evidence covers **157 distinct successful methods by composition: 155 unchanged successes from the first candidate and two final targeted successes**. There was **no all-pass 157-method run**. All 141 pre-existing methods in ten whole test files remain byte-exact.

| Original lane | Passed methods | Failed parent methods | Errored parent methods | Child exit |
| --- | ---: | ---: | ---: | ---: |
| baseline-red01 | 5 | 8 | 3 | 1 |
| candidate-green01 | 155 | 1 | 1 | 1 |
| baseline-red02 | 0 | 2 | 0 | 1 |
| candidate-green02 | 0 | 0 | 2 | 1 |
| candidate-green03 | 2 | 0 | 0 | 0 |

Every lane retained its original stdout, stderr, receipt and 399 input hashes before and after. All five source maps remained exact, and no method was skipped. Counts in the table are distinct parent methods; subtest failure and error counts are recorded separately in `qualification.json`. A negative baseline can satisfy its expected-outcome checks while its original unittest child still exits 1.

Two new methods initially contained test mistakes: assigning a tuple element instead of its contained list, and expecting a status different from the existing `HIDDEN` contract. The first two-method correction exposed another incorrect assertion: invalid output frames are intentionally sanitized to `null`. Both failed candidate receipts remain failed. The final correction asserts `HIDDEN`, zero positive matches, empty capture/value evidence, the existing sanitized observation and unchanged original input/value data. Only those two exact method identities were executed again.

The targeted02 baseline already failed at unchanged assertions before the final correction. Its negative results were reused through an exact prefix binding; no targeted03 baseline was dispatched. The 155 already successful method bodies and all production bytes remained unchanged.

## Independent review and source binding

An independent source/driver peer checked the original Swift contracts, sole production delta, sixteen new methods and original 141 methods. The final original-execution peer read 2,014 files and 33,173,875 bytes, including all five receipts, ten streams and 1,995 source-map bindings. It independently confirmed the composition and retention of the original failures without importing or rerunning the Inspector. Review hashes and all sixteen exact identities are listed in `qualification.json`.

The owner independently verified the canonical source commit, parent, branch, both changed file bodies and all 8,838 Git tree leaves. That publication readback is separate from test evidence.

## Original evidence custody and limits

The owner verified every member of a private 2,046-member archive (2,045 original files plus an inventory), then confirmed its durable save. Archive SHA-256: `7d391e8c802d78b450418b0112e5d6220267dc413d7e83f295c1cc23278000a2`; size: 9,345,875 bytes. Original failures, source snapshots, streams and complete independent reviews remain private. This public directory contains only authored summaries; source and the focused test are published in their normal repository paths. The archive and publication checks are owner verification, not additional independent execution claims.

This qualifies the standalone Python Inspector against synthetic current/legacy controls and the original legacy fixture. It does not qualify Apple capture, the collector, OCR, signing, native UI, compiler behavior, combined application acceptance, TestFlight or deployment. No UUID, group mapping or source association was manufactured.
