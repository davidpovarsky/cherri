# Actions App adapter

This opt-in adapter reads the recovered, exact Actions **4.0.1** extraction and
uses Cherri's existing external action-definition DSL and compiler. It contains
no Shortcut plist builder, alternate compiler, or new native parameter codec.
Pure Original and Cherri's default action registry are unchanged.

## Current boundary

The shared `catalog` command exposes all **99 observed intents and 301 parameter
descriptors**. Parameter metadata remains metadata: its numeric type identifiers
are not an Apple wire-encoding contract.

The extraction contains **13 actions with no parameters**. The adapter can
declare these as named external Cherri calls using their exact observed
`AppIntentDescriptor`, with the existing compiler supplying action identity and
serialization. Target-platform exclusions are retained. The other **86 actions**
remain `NEEDS_PARAMETER_WIRE_EVIDENCE`; the adapter does not invent defaults,
enum values, parameter keys, or entity encodings for them.

The original historical `actions_app_bridge.py` / ShortcutKit build kit has not
been recovered. This adapter uses Cherri's existing extension mechanism and does
not claim compatibility with that missing program's interface.

## Provider activation

Authoring is disabled by default. Each compilation requires explicit activation
and a target-device provider inventory identifying the exact bundle, version,
team, platform, OS version, original Info.plist digest and observation time.
Inventories older than one hour are rejected. A Mac inventory is not accepted as
proof of an iOS installation.

On the authorized Mac, capture the existing installation without launching it:

```sh
python3 tools/actions-app/actions_app.py capture-provider \
  --app /Applications/Actions.app --output /private/path/actions-provider.json
```

This command reads `Info.plist`, verifies the installed code signature, reads its
TeamIdentifier and records the OS version. It does not install or update the
provider. An inventory for a different Actions version cannot activate the 4.0.1
definitions. Physical iOS inventory must come from that device's authorized
inventory process; this tool does not provide an iOS capture mechanism.

The JSON inventory is an input to the adapter, not a cryptographic attestation
format. Preserve its original device provenance when transferring it. Native
execution remains a separate acceptance gate even when the inventory is valid.

## Shared metadata for consumers

Discovery works without activation:

```sh
python3 tools/actions-app/actions_app.py catalog
```

All insertion snippets are disabled in this mode. With a valid provider,
consumers can obtain eligible snippets and observed availability:

```sh
python3 tools/actions-app/actions_app.py catalog --enable-actions-app \
  --provider-state /private/path/actions-provider.json --platform macos
```

The same source rows produce the catalog and the temporary external definitions.
Consumers should use `canInsert`, `insertionSnippet`, `authoringStatus` and
`nativeRuntimeStatus`, and should not treat discovery as execution evidence.
This adapter's catalog is separate from the compiler's canonical built-in count.
Wiring these opt-in records into the native iOS palette and other consumers is a
separate integration step.

## Compilation

A minimal source containing a named external call is:

```cherri
appActionsIsLocationServicesEnabled()
```

Use the existing compiler with explicit activation:

```sh
python3 tools/actions-app/actions_app.py compile example.cherri \
  --compiler /absolute/path/cherri --mode legacy --output example.shortcut \
  --enable-actions-app --provider-state /private/path/actions-provider.json \
  --platform macos
```

The adapter adds external definitions in a temporary source beside the original
file, preserving its directory for relative includes. It invokes `cherri compile`
and stages the output before replacing the requested destination. Compiler
failure preserves an existing output and removes temporary source files. The
original source is not edited.

Both `--mode legacy` and `--mode v2` use the existing compiler's declaration
syntax. Legacy uses a compact static dictionary; V2 uses its supported dictionary
default binding. The V2 declaration's internal `__actionsAppDescriptor` parameter
is generated metadata, not an authoring option. Before accepting a compiled
product, the adapter independently checks each Actions descriptor against the
exact original record, including Boolean types and target availability. An
overridden or unsupported descriptor fails without replacing previous output.

The result is **unsigned**. Its receipt distinguishes compilation from signing,
import, execution and native verification. The native owner must sign, import
and execute applicable fixtures separately. The adapter does not promote raw
or lossless decompilation fallback to natural import support.

## Source and focused verification

`source/4.0.1/actions-app-intents.json` is the byte-exact public metadata recovered
from the previously retained extraction, not a new extraction or hand-authored
catalog. SHA-256:

```text
d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062
```

Original extraction run:
<https://github.com/davidpovarsky/cherri/actions/runs/39821499226>.
Workflow source: `1120c1eb5db1806f44ade9da57e05efa2e525add`;
ShortcutKit: `ee52c32937053268e4a035eba4b372fe77ec6411`.
The matching source digest is also recorded in the existing
`docs/apple-runtime/p10r15/actions-app-4.0.1-nine-intent-registry.json`.

Run focused guard and compiler checks:

```sh
CHERRI_BIN=/absolute/path/cherri \
  python3 -m unittest discover -s tools/actions-app/tests -v
```

The compiler test uses synthetic provider inventory only for testing activation,
then compiles each supported parameterless call and independently checks the
emitted native descriptor and Boolean type in both modes. Separate real-compiler
checks verify consumption of a named result and rejection of changed metadata
while preserving prior output. These checks do not invoke the provider or
prove installation. Without `CHERRI_BIN`, the compiler test is explicitly skipped.

The six identifiers absent from this extraction remain unresolved:
`ColorIntent`, `IsConnectedToVPNIntent`, `GetDeviceDetailsExtended`,
`IsLowPowerModeIntent`, `IsOnlineIntent` and `SortListIntent`.
