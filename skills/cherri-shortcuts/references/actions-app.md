# Actions provider authoring

The Skill packages the same `tools/actions-app` implementation and reviewed
metadata used by the repository. It works from an unpacked source or runtime
package without a compiler checkout. Search and reference generation need
Python 3; compilation also uses the Skill's validated Cherri installation.

## Search before selecting

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" search --query 'Is Online'
sh "$SKILL_DIR/scripts/actions-app.sh" reference --query 'Location'
```

The first command returns JSON; the second renders a Markdown reference from
the same catalog. Both work without provider activation. Discovery includes
entries whose native descriptor or parameter encoding is unknown. Those rows
have `canInsert: false` and no insertion snippet; do not infer a call from a
Swift intent identifier. The catalog reports its source digests and counts.

The compiler's `catalog.sh` and action search remain the source of truth for
built-in actions. The separate Actions catalog does not change their inventory.

## Activate the intended target

Obtain a current inventory through the target device's authorized inventory
process. The shared producer supports Mac code-signature and Info.plist capture;
an iOS inventory must come from the actual iOS device. OpenMinis and the Skill
do not create or infer that inventory.

The current shared adapter requires explicit opt-in, Actions 4.0.1 with the
reviewed bundle/team identities, the intended platform and numeric OS version,
an observed Info.plist digest and an inventory no older than one hour. A Mac
record cannot activate iOS. Refresh expired evidence; do not edit its timestamp
to make it current. Keep the inventory outside the distributable Skill package.

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" search --eligible-only \
  --enable-actions-app --provider-state /private/path/actions-provider.json \
  --platform macos
```

This returns only currently eligible rows. Availability and authoring status
come from the shared producer, including platform exclusions and missing
parameter-wire evidence. A successful metadata search does not prove native
execution or a compatible installed provider beyond the supplied inventory.

## Select a named call and compile

Use an exact `cherriName` or Shortcut action identifier from the search result:

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" snippet appActionsIsOnline \
  --mode v2 --enable-actions-app \
  --provider-state /private/path/actions-provider.json --platform macos
```

The JSON result contains `insertionSnippet`, the corresponding declarations,
and `standaloneSource` for a complete one-call source. All three come from the
same reviewed authoring definition. Inserting the named call alone does not add
a built-in action to Cherri or the native editor.

For a larger source, write the returned call alongside normal Cherri code, then
use this wrapper to supply the provider declarations and validate the compiled
descriptors:

```sh
sh "$SKILL_DIR/scripts/actions-app.sh" compile source.cherri \
  --output output.shortcut --mode v2 --enable-actions-app \
  --provider-state /private/path/actions-provider.json --platform macos
```

The wrapper resolves the same validated compiler as `build.sh` and calls the
existing Actions compile adapter. It prepends the shared declarations, compiles
unsigned, and checks each emitted Actions descriptor against its original.
Do not also paste generated declarations into a source compiled by this route.

Alternatively, save `standaloneSource` exactly and compile it with ordinary
`build.sh --unsigned`; that source already contains its declarations. Select
`--mode legacy` explicitly when Legacy is required. The Actions wrapper defaults
to V2, matching the Skill's normal authoring workflow.

Compilation does not sign, import or run the Shortcut. Preserve the normal
explicit signing and target-device validation steps before claiming runtime
success. The native iOS palette needs its own real provider inventory and an
integration that inserts the declaration context with the call; an exported
catalog alone does not establish that native integration.
