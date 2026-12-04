# Exact OCR page identity

The OCR supplement now accepts only positive integer page identifiers in both
the screenshot manifest and OCR documents. This follows the existing capture
and AX inspection contract. Source commit:
[`e97c7514`](https://github.com/davidpovarsky/cherri/commit/e97c7514dee376ddb06f45698ca388bc7aa7d393),
based on `7f739bb7051df85f9f6a9698dc3e1a38e1ac914d`.

## Failure and correction

Python treats `True` and `1.0` as equal to the integer `1` during dictionary
lookup and equality checks. The original supplement therefore associated four
malformed document/manifest combinations with the first AX card. Zero,
negative, string and missing page identifiers could also survive validation;
unhashable identifiers raised an unhandled `TypeError`. The original-only
13-case observation retained these outcomes. Every returned report still had
overall `NEEDS_REVIEW`; this did not demonstrate a false overall `PASS`.

Two guards now enforce `type(page) is int` and `page >= 1` before constructing
the manifest map and before looking up an OCR document page. Invalid inputs
raise `SCREENSHOT_PAGE_INDEX_INVALID` or `OCR_PAGE_INDEX_INVALID`. Valid pages
retain the original duplicate-page, image/run binding, geometry and privacy
checks. No maximum page number or synthesized identity was introduced.

The change preserves OCR-only evidence and all AX status decisions. It does
not change capture, recognition engines, signing, compiler output or native UI.

## Actual focused qualification

One original-baseline invocation and one candidate invocation ran on
2026-12-04. Both used the original Python unittest entry point and the same
seven new methods. The candidate also ran all fifteen unchanged methods in
`test_editor_ocr.py`.

| Invocation | Methods | Actual result |
| --- | ---: | --- |
| Original baseline plus new tests | 7 | Exit 1: 2 control methods passed; 5 distinct methods did not pass |
| Candidate plus affected existing OCR tests | 22 | Exit 0: 22 passed, 0 failures, 0 errors, 0 skips |

The baseline contains 12 assertion-failure subcases and 5 `TypeError`
subcases. Four method IDs have failures and three have errors; two IDs occur
in both sets, so their union is five methods. The baseline remains a failed
test run. Its expected failure is not counted as a passing invocation.

The new cases cover Boolean/float aliases on either input side, invalid
paired pages, unhashable document pages, invalid unused manifest entries,
valid integer identity, empty OCR, unchanged caller inputs and preserved AX
evidence. Existing OCR cases retain duplicate and image/run binding checks,
ambiguous geometry, 1/7/21-page observations, Hebrew and confidence data,
recognition fallback/version controls and raw-text publication protections.

Each lane retained exactly 402 QA input files before and after execution.
The driver and manifest also remained byte-exact. The earlier 181-method
Inspector suite was not repeated. No real OCR engine, screenshot acquisition,
Apple runtime, native build or compiler ran for this qualification.

## Evidence and acceptance boundary

The accompanying verification summary records the original receipt hashes
and the independent source and output reviews. Private originals were saved
and their archived bytes were read back; they are not published in this
directory. The complete published source tree, both changed bodies, parent
and branch were separately verified.

This is a focused synthetic component qualification. Full Inspector, signed
shortcut, native UI, physical-device and final integration acceptance remain
open. This component adds no new prerequisite to an existing native release
gate.
