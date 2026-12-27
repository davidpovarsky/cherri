---
name: cherri-shortcuts
description: Create, inspect, compile, sign, import, decompile and repair Apple Shortcuts with the real Cherri CLI. Use when building a Shortcut or native automation trigger, editing an existing shared plist or unsigned .shortcut, translating requirements into Cherri, discovering actions or glyphs, diagnosing compiler errors, or preparing a signed deliverable. Includes the preserved-original import, edit, compare and sign workflow. Intended for Open Minis, iSH, Alpine or POSIX agent environments.
---

# Cherri Shortcuts

Use the real Cherri CLI as the source of truth. Do not hand-author Shortcut plist when Cherri can express the requested workflow.

## Merge unsigned shortcuts

Use a compiler with `merge --help`. Check each input alone, then check the complete set. Use a fresh output path. The examples assume explicit approval for the named modules. Omit `--allow-shared-input NAME` unless the user approved that module. Never infer approval from a refusal. Every SELF-CALL needs approval. Unapproved menu entries stop on shared input.

```sh
"$CHERRI_BIN" merge menu --check --json One=one.cherri Two=two.plist
"$CHERRI_BIN" merge embed --check --json --allow-shared-input Child --name Library Main=main.cherri Child=child.json
"$CHERRI_BIN" merge insert --check --json --allow-shared-input Extra --at start --if has-input Main=one.cherri Extra=two.plist
"$CHERRI_BIN" merge compare --json one.cherri two.plist
"$CHERRI_BIN" merge embed --allow-shared-input Child --name Library --output Library.shortcut Main=main.cherri Child=child.json
```

Check the completeness line and each input’s origins. INSERT runs the ordered batch with no input and restores the main result. For a marker use `--at after "exact comment"`. Review the JSON for refusals, external calls, sensitive actions and possible keys. SELF-CALL needs a stable installed name and transports only absent input or scalar text. Untrusted shared input can forge dispatch. Run `debug` on the unsigned result. See `docs/shortcut-merge.md`.

## Bootstrap

Resolve the skill directory, then run setup when Cherri is unavailable:

```sh
SKILL_DIR="${SKILL_DIR:-/var/minis/skills/cherri-shortcuts}"
sh "$SKILL_DIR/scripts/doctor.sh"
```

If doctor reports a missing compiler or docs:

```sh
sh "$SKILL_DIR/scripts/setup.sh"
```

`setup.sh` prefers a bundled Linux/ARM64 Cherri binary when present. Otherwise it installs the minimal Alpine build dependencies, clones Cherri, builds it once, and caches it under `/var/minis/cherri/`.

After doctor or setup succeeds, resolve the validated installation in the current
shell before using the direct CLI examples below:

```sh
. "$SKILL_DIR/scripts/common.sh"
. "$SKILL_DIR/scripts/installation.sh"
CHERRI_BIN=$(resolve_cherri_installation)
export CHERRI_BIN
```

The resolver verifies the compiler and migration tool against the pinned
compatibility manifest and their byte receipts; a missing or mismatched pair
must be repaired by setup before authoring.

## Create a new Shortcut

1. Translate the user's request into explicit Shortcut behavior: inputs, actions, control flow, outputs, share surfaces, and any app-specific dependencies.
2. Search before guessing action syntax:

```sh
sh "$SKILL_DIR/scripts/action.sh" "search terms"
```

For structured lookups (identifiers, parameter keys, enums, output types),
query the machine-readable action catalog instead of parsing docs by hand:

```sh
sh "$SKILL_DIR/scripts/catalog.sh" 'is.workflow.actions.alert'
```

For the optional third-party **Actions** app, use the same packaged catalog
adapter for search, eligibility and unsigned compilation:

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" search --query 'Is Online'
```

This search exposes observed metadata with insertion disabled. Follow
[Actions provider authoring](references/actions-app.md) to activate a current
target-device inventory, select an eligible named snippet, and compile it.
Keep Actions provider calls separate from the compiler's built-in catalog;
metadata or a Mac installation does not establish an iOS installation or native
execution.

3. Consult local documentation when syntax, types, includes, imports, signing, or decompilation is uncertain. Documentation comes from the platform docs repository (`CHERRI_DOCS_REPO`, default: the davidpovarsky/cherrilang.org fork; override in the environment if needed):

```sh
sh "$SKILL_DIR/scripts/search-docs.sh" "topic"
```

For an existing official 2.4 or 3.0 source only, use the paired build from
`scripts/build-cherri-compilers` in the fork and set `CHERRI_UPSTREAM_BIN` to
the absolute `cherri-2.4` or `cherri-3.0` path. The two versions accept different
languages, so name the one the source was written for. Keep the verified V2 installation in place. Use the official syntax and catalog for that
source. This opt-in supports unsigned compilation only. Keep native edits,
action discovery for V2, and signing on the default V2 route.

```sh
sh "$SKILL_DIR/scripts/build.sh" official.cherri staged.shortcut --unsigned --compiler=upstream-2.4
sh "$SKILL_DIR/scripts/build.sh" official3.cherri staged.shortcut --unsigned --compiler=upstream-3.0
```

4. Write a `.cherri` source file using Cherri Language v2.0:
   - Use `let` for immutable bindings and `var` for mutable variables. Never use `@variable` or `const` (legacy syntax will be rejected with `E_LEGACY_SYNTAX`).
   - Use `f"Hello {name}"` for string interpolation. Braces in plain strings `"..."` are literal.
   - Use 0-based indexing for lists (`list[0]`).
   - Do NOT use `#include` directives; all actions are in scope.
   - Use named arguments: `resizeImage(photo, width: 800)`.
   - Prefer standard Cherri actions over raw plist payloads. When an undocumented or raw plist action is strictly necessary, use `native.action(identifier: "...", parameters: {...})`.

5. Check syntax and types before building:
```sh
"$CHERRI_BIN" check source.cherri --json
```

6. Compile unsigned first while iterating:
```sh
sh "$SKILL_DIR/scripts/build.sh" source.cherri output.shortcut --unsigned
```

   Every build also debugs the whole Shortcut, without being asked, and writes
   `output.debug.json` next to the result: broken references and blocks, and a
   simulated run through every branch with the input and output of each step.
   Read it each time. Fix every `error`, look into every `warning`, and compare
   the outputs with what the user asked for. Values in ‹marks› can only come
   from a device; give samples and expected results with `--scenarios=FILE.json`.
   See [debugging](references/debug-logging.md).

7. If compilation fails, read the compiler diagnostic code (e.g. `E_UNKNOWN_ARGUMENT`, `E_ARGUMENT_TYPE`, `E_MISSING_ARGUMENT`), search the relevant action/docs, edit the source, and retry. Never claim success without a successful compiler exit.
8. For final delivery, sign explicitly through Cherri remote signing (Shortcuty Sign / HubSign) unless the user asks for unsigned output:
```sh
sh "$SKILL_DIR/scripts/build.sh" source.cherri output.shortcut --signed
```

   The signed build is clean: debugging calls are left out, and signing stops
   when debugging finds an error or a debugging action remains. For an unsigned
   delivery, pass `--unsigned --release` to get the same clean build.

9. Verify a signed result starts with `AEA1`. The build wrapper performs this format check automatically; it does not establish successful Apple import or execution.
10. Return both the `.cherri` source and final `.shortcut` when practical so the workflow remains editable and reproducible.

## Native automation triggers

For an automation request, inspect the pinned compiler's capabilities and search
the generated trigger reference before choosing a family, event or parameter:

```sh
"$CHERRI_BIN" --capabilities-json
sh "$SKILL_DIR/scripts/search-docs.sh" WFNotificationTrigger
```

Read the `triggers` entries and `triggerFingerprint` from that same compiler.
Use the named `trigger` declaration and typed parameter forms in the current
guide; do not substitute `native.workflow`, `rawPlist` or a preservation envelope
for a supported trigger parameter.

Use the family's witnessed native input only when the capabilities expose one.
For notification attachments, use `NotificationInput["Associated Content"]`
and keep the native content value until the requested action consumes it. Bare
property selection and explicit `.dictionary[...]` selection have different
meanings. Consult the generated reference for other native notification
properties instead of inventing names.

Select `platform: "macos"` explicitly for the documented macOS Date fields;
the host running the compiler does not select the target wire format. Preserve
an imported trigger's explicit UUID when editing it. Unsupported precision,
unknown fields and duplicate identities must remain errors or a separately
identified compatibility fallback, not a successful natural conversion.

When the user requests Legacy source, use the documented typed `#trigger`
directive with the real CLI's explicit `--mode=legacy` route. The standard
authoring/build wrapper remains V2 by default.

Complete local file, folder or disk selection in Apple Shortcuts on the target
device. Preserve Apple's consent and enablement steps. A signed AEA1 file, a
decoded plist or a rendered trigger card does not establish event execution;
verify the actual event and input separately before reporting runtime success.

## Edit an existing Shortcut (first-class workflow)

Treat requests like "edit this Shortcut", "modify this existing Shortcut",
"here is a plist", "change this action in my Shortcut", "add an action to
this Shortcut", or "fix this Shortcut and sign it again" as an
existing-Shortcut EDITING workflow — never merely as a file to inspect.

The user's iOS helper Shortcut shares the workflow plist (XML plist, binary
plist, or unsigned `.shortcut` whose contents are a workflow plist). The
plist is the source of truth. A JSON companion, if provided, is an optional
inspection aid only and is never required.

1. Pass the exact input path to `prepare-edit.sh` (an attached/shared file
   path works — do not invent a "latest file in directory" rule):

```sh
sh "$SKILL_DIR/scripts/prepare-edit.sh" INPUT_PLIST_OR_UNSIGNED_SHORTCUT [WORKSPACE_DIR]
```

   `prepare-edit.sh` requires a new or empty workspace, rejects signed `AEA1`
   input, preserves the original untouched, imports through the shared V2 hybrid
   route, and proves the generated source recompiles with every native field
   and decoded type preserved. Missing comparison support blocks acceptance. It never edits the source and never signs. On success it prints
   the original copy, editable `.cherri`, validation `.shortcut`, and
   workspace paths.
2. Read the generated `.cherri` source and understand the user's requested
   modification.
3. Use `action.sh`/`catalog.sh` before guessing syntax.
4. Edit ONLY the generated `.cherri` source. Prefer normal typed Cherri
   actions; preserve unknown/unsupported actions via `native.action(...)` when
   possible — never delete an unknown action just to make compilation easier.
5. Compile unsigned and fix any diagnostics:

```sh
sh "$SKILL_DIR/scripts/build.sh" WORKSPACE/source/shortcut.cherri WORKSPACE/builds/validation.shortcut --unsigned
```

6. Record the requested edit in `WORKSPACE/allowed-delta.json` before finalizing.
   Bind `originalSHA256` to the preserved original bytes. List exact native field
   paths and before/after values; never generate an authorization by accepting
   every observed difference. For a Text-field replacement, the policy shape is:

```json
{
  "schemaVersion": 1,
  "originalSHA256": "<SHA-256 of WORKSPACE/original/shortcut.plist>",
  "changes": [{
    "path": ["WFWorkflowActions", "0", "WFWorkflowActionParameters", "WFTextActionText"],
    "before": "Original text",
    "after": "Requested text"
  }]
}
```

   This is a contextual template: use the actual original hash, field path and
   requested values. Version 1 supports existing scalar field replacements.
   Aggregate replacement or action insertion/deletion requires a broader edit
   policy implementation and must not be silently authorized.

7. Finalize through the required comparison gate and existing signing service:

```sh
sh "$SKILL_DIR/scripts/build.sh" WORKSPACE/source/shortcut.cherri WORKSPACE/builds/final.shortcut --signed \
  --original=WORKSPACE/original/shortcut.plist --allowed-delta=WORKSPACE/allowed-delta.json
```

   The wrapper signs the exact verified unsigned bytes and preserves the
   original and previous delivery on failure. Missing comparison support or any
   unlisted metadata, identity, reference or typed-value change blocks signing.
   For a copied imported source, pass the original path explicitly. Without
   an original, signed builds require the canonical compiler to reject any
   native workflow provenance, including through local modules. Changing
   comments or formatting cannot turn an imported edit into a new workflow.

8. Verify the signed result starts with `AEA1` (the wrapper checks this).
9. Return BOTH the edited `.cherri` and the signed `.shortcut`. If anything
   could not be preserved exactly (unsupported action, lossy parameter),
   tell the user explicitly.

Known limits: direct extraction of signed `AEA1` Shortcuts is not supported
yet — use the extractor Shortcut / iCloud-link workflow to provide a plist.
Decompilation supports `--fidelity=lossless` (default for `cherri import`) and
unified `--fidelity=hybrid` (semantic decompilation + `#workflowheader` provenance +
fail-closed whole-workflow verification with per-action/region `native.action` /
`rawAction` fallback; `--fidelity=semantic` remains best-effort); a plist
structure Cherri cannot represent must be reported, not silently dropped.

## Local loop values and mutable aliases

Use the pinned compiler and its Language Guide for nested Lists, Maps, JSON null
and Optional values. Typed local loop sequences support immutable snapshots and
mutable declarations, branch and loop writes, matching mutable RHS values, direct
producers and `+=`. Inference uses actual source types; an empty value alone
does not establish an arbitrary element type. A later assignment does not change
an earlier immutable snapshot.

Use supported typed `count`, checked indexing and `for` consumers. Private
container carriers are an implementation detail, not a public native Dictionary
or a persistence format. Arbitrary native actions, implicit Previous, imports or
function boundaries do not gain conversion permission from a matching spelling.
Keep `none` distinct from present `false`, zero, empty text/collections and
JSON `null`. Do not widen to `AnyContent`, flatten a nested value, or substitute
a sentinel to suppress `E_TARGET_VALUE_SHAPE`.

Read [language and macro boundaries](references/language-boundaries.md) before
combining scoped macros, mutable containers or native output. Successful
compilation establishes a source/native-graph result; signed Apple execution
requires its own evidence.

## Debug logging and native object previews

In the Cherri compiler, `debugLog()` (and `debugLogPrevious()`) captures the
preceding native Shortcuts output without converting it to Text. Its optional
Boolean flags are `withDates`, `showLogs`, and `showLogsAsText`. `withDates`
captures `Creation Date` (`WFFileCreationDate`) adjacent to the native output
producer. Normal `showLogs` previews native objects; `withDates` + `showLogs`
adds `Repeat with Each -> Set Name(Creation Date) -> Quick Look` matching the
verified iPad-exported Shortcuts workflow. Only `showLogsAsText` converts
values for textual display. `showLogs` and `showLogsAsText` are mutually
exclusive.

Use documented V2 named calls such as:
- `debugLog(withDates: true)`
- `debugLog(withDates: true, showLogs: true)`
- `debugLog(withDates: true, showLogsAsText: true)`
- `debugTraceEvent(stage: "after", label: "step-1")` / `debugExportTrace(runId: "qa-run-1")` for opt-in QA structured trace snapshots.

Consult `references/debug-logging.md` and `docs/apple-runtime/cherri-debug/debug-native-object-preview-2026-11-12.md` before choosing flags.

## Maintenance

Refresh Cherri source/compiler and upstream docs only when needed:

```sh
sh "$SKILL_DIR/scripts/setup.sh" --update
```

Read `references/workflow.md` for the full decision tree and `references/openminis.md` for Open Minis/iSH paths, installation modes, and limitations.
