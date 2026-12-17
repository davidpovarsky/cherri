# Cherri CLI compatibility

Run scripts/build-cherri-compilers with a new output directory and Go 1.27.
The resulting cherri command retains the original V2 compiler and its authored
workflow checks by default. To compile official 2.4 language input, pass
--compiler=upstream-2.4 first. Do not interchange the two action catalogs.
No automatic fallback occurs after a failed parse.

compat/cherri-2.4 is electrikmilk/cherri c50f7fca4ad075878e4c52cba999b7328ad432ae
with its license and test suite. CLI fixtures run in subprocesses
because parser declarations and options leak across test cases. The round-trip
suite uses the current math fixture instead of the absent calc fixture. The paired CLI adds --unsigned-output=FILE to create an
exclusive new staging file with --skip-sign. This keeps the Skill from
writing signed or unsigned artifacts beside official source. Ordinary
invocations retain the upstream output behavior.

With V2 installed and CHERRI_UPSTREAM_BIN set to the absolute path of
the resulting cherri-2.4 executable, run
sh skills/cherri-shortcuts/scripts/test-compiler-pair.sh to exercise both
compilers and the shared V2 document verification gate.

## Get Shortcuts

This fork extends the 2.4 Shortcuts include with the same optional text
argument as V2. `getShortcuts()` omits `Folder`. A literal such as
`getShortcuts("קיצורים שלי")` writes a folder object with a `DisplayString`.
For a known ID, use `getShortcuts("lumen", identifier: "…")` in V2 or
`getShortcuts("lumen", "…")` in Legacy and 2.4. An empty identifier removes
the optional `Identifier` when renaming. Do not supply an identifier alone.

The macOS 27 picker accepts both named object shapes. Actual resolution of
renamed, deleted or duplicate folders still requires device testing. Historical
scalar folders and unknown object shapes use raw import. The 2.4 fallback is
limited to JSON-compatible values. Use V2's lossless import for other plist types.

## iOS editor

Use ios/scripts/build_cherri_core.sh with the Go 1.27 guest toolchain available.
The editor defaults to V2. Select Cherri 2.4 (unsigned) for a single-file
official build. Automatic mode does not select 2.4. The embedded WASI guest
uses the official parser and action definitions with no mounted directories,
environment, network, package manager, or signing service. Only embedded
standard includes are supported. Each invocation has fresh memory, a 15 s
timeout, 128 MiB linear memory, 1 MiB source and 16 MiB plist limits.
The official mode does not expose V2 source maps, formatting, or native edits.

Run the linked Swift probe from the repository root after building CherriCore
with an owned, booted simulator UDID in SIMULATOR_UDID.

```sh
SLICE=.build/ios-cherri-core/iphonesimulator-arm64
xcrun --sdk iphonesimulator swiftc -parse-as-library -target arm64-apple-ios17.0-simulator \
  -sdk "$(xcrun --sdk iphonesimulator --show-sdk-path)" -I "$SLICE/Headers" \
  ios/CherriApp/Compiler/*.swift ios/CherriApp/Editor/CherriEditorBuildRequest.swift \
  ios/scripts/verify_compiler_pair.swift "$SLICE/libCherriCore.a" \
  -framework Security -framework CoreFoundation -framework SystemConfiguration \
  -lresolv -o .build/verify-compiler-pair
xcrun simctl spawn "$SIMULATOR_UDID" "$PWD/.build/verify-compiler-pair"
go test -tags=cherri24 -run '^TestOfficial24MobileIsolation$' .
```
