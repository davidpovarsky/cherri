# PRO-02: exact location metadata in natural trigger source

Date: 2026-12-01. Asana: [1220997629973240](https://app.asana.com/0/0/1220997629973240). Integration base: `4f1d28e7d62593d23bbd203809368e3986597f86` (G).

## Scoped result

The shared location codec now preserves five optional native Real fields and the native Date timestamp in editable `arrive` and `leave` trigger declarations. Both Legacy and V2 use the existing shared schema; no alternate compiler or Pure Original implementation was added.

Previously, source locations accepted only name, latitude and longitude. Re-encoding a native location replaced the remaining scalars with fixed defaults and its timestamp with the Unix epoch. The exactness gate correctly rejected that result, so even the existing Apple coordinate witness required compatibility preservation instead of natural import.

The defaults remain unchanged for an authored location that omits these fields:

| Source field | Native plist type | Default when omitted |
| --- | --- | --- |
| `altitude` | Real | `0` |
| `horizontalAccuracy` | Real | `0` |
| `verticalAccuracy` | Real | `-1` |
| `course` | Real | `-1` |
| `speed` | Real | `-1` |
| `timestamp` | Date | `1970-01-01T00:00:00Z` |

Name, latitude and longitude remain required. Latitude/longitude retain their existing ranges. Optional numeric metadata accepts finite numbers; this does not claim that arbitrary synthetic sensor values were admitted or executed by Apple.

Timestamp source uses RFC3339, including fractional seconds and an explicit timezone, and normalizes to UTC. The existing shared `PLIST_DATE_PRECISION` gate remains unchanged. A parseable timestamp is not necessarily exactly representable in the binary plist codec: the successful fixture uses `.125Z`, while `2026-11-30T12:34:56.123456789Z` is retained as a negative test in both frontends.

Native negative zero needs an explicit real source token. The decoder emits `-0.0` rather than integer-looking `-0`, which otherwise lost its sign in V2 transport and made Legacy hybrid verification fail. Both natural and hybrid routes now preserve negative zero in latitude, longitude, altitude, both accuracy fields, course and speed.

The existing native equality gate was not weakened. Native Integer values remain distinct from Real values. Unknown location or placemark keys, missing or string-valued native timestamps, malformed source types and invalid coordinates remain rejected by natural conversion. Name-only native locations remain unselected; the compiler does not fabricate coordinates. Unknown complete trigger lists continue to use the separate exact compatibility path.

## Original evidence reused

| Evidence | SHA-256 | Scope |
| --- | --- | --- |
| [location-contact-witness.json](location-contact-witness.json) | `ad1451a18debfa596727d14d439773e3bd99d9426247a52812846c01c7afc041` | Existing iOS 27.2 build 24B8117 synthetic parameter-state exports |
| [trigger_location_contact_probe.m](../../../tools/shortcut-runtime/trigger_location_contact_probe.m) | `19c8f1509e6c1d7da6d99f590162f27084926bc6fb849d3bec9d6ca30842ef24` | Existing native construction of WFLocationValue/MKPlacemark and native export |
| [native-trigger-location-metadata.cherri](../../../tests/language-v2/native-trigger-location-metadata.cherri) | `37f6fe7b98e1812ec28089ee1f9f9d91f5151adf9b4e21822508e7d913486cb1` | New synthetic compiler fixture with nondefault metadata |

The witness test reuses both coordinate-bearing arrive/leave exports and both name-only exports. It restores explicit Date tags and the known CLLocation numeric fields as native Real values because JSON does not retain Integer/Real tags for integral numbers. It then compares natural recompilation with the decoded binary form of that reconstruction. This verifies the recorded shape and typed source roundtrip; it does not establish byte-for-byte identity with an unavailable original native binary file or constitute a new native event run.

The iOS/macOS clock-key distinctions remain in `trigger_platform.go`; no new platform availability or macOS runtime certification is claimed here. Local resource enrollment and security-scoped bookmarks are unaffected.

## Verification

Go toolchain: `go1.24.13 linux/amd64`. Owner: PRO-02 triggers lane, isolated worktree `agent/cherri-pro02-triggers-20261201`.

The final frozen-source run completed **16 named top-level test groups: 5 schema groups and 11 root-package groups; 0 failed, 0 skipped**. Go emitted 131 pass events, consisting of 16 top-level events and 115 subtest events. These events are not project acceptance requirements and do not revise the full acceptance ledger.

The root test package was built once for the final attempt. Each root group ran in a separate process with the original 120-second test deadline, preserving the repository's global-state isolation requirement. The separate build-preparation deadline did not extend any test deadline.

| Verification surface | Result |
| --- | --- |
| Eight original red metadata stimuli, JSON source carrier and strict scalar/UID boundaries | PASS |
| Invalid source scalars, nonfinite numbers, bad timestamps, out-of-range coordinates and unknown keys | PASS |
| Natural import and Legacy-to-V2 migration of the new metadata fixture | PASS |
| Full-workflow hybrid equality in both dialects | PASS |
| Single-altitude edit isolation against the entire original workflow | PASS |
| Negative-zero transport in all seven location numeric fields, both dialects | PASS |
| Existing Apple coordinate witness reconstruction; rejection of name-only locations | PASS |
| Original unknown-trigger, predicate, app descriptor, UUID, minimum-version and local-resource controls | PASS |
| Existing all-28-family natural roundtrip and advanced condition/recurrence controls | PASS |
| Existing natural identity, exact-header ownership and Apple serialized-witness groups | PASS |
| Unrepresentable location Date rejection in both frontends | PASS |

Final machine receipt:

`/mnt/development/projects/agent-workspaces/cherri-pro02-20261201/evidence/triggers/green6-result.json`

Receipt SHA-256: `897caf0bbeebc8492beba73a6117155f96e7a39626783472dfe05225815edba8`.

The receipt records every command, group result, output hash, source-file hash, unchanged-source check and the exact root test binary hash. The frozen-source check passed. Final binary SHA-256: `3a8cbcddb6e60034649e9247db91d7e94f2f2108daea55cc8a9db96ed59a2dd0`.

### Retained earlier attempts

No failed attempt was relabeled as success:

- `baseline-schema`: no tests ran; the inherited shared module-cache symlink was dangling. The shared configuration was left untouched.
- `baseline2-schema`: all eight deliberate regression subcases failed on G plus the added test; unchanged source. Raw log SHA-256 `50bfdb1b240421f5af3188859c5206524ff89e5bc87a14d925a3a9879e7d2057`.
- `green1`: schema passed; root preparation exhausted an external 180-second download/build deadline before any root test event.
- `green2`: root test preparation succeeded. The initial positive fixture correctly hit the preexisting Date precision guard. The exact failing timestamp was moved into an explicit negative test; the guard was not relaxed.
- `green3`: test build failed on a helper-name typo; no tests ran.
- `green4`: the original negative-zero boundary exposed the real source-transport mismatch. Other completed location groups passed.
- `green5`: runner syntax failed before Go execution; no tests ran.
- `green6`: final complete passing run after explicit real-token preservation.

Original logs, runners and receipts remain under the evidence directory. A separate evidence manifest and handoff bind the implementation commit to the tested file bytes. No generic catalog, raw505 or unrelated acceptance suite was rerun.

## Ownership and integration

Production changes are limited to:

- `internal/language/schema/trigger_fields.go`
- `internal/language/schema/trigger_decode.go`

Tests are limited to the reserved schema/decompiler tests, the new `native_trigger_location_test.go`, and the new language fixture. Existing strict boundary case names and stimuli were retained; now-supported metadata cases additionally require exact natural and hybrid equality.

PRO-01 and PRO-03 reserved this scope through the parent coordination thread before implementation. The parent PRO-02 agent owns the separate infrastructure-provenance update after the implementation commit; no fake action entry is created.

## Acceptance tiers and remaining work

| Tier | Status of this patch |
| --- | --- |
| Source verified | Scoped codec, native witness correspondence and strict rejection paths verified |
| Compiled | Actual compiler, migration and import paths exercised by the frozen-source tests |
| Signed | No new signed artifact from this lane |
| Imported | No new Apple Shortcuts import from this lane |
| Executed | No new event or shortcut execution from this lane |
| Native runtime verified | Existing parameter-state evidence reused; no new runtime promotion |
| Physical device verified | Not performed |

Richer placemark shapes beyond the witnessed location object remain unsupported by natural import. The three on-device resource families remain placeholders until normal Apple authorization and selection bind real resources. All-family event execution, Notebook/application transition acceptance, notification associated input, signing, physical-device coverage and release promotion remain separate work owned by the parent coordinator and PRO-03. The historical real Legacy notification/PNG evidence is unchanged and is not expanded by these source tests.
