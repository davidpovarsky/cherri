# CEC7 trigger preview qualification

This packet records actual measurements for compiler source
`cec7e9d597bae4291cdbb2f02e3ab89c00979eb0` and documentation source
`b6578b2a3227e5b7dddfcf4620d289555b45580f`.

The intended version remains `v2.3.1-p10r15-trigger-preview.1`. This is a
qualification checkpoint. It does not assert a published release, a main merge,
an active remote installation, TestFlight availability, complete Stage 1, or
179/179 acceptance.

## Original measurements

[manifest.json](manifest.json) binds every one of the 121 byte-exact members of
`originals.zip`. Every member was reread and checked by size and SHA-256.
The retained macro-test compiler is excluded from the source archive; its exact
hash and build invocation remain recorded. The separately accepted compiler
and migration binaries are the CEC7 release inputs.

The source and adoption identities in
[qualification.json](qualification.json) distinguish the compiler measurement,
metadata generation, metadata adoption, and later verification. The raw
measurement produced the same deterministic bytes already tracked; its new
execution and independent intake supply the current provenance.

| Measurement | Actual scope and result |
|---|---|
| Raw catalog | 505 entries: 497 actions and 8 constructs; all seven local counters 505; all six parameter dimensions pass |
| Derived ledgers | Seven outputs; 22 producer checks and 19 independent joins pass |
| Action contracts | Three outputs; 10 producer checks and 26 independent joins pass; all 14 evidence dimensions retained |
| Canonical verification | 505 entries and 382 unique callable native identifiers verified on committed C2 |
| Release gates | All 56 executed on C2: 55 PASS, zero FAIL, R22 BLOCKED_PLATFORM on Linux |
| C3 metadata verification | Recorded source ancestry and the current 912-file dependency fingerprint verified |
| Macro structural contracts | 22 compiles and 98 causal controls; 12 LABEL graphs and 410 controls; verifier 61/61 |

The additional [C3 and macro independent intake](c3-metadata-macro-independent-intake.json)
binds the actual metadata check and all three macro steps through 34 checks.
All 11 macro acceptance requirements remain OPEN at their full scope. Local
catalog or structural macro checks do not establish Apple runtime coverage.

## Native evidence and remaining gates

Fresh S2 V2 and Legacy notification fixtures were compiled naturally and signed
through the existing HubSign route. They were imported through Apple's UI.
Their event observations use the owned public AppEntity and an exact 781-byte
PNG. The original native packets, including failures, full logs, screenshots,
and xcresults, remain separately retained. Independent causal intake is a
separate release input; this source packet does not include broad device logs
or use a receiver URL alone as proof of automatic firing.

The V2 stored graph has eight actions; native reserialization has one explicitly
recorded, previously reviewed Nothing-action representation difference
(absent parameters versus an empty dictionary). The native record graph is
exact. Legacy has ten actions and no native graph deviations. Apple's cached
action count remains zero in both observations and is disclosed separately from
the actual stored/native action count.

The documentation pair passed hosted run
[46372745759](https://github.com/davidpovarsky/cherrilang.org/actions/runs/46372745759).
This is a build and test result; website deployment is a separate gate.
Full compiler CI on the final consumer source, the independent native intakes,
installed and public consumer qualification, actual publication, and rollback
remain required before promotion. Hardware-dependent trigger families and
Apple account/device authorization retain their explicit external boundaries.
