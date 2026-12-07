# Function-body preview source map, version 3

This component extends the original Cherri compiler's source-backed parameter
editing to direct authored calls inside current-document user functions.
Compilation, function dispatch, the native workflow and existing version 1/2
behavior continue through the original implementation.

The capability is explicit: request `previewSourceMapVersion: 3` with
`mode: "v2"`. Version 3 does not become the default. No Swift consumer,
C export, native library, action definition, parser, function lowering or
serializer is replaced by this component.

## Implemented source ownership

Version 3 includes the existing authored top-level and nested control-call
coverage and adds direct function-body call statements, binding values and
direct return calls. Eligible control bodies include If/Else/Else-if, Menu,
Repeat and For, including control expressions used by a binding or return.

Each new function entry identifies the actual original declaration and direct
call. Its optional `function` field contains the declaration name and original
UTF-8 byte range. This distinguishes parameter provenance inside a function
from ordinary top-level source.

The compiler captures original FunctionDecl and CallExpr pointers and spans
before module resolution or analysis can expand the program. It revalidates
that the original program, declaration, body, name, span and call ownership
remain unique after analysis. Equal offsets on a clone confer no ownership.
Removed, moved, duplicated, renamed or foreign identities remain read-only.

The original canonical action append and parameter writer still establish the
join to the final native action. Only their existing supported primitive
argument-to-wire writes are admitted. The extension does not derive a source
join from an action label, native index, UUID, plist tree or heuristic count.
If a call reports multiple emission candidates, version 3 drops that source
origin instead of selecting one arbitrarily.

The original function dispatcher lowers a function body once. Calling that
function twice does not manufacture two editable copies of its source. Actual
qualification covers repeated calls, named/default parameters, returns,
bindings, recursion, multiple functions and a Hebrew function name.

## JSON and C bridge contract

The existing exports remain `CherriCompileDocument` and
`CherriEditPreviewSource`. Both forward to the original JSON implementation.
The existing `CherriFree` ownership rule is unchanged.

This source is an actual retained fixture:

```cherri
function helper() -> Void { wait(11) }
helper()
wait(9)
```

The unchanged compile envelope accepts the explicit capability:

```json
{
  "source": "function helper() -> Void { wait(11) }\nhelper()\nwait(9)\n",
  "name": "FunctionOrigins",
  "mode": "v2",
  "buildProfile": "debug",
  "signed": false,
  "previewSourceMapVersion": 3
}
```

The existing optional `document` identity/revision is supported. A nil document
remains valid and grants no new local-resource authority.

The actual function entry in the retained version 3 response is:

```json
{
  "actionIndex": 21,
  "actionIdentifier": "is.workflow.actions.delay",
  "callStart": 28,
  "callEnd": 36,
  "parameters": [
    {
      "wireKey": "WFDelayTime",
      "argumentStart": 33,
      "argumentEnd": 35
    }
  ],
  "function": {
    "name": "helper",
    "declarationStart": 0,
    "declarationEnd": 38
  }
}
```

These indices describe this exact fixture and compiler output, not a general
numbering rule. The workflow has 32 native actions, including the original
function dispatcher. Generated dispatcher actions receive no invented origin.

An edit request must echo `previewSourceMapVersion: 3`, the entire unmodified
compiler-owned map, matching original source/plist, actual mode, name, profile
and optional document identity. It selects the existing action index and wire
key and supplies a new source expression. A version 3 map is not accepted
through a default or version 1/2 edit request.

The existing source, plist, document, profile, action-count, action-identity,
wire-key, scalar, ordering and integrity checks remain mandatory. Version 3
also rejects repeated call ranges and invalid function-owner bounds. The edit
service reparses the source, requires exactly the declared function and direct
call, and delegates its exact call slice to the unchanged argument/replacement
validator. Only that argument is spliced; comments, whitespace, Unicode, CRLF
and a missing final newline remain intact.

The digest detects accidental corruption; **it does not authenticate a hostile
direct C caller**. Consumers must obtain the map from the original successful
compiled response, never from a rendered card, external message or a plist
reconstruction.

## Compatibility and exclusions

| Request | Result |
| --- | --- |
| Missing/zero/one map version | Original version 1 path |
| Version 2 with explicit V2 mode | Original control-body path; functions remain excluded |
| Version 3 with explicit V2 mode | Original paths plus qualified function-body parameter origins |
| Version 2 or 3 with Auto/Legacy/empty mode | Rejected; no plist or source map |
| Unsupported integer, fractional, string or Boolean version | Rejected |
| Function-owner metadata in a version 1/2 map | Rejected |
| Function body selected without its owner metadata | Rejected |
| Changed or duplicated declaration/call ownership | Rejected; source preserved |

The optional field is omitted from all version 1/2 entries. Three original
baseline version 2 full response JSON files are byte-identical to their
candidate counterparts. Default/version 1 bytes and original Legacy/native
bytes/AST-index behavior are covered by the retained compatibility cohort.

Imported functions, copy expansions, callback/scoped blocks, nested argument
expressions, function default expressions, raw actions, macros, generated
producers and function-invocation machinery remain unmapped. A direct function
call does not bypass the original parameter writer's restrictions.
Dynamic/unsupported values remain read-only.

No original function semantics, name resolution, argument dispatch, module
loader, registry, lowerer, codec or C ABI is changed.

### Native consumer handoff

The native application still requests version 2. This component does not
silently activate version 3.

A future native integration must decode the owner, request and echo version 3
explicitly, retain all document/build/source/plist guards, and qualify the
actual C archive and native parameter transaction. Parameter edit authority
is not structural edit authority.

**Structural consumers must continue rejecting function-body entries and
regions containing them until a separate function-aware structural proof is
qualified.** A generic map-version allowlist must not automatically admit
function moves, deletions or duplication. No such structural capability,
UI interaction or native adoption is claimed here.

## Actual execution and evidence

Base: qualified PR32 `3a67e1c622f27923df09487dbd97cf7e38f9f9f2`.
Branch: `next/compiler-function-origins-4343abda`.

The change has four new production helpers and three bounded shared hooks,
plus five new test files. The existing nested-map test changes only its
invalid-version fixture from 3 to 4 because 3 is now explicitly supported;
every old assertion remains.

The cohorts used the original Go compiler and production mobile/service paths
on Linux, Go 1.24.13, sequential package execution and bounded timeouts.
No reviewer executed tests.

| Original cohort | Named RUN | PASS | FAIL | Exit | Scope |
| --- | ---: | ---: | ---: | ---: | --- |
| baseline01 | 4 | 0 | 4 | 1 | Three valid v2 function fixtures compile; new v3 requests rejected |
| candidate01 | 4 | 4 | 0 | 0 | The same three unchanged acceptance cases |
| candidate02 | 96 | 96 | 0 | 0 | Additional syntax/identity/service/control/return/exclusion/corruption boundaries |
| compatibility03 | 37 | 37 | 0 | 0 | Original v1/v2/Legacy compatibility |

Acceptance is **137 distinct incremental named identities across 21 top-level
methods: 100 new plus 37 original compatibility identities**. This is not one
137-test invocation. Counts include parent methods and their subcases.

Original failures, commands, logs and source archives are retained. No
production repair or new-test oracle correction was needed after candidate01.

Twelve actual source/edit fixture pairs compile through the original producer,
obtain v3 provenance, apply an exact argument edit and recompile. They compare
the complete typed native workflow after changing only the selected scalar.
Their retained plist outputs were additionally inspected recursively without
another compiler invocation. Each unedited v2/v3 pair has identical plist
bytes.

The manifest binds all 13 source/test inputs. Eleven protected original files
equal the base byte-for-byte: AST, original v1/v2 visitor/capture/edit helpers,
lower.go, canonical backend, mobile compiler/document context and compile
options. All seven production inputs are identical across accepted cohorts.

| Evidence | SHA-256 |
| --- | --- |
| Frozen manifest | `e23dda0277ac90cca1f150740baa47b5b68c0384055a4c8828b5bc572b3db196` |
| Frozen source archive | `541be4fce08fb1a47f46e2ed25f9621d3ee35986dc9cfb56dd4a99972459a2a1` |
| Qualification | `e4e98e163bcb3bfdbb2e42b4919d46f92ba5bdd56e8ca06b246aed4e481f3022` |
| Accepted identities | `3b6af0a384094476d610d55dc3a3e78e6dc9c5bdd5f2f8833a21485c2efde10f` |
| baseline01 raw JSONL | `91e494e70331d0d146a8723ceac27aa1e49c45fd4d3bb6ce507ee1723387b46a` |
| candidate01 raw JSONL | `4fe584157269fe09c0d4186b4609eef89d5633d1f17e40803a9807274156658b` |
| candidate02 raw JSONL | `631f7072baf2e9a5bcce9bb7515becbcd5a46afdb69492b71129b7275e54d780` |
| compatibility03 raw JSONL | `db3c059d0b86ed92e813df382e841c3150c0d9cb65289b502f3635ee7c80bef9` |

Delivery metadata records the exact product commit, independent peer receipt
and closed originals archive. The full source/tests/retained responses are
artifacts; this README states their bounded interpretation.

## Remaining acceptance

This component establishes Go production source mapping and parameter editing.
An iOS C-archive build, Swift adoption, native UI, Apple Shortcuts/provider
execution, signing, TestFlight and full 56/179/performance/integration gates
were not executed by this lane. Primary ownership reservations and the
original acceptance requirements remain unchanged.

## Published component custody

Product commit: `4e60318efc0f7bd29973cf8e82aa57e43950e232`. Independent source/evidence peer accepted
without executing any compiler or tests. Its original receipt is
`independent-review.json` (SHA-256 `bcffe65aab645f79f1a1283c35b704ea5b734fe1c18e2b78902e17ea5e6245d1`).

`originals.tar.gz` contains 134 regular members (133 original artifacts
plus its manifest). Every archived member was restored and rehashed byte-for-byte.
Archive SHA-256: `6a47741021ca10aaf283d3a4b35bd7d12f4f14c315491f0ff7b9ef1624b3f9d2`.

The closed archive preserves the original failing baseline, all three accepted
cohorts, exact producer source, source archives, full synthetic responses/plists,
original compatibility inputs, independent peer and publication preflight.
`delivery.json` and `originals.manifest.json` bind the complete custody.
