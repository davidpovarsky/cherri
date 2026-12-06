# Composed Pure Pack consumer

This opt-in command stages an authored Cherri project with the already composed
Apple Actions Pack, invokes the original Pure compiler once, validates the whole
unsigned document, and atomically replaces a requested output with the bytes that
passed validation. The original Pack wrapper remains unchanged and still expects
20 modules. This command consumes the separately verified package containing 30
modules and 16 bounded setter profiles.

The implementation is an adapter around existing code. It does not implement a
compiler, serialize a replacement Shortcut, filter the action graph, install a
service, change a launcher, sign an output, or run Apple actions.

## Pinned inputs

`consumer.lock.json` fixes the accepted package manifest, original producer and
reused runtime files. The package is the deterministic 70-file result of
`tools/pure-pack-integration`, whose source implementation is
`8f9be67d7803768e66f5a805bca52e89ee0a9e95` and closed delivery is
`e58e8e46df64b485c9c25f97e5498f023747e261`. Its manifest SHA-256 is
`983057c2f80ed9522829f5a0a1716e63dacd0b6c265291d4511f272ba0f935d9`.

Use the [composed package assembly instructions](../pure-pack-integration/README.md)
to produce that immutable package from its pinned original inputs before invoking
this consumer. The consumer consumes the existing package; it does not regenerate
or install it.

The qualified producer input is the separately built, unchanged public Pure
source `bcc0095754e2cc0baaeb4d93dae172b8153b4716`, tree
`4fe9fbc8c742aaf01d6ec8193d9be708fb1de7b5`, with 112 tracked files. The Linux
amd64 binary is 20,085,218 bytes, SHA-256
`a3a3a3a3e814f0e1b24761bf5e95e597b477bbeb274b1c29c415ad6e55be8f09`.
The existing build receipt is pinned separately. This adapter neither rebuilds
that producer nor attributes its output to the historical ARM64 binary.

The ordinary source checkout, its remote/commit/tree, all tracked bytes and modes,
absence of alternates and local changes, binary, build receipt, package membership
and checksums, and reused runtime bytes are verified. A different producer or
package release requires a separately reviewed lock update; changing a path does
not change these pins.

## Use

Keep the authored project in its own directory beneath an explicit jobs root.
The entry must include the real package index exactly once:

```cherri
#include 'apple-actions-pack-index.cherri'
#include 'parts/values.cherri'

const changedTitle = pureSetEventTitle(event, "Consumer {label}")
nothing()
```

`parts/values.cherri` is an ordinary captured local include. The entry and all
authored project files are copied byte for byte. The adapter reserves the index
and `modules/` namespace, places the entry beside the index in a new stage, and
copies the original package DSL there. This is required because original Pure
resolves nested includes against the main source directory. The complete package,
including its original verifier files, is retained separately in the evidence
directory.

Use a Linux Python interpreter exposing `os.memfd_create`,
`os.MFD_ALLOW_SEALING`, `fcntl.F_ADD_SEALS`, `fcntl.F_GET_SEALS` and the four
file-sealing constants. The qualified execution used the existing system Python
3.13.5 at `/usr/bin/python3`. The initial default Python 3.12.16 did not expose
those `fcntl` constants and was refused before any compiler call. No constants,
service code or compiler bytes were patched to make that attempt proceed.

From a checkout containing this command and its pinned sibling runtime files:

```sh
/usr/bin/python3 -I -B tools/pure-pack-consumer/compile_pack.py \
  --package /absolute/path/to/verified-composed-package \
  --producer-root /absolute/path/to/original-pure-producer \
  --build-receipt /absolute/path/to/original-build-receipt.json \
  --jobs-root /absolute/path/to/jobs \
  --source /absolute/path/to/jobs/my-project/main.cherri \
  --output /absolute/path/to/results/my-project.shortcut \
  --evidence /absolute/path/to/evidence/new-attempt
```

The producer root contains the ordinary `src/` checkout and `bin/cherri`. The
output parent and evidence parent must already exist. The evidence directory must
be new and separate from all protected inputs. The output must be outside the
authored project, package, producer, consumer checkout and evidence trees. The default
compiler timeout is 30 seconds; the explicit supported range is 1–90 seconds.

No source line is inserted, removed or normalized. A missing explicit index
include, a colliding authored index/module, duplicate or uncaptured include,
symlink or unproven external input is refused. The adapter does not silently
remove an authored `actions/...` include already included by the Pack.

## Publication and failure contract

The existing service 1.0.2 supplies project capture, ordinary checkout verification,
the sealed executable descriptor, owned process-group timeout/cancellation and
the unsigned filter gate. The original Pure compiler runs with `--no-ansi`,
`--skip-sign` and `--no-toolkit`. Only its complete emitted unsigned file is then
passed to the existing composed workflow validator. All action order, UUIDs,
parameter scalar types and the original parameterless Nothing representation stay
as emitted. The output is never reconstructed from the validation result.

The command requires exactly one new unsigned artifact in its private stage and
checks that every staged input remains unchanged. It validates the retained byte
snapshot, verifies package/source/producer/runtime inputs again, and writes a
prepared publication receipt before replacing the destination. Compiler errors,
timeouts, cancellations, validation failures, changed inputs and prepublication
I/O errors leave the previous destination bytes intact.

A persistent empty `.NAME.pure-pack-consumer.lock` beside the output prevents
concurrent cooperating consumers from using different lock inodes. A changed
destination is refused rather than overwritten. This is an application-level
single-writer contract; it is not a sandbox against another process with the same
user's authority to replace arbitrary private files. The command signals only
the process group created by the existing owned-process helper.

The replacement itself is one same-directory atomic rename from a fully written,
flushed temporary file containing the validated snapshot. The destination's bytes
are read back. A receipt or directory-sync error *after* the rename cannot honestly
be described as a rollback: the report keeps `publicationCommitted: true`, returns
a failure code, and identifies the already published artifact. A prepared receipt
alone records readiness, not publication success. No prior evidence file is
overwritten to conceal that distinction.

An attempt is counted separately from a compiler child proven by the existing
process receipt. Missing dispatch custody remains unknown. Likewise, if an
interrupted rename cannot be classified from its owned inode, publication remains
explicitly unknown rather than being reported as an uncommitted failure.

## Deliberately bounded inputs and validation

Original Pure can automatically load root `info.plist` packages, read arbitrary
paths through `embedFile`, and use the host ToolKit database through `#import`.
Those inputs are outside this consumer's captured-project contract. This release
refuses `info.plist`, the authored `packages/` namespace, `#import`, and `embedFile`.
The last two checks are deliberately conservative and also reject those spellings
inside comments or literals. Local include paths must be literal, single-line raw
strings naming captured `.cherri` files. Original embedded `actions/...` and
`stdfunc` remain available where they do not collide with package includes.

The inherited filter guard remains in front of composed validation. Complex
predicates, compound AND/OR groups and dynamic filters remain unsupported; this
consumer does not turn their malformed output into an accepted package result.
The composed validator proves the existing bounded setter contracts and their
document-wide producer/reference constraints. It does not validate every parameter
of every other action, evaluate dynamic runtime values, or prove that synthetic
Calendar/Reminder strings are actual native objects.

## Verification status

The original system-Python continuation completed three actual compiler jobs
once, followed by 24 distinct focused methods: 21 synthetic boundary controls
and three checks of those retained original outputs. All 24 passed without skips.
The successful source used a real local include and four composed setter profiles.
Its complete seven-action document, six producer UUIDs, five backward references,
typed parameters and retained baseline header matched the expected graph. The
UTF-16 attachment at `{9, 1}`, decomposed location text, raw URL and omitted
Nothing parameters were preserved.

| Case | Original compiler exit | Consumer exit | Destination outcome |
| --- | ---: | ---: | --- |
| Local include and mixed setters | 0 | 0 | Published the validated 6,018-byte snapshot |
| Dynamic Priority value | 0 | 1 | `E_PRIORITY_VALUE`; previous 37 bytes preserved |
| Unknown action | 1 | 1 | `E_COMPILER_FAILED`; previous 35 bytes preserved |

The successful destination, retained unsigned artifact and validator input have
the same SHA-256, `b5f4cd8c9255cc94c35c8b9775e29e0870324d24457e34b6d25e986b8373f9cb`.
The other two consumer receipts remain failed receipts; their expected refusal is
part of the passing qualification, not a successful publication.

The first qualification remains a failure. It stopped at the existing sealed-FD
capability check with zero compiler attempts, zero compiler calls and zero test
methods; its previous 28-byte output stayed exact. The later continuation used a
different, explicitly pinned existing interpreter and a new output directory.
All 114 files from the first attempt, its source/recipe/receipt bindings and the
original failure were retained. Thus there were four consumer invocations in
total, exactly three actual compiler calls, and one 24-method run. No completed
producer job or accepted test cohort was replayed.

The qualification retained all 16 direct inputs, 70 package files, 112 original
producer source files, the original compiler binary and system interpreter, and
all 122 bound earlier-attempt records unchanged. All four process groups—the
three compiler children and focused test process—finished without timeout,
cancellation or cleanup signals.

Independent source, continuation and original-output reviews are recorded in
`qualification.json`. The output review checked 1,182 conditions across 676 files,
including the 16 original continuation streams, without rerunning the component.
The owner verified a private archive of 561 originals plus its inventory and
received provider confirmation for that exact archive. Canonical implementation is
`374c24ddd9ee4960215777349449e52708b703f2`; its exact nine source/fixture/summary
files were verified in the complete 8,934-leaf Git tree. Publication and archival
custody are owner verification, separate from independent execution review.

The original Pack suites, individual component suites, 22-method composition
qualification, signing, installed-wrapper deployment, native Apple execution,
iPadOS, all 15 Go-only actions and the broad action matrix are not rerun or closed
by this consumer scope. These are unsigned compile/wire and local publication
results; synthetic Calendar/Reminder strings do not establish native object
validity or runtime behavior.

## Current composed action release

The current lock selects the 38-module, 105-file package with 17 setter dispatches, 18 setter authoring callables and 29 extension native action identities. It adds the accepted Images, Duration units, Trello, Evernote, WordPress, Instapaper/Tumblr, Mail and Maps profiles through the existing assembly and consumer. `compile_pack.py` and the original Pure service implementation are unchanged.

The former Linux binary/build receipt could not be recovered through the available bounded custody checks. This release therefore pins a new isolated Linux build of the exact original 112-file Pure source, with no source or dependency-version changes: Go 1.24.13, binary SHA256 `94fdb705085ff9f027b5682ce7a8501ec28066f01eb4861fe81e4ba66b0ff33b`, build receipt `9f42200636912e30f66411ffa93add403fbdc74d3a7485d3da2c3aa51f5fb0cf`. It does not claim the previous binary identity or inherit its producer-specific acceptance. The actual new consumer compilation binds this producer to the current package.

Put an authored project **inside the selected jobs directory**. Include `apple-actions-pack-index.cherri` exactly once in its entry. Keep the package immutable; the consumer captures the authored project and package into its own evidence area. A normal invocation is:

```sh
python3 -B tools/pure-pack-consumer/compile_pack.py \
  --package /path/to/verified-package \
  --producer-root /path/to/original-pure-linux \
  --build-receipt /path/to/original-build-receipt.json \
  --jobs-root /safe/jobs \
  --source /safe/jobs/my-project/main.cherri \
  --output /safe/published/workflow.shortcut \
  --evidence /safe/evidence/new-unique-run \
  --timeout 30
```

The new acceptance input in `fixtures/composed-actions/mixed` includes a real nested source file and all qualified action families. It is synthetic compile-only evidence; its entity placeholders do not represent valid provider objects. The exact original unsigned output was published successfully and all six selected negative inputs preserved the earlier destination. Twenty-one new portable methods compare the complete 101-action graph/header with strict scalar types and exercise the composition boundaries. Only the changed composition is newly tested; the previous standalone cohorts remain retained.

The [composition qualification record](../pure-pack-integration/composed-actions-qualification.json) preserves all eight actual calls, including one ineffective control, the source-location zero-call refusal, producer recovery/build history and the 21-method result. Native runtime/entity acceptance and installation are not implied by wire publication.
