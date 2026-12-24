# Cherri CLI compatibility

Run scripts/build-cherri-compilers with a new output directory and Go 1.27.
The resulting cherri command retains the original V2 compiler and its authored
workflow checks by default. To compile official 2.4 language input, pass
--compiler=upstream-2.4 first. For official 3.0 input, pass
--compiler=upstream-3.0. Do not interchange the action catalogs or languages.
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
compilers and the shared V2 document verification gate. For 3.0, set
CHERRI_UPSTREAM_BIN to cherri-3.0 and pass 3.0 to the script.

compat/cherri-3.0 is electrikmilk/cherri 3c2294752c0ae0aabc6931de86c45c741c9079e8
(main, 16 commits after tag v3.0.0) with its license and unmodified test suite,
which already runs each CLI case in its own process. The tagged release is not
used because it writes five actions wrongly: setFocusMode, openRemindersList,
combineImages, getFileDetail and the Personal Hotspot actions. It still reports
version 3.0.0. It has the same adaptations as 2.4. It was added without an
upstream parent commit, so the merge base with upstream is unchanged.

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
go test -tags=cherri24 -run '^TestOfficial' .
```

A build embeds one official version. The cherri30 tag embeds
.build/ios-cherri-core/compiler30.wasm, built from compat/cherri-3.0, instead of
2.4, and the other version is refused rather than substituted:

```sh
(cd compat/cherri-3.0 && GOWORK=off GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 \
  go build -mod=readonly -trimpath -ldflags='-s -w' \
  -o ../../.build/ios-cherri-core/compiler30.wasm .)
go test -tags=cherri30 -run '^TestOfficial' .
```
