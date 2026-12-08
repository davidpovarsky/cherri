# Original SwiftShortcuts action card extension

Cherri continues to consume Aeastr/SwiftShortcuts at immutable revision
d95c0d5b6efaa5bbab7fc3ab5a8794f897ef384e. The upstream main revision was
identical when inspected on 2026-12-08. Its original MIT license is retained.

The original public ShortcutActionsView and FlowShortcutActionsViewStyle are
read-only displays. Their ActionBlockView is private, uses a partial upstream
name/icon map, hides end markers, and offers no parameter or drag interaction.
Using WorkflowAction alone does not embed this visual component.

The one-file patch exposes that original ActionBlockView and adds optional
title, icon, accessory, content and header-transform slots. The upstream flow
still calls the same component with its original initializer arguments. Cherri
calls it directly, supplies the existing shared Preview Shortcut presentation
and canonical catalog, and attaches native editing to the slots. No catalog,
compiler, workflow schema or renderer registry is copied into the dependency.

The header transform wraps only the icon/title area. Parameter fields and
action menus remain separate hit targets, preventing long-press dragging from
stealing text selection or menu interaction. The card's original rounded
material chrome and title/subtitle arrangement remain in the upstream source.

## Preparation and provenance

Run prepare_shortcuts_dependency.py after package resolution, and pass the same
--checkout or --checkouts path used by the build. --check-only verifies an
already prepared checkout without changing it. bootstrap.sh prepares the
dependency along with CodeEditorView. CI/release runners must prepare and
verify it before compiling the dependency; a later app build phase is too late.

The existing shared patch verifier checks the exact Git HEAD, original Git
blob, original or patched SHA-256, unique replacement anchors and final output
before writing. It rejects unrelated dirty source and is idempotent.
action-block.json records every changed byte. Dependency source is not
duplicated in Cherri's app or replaced with an unrelated local implementation.

Python hash/preparation controls do not establish native interaction acceptance.
The original component, full header drag, insertion targets and focus behavior
require the app's actual XCTest and visible simulator acceptance at the integrated
source. Product acceptance and release remain with the primary coordinator.
