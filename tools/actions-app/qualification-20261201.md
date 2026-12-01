# Actions adapter qualification, 2026-12-01

This is a bounded external-provider authoring result. It does not close the
99-intent runtime task or the native iOS consumer integration task.

## Source

- Compiler baseline: `4f1d28e7d62593d23bbd203809368e3986597f86` (clean G).
- Toolchain: Go 1.24.13, Linux amd64; the existing Cherri engine was built once.
- Compiler SHA-256:
  `21dafbf8447a75477edd4649a392bd5ed9f381767299de783e5e2258ace1d554`.
- Actions 4.0.1 extraction: 188,734 bytes, 99 intents, 301 parameters.
- Extraction SHA-256:
  `d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062`.

The complete extraction was recovered from the retained original artifact and
matches the digest in the previously accepted nine-intent registry. Its original
workflow and extraction pins are documented in the adjacent README. This work
did not repeat raw505, C0, C1 or C2 catalog acceptance.

## Focused result

The actual GCP compiler qualification passed **15 test methods, zero failures,
zero errors and zero skips**. The final run took 12.427 seconds. Twelve methods verify the
metadata/provider contract; three methods invoke the actual compiler:

| Compiler check | Cases | Result |
| --- | ---: | --- |
| Each zero-parameter intent, Legacy and V2 | 26 | Exact identifier, original descriptor, Boolean type and output boundary verified |
| Named result consumed by `show`, Legacy and V2 | 2 | Consumer references the provider action's emitted UUID |
| V2 internal descriptor overridden with numeric `1` in place of Boolean `true` | 1 | Rejected; existing destination bytes preserved |

The activation inventory in these tests is explicitly synthetic. The 28
successful cases retained their Cherri input, unsigned Shortcut and original
receipt. The negative case is an expected rejection, not a compiled success.

Run the same checks with a separately verified compiler:

```sh
CHERRI_BIN=/absolute/path/cherri \
  CHERRI_ACTIONS_EVIDENCE_DIR=/new/evidence/directory \
  PYTHONDONTWRITEBYTECODE=1 \
  python3 -m unittest discover -s tools/actions-app/tests -v
```

Without `CHERRI_BIN`, the three compiler methods are explicitly skipped; that
result is insufficient for compiler qualification.

## Retained originals

The owner-controlled GCP evidence root is:

```text
/mnt/development/projects/agent-workspaces/cherri-pro02-20261201/evidence/actions/
```

- `build.receipt.original.json`, `build.stdout.original`, `build.stderr.original`
- `qualification-03.receipt.original.json`
- `qualification-03.stdout.original`, `qualification-03.stderr.original`
- `qualification-04.receipt.original.json` and corresponding stdout/stderr:
  final peer-reviewed source, including compiler-identity stability validation
- `qualified-fixtures-03/`: 28 input/unsigned-output/receipt directories
- `dsl-reproduction-01/`, `dsl-reproduction-02/`: original diagnostic experiments
- Earlier failed qualification receipts and logs remain retained.

The retained-fixture run (`03`) and final run (`04`) both passed all 15 methods.
The final change checks the compiler hash before and after execution so a
replaced executable cannot be attributed to an earlier output receipt. It does
not change the generated declarations or native output semantics.

Two existing compiler behaviors were established by direct reproduction. V2
accepts the default dictionary declaration binding and does not implement
Legacy's static action-body dictionary. Separately, Legacy silently drops a
standalone call named `actionsAppIsLocationServicesEnabled`, while the identical
source renamed `appActionsIsLocationServicesEnabled` emits the correct action.
The adapter uses the working `appActions` prefix. The latter compiler defect was
reported for shared-core ownership; this change does not modify that parser.

## Acceptance boundary and native handoff

| Gate | Status |
| --- | --- |
| Original metadata source and checksum | Source verified |
| Default-disabled discovery and provider/version/platform gates | Verified by focused tests |
| 13 descriptor-only named calls through both compiler modes | Compiled and independently inspected |
| 86 parameterized intents | `NEEDS_PARAMETER_WIRE_EVIDENCE` |
| Six historically absent identifiers | Unresolved; no invented descriptors |
| Signing, Apple import, execution, native runtime | Not performed by this lane |
| Physical-device verification | Not performed by this lane |
| Native iOS palette/common-consumer integration | Remaining integration work |
| Natural decompilation of external Actions calls | Not claimed |

For the first native check, capture the actual installed provider independently
using the README's `capture-provider` command, then sign/import the retained
`consume-legacy` or `consume-v2` fixture as appropriate. Both fixtures contain
`show(appActionsIsLocationServicesEnabled())`; verify the observed Boolean against
the same target's CoreLocation observation. Preserve original signing, import
and execution receipts independently. Other compiled actions include stateful
operations and are not a request to execute the entire set.
