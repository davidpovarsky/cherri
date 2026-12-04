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

From a checkout containing this command and its pinned sibling runtime files:

```sh
python3 -I -B tools/pure-pack-consumer/compile_pack.py \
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

Source and focused verification are being prepared. No consumer runtime result is
claimed until `qualification.json` records the original execution receipts and
independent review. The planned qualification uses three new authored jobs once:
a local-include/mixed-setter success, a dynamic Priority value which Pure compiles
but the bounded guard refuses, and an original compiler error. The previous output
must remain exact in the latter two cases. Focused synthetic boundary tests reuse
the real package/filter/workflow guards but do not claim producer acceptance.

The original Pack suites, individual component suites, 22-method composition
qualification, signing, installed-wrapper deployment, native Apple execution,
iPadOS, all 15 Go-only actions and the broad action matrix are not rerun or closed
by this consumer scope.
