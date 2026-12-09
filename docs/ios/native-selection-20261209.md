# Native action selection — recovery follow-up

This source change adds selection to the original native SwiftUI editor.
It does not establish XCTest, gesture, device, or distribution acceptance.

## Selection scope

Select Actions exposes a touch-sized selection control on each authored,
structurally editable card. Selection is stored by the document's existing
stable action identity. A selected group includes its descendant actions.

The accepted block is a contiguous sequence of sibling authored regions.
The native ranges and exact source ranges must agree, with only whitespace or
whole line comments between the source statements. Different branches,
nonadjacent actions, generated standalone actions, duplicate indices and
partially overlapping regions are rejected. The selection UI explains this
scope when an invalid selection is present.

Move Up/Down, a header drag, duplicate, delete and all four existing wrappers
operate on the block as one source edit and one shared Undo transaction.
Normalization absorbs selected descendants of an already selected group.
Captured references, generated number names, copied UUIDs and the complete
canonical graph keep the existing planner's safeguards.

## Implementation boundaries

The compiler, language, source-map version, action catalog and Core ABI are
unchanged. This extends the existing structural planner, drag session and
template adapters; it does not reconstruct source from a plist.

Move, duplicate and delete retain the existing synchronous source publication.
Wrapping retains the existing compile-template/verify/recompile transaction.
This change does not claim that wrapping publishes before compilation.

Catalog dragging and noncontiguous selection are outside this commit.

## Verification

- One original Swift frontend parse of 11 changed/new Swift files: exit 0,
  0.223 seconds, retained exact-input manifest and process-group closure.
  Production Swift files remain byte-identical to that parse. The test's Menu
  oracle was then made a literal to avoid accessing private template fields.
  This is syntax validation only, not type checking or app acceptance.
- New CherriSelectedActionsBridgeTests contains ten methods using the original
  Core compiler and full canonical graph verification. Native execution is
  NOT RUN at this source checkpoint.
- Existing tests were not changed or removed.
- Both new localization tables have equal keys and matching format arguments.
- The 607 production compiler inputs remain unchanged from compiler67.

Private execution evidence is under the conversation's
native-interactions-next/parse01 directory. Actual UI acceptance must include
touch selection and header dragging, invalid-scope feedback, every wrapper,
shared Undo/Redo, Hebrew/English and device/appearance variants before release.
