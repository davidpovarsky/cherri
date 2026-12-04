# URL setters qualified with two original-source producers

The external URL-setter component at
[48f4d737](https://github.com/davidpovarsky/cherri/tree/48f4d7374842a5b8d6cae4cbd2c6cafbc0f73ac2/tools/pure-pack-urls)
now has the missing compiler observations and an exact comparison of its
original output. The upstream compiler, the original Apple Actions Pack,
both setter definitions, all five fixtures and all existing verifier/test
bodies remain unchanged.

## What the component supports

The opt-in `pureSetEventURL(event, url)` and
`pureSetReminderURL(reminder, url)` definitions use the existing action DSL.
They emit the native Calendar/Reminders URL parameter keys with fixed
`Mode: Set`. The Calendar definition also retains native `ValueLabel: true`.

The qualified 17-action acceptance artifact contains 14 setter calls. It
preserves literal URLs, Hebrew, an emoji, combining characters, percent
escapes, an empty string, the literal string `Remove`, a named action-output
value, repeated interpolation at exact UTF-16 offsets, repeated equal actions
and chained references. Each of the 17 producers has a distinct UUID. Every
action, parameter, value type and workflow header was compared with the
existing independent oracle and the retained native encoding specimens.

This does not add a remove operation, URL normalization, a dynamic mode
argument, dictionary-valued URL input or support for arbitrary globals.
A third argument and a structured URL are rejected by the original compiler.
The existing bounded wire verifier also rejects the unsupported
`ShortcutInput` reference and the original upstream `editEvent` URL shape.
The upstream baseline still writes the URL into its StartDate key; the
external component uses the native URL key without modifying upstream.

## Two distinct compiler producers

Both producers use the original upstream source
`electrikmilk/cherri@bcc0095754e2cc0baaeb4d93dae172b8153b4716`,
tree `4fe9fbc8c742aaf01d6ec8193d9be708fb1de7b5`.

| Producer | Binary SHA256 | Observations used here |
| --- | --- | --- |
| Historical ARM64 | `f1f4396d8e45479b323ad63247f49bd28f0e50a6cd79f1f435f3e392fcf4bec5` | The previously successful acceptance artifact, plus the retained failed baseline attempt |
| New local linux/amd64 | `a3a3a3a3e814f0e1b24761bf5e95e597b477bbeb274b1c29c415ad6e55be8f09` | The corrected baseline and the three previously unexecuted boundary fixtures |

The first batch remains **FAIL**: acceptance compiled successfully, then the
baseline stopped at an incorrectly double-quoted include. That failed
attempt and its original bytes were not rewritten. The source checkpoint
corrected only the include quote for the later baseline.

The historical acceptance was not compiled again. Four calls ran once on
the new binary: `original-event-url` exited 0, `reject-extra-mode` exited 1,
`reject-structured-url` exited 1, and `shortcut-input` exited 0. The negative
cases produced the expected original diagnostics and no shortcut artifact.

The result therefore covers five distinct fixture identities using six
historical-plus-new compiler calls, including one retained parser failure.
It is not one successful five-case batch, and the old ARM64 continuation
runner was never executed on the new architecture or modified to accept it.

## Exact source build and verification

The local build materialized all 112 upstream files from their exact Git
blobs and verified the canonical commit and full tree. Its ordinary checkout
had no external object alternates and remained clean. Go 1.24.13 built it once;
embedded build information reports `vcs.modified=false`, the exact upstream
revision and `GOARCH=amd64`.

The only missing build dependency, `howett.net/plist@v1.0.1`, was downloaded
from the Go module proxy and checked against both hashes already present in
the original `go.sum`. Neither module file changed. The actual build used
`go build -p=1 -mod=readonly -buildvcs=true -o <new-binary> .`,
with the existing local Go caches and automatic network/toolchain downloads
disabled. Its observed 3.21-second build is not a compiler-performance
comparison.

A separate external driver reused the existing process lifecycle helper,
copied the four exact fixture sources and the module into a new private
output directory, and invoked the binary with the source as the first
argument followed by `--no-ansi --skip-sign`. Each call had an owned process
group, a bounded timeout and complete original streams.

The artifact qualification authenticated both producer receipts separately.
It reused the unchanged initial-receipt verifier, strict whole-graph
comparison and native wire gate. All **11 existing method identities passed
once in original-artifact mode**; their earlier synthetic-only run is
separate evidence. All 18 source/native-evidence bindings and all 33 retained
files from the two compiler batches remained byte-exact before and after.
The previously successful 17-action artifact is still
`3686901fd83bffad021b3a3cf67ef4b8e9342eed9dd69b98f463fe81a785cf69`.

## Original evidence and scope

| Evidence | SHA256 |
| --- | --- |
| Retained historical failed batch | `17fceb5119ce2ff129986d4bb568e3209773ef21d8a41da2770855dd4361c90d` |
| New original-source build | `98573d54cc3d17739062d77e24c8cebf4400fc2c0dc00d2815971644c50460c3` |
| Four actual local compiler calls | `3941187d4e15896b1425f006da49f87600f5e1eacb3c868562049cb649055974` |
| Two-producer graph and 11-method qualification | `432bfb47c5c7689d326f32513223526341380888c8b749a29ab608752aa20732` |
| Independent source/build/runner review | `006337d6a1ccad6de84c7ae1b971e42345638e98a84d0780a79b73ec776a6296` |
| Independent artifact-qualification source review | `1e173adb0867aeda9ce184511bfb28f6de6ed54100062d48e6765e8209b49f5a` |

The independent original-output review also closed without a finding:
`2b2850cff46f599a6a64c0f545ff529bb9fa008f7ba61db2659582be3b380d9f`.
It reparsed the original graphs and streams without invoking the compiler or
test code. A private archive containing 76 retained files, including the
distinct compiled producer, plus one inventory was byte-verified and saved.
Its SHA256 is
`21307513d536213199ce06f8c8d0997e4943c9f9dd16b7347e4aa63db7f18063`.
The companion verification record identifies this custody. This publication adds authored summaries;
raw process records, operational paths and review scripts remain private.

No compiler semantics, output mode, Nothing behavior, live installation,
signing pipeline or Apple runtime changed. No Calendar/Reminders action was
executed. Physical iPadOS acceptance, signed native execution, the remaining
15-action obligations and complete Apple Actions Pack parity remain open.
