# Actions App descriptor negatives: source-backed scope

## Contract and provenance

This change addresses the observed descriptor-loss part of Asana
`1220373052713862` and the descriptor clause of `1219603547340941`. It does
not complete either task. The external builder contract belongs to
`1220372963578685`.

The checked-in test observation is the public metadata row for
`com.sindresorhus.Actions.IsLocationServicesEnabledIntent` from Actions
4.0.1. Its descriptor contains Team `YG56YK5RN5`, bundle
`com.sindresorhus.Actions`, intent `IsLocationServicesEnabledIntent`, name
`Actions`, and the native Boolean `ActionRequiresAppInstallation=true`.
The extracted intent has no parameters. The workflow surrounding it is
synthetic and contains no user Shortcut data.

Original extraction: GitHub Actions run
<https://github.com/davidpovarsky/cherri/actions/runs/39821499226>.
The retained public `actions-app-intents.json` has 99 entries and SHA-256
`d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062`.
The retained `actions-version.txt` contains `4.0.1` and has SHA-256
`cd6321af37482f49efc326524a9fcd7fc86902a48da8d4bbd3dc718d290c3fea`.
These are observations of that extraction, not current installed-app claims.

## Implemented checks; execution pending

The test uses the existing native filesystem import pipeline and both actual
frontends: XML/binary × hybrid/lossless × Legacy/V2, eight paths. It requires
the complete decoded native tree to match an independently authored input,
including all three actions, descriptor values and native Boolean kind, the
producer UUID and consumer reference, and the unchanged neighboring comment.
Hybrid import must retain its truthful `THIRD_PARTY_NO_CANONICAL_DEF`
classification. No production normalization builds the expected descriptor.

Fourteen causal corruptions start from an actual successful imported output:
empty/missing descriptor; wrong Team, Bundle, Intent or Name; false/string/
missing installation flag; changed outer identifier; wrong producer or
consumer UUID; changed neighbor; and an extra action. Each must be rejected
by the full-tree oracle, while the original remains unchanged. This proves
the test detects native transport damage; it does not require the compiler to
reject arbitrary opaque native input.

The source was prepared on integration commit
`5c772e4bd5719530eeb1a03a1413af6739f61a26`. No Go execution, signing, runtime
execution or named Actions App support is claimed by this source change.

## Exact remaining external-consumer dependency

The original task locates `actions_app_bridge.py`, `README.md`, the versioned
catalog, and `actions-app-4.0.1-build-kit.zip` under the historical Linux
`cherri-remote/pure-upstream/apple-actions-pack/external-build` workspace.
It pins ShortcutKit to `ee52c32937053268e4a035eba4b372fe77ec6411` and Pure to
`bcc0095754e2cc0baaeb4d93dae172b8153b4716`. The bridge's actual opt-in,
dependency-presence and version interface has not been recovered.

The connected Windows host retains the public extraction but not those
bridge/build-kit files. The known Apple Actions Pack branch at
`141b9cc96cf1df3f9d1593548dc49ae8a46a256a` has no `external-build` tree; the
original extraction run currently exposes zero artifacts; the task has no
attachments; exact Library title searches found no bridge or build-kit.
These are bounded recovery results, not a claim the files never existed.

Disabled/missing-external/version mismatch consumer controls remain blocked
on that interface. No replacement manifest keys, bridge engine, availability
check or unsupported descriptor was invented. The separate Pure/Pack 0.1.1
surface and installed Apple runtime remain unchanged and unverified here.

## 2026-11-29: nine-identifier evidence and three-descriptor transport

The finite acceptance subset in Asana `1220372963578685` is now represented
by `docs/apple-runtime/p10r15/actions-app-4.0.1-nine-intent-registry.json`.
It records the nine identifiers, the original extraction provenance, an
exact **4.0.1 evidence version scope**, and each remaining dependency. It is
an evidence registry, not a production action catalog or an installed-app
version check. Consumer version enforcement remains unimplemented.

The retained extraction was read again on 2026-11-29. Its SHA-256 remains
`d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062`;
it contains **99 intents and 301 parameters**. The version-file hash above
also still matches. Exactly three of the nine identifiers occur once in
that extraction; each of the other six has zero exact identifier matches.
All fields in the three checked-in public rows were compared against those
original rows, including parameter metadata, descriptions and availability.

All identifiers below use the prefix `com.sindresorhus.Actions.`:

| Identifier suffix | Evidence classification | Parameters in the 4.0.1 extraction |
|---|---|---:|
| `CreateColorImageIntent` | `OBSERVED_DESCRIPTOR` | 4 |
| `IsLocationServicesEnabledIntent` | `OBSERVED_DESCRIPTOR` | 0 |
| `PickColorIntent` | `OBSERVED_DESCRIPTOR` | 2 |
| `ColorIntent` | `NEEDS_NATIVE_EVIDENCE` | Unknown |
| `IsConnectedToVPNIntent` | `NEEDS_NATIVE_EVIDENCE` | Unknown |
| `GetDeviceDetailsExtended` | `NEEDS_NATIVE_EVIDENCE` | Unknown |
| `IsLowPowerModeIntent` | `NEEDS_NATIVE_EVIDENCE` | Unknown |
| `IsOnlineIntent` | `NEEDS_NATIVE_EVIDENCE` | Unknown |
| `SortListIntent` | `NEEDS_NATIVE_EVIDENCE` | Unknown |

The three exact public metadata rows are retained in
`tests/language-v2/actions-app-4.0.1-known-descriptors.json` (SHA-256
`edb566e1328becf64a4d150bb01a1ecdf9e16f9f8816eb08b24eb467082cfa27`).
Absence from this version does not establish removal or unavailability in
another version. No descriptor or parameter encoding was inferred for the
six missing identifiers.

### Executed structural evidence

The authenticated compiler built from
`662c26dcebdc01fc7b26a55ba745bf0dede20be0` was reused directly. Its binary
SHA-256 is
`b815e5a862204f11288becebda8e29b21d7fd2b896f33e107202334e04838eb9`.
The original build-only producer was
<https://github.com/davidpovarsky/cherri/actions/runs/46249659434>;
the local intake authenticated its source and product before these checks.

Each public descriptor was placed in a **synthetic descriptor-only**
three-action workflow: a comment, the descriptor-bearing action and an
output reference. These workflows do not supply the required
`CreateColorImageIntent` parameters and are not native execution fixtures.
The extracted numeric parameter type codes were retained as metadata;
they were not treated as a native plist encoding contract.

The actual commands were the existing CLI forms:

```text
cherri import <input.shortcut> --output=<source.cherri> --mode=<legacy|v2> --fidelity=<hybrid|lossless> --plan-json=<plan.json>
cherri compile <source.cherri> --output=<output.shortcut> --mode=<legacy|v2> --skip-sign --no-ansi
```

**24/24 roundtrips passed**: three descriptors × XML/binary ×
hybrid/lossless × Legacy/V2. An independent typed comparison checked every
decoded native field, action order, descriptor value, the native Boolean
installation flag and the producer/consumer UUID relationship. All twelve
hybrid plans kept `EXACT_NATIVE_FALLBACK` with
`THIRD_PARTY_NO_CANONICAL_DEF`.

Fourteen independent mutations of an actual successful Location output
were rejected by the typed-tree oracle, with the healthy baseline
unchanged. They cover the same fault classes listed above. These Python
oracle controls are distinct from executing the Go test and do not claim
that the compiler rejects arbitrary opaque native input.

The original receipt is
`/var/cache/cherri-actions-app-nine-intent-20261129-01/evidence/result.original.json`,
SHA-256
`c1b0d30b50cd9616db4def72616b7e287ef006ea997b63ed55aada7325596a8e`.
It retains all 48 command receipts, input/source/output hashes, twelve plan
hashes and the fourteen negative outcomes. The owner is
`evidence/owner-v3.original.py` in the same task directory. Two earlier
admissions stopped before launching any compiler: one detected the shared
checkout advancing to a documentation-only commit; the other required a
readable copy of the existing product receipt. The executed evidence stays
bound to the actual 662c26d compiler binary.

### Prepared test extension and remaining scope

`TestP15ActionsAppNineIntentEvidenceAndKnownDescriptors` adds registry
classification and provenance checks, validates the three observed
descriptors independently, and reuses the existing native import helper
for the same 24 transport paths. The original Location test and its fourteen
negative cases remain unchanged. The initial proposal parsed and formatted the new Go test with `gofmt`;
at that point it had not been compiled or executed. The source-pinned run
recorded below subsequently completed that designated gate. The old prebuilt
test binary cannot execute this new test.

The bounded original-bridge recovery on 2026-11-29 found no
`actions_app_bridge.py` or build-kit in the reachable historical workspace,
the inspected canonical Windows Git path history, or the inspected Pack
and extraction branch trees. This does not establish global absence.
The original bridge interface, opt-in/dependency/version consumer controls,
registry-to-consumer integration, and installed Apple runtime evidence remain
open. The six unresolved identifiers still require native evidence with
exact Actions and OS versions. No named action, production action definition,
Pure change, Apple signing result or full-task completion is claimed.

### Compiled and executed verification — 2026-11-29

[GitHub Actions run 46256234697, attempt 1](https://github.com/davidpovarsky/cherri/actions/runs/46256234697)
compiled and executed
`TestP15ActionsAppNineIntentEvidenceAndKnownDescriptors` on exact source
`b7e629b5fc1c810bfa37a0767b261ef9ca8993fe`, tree
`dd7a79513963b366e84bf28cac5bebcc8e23ab46`, using Go 1.24.13 on Linux arm64.
The run finished at 2026-11-29T11:15:20Z (13:15:20 in Israel).

The retained Go JSON contains exactly 28 named run events and 28 named pass
events: the parent test, three intent groups, and all 24 roundtrip subtests.
All 24 specimen receipts match their containing test. There are no skipped
or failed events, and the root package passed. This is an actual new test
execution, with `-count=1`, following checksum-verified module preparation
and with module network lookup disabled during the test.

All 8,214 tracked source-file snapshots are byte-identical before and after
execution. The single focused Go command took 35.351 seconds including
compilation; the complete owner took 42.217 seconds. No full Go suite or
native Apple test ran.

Retained evidence under
`/var/cache/cherri-actions-app-focused-go-b7e629b5-20261129-01`:

- Original result, `artifact/result.original.json`, SHA-256
  `46b84b7a8a2c10618247c1325d8ec816445b1e90ec4524b22940fb0146145633`.
- Original Go JSON, `artifact/focused-go-test.stdout.original`, SHA-256
  `3cc68ada33356de540974f934005cab9cd845d4f0a9ea05a25eff518d4b8bfac`.
- Independent intake, `independent-result-intake.original.json`, SHA-256
  `1e2eef5c07fcb8c9816181b34a2f99bcb43c3654cef621fa9c8f92aab5372e29`.

The independent intake verified the original artifact, process receipts,
event inventory, reviewed controller bytes and unchanged source. This
documentation-only follow-up does not reattribute that execution to a newer
source commit. The original bridge, consumer/version controls, six unresolved
native descriptors, physical-device evidence and full-project acceptance
remain open.
